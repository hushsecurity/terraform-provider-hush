package acc_tests

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func enginesDestroyed(s *terraform.State) error {
	heimdall.mu.Lock()
	defer heimdall.mu.Unlock()
	for _, rs := range s.RootModule().Resources {
		if strings.HasSuffix(rs.Type, "_scan_engine") && engines[rs.Primary.ID] != nil {
			return fmt.Errorf("scan engine %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

// engineAuthSent checks one member of the credential the engine was last sent.
func engineAuthSent(name, key, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		heimdall.mu.Lock()
		defer heimdall.mu.Unlock()
		auth := engineAuths[s.RootModule().Resources[name].Primary.ID]
		if auth[key] != want {
			return fmt.Errorf("%s: sent %s %v, want %q", name, key, auth[key], want)
		}
		return nil
	}
}

func luaConfig(name, body string) string {
	return `
resource "hush_lua_scan_engine" "test" {
  name = "` + name + `"
` + body + `}
`
}

func TestAccLuaScanEngine(t *testing.T) {
	const name = "hush_lua_scan_engine.test"
	const script = "function scan(text) return {} end"
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      enginesDestroyed,
		Steps: []resource.TestStep{
			{
				Config: luaConfig("acc-lua", `
  display_name   = "Lua"
  deployment_ids = ["`+mockDeploymentID+`"]
  script         = "`+script+`"
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(name, "id", regexp.MustCompile("^sce-")),
					resource.TestCheckResourceAttr(name, "script", script),
					resource.TestCheckResourceAttr(name, "params", "{}"),
					resource.TestCheckResourceAttr(name, "supports_mask", "false"),
					resource.TestCheckResourceAttr(name, "deployment_ids.#", "1"),
					resource.TestCheckResourceAttr(name, "auth.#", "0"),
				),
			},
			{
				Config: luaConfig("acc-lua", `
  display_name   = "Lua 2"
  deployment_ids = ["`+mockDeploymentID+`", "`+mockDeploymentID2+`"]
  script         = "`+script+` -- 2"
  params         = jsonencode({ url = "https://dlp.example.com", words = ["a", "b"] })
  supports_mask  = true
  auth {
    type              = "header"
    name              = "X-Api-Key"
    secret_wo         = "first"
    secret_wo_version = "1"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "display_name", "Lua 2"),
					resource.TestCheckResourceAttr(name, "script", script+" -- 2"),
					resource.TestCheckResourceAttr(name, "params", `{"url":"https://dlp.example.com","words":["a","b"]}`),
					resource.TestCheckResourceAttr(name, "supports_mask", "true"),
					resource.TestCheckResourceAttr(name, "deployment_ids.#", "2"),
					resource.TestCheckResourceAttr(name, "auth.0.name", "X-Api-Key"),
					resource.TestCheckNoResourceAttr(name, "auth.0.secret_wo"),
					engineAuthSent(name, "value", "first"),
				),
			},
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auth.0.secret_wo_version"},
			},
			{
				Config: luaConfig("acc-lua", `
  display_name = "Lua 2"
  script       = "`+script+` -- 2"
  auth {
    type              = "header"
    name              = "X-Api-Key"
    secret_wo         = "second"
    secret_wo_version = "2"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "params", "{}"),
					resource.TestCheckResourceAttr(name, "supports_mask", "false"),
					resource.TestCheckResourceAttr(name, "deployment_ids.#", "0"),
					engineAuthSent(name, "value", "second"),
				),
			},
			{
				Config: luaConfig("acc-lua", `
  display_name = "Lua 2"
  script       = "`+script+` -- 2"
`),
				Check: resource.TestCheckResourceAttr(name, "auth.#", "0"),
			},
		},
	})
}

func TestAccLuaScanEngineRefusedAtPlan(t *testing.T) {
	const common = `
  display_name = "Lua"
  script       = "function scan(text) return {} end"
`
	var steps []resource.TestStep
	for _, c := range []struct{ name, body, err string }{
		{"Acc", common, "must be lowercase letters"},
		{"acc-refused", common + `params = "[1]"` + "\n", "must be a JSON object"},
		{"acc-refused", common + `auth {
    type = "bearer"
  }
`, "one of secret or secret_wo is required"},
		{"acc-refused", common + `auth {
    type   = "header"
    name   = "Authorization"
    secret = "s"
  }
`, "to set the Authorization header"},
	} {
		steps = append(steps, resource.TestStep{
			Config: luaConfig(c.name, c.body), PlanOnly: true, ExpectError: regexp.MustCompile(c.err),
		})
	}
	resource.ParallelTest(t, resource.TestCase{ProviderFactories: providerFactories, Steps: steps})
}

func TestAccScanEngineDataSource(t *testing.T) {
	const byID, byName = "data.hush_scan_engine.by_id", "data.hush_scan_engine.by_name"
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				// A type the provider has no resource for.
				Config: `
data "hush_scan_engine" "by_name" {
  name = "acc-pii"
}
data "hush_scan_engine" "by_id" {
  id = data.hush_scan_engine.by_name.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(byName, "id", "sce-builtin"),
					resource.TestCheckResourceAttr(byName, "type", "pii_simple"),
					resource.TestCheckResourceAttr(byName, "display_name", "PII"),
					resource.TestCheckResourceAttr(byName, "deployment_ids.#", "1"),
					resource.TestCheckResourceAttr(byName, "supports_mask", "true"),
					resource.TestCheckResourceAttr(byID, "name", "acc-pii"),
				),
			},
			{
				Config: `
data "hush_scan_engine" "none" {
  name = "acc-no-such-engine"
}
`,
				ExpectError: regexp.MustCompile("no scan engine found with name: acc-no-such-engine"),
			},
		},
	})
}
