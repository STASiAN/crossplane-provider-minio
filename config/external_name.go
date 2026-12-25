package config

import (
	"context"
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
)

// Argument names the Terraform IDs are built from.
const (
	argBucket     = "bucket"
	argName       = "name"
	argKey        = "key"
	argVersionID  = "version_id"
	argAccessKey  = "access_key"
	argGroupName  = "group_name"
	argUserName   = "user_name"
	argPolicyName = "policy_name"
)

// anonymousAccessPrefix starts the ID of minio_s3_bucket_anonymous_access.
const anonymousAccessPrefix = "anonymous::"

// idFunc derives the Terraform ID of a resource from its parameters. It
// returns "", which stands for "not known yet", if one of them is missing,
// e.g. because a reference is not resolved.
type idFunc func(params map[string]any) string

// argsFunc is the inverse of idFunc: the arguments an ID stands for, or nil
// if it has another form.
type argsFunc func(id string) map[string]string

// deterministicID is the external name configuration of resources whose
// Terraform ID is built from their arguments only. The ID is derived from the
// parameters until the external name is known, so the first observation finds
// an existing object (and adopts it) or reports it missing, which leads to its
// creation. The external name is the Terraform ID afterwards.
//
// The other way round, the arguments that are not set are filled in from the
// external name. Many upstream Read functions look at the arguments and not at
// the ID, so an observe-only resource that has nothing but an external name
// would not find its object otherwise.
func deterministicID(id idFunc, args argsFunc) config.ExternalName {
	e := config.IdentifierFromProvider
	e.GetIDFn = func(_ context.Context, externalName string, params map[string]any, _ map[string]any) (string, error) {
		if externalName != "" {
			return externalName, nil
		}
		return id(params), nil
	}
	e.SetIdentifierArgumentFn = func(base map[string]any, externalName string) {
		if externalName == "" {
			return
		}
		for k, v := range args(externalName) {
			if str(base, k) == "" {
				base[k] = v
			}
		}
	}
	return e
}

// str returns the string parameter at key, or "" if it is not set.
func str(params map[string]any, key string) string {
	if v, ok := params[key].(string); ok {
		return v
	}
	return ""
}

// fromArg is the external name of a resource whose ID is one of its arguments.
func fromArg(arg string) config.ExternalName {
	return deterministicID(
		func(params map[string]any) string { return str(params, arg) },
		func(id string) map[string]string { return map[string]string{arg: id} },
	)
}

// fromPair is the external name of a resource whose ID is two arguments
// joined by sep. The first one never contains sep.
func fromPair(first, sep, second string) config.ExternalName {
	return deterministicID(
		func(params map[string]any) string {
			a, b := str(params, first), str(params, second)
			if a == "" || b == "" {
				return ""
			}
			return a + sep + b
		},
		func(id string) map[string]string {
			a, b, ok := strings.Cut(id, sep)
			if !ok || a == "" || b == "" {
				return nil
			}
			return map[string]string{first: a, second: b}
		},
	)
}

// fromDNPair is fromPair for an LDAP distinguished name and a policy joined
// by "/". Unlike the name of a policy attached to a DN, the DN is split at the
// last "/" because it may contain one.
func fromDNPair(dn, policy string) config.ExternalName {
	e := fromPair(dn, "/", policy)
	return deterministicID(
		func(params map[string]any) string {
			id, _ := e.GetIDFn(context.Background(), "", params, nil) //nolint:errcheck // never fails
			return id
		},
		func(id string) map[string]string {
			i := strings.LastIndex(id, "/")
			if i <= 0 || i == len(id)-1 {
				return nil
			}
			return map[string]string{dn: id[:i], policy: id[i+1:]}
		},
	)
}

// singleton is the external name of a server-wide setting: there is one per
// MinIO deployment and its ID is a constant.
func singleton(id string) config.ExternalName {
	return deterministicID(
		func(map[string]any) string { return id },
		func(string) map[string]string { return nil },
	)
}

// objectVersion mirrors the <bucket>/<key>[#<version_id>] ID of the settings
// of an object. A key that contains "#" always gets the separator.
func objectVersion() config.ExternalName {
	return deterministicID(
		func(params map[string]any) string {
			bucket, key, version := str(params, argBucket), str(params, argKey), str(params, argVersionID)
			switch {
			case bucket == "" || key == "":
				return ""
			case version != "" || strings.Contains(key, "#"):
				return bucket + "/" + key + "#" + version
			default:
				return bucket + "/" + key
			}
		},
		func(id string) map[string]string {
			bucket, key, ok := strings.Cut(id, "/")
			if !ok || bucket == "" || key == "" {
				return nil
			}
			args := map[string]string{argBucket: bucket, argKey: key}
			if i := strings.LastIndex(key, "#"); i >= 0 {
				args[argKey] = key[:i]
				if version := key[i+1:]; version != "" {
					args[argVersionID] = version
				}
			}
			return args
		},
	)
}

// anonymousAccess mirrors the anonymous::<bucket> ID.
func anonymousAccess() config.ExternalName {
	return deterministicID(
		func(params map[string]any) string {
			if b := str(params, argBucket); b != "" {
				return anonymousAccessPrefix + b
			}
			return ""
		},
		func(id string) map[string]string {
			return map[string]string{argBucket: strings.TrimPrefix(id, anonymousAccessPrefix)}
		},
	)
}

// bucketNotification mirrors the <bucket>|<queue id>,<queue id> ID. The queue
// IDs are required arguments (see requiredArguments). The part after the
// bucket cannot be turned back into queues, only the bucket can.
func bucketNotification() config.ExternalName {
	return deterministicID(
		func(params map[string]any) string {
			bucket := str(params, argBucket)
			queues, _ := params["queue"].([]any) //nolint:errcheck // nil if not set
			ids := make([]string, 0, len(queues))
			for _, q := range queues {
				if m, ok := q.(map[string]any); ok {
					ids = append(ids, str(m, "id"))
				}
			}
			if bucket == "" || len(ids) == 0 {
				return ""
			}
			return bucket + "|" + strings.Join(ids, ",")
		},
		func(id string) map[string]string {
			bucket, _, _ := strings.Cut(id, "|")
			return map[string]string{argBucket: bucket}
		},
	)
}

// ExternalNameConfigs contains all external name configurations for this
// provider. This map also acts as the include list: a Terraform resource that
// is not listed here is not generated (see ExcludedResources for those left
// out on purpose).
//
// The external name is always the Terraform ID. MinIO identifies nearly
// everything by name, so the ID is derived from the arguments and an existing
// object is adopted. The exceptions get their ID from the server or, for the
// Prometheus token, have nothing on the server to adopt.
var ExternalNameConfigs = map[string]config.ExternalName{
	// Buckets. The settings of a bucket have its name as their ID.
	"minio_s3_bucket":                           fromArg(argBucket),
	"minio_s3_bucket_anonymous_access":          anonymousAccess(),
	"minio_s3_bucket_cors":                      fromArg(argBucket),
	"minio_s3_bucket_lifecycle":                 fromArg(argBucket),
	"minio_s3_bucket_notification":              bucketNotification(),
	"minio_s3_bucket_object_lock_configuration": fromArg(argBucket),
	"minio_s3_bucket_policy":                    fromArg(argBucket),
	"minio_s3_bucket_quota":                     fromArg(argBucket),
	"minio_s3_bucket_replication":               fromArg(argBucket),
	"minio_s3_bucket_retention":                 fromArg(argBucket),
	"minio_s3_bucket_server_side_encryption":    fromArg(argBucket),
	"minio_s3_bucket_tags":                      fromArg(argBucket),
	"minio_s3_bucket_versioning":                fromArg(argBucket),
	"minio_ilm_policy":                          fromArg(argBucket),
	"minio_ilm_tier":                            fromArg(argName),

	// Objects.
	"minio_s3_object":            fromPair("bucket_name", "/", "object_name"),
	"minio_s3_object_legal_hold": objectVersion(),
	"minio_s3_object_retention":  objectVersion(),
	"minio_s3_object_tags":       fromPair(argBucket, "/", argKey),

	// IAM.
	"minio_iam_user":                         fromArg(argName),
	"minio_iam_group":                        fromArg(argName),
	"minio_iam_group_membership":             fromArg("group"),
	"minio_iam_group_policy":                 fromPair("group", ":", argName),
	"minio_iam_group_policy_attachment":      fromPair(argGroupName, "/", argPolicyName),
	"minio_iam_group_user_attachment":        fromPair(argGroupName, "/", argUserName),
	"minio_iam_policy":                       fromArg(argName),
	"minio_iam_user_group_membership":        fromArg("user"),
	"minio_iam_user_policy_attachment":       fromPair(argUserName, "/", argPolicyName),
	"minio_iam_ldap_group_policy_attachment": fromDNPair("group_dn", argPolicyName),
	"minio_iam_ldap_user_policy_attachment":  fromDNPair("user_dn", argPolicyName),
	// The access key, generated by MinIO.
	"minio_iam_service_account": config.IdentifierFromProvider,
	// The access key, given in the arguments.
	"minio_accesskey": fromArg(argAccessKey),

	// Identity providers.
	"minio_iam_idp_ldap":   singleton("ldap"),
	"minio_iam_idp_openid": fromArg(argName),
	"minio_iam_idp_plugin": singleton("identity_plugin"),
	"minio_iam_idp_tls":    singleton("identity_tls"),

	// Encryption keys.
	"minio_kms_key": fromArg("key_id"),

	// Targets of notifications, logs and Object Lambda.
	"minio_notify_amqp":          fromArg(argName),
	"minio_notify_elasticsearch": fromArg(argName),
	"minio_notify_kafka":         fromArg(argName),
	"minio_notify_mqtt":          fromArg(argName),
	"minio_notify_mysql":         fromArg(argName),
	"minio_notify_nats":          fromArg(argName),
	"minio_notify_nsq":           fromArg(argName),
	"minio_notify_postgres":      fromArg(argName),
	"minio_notify_redis":         fromArg(argName),
	"minio_notify_webhook":       fromArg(argName),
	"minio_audit_kafka":          fromArg(argName),
	"minio_audit_webhook":        fromArg(argName),
	"minio_logger_webhook":       fromArg(argName),
	"minio_lambda_webhook":       fromArg(argName),

	// Server configuration.
	"minio_config":                      fromArg(argKey),
	"minio_server_config_api":           singleton("api"),
	"minio_server_config_batch":         singleton("batch"),
	"minio_server_config_browser":       singleton("browser"),
	"minio_server_config_compression":   singleton("compression"),
	"minio_server_config_drive":         singleton("drive"),
	"minio_server_config_etcd":          singleton("etcd"),
	"minio_server_config_heal":          singleton("heal"),
	"minio_server_config_ilm":           singleton("ilm"),
	"minio_server_config_policy_plugin": singleton("policy_plugin"),
	"minio_server_config_region":        singleton("region"),
	"minio_server_config_scanner":       singleton("scanner"),
	"minio_server_config_site":          singleton("site"),
	"minio_server_config_storage_class": singleton("storage_class"),
	"minio_site_replication":            fromArg(argName),

	// The metric type. The token is signed by the provider and unknown to
	// MinIO, so a derived ID would read as an existing token without a value.
	"minio_prometheus_bearer_token": config.IdentifierFromProvider,
}

// ExcludedResources lists the Terraform resources that are left out on
// purpose, with the reason. All of them run an operation once instead of
// describing a state: there is nothing to observe and correct, and a
// controller, which unlike Terraform acts on its own, could run them again.
var ExcludedResources = map[string]string{
	"minio_batch_job":                    "starts a batch job; the job disappears from the server once it is done and would be started again",
	"minio_bucket_metadata_import":       "imports an archive of bucket settings once; it would fight with the resources that manage these settings",
	"minio_config_restore":               "restores the server configuration from its history",
	"minio_iam_import":                   "imports an archive of IAM objects once; it would fight with the resources that manage these objects",
	"minio_pool_decommission":            "starts to decommission a server pool, which cannot be undone once it is complete",
	"minio_pool_rebalance":               "starts to rebalance the server pools",
	"minio_s3_incomplete_upload_cleanup": "removes incomplete uploads once; use abortIncompleteMultipartUpload of a lifecycle rule",
	"minio_service_action":               "restarts, stops or freezes the server",
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
			// Upjet's default asynchronous mode reports a creation as
			// successful before the object exists: if the provider stops in
			// between, the generated keys of a service account are lost and a
			// second one is created. In synchronous mode the ID and the keys
			// are recorded as part of the creation, crossplane-runtime
			// refuses to repeat an unfinished one, and errors show up in the
			// Synced condition. The calls to MinIO are fast, so there is
			// nothing to gain from async.
			r.UseAsync = false
		}
	}
}

// ExternalNameConfigured returns the list of all resources whose external name
// is configured manually.
func ExternalNameConfigured() []string {
	l := make([]string, 0, len(ExternalNameConfigs))
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		l = append(l, name+"$")
	}
	return l
}
