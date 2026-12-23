package acc_tests

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func resourceConfig(server, app string) string {
	return `
resource "hush_resource_server" "test" {
  name         = "acc-orders-api"
  audience     = "https://kong.example.com/orders"
` + server + `}

resource "hush_resource_application" "test" {
  resource       = hush_resource_server.test.name
  deployment_ids = ["` + mockDeploymentID + `"]
` + app + `}
`
}

func serversDestroyed(names ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		heimdall.mu.Lock()
		defer heimdall.mu.Unlock()
		for _, name := range names {
			if _, ok := heimdall.servers[name]; ok {
				return fmt.Errorf("resource server %s still exists", name)
			}
		}
		return nil
	}
}

func TestAccResourceServerAndApplication(t *testing.T) {
	const server, app = "hush_resource_server.test", "hush_resource_application.test"
	step1 := resourceConfig(`
  display_name = "Orders API"
  scope {
    name        = "accounts:read"
    description = "Read accounts"
  }
  scope {
    name = "trades:write"
  }
  token_claim {
    name  = "teams"
    type  = "attribute"
    value = "groups"
  }
  token_claim {
    name  = "email"
    type  = "cel"
    value = "user.email.lowerAscii()"
  }
  token_claim {
    name  = "app"
    type  = "cel"
    value = "{\"client_id\": \"orders-api\"}"
  }
`, `
  display_name = "Orders API - Advisors"
  scopes       = ["accounts:read"]
  assignment {
    condition {
      match {
        source   = "user"
        property = "email"
        op       = "eq"
        value    = "dana@example.com"
      }
    }
  }
`)
	step2 := resourceConfig(`
  display_name   = "Orders API v2"
  description    = "second"
  token_lifetime = 900
  scope {
    name = "accounts:read"
  }
`, `
  display_name = "Orders API - everyone"
  enabled      = false
  assign_all   = true
`)
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			mcpAppsDestroyed("Orders API - Advisors", "Orders API - everyone"),
			serversDestroyed("acc-orders-api"),
		),
		Steps: []resource.TestStep{
			{
				Config: step1,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(server, "scope.#", "2"),
					resource.TestCheckResourceAttr(server, "scope.0.description", "Read accounts"),
					resource.TestCheckResourceAttr(server, "token_claim.#", "3"),
					resource.TestCheckResourceAttr(server, "token_claim.0.type", "attribute"),
					resource.TestCheckResourceAttr(server, "token_claim.0.value", "groups"),
					resource.TestCheckResourceAttr(server, "token_claim.1.type", "cel"),
					resource.TestCheckResourceAttr(server, "token_claim.1.value", "user.email.lowerAscii()"),
					resource.TestCheckResourceAttr(server, "token_claim.2.value", `{"client_id": "orders-api"}`),
					resource.TestCheckResourceAttr(server, "token_lifetime", "0"),
					resource.TestCheckResourceAttr(app, "resource", "acc-orders-api"),
					resource.TestCheckResourceAttr(app, "scopes.#", "1"),
					resource.TestCheckResourceAttr(app, "enabled", "true"),
					resource.TestCheckResourceAttr(app, "assignment.#", "1"),
				),
			},
			{
				Config: step2,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(server, "display_name", "Orders API v2"),
					resource.TestCheckResourceAttr(server, "token_lifetime", "900"),
					resource.TestCheckResourceAttr(server, "scope.#", "1"),
					resource.TestCheckResourceAttr(server, "token_claim.#", "0"),
					resource.TestCheckResourceAttr(app, "scopes.#", "0"),
					resource.TestCheckResourceAttr(app, "enabled", "false"),
					resource.TestCheckResourceAttr(app, "assign_all", "true"),
					resource.TestCheckResourceAttr(app, "assignment.#", "0"),
				),
			},
			{ResourceName: server, ImportState: true, ImportStateVerify: true},
			{ResourceName: app, ImportState: true, ImportStateVerify: true},
		},
	})
}

func TestAccResourceApplicationUnknownScope(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      serversDestroyed("acc-orders-api-2"),
		Steps: []resource.TestStep{{
			Config: `
resource "hush_resource_server" "test" {
  name         = "acc-orders-api-2"
  display_name = "Orders API 2"
  audience     = "https://kong.example.com/orders-2"
  scope {
    name = "accounts:read"
  }
}

resource "hush_resource_application" "test" {
  resource       = hush_resource_server.test.name
  display_name   = "Orders API 2 app"
  deployment_ids = ["` + mockDeploymentID + `"]
  scopes         = ["trades:write"]
}
`,
			ExpectError: regexp.MustCompile("no scope trades:write"),
		}},
	})
}

func TestAccResourceServerClaimTypeInvalid(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "hush_resource_server" "test" {
  name         = "acc-orders-2"
  display_name = "Orders 2"
  audience     = "orders-api-2"
  token_claim {
    name  = "email"
    type  = "expression"
    value = "user.email"
  }
}
`,
			ExpectError: regexp.MustCompile(`expected token_claim.0.type to be one of`),
		}},
	})
}

func TestAccResourceServerPlainNameAudience(t *testing.T) {
	const server = "hush_resource_server.test"
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      serversDestroyed("acc-orders"),
		Steps: []resource.TestStep{
			{
				Config: `
resource "hush_resource_server" "test" {
  name         = "acc-orders"
  display_name = "Orders"
  audience     = "orders-api"
}
`,
				Check: resource.TestCheckResourceAttr(server, "audience", "orders-api"),
			},
			{ResourceName: server, ImportState: true, ImportStateVerify: true},
		},
	})
}
