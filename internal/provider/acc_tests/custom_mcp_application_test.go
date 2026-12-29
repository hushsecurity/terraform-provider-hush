package acc_tests

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// customAppSent checks the secret heimdall last received for a custom app,
// which neither state nor any read can show.
func customAppSent(name, key string, want any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		heimdall.mu.Lock()
		defer heimdall.mu.Unlock()
		if got := heimdall.customSecrets[name][key]; got != want {
			return fmt.Errorf("%s %s: heimdall holds %v, want %v", name, key, got, want)
		}
		return nil
	}
}

func customAppDestroyed(*terraform.State) error {
	heimdall.mu.Lock()
	defer heimdall.mu.Unlock()
	for name := range heimdall.customApps {
		if name == "acc-custom" {
			return fmt.Errorf("custom app %s still exists", name)
		}
	}
	return nil
}

const customAppStep1 = `
resource "hush_custom_mcp_application" "test" {
  name         = "acc-custom"
  display_name = "Acc custom"
  description  = "first"

  url {
    label = "us"
    url   = "https://mcp.us.example.com/mcp"
  }
  url {
    label = "eu"
    url   = "https://mcp.eu.example.com/mcp"
  }

  scopes  = ["read"]
  headers = { "X-Tenant" = "acme" }

  tool {
    name        = "search"
    type        = "read"
    description = "Search things"
  }

  auth {
    type              = "header"
    name              = "X-Api-Key"
    secret_wo         = "key-1"
    secret_wo_version = "1"
  }
}
`

// No tool block: the tools stay as heimdall holds them. The header
// credential goes and OAuth client credentials come in.
const customAppStep2 = `
resource "hush_custom_mcp_application" "test" {
  name         = "acc-custom"
  display_name = "Acc custom renamed"

  url {
    url = "https://mcp.example.com/mcp"
  }

  client_id                = "cid-1"
  client_secret_wo         = "csecret-1"
  client_secret_wo_version = "1"
}
`

const customAppStep3 = `
resource "hush_custom_mcp_application" "test" {
  name         = "acc-custom"
  display_name = "Acc custom renamed"

  url {
    url = "https://mcp.example.com/mcp"
  }

  auth {
    type     = "basic"
    username = "bob"
    secret   = "pw-1"
  }
}
`

func TestAccResourceCustomMCPApplication(t *testing.T) {
	const addr = "hush_custom_mcp_application.test"
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      customAppDestroyed,
		Steps: []resource.TestStep{
			{
				Config: customAppStep1,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "id", "acc-custom"),
					resource.TestCheckResourceAttr(addr, "app_catalog_id", "custom-acc-custom"),
					resource.TestCheckResourceAttr(addr, "url.#", "2"),
					resource.TestCheckResourceAttr(addr, "url.1.label", "eu"),
					resource.TestCheckResourceAttr(addr, "headers.X-Tenant", "acme"),
					resource.TestCheckResourceAttr(addr, "tool.0.name", "search"),
					resource.TestCheckResourceAttr(addr, "auth.0.name", "X-Api-Key"),
					resource.TestCheckResourceAttr(addr, "auth.0.secret_wo_version", "1"),
					customAppSent("acc-custom", "auth", "key-1"),
				),
			},
			{Config: customAppStep1, PlanOnly: true},
			{
				Config: customAppStep2,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "display_name", "Acc custom renamed"),
					resource.TestCheckResourceAttr(addr, "description", ""),
					resource.TestCheckResourceAttr(addr, "url.#", "1"),
					resource.TestCheckResourceAttr(addr, "url.0.label", ""),
					resource.TestCheckResourceAttr(addr, "scopes.#", "0"),
					resource.TestCheckResourceAttr(addr, "headers.%", "0"),
					resource.TestCheckResourceAttr(addr, "tool.#", "1"),
					resource.TestCheckResourceAttr(addr, "auth.#", "0"),
					resource.TestCheckResourceAttr(addr, "client_id", "cid-1"),
					customAppSent("acc-custom", "client_secret", "csecret-1"),
					customAppSent("acc-custom", "auth", nil),
				),
			},
			{Config: customAppStep2, PlanOnly: true},
			// Dropping client_id drops its secret with it.
			{
				Config: customAppStep3,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "client_id", ""),
					resource.TestCheckResourceAttr(addr, "auth.0.type", "basic"),
					resource.TestCheckResourceAttr(addr, "auth.0.username", "bob"),
					customAppSent("acc-custom", "client_secret", nil),
					customAppSent("acc-custom", "auth", "pw-1"),
				),
			},
			{Config: customAppStep3, PlanOnly: true},
			{
				ResourceName:      addr,
				ImportState:       true,
				ImportStateVerify: true,
				// The API returns no secret, so neither it nor its version can come
				// back; the next apply re-sends it.
				ImportStateVerifyIgnore: []string{"auth.0.secret", "client_secret_wo_version"},
			},
		},
	})
}

// An OAuth client the gateway exchanges for tokens; heimdall's defaults for
// scopes and auth_method read back without a diff.
func TestAccResourceCustomMCPApplication_clientCredentials(t *testing.T) {
	const addr = "hush_custom_mcp_application.cc"
	destroyed := func(*terraform.State) error {
		heimdall.mu.Lock()
		defer heimdall.mu.Unlock()
		if _, ok := heimdall.customApps["acc-custom-cc"]; ok {
			return fmt.Errorf("custom app acc-custom-cc still exists")
		}
		return nil
	}
	app := func(auth string) string {
		return `
resource "hush_custom_mcp_application" "cc" {
  name         = "acc-custom-cc"
  display_name = "Acc custom cc"
  url {
    url = "https://mcp.example.com/mcp"
  }
  auth {` + auth + `  }
}
`
	}
	config := app(`
    type      = "client_credentials"
    client_id = "svc"
    token_url = "https://as.example.com/oauth/token"
    secret    = "s3cret"
`)
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      destroyed,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "auth.0.type", "client_credentials"),
					resource.TestCheckResourceAttr(addr, "auth.0.client_id", "svc"),
					resource.TestCheckResourceAttr(addr, "auth.0.auth_method", "basic"),
					customAppSent("acc-custom-cc", "auth", "s3cret"),
				),
			},
			{Config: config, PlanOnly: true},
			// The default auth_method doesn't outlive the OAuth client.
			{
				Config: app(`
    type   = "bearer"
    secret = "token"
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "auth.0.auth_method", ""),
					customAppSent("acc-custom-cc", "auth", "token"),
				),
			},
		},
	})
}

// What heimdall refuses and the schema alone cannot, refused at plan time.
func TestAccResourceCustomMCPApplication_planChecks(t *testing.T) {
	const url = `
  url {
    url = "https://mcp.example.com/mcp"
  }
`
	for name, tc := range map[string]struct{ body, expect string }{
		"unlabelled among several urls": {
			body:   url + `  url {` + "\n" + `    label = "eu"` + "\n" + `    url = "https://mcp.eu.example.com/mcp"` + "\n  }\n",
			expect: `url\[0\]: a label is required when there is more than one url`,
		},
		"reserved header": {
			body:   url + `  headers = { "X-Hush-Thing" = "1" }` + "\n",
			expect: `"X-Hush-Thing" is reserved`,
		},
		"bearer next to oauth": {
			body: url + `  client_id = "cid"
  auth {
    type   = "bearer"
    secret = "t"
  }
`,
			expect: `type "bearer" sets the Authorization header`,
		},
		"auth without a secret": {
			body: url + `  auth {
    type = "bearer"
  }
`,
			expect: `auth: one of secret or secret_wo is required`,
		},
		"reserved auth header": {
			body: url + `  auth {
    type   = "header"
    name   = "X-Hush-Token"
    secret = "k"
  }
`,
			expect: `auth: "X-Hush-Token" is reserved`,
		},
		"client credentials without a token url": {
			body: url + `  auth {
    type      = "client_credentials"
    client_id = "c"
    secret    = "s"
  }
`,
			expect: `auth: client_id and token_url are required with type "client_credentials"`,
		},
		"token url on bearer": {
			body: url + `  auth {
    type      = "bearer"
    token_url = "https://as.example.com/token"
    secret    = "t"
  }
`,
			expect: `auth: client_id, token_url, scopes and auth_method are only valid`,
		},
		"basic without a username": {
			body: url + `  auth {
    type   = "basic"
    secret = "pw"
  }
`,
			expect: `auth: username is required with type "basic"`,
		},
		"header auth duplicating a header": {
			body: url + `  headers = { "x-api-key" = "1" }
  auth {
    type   = "header"
    name   = "X-Api-Key"
    secret = "k"
  }
`,
			expect: `header "X-Api-Key" is already set in headers`,
		},
		"client secret without a client id": {
			body:   url + `  client_secret = "s"` + "\n",
			expect: `all of .client_id,client_secret. must be specified`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			resource.ParallelTest(t, resource.TestCase{
				ProviderFactories: providerFactories,
				Steps: []resource.TestStep{{
					Config: `
resource "hush_custom_mcp_application" "bad" {
  name         = "acc-bad"
  display_name = "Bad"
` + tc.body + "}\n",
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(tc.expect),
				}},
			})
		})
	}
}

// The data source reads what the resource wrote, with the credential's shape
// and none of its secret.
func TestAccDataSourceCustomMCPApplication(t *testing.T) {
	const config = `
resource "hush_custom_mcp_application" "src" {
  name         = "acc-custom-ds"
  display_name = "Acc custom ds"
  headers      = { "X-Tenant" = "acme" }

  url {
    url = "https://mcp.example.com/mcp"
  }
  tool {
    name = "search"
    type = "read"
  }
  auth {
    type   = "basic"
    username = "bob"
    secret = "pw"
  }
}

data "hush_custom_mcp_application" "read" {
  name = hush_custom_mcp_application.src.name
}
`
	const addr = "data.hush_custom_mcp_application.read"
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "id", "acc-custom-ds"),
					resource.TestCheckResourceAttr(addr, "app_catalog_id", "custom-acc-custom-ds"),
					resource.TestCheckResourceAttr(addr, "display_name", "Acc custom ds"),
					resource.TestCheckResourceAttr(addr, "headers.X-Tenant", "acme"),
					resource.TestCheckResourceAttr(addr, "url.0.url", "https://mcp.example.com/mcp"),
					resource.TestCheckResourceAttr(addr, "tool.0.name", "search"),
					resource.TestCheckResourceAttr(addr, "auth.0.type", "basic"),
					resource.TestCheckResourceAttr(addr, "auth.0.username", "bob"),
					resource.TestCheckNoResourceAttr(addr, "auth.0.secret"),
				),
			},
			{
				Config: `
data "hush_custom_mcp_application" "none" {
  name = "acc-no-such-custom"
}
`,
				ExpectError: regexp.MustCompile(`no custom MCP app found with name: acc-no-such-custom`),
			},
		},
	})
}

// A name is capped at 56 characters, not heimdall's 63: applications are
// created from "custom-<name>", which heimdall caps at 63, so a longer name
// could never have any.
func TestAccResourceCustomMCPApplication_nameLength(t *testing.T) {
	config := func(name string) string {
		return `
resource "hush_custom_mcp_application" "long" {
  name         = "` + name + `"
  display_name = "acc long name"
  url {
    url = "https://mcp.example.com/mcp"
  }
}
`
	}
	longest := "acc-" + strings.Repeat("n", 52) // 56
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config:      config(longest + "n"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`at most 56 characters`),
			},
			{
				Config:             config(longest),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}
