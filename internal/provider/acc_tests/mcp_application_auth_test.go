package acc_tests

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func crowdstrikeAppConfig(auth string) string {
	return `
resource "hush_mcp_application" "falcon" {
  app_catalog_id = "crowdstrike"
  display_name   = "acc-falcon"
  url_label      = "EU-1"
  deployment_ids = ["` + mockDeploymentID + `"]
` + auth + "}\n"
}

// The entry picks the token URL from the region. The secret is never
// returned; a new one is sent in place, and removing auth replaces the app.
func TestAccResourceMCPApplication_auth(t *testing.T) {
	const addr = "hush_mcp_application.falcon"
	auth := func(version string) string {
		return `
  auth {
    type              = "client_credentials"
    client_id         = "falcon-client"
    secret_wo         = "s` + version + `"
    secret_wo_version = "` + version + `"
  }
`
	}
	var firstID string
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      mcpAppsDestroyed("acc-falcon"),
		Steps: []resource.TestStep{
			{
				Config: crowdstrikeAppConfig(auth("1")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "name", "crowdstrike-eu-1"),
					resource.TestCheckResourceAttr(addr, "auth.0.type", "client_credentials"),
					resource.TestCheckResourceAttr(addr, "auth.0.client_id", "falcon-client"),
					resource.TestCheckResourceAttr(addr, "auth.0.token_url", "https://api.eu-1.crowdstrike.com/oauth2/token"),
					resource.TestCheckResourceAttr(addr, "auth.0.auth_method", "post"),
					mcpAppSent(addr, "s1"),
					resource.TestCheckResourceAttrWith(addr, "id", func(id string) error {
						firstID = id
						return nil
					}),
				),
			},
			{Config: crowdstrikeAppConfig(auth("1")), PlanOnly: true},
			{
				Config: crowdstrikeAppConfig(auth("2")),
				Check: resource.ComposeTestCheckFunc(
					mcpAppSent(addr, "s2"),
					resource.TestCheckResourceAttrWith(addr, "id", func(id string) error {
						if id != firstID {
							return fmt.Errorf("a new secret replaced %s with %s", firstID, id)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            addr,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"url_label", "auth.0.secret_wo_version"},
			},
		},
	})
}

// An import has no secret version; the configuration's re-sends the secret
// rather than replacing the application.
func TestAccResourceMCPApplication_authImport(t *testing.T) {
	const addr, id = "hush_mcp_application.falcon", "app-acc-falcon-import"
	heimdall.mu.Lock()
	heimdall.apps[id] = map[string]any{
		"id": id, "name": "crowdstrike-eu-1", "type": "mcp", "app_catalog_id": "crowdstrike",
		"catalog_display_name": "CrowdStrike Falcon", "display_name": "acc-falcon-import",
		"description": nil, "deployment_ids": []any{mockDeploymentID}, "allowed_agents": nil,
		"enabled": true, "assignments": []any{}, "assign_all": false, "url": nil, "hosted": true,
		"scopes": []any{}, "oauth_relay": false, "client_id": nil, "alias": nil,
		"tool_groups": []any{}, "tools": []any{},
		"auth": map[string]any{
			"type": "client_credentials", "client_id": "falcon-client", "client_secret": "****",
			"token_url": "https://api.eu-1.crowdstrike.com/oauth2/token", "auth_method": "post",
			"scopes": []any{},
		},
	}
	heimdall.mu.Unlock()
	config := strings.Replace(crowdstrikeAppConfig(`
  auth {
    type              = "client_credentials"
    client_id         = "falcon-client"
    secret_wo         = "s1"
    secret_wo_version = "1"
  }
`), "acc-falcon", "acc-falcon-import", 1)
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      mcpAppsDestroyed("acc-falcon-import"),
		Steps: []resource.TestStep{
			{
				Config:             config,
				ResourceName:       addr,
				ImportState:        true,
				ImportStateId:      id,
				ImportStatePersist: true,
			},
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "id", id),
					resource.TestCheckResourceAttr(addr, "auth.0.secret_wo_version", "1"),
				),
			},
		},
	})
}

func TestAccResourceMCPApplication_authPlanErrors(t *testing.T) {
	steps := []struct{ config, err string }{
		{crowdstrikeAppConfig(""), `"crowdstrike" takes no OAuth, so an auth block is required`},
		{crowdstrikeAppConfig(`
  auth {
    type   = "bearer"
    secret = "t"
  }
`), `"crowdstrike" takes type client_credentials, not "bearer"`},
		{crowdstrikeAppConfig(`
  auth {
    type   = "client_credentials"
    secret = "t"
  }
`), `client_id is required with type "client_credentials"`},
		{crowdstrikeAppConfig(`
  auth {
    type      = "client_credentials"
    client_id = "c"
  }
`), `one of secret or secret_wo is required`},
		{datadogAppConfig(`
  deployment_ids = ["` + mockDeploymentID + `"]
  auth {
    type   = "bearer"
    secret = "t"
  }
`), `"datadog" takes no auth block`},
	}
	var testSteps []resource.TestStep
	for _, step := range steps {
		testSteps = append(testSteps, resource.TestStep{
			Config:      step.config,
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(regexp.QuoteMeta(step.err)),
		})
	}
	resource.ParallelTest(t, resource.TestCase{ProviderFactories: providerFactories, Steps: testSteps})
}

const (
	cxConnector          = "acr-acc-cx"
	cxOtherConnector     = "acr-acc-cx-2"
	cxElsewhereConnector = "acr-acc-cx-elsewhere"
	ddConnector          = "acr-acc-dd"
	cxReadPrivilege      = "apr-acc-read"
	cxWritePrivilege     = "apr-acc-write"
	ddPrivilege          = "apr-acc-dd"
)

// The access credentials and privileges the connector tests take: two
// Coralogix credentials on the test deployment, a Coralogix one on another
// deployment, a Datadog one, a type the Coralogix entry does not take, and
// privileges of both types.
func init() {
	seedAccessCredential(cxConnector, "coralogix", mockDeploymentID)
	seedAccessCredential(cxOtherConnector, "coralogix", mockDeploymentID)
	seedAccessCredential(cxElsewhereConnector, "coralogix", mockDeploymentID2)
	seedAccessCredential(ddConnector, "datadog", mockDeploymentID)
	seedAccessPrivilege(cxReadPrivilege, "coralogix")
	seedAccessPrivilege(cxWritePrivilege, "coralogix")
	seedAccessPrivilege(ddPrivilege, "datadog")
}

func coralogixAppConfig(displayName, auth string) string {
	return `
resource "hush_mcp_application" "cx" {
  app_catalog_id = "coralogix"
  display_name   = "` + displayName + `"
  url_label      = "EU1"
  deployment_ids = ["` + mockDeploymentID + `"]
` + auth + "}\n"
}

func connectorAuthBlock(credentialID, privilegeID string) string {
	return `
  auth {
    type                 = "connector"
    access_credential_id = "` + credentialID + `"
    access_privilege_ids = ["` + privilegeID + `"]
  }
`
}

// trackID records the application's id on the first call, and on later ones
// checks that the application was replaced, or kept, as replaced says.
func trackID(addr string, id *string, replaced bool) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith(addr, "id", func(got string) error {
		previous := *id
		*id = got
		switch {
		case previous == "":
			return nil
		case replaced && got == previous:
			return fmt.Errorf("%s was kept, want it replaced", previous)
		case !replaced && got != previous:
			return fmt.Errorf("%s was replaced with %s, want it kept", previous, got)
		}
		return nil
	})
}

// An application takes its credential from a Coralogix connector: it holds no
// secret, and heimdall shows the entry's headers for the connector's type.
// heimdall moves no application onto a connector or off it, so adding the
// connector to an application without auth, swapping it for a token, or a
// token for it, replaces the application, while another connector or
// privilege is patched in place.
func TestAccResourceMCPApplication_connector(t *testing.T) {
	const addr = "hush_mcp_application.cx"
	var id string
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      mcpAppsDestroyed("acc-coralogix"),
		Steps: []resource.TestStep{
			// An application signing users in with OAuth.
			{
				Config: coralogixAppConfig("acc-coralogix", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "auth.#", "0"),
					trackID(addr, &id, false),
				),
			},
			// The connector replaces it.
			{
				Config: coralogixAppConfig("acc-coralogix", connectorAuthBlock(cxConnector, cxReadPrivilege)),
				Check: resource.ComposeTestCheckFunc(
					trackID(addr, &id, true),
					resource.TestCheckResourceAttr(addr, "auth.0.type", "connector"),
					resource.TestCheckResourceAttr(addr, "auth.0.access_credential_id", cxConnector),
					resource.TestCheckResourceAttr(addr, "auth.0.access_privilege_ids.#", "1"),
					resource.TestCheckResourceAttr(addr, "auth.0.access_privilege_ids.0", cxReadPrivilege),
					resource.TestCheckResourceAttr(addr, "auth.0.headers.Authorization", "Bearer {api_key}"),
					mcpAppSent(addr, nil),
				),
			},
			// What heimdall shows plans no change.
			{Config: coralogixAppConfig("acc-coralogix", connectorAuthBlock(cxConnector, cxReadPrivilege)), PlanOnly: true},
			// Another connector and privilege are patched in place.
			{
				Config: coralogixAppConfig("acc-coralogix", connectorAuthBlock(cxOtherConnector, cxWritePrivilege)),
				Check: resource.ComposeTestCheckFunc(
					trackID(addr, &id, false),
					resource.TestCheckResourceAttr(addr, "auth.0.access_credential_id", cxOtherConnector),
					resource.TestCheckResourceAttr(addr, "auth.0.access_privilege_ids.0", cxWritePrivilege),
				),
			},
			// An import reads the connector back.
			{
				ResourceName:            addr,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"url_label"},
			},
			// A token in its place replaces the application again.
			{
				Config: coralogixAppConfig("acc-coralogix", `
  auth {
    type              = "bearer"
    secret_wo         = "t1"
    secret_wo_version = "1"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					trackID(addr, &id, true),
					resource.TestCheckResourceAttr(addr, "auth.0.type", "bearer"),
					resource.TestCheckResourceAttr(addr, "auth.0.access_credential_id", ""),
					resource.TestCheckResourceAttr(addr, "auth.0.access_privilege_ids.#", "0"),
					mcpAppSent(addr, "t1"),
				),
			},
			// The connector in place of the token replaces it once more, as an
			// existing application with a token moves over.
			{
				Config: coralogixAppConfig("acc-coralogix", connectorAuthBlock(cxConnector, cxReadPrivilege)),
				Check: resource.ComposeTestCheckFunc(
					trackID(addr, &id, true),
					resource.TestCheckResourceAttr(addr, "auth.0.type", "connector"),
					resource.TestCheckResourceAttr(addr, "auth.0.access_credential_id", cxConnector),
					mcpAppSent(addr, nil),
				),
			},
		},
	})
}

// The access credential and privilege are created in the same apply, so the
// plan sees neither id and leaves the checks to heimdall, which takes them.
func TestAccResourceMCPApplication_connectorSameApply(t *testing.T) {
	const addr = "hush_mcp_application.cx"
	config := `
resource "hush_coralogix_access_credential" "cx" {
  name           = "acc-cx-connector"
  deployment_ids = ["` + mockDeploymentID + `"]
  region         = "eu1"
  team_id        = "` + mockCxTeam + `"
  api_key        = "` + mockCxKey + `"
}

resource "hush_coralogix_access_privilege" "read" {
  name    = "acc-cx-connector-read"
  presets = ["DataQuerying"]
}
` + coralogixAppConfig("acc-coralogix-same-apply", `
  auth {
    type                 = "connector"
    access_credential_id = hush_coralogix_access_credential.cx.id
    access_privilege_ids = [hush_coralogix_access_privilege.read.id]
  }
`)
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      mcpAppsDestroyed("acc-coralogix-same-apply"),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "auth.0.type", "connector"),
					resource.TestCheckResourceAttrPair(addr, "auth.0.access_credential_id",
						"hush_coralogix_access_credential.cx", "id"),
					resource.TestCheckResourceAttrPair(addr, "auth.0.access_privilege_ids.0",
						"hush_coralogix_access_privilege.read", "id"),
				),
			},
			// Once both exist, the plan reads them and finds nothing to change.
			{Config: config, PlanOnly: true},
		},
	})
}

// An auth type known only at apply skips the plan's checks of the block,
// which depend on the type: a connector, which takes no secret, applies.
func TestAccResourceMCPApplication_connectorUnknownType(t *testing.T) {
	const addr = "hush_mcp_application.cx"
	config := `
resource "terraform_data" "type" {
  input = "connector"
}
` + coralogixAppConfig("acc-coralogix-unknown-type", `
  auth {
    type                 = terraform_data.type.output
    access_credential_id = "`+cxConnector+`"
    access_privilege_ids = ["`+cxReadPrivilege+`"]
  }
`)
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      mcpAppsDestroyed("acc-coralogix-unknown-type"),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(addr, "auth.0.type", "connector"),
					resource.TestCheckResourceAttr(addr, "auth.0.access_credential_id", cxConnector),
				),
			},
		},
	})
}

// The plan refuses a connector auth that carries a secret, misses the
// connector or its privilege, spans deployments, or sits next to an OAuth
// client; a connector's fields on another type; a connector on an entry that
// takes none; an access credential that does not exist, is of a type the
// entry does not take, or does not serve the application's deployment; and an
// access privilege that does not exist or is of another type than the
// credential. A refusal at apply would come only after a switch onto the
// connector had deleted the application.
func TestAccResourceMCPApplication_connectorPlanErrors(t *testing.T) {
	steps := []struct{ config, err string }{
		{coralogixAppConfig("acc-cx-plan", `
  auth {
    type                 = "connector"
    access_credential_id = "`+cxConnector+`"
    access_privilege_ids = ["`+cxReadPrivilege+`"]
    secret               = "t"
  }
`), `type "connector" takes no secret`},
		{coralogixAppConfig("acc-cx-plan", `
  auth {
    type                 = "connector"
    access_privilege_ids = ["`+cxReadPrivilege+`"]
  }
`), `access_credential_id is required with type "connector"`},
		{coralogixAppConfig("acc-cx-plan", `
  auth {
    type                 = "connector"
    access_credential_id = "`+cxConnector+`"
  }
`), `access_privilege_ids is required with type "connector"`},
		{coralogixAppConfig("acc-cx-plan", `
  auth {
    type                 = "bearer"
    secret               = "t"
    access_credential_id = "`+cxConnector+`"
  }
`), `access_credential_id and access_privilege_ids are only valid with type "connector"`},
		{strings.Replace(coralogixAppConfig("acc-cx-plan", connectorAuthBlock(cxConnector, cxReadPrivilege)),
			`deployment_ids = ["`+mockDeploymentID+`"]`,
			`deployment_ids = ["`+mockDeploymentID+`", "`+mockDeploymentID2+`"]`, 1),
			`an application with auth type "connector" is placed on one deployment`},
		{crowdstrikeAppConfig(connectorAuthBlock(cxConnector, cxReadPrivilege)),
			`"crowdstrike" takes type client_credentials, not "connector"`},
		{coralogixAppConfig("acc-cx-plan", connectorAuthBlock("acr-acc-missing", cxReadPrivilege)),
			`no access credential "acr-acc-missing"`},
		{coralogixAppConfig("acc-cx-plan", connectorAuthBlock(ddConnector, cxReadPrivilege)),
			`access credential "` + ddConnector + `" is of type "datadog", and "coralogix" takes coralogix`},
		{coralogixAppConfig("acc-cx-plan", connectorAuthBlock(cxElsewhereConnector, cxReadPrivilege)),
			`access credential "` + cxElsewhereConnector + `" does not serve deployment "` + mockDeploymentID + `"`},
		{coralogixAppConfig("acc-cx-plan", `  client_id = "oauth-client"`+connectorAuthBlock(cxConnector, cxReadPrivilege)),
			`type "connector" takes no client_id`},
		{coralogixAppConfig("acc-cx-plan", connectorAuthBlock(cxConnector, "apr-acc-missing")),
			`no access privilege "apr-acc-missing"`},
		{coralogixAppConfig("acc-cx-plan", connectorAuthBlock(cxConnector, ddPrivilege)),
			`access privilege "` + ddPrivilege + `" is of type "datadog", and the access credential of type "coralogix"`},
	}
	var testSteps []resource.TestStep
	for _, step := range steps {
		testSteps = append(testSteps, resource.TestStep{
			Config:      step.config,
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(regexp.QuoteMeta(step.err)),
		})
	}
	resource.ParallelTest(t, resource.TestCase{ProviderFactories: providerFactories, Steps: testSteps})
}
