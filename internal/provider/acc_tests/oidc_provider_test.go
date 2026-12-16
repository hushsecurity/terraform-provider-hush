package acc_tests

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hushsecurity/terraform-provider-hush/internal/testutil"
)

const (
	oidcAwsIssuer  = "https://0123abcd-0000-4000-8000-0123456789ab.tokens.sts.global.api.aws"
	oidcAwsIssuer2 = "https://fedcba98-0000-4000-8000-0123456789ab.tokens.sts.global.api.aws"
)

func init() {
	registerMockSetup(func(ms *testutil.MockServer) {
		// The published fixtures predate the rename from user_claim_authorities.
		ms.AliasRoutes("user_claim_authorities", "oidc_providers")
		ms.OnOperation("oidc_providers", testutil.OpCreate, oidcProviderHook)
		ms.OnOperation("oidc_providers", testutil.OpUpdate, oidcProviderHook)
	})
}

// oidcProviderHook copies midgard: a provider without a type is custom, an aws
// one derives its jwks_uri from the issuer, and a custom one's jwks_uri is
// stored as parsed (lowercased host, / for an empty path). The mock fills in
// fixture fields before hooks run, so whether the request carried a jwks_uri is
// tested on the client instead.
func oidcProviderHook(_ testutil.Operation, obj map[string]any) *testutil.HookError {
	if obj["type"] == nil {
		obj["type"] = "custom"
	}
	if obj["type"] == "aws" {
		obj["jwks_uri"] = obj["issuer"].(string) + "/.well-known/jwks.json"
		return nil
	}
	if raw, ok := obj["jwks_uri"].(string); ok {
		if u, err := url.Parse(raw); err == nil {
			u.Host = strings.ToLower(u.Host)
			if u.Path == "" {
				u.Path = "/"
			}
			obj["jwks_uri"] = u.String()
		}
	}
	return nil
}

func TestAccResourceOidcProviderCustom(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("oidc_provider", "v1/oidc_providers"),
		Steps: []resource.TestStep{
			{
				// The API stores the jwks_uri as parsed; the plan after apply must
				// still be empty, which the framework checks.
				Config: oidcProviderCustom("ci", "aud-1", "https://IdP.Example.com"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr("hush_oidc_provider.test", "id", regexp.MustCompile(`^uca-.+$`)),
					resource.TestCheckResourceAttr("hush_oidc_provider.test", "type", "custom"),
					resource.TestCheckResourceAttr("hush_oidc_provider.test", "issuer", "https://idp.example.com"),
					resource.TestCheckResourceAttr("hush_oidc_provider.test", "audience", "aud-1"),
					resource.TestCheckResourceAttr("hush_oidc_provider.test", "jwks_uri", "https://idp.example.com/"),
				),
			},
			{
				Config: oidcProviderCustom("ci-renamed", "aud-2", "https://idp.example.com/keys") +
					oidcProviderDataByID,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.hush_oidc_provider.by_id", "name", "ci-renamed"),
					resource.TestCheckResourceAttr("data.hush_oidc_provider.by_id", "audience", "aud-2"),
					resource.TestCheckResourceAttr("data.hush_oidc_provider.by_id", "jwks_uri", "https://idp.example.com/keys"),
				),
			},
			{
				ResourceName:      "hush_oidc_provider.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccResourceOidcProviderAws(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("oidc_provider", "v1/oidc_providers"),
		Steps: []resource.TestStep{
			{
				Config: oidcProviderAws(oidcAwsIssuer),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_oidc_provider.aws", "type", "aws"),
					resource.TestCheckResourceAttr("hush_oidc_provider.aws", "jwks_uri", oidcAwsIssuer+"/.well-known/jwks.json"),
				),
			},
			{
				// A new issuer moves the derived jwks_uri with it.
				Config: oidcProviderAws(oidcAwsIssuer2) + oidcProviderDataByName,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_oidc_provider.aws", "jwks_uri", oidcAwsIssuer2+"/.well-known/jwks.json"),
					resource.TestCheckResourceAttr("data.hush_oidc_provider.by_name", "issuer", oidcAwsIssuer2),
					resource.TestCheckResourceAttr("data.hush_oidc_provider.by_name", "type", "aws"),
				),
			},
		},
	})
}

// A value another resource supplies is unknown at plan time; the per-type
// checks must let it through rather than read it as unset.
func TestAccResourceOidcProviderUnknownAtPlan(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("oidc_provider", "v1/oidc_providers"),
		Steps: []resource.TestStep{
			{
				Config: `
resource "terraform_data" "keys" {
  input = "https://idp.example.com/keys"
}

resource "terraform_data" "issuer" {
  input = "` + oidcAwsIssuer + `"
}

resource "hush_oidc_provider" "custom" {
  name     = "custom-unknown"
  issuer   = "https://idp.example.com"
  audience = "aud"
  jwks_uri = terraform_data.keys.output
}

resource "hush_oidc_provider" "aws" {
  name     = "aws-unknown"
  type     = "aws"
  issuer   = terraform_data.issuer.output
  audience = "aud"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_oidc_provider.custom", "jwks_uri", "https://idp.example.com/keys"),
					resource.TestCheckResourceAttr("hush_oidc_provider.aws", "jwks_uri", oidcAwsIssuer+"/.well-known/jwks.json"),
				),
			},
		},
	})
}

func TestAccResourceOidcProviderPlanChecks(t *testing.T) {
	cases := map[string]struct {
		config string
		err    string
	}{
		"aws takes no jwks_uri": {
			config: `
resource "hush_oidc_provider" "bad" {
  name     = "bad"
  type     = "aws"
  issuer   = "` + oidcAwsIssuer + `"
  audience = "aud"
  jwks_uri = "https://example.com/keys"
}`,
			err: `jwks_uri is derived from the issuer for type "aws"`,
		},
		"aws needs the federation issuer": {
			config: `
resource "hush_oidc_provider" "bad" {
  name     = "bad"
  type     = "aws"
  issuer   = "https://sts.amazonaws.com"
  audience = "aud"
}`,
			err: `issuer of type "aws" must be the account's outbound identity federation issuer`,
		},
		"custom needs jwks_uri": {
			config: `
resource "hush_oidc_provider" "bad" {
  name     = "bad"
  issuer   = "https://idp.example.com"
  audience = "aud"
}`,
			err: `type "custom" needs jwks_uri`,
		},
		"jwks_uri must be https": {
			config: `
resource "hush_oidc_provider" "bad" {
  name     = "bad"
  issuer   = "https://idp.example.com"
  audience = "aud"
  jwks_uri = "http://idp.example.com/keys"
}`,
			err: `jwks_uri must be an https URL`,
		},
		"jwks_uri without surrounding whitespace": {
			config: `
resource "hush_oidc_provider" "bad" {
  name     = "bad"
  issuer   = "https://idp.example.com"
  audience = "aud"
  jwks_uri = "https://idp.example.com/keys "
}`,
			err: `jwks_uri must not have leading or trailing whitespace`,
		},
		"issuer without surrounding whitespace": {
			config: `
resource "hush_oidc_provider" "bad" {
  name     = "bad"
  issuer   = "https://idp.example.com "
  audience = "aud"
  jwks_uri = "https://idp.example.com/keys"
}`,
			err: `issuer must not have leading or trailing whitespace`,
		},
		"audience not empty": {
			config: `
resource "hush_oidc_provider" "bad" {
  name     = "bad"
  issuer   = "https://idp.example.com"
  audience = ""
  jwks_uri = "https://idp.example.com/keys"
}`,
			err: `audience must not be empty`,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			resource.ParallelTest(t, resource.TestCase{
				ProviderFactories: providerFactories,
				Steps: []resource.TestStep{{
					Config:      tc.config,
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(regexp.QuoteMeta(tc.err)),
				}},
			})
		})
	}
}

func oidcProviderCustom(name, audience, jwksURI string) string {
	return `
resource "hush_oidc_provider" "test" {
  name        = "` + name + `"
  description = "CI jobs"
  issuer      = "https://idp.example.com"
  audience    = "` + audience + `"
  jwks_uri    = "` + jwksURI + `"
}
`
}

func oidcProviderAws(issuer string) string {
	return `
resource "hush_oidc_provider" "aws" {
  name     = "aws-account"
  type     = "aws"
  issuer   = "` + issuer + `"
  audience = "hush"
}
`
}

const oidcProviderDataByID = `
data "hush_oidc_provider" "by_id" {
  id = hush_oidc_provider.test.id

  # Read after the update, not at plan time.
  depends_on = [hush_oidc_provider.test]
}
`

const oidcProviderDataByName = `
data "hush_oidc_provider" "by_name" {
  name = hush_oidc_provider.aws.name

  # Read after the update, not at plan time.
  depends_on = [hush_oidc_provider.aws]
}
`
