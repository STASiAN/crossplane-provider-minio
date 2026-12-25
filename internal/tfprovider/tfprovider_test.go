package tfprovider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestSDKTakesNothingFromTheEnvironment(t *testing.T) {
	var check func(path string, s map[string]*schema.Schema)
	check = func(path string, s map[string]*schema.Schema) {
		for name, attr := range s {
			if attr.DefaultFunc != nil {
				t.Errorf("%s%s has a default from the environment", path, name)
			}
			if child, ok := attr.Elem.(*schema.Resource); ok {
				check(path+name+".", child.Schema)
			}
		}
	}
	check("", SDK().Schema)
}

func TestWrappedResourcesExist(t *testing.T) {
	resources := SDK().ResourcesMap
	for name := range missingMessages {
		if _, ok := resources[name]; !ok {
			t.Errorf("%s is wrapped and does not exist", name)
		}
	}
	if _, ok := resources[bucketNotification]; !ok {
		t.Errorf("%s is wrapped and does not exist", bucketNotification)
	}
}

func TestReadWrappers(t *testing.T) {
	const gone = "no such thing"
	queue := []any{map[string]any{"id": "q"}}
	cases := map[string]struct {
		wrap    func(r *schema.Resource)
		diags   diag.Diagnostics
		queue   []any
		exists  bool
		wantErr bool
	}{
		"ErrorIsMissing":  {wrap: errorWrapper(gone), diags: diag.Errorf("reading x: %s", gone)},
		"OtherErrorStays": {wrap: errorWrapper(gone), diags: diag.Errorf("access denied"), exists: true, wantErr: true},
		"NoError":         {wrap: errorWrapper(gone), exists: true},
		"NoQueue":         {wrap: withEmptyQueueAsMissing},
		"NoQueueAndError": {wrap: withEmptyQueueAsMissing, diags: diag.Errorf("access denied"), exists: true, wantErr: true},
		"Queue":           {wrap: withEmptyQueueAsMissing, queue: queue, exists: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r := &schema.Resource{
				Schema: map[string]*schema.Schema{
					"queue": {Type: schema.TypeList, Optional: true, Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{"id": {Type: schema.TypeString, Optional: true}},
					}},
				},
				ReadContext: func(context.Context, *schema.ResourceData, any) diag.Diagnostics { return tc.diags },
			}
			tc.wrap(r)
			d := schema.TestResourceDataRaw(t, r.Schema, map[string]any{"queue": tc.queue})
			d.SetId("x")
			if got := r.ReadContext(context.Background(), d, nil).HasError(); got != tc.wantErr {
				t.Errorf("got error %t, want %t", got, tc.wantErr)
			}
			if got := d.Id() != ""; got != tc.exists {
				t.Errorf("got exists %t, want %t", got, tc.exists)
			}
		})
	}
}

func errorWrapper(message string) func(r *schema.Resource) {
	return func(r *schema.Resource) { withErrorAsMissing(r, message) }
}
