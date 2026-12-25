# crossplane-provider-minio

`crossplane-provider-minio` is a [Crossplane](https://crossplane.io/) provider
for [MinIO](https://github.com/minio/minio): buckets and their settings,
objects, IAM, identity providers, notification targets and the server
configuration. It is built with [Upjet](https://github.com/crossplane/upjet)
code generation from the
[aminueza/minio](https://registry.terraform.io/providers/aminueza/minio/latest)
Terraform provider (v3.49.1) and exposes XRM-conformant managed resources for
the MinIO APIs.

## Installation

Install the provider with Crossplane v2.x:

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: crossplane-provider-minio
spec:
  package: ghcr.io/stasian/crossplane-provider-minio:v0.1.0
```

## Configuration

Create a credentials secret and a `ProviderConfig`. The credentials JSON keys
mirror the Terraform provider attributes:

| Key | Required | Meaning |
| --- | --- | --- |
| `minio_server` | yes | `host:port` of the S3 API, without a scheme |
| `minio_user`, `minio_password` | yes | access key and secret key of a user that may do what the managed resources need |
| `minio_ssl` | no | use HTTPS, `false` by default |
| `minio_cacert_file` | no | PEM content (not a path) of the CA certificates to trust |
| `minio_insecure` | no | do not verify the server certificate |
| `minio_cert_file`, `minio_key_file` | no | PEM content of a client certificate and its key |
| `minio_region` | no | `us-east-1` by default |
| `minio_session_token` | no | session token of temporary credentials |
| `minio_api_version` | no | signature version, `v4` (default) or `v2` |
| `minio_edition` | no | overrides the detected edition, e.g. `AIStor` |
| `skip_bucket_tagging`, `s3_compat_mode` | no | for S3-compatible servers other than MinIO |
| `request_timeout_seconds`, `max_retries`, `retry_delay_ms` | no | 30 (1-300), 6 (1-20), 1000 (1-10000) |

Booleans and numbers may also be given as strings. A secret that lacks a
required key is rejected with an error that names it. The `MINIO_*` environment
variables of the Terraform provider have no effect. Its `minio_debug`,
`assume_role` and `assume_role_with_web_identity` settings are not supported.

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: minio-creds
  namespace: crossplane-system
type: Opaque
stringData:
  credentials: |
    {
      "minio_server": "minio.example.org:9000",
      "minio_user": "crossplane",
      "minio_password": "<secret key>",
      "minio_ssl": true
    }
---
apiVersion: minio.m.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: minio-creds
      namespace: crossplane-system
      key: credentials
```

Then create managed resources, e.g.:

```yaml
apiVersion: minio.m.crossplane.io/v1alpha1
kind: S3Bucket
metadata:
  name: example
  namespace: default
spec:
  forProvider:
    bucket: example
  providerConfigRef:
    kind: ClusterProviderConfig
    name: default
---
apiVersion: minio.m.crossplane.io/v1alpha1
kind: IAMUser
metadata:
  name: example
  namespace: default
spec:
  forProvider:
    name: example
  providerConfigRef:
    kind: ClusterProviderConfig
    name: default
  writeConnectionSecretToRef:
    name: example-credentials
```

See [`examples/`](examples/) and [`examples-generated/`](examples-generated/)
for more.

### Secrets

Sensitive arguments are read from Kubernetes secrets (`secretSecretRef`,
`authTokenSecretRef`, ...). Generated credentials are published as connection
details (`spec.writeConnectionSecretToRef`) and never in `status`:

| Kind | Connection details |
| --- | --- |
| `IAMUser`, `IAMServiceAccount` | `access_key`, `secret_key` |
| `IAMAccessKey` | `access_key`; the secret key is the one you supply |
| `PrometheusBearerToken` | `attribute.token` |

MinIO shows a secret key only when it is created. Without
`writeConnectionSecretToRef` a generated one is lost.

An access key is not a secret: it is visible in `spec`, `status` and the
external name. Do not run the provider with `--debug` in production: Upjet then
logs the differences it finds, including the values of sensitive arguments.

## Resource coverage

All kinds live in the `minio.crossplane.io` group (cluster-scoped, legacy)
and `minio.m.crossplane.io` (namespaced, Crossplane v2 style).

The external name (`crossplane.io/external-name`) of every kind is the
Terraform ID given in the last column. Except for `IAMServiceAccount` and
`PrometheusBearerToken` it is derived from the arguments, so **an object that
already exists is adopted**: it is changed to match the spec, and deleted with
the managed resource. To only read an object, set
`managementPolicies: ["Observe"]` and the external name; the arguments can be
left out ([example](examples/namespaced/observe.yaml)).

| Kind | Terraform resource | External name (Terraform ID) |
| --- | --- | --- |
| `S3Bucket` | `minio_s3_bucket` | `<bucket>` |
| `S3BucketAnonymousAccess` | `minio_s3_bucket_anonymous_access` | `anonymous::<bucket>` |
| `S3BucketCORS` | `minio_s3_bucket_cors` | `<bucket>` |
| `S3BucketLifecycle` | `minio_s3_bucket_lifecycle` | `<bucket>` |
| `S3BucketNotification` | `minio_s3_bucket_notification` | `<bucket>\|<queue id>,...` |
| `S3BucketObjectLockConfiguration` | `minio_s3_bucket_object_lock_configuration` | `<bucket>` |
| `S3BucketPolicy` | `minio_s3_bucket_policy` | `<bucket>` |
| `S3BucketQuota` | `minio_s3_bucket_quota` | `<bucket>` |
| `S3BucketReplication` | `minio_s3_bucket_replication` | `<bucket>` |
| `S3BucketRetention` | `minio_s3_bucket_retention` | `<bucket>` |
| `S3BucketServerSideEncryption` | `minio_s3_bucket_server_side_encryption` | `<bucket>` |
| `S3BucketTags` | `minio_s3_bucket_tags` | `<bucket>` |
| `S3BucketVersioning` | `minio_s3_bucket_versioning` | `<bucket>` |
| `ILMPolicy` | `minio_ilm_policy` | `<bucket>` |
| `ILMTier` | `minio_ilm_tier` | `<name>` |
| `S3Object` | `minio_s3_object` | `<bucket_name>/<object_name>` |
| `S3ObjectLegalHold` | `minio_s3_object_legal_hold` | `<bucket>/<key>[#<version_id>]` |
| `S3ObjectRetention` | `minio_s3_object_retention` | `<bucket>/<key>[#<version_id>]` |
| `S3ObjectTags` | `minio_s3_object_tags` | `<bucket>/<key>` |
| `IAMUser` | `minio_iam_user` | `<name>` |
| `IAMGroup` | `minio_iam_group` | `<name>` |
| `IAMGroupMembership` | `minio_iam_group_membership` | `<group>` |
| `IAMGroupPolicy` | `minio_iam_group_policy` | `<group>:<name>` |
| `IAMGroupPolicyAttachment` | `minio_iam_group_policy_attachment` | `<group_name>/<policy_name>` |
| `IAMGroupUserAttachment` | `minio_iam_group_user_attachment` | `<group_name>/<user_name>` |
| `IAMPolicy` | `minio_iam_policy` | `<name>` |
| `IAMUserGroupMembership` | `minio_iam_user_group_membership` | `<user>` |
| `IAMUserPolicyAttachment` | `minio_iam_user_policy_attachment` | `<user_name>/<policy_name>` |
| `IAMLDAPGroupPolicyAttachment` | `minio_iam_ldap_group_policy_attachment` | `<group_dn>/<policy_name>` |
| `IAMLDAPUserPolicyAttachment` | `minio_iam_ldap_user_policy_attachment` | `<user_dn>/<policy_name>` |
| `IAMServiceAccount` | `minio_iam_service_account` | access key, generated by MinIO |
| `IAMAccessKey` | `minio_accesskey` | `<access_key>` |
| `IAMIdentityProviderLDAP` | `minio_iam_idp_ldap` | `ldap` (one per MinIO deployment) |
| `IAMIdentityProviderOpenID` | `minio_iam_idp_openid` | `<name>` |
| `IAMIdentityProviderPlugin` | `minio_iam_idp_plugin` | `identity_plugin` (one per MinIO deployment) |
| `IAMIdentityProviderTLS` | `minio_iam_idp_tls` | `identity_tls` (one per MinIO deployment) |
| `KMSKey` | `minio_kms_key` | `<key_id>` |
| `NotifyAMQP` | `minio_notify_amqp` | `<name>` |
| `NotifyElasticsearch` | `minio_notify_elasticsearch` | `<name>` |
| `NotifyKafka` | `minio_notify_kafka` | `<name>` |
| `NotifyMQTT` | `minio_notify_mqtt` | `<name>` |
| `NotifyMySQL` | `minio_notify_mysql` | `<name>` |
| `NotifyNATS` | `minio_notify_nats` | `<name>` |
| `NotifyNSQ` | `minio_notify_nsq` | `<name>` |
| `NotifyPostgreSQL` | `minio_notify_postgres` | `<name>` |
| `NotifyRedis` | `minio_notify_redis` | `<name>` |
| `NotifyWebhook` | `minio_notify_webhook` | `<name>` |
| `AuditKafka` | `minio_audit_kafka` | `<name>` |
| `AuditWebhook` | `minio_audit_webhook` | `<name>` |
| `LoggerWebhook` | `minio_logger_webhook` | `<name>` |
| `LambdaWebhook` | `minio_lambda_webhook` | `<name>` |
| `ServerConfig` | `minio_config` | `<key>` |
| `ServerConfigAPI` | `minio_server_config_api` | `api` (one per MinIO deployment) |
| `ServerConfigBatch` | `minio_server_config_batch` | `batch` (one per MinIO deployment) |
| `ServerConfigBrowser` | `minio_server_config_browser` | `browser` (one per MinIO deployment) |
| `ServerConfigCompression` | `minio_server_config_compression` | `compression` (one per MinIO deployment) |
| `ServerConfigDrive` | `minio_server_config_drive` | `drive` (one per MinIO deployment) |
| `ServerConfigEtcd` | `minio_server_config_etcd` | `etcd` (one per MinIO deployment) |
| `ServerConfigHeal` | `minio_server_config_heal` | `heal` (one per MinIO deployment) |
| `ServerConfigILM` | `minio_server_config_ilm` | `ilm` (one per MinIO deployment) |
| `ServerConfigPolicyPlugin` | `minio_server_config_policy_plugin` | `policy_plugin` (one per MinIO deployment) |
| `ServerConfigRegion` | `minio_server_config_region` | `region` (one per MinIO deployment) |
| `ServerConfigScanner` | `minio_server_config_scanner` | `scanner` (one per MinIO deployment) |
| `ServerConfigSite` | `minio_server_config_site` | `site` (one per MinIO deployment) |
| `ServerConfigStorageClass` | `minio_server_config_storage_class` | `storage_class` (one per MinIO deployment) |
| `SiteReplication` | `minio_site_replication` | `<name>` |
| `PrometheusBearerToken` | `minio_prometheus_bearer_token` | metric type, set on creation |

### Not generated

These resources of the Terraform provider run an operation once instead of
describing a state, which does not fit a controller that reconciles
continuously:

| Terraform resource | Reason |
| --- | --- |
| `minio_batch_job` | starts a batch job; the job disappears from the server once it is done and would be started again |
| `minio_bucket_metadata_import` | imports an archive of bucket settings once; it would fight with the resources that manage these settings |
| `minio_config_restore` | restores the server configuration from its history |
| `minio_iam_import` | imports an archive of IAM objects once; it would fight with the resources that manage these objects |
| `minio_pool_decommission` | starts to decommission a server pool, which cannot be undone once it is complete |
| `minio_pool_rebalance` | starts to rebalance the server pools |
| `minio_s3_incomplete_upload_cleanup` | removes incomplete uploads once; use abortIncompleteMultipartUpload of a lifecycle rule |
| `minio_service_action` | restarts, stops or freezes the server |

Data sources, actions, ephemeral and list resources are not managed resources
and are not generated either. These arguments are left out as well:

- the write-only arguments (`secret_wo`, ...): a sensitive argument is always
  read from a secret here;
- `bucket_prefix` and `name_prefix`: names are not generated;
- `source` of `S3Object`: it is a path on the provider's own filesystem, so it
  would let anyone who may create an `S3Object` read the files of the
  provider's pod. Use `content` or `contentBase64`;
- `user_credentials` of `NotifyNATS`: MinIO has no such setting.

### References

These arguments can be set directly or resolved from another managed resource
with `*Ref` / `*Selector` fields: `bucket` and `bucketName` → `S3Bucket`;
`user`, `userName`, `users` and `targetUser` → `IAMUser`; `group`, `groups` and
`groupName` → `IAMGroup`; `policyName` → `IAMPolicy`; `kmsKeyId` → `KMSKey`.

### Notes

- Verified against MinIO `RELEASE.2026-12-21T00-09-29Z` in a local cluster:
  creation, repair of changes made by hand, and deletion of buckets with
  versioning, encryption, lifecycle, quota, retention, policy, tags and
  notifications, of objects, and of users, groups, memberships, policies,
  attachments, service accounts and access keys; observation of existing
  objects. Not verified, because they need other systems: identity providers
  and LDAP attachments, replication, remote tiers, KMS keys, and the
  notification and log targets other than `NotifyWebhook`.
- A bucket that is not empty is only deleted with `forceDestroy: true`, which
  deletes all of its objects and their versions.
- Changing an argument that Terraform can only change by replacing the object
  (`bucket`, `name`, ...) is refused with an error instead of deleting and
  recreating the object.
- Some kinds manage the same setting and must not be combined for one object:
  `ILMPolicy` and `S3BucketLifecycle`; `S3BucketPolicy` and
  `S3BucketAnonymousAccess`; `S3BucketRetention` and
  `S3BucketObjectLockConfiguration`; `quota` of `S3Bucket` and
  `S3BucketQuota`; `tags` of `S3Bucket` and `S3BucketTags`;
  `IAMGroupMembership` or `IAMUserGroupMembership`, which own the complete
  list, and `IAMGroupUserAttachment`.
- A new notification or log target (`Notify*`, `Audit*`, `Logger*`, `Lambda*`)
  is active only after a restart of MinIO; `status.atProvider.restartRequired`
  tells. Until then an `S3BucketNotification` that uses it fails and is
  retried. The provider never restarts MinIO.
- The `ServerConfig*` kinds always exist on the server. Deleting one resets the
  setting to its default. `ServerConfigHeal` and `ServerConfigStorageClass`
  need an erasure-coded deployment.
- The content of an `S3Object` is uploaded when the spec changes; a change of
  the content in MinIO is not noticed.
- `KMSKey` needs an external KMS (KES); MinIO refuses to create keys with
  the built-in `MINIO_KMS_SECRET_KEY`.

## Development

```bash
make submodules   # initialize the build submodule
make generate     # regenerate APIs/controllers from the Terraform schema
make build        # build binaries and packages
make test         # unit tests
make run          # run the controller out-of-cluster against $KUBECONFIG
```

The Terraform provider runs embedded in the controller (upjet no-fork mode), so
no Terraform CLI is involved at runtime.
[`internal/tfprovider`](internal/tfprovider) adapts it: it drops the defaults
from the environment and makes a few errors read as "does not exist", because
upjet observes a resource before creating it, which Terraform never does.

To upgrade it, bump `TERRAFORM_PROVIDER_VERSION` in the [`Makefile`](Makefile)
and `github.com/aminueza/terraform-provider-minio/v3` in `go.mod` to the same
version and run `make generate`. Every new resource must be added to
`config/external_name.go` and `config/groups.go`, or excluded with a reason;
`go test ./config/...` fails until then.

## Releasing

Push a `v*` tag; the [`publish`](.github/workflows/publish.yml) workflow builds
the multi-arch package, pushes it to
`ghcr.io/stasian/crossplane-provider-minio` (and to
`xpkg.upbound.io/stasian` when the `XPKG_ACCESS_ID` / `XPKG_TOKEN` secrets are
set) and creates the GitHub release.

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/STASiAN/crossplane-provider-minio/issues).

## Licensing

crossplane-provider-minio is under the
[GNU Affero General Public License v3.0](LICENSE), because the embedded
[MinIO Terraform provider](https://github.com/aminueza/terraform-provider-minio)
is. Files with an Apache-2.0 header come from the Crossplane provider template
and keep that license.
