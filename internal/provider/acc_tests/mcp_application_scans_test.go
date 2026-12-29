package acc_tests

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func scanAppConfig(body string) string {
	return `
resource "hush_lua_scan_engine" "scans" {
  name         = "acc-app-scans"
  display_name = "Scans"
  script       = "function scan(text) return {} end"
}

resource "hush_mcp_application" "scans" {
  app_catalog_id = "datadog"
  display_name   = "acc-scans"
  url_label      = "US1"
  deployment_ids = ["` + mockDeploymentID + `"]
` + body + `}
`
}

func TestAccResourceMCPApplication_scans(t *testing.T) {
	const addr = "hush_mcp_application.scans"
	const scans = `
  scan {
    engine_id   = hush_lua_scan_engine.scans.id
    target_type = "app"
  }
  scan {
    engine_id   = "sce-builtin"
    target_type = "app"
    action      = "mask"
    fail_mode   = "closed"
  }
  scan {
    engine_id   = "sce-builtin"
    target_type = "tool"
    target      = "search"
    action      = "disable"
  }
  scan {
    engine_id   = "sce-builtin"
    target_type = "group"
    target      = "write"
    action      = "block"
  }
`
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      mcpAppsDestroyed("acc-scans"),
		Steps: []resource.TestStep{
			{
				Config: scanAppConfig(scans),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "scan.#", "4"),
					resource.TestCheckTypeSetElemAttrPair(addr, "scan.*.engine_id", "hush_lua_scan_engine.scans", "id"),
					resource.TestCheckTypeSetElemNestedAttrs(addr, "scan.*", map[string]string{
						"target_type": "app", "target": "", "action": "warn", "fail_mode": "open",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(addr, "scan.*", map[string]string{
						"engine_id": "sce-builtin", "target_type": "app", "action": "mask", "fail_mode": "closed",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(addr, "scan.*", map[string]string{
						"engine_id": "sce-builtin", "target_type": "tool", "target": "search", "action": "disable",
					}),
				),
			},
			{
				Config:   scanAppConfig(scans),
				PlanOnly: true,
			},
			// A changed scan is set again, and one that is gone is removed.
			{
				Config: scanAppConfig(`
  scan {
    engine_id   = "sce-builtin"
    target_type = "app"
    action      = "block"
  }
`) + `
data "hush_mcp_application" "scans" {
  id = hush_mcp_application.scans.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "scan.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(addr, "scan.*", map[string]string{
						"engine_id": "sce-builtin", "target_type": "app", "action": "block", "fail_mode": "open",
					}),
					resource.TestCheckTypeSetElemNestedAttrs("data."+addr, "scan.*", map[string]string{
						"engine_id": "sce-builtin", "target_type": "app", "action": "block",
					}),
				),
			},
			{
				Config: scanAppConfig(""),
				Check:  resource.TestCheckResourceAttr(addr, "scan.#", "0"),
			},
		},
	})
}

func TestAccResourceMCPApplication_scansRefused(t *testing.T) {
	scan := func(body string) string {
		return `
  scan {
    engine_id = "sce-builtin"
` + body + `
  }
`
	}
	for name, tc := range map[string]struct{ body, err string }{
		"two scans of a target by one engine": {
			scan(`target_type = "app"`) + scan(`target_type = "app"
    action = "block"`), `has more than one scan by engine sce-builtin`,
		},
		"app with a target": {scan(`target_type = "app"
    target = "x"`), `an 'app' scan takes no target`},
		"unknown group": {scan(`target_type = "group"
    target = "admin"`), `group "admin" is not one of`},
		"group without a target": {scan(`target_type = "group"`), `a 'group' scan needs a target`},
		"unknown tool": {scan(`target_type = "tool"
    target = "nope"`), `has no tool "nope"`},
		"unknown action": {scan(`target_type = "app"
    action = "drop"`), `expected scan.*action to be one of`},
	} {
		t.Run(name, func(t *testing.T) {
			resource.ParallelTest(t, resource.TestCase{
				ProviderFactories: providerFactories,
				Steps: []resource.TestStep{{
					Config:      scanAppConfig(tc.body),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(tc.err),
				}},
			})
		})
	}
}

// A refused scan leaves the application disabled: on create, on the update
// that enables it, and on the one that disables it.
func TestAccResourceMCPApplication_scansSetWhileDisabled(t *testing.T) {
	const addr = "hush_mcp_application.gated"
	config := func(enabled bool, secret, action string) string {
		return fmt.Sprintf(`
resource "hush_lua_scan_engine" "gated" {
  name         = "acc-app-gated"
  display_name = "Gated"
  script       = "function scan(text) return {} end"
}

resource "hush_mcp_application" "gated" {
  app_catalog_id = "slack"
  display_name   = "acc-gated"
  deployment_ids = [%q]
  client_id      = "cid"
  client_secret  = %q
  enabled        = %t

  scan {
    engine_id   = hush_lua_scan_engine.gated.id
    target_type = "app"
    action      = %q
  }
}
`, mockDeploymentID, secret, enabled, action)
	}
	refused := regexp.MustCompile(`does not support mask`)
	disabled := func() {
		heimdall.mu.Lock()
		defer heimdall.mu.Unlock()
		for _, app := range heimdall.apps {
			if app["display_name"] == "acc-gated" {
				if app["enabled"] != false {
					t.Error("the application is enabled without its scan")
				}
				return
			}
		}
		t.Error("the application does not exist")
	}
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      mcpAppsDestroyed("acc-gated"),
		Steps: []resource.TestStep{
			{
				Config:      config(true, "one", "mask"),
				ExpectError: refused,
			},
			{
				PreConfig: disabled,
				Config:    config(false, "one", "warn"),
				Check:     mcpAppSent(addr, "one"),
			},
			{
				Config:      config(true, "two", "mask"),
				ExpectError: refused,
			},
			// The secret the refused update didn't get to is sent now.
			{
				PreConfig: disabled,
				Config:    config(true, "two", "block"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "enabled", "true"),
					mcpAppSent(addr, "two"),
				),
			},
			{
				Config:      config(false, "two", "mask"),
				ExpectError: refused,
			},
			{
				PreConfig: disabled,
				Config:    config(false, "two", "warn"),
			},
		},
	})
}
