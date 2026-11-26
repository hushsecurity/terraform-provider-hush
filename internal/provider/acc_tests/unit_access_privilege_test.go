package acc_tests

import (
	"net/http"
	"regexp"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hushsecurity/terraform-provider-hush/internal/testutil"
)

const (
	unitPriv = "hush_unit_access_privilege.test"
	unitIP1  = "203.0.113.7"
	unitIP2  = "198.51.100.9"
)

func init() {
	registerMockSetup(func(ms *testutil.MockServer) {
		// The published fixtures predate Unit; the routes are SendGrid's.
		ms.AliasRoutes("access_privileges/sendgrid", "access_privileges/unit")
		ms.OnOperation("access_privileges/unit", testutil.OpCreate, unitPrivilegeHook)
		ms.OnOperation("access_privileges/unit", testutil.OpUpdate, unitPrivilegeHook)
	})
}

// unitPrivilegeHook copies the Hush API: it sorts scopes, source_ips and
// resources, stores every address or resource as a null list, and refuses a
// privilege with neither source_ips nor its flag. The mock merges a PATCH into
// what it stored, so a sent list beats an old flag.
func unitPrivilegeHook(_ testutil.Operation, obj map[string]any) *testutil.HookError {
	obj["type"] = "unit"
	sortStrings := func(v any) {
		if list, ok := v.([]any); ok {
			sort.Slice(list, func(i, j int) bool { return list[i].(string) < list[j].(string) })
		}
	}
	sortStrings(obj["scopes"])
	ips, hasIPs := obj["source_ips"].([]any)
	all, _ := obj["all_source_ips"].(bool)
	switch {
	case hasIPs && len(ips) > 0:
		sortStrings(ips)
		obj["all_source_ips"] = false
	case all:
		obj["source_ips"] = nil
	default:
		return &testutil.HookError{Status: http.StatusUnprocessableEntity,
			Detail: "source_ips is required; set all_source_ips to allow any address"}
	}
	if resources, ok := obj["resources"].([]any); ok && len(resources) > 0 {
		for _, r := range resources {
			sortStrings(r.(map[string]any)["ids"])
		}
		sort.Slice(resources, func(i, j int) bool {
			return resources[i].(map[string]any)["type"].(string) <
				resources[j].(map[string]any)["type"].(string)
		})
		obj["all_resources"] = false
	} else {
		obj["resources"] = nil
		obj["all_resources"] = true
	}
	return nil
}

func TestAccResourceUnitAccessPrivilege(t *testing.T) {
	var id string
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("unit_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				Config: unitAccessPrivilege("test-unit-priv", `["customers"]`, `all_source_ips = true`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(unitPriv, "id", regexp.MustCompile(`^apr-.+$`)),
					resource.TestCheckResourceAttr(unitPriv, "name", "test-unit-priv"),
					resource.TestCheckResourceAttr(unitPriv, "type", "unit"),
					resource.TestCheckResourceAttr(unitPriv, "scopes.#", "1"),
					resource.TestCheckTypeSetElemAttr(unitPriv, "scopes.*", "customers"),
					resource.TestCheckResourceAttr(unitPriv, "source_ips.#", "0"),
					resource.TestCheckResourceAttr(unitPriv, "all_source_ips", "true"),
					recordID(unitPriv, &id),
				),
			},
			{
				// from every address to a list, in one request; the API sorts
				// both sets, which the sets ignore
				Config: unitAccessPrivilege("test-unit-priv", `["events", "customers"]`,
					`source_ips = ["`+unitIP1+`", "`+unitIP2+`"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unitPriv, "scopes.#", "2"),
					resource.TestCheckResourceAttr(unitPriv, "source_ips.#", "2"),
					resource.TestCheckTypeSetElemAttr(unitPriv, "source_ips.*", unitIP1),
					resource.TestCheckTypeSetElemAttr(unitPriv, "source_ips.*", unitIP2),
					resource.TestCheckResourceAttr(unitPriv, "all_source_ips", "false"),
					checkIDUnchanged(unitPriv, &id),
				),
			},
			{
				// another order is no change
				Config: unitAccessPrivilege("test-unit-priv", `["customers", "events"]`,
					`source_ips = ["`+unitIP2+`", "`+unitIP1+`"]`),
				PlanOnly: true,
			},
			{
				// back to every address
				Config: unitAccessPrivilege("test-unit-priv", `["customers"]`, `all_source_ips = true`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unitPriv, "scopes.#", "1"),
					resource.TestCheckResourceAttr(unitPriv, "source_ips.#", "0"),
					resource.TestCheckResourceAttr(unitPriv, "all_source_ips", "true"),
					checkIDUnchanged(unitPriv, &id),
				),
			},
			{
				ResourceName:      unitPriv,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// unitResources is the account and card restriction the tests send, in an order
// the API sorts.
const unitResources = `all_source_ips = true
  resources {
    type = "card"
    ids  = ["630"]
  }
  resources {
    type = "account"
    ids  = ["10001", "10000"]
  }`

func TestAccResourceUnitAccessPrivilege_Resources(t *testing.T) {
	var id string
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("unit_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				Config: unitAccessPrivilege("test-unit-priv-res", `["accounts"]`, unitResources),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unitPriv, "resources.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(unitPriv, "resources.*",
						map[string]string{"type": "account", "ids.#": "2"}),
					resource.TestCheckTypeSetElemNestedAttrs(unitPriv, "resources.*",
						map[string]string{"type": "card", "ids.#": "1"}),
					resource.TestCheckResourceAttr(unitPriv, "all_resources", "false"),
					recordID(unitPriv, &id),
				),
			},
			{
				// the API sorted blocks and ids, which the sets ignore
				Config:   unitAccessPrivilege("test-unit-priv-res", `["accounts"]`, unitResources),
				PlanOnly: true,
			},
			{
				// a removed restriction is sent as all_resources
				Config: unitAccessPrivilege("test-unit-priv-res", `["accounts"]`, `all_source_ips = true`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unitPriv, "resources.#", "0"),
					resource.TestCheckResourceAttr(unitPriv, "all_resources", "true"),
					checkIDUnchanged(unitPriv, &id),
				),
			},
			{
				ResourceName:      unitPriv,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceUnitAccessPrivilege_Import(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("unit_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				Config: unitAccessPrivilege("test-unit-priv-import", `["customers", "events"]`,
					`source_ips = ["`+unitIP1+`"]`),
			},
			{
				ResourceName:      unitPriv,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceUnitAccessPrivilege_Validation(t *testing.T) {
	const name = "test-unit-priv-bad"
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				// a missing value never means every address
				Config:      unitAccessPrivilege(name, `["customers"]`, ``),
				ExpectError: regexp.MustCompile(`source_ips is required; set all_source_ips = true`),
			},
			{
				Config:      unitAccessPrivilege(name, `["customers"]`, `all_source_ips = false`),
				ExpectError: regexp.MustCompile(`source_ips is required; set all_source_ips = true`),
			},
			{
				Config: unitAccessPrivilege(name, `["customers"]`,
					`source_ips = ["`+unitIP1+`"]`+"\n"+`all_source_ips = true`),
				ExpectError: regexp.MustCompile(`set source_ips or all_source_ips, not both`),
			},
			{
				Config:      unitAccessPrivilege(name, `["customers"]`, `source_ips = []`),
				ExpectError: regexp.MustCompile(`source_ips cannot be empty`),
			},
			{
				Config: unitAccessPrivilege(name, `["accounts"]`, `all_source_ips = true
  resources {
    type = "account"
    ids  = ["1"]
  }
  resources {
    type = "account"
    ids  = ["2"]
  }`),
				ExpectError: regexp.MustCompile(`"account" is listed twice`),
			},
			{
				// Unit reads an empty list as no restriction at all
				Config: unitAccessPrivilege(name, `["accounts"]`, `all_source_ips = true
  resources {
    type = "account"
    ids  = []
  }`),
				ExpectError: regexp.MustCompile(`Not enough list items`),
			},
			{
				Config: unitAccessPrivilege(name, `["accounts"]`, `all_source_ips = true
  resources {
    type = "customer"
    ids  = ["1"]
  }`),
				ExpectError: regexp.MustCompile(`expected resources.0.type to be one of`),
			},
			{
				Config: unitAccessPrivilege(name, `["accounts"]`, `all_source_ips = true
  resources {
    type = "account"
    ids  = ["acc-1"]
  }`),
				ExpectError: regexp.MustCompile(`must be a Unit id`),
			},
			{
				Config:      unitAccessPrivilege(name, `[]`, `all_source_ips = true`),
				ExpectError: regexp.MustCompile(`Not enough list items`),
			},
		},
	})
}

// The data source reads back what the API stored, so it shows an update was sent.
func TestAccDataSourceUnitAccessPrivilege(t *testing.T) {
	const data = "data.hush_unit_access_privilege.test"
	dataSource := `
data "hush_unit_access_privilege" "test" {
  id = hush_unit_access_privilege.test.id
}
`
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("unit_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				Config: unitAccessPrivilege("test-unit-priv-ds", `["customers"]`,
					`source_ips = ["`+unitIP1+`"]`) + dataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(data, "name", "test-unit-priv-ds"),
					resource.TestCheckResourceAttr(data, "type", "unit"),
					resource.TestCheckTypeSetElemAttr(data, "source_ips.*", unitIP1),
					resource.TestCheckResourceAttr(data, "all_source_ips", "false"),
					resource.TestCheckResourceAttr(data, "resources.#", "0"),
					resource.TestCheckResourceAttr(data, "all_resources", "true"),
				),
			},
			{
				Config: unitAccessPrivilege("test-unit-priv-ds", `["customers"]`,
					unitResources) + dataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(data, "source_ips.#", "0"),
					resource.TestCheckResourceAttr(data, "all_source_ips", "true"),
					resource.TestCheckResourceAttr(data, "resources.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(data, "resources.*",
						map[string]string{"type": "account", "ids.#": "2"}),
					resource.TestCheckResourceAttr(data, "all_resources", "false"),
				),
			},
			{
				// a removed restriction reaches the API
				Config: unitAccessPrivilege("test-unit-priv-ds", `["customers"]`,
					`all_source_ips = true`) + dataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(data, "resources.#", "0"),
					resource.TestCheckResourceAttr(data, "all_resources", "true"),
				),
			},
		},
	})
}

// unitAccessPrivilege renders a privilege with the given scopes and source
// address attributes.
func unitAccessPrivilege(name, scopes, sourceIPs string) string {
	return `
resource "hush_unit_access_privilege" "test" {
  name   = "` + name + `"
  scopes = ` + scopes + `
  ` + sourceIPs + `
}
`
}
