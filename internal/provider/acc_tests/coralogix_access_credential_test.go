package acc_tests

import (
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hushsecurity/terraform-provider-hush/internal/testutil"
)

const (
	cxCred     = "hush_coralogix_access_credential.test"
	mockCxKey  = "cxtp_mock-root-key"
	mockCxKey2 = "cxtp_mock-root-key-2"
	mockCxTeam = "4011234"
)

// cxSent holds, per credential name, the api_key the last accepted create or
// PATCH sent, nil when it sent none.
var cxSent sync.Map

// cxRefused names the credentials whose next PATCH the mock refuses with 409,
// as the API refuses another team or region while a policy uses the
// credential.
var cxRefused sync.Map

// cxSyncFails names the credentials whose next PATCH the mock takes, then
// reports in error status, as when the access manager refuses the key.
var cxSyncFails sync.Map

// cxStored holds, per credential id, a copy of what the mock last stored: the
// mock merges a PATCH before the hooks run, and a refused one changes nothing.
var cxStored sync.Map

type cxSentKey struct{ key any }

func init() {
	registerMockSetup(func(ms *testutil.MockServer) {
		// The published fixtures predate Coralogix; the routes are SendGrid's.
		ms.AliasRoutes("access_credentials/sendgrid", "access_credentials/coralogix")
		ms.OnOperation("access_credentials/coralogix", testutil.OpCreate, coralogixCredentialHook)
		ms.OnOperation("access_credentials/coralogix", testutil.OpUpdate, coralogixCredentialHook)
	})
}

// coralogixCredentialHook copies the Hush API, which never stores or returns
// api_key: dropping it here makes its presence mean this request sent it.
func coralogixCredentialHook(op testutil.Operation, obj map[string]any) *testutil.HookError {
	obj["type"] = "coralogix"
	name, _ := obj["name"].(string)
	id, _ := obj["id"].(string)
	sent := obj["api_key"]
	delete(obj, "api_key")
	if op == testutil.OpUpdate {
		if _, ok := cxRefused.LoadAndDelete(name); ok {
			prev, _ := cxStored.Load(id)
			clear(obj)
			maps.Copy(obj, prev.(map[string]any))
			cxSent.Delete(name)
			return &testutil.HookError{Status: http.StatusConflict, Detail: "Resource is busy"}
		}
		obj["status"], obj["status_detail"] = "ok", ""
		if _, ok := cxSyncFails.LoadAndDelete(name); ok {
			obj["status"], obj["status_detail"] = "error", "the access manager refused the key"
		}
	}
	cxSent.Store(name, cxSentKey{sent})
	cxStored.Store(id, maps.Clone(obj))
	return nil
}

// checkCxSent asserts what api_key the last request for the named credential
// sent: the given value, or none where nil.
func checkCxSent(name string, key any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got, ok := cxSent.Load(name)
		if !ok {
			return fmt.Errorf("no request for credential %q reached the API", name)
		}
		if want := (cxSentKey{key}); got != want {
			return fmt.Errorf("credential %q: the last request sent %+v, want %+v", name, got, want)
		}
		return nil
	}
}

func TestAccResourceCoralogixAccessCredential(t *testing.T) {
	const renamed = "test-cx-cred-renamed"
	var id string
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("coralogix_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: coralogixAccessCredentialStep1(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(cxCred, "id", regexp.MustCompile(`^acr-.+$`)),
					resource.TestCheckResourceAttr(cxCred, "name", "test-cx-cred"),
					resource.TestCheckResourceAttr(cxCred, "description", "test coralogix credential"),
					resource.TestCheckResourceAttr(cxCred, "region", "eu2"),
					resource.TestCheckResourceAttr(cxCred, "team_id", mockCxTeam),
					resource.TestCheckResourceAttr(cxCred, "type", "coralogix"),
					checkSecretStoreID(cxCred),
					checkCxSent("test-cx-cred", mockCxKey),
					recordID(cxCred, &id),
				),
			},
			{
				// a change that leaves the key alone does not send it: that
				// would issue new credentials to every policy
				Config: coralogixAccessCredential(renamed, "eu2", mockCxTeam, cxKey(mockCxKey)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cxCred, "name", renamed),
					checkCxSent(renamed, nil),
					checkIDUnchanged(cxCred, &id),
				),
			},
			{
				// another team in another region, with its key, in place
				Config: coralogixAccessCredential(renamed, "gov1", "77", cxKey(mockCxKey2)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cxCred, "region", "gov1"),
					resource.TestCheckResourceAttr(cxCred, "team_id", "77"),
					checkCxSent(renamed, mockCxKey2),
					checkIDUnchanged(cxCred, &id),
				),
			},
			{
				Config: coralogixAccessCredential(renamed, "gov1", "77", cxKeyWO(mockCxKey2+"-wo1", "1")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cxCred, "api_key", ""),
					resource.TestCheckNoResourceAttr(cxCred, "api_key_wo"),
					resource.TestCheckResourceAttr(cxCred, "api_key_wo_version", "1"),
					checkCxSent(renamed, mockCxKey2+"-wo1"),
					checkIDUnchanged(cxCred, &id),
				),
			},
			{
				// a bumped version sends the key
				Config: coralogixAccessCredential(renamed, "gov1", "77", cxKeyWO(mockCxKey2+"-wo2", "2")),
				Check: resource.ComposeTestCheckFunc(
					checkCxSent(renamed, mockCxKey2+"-wo2"),
					checkIDUnchanged(cxCred, &id),
				),
			},
			{
				Config:   coralogixAccessCredential(renamed, "gov1", "77", cxKeyWO(mockCxKey2+"-wo2", "2")),
				PlanOnly: true,
			},
		},
	})
}

func TestAccResourceCoralogixAccessCredential_TeamChangeNeedsAKey(t *testing.T) {
	const name = "test-cx-cred-team"
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("coralogix_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: coralogixAccessCredential(name, "eu2", mockCxTeam, cxKey(mockCxKey)),
			},
			{
				Config:      coralogixAccessCredential(name, "us1", mockCxTeam, cxKey(mockCxKey)),
				ExpectError: regexp.MustCompile(`changing region requires a new api_key`),
			},
			{
				Config:      coralogixAccessCredential(name, "eu2", "77", cxKey(mockCxKey)),
				ExpectError: regexp.MustCompile(`changing team_id requires a new api_key`),
			},
			{
				Config: coralogixAccessCredential(name, "eu2", mockCxTeam, cxKeyWO(mockCxKey, "1")),
			},
			{
				Config:      coralogixAccessCredential(name, "us1", "77", cxKeyWO(mockCxKey, "1")),
				ExpectError: regexp.MustCompile(`changing region and team_id requires a new api_key`),
			},
			{
				Config: coralogixAccessCredential(name, "us1", "77", cxKeyWO(mockCxKey+"-us1", "2")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cxCred, "region", "us1"),
					resource.TestCheckResourceAttr(cxCred, "team_id", "77"),
					checkCxSent(name, mockCxKey+"-us1"),
				),
			},
		},
	})
}

// A refused PATCH leaves the prior key in the state, so the same config retries
// a refused team change.
func TestAccResourceCoralogixAccessCredential_RefusedUpdateRetries(t *testing.T) {
	const name = "test-cx-cred-refused"
	refuseNext := func() { cxRefused.Store(name, true) }
	otherTeam := coralogixAccessCredential(name, "eu2", "77", cxKey(mockCxKey2))
	writeOnly := coralogixAccessCredential(name, "us1", "77", cxKeyWO(mockCxKey2+"-wo", "1"))
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("coralogix_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: coralogixAccessCredential(name, "eu2", mockCxTeam, cxKey(mockCxKey)),
			},
			{
				// a policy uses the credential
				PreConfig:   refuseNext,
				Config:      otherTeam,
				ExpectError: regexp.MustCompile(`Resource is busy`),
			},
			{
				// the policy is gone
				Config: otherTeam,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cxCred, "team_id", "77"),
					checkCxSent(name, mockCxKey2),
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
					resource.TestCheckResourceAttr(cxCred, "region", "us1"),
					resource.TestCheckResourceAttr(cxCred, "api_key_wo_version", "1"),
					checkCxSent(name, mockCxKey2+"-wo"),
				),
			},
		},
	})
}

// A failed status wait follows an accepted PATCH: the state keeps the new key,
// and only a new key version sends it again.
func TestAccResourceCoralogixAccessCredential_FailedSyncKeepsPlan(t *testing.T) {
	const name = "test-cx-cred-sync-fails"
	version := func(v string) string {
		return coralogixAccessCredential(name, "eu2", mockCxTeam, cxKeyWO(mockCxKey+"-wo"+v, v))
	}
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("coralogix_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: version("1"),
			},
			{
				PreConfig:   func() { cxSyncFails.Store(name, true) },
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
				Check:  checkCxSent(name, mockCxKey+"-wo3"),
			},
		},
	})
}

func TestAccResourceCoralogixAccessCredential_Validation(t *testing.T) {
	const name = "test-cx-cred-bad"
	key := cxKey(mockCxKey)
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config:      coralogixAccessCredential(name, "eu3", mockCxTeam, key),
				ExpectError: regexp.MustCompile(`expected region to be one of`),
			},
			{
				// the team name is not its Company ID
				Config:      coralogixAccessCredential(name, "eu2", "my-team", key),
				ExpectError: regexp.MustCompile(`must be a Coralogix Company ID`),
			},
			{
				Config:      coralogixAccessCredential(name, "eu2", "0401", key),
				ExpectError: regexp.MustCompile(`must be a Coralogix Company ID`),
			},
			{
				// a pasted key often ends in a newline
				Config:      coralogixAccessCredential(name, "eu2", mockCxTeam, `api_key = "cxtp_a\n"`),
				ExpectError: regexp.MustCompile(`api_key cannot contain whitespace or control characters`),
			},
			{
				Config: coralogixAccessCredential(name, "eu2", mockCxTeam,
					`api_key_wo = "cxtp_a b"`+"\n"+`api_key_wo_version = "1"`),
				ExpectError: regexp.MustCompile(`api_key_wo cannot contain whitespace or control characters`),
			},
			{
				Config: coralogixAccessCredential(name, "eu2", mockCxTeam,
					`api_key = "a"`+"\n"+`api_key_wo = "b"`+"\n"+`api_key_wo_version = "1"`),
				ExpectError: regexp.MustCompile(`only one of`),
			},
			{
				Config:      coralogixAccessCredential(name, "eu2", mockCxTeam, ""),
				ExpectError: regexp.MustCompile(`one of .*api_key.*api_key_wo.* must be specified`),
			},
		},
	})
}

func TestAccResourceCoralogixAccessCredential_DeploymentIDsImmutable(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("coralogix_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: coralogixAccessCredentialStep1(),
			},
			{
				Config: regexp.MustCompile(regexp.QuoteMeta(mockDeploymentID)).
					ReplaceAllString(coralogixAccessCredentialStep1(), mockDeploymentID2),
				ExpectError: regexp.MustCompile(`deployment_ids cannot be changed after creation`),
			},
		},
	})
}

func TestAccResourceCoralogixAccessCredential_Import(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("coralogix_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: coralogixAccessCredential("test-cx-cred-import", "eu2", mockCxTeam, cxKey(mockCxKey)),
			},
			{
				ResourceName:            cxCred,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"api_key", "api_key_wo", "api_key_wo_version"},
			},
		},
	})
}

// The data source reads back what the API stored, so it shows an update was sent.
func TestAccDataSourceCoralogixAccessCredential(t *testing.T) {
	const data = "data.hush_coralogix_access_credential.test"
	dataSource := `
data "hush_coralogix_access_credential" "test" {
  id = hush_coralogix_access_credential.test.id
}
`
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("coralogix_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: coralogixAccessCredentialStep1() + dataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(data, "id", regexp.MustCompile(`^acr-.+$`)),
					resource.TestCheckResourceAttr(data, "name", "test-cx-cred"),
					resource.TestCheckResourceAttr(data, "region", "eu2"),
					resource.TestCheckResourceAttr(data, "team_id", mockCxTeam),
					resource.TestCheckResourceAttr(data, "type", "coralogix"),
				),
			},
			{
				Config: coralogixAccessCredential("test-cx-cred-ds", "us1", "77",
					cxKey(mockCxKey2)) + dataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(data, "name", "test-cx-cred-ds"),
					resource.TestCheckResourceAttr(data, "region", "us1"),
					resource.TestCheckResourceAttr(data, "team_id", "77"),
				),
			},
		},
	})
}

func coralogixAccessCredentialStep1() string {
	return `
resource "hush_coralogix_access_credential" "test" {
  name            = "test-cx-cred"
  description     = "test coralogix credential"
  deployment_ids  = ["` + mockDeploymentID + `"]
  secret_store_id = "sst-mock-store-1"
  region          = "eu2"
  team_id         = "` + mockCxTeam + `"
  api_key         = "` + mockCxKey + `"
}
`
}

// coralogixAccessCredential renders a credential with the given region, team
// and key attributes.
func coralogixAccessCredential(name, region, teamID, key string) string {
	return `
resource "hush_coralogix_access_credential" "test" {
  name           = "` + name + `"
  deployment_ids = ["` + mockDeploymentID + `"]
  region         = "` + region + `"
  team_id        = "` + teamID + `"
  ` + key + `
}
`
}

func cxKey(v string) string { return `api_key = "` + v + `"` }

func cxKeyWO(v, version string) string {
	return `api_key_wo = "` + v + `"` + "\n" + `api_key_wo_version = "` + version + `"`
}
