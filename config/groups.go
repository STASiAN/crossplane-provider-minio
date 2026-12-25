package config

import "github.com/crossplane/upjet/v2/pkg/config"

// kindMap places every resource in the root API group (minio.crossplane.io /
// minio.m.crossplane.io) with a fully descriptive kind, instead of upjet's
// default word-splitting which would produce groups like "s3" with kind
// "BucketPolicy" or "server" with kind "ConfigAPI".
var kindMap = map[string]string{
	"minio_s3_bucket":                           "S3Bucket",
	"minio_s3_bucket_anonymous_access":          "S3BucketAnonymousAccess",
	"minio_s3_bucket_cors":                      "S3BucketCORS",
	"minio_s3_bucket_lifecycle":                 "S3BucketLifecycle",
	"minio_s3_bucket_notification":              "S3BucketNotification",
	"minio_s3_bucket_object_lock_configuration": "S3BucketObjectLockConfiguration",
	"minio_s3_bucket_policy":                    "S3BucketPolicy",
	"minio_s3_bucket_quota":                     "S3BucketQuota",
	"minio_s3_bucket_replication":               "S3BucketReplication",
	"minio_s3_bucket_retention":                 "S3BucketRetention",
	"minio_s3_bucket_server_side_encryption":    "S3BucketServerSideEncryption",
	"minio_s3_bucket_tags":                      "S3BucketTags",
	"minio_s3_bucket_versioning":                "S3BucketVersioning",
	"minio_ilm_policy":                          "ILMPolicy",
	"minio_ilm_tier":                            "ILMTier",

	"minio_s3_object":            "S3Object",
	"minio_s3_object_legal_hold": "S3ObjectLegalHold",
	"minio_s3_object_retention":  "S3ObjectRetention",
	"minio_s3_object_tags":       "S3ObjectTags",

	"minio_iam_user":                         "IAMUser",
	"minio_iam_group":                        "IAMGroup",
	"minio_iam_group_membership":             "IAMGroupMembership",
	"minio_iam_group_policy":                 "IAMGroupPolicy",
	"minio_iam_group_policy_attachment":      "IAMGroupPolicyAttachment",
	"minio_iam_group_user_attachment":        "IAMGroupUserAttachment",
	"minio_iam_policy":                       "IAMPolicy",
	"minio_iam_user_group_membership":        "IAMUserGroupMembership",
	"minio_iam_user_policy_attachment":       "IAMUserPolicyAttachment",
	"minio_iam_ldap_group_policy_attachment": "IAMLDAPGroupPolicyAttachment",
	"minio_iam_ldap_user_policy_attachment":  "IAMLDAPUserPolicyAttachment",
	"minio_iam_service_account":              "IAMServiceAccount",
	"minio_accesskey":                        "IAMAccessKey",

	"minio_iam_idp_ldap":   "IAMIdentityProviderLDAP",
	"minio_iam_idp_openid": "IAMIdentityProviderOpenID",
	"minio_iam_idp_plugin": "IAMIdentityProviderPlugin",
	"minio_iam_idp_tls":    "IAMIdentityProviderTLS",

	"minio_kms_key": "KMSKey",

	"minio_notify_amqp":          "NotifyAMQP",
	"minio_notify_elasticsearch": "NotifyElasticsearch",
	"minio_notify_kafka":         "NotifyKafka",
	"minio_notify_mqtt":          "NotifyMQTT",
	"minio_notify_mysql":         "NotifyMySQL",
	"minio_notify_nats":          "NotifyNATS",
	"minio_notify_nsq":           "NotifyNSQ",
	"minio_notify_postgres":      "NotifyPostgreSQL",
	"minio_notify_redis":         "NotifyRedis",
	"minio_notify_webhook":       "NotifyWebhook",
	"minio_audit_kafka":          "AuditKafka",
	"minio_audit_webhook":        "AuditWebhook",
	"minio_logger_webhook":       "LoggerWebhook",
	"minio_lambda_webhook":       "LambdaWebhook",

	"minio_config":                      "ServerConfig",
	"minio_server_config_api":           "ServerConfigAPI",
	"minio_server_config_batch":         "ServerConfigBatch",
	"minio_server_config_browser":       "ServerConfigBrowser",
	"minio_server_config_compression":   "ServerConfigCompression",
	"minio_server_config_drive":         "ServerConfigDrive",
	"minio_server_config_etcd":          "ServerConfigEtcd",
	"minio_server_config_heal":          "ServerConfigHeal",
	"minio_server_config_ilm":           "ServerConfigILM",
	"minio_server_config_policy_plugin": "ServerConfigPolicyPlugin",
	"minio_server_config_region":        "ServerConfigRegion",
	"minio_server_config_scanner":       "ServerConfigScanner",
	"minio_server_config_site":          "ServerConfigSite",
	"minio_server_config_storage_class": "ServerConfigStorageClass",
	"minio_site_replication":            "SiteReplication",

	"minio_prometheus_bearer_token": "PrometheusBearerToken",
}

// GroupKindOverrides moves all resources into the root group with explicit
// kinds.
func GroupKindOverrides() config.ResourceOption {
	return func(r *config.Resource) {
		if k, ok := kindMap[r.Name]; ok {
			r.ShortGroup = ""
			r.Kind = k
		}
	}
}
