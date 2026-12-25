package config

import (
	"context"
	"maps"
	"regexp"
	"slices"
	"sort"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/STASiAN/crossplane-provider-minio/internal/tfprovider"
)

func TestProviderConfiguresEveryResource(t *testing.T) {
	if len(kindMap) != len(ExternalNameConfigs) {
		t.Fatalf("got %d kinds, want %d", len(kindMap), len(ExternalNameConfigs))
	}
	seen := map[string]string{}
	for tf, kind := range kindMap {
		if other, ok := seen[kind]; ok {
			t.Errorf("kind %s is used by both %s and %s", kind, other, tf)
		}
		seen[kind] = tf
	}
	for name, pc := range map[string]func() *ujconfig.Provider{
		"cluster":    GetProvider,
		"namespaced": GetProviderNamespaced,
	} {
		t.Run(name, func(t *testing.T) {
			resources := pc().Resources
			if len(resources) != len(ExternalNameConfigs) {
				t.Fatalf("got %d resources, want %d", len(resources), len(ExternalNameConfigs))
			}
			for tf, kind := range kindMap {
				r, ok := resources[tf]
				if !ok {
					t.Errorf("%s is not configured", tf)
					continue
				}
				if r.ShortGroup != "" || r.Kind != kind {
					t.Errorf("%s: got %q/%s, want the root group and kind %s", tf, r.ShortGroup, r.Kind, kind)
				}
			}
		})
	}
}

// TestEveryTerraformResourceIsConfigured guards against a Terraform provider
// upgrade adding resources that are silently left out: every resource is
// either configured or excluded with a reason.
func TestEveryTerraformResourceIsConfigured(t *testing.T) {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithIncludeList([]string{".*"}))
	for name := range pc.Resources {
		_, configured := ExternalNameConfigs[name]
		_, excluded := ExcludedResources[name]
		switch {
		case configured && excluded:
			t.Errorf("Terraform resource %s is both configured and excluded", name)
		case !configured && !excluded:
			t.Errorf("Terraform resource %s is neither configured nor excluded", name)
		}
	}
	for name := range ExcludedResources {
		if _, ok := pc.Resources[name]; !ok {
			t.Errorf("excluded resource %s does not exist in the Terraform provider", name)
		}
	}
}

// TestEmbeddedProviderMatchesSchema checks that the embedded Terraform
// provider serves exactly the resources of the schema the APIs are generated
// from. It would not if upstream moved a resource to its Plugin Framework
// provider, or if go.mod and the Makefile named different versions.
func TestEmbeddedProviderMatchesSchema(t *testing.T) {
	sdk := tfprovider.SDK()
	embedded := make([]string, 0, len(sdk.ResourcesMap))
	for name := range sdk.ResourcesMap {
		embedded = append(embedded, name)
	}
	sort.Strings(embedded)

	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithIncludeList([]string{".*"}))
	inSchema := make([]string, 0, len(pc.Resources))
	for name := range pc.Resources {
		inSchema = append(inSchema, name)
	}
	sort.Strings(inSchema)

	if !slices.Equal(embedded, inSchema) {
		t.Errorf("embedded provider serves\n%v\nwhile config/schema.json lists\n%v", embedded, inSchema)
	}
}

func TestReferences(t *testing.T) {
	resources := GetProviderNamespaced().Resources
	cases := map[string]map[string]string{
		"minio_s3_bucket":                  {},
		"minio_s3_bucket_policy":           {"bucket": "minio_s3_bucket"},
		"minio_s3_object":                  {"bucket_name": "minio_s3_bucket"},
		"minio_ilm_tier":                   {},
		"minio_iam_group_membership":       {"group": "minio_iam_group", "users": "minio_iam_user"},
		"minio_iam_user_policy_attachment": {"user_name": "minio_iam_user", "policy_name": "minio_iam_policy"},
		"minio_iam_service_account":        {"target_user": "minio_iam_user"},
	}
	for res, want := range cases {
		got := map[string]string{}
		for arg, ref := range resources[res].References {
			got[arg] = ref.TerraformName
		}
		if !maps.Equal(got, want) {
			t.Errorf("%s: got references %v, want %v", res, got, want)
		}
	}
}

// TestReferenceTablesAreConsistent checks that every reference names an
// argument that exists and a resource that is generated.
func TestReferenceTablesAreConsistent(t *testing.T) {
	resources := GetProviderNamespaced().Resources
	used := map[string]bool{}
	for name, r := range resources {
		for arg, ref := range r.References {
			used[arg] = true
			if _, ok := resources[ref.TerraformName]; !ok {
				t.Errorf("%s.%s refers to %s, which is not generated", name, arg, ref.TerraformName)
			}
		}
	}
	for arg := range commonReferences {
		if !used[arg] {
			t.Errorf("common reference %s matches no resource", arg)
		}
	}
}

// TestExternalNames checks the IDs derived from the parameters, and that the
// arguments they consist of are restored from them.
func TestExternalNames(t *testing.T) {
	ctx := context.Background()
	cases := map[string]struct {
		resource string
		params   map[string]any
		id       string
		// args are the arguments restored from the ID, params if nil.
		args map[string]any
	}{
		"Bucket":     {resource: "minio_s3_bucket", params: map[string]any{"bucket": "logs"}, id: "logs"},
		"Unresolved": {resource: "minio_iam_user_policy_attachment", params: map[string]any{"user_name": "app"}, id: ""},
		"UserPolicy": {
			resource: "minio_iam_user_policy_attachment",
			params:   map[string]any{"user_name": "app", "policy_name": "rw"},
			id:       "app/rw",
		},
		"GroupPolicy": {
			resource: "minio_iam_group_policy",
			params:   map[string]any{"group": "devs", "name": "rw"},
			id:       "devs:rw",
		},
		"LDAPUserPolicy": {
			resource: "minio_iam_ldap_user_policy_attachment",
			params:   map[string]any{"user_dn": "cn=a/b,dc=example", "policy_name": "rw"},
			id:       "cn=a/b,dc=example/rw",
		},
		"Object": {
			resource: "minio_s3_object",
			params:   map[string]any{"bucket_name": "logs", "object_name": "a/b.txt"},
			id:       "logs/a/b.txt",
		},
		"LegalHold": {
			resource: "minio_s3_object_legal_hold",
			params:   map[string]any{"bucket": "logs", "key": "a/b"},
			id:       "logs/a/b",
		},
		"LegalHoldVersion": {
			resource: "minio_s3_object_legal_hold",
			params:   map[string]any{"bucket": "logs", "key": "a", "version_id": "v1"},
			id:       "logs/a#v1",
		},
		"LegalHoldHash": {
			resource: "minio_s3_object_legal_hold",
			params:   map[string]any{"bucket": "logs", "key": "a#b"},
			id:       "logs/a#b#",
		},
		"AnonymousAccess": {
			resource: "minio_s3_bucket_anonymous_access",
			params:   map[string]any{"bucket": "logs"},
			id:       "anonymous::logs",
		},
		"Notification": {
			resource: "minio_s3_bucket_notification",
			params:   map[string]any{"bucket": "logs", "queue": []any{map[string]any{"id": "a"}, map[string]any{"id": "b"}}},
			id:       "logs|a,b",
			args:     map[string]any{"bucket": "logs"},
		},
		"Singleton":      {resource: "minio_server_config_api", params: map[string]any{}, id: "api"},
		"ServiceAccount": {resource: "minio_iam_service_account", params: map[string]any{"target_user": "app"}, id: ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := ExternalNameConfigs[tc.resource]
			got, err := e.GetIDFn(ctx, "", tc.params, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.id {
				t.Errorf("got ID %q, want %q", got, tc.id)
			}
			if got, err := e.GetIDFn(ctx, "known", tc.params, nil); err != nil || got != "known" {
				t.Errorf("got ID %q, %v for a known external name", got, err)
			}
			if tc.id == "" {
				return
			}
			want := tc.args
			if want == nil {
				want = tc.params
			}
			base := map[string]any{}
			e.SetIdentifierArgumentFn(base, tc.id)
			if !maps.Equal(base, want) {
				t.Errorf("got arguments %v from the ID, want %v", base, want)
			}
			// What the user has set wins.
			for k := range base {
				base[k] = "set"
			}
			e.SetIdentifierArgumentFn(base, tc.id)
			for k, v := range base {
				if v != "set" {
					t.Errorf("argument %s is overwritten with %v", k, v)
				}
			}
		})
	}
}

// TestHideArguments checks that no argument lets a user make the provider
// read a file of its own filesystem, and that no write-only one is left.
func TestHideArguments(t *testing.T) {
	pc := GetProviderNamespaced()
	HideArguments(pc)
	for name, args := range map[string][]string{
		"minio_s3_object": {"source"},
		"minio_s3_bucket": {"bucket_prefix"},
		"minio_iam_user":  {"secret_wo", "secret_wo_version"},
		"minio_accesskey": {"secret_key_wo", "secret_key_wo_version"},
	} {
		for _, arg := range args {
			if _, ok := pc.Resources[name].TerraformResource.Schema[arg]; ok {
				t.Errorf("%s must not have the argument %s", name, arg)
			}
		}
	}
	var check func(path string, r *schema.Resource)
	check = func(path string, r *schema.Resource) {
		for name, s := range r.Schema {
			if s.WriteOnly {
				t.Errorf("%s.%s is write-only", path, name)
			}
			if child, ok := s.Elem.(*schema.Resource); ok {
				check(path+"."+name, child)
			}
		}
	}
	for name, r := range pc.Resources {
		check(name, r.TerraformResource)
	}
}

// publicAttributes lists the attributes that sound like a credential and are
// not one. TestSensitiveAttributes fails on any other, so that a Terraform
// provider upgrade does not put a secret into spec or status unnoticed.
var publicAttributes = map[string]bool{
	// An access key identifies the credentials like a user name does; the
	// secret key is what proves them.
	"minio_accesskey.access_key":                         true,
	"minio_iam_service_account.access_key":               true,
	"minio_ilm_tier.minio_config.access_key":             true,
	"minio_ilm_tier.s3_config.access_key":                true,
	"minio_s3_bucket_replication.rule.target.access_key": true,
	"minio_site_replication.site.access_key":             true,
	// These hold no credential.
	"minio_accesskey.secret_key_version":         true,
	"minio_notify_amqp.routing_key":              true,
	"minio_notify_nats.cert_authority":           true,
	"minio_prometheus_bearer_token.token_expiry": true,
}

var secretName = regexp.MustCompile(`secret|password|passwd|token|credential|private|access_key|_key$|connection_string|auth`)

func TestSensitiveAttributes(t *testing.T) {
	pc := GetProviderNamespaced()
	HideArguments(pc)
	var check func(path string, r *schema.Resource)
	check = func(path string, r *schema.Resource) {
		for name, s := range r.Schema {
			p := path + "." + name
			if s.Type == schema.TypeString && !s.Sensitive && secretName.MatchString(name) && !publicAttributes[p] {
				t.Errorf("%s is not sensitive", p)
			}
			if child, ok := s.Elem.(*schema.Resource); ok {
				check(p, child)
			}
		}
	}
	for name, r := range pc.Resources {
		check(name, r.TerraformResource)
	}
	if !pc.Resources["minio_config"].TerraformResource.Schema["value"].Sensitive {
		t.Error("minio_config.value is not sensitive")
	}
}

func TestConnectionDetails(t *testing.T) {
	resources := GetProviderNamespaced().Resources
	cases := map[string]struct {
		attr map[string]any
		want map[string]string
	}{
		"minio_iam_user": {
			attr: map[string]any{"name": "app", "secret": "s"},
			want: map[string]string{"access_key": "app", "secret_key": "s"},
		},
		"minio_iam_service_account": {
			attr: map[string]any{"access_key": "AK", "secret_key": "s", "name": "x"},
			want: map[string]string{"access_key": "AK", "secret_key": "s"},
		},
		// An unknown secret must not overwrite the published one.
		"minio_accesskey": {
			attr: map[string]any{"access_key": "AK", "secret_key": ""},
			want: map[string]string{"access_key": "AK"},
		},
	}
	for name, tc := range cases {
		conn, err := resources[name].Sensitive.AdditionalConnectionDetailsFn(tc.attr)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for k, v := range conn {
			got[k] = string(v)
		}
		if !maps.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}

// TestObservedValues checks that observed values that change on their own do
// not end up in the spec.
func TestObservedValues(t *testing.T) {
	resources := GetProviderNamespaced().Resources
	for name, args := range observedArguments {
		for _, arg := range args {
			if !hasArgument(resources[name].TerraformResource, arg) {
				t.Errorf("%s has no argument %s", name, arg)
			}
			if !slices.Contains(resources[name].LateInitializer.IgnoredFields, arg) {
				t.Errorf("%s.%s is late-initialized", name, arg)
			}
		}
	}
	for name, attrs := range outputAttributes {
		for _, attr := range attrs {
			if s := resources[name].TerraformResource.Schema[attr]; s.Optional || !s.Computed {
				t.Errorf("%s.%s is not a pure output", name, attr)
			}
		}
	}
	got := resources["minio_audit_kafka"].LateInitializer.IgnoredFields
	if want := []string{"queue_limit", "queue_size"}; !slices.Equal(got, want) {
		t.Errorf("minio_audit_kafka: got ignored fields %v, want %v", got, want)
	}
}
