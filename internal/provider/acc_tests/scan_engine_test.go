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
			// The OAuth client's scopes don't outlive it.
			{
				Config: luaConfig("acc-lua", `
  display_name = "Lua 2"
  script       = "`+script+` -- 2"
  auth {
    type      = "client_credentials"
    client_id = "svc"
    token_url = "https://as.example.com/oauth/token"
    secret    = "third"
    scopes    = ["dlp.read"]
  }
`),
				Check: engineAuthSent(name, "client_secret", "third"),
			},
			{
				Config: luaConfig("acc-lua", `
  display_name = "Lua 2"
  script       = "`+script+` -- 2"
  auth {
    type   = "bearer"
    secret = "fourth"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "auth.0.scopes.#", "0"),
					engineAuthSent(name, "token", "fourth"),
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

func dlpConfig(body string) string {
	return `
resource "hush_google_dlp_scan_engine" "test" {
  name           = "acc-dlp"
  display_name   = "DLP"
  deployment_ids = ["` + mockDeploymentID + `"]
` + body + `}
`
}

func TestAccGoogleDLPScanEngine(t *testing.T) {
	const name = "hush_google_dlp_scan_engine.test"
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      enginesDestroyed,
		Steps: []resource.TestStep{
			{
				Config: dlpConfig(`
  project_id = "acc-project"
  credential {
    type   = "gcp_api_key"
    secret = "key"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "project_id", "acc-project"),
					resource.TestCheckResourceAttr(name, "info_types.#", "0"),
					resource.TestCheckResourceAttr(name, "region", ""),
					engineAuthSent(name, "api_key", "key"),
				),
			},
			{
				Config: dlpConfig(`
  project_id       = "acc-project-2"
  info_types       = ["PHONE_NUMBER", "EMAIL_ADDRESS"]
  region           = "europe-west3"
  inspect_template = "template"
  credential {
    type              = "gcp_service_account"
    secret_wo         = "{}"
    secret_wo_version = "1"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "project_id", "acc-project-2"),
					resource.TestCheckResourceAttr(name, "info_types.#", "2"),
					resource.TestCheckResourceAttr(name, "region", "europe-west3"),
					resource.TestCheckResourceAttr(name, "inspect_template", "template"),
					resource.TestCheckNoResourceAttr(name, "credential.0.secret_wo"),
					engineAuthSent(name, "service_account_key", "{}"),
				),
			},
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"credential.0.secret_wo_version"},
			},
			{
				Config: dlpConfig(`
  project_id = "acc-project-2"
  credential {
    type = "gcp_identity"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "info_types.#", "0"),
					resource.TestCheckResourceAttr(name, "region", ""),
					resource.TestCheckResourceAttr(name, "inspect_template", ""),
					engineAuthSent(name, "type", "gcp_identity"),
				),
			},
		},
	})
}

func TestAccGoogleDLPScanEngineRefusedAtPlan(t *testing.T) {
	var steps []resource.TestStep
	for _, c := range []struct{ settings, credential, err string }{
		{"", `type = "gcp_api_key"`, "one of secret or secret_wo is required"},
		{"", `type = "gcp_identity"
    secret = "s"`, "takes no secret"},
		{"", `type = "gcp_api_key"
    secret_wo = "s"`, "secret_wo requires secret_wo_version"},
		{`inspect_template = "template"`, `type = "gcp_api_key"
    secret = "s"`, "inspect_template can't be used"},
	} {
		steps = append(steps, resource.TestStep{
			Config: dlpConfig(`
  project_id = "acc-project"
  ` + c.settings + `
  credential {
    ` + c.credential + `
  }
`),
			PlanOnly: true, ExpectError: regexp.MustCompile(c.err),
		})
	}
	resource.ParallelTest(t, resource.TestCase{ProviderFactories: providerFactories, Steps: steps})
}

const (
	entraID1 = "0a1b2c3d-0000-4000-8000-000000000001"
	entraID2 = "0a1b2c3d-0000-4000-8000-000000000002"
)

func purviewConfig(body string) string {
	return `
resource "hush_microsoft_purview_scan_engine" "test" {
  name         = "acc-purview"
  display_name = "Purview"
` + body + `}
`
}

func TestAccMicrosoftPurviewScanEngine(t *testing.T) {
	const name = "hush_microsoft_purview_scan_engine.test"
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      enginesDestroyed,
		Steps: []resource.TestStep{
			{
				Config: purviewConfig(`
  tenant_id = "` + entraID1 + `"
  user_id   = "` + entraID1 + `"
  credential {
    type              = "entra_client_secret"
    client_id         = "` + entraID1 + `"
    secret_wo         = "first"
    secret_wo_version = "1"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "tenant_id", entraID1),
					resource.TestCheckResourceAttr(name, "user_id", entraID1),
					resource.TestCheckResourceAttr(name, "use_entra_user", "false"),
					resource.TestCheckResourceAttr(name, "credential.0.client_id", entraID1),
					engineAuthSent(name, "client_secret", "first"),
				),
			},
			{
				// The IDs' case is no change.
				Config: purviewConfig(`
  tenant_id = "` + strings.ToUpper(entraID1) + `"
  user_id   = "` + strings.ToUpper(entraID1) + `"
  credential {
    type              = "entra_client_secret"
    client_id         = "` + strings.ToUpper(entraID1) + `"
    secret_wo         = "first"
    secret_wo_version = "1"
  }
`),
				PlanOnly: true,
			},
			{
				// Only the tenant changes, and the credential goes with it.
				Config: purviewConfig(`
  tenant_id = "` + entraID2 + `"
  user_id   = "` + entraID1 + `"
  credential {
    type              = "entra_client_secret"
    client_id         = "` + entraID1 + `"
    secret_wo         = "second"
    secret_wo_version = "1"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "tenant_id", entraID2),
					engineAuthSent(name, "client_secret", "second"),
				),
			},
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"credential.0.secret_wo_version"},
			},
			{
				Config: purviewConfig(`
  tenant_id      = "` + entraID2 + `"
  use_entra_user = true
  credential {
    type = "entra_identity"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "user_id", ""),
					resource.TestCheckResourceAttr(name, "use_entra_user", "true"),
					resource.TestCheckResourceAttr(name, "credential.0.client_id", ""),
					engineAuthSent(name, "type", "entra_identity"),
				),
			},
		},
	})
}

func TestAccMicrosoftPurviewScanEngineRefusedAtPlan(t *testing.T) {
	var steps []resource.TestStep
	for _, c := range []struct{ settings, credential, err string }{
		{"", `type = "entra_identity"`, "user_id is required without use_entra_user"},
		{`user_id = "someone"`, `type = "entra_identity"`, "valid UUID"},
		{"use_entra_user = true", `type = "entra_client_secret"
    secret = "s"`, "client_id is required"},
		{"use_entra_user = true", `type = "entra_identity"
    client_id = "` + entraID1 + `"`, "takes no client_id"},
	} {
		steps = append(steps, resource.TestStep{
			Config: purviewConfig(`
  tenant_id = "` + entraID1 + `"
  ` + c.settings + `
  credential {
    ` + c.credential + `
  }
`),
			PlanOnly: true, ExpectError: regexp.MustCompile(c.err),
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
