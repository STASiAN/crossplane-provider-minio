// Package tfprovider embeds the MinIO Terraform provider.
//
// Upstream serves an SDKv2 provider muxed with a Plugin Framework one. All
// resources belong to the SDKv2 provider; the other one only adds actions,
// ephemeral resources and list resources, which have no counterpart in
// Crossplane, and is not used.
package tfprovider

import (
	"context"
	"strings"

	"github.com/aminueza/terraform-provider-minio/v3/minio"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// bucketNotification is the Terraform name of the bucket notification
// resource.
const bucketNotification = "minio_s3_bucket_notification"

// missingMessages lists the errors that stand for "does not exist" and that
// the Read function of the resource returns as an error. Terraform reads a
// resource only after it has created it; upjet observes it first, so the
// error would block the creation, and later on the deletion.
var missingMessages = map[string]string{
	"minio_config":              "there is no target",
	"minio_s3_bucket_lifecycle": "The specified bucket does not exist",
	"minio_s3_object":           "The specified bucket does not exist",
}

// SDK returns a new, unconfigured instance of the MinIO SDKv2 provider.
func SDK() *schema.Provider {
	p := minio.Provider()
	withoutEnvironment(p.Schema)
	for name, message := range missingMessages {
		if r, ok := p.ResourcesMap[name]; ok {
			withErrorAsMissing(r, message)
		}
	}
	if r, ok := p.ResourcesMap[bucketNotification]; ok {
		withEmptyQueueAsMissing(r)
	}
	return p
}

// withoutEnvironment removes the defaults that upstream takes from the MINIO_*
// environment variables. They would be those of the provider's pod, and a
// ProviderConfig that leaves an attribute out would get them: with its own
// minio_server it could send the credentials of the pod to a host of its
// choosing. The attributes have their documented defaults in
// internal/clients.
func withoutEnvironment(s map[string]*schema.Schema) {
	for _, attr := range s {
		attr.DefaultFunc = nil
		if child, ok := attr.Elem.(*schema.Resource); ok {
			withoutEnvironment(child.Schema)
		}
	}
}

// withErrorAsMissing makes a resource whose Read fails with the message read
// as missing.
func withErrorAsMissing(r *schema.Resource, message string) {
	read := r.ReadContext
	r.ReadContext = func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		diags := read(ctx, d, meta)
		for _, e := range diags {
			if e.Severity == diag.Error && strings.Contains(e.Summary+" "+e.Detail, message) {
				d.SetId("")
				return nil
			}
		}
		return diags
	}
}

// withEmptyQueueAsMissing makes a bucket notification without any of its
// queues read as missing. Upstream reports it as existing as long as the
// bucket does, so an observe-only resource would be ready without a
// notification.
func withEmptyQueueAsMissing(r *schema.Resource) {
	read := r.ReadContext
	r.ReadContext = func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		diags := read(ctx, d, meta)
		if diags.HasError() || d.Id() == "" {
			return diags
		}
		if queues, ok := d.Get("queue").([]any); ok && len(queues) == 0 {
			d.SetId("")
		}
		return diags
	}
}
