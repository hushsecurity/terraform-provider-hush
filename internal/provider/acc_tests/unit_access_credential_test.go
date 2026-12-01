package acc_tests

import (
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hushsecurity/terraform-provider-hush/internal/testutil"
)

const (
	unitCred       = "hush_unit_access_credential.test"
	mockUnitToken  = "v2.public.mock-unit-root-token"
	mockUnitToken2 = "v2.public.mock-unit-root-token-user2"
	mockUnitUser   = "49862"
	mockUnitUser2  = "1234"
)

// unitSent holds, per credential name, the api_token the last accepted create
// or PATCH sent, nil when it sent none.
var unitSent sync.Map

// unitRefused names the credentials whose next PATCH the mock refuses with
// 409, as the API refuses another user or environment while a policy uses the
// credential.
var unitRefused sync.Map

// unitSyncFails names the credentials whose next PATCH the mock takes, then
// reports in error status, as when the access manager refuses the token.
var unitSyncFails sync.Map

// unitStored holds, per credential id, a copy of what the mock last stored: the
// mock merges a PATCH before the hooks run, and a refused one changes nothing.
var unitStored sync.Map

type unitSentToken struct{ token any }

func init() {
	registerMockSetup(func(ms *testutil.MockServer) {
		// The published fixtures predate Unit; the routes are SendGrid's.
		ms.AliasRoutes("access_credentials/sendgrid", "access_credentials/unit")
		// The Hush API never stores or returns api_token, so dropping it here
		// makes its presence mean this request sent it. It reads user_id from
		// the token; the mock's tokens name theirs.
		record := func(_ testutil.Operation, obj map[string]any) *testutil.HookError {
			obj["type"] = "unit"
			if name, ok := obj["name"].(string); ok {
				unitSent.Store(name, unitSentToken{obj["api_token"]})
			}
			if token, ok := obj["api_token"].(string); ok {
				obj["user_id"] = mockUnitUser
				if strings.HasSuffix(token, "-user2") {
					obj["user_id"] = mockUnitUser2
				}
			}
			delete(obj, "api_token")
			return nil
		}
		ms.OnOperation("access_credentials/unit", testutil.OpCreate, record)
		ms.OnOperation("access_credentials/unit", testutil.OpUpdate, record)
		inject := func(op testutil.Operation, obj map[string]any) *testutil.HookError {
			name, _ := obj["name"].(string)
			id, _ := obj["id"].(string)
			if op == testutil.OpUpdate {
				if _, ok := unitRefused.LoadAndDelete(name); ok {
					prev, _ := unitStored.Load(id)
					clear(obj)
					maps.Copy(obj, prev.(map[string]any))
					unitSent.Delete(name)
					return &testutil.HookError{Status: http.StatusConflict, Detail: "Resource is busy"}
				}
				obj["status"], obj["status_detail"] = "ok", ""
				if _, ok := unitSyncFails.LoadAndDelete(name); ok {
					obj["status"], obj["status_detail"] = "error", "the access manager refused the token"
				}
			}
			unitStored.Store(id, maps.Clone(obj))
			return nil
		}
		ms.OnOperation("access_credentials/unit", testutil.OpCreate, inject)
		ms.OnOperation("access_credentials/unit", testutil.OpUpdate, inject)
	})
}

// checkUnitSent asserts what api_token the last request for the named
// credential sent: the given value, or none where nil.
func checkUnitSent(name string, token any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got, ok := unitSent.Load(name)
		if !ok {
			return fmt.Errorf("no request for credential %q reached the API", name)
		}
		if want := (unitSentToken{token}); got != want {
			return fmt.Errorf("credential %q: the last request sent %+v, want %+v", name, got, want)
		}
		return nil
	}
}

func TestAccResourceUnitAccessCredential(t *testing.T) {
	const renamed = "test-unit-cred-renamed"
	var id string
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("unit_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: unitAccessCredentialStep1(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(unitCred, "id", regexp.MustCompile(`^acr-.+$`)),
					resource.TestCheckResourceAttr(unitCred, "name", "test-unit-cred"),
					resource.TestCheckResourceAttr(unitCred, "description", "test unit credential"),
					resource.TestCheckResourceAttr(unitCred, "environment", "sandbox"),
					resource.TestCheckResourceAttr(unitCred, "user_id", mockUnitUser),
					resource.TestCheckResourceAttr(unitCred, "type", "unit"),
					checkSecretStoreID(unitCred),
					checkUnitSent("test-unit-cred", mockUnitToken),
					recordID(unitCred, &id),
				),
			},
			{
				// a change that leaves the token alone does not send it: that
				// would issue new credentials to every policy
				Config: unitAccessCredential(renamed, "sandbox", unitToken(mockUnitToken)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unitCred, "name", renamed),
					checkUnitSent(renamed, nil),
					checkIDUnchanged(unitCred, &id),
				),
			},
			{
				// another environment, with a token of another user, in place
				Config: unitAccessCredential(renamed, "live", unitToken(mockUnitToken2)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unitCred, "environment", "live"),
					resource.TestCheckResourceAttr(unitCred, "user_id", mockUnitUser2),
					checkUnitSent(renamed, mockUnitToken2),
					checkIDUnchanged(unitCred, &id),
				),
			},
			{
				Config: unitAccessCredential(renamed, "live", unitTokenWO(mockUnitToken2+"-wo1", "1")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unitCred, "api_token", ""),
					resource.TestCheckNoResourceAttr(unitCred, "api_token_wo"),
					resource.TestCheckResourceAttr(unitCred, "api_token_wo_version", "1"),
					checkUnitSent(renamed, mockUnitToken2+"-wo1"),
					checkIDUnchanged(unitCred, &id),
				),
			},
			{
				// a bumped version sends the token
				Config: unitAccessCredential(renamed, "live", unitTokenWO(mockUnitToken2+"-wo2", "2")),
				Check: resource.ComposeTestCheckFunc(
					checkUnitSent(renamed, mockUnitToken2+"-wo2"),
					checkIDUnchanged(unitCred, &id),
				),
			},
			{
				Config:   unitAccessCredential(renamed, "live", unitTokenWO(mockUnitToken2+"-wo2", "2")),
				PlanOnly: true,
			},
		},
	})
}

func TestAccResourceUnitAccessCredential_EnvironmentChangeNeedsAToken(t *testing.T) {
	const name = "test-unit-cred-environment"
	wantErr := regexp.MustCompile(`changing environment requires a new api_token`)
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("unit_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: unitAccessCredential(name, "sandbox", unitToken(mockUnitToken)),
			},
			{
				Config:      unitAccessCredential(name, "live", unitToken(mockUnitToken)),
				ExpectError: wantErr,
			},
			{
				Config: unitAccessCredential(name, "sandbox", unitTokenWO(mockUnitToken, "1")),
			},
			{
				Config:      unitAccessCredential(name, "live", unitTokenWO(mockUnitToken, "1")),
				ExpectError: wantErr,
			},
			{
				Config: unitAccessCredential(name, "live", unitTokenWO(mockUnitToken+"-live", "2")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unitCred, "environment", "live"),
					checkUnitSent(name, mockUnitToken+"-live"),
				),
			},
		},
	})
}

// A refused PATCH leaves the prior token in the state, so the same config
// retries a refused user or environment change.
func TestAccResourceUnitAccessCredential_RefusedUpdateRetries(t *testing.T) {
	const name = "test-unit-cred-refused"
	refuseNext := func() { unitRefused.Store(name, true) }
	otherUser := unitAccessCredential(name, "sandbox", unitToken(mockUnitToken2))
	writeOnly := unitAccessCredential(name, "live", unitTokenWO(mockUnitToken2+"-wo", "1"))
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("unit_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: unitAccessCredential(name, "sandbox", unitToken(mockUnitToken)),
			},
			{
				// a policy uses the credential
				PreConfig:   refuseNext,
				Config:      otherUser,
				ExpectError: regexp.MustCompile(`Resource is busy`),
			},
			{
				// the policy is gone
				Config: otherUser,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unitCred, "user_id", mockUnitUser2),
					checkUnitSent(name, mockUnitToken2),
				),
			},
			{
				PreConfig:   refuseNext,
				Config:      writeOnly,
				ExpectError: regexp.MustCompile(`Resource is busy`),
			},
			{
				Config: writeOnly,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(unitCred, "environment", "live"),
					resource.TestCheckResourceAttr(unitCred, "api_token_wo_version", "1"),
					checkUnitSent(name, mockUnitToken2+"-wo"),
				),
			},
		},
	})
}

// A failed status wait follows an accepted PATCH: the state keeps the new
// token, and only a new token version sends it again.
func TestAccResourceUnitAccessCredential_FailedSyncKeepsPlan(t *testing.T) {
	const name = "test-unit-cred-sync-fails"
	version := func(v string) string {
		return unitAccessCredential(name, "sandbox", unitTokenWO(mockUnitToken+"-wo"+v, v))
	}
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("unit_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: version("1"),
			},
			{
				PreConfig:   func() { unitSyncFails.Store(name, true) },
				Config:      version("2"),
				ExpectError: regexp.MustCompile(`resource entered error status`),
			},
			{
				// sending it again would issue new credentials to every policy
				Config:   version("2"),
				PlanOnly: true,
			},
			{
				Config: version("3"),
				Check:  checkUnitSent(name, mockUnitToken+"-wo3"),
			},
		},
	})
}

func TestAccResourceUnitAccessCredential_Validation(t *testing.T) {
	const name = "test-unit-cred-bad"
	token := unitToken(mockUnitToken)
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config:      unitAccessCredential(name, "production", token),
				ExpectError: regexp.MustCompile(`expected environment to be one of`),
			},
			{
				// a pasted token often ends in a newline
				Config:      unitAccessCredential(name, "sandbox", `api_token = "v2.public.a\n"`),
				ExpectError: regexp.MustCompile(`api_token cannot contain whitespace or control characters`),
			},
			{
				Config: unitAccessCredential(name, "sandbox",
					`api_token_wo = "v2.public.a b"`+"\n"+`api_token_wo_version = "1"`),
				ExpectError: regexp.MustCompile(`api_token_wo cannot contain whitespace or control characters`),
			},
			{
				Config: unitAccessCredential(name, "sandbox",
					`api_token = "a"`+"\n"+`api_token_wo = "b"`+"\n"+`api_token_wo_version = "1"`),
				ExpectError: regexp.MustCompile(`only one of`),
			},
			{
				Config:      unitAccessCredential(name, "sandbox", ""),
				ExpectError: regexp.MustCompile(`one of .*api_token.*api_token_wo.* must be specified`),
			},
		},
	})
}

func TestAccResourceUnitAccessCredential_DeploymentIDsImmutable(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("unit_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: unitAccessCredentialStep1(),
			},
			{
				Config: regexp.MustCompile(regexp.QuoteMeta(mockDeploymentID)).
					ReplaceAllString(unitAccessCredentialStep1(), mockDeploymentID2),
				ExpectError: regexp.MustCompile(`deployment_ids cannot be changed after creation`),
			},
		},
	})
}

func TestAccResourceUnitAccessCredential_Import(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("unit_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: unitAccessCredential("test-unit-cred-import", "sandbox", unitToken(mockUnitToken)),
			},
			{
				ResourceName:            unitCred,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"api_token", "api_token_wo", "api_token_wo_version"},
			},
		},
	})
}

// The data source reads back what the API stored, so it shows an update was sent.
func TestAccDataSourceUnitAccessCredential(t *testing.T) {
	const data = "data.hush_unit_access_credential.test"
	dataSource := `
data "hush_unit_access_credential" "test" {
  id = hush_unit_access_credential.test.id
}
`
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("unit_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: unitAccessCredentialStep1() + dataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(data, "id", regexp.MustCompile(`^acr-.+$`)),
					resource.TestCheckResourceAttr(data, "name", "test-unit-cred"),
					resource.TestCheckResourceAttr(data, "environment", "sandbox"),
					resource.TestCheckResourceAttr(data, "user_id", mockUnitUser),
					resource.TestCheckResourceAttr(data, "type", "unit"),
				),
			},
			{
				Config: unitAccessCredential("test-unit-cred-ds", "live",
					unitToken(mockUnitToken2)) + dataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(data, "name", "test-unit-cred-ds"),
					resource.TestCheckResourceAttr(data, "environment", "live"),
					resource.TestCheckResourceAttr(data, "user_id", mockUnitUser2),
				),
			},
		},
	})
}

func unitAccessCredentialStep1() string {
	return `
resource "hush_unit_access_credential" "test" {
  name            = "test-unit-cred"
  description     = "test unit credential"
  deployment_ids  = ["` + mockDeploymentID + `"]
  secret_store_id = "sst-mock-store-1"
  environment     = "sandbox"
  api_token       = "` + mockUnitToken + `"
}
`
}

// unitAccessCredential renders a credential with the given environment and
// token attributes.
func unitAccessCredential(name, environment, token string) string {
	return `
resource "hush_unit_access_credential" "test" {
  name           = "` + name + `"
  deployment_ids = ["` + mockDeploymentID + `"]
  environment    = "` + environment + `"
  ` + token + `
}
`
}

func unitToken(v string) string { return `api_token = "` + v + `"` }

func unitTokenWO(v, version string) string {
	return `api_token_wo = "` + v + `"` + "\n" + `api_token_wo_version = "` + version + `"`
}
