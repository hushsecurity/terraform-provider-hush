package cloudflare_access_privilege

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

// The request holds only each resources type's own fields, the list or the
// flag, and never a null or an empty list: the Hush API refuses a field of
// another type even as false or empty (HUSH-9555).
func TestExpandSendsOnlyOwnFields(t *testing.T) {
	cases := []struct {
		name     string
		grants   []any
		clientIP map[string]any
		want     string
	}{
		{
			"zones listed, in and not_in",
			[]any{grantRaw("allow", map[string]any{"type": "zones", "zones": []any{zone1}})},
			map[string]any{"in": []any{"10.0.0.0/8", "192.0.2.0/24"}, "not_in": []any{"10.0.0.1/32"}},
			`{"name":"n","grants":[{"effect":"allow","permission_groups":["Zone Read"],` +
				`"resources":{"type":"zones","zones":["` + zone1 + `"]}}],` +
				`"client_ip":{"in":["10.0.0.0/8","192.0.2.0/24"],"not_in":["10.0.0.1/32"]}}`,
		},
		{
			"all zones, all ips",
			[]any{grantRaw("allow", map[string]any{"type": "zones", "all_zones": true})},
			map[string]any{"all_ips": true},
			`{"name":"n","grants":[{"effect":"allow","permission_groups":["Zone Read"],` +
				`"resources":{"type":"zones","all_zones":true}}],"client_ip":{"all_ips":true}}`,
		},
		{
			"account and r2 with the default jurisdiction",
			[]any{
				grantRaw("allow", map[string]any{"type": "account"}),
				grantRaw("deny", map[string]any{"type": "r2_buckets", "buckets": []any{"photos", "exports"}}),
			},
			map[string]any{"all_ips": true, "not_in": []any{"10.0.0.0/8"}},
			`{"name":"n","grants":[` +
				`{"effect":"allow","permission_groups":["Zone Read"],"resources":{"type":"account"}},` +
				`{"effect":"deny","permission_groups":["Zone Read"],` +
				`"resources":{"type":"r2_buckets","buckets":["exports","photos"]}}],` +
				`"client_ip":{"not_in":["10.0.0.0/8"],"all_ips":true}}`,
		},
		{
			"all buckets in eu, all scripts",
			[]any{
				grantRaw("allow", map[string]any{"type": "r2_buckets", "all_buckets": true, "jurisdiction": "eu"}),
				grantRaw("allow", map[string]any{"type": "worker_scripts", "all_scripts": true}),
			},
			map[string]any{"all_ips": true},
			`{"name":"n","grants":[` +
				`{"effect":"allow","permission_groups":["Zone Read"],` +
				`"resources":{"type":"r2_buckets","all_buckets":true,"jurisdiction":"eu"}},` +
				`{"effect":"allow","permission_groups":["Zone Read"],` +
				`"resources":{"type":"worker_scripts","all_scripts":true}}],"client_ip":{"all_ips":true}}`,
		},
		{
			// Should it pass the plan check, the API refuses both.
			"a list next to its flag is sent, not dropped",
			[]any{grantRaw("allow", map[string]any{"type": "zones", "zones": []any{zone1}, "all_zones": true})},
			map[string]any{"in": []any{"10.0.0.0/8"}, "all_ips": true},
			`{"name":"n","grants":[{"effect":"allow","permission_groups":["Zone Read"],` +
				`"resources":{"type":"zones","zones":["` + zone1 + `"],"all_zones":true}}],` +
				`"client_ip":{"in":["10.0.0.0/8"],"all_ips":true}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, ResourceSchema(), map[string]any{
				"name":      "n",
				"grants":    tc.grants,
				"client_ip": []any{tc.clientIP},
			})
			got, err := json.Marshal(client.CreateCloudflareAccessPrivilegeInput{
				Name: "n", Grants: expandGrants(d), ClientIP: expandClientIP(d),
			})
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("got  %s\nwant %s", got, tc.want)
			}
		})
	}
}

func grantRaw(effect string, resources map[string]any) map[string]any {
	return map[string]any{
		"effect":            effect,
		"permission_groups": []any{"Zone Read"},
		"resources":         []any{resources},
	}
}
