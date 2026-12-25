package config

import "github.com/crossplane/upjet/v2/pkg/config"

const (
	accessKey      = "minio_accesskey"
	serviceAccount = "minio_iam_service_account"

	attrSecretKey = "secret_key"
)

// credentialAttributes gives the attributes that hold the access key and the
// secret key of the resources that stand for S3 credentials.
var credentialAttributes = map[string]struct{ accessKey, secretKey string }{
	tfUser:         {accessKey: argName, secretKey: "secret"},
	serviceAccount: {accessKey: argAccessKey, secretKey: attrSecretKey},
	accessKey:      {accessKey: argAccessKey, secretKey: attrSecretKey},
}

// ConnectionDetails publishes S3 credentials as `access_key` and `secret_key`.
// Upjet itself publishes the sensitive attributes only, as
// `attribute.<name>`, so the access key would be missing and the keys would
// differ from kind to kind.
func ConnectionDetails() config.ResourceOption {
	return func(r *config.Resource) {
		c, ok := credentialAttributes[r.Name]
		if !ok {
			return
		}
		r.Sensitive.AdditionalConnectionDetailsFn = func(attr map[string]any) (map[string][]byte, error) {
			conn := map[string][]byte{}
			for key, name := range map[string]string{argAccessKey: c.accessKey, attrSecretKey: c.secretKey} {
				// An unknown value must not overwrite a published one.
				if v := str(attr, name); v != "" {
					conn[key] = []byte(v)
				}
			}
			return conn, nil
		}
	}
}
