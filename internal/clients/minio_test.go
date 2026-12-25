package clients

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aminueza/terraform-provider-minio/v3/minio"
	"github.com/google/go-cmp/cmp"
	"github.com/pkg/errors"
)

// minimalCreds returns credentials with the required keys only. The s3_compat_mode
// key keeps the Terraform provider from probing the server.
func minimalCreds() map[string]any {
	return map[string]any{
		keyServer:   "127.0.0.1:1",
		keyUser:     "crossplane",
		keyPassword: "s3cret",
		keyS3Compat: true,
	}
}

func TestProviderConfiguration(t *testing.T) {
	defaults := map[string]any{
		"minio_server":            "minio.example.org:9000",
		"minio_user":              "crossplane",
		"minio_password":          " s3cret ",
		"minio_session_token":     "",
		"minio_region":            "us-east-1",
		"minio_api_version":       "v4",
		"minio_edition":           "",
		"minio_ssl":               false,
		"minio_insecure":          false,
		"minio_debug":             false,
		"skip_bucket_tagging":     false,
		"s3_compat_mode":          false,
		"request_timeout_seconds": 30,
		"max_retries":             6,
		"retry_delay_ms":          1000,
	}
	required := map[string]any{
		"minio_server":   " minio.example.org:9000 ",
		"minio_user":     "crossplane",
		"minio_password": " s3cret ",
	}
	cases := map[string]struct {
		creds map[string]any
		want  map[string]any
	}{
		"Defaults": {},
		"Typed": {
			creds: map[string]any{"minio_ssl": true, "request_timeout_seconds": float64(60), "minio_region": "ru-1"},
			want:  map[string]any{"minio_ssl": true, "request_timeout_seconds": 60, "minio_region": "ru-1"},
		},
		"Strings": {
			creds: map[string]any{"minio_ssl": "True", "max_retries": "3", "minio_insecure": "", "retry_delay_ms": ""},
			want:  map[string]any{"minio_ssl": true, "max_retries": 3},
		},
		"DebugAndUnknownAreIgnored": {
			creds: map[string]any{"minio_debug": true, "assume_role": []any{}, "unknown": "x"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			creds, want := map[string]any{}, map[string]any{}
			for _, m := range []map[string]any{required, tc.creds} {
				for k, v := range m {
					creds[k] = v
				}
			}
			for _, m := range []map[string]any{defaults, tc.want} {
				for k, v := range m {
					want[k] = v
				}
			}
			got, err := providerConfiguration(creds, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("-want +got:\n%s", diff)
			}
		})
	}
}

func TestProviderConfigurationErrors(t *testing.T) {
	cert, key := keyPair(t)
	_, otherKey := keyPair(t)
	cases := map[string]struct {
		creds map[string]any
		want  string
	}{
		"MissingServer":   {creds: map[string]any{keyServer: nil}, want: keyServer},
		"MissingPassword": {creds: map[string]any{keyPassword: ""}, want: keyPassword},
		"ServerNotString": {creds: map[string]any{keyServer: float64(9000)}, want: keyServer},
		"Bool":            {creds: map[string]any{keySSL: "hunter2"}, want: keySSL},
		"Int":             {creds: map[string]any{keyMaxRetries: "hunter2"}, want: keyMaxRetries},
		"IntFraction":     {creds: map[string]any{keyMaxRetries: 1.5}, want: keyMaxRetries},
		"IntOutOfBounds":  {creds: map[string]any{keyRequestTimeout: float64(86400)}, want: keyRequestTimeout},
		"CAPath":          {creds: map[string]any{keyCACertFile: "/hunter2"}, want: keyCACertFile},
		"CANotACert":      {creds: map[string]any{keyCACertFile: key}, want: keyCACertFile},
		"KeyPath":         {creds: map[string]any{keyCertFile: cert, keyKeyFile: "/hunter2"}, want: keyKeyFile},
		"CertWithoutKey":  {creds: map[string]any{keyCertFile: cert}, want: keyKeyFile},
		"KeyMismatch":     {creds: map[string]any{keyCertFile: cert, keyKeyFile: otherKey}, want: keyCertFile},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			creds := minimalCreds()
			for k, v := range tc.creds {
				creds[k] = v
			}
			_, err := providerConfiguration(creds, t.TempDir())
			if err == nil {
				t.Fatal("got no error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not name %s", err, tc.want)
			}
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("error %q has a value of the secret", err)
			}
		})
	}
}

func TestProviderConfigurationPEM(t *testing.T) {
	cert, key := keyPair(t)
	creds := minimalCreds()
	creds[keyCACertFile], creds[keyCertFile], creds[keyKeyFile] = cert, cert, key
	dir := t.TempDir()
	cfg, err := providerConfiguration(creds, dir)
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{keyCACertFile: cert, keyCertFile: cert, keyKeyFile: key} {
		path, _ := cfg[k].(string)
		got, err := os.ReadFile(path) //nolint:gosec // a file of the test
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != strings.TrimSpace(want) {
			t.Errorf("%s has the wrong content", k)
		}
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%s: got mode %v, %v, want 0600", k, info.Mode(), err)
		}
	}
	again, err := providerConfiguration(creds, dir)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(cfg, again); diff != "" {
		t.Errorf("the configuration is not stable:\n%s", diff)
	}
}

// The environment of the pod must not reach a ProviderConfig.
func TestConfigureProviderIgnoresEnvironment(t *testing.T) {
	for _, k := range []string{"MINIO_SESSION_TOKEN", "MINIO_REGION", "MINIO_ACCESS_KEY", "MINIO_ASSUME_ROLE_ARN", "MINIO_WEB_IDENTITY_TOKEN"} {
		t.Setenv(k, "from-environment")
	}
	t.Setenv("MINIO_ENABLE_HTTPS", "true")
	cfg, err := providerConfiguration(minimalCreds(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	meta, err := configureProvider(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	c, ok := meta.(*minio.S3MinioClient)
	if !ok {
		t.Fatalf("got meta %T", meta)
	}
	if c.S3UserAccess != "crossplane" || c.S3UserSecret != "s3cret" || c.S3Region != "us-east-1" || c.S3SSL || c.S3Endpoint != "127.0.0.1:1" {
		t.Errorf("the provider is configured with user %q, region %q, ssl %t, endpoint %q", c.S3UserAccess, c.S3Region, c.S3SSL, c.S3Endpoint)
	}
}

func TestMetaCache(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	calls := 0
	fail := false
	c := newMetaCache(time.Hour)
	c.now = func() time.Time { return now }
	c.configure = func(context.Context, map[string]any) (any, error) {
		calls++
		if fail {
			return nil, errors.New("boom")
		}
		return calls, nil
	}
	get := func(password string) any {
		t.Helper()
		m, err := c.get(ctx, map[string]any{keyPassword: password})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}

	first := get("a")
	if get("a") != first {
		t.Error("the same configuration is configured twice")
	}
	if get("b") == first {
		t.Error("a changed password reuses the client of the old one")
	}
	now = now.Add(time.Hour)
	if get("a") == first {
		t.Error("the client is reused after the ttl")
	}
	if len(c.entries) != 1 {
		t.Errorf("got %d entries, want the expired ones dropped", len(c.entries))
	}

	fail = true
	if _, err := c.get(ctx, map[string]any{keyPassword: "c"}); err == nil {
		t.Error("got no error")
	}
	fail = false
	get("c")
}

func keyPair(t *testing.T) (cert, key string) {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &k.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
}
