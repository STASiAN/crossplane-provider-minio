package clients

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	tfsdk "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/upjet/v2/pkg/terraform"

	clusterv1beta1 "github.com/STASiAN/crossplane-provider-minio/apis/cluster/v1beta1"
	namespacedv1beta1 "github.com/STASiAN/crossplane-provider-minio/apis/namespaced/v1beta1"
	"github.com/STASiAN/crossplane-provider-minio/internal/tfprovider"
)

const (
	// error messages
	errNoProviderConfig     = "no providerConfigRef provided"
	errGetProviderConfig    = "cannot get referenced ProviderConfig"
	errTrackUsage           = "cannot track ProviderConfig usage"
	errExtractCredentials   = "cannot extract credentials"
	errUnmarshalCredentials = "cannot unmarshal minio credentials as JSON"
	errConfigureProvider    = "cannot configure the MinIO Terraform provider"
	errMissingCredentials   = "minio credentials miss the required keys: %s"
	errFmtCredential        = "invalid value for %q in the minio credentials"
	errFmtWriteFile         = "cannot write %q to a file"
	errClientCertificate    = "minio credentials must have both or none of the keys: " + keyCertFile + ", " + keyKeyFile

	// MinIO Terraform provider configuration attribute names.
	keyServer         = "minio_server"
	keyUser           = "minio_user"
	keyPassword       = "minio_password"
	keySessionToken   = "minio_session_token"
	keyRegion         = "minio_region"
	keyAPIVersion     = "minio_api_version"
	keySSL            = "minio_ssl"
	keyInsecure       = "minio_insecure"
	keyCACertFile     = "minio_cacert_file"
	keyCertFile       = "minio_cert_file"
	keyKeyFile        = "minio_key_file"
	keyDebug          = "minio_debug"
	keyEdition        = "minio_edition"
	keySkipTagging    = "skip_bucket_tagging"
	keyS3Compat       = "s3_compat_mode"
	keyRequestTimeout = "request_timeout_seconds"
	keyMaxRetries     = "max_retries"
	keyRetryDelay     = "retry_delay_ms"

	pemPrefix = "-----BEGIN"

	// maxPEMSize bounds the certificates and the key: they are written to the
	// pod's disk and read back whole by the Terraform provider.
	maxPEMSize = 1 << 20

	// providerTTL bounds how long one configured Terraform provider is
	// reused. Configuring it asks the server for its edition, and falls back
	// silently to the community edition if the server does not answer, so a
	// provider that was configured during an outage must not stay for long.
	providerTTL = 10 * time.Minute
)

// intSetting is a whole-number attribute with its default and bounds. The
// bounds keep a ProviderConfig from holding a worker of the controller, which
// all ProviderConfigs share, for too long.
type intSetting struct{ def, min, max int }

var (
	requiredKeys = []string{keyServer, keyUser, keyPassword}

	// The defaults are those of the Terraform provider.
	stringDefaults = map[string]string{
		keyRegion:       "us-east-1",
		keyAPIVersion:   "v4",
		keySessionToken: "",
		keyEdition:      "",
	}
	boolKeys    = []string{keySSL, keyInsecure, keySkipTagging, keyS3Compat}
	intSettings = map[string]intSetting{
		keyRequestTimeout: {def: 30, min: 1, max: 300},
		keyMaxRetries:     {def: 6, min: 1, max: 20},
		keyRetryDelay:     {def: 1000, min: 1, max: 10000},
	}
	pemKeys = []string{keyCACertFile, keyCertFile, keyKeyFile}
)

// TerraformSetupBuilder builds Terraform a terraform.SetupFn function which
// returns Terraform provider setup configuration
func TerraformSetupBuilder(version, providerSource, providerVersion string) terraform.SetupFn {
	metas := newMetaCache(providerTTL)

	return func(ctx context.Context, client client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{
			Version: version,
			Requirement: terraform.ProviderRequirement{
				Source:  providerSource,
				Version: providerVersion,
			},
		}

		pcSpec, err := resolveProviderConfig(ctx, client, mg)
		if err != nil {
			return terraform.Setup{}, errors.Wrap(err, "cannot resolve provider config")
		}

		data, err := resource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, client, pcSpec.Credentials.CommonCredentialSelectors)
		if err != nil {
			return ps, errors.Wrap(err, errExtractCredentials)
		}
		creds := map[string]any{}
		if err := json.Unmarshal(data, &creds); err != nil {
			return ps, errors.Wrap(err, errUnmarshalCredentials)
		}

		ps.Configuration, err = providerConfiguration(creds, os.TempDir())
		if err != nil {
			return ps, err
		}
		ps.Meta, err = metas.get(ctx, ps.Configuration)
		return ps, errors.Wrap(err, errConfigureProvider)
	}
}

// providerConfiguration maps the credentials to the MinIO Terraform provider
// configuration. `minio_server`, `minio_user` and `minio_password` are
// required. Values may be given as strings, which is what templating a Secret
// tends to produce: booleans and numbers are parsed.
//
// The provider reads certificates and the key from files, so their PEM content
// is written to files under dir first. A path is rejected: the credentials
// would otherwise choose which file of the pod the provider reads.
//
// Every supported attribute is set, to its default if need be. The provider's
// debug mode logs requests and is always off; assuming a role is not
// supported.
func providerConfiguration(creds map[string]any, dir string) (map[string]any, error) { //nolint:gocyclo // one short branch per attribute type
	cfg := map[string]any{keyDebug: false}
	var missing []string
	for _, k := range requiredKeys {
		s, err := toString(k, creds[k])
		if err != nil {
			return nil, errors.Wrapf(err, errFmtCredential, k)
		}
		if s == "" {
			missing = append(missing, k)
		}
		cfg[k] = s
	}
	if len(missing) > 0 {
		return nil, errors.Errorf(errMissingCredentials, strings.Join(missing, ", "))
	}
	for k, def := range stringDefaults {
		s, err := toString(k, creds[k])
		if err != nil {
			return nil, errors.Wrapf(err, errFmtCredential, k)
		}
		if s == "" {
			s = def
		}
		cfg[k] = s
	}
	for _, k := range boolKeys {
		b, err := toBool(creds[k])
		if err != nil {
			return nil, errors.Wrapf(err, errFmtCredential, k)
		}
		cfg[k] = b
	}
	for k, s := range intSettings {
		n, err := toInt(creds[k], s)
		if err != nil {
			return nil, errors.Wrapf(err, errFmtCredential, k)
		}
		cfg[k] = n
	}
	return cfg, addPEMFiles(cfg, creds, dir)
}

// addPEMFiles writes the certificates and the key to files and sets their
// paths in cfg.
func addPEMFiles(cfg, creds map[string]any, dir string) error {
	content := map[string]string{}
	for _, k := range pemKeys {
		s, err := toString(k, creds[k])
		if err != nil {
			return errors.Wrapf(err, errFmtCredential, k)
		}
		if s == "" {
			continue
		}
		if err := validatePEM(s); err != nil {
			return errors.Wrapf(err, errFmtCredential, k)
		}
		content[k] = s
	}
	if err := validateCertificates(content[keyCACertFile], content[keyCertFile], content[keyKeyFile]); err != nil {
		return err
	}
	for k, s := range content {
		path, err := writePEM(s, dir)
		if err != nil {
			return errors.Wrapf(err, errFmtWriteFile, k)
		}
		cfg[k] = path
	}
	return nil
}

// validateCertificates checks the CA certificates and the client certificate
// with its key, each of them "" if it is not set.
func validateCertificates(ca, cert, key string) error {
	if ca != "" && !x509.NewCertPool().AppendCertsFromPEM([]byte(ca)) {
		return errors.Wrapf(errors.New("found no valid certificate"), errFmtCredential, keyCACertFile)
	}
	if (cert == "") != (key == "") {
		return errors.New(errClientCertificate)
	}
	if cert == "" {
		return nil
	}
	_, err := tls.X509KeyPair([]byte(cert), []byte(key))
	return errors.Wrapf(err, errFmtCredential, keyCertFile)
}

// toString returns a string value, "" if it is not set. The values are left
// out of all errors: they come from a Secret.
func toString(key string, v any) (string, error) {
	switch s := v.(type) {
	case nil:
		return "", nil
	case string:
		// The password is taken verbatim.
		if key == keyPassword {
			return s, nil
		}
		return strings.TrimSpace(s), nil
	}
	return "", errors.Errorf("expected a string, got %T", v)
}

func toBool(v any) (bool, error) {
	switch b := v.(type) {
	case nil:
		return false, nil
	case bool:
		return b, nil
	case string:
		s := strings.ToLower(strings.TrimSpace(b))
		if s == "" {
			return false, nil
		}
		if r, err := strconv.ParseBool(s); err == nil {
			return r, nil
		}
		return false, errors.New("expected true or false")
	}
	return false, errors.Errorf("expected a boolean, got %T", v)
}

func toInt(v any, s intSetting) (int, error) {
	var n int
	switch t := v.(type) {
	case nil:
		return s.def, nil
	case float64:
		n = int(t)
		if t != float64(n) {
			return 0, errors.New("expected a whole number")
		}
	case string:
		t = strings.TrimSpace(t)
		if t == "" {
			return s.def, nil
		}
		var err error
		if n, err = strconv.Atoi(t); err != nil {
			return 0, errors.New("expected a whole number")
		}
	default:
		return 0, errors.Errorf("expected a number, got %T", v)
	}
	if n < s.min || n > s.max {
		return 0, errors.Errorf("expected a number between %d and %d", s.min, s.max)
	}
	return n, nil
}

// validatePEM accepts only PEM content of a bounded size.
func validatePEM(s string) error {
	if !strings.HasPrefix(s, pemPrefix) {
		return errors.New("expected PEM content, a file path is not supported")
	}
	if len(s) > maxPEMSize {
		return errors.Errorf("expected at most %d bytes of PEM content", maxPEMSize)
	}
	return nil
}

// writePEM writes the content to a file named after its digest, so
// ProviderConfigs with different certificates do not overwrite each other's
// files. Only the provider's user can read the file.
func writePEM(content, dir string) (string, error) {
	sum := sha256.Sum256([]byte(content))
	path := filepath.Join(dir, "minio-"+hex.EncodeToString(sum[:])+".pem")
	if b, err := os.ReadFile(path); err == nil && string(b) == content { //nolint:gosec // the path is built from a digest
		return path, nil
	}
	tmp, err := os.CreateTemp(dir, "minio-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // removed after the rename anyway
	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	return path, os.Rename(tmp.Name(), path)
}

// metaCache keeps the meta (the clients) of one configured Terraform provider
// per provider configuration for at most ttl, so that a reconciliation does
// not probe the server and open new connections each time. Expired entries,
// including those of rotated credentials, are dropped.
type metaCache struct {
	ttl       time.Duration
	now       func() time.Time
	configure func(ctx context.Context, cfg map[string]any) (any, error)

	mu      sync.Mutex
	entries map[[sha256.Size]byte]*metaEntry
}

type metaEntry struct {
	created time.Time

	// mu makes the users of the same configuration wait for the first one to
	// configure the provider. Others are not held up by a server that does
	// not answer.
	mu   sync.Mutex
	meta any
}

func newMetaCache(ttl time.Duration) *metaCache {
	return &metaCache{
		ttl:       ttl,
		now:       time.Now,
		configure: configureProvider,
		entries:   map[[sha256.Size]byte]*metaEntry{},
	}
}

func (c *metaCache) get(ctx context.Context, cfg map[string]any) (any, error) {
	// The keys of a marshaled map are sorted.
	b, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	e := c.entry(sha256.Sum256(b))

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.meta == nil {
		// An error is not cached: the next caller tries again.
		if e.meta, err = c.configure(ctx, cfg); err != nil {
			return nil, err
		}
	}
	return e.meta, nil
}

func (c *metaCache) entry(key [sha256.Size]byte) *metaEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for k, e := range c.entries {
		if now.Sub(e.created) >= c.ttl {
			delete(c.entries, k)
		}
	}
	e, ok := c.entries[key]
	if !ok {
		e = &metaEntry{created: now}
		c.entries[key] = e
	}
	return e
}

// configureProvider returns the meta of a new Terraform provider configured
// with cfg.
func configureProvider(ctx context.Context, cfg map[string]any) (any, error) {
	p := tfprovider.SDK()
	if diags := p.Configure(ctx, tfsdk.NewResourceConfigRaw(cfg)); diags.HasError() {
		msgs := make([]string, 0, len(diags))
		for _, d := range diags {
			msgs = append(msgs, strings.TrimSpace(d.Summary+" "+d.Detail))
		}
		return nil, errors.New(strings.Join(msgs, "; "))
	}
	return p.Meta(), nil
}

func toSharedPCSpec(pc *clusterv1beta1.ProviderConfig) (*namespacedv1beta1.ProviderConfigSpec, error) {
	if pc == nil {
		return nil, nil
	}
	data, err := json.Marshal(pc.Spec)
	if err != nil {
		return nil, err
	}

	var mSpec namespacedv1beta1.ProviderConfigSpec
	err = json.Unmarshal(data, &mSpec)
	return &mSpec, err
}

func resolveProviderConfig(ctx context.Context, crClient client.Client, mg resource.Managed) (*namespacedv1beta1.ProviderConfigSpec, error) {
	switch managed := mg.(type) {
	case resource.LegacyManaged: //nolint:staticcheck // still handling cluster-scoped behavior
		return resolveLegacy(ctx, crClient, managed)
	case resource.ModernManaged:
		return resolveModern(ctx, crClient, managed)
	default:
		return nil, errors.New("resource is not a managed resource")
	}
}

func resolveLegacy(ctx context.Context, client client.Client, mg resource.LegacyManaged) (*namespacedv1beta1.ProviderConfigSpec, error) { //nolint:staticcheck // still handling cluster-scoped behavior
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}
	pc := &clusterv1beta1.ProviderConfig{}
	if err := client.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	t := resource.NewLegacyProviderConfigUsageTracker(client, &clusterv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}

	return toSharedPCSpec(pc)
}

func resolveModern(ctx context.Context, crClient client.Client, mg resource.ModernManaged) (*namespacedv1beta1.ProviderConfigSpec, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}

	pcRuntimeObj, err := crClient.Scheme().New(namespacedv1beta1.SchemeGroupVersion.WithKind(configRef.Kind))
	if err != nil {
		return nil, errors.Wrap(err, "unknown GVK for ProviderConfig")
	}
	pcObj, ok := pcRuntimeObj.(client.Object)
	if !ok {
		// This indicates a programming error, types are not properly generated
		return nil, errors.New(" is not an Object")
	}

	// Namespace will be ignored if the PC is a cluster-scoped type
	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name, Namespace: mg.GetNamespace()}, pcObj); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	var pcSpec namespacedv1beta1.ProviderConfigSpec
	pcu := &namespacedv1beta1.ProviderConfigUsage{}
	switch pc := pcObj.(type) {
	case *namespacedv1beta1.ProviderConfig:
		pcSpec = pc.Spec
		if err := checkNamespacedSource(pcSpec.Credentials.Source); err != nil {
			return nil, err
		}
		if pcSpec.Credentials.SecretRef != nil {
			pcSpec.Credentials.SecretRef.Namespace = mg.GetNamespace()
		}
	case *namespacedv1beta1.ClusterProviderConfig:
		pcSpec = pc.Spec
	default:
		return nil, errors.New("unknown provider config type")
	}
	t := resource.NewProviderConfigUsageTracker(crClient, pcu)
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}
	return &pcSpec, nil
}
