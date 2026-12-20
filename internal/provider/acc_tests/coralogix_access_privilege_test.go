package acc_tests

import (
	"maps"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hushsecurity/terraform-provider-hush/internal/testutil"
)

const (
	cxPriv        = "hush_coralogix_access_privilege.test"
	cxMetricsRead = "metrics.data-api#high:ReadData"
	cxLogsRead    = "logs.data-api#high:ReadData"
)

// cxPrivStored holds, per privilege id, a copy of what the mock last stored: the
// mock merges a PATCH before the hooks run, and a refused one changes nothing.
var cxPrivStored sync.Map

func init() {
	registerMockSetup(func(ms *testutil.MockServer) {
		// The published fixtures predate Coralogix; the routes are SendGrid's.
		ms.AliasRoutes("access_privileges/sendgrid", "access_privileges/coralogix")
		ms.OnOperation("access_privileges/coralogix", testutil.OpCreate, coralogixPrivilegeHook)
		ms.OnOperation("access_privileges/coralogix", testutil.OpUpdate, coralogixPrivilegeHook)
	})
}

// coralogixPrivilegeHook copies the Hush API: it sorts each list in any case,
// stores an empty one as null, and refuses a name listed twice in any case or a
// privilege with no name at all. A null in a PATCH clears a list; a list left
// out keeps what was stored.
func coralogixPrivilegeHook(op testutil.Operation, obj map[string]any) *testutil.HookError {
	obj["type"] = "coralogix"
	id, _ := obj["id"].(string)
	refuse := func(detail string) *testutil.HookError {
		if prev, ok := cxPrivStored.Load(id); ok && op == testutil.OpUpdate {
			clear(obj)
			maps.Copy(obj, prev.(map[string]any))
		}
		return &testutil.HookError{Status: http.StatusUnprocessableEntity, Detail: detail}
	}
	for _, k := range []string{"presets", "permissions"} {
		list, _ := obj[k].([]any)
		if len(list) == 0 {
			obj[k] = nil
			continue
		}
		seen := map[string]bool{}
		for _, v := range list {
			folded := strings.ToLower(v.(string))
			if seen[folded] {
				return refuse("list each name once, in any case")
			}
			seen[folded] = true
		}
		sort.Slice(list, func(i, j int) bool {
			return strings.ToLower(list[i].(string)) < strings.ToLower(list[j].(string))
		})
	}
	if obj["presets"] == nil && obj["permissions"] == nil {
		return refuse("At least one preset or permission is required.")
	}
	cxPrivStored.Store(id, maps.Clone(obj))
	return nil
}

func TestAccResourceCoralogixAccessPrivilege(t *testing.T) {
	var id string
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("coralogix_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				Config: coralogixAccessPrivilege("test-cx-priv", `presets = ["SendData"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(cxPriv, "id", regexp.MustCompile(`^apr-.+$`)),
					resource.TestCheckResourceAttr(cxPriv, "name", "test-cx-priv"),
					resource.TestCheckResourceAttr(cxPriv, "type", "coralogix"),
					resource.TestCheckResourceAttr(cxPriv, "presets.#", "1"),
					resource.TestCheckTypeSetElemAttr(cxPriv, "presets.*", "SendData"),
					resource.TestCheckResourceAttr(cxPriv, "permissions.#", "0"),
					recordID(cxPriv, &id),
				),
			},
			{
				// from presets to permissions in one request: the removed
				// presets go as null, or the API would keep them
				Config: coralogixAccessPrivilege("test-cx-priv",
					`permissions = ["`+cxMetricsRead+`", "`+cxLogsRead+`"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cxPriv, "presets.#", "0"),
					resource.TestCheckResourceAttr(cxPriv, "permissions.#", "2"),
					resource.TestCheckTypeSetElemAttr(cxPriv, "permissions.*", cxMetricsRead),
					resource.TestCheckTypeSetElemAttr(cxPriv, "permissions.*", cxLogsRead),
					checkIDUnchanged(cxPriv, &id),
				),
			},
			{
				// the API sorted the names, which the set ignores
				Config: coralogixAccessPrivilege("test-cx-priv",
					`permissions = ["`+cxLogsRead+`", "`+cxMetricsRead+`"]`),
				PlanOnly: true,
			},
			{
				Config: coralogixAccessPrivilege("test-cx-priv",
					`presets = ["DataQuerying"]`+"\n"+`permissions = ["`+cxMetricsRead+`"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cxPriv, "presets.#", "1"),
					resource.TestCheckTypeSetElemAttr(cxPriv, "presets.*", "DataQuerying"),
					resource.TestCheckResourceAttr(cxPriv, "permissions.#", "1"),
					checkIDUnchanged(cxPriv, &id),
				),
			},
			{
				// removing one list clears it
				Config: coralogixAccessPrivilege("test-cx-priv", `presets = ["DataQuerying"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cxPriv, "presets.#", "1"),
					resource.TestCheckResourceAttr(cxPriv, "permissions.#", "0"),
					checkIDUnchanged(cxPriv, &id),
				),
			},
			{
				Config:   coralogixAccessPrivilege("test-cx-priv", `presets = ["DataQuerying"]`),
				PlanOnly: true,
			},
			{
				// an empty list is the same as none
				Config: coralogixAccessPrivilege("test-cx-priv",
					`presets = ["DataQuerying"]`+"\n"+`permissions = []`),
				PlanOnly: true,
			},
			{
				ResourceName:      cxPriv,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceCoralogixAccessPrivilege_Import(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("coralogix_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				Config: coralogixAccessPrivilege("test-cx-priv-import",
					`presets = ["DataQuerying"]`+"\n"+`permissions = ["`+cxMetricsRead+`", "`+cxLogsRead+`"]`),
			},
			{
				ResourceName:      cxPriv,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceCoralogixAccessPrivilege_Validation(t *testing.T) {
	const name = "test-cx-priv-bad"
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config:      coralogixAccessPrivilege(name, ``),
				ExpectError: regexp.MustCompile(`set at least one preset or permission`),
			},
			{
				Config:      coralogixAccessPrivilege(name, `presets = []`+"\n"+`permissions = []`),
				ExpectError: regexp.MustCompile(`set at least one preset or permission`),
			},
			{
				Config:      coralogixAccessPrivilege(name, `presets = ["DataQuerying", "dataquerying"]`),
				ExpectError: regexp.MustCompile(`presets: list each name once, in any case`),
			},
			{
				Config:      coralogixAccessPrivilege(name, `permissions = [" `+cxMetricsRead+`"]`),
				ExpectError: regexp.MustCompile(`must not have leading or trailing whitespace`),
			},
			{
				Config:      coralogixAccessPrivilege(name, `presets = [""]`),
				ExpectError: regexp.MustCompile(`must be 1 to 255 characters, got 0`),
			},
		},
	})
}

// The data source reads back what the API stored, so it shows an update was sent.
func TestAccDataSourceCoralogixAccessPrivilege(t *testing.T) {
	const data = "data.hush_coralogix_access_privilege.test"
	dataSource := `
data "hush_coralogix_access_privilege" "test" {
  id = hush_coralogix_access_privilege.test.id
}
`
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("coralogix_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				Config: coralogixAccessPrivilege("test-cx-priv-ds",
					`presets = ["DataQuerying"]`+"\n"+`permissions = ["`+cxMetricsRead+`"]`) + dataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(data, "name", "test-cx-priv-ds"),
					resource.TestCheckResourceAttr(data, "type", "coralogix"),
					resource.TestCheckTypeSetElemAttr(data, "presets.*", "DataQuerying"),
					resource.TestCheckTypeSetElemAttr(data, "permissions.*", cxMetricsRead),
				),
			},
			{
				// a removed list reaches the API
				Config: coralogixAccessPrivilege("test-cx-priv-ds",
					`permissions = ["`+cxMetricsRead+`"]`) + dataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(data, "presets.#", "0"),
					resource.TestCheckResourceAttr(data, "permissions.#", "1"),
				),
			},
		},
	})
}

// coralogixAccessPrivilege renders a privilege with the given grant attributes.
func coralogixAccessPrivilege(name, grant string) string {
	return `
resource "hush_coralogix_access_privilege" "test" {
  name = "` + name + `"
  ` + grant + `
}
`
}
