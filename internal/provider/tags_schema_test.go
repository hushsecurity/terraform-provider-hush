package provider

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Midgard takes tags on every credential type, so a new one must wire them in.
func TestTagsOnEveryCredentialAndPolicy(t *testing.T) {
	p := New("test")()
	for kind, m := range map[string]map[string]*schema.Resource{
		"resource": p.ResourcesMap, "data source": p.DataSourcesMap,
	} {
		found := 0
		for name, res := range m {
			if name != "hush_access_policy" && !strings.HasSuffix(name, "_access_credential") {
				continue
			}
			found++
			if _, ok := res.Schema["tags"]; !ok {
				t.Errorf("%s %s has no tags", kind, name)
			}
		}
		if found < 2 {
			t.Errorf("found %d %ss with tags to check", found, kind)
		}
	}
}
