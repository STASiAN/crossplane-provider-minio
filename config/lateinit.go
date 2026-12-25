package config

import (
	"sort"

	"github.com/crossplane/upjet/v2/pkg/config"
)

// observedArguments lists the optional arguments that must not be copied from
// the observed object into spec.forProvider, where they would pin a value that
// something else is meant to change.
var observedArguments = map[string][]string{
	// Follows from access_type, and wins over it once it is set.
	"minio_s3_bucket_anonymous_access": {"policy"},
	// An S3BucketTags may manage them.
	tfBucket: {"tags"},
}

// outputAttributes lists the attributes that upstream declares as arguments
// although they only make sense as outputs.
var outputAttributes = map[string][]string{
	// Every upload changes them. In the spec, the old values would never
	// match the object again, and each reconciliation would upload it anew.
	"minio_s3_object": {"etag", "version_id"},
}

// ObservedValues applies observedArguments and outputAttributes.
func ObservedValues() config.ResourceOption {
	return func(r *config.Resource) {
		r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, observedArguments[r.Name]...)
		for _, attr := range outputAttributes[r.Name] {
			r.TerraformResource.Schema[attr].Optional = false
		}
	}
}

// NoLateInitOfExclusiveArguments keeps upjet from copying the observed value
// of a computed argument into spec.forProvider when the Terraform schema
// declares the argument mutually exclusive with another one (ConflictsWith or
// ExactlyOneOf, on either side), such as `queue_limit` and `queue_size` of an
// audit target. The provider reports both sides once the object exists, and a
// spec holding both would no longer be a valid configuration.
func NoLateInitOfExclusiveArguments() config.ResourceOption {
	return func(r *config.Resource) {
		if r.TerraformResource == nil {
			return
		}
		exclusive := map[string]bool{}
		for name, s := range r.TerraformResource.Schema {
			for _, other := range append(append([]string{}, s.ConflictsWith...), s.ExactlyOneOf...) {
				exclusive[name] = true
				exclusive[other] = true
			}
		}
		ignored := make([]string, 0, len(exclusive))
		for name := range exclusive {
			if s, ok := r.TerraformResource.Schema[name]; ok && s.Optional && s.Computed {
				ignored = append(ignored, name)
			}
		}
		sort.Strings(ignored)
		r.LateInitializer.IgnoredFields = append(r.LateInitializer.IgnoredFields, ignored...)
	}
}
