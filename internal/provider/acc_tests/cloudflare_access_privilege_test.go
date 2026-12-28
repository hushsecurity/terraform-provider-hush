package acc_tests

import (
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hushsecurity/terraform-provider-hush/internal/testutil"
)

const (
	cfPriv  = "hush_cloudflare_access_privilege.test"
	cfZone1 = "0123456789abcdef0123456789abcdef"
	cfZone2 = "11111111111111111111111111111111"
	cfTag1  = "fedcba9876543210fedcba9876543210"
)

func init() {
	registerMockSetup(func(ms *testutil.MockServer) {
		// The published fixtures predate Cloudflare; the routes are SendGrid's.
		ms.AliasRoutes("access_privileges/sendgrid", "access_privileges/cloudflare")
		ms.OnOperation("access_privileges/cloudflare", testutil.OpCreate, cfPrivilegeHook)
		ms.OnOperation("access_privileges/cloudflare", testutil.OpUpdate, cfPrivilegeHook)
	})
}

// cfOwnFields lists each resources type's fields, with the GET's value for
// one not given.
var cfOwnFields = map[string]map[string]any{
	"account":        {},
	"zones":          {"zones": nil, "all_zones": false},
	"r2_buckets":     {"buckets": nil, "all_buckets": false, "jurisdiction": "default"},
	"worker_scripts": {"scripts": nil, "all_scripts": false},
}

var cfListFlag = map[string][2]string{
	"zones":          {"zones", "all_zones"},
	"r2_buckets":     {"buckets", "all_buckets"},
	"worker_scripts": {"scripts", "all_scripts"},
}

// cfPrivilegeHook copies the Hush API: it refuses a field of another type even
// as false or empty, an empty list, a list with its flag, or neither, and a
// null grants or client_ip. A PATCH replaces each whole, so a provider that
// left a stale field in a request fails here. It stores the GET's shape:
// sorted lists, and the own fields not given as null, false or "default".
func cfPrivilegeHook(_ testutil.Operation, obj map[string]any) *testutil.HookError {
	obj["type"] = "cloudflare"
	refuse := func(format string, args ...any) *testutil.HookError {
		return &testutil.HookError{Status: http.StatusUnprocessableEntity, Detail: fmt.Sprintf(format, args...)}
	}
	grants, ok := obj["grants"].([]any)
	if !ok || len(grants) == 0 {
		return refuse("grants cannot be null; a privilege needs at least one grant")
	}
	for i, g := range grants {
		grant := g.(map[string]any)
		sortStrings(grant, "permission_groups")
		res := grant["resources"].(map[string]any)
		typ, _ := res["type"].(string)
		own, ok := cfOwnFields[typ]
		if !ok {
			return refuse("grants.%d.resources: unknown type %q", i, typ)
		}
		for k, v := range res {
			if _, mine := own[k]; k != "type" && !mine && v != nil {
				return refuse("grants.%d.resources.%s: Extra inputs are not permitted", i, k)
			}
		}
		for k, v := range own {
			if res[k] == nil {
				res[k] = v
			}
		}
		if lf, ok := cfListFlag[typ]; ok {
			list, _ := res[lf[0]].([]any)
			if res[lf[0]] != nil && len(list) == 0 {
				return refuse("grants.%d.resources.%s: List should have at least 1 item", i, lf[0])
			}
			all, _ := res[lf[1]].(bool)
			if all == (res[lf[0]] != nil) {
				return refuse("grants.%d.resources: set either %s or %s", i, lf[0], lf[1])
			}
			sortStrings(res, lf[0])
		}
	}
	ip, ok := obj["client_ip"].(map[string]any)
	if !ok {
		return refuse(`client_ip cannot be null; set {"all_ips": true} for any address`)
	}
	in, _ := ip["in"].([]any)
	if ip["in"] != nil && len(in) == 0 {
		return refuse("client_ip.in: List should have at least 1 item")
	}
	if all, _ := ip["all_ips"].(bool); all == (ip["in"] != nil) {
		return refuse("client_ip: set either in or all_ips")
	}
	if ip["not_in"] == nil {
		ip["not_in"] = []any{}
	}
	if ip["all_ips"] == nil {
		ip["all_ips"] = false
	}
	sortStrings(ip, "in")
	sortStrings(ip, "not_in")
	return nil
}

func sortStrings(obj map[string]any, key string) {
	if list, ok := obj[key].([]any); ok {
		sort.Slice(list, func(i, j int) bool { return list[i].(string) < list[j].(string) })
	}
}

func TestAccResourceCloudflareAccessPrivilege(t *testing.T) {
	var id string
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("cloudflare_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				// the API sorts groups, zones and CIDRs; the sets show no change
				Config: cloudflareAccessPrivilege("test-cf-priv",
					cfGrant("allow", `"Zone Read", "DNS Write"`, `
      type  = "zones"
      zones = ["`+cfZone2+`", "`+cfZone1+`"]`)+
						cfGrant("allow", `"Workers Scripts Write"`, `
      type = "account"`), `
    in     = ["192.0.2.0/24", "10.0.0.0/8"]
    not_in = ["10.0.0.1/32"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(cfPriv, "id", regexp.MustCompile(`^apr-.+$`)),
					resource.TestCheckResourceAttr(cfPriv, "name", "test-cf-priv"),
					resource.TestCheckResourceAttr(cfPriv, "type", "cloudflare"),
					resource.TestCheckResourceAttr(cfPriv, "grants.#", "2"),
					resource.TestCheckResourceAttr(cfPriv, "grants.0.effect", "allow"),
					resource.TestCheckResourceAttr(cfPriv, "grants.0.permission_groups.#", "2"),
					resource.TestCheckTypeSetElemAttr(cfPriv, "grants.0.permission_groups.*", "DNS Write"),
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.type", "zones"),
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.zones.#", "2"),
					resource.TestCheckTypeSetElemAttr(cfPriv, "grants.0.resources.0.zones.*", cfZone1),
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.all_zones", "false"),
					resource.TestCheckResourceAttr(cfPriv, "grants.1.resources.0.type", "account"),
					resource.TestCheckResourceAttr(cfPriv, "client_ip.0.in.#", "2"),
					resource.TestCheckTypeSetElemAttr(cfPriv, "client_ip.0.not_in.*", "10.0.0.1/32"),
					resource.TestCheckResourceAttr(cfPriv, "client_ip.0.all_ips", "false"),
					recordID(cfPriv, &id),
				),
			},
			{
				// removing zones for all_zones, and not_in, leaves nothing stale
				Config: cloudflareAccessPrivilege("test-cf-priv",
					cfGrant("allow", `"Zone Read", "DNS Write"`, `
      type      = "zones"
      all_zones = true`)+
						cfGrant("allow", `"Workers Scripts Write"`, `
      type = "account"`), `
    in = ["192.0.2.0/24", "10.0.0.0/8"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.zones.#", "0"),
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.all_zones", "true"),
					resource.TestCheckResourceAttr(cfPriv, "client_ip.0.not_in.#", "0"),
					checkIDUnchanged(cfPriv, &id),
				),
			},
			{
				// another type in place, and from in to all_ips
				Config: cloudflareAccessPrivilege("test-cf-priv",
					cfGrant("allow", `"Workers R2 Storage Bucket Item Write"`, `
      type         = "r2_buckets"
      buckets      = ["photos", "exports"]
      jurisdiction = "eu"`)+
						cfGrant("allow", `"Workers Scripts Write"`, `
      type = "account"`), `
    all_ips = true
    not_in  = ["2001:db8::/32"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.type", "r2_buckets"),
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.all_zones", "false"),
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.buckets.#", "2"),
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.jurisdiction", "eu"),
					resource.TestCheckResourceAttr(cfPriv, "client_ip.0.in.#", "0"),
					resource.TestCheckResourceAttr(cfPriv, "client_ip.0.all_ips", "true"),
					resource.TestCheckResourceAttr(cfPriv, "client_ip.0.not_in.#", "1"),
					checkIDUnchanged(cfPriv, &id),
				),
			},
			{
				// a removed jurisdiction goes back to default, then plans nothing
				Config: cloudflareAccessPrivilege("test-cf-priv",
					cfGrant("allow", `"Workers R2 Storage Bucket Item Write"`, `
      type    = "r2_buckets"
      buckets = ["photos", "exports"]`)+
						cfGrant("allow", `"Workers Scripts Write"`, `
      type = "account"`), `
    all_ips = true
    not_in  = ["2001:db8::/32"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.jurisdiction", "default"),
					checkIDUnchanged(cfPriv, &id),
				),
			},
			{
				// a deny narrows an allow; scripts by flag, buckets by flag
				Config: cloudflareAccessPrivilege("test-cf-priv",
					cfGrant("allow", `"Individual Workers Editor"`, `
      type        = "worker_scripts"
      all_scripts = true`)+
						cfGrant("allow", `"Workers R2 Storage Bucket Item Read"`, `
      type        = "r2_buckets"
      all_buckets = true`)+
						cfGrant("deny", `"Individual Workers Editor"`, `
      type    = "worker_scripts"
      scripts = ["`+cfTag1+`"]`), `
    all_ips = true`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cfPriv, "grants.#", "3"),
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.all_scripts", "true"),
					resource.TestCheckResourceAttr(cfPriv, "grants.0.resources.0.jurisdiction", ""),
					resource.TestCheckResourceAttr(cfPriv, "grants.1.resources.0.all_buckets", "true"),
					resource.TestCheckResourceAttr(cfPriv, "grants.1.resources.0.buckets.#", "0"),
					resource.TestCheckResourceAttr(cfPriv, "grants.2.effect", "deny"),
					resource.TestCheckResourceAttr(cfPriv, "grants.2.resources.0.scripts.#", "1"),
					resource.TestCheckResourceAttr(cfPriv, "client_ip.0.not_in.#", "0"),
					checkIDUnchanged(cfPriv, &id),
				),
			},
			{
				ResourceName:      cfPriv,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceCloudflareAccessPrivilege_Validation(t *testing.T) {
	allZones := cfGrant("allow", `"DNS Read"`, `
      type      = "zones"
      all_zones = true`)
	anyIP := `
    all_ips = true`
	cases := []struct {
		config string
		err    string
	}{
		{cloudflareAccessPrivilege("bad", cfGrant("allow", `"DNS Read"`, `
      type = "zones"`), anyIP), `grants.0.resources: set zones, or all_zones = true for every zone`},
		{cloudflareAccessPrivilege("bad", cfGrant("allow", `"DNS Read"`, `
      type  = "zones"
      zones = []`), anyIP), `zones cannot be empty; set all_zones = true for every zone`},
		{cloudflareAccessPrivilege("bad", cfGrant("allow", `"DNS Read"`, `
      type      = "zones"
      zones     = ["`+cfZone1+`"]
      all_zones = true`), anyIP), `set zones or all_zones = true, not both`},
		{cloudflareAccessPrivilege("bad", cfGrant("allow", `"Pages Write"`, `
      type      = "account"
      all_zones = false`), anyIP), `all_zones applies only to type "zones"; remove it from a "account" grant`},
		{cloudflareAccessPrivilege("bad", cfGrant("allow", `"DNS Read"`, `
      type         = "zones"
      all_zones    = true
      jurisdiction = "default"`), anyIP), `jurisdiction applies only to type "r2_buckets"`},
		{cloudflareAccessPrivilege("bad", cfGrant("deny", `"DNS Read"`, `
      type      = "zones"
      all_zones = true`), anyIP), `no grant has effect "allow"`},
		{cloudflareAccessPrivilege("bad", cfGrant("allow", `"Workers R2 Storage Bucket Item Read"`, `
      type         = "r2_buckets"
      all_buckets  = true
      jurisdiction = "eu"`)+cfGrant("allow", `"Workers R2 Storage Bucket Item Read"`, `
      type        = "r2_buckets"
      buckets     = ["photos"]`), anyIP), `jurisdictions \[default eu\]; all r2_buckets grants share one`},
		{cloudflareAccessPrivilege("bad", cfGrant("allow", `"Individual Workers Editor"`, `
      type    = "worker_scripts"
      scripts = ["my-worker"]`), anyIP), `a script is the Worker's tag, 32 lowercase hex characters, not its name`},
		{cloudflareAccessPrivilege("bad", cfGrant("allow", `"DNS Read"`, `
      type  = "zones"
      zones = ["example.com"]`), anyIP), `a zone is its ID, 32 lowercase hex characters`},
		{cloudflareAccessPrivilege("bad", allZones, `
    not_in = ["10.0.0.0/8"]`), `client_ip: set in, or all_ips = true for every address`},
		{cloudflareAccessPrivilege("bad", allZones, `
    in = []`), `client_ip: in cannot be empty; set all_ips = true for every address`},
		{cloudflareAccessPrivilege("bad", allZones, `
    in = ["10.0.0.1"]`), `invalid CIDR "10.0.0.1"`},
		{cloudflareAccessPrivilege("bad", allZones, `
    in = ["0.0.0.0/0"]`), `covers every address, which Cloudflare refuses`},
		{cloudflareAccessPrivilege("bad", allZones, `
    in = ["10.0.0.1/8"]`), `use 10.0.0.0/8 for the network, or 10.0.0.1/32 for one address`},
		{cloudflareAccessPrivilege("bad", allZones, `
    in = ["2001:0DB8::/32"]`), `write "2001:0DB8::/32" as "2001:db8::/32"`},
		{cloudflareAccessPrivilege("bad", allZones, `
    in     = ["10.1.0.0/16"]
    not_in = ["10.0.0.0/8"]`), `in 10.1.0.0/16 is covered by not_in 10.0.0.0/8`},
		{cloudflareAccessPrivilege("bad", cfGrant("permit", `"DNS Read"`, `
      type      = "zones"
      all_zones = true`), anyIP), `expected grants.0.effect to be one of`},
	}
	steps := make([]resource.TestStep, len(cases))
	for i, tc := range cases {
		steps[i] = resource.TestStep{Config: tc.config, ExpectError: regexp.MustCompile(tc.err)}
	}
	resource.Test(t, resource.TestCase{ProviderFactories: providerFactories, Steps: steps})
}

func TestAccDataSourceCloudflareAccessPrivilege(t *testing.T) {
	const ds = "data.hush_cloudflare_access_privilege.test"
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("cloudflare_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				Config: cloudflareAccessPrivilege("test-cf-priv-ds",
					cfGrant("allow", `"Workers R2 Storage Bucket Item Read"`, `
      type         = "r2_buckets"
      buckets      = ["photos"]
      jurisdiction = "fedramp"`), `
    in = ["192.0.2.0/24"]`) + `
data "hush_cloudflare_access_privilege" "test" {
  id = hush_cloudflare_access_privilege.test.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(ds, "id", cfPriv, "id"),
					resource.TestCheckResourceAttr(ds, "name", "test-cf-priv-ds"),
					resource.TestCheckResourceAttr(ds, "type", "cloudflare"),
					resource.TestCheckResourceAttr(ds, "grants.0.resources.0.type", "r2_buckets"),
					resource.TestCheckResourceAttr(ds, "grants.0.resources.0.jurisdiction", "fedramp"),
					resource.TestCheckTypeSetElemAttr(ds, "grants.0.resources.0.buckets.*", "photos"),
					resource.TestCheckTypeSetElemAttr(ds, "client_ip.0.in.*", "192.0.2.0/24"),
				),
			},
		},
	})
}

// cloudflareAccessPrivilege renders a privilege with the given grants blocks
// and client_ip attributes.
func cloudflareAccessPrivilege(name, grants, clientIP string) string {
	return `
resource "hush_cloudflare_access_privilege" "test" {
  name = "` + name + `"
` + grants + `
  client_ip {` + clientIP + `
  }
}
`
}

// cfGrant renders one grants block.
func cfGrant(effect, groups, resources string) string {
	return `
  grants {
    effect            = "` + effect + `"
    permission_groups = [` + groups + `]
    resources {` + resources + `
    }
  }
`
}
