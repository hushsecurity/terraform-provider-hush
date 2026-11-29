package acc_tests

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func scanAppConfig(body string) string {
	return `
resource "hush_mcp_application" "scans" {
  app_catalog_id = "datadog"
  display_name   = "acc-scans"
  url_label      = "US1"
  deployment_ids = ["` + mockDeploymentID + `"]
` + body + `}
`
}

// scans are an app-wide built-in scan, the same engine disabled on one tool,
// and a Lua engine of the organization's on another tool.
const scans = `
  scan {
    type        = "builtin"
    name        = "pii_simple"
    target_type = "app"
  }
  scan {
    type        = "builtin"
    name        = "pii_simple"
    target_type = "tool"
    target      = "search"
    action      = "disable"
  }
  scan {
    type        = "lua"
    name        = "acc-lua"
    target_type = "tool"
    target      = "create"
  }
`

// TestAccResourceMCPApplication_scans walks an application through adding,
// changing and removing scans against the fake heimdall, which keeps the
// scans the provider sets and returns them on every read.
func TestAccResourceMCPApplication_scans(t *testing.T) {
	const addr = "hush_mcp_application.scans"
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      mcpAppsDestroyed("acc-scans"),
		Steps: []resource.TestStep{
			// An application without scan blocks has no scans.
			{
				Config: scanAppConfig(""),
				Check:  resource.TestCheckResourceAttr(addr, "scan.#", "0"),
			},
			// Every block becomes a scan, and an action left unset is warn.
			{
				Config: scanAppConfig(scans),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "scan.#", "3"),
					resource.TestCheckTypeSetElemNestedAttrs(addr, "scan.*", map[string]string{
						"type": "builtin", "name": "pii_simple", "target_type": "app", "target": "", "action": "warn",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(addr, "scan.*", map[string]string{
						"type": "builtin", "name": "pii_simple", "target_type": "tool", "target": "search", "action": "disable",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(addr, "scan.*", map[string]string{
						"type": "lua", "name": "acc-lua", "target_type": "tool", "target": "create", "action": "warn",
					}),
				),
			},
			// What the read returns matches the configuration, so nothing
			// is planned.
			{
				Config:   scanAppConfig(scans),
				PlanOnly: true,
			},
			// A Lua engine the organization lacks is refused at apply, and
			// the error names the engine.
			{
				Config: scanAppConfig(scans + `
  scan {
    type        = "lua"
    name        = "nope"
    target_type = "app"
  }
`),
				ExpectError: regexp.MustCompile(`the organization has no Lua scan engine "nope"`),
			},
			// A changed action is set again, and a removed block removes
			// its scan.
			{
				Config: scanAppConfig(`
  scan {
    type        = "builtin"
    name        = "pii_simple"
    target_type = "tool"
    target      = "search"
  }
  scan {
    type        = "builtin"
    name        = "secrets"
    target_type = "app"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "scan.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(addr, "scan.*", map[string]string{
						"type": "builtin", "name": "pii_simple", "target_type": "tool", "target": "search", "action": "warn",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(addr, "scan.*", map[string]string{
						"type": "builtin", "name": "secrets", "target_type": "app", "action": "warn",
					}),
				),
			},
			// Removing every block removes every scan.
			{
				Config: scanAppConfig(""),
				Check:  resource.TestCheckResourceAttr(addr, "scan.#", "0"),
			},
			// A scan set outside Terraform, as in the console, is read back
			// and removed by the next apply, since the configuration owns
			// the scans.
			{
				PreConfig: func() {
					heimdall.addScanOutsideTerraform("acc-scans", map[string]any{
						"type": "builtin", "name": "secrets", "target_type": "app", "target": nil, "action": "warn",
					})
				},
				Config: scanAppConfig(""),
				Check:  resource.TestCheckResourceAttr(addr, "scan.#", "0"),
			},
		},
	})
}

// TestAccResourceMCPApplication_scanTargetUnknownAtPlan checks that a tool
// scan whose target another resource supplies is not refused as missing: the
// target is unknown until that resource is created, not left out.
func TestAccResourceMCPApplication_scanTargetUnknownAtPlan(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{{
			// The custom app's id is known only once it is created, so the
			// plan sees the scan's target as unknown.
			Config: `
resource "hush_custom_mcp_application" "src" {
  name         = "acc-scan-unknown-target"
  display_name = "Acc scan unknown target"

  url {
    url = "https://mcp.example.com/mcp"
  }
}
` + scanAppConfig(`
  scan {
    type        = "builtin"
    name        = "secrets"
    target_type = "tool"
    target      = hush_custom_mcp_application.src.id
  }
`),
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		}},
	})
}

// TestAccResourceMCPApplication_scansRefused checks that a plan refuses what
// heimdall would refuse only at apply, after the application exists.
func TestAccResourceMCPApplication_scansRefused(t *testing.T) {
	for name, tc := range map[string]struct{ body, err string }{
		// Two blocks differ only in action, so the set keeps both.
		"two blocks for one engine and target": {`
  scan {
    type        = "builtin"
    name        = "secrets"
    target_type = "app"
  }
  scan {
    type        = "builtin"
    name        = "secrets"
    target_type = "app"
    action      = "disable"
  }
`, `builtin "secrets" on the app has more than one block`},
		"app with a target": {`
  scan {
    type        = "builtin"
    name        = "secrets"
    target_type = "app"
    target      = "search"
  }
`, `an 'app' scan takes no target`},
		"unknown built-in engine": {`
  scan {
    type        = "builtin"
    name        = "credit_cards"
    target_type = "app"
  }
`, `"credit_cards" is not one of the built-in engines`},
		// A built-in engine's name may hold an underscore, a Lua engine's may
		// not, so heimdall would answer 404 at apply.
		"Lua engine name with an underscore": {`
  scan {
    type        = "lua"
    name        = "my_engine"
    target_type = "app"
  }
`, `"my_engine" cannot name a Lua scan engine`},
		// A 'tool' scan that leaves target out has no route in heimdall.
		"tool without a target": {`
  scan {
    type        = "builtin"
    name        = "secrets"
    target_type = "tool"
  }
`, `a 'tool' scan needs a target`},
		// The organization's engines are listed at plan time on create, so
		// a Lua engine it lacks is caught before the application exists.
		"unknown Lua engine": {`
  scan {
    type        = "lua"
    name        = "nope"
    target_type = "app"
  }
`, `the organization has no Lua scan engine "nope"`},
		// The entry is read at plan time, so a tool it lacks is caught
		// before the application is created.
		"unknown tool": {`
  scan {
    type        = "builtin"
    name        = "secrets"
    target_type = "tool"
    target      = "nope"
  }
`, `has no tool "nope"`},
		"unknown action": {`
  scan {
    type        = "builtin"
    name        = "secrets"
    target_type = "app"
    action      = "redact"
  }
`, `action to be one of`},
		"unknown type": {`
  scan {
    type        = "regex"
    name        = "secrets"
    target_type = "app"
  }
`, `type to be one of`},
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
