package config

import (
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Terraform resources that other resources refer to by name.
const (
	tfBucket = "minio_s3_bucket"
	tfUser   = "minio_iam_user"
	tfGroup  = "minio_iam_group"
	tfPolicy = "minio_iam_policy"
	tfKMSKey = "minio_kms_key"
)

// commonReferences lists the arguments that hold the name (the external name)
// of the same kind of resource wherever they appear. Upjet generates a *Ref
// and a *Selector field (or *Refs and *Selector for lists) for each of them.
var commonReferences = map[string]string{
	argBucket:     tfBucket,
	"bucket_name": tfBucket,

	argUserName:   tfUser,
	"user":        tfUser,
	"users":       tfUser,
	"target_user": tfUser,

	argGroupName: tfGroup,
	"group":      tfGroup,
	"groups":     tfGroup,

	argPolicyName: tfPolicy,
	"kms_key_id":  tfKMSKey,
}

// noReferences lists the arguments that have the name of a common reference
// and another meaning.
var noReferences = map[string]map[string]bool{
	// The bucket itself.
	tfBucket: {argBucket: true},
	// A bucket of the remote storage.
	"minio_ilm_tier": {argBucket: true},
}

// references returns the references of the given resource: argument path to
// the Terraform resource it identifies.
func references(r *config.Resource) map[string]string {
	refs := map[string]string{}
	for arg, target := range commonReferences {
		if hasArgument(r.TerraformResource, arg) && !noReferences[r.Name][arg] {
			refs[arg] = target
		}
	}
	return refs
}

// hasArgument reports whether the (possibly nested) argument exists and can
// be set.
func hasArgument(res *schema.Resource, path string) bool {
	head, rest, nested := strings.Cut(path, ".")
	s, ok := res.Schema[head]
	if !ok {
		return false
	}
	if !nested {
		return s.Required || s.Optional
	}
	child, ok := s.Elem.(*schema.Resource)
	return ok && hasArgument(child, rest)
}

// References wires the name arguments of every resource to the resources they
// identify.
func References() config.ResourceOption {
	return func(r *config.Resource) {
		for arg, target := range references(r) {
			r.References[arg] = config.Reference{TerraformName: target}
		}
	}
}
