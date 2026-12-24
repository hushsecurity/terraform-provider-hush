package acc_tests

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func cedarConfig(body string) string {
	return `
resource "hush_mcp_application" "test" {
  app_catalog_id = "datadog"
  url_label      = "US1"
  display_name   = "acc cedar"
  deployment_ids = ["` + mockDeploymentID + `"]
}

resource "hush_cedar_policy" "test" {
  application_id = hush_mcp_application.test.id
` + body + `}
`
}

// onlyStarterLeft passes when destroying removed every policy but the starter.
func onlyStarterLeft(*terraform.State) error {
	heimdall.mu.Lock()
	defer heimdall.mu.Unlock()
	for app, policies := range cedarPolicies {
		for _, p := range policies {
			if !strings.HasPrefix(p["id"].(string), "cpl-starter") {
				return fmt.Errorf("policy %s of %s still exists", p["id"], app)
			}
		}
	}
	return nil
}

func TestAccCedarPolicy(t *testing.T) {
	const name = "hush_cedar_policy.test"
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      onlyStarterLeft,
		Steps: []resource.TestStep{
			{
				Config: cedarConfig(`policy = "forbid (principal, action, resource);"
  name = "first"
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "name", "first"),
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttr(name, "mode", "enforce"),
					resource.TestCheckResourceAttr(name, "on_error", "deny"),
					resource.TestMatchResourceAttr(name, "policy_id", regexp.MustCompile("^cpl-acc")),
				),
			},
			{
				Config: cedarConfig(`policy = "@id(\"other\") forbid (principal, action, resource);"
  name = "second"
  enabled = false
  mode = "monitor"
  on_error = "skip"
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "name", "second"),
					resource.TestCheckResourceAttr(name, "enabled", "false"),
					resource.TestCheckResourceAttr(name, "mode", "monitor"),
					resource.TestCheckResourceAttr(name, "on_error", "skip"),
				),
			},
			{
				Config: cedarConfig(`policy = "@id(\"other\") forbid (principal, action, resource);"
  name = "` + strings.Repeat("é", 100) + `"
`),
				Check: resource.TestCheckResourceAttr(name, "name", strings.Repeat("é", 100)),
			},
			{
				Config: cedarConfig(`policy = "@id(\"other\") forbid (principal, action, resource);"
  name = "mine"
`) + `
data "hush_cedar_policy" "test" {
  application_id = hush_mcp_application.test.id
  name           = hush_cedar_policy.test.name
}
data "hush_cedar_policy" "starter" {
  application_id = hush_cedar_policy.test.application_id
  name           = "Allow by default"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "name", "mine"),
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttrPair("data."+name, "policy_id", name, "policy_id"),
					resource.TestCheckResourceAttr("data.hush_cedar_policy.starter", "policy", "permit (principal, action, resource);"),
				),
			},
			{ResourceName: name, ImportState: true, ImportStateVerify: true},
			{ResourceName: name, ImportState: true, ImportStateId: "nope", ExpectError: regexp.MustCompile("expected <application_id>/<policy_id>")},
		},
	})
}
