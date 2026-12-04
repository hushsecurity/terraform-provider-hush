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
	cfCred          = "hush_cloudflare_access_credential.test"
	mockCFAccountID = "0123456789abcdef0123456789abcdef"
	mockCFAccount2  = "fedcba9876543210fedcba9876543210"
	mockCFAPIToken  = "mock-cf-root-token"
)

var cfRootMock = &rootCredMock{}

func init() {
	registerMockSetup(cfRootMock.register)
}

func TestAccResourceCloudflareAccessCredential(t *testing.T) {
	var id string
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("cloudflare_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: cloudflareAccessCredentialStep1(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(cfCred, "id", regexp.MustCompile(`^acr-.+$`)),
					resource.TestCheckResourceAttr(cfCred, "name", "test-cf-cred"),
					resource.TestCheckResourceAttr(cfCred, "description", "test cloudflare credential"),
					resource.TestCheckResourceAttr(cfCred, "account_id", mockCFAccountID),
					resource.TestCheckResourceAttr(cfCred, "type", "cloudflare"),
					checkSecretStoreID(cfCred),
					cfRootMock.checkSentToken("test-cf-cred", mockCFAPIToken),
					recordID(cfCred, &id),
				),
			},
			{
				// a change that leaves the token alone does not send it:
				// that would issue new credentials to every policy
				Config: cloudflareAccessCredential("test-cf-cred-renamed", mockCFAccountID,
					`api_token = "`+mockCFAPIToken+`"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cfCred, "name", "test-cf-cred-renamed"),
					resource.TestCheckResourceAttr(cfCred, "secret_store_id", ""),
					cfRootMock.checkSentToken("test-cf-cred-renamed", nil),
					checkIDUnchanged(cfCred, &id),
				),
			},
			{
				Config: cloudflareAccessCredential("test-cf-cred-renamed", mockCFAccountID,
					`api_token = "`+mockCFAPIToken+`-rotated"`),
				Check: resource.ComposeTestCheckFunc(
					cfRootMock.checkSentToken("test-cf-cred-renamed", mockCFAPIToken+"-rotated"),
					checkIDUnchanged(cfCred, &id),
				),
			},
			{
				// a new account needs a new root token
				Config: cloudflareAccessCredential("test-cf-cred-renamed", mockCFAccount2,
					`api_token = "`+mockCFAPIToken+`-rotated"`),
				ExpectError: regexp.MustCompile(`changing account_id requires a new api_token`),
			},
			{
				Config: cloudflareAccessCredential("test-cf-cred-renamed", mockCFAccount2,
					`api_token = "`+mockCFAPIToken+`-account2"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cfCred, "account_id", mockCFAccount2),
					cfRootMock.checkSentToken("test-cf-cred-renamed", mockCFAPIToken+"-account2"),
					checkIDUnchanged(cfCred, &id),
				),
			},
			{
				// moving to the write-only token sends it
				Config: cloudflareAccessCredential("test-cf-cred-renamed", mockCFAccount2,
					`api_token_wo = "`+mockCFAPIToken+`-wo1"`+"\n"+`api_token_wo_version = "1"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cfCred, "api_token", ""),
					resource.TestCheckNoResourceAttr(cfCred, "api_token_wo"),
					resource.TestCheckResourceAttr(cfCred, "api_token_wo_version", "1"),
					cfRootMock.checkSentToken("test-cf-cred-renamed", mockCFAPIToken+"-wo1"),
					checkIDUnchanged(cfCred, &id),
				),
			},
			{
				Config: cloudflareAccessCredential("test-cf-cred-renamed", mockCFAccount2,
					`api_token_wo = "`+mockCFAPIToken+`-wo2"`+"\n"+`api_token_wo_version = "2"`),
				Check: resource.ComposeTestCheckFunc(
					cfRootMock.checkSentToken("test-cf-cred-renamed", mockCFAPIToken+"-wo2"),
					checkIDUnchanged(cfCred, &id),
				),
			},
		},
	})
}

// A refused PATCH leaves the prior token in the state, so the same config
// retries a refused account change.
func TestAccResourceCloudflareAccessCredential_RefusedUpdateRetries(t *testing.T) {
	const name = "test-cf-cred-refused"
	account2 := cloudflareAccessCredential(name, mockCFAccount2, `api_token = "`+mockCFAPIToken+`-account2"`)
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("cloudflare_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: cloudflareAccessCredential(name, mockCFAccountID, `api_token = "`+mockCFAPIToken+`"`),
			},
			{
				// a policy uses the credential
				PreConfig:   func() { cfRootMock.refused.Store(name, true) },
				Config:      account2,
				ExpectError: regexp.MustCompile(`Resource is busy`),
			},
			{
				// the policy is gone
				Config: account2,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cfCred, "account_id", mockCFAccount2),
					cfRootMock.checkSentToken(name, mockCFAPIToken+"-account2"),
				),
			},
		},
	})
}

// A failed status wait follows an accepted PATCH: the state keeps the new
// token, and only a new token version sends it again.
func TestAccResourceCloudflareAccessCredential_FailedSyncKeepsPlan(t *testing.T) {
	const name = "test-cf-cred-sync-fails"
	version := func(v string) string {
		return cloudflareAccessCredential(name, mockCFAccountID,
			`api_token_wo = "`+mockCFAPIToken+`-wo`+v+`"`+"\n"+`api_token_wo_version = "`+v+`"`)
	}
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("cloudflare_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: version("1"),
			},
			{
				PreConfig:   func() { cfRootMock.syncFails.Store(name, true) },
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
				Check:  cfRootMock.checkSentToken(name, mockCFAPIToken+"-wo3"),
			},
		},
	})
}

func TestAccResourceCloudflareAccessCredential_Validation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: cloudflareAccessCredential("test-cf-cred-bad", "0123456789ABCDEF0123456789ABCDEF",
					`api_token = "`+mockCFAPIToken+`"`),
				ExpectError: regexp.MustCompile(`account_id must be 32 lowercase hex characters`),
			},
			{
				// a pasted token often ends in a newline
				Config: cloudflareAccessCredential("test-cf-cred-bad", mockCFAccountID,
					`api_token = "`+mockCFAPIToken+`\n"`),
				ExpectError: regexp.MustCompile(`api_token cannot contain whitespace or control characters`),
			},
			{
				Config: cloudflareAccessCredential("test-cf-cred-bad", mockCFAccountID,
					`api_token = "`+strings.Repeat("a", 4097)+`"`),
				ExpectError: regexp.MustCompile(`api_token must be 1 to 4096 characters, got 4097`),
			},
			{
				Config:      cloudflareAccessCredential("test-cf-cred-bad", mockCFAccountID, `api_token = ""`),
				ExpectError: regexp.MustCompile(`api_token must be 1 to 4096 characters, got 0`),
			},
			{
				Config: cloudflareAccessCredential("test-cf-cred-bad", mockCFAccountID,
					`api_token = "a"`+"\n"+`api_token_wo = "b"`+"\n"+`api_token_wo_version = "1"`),
				ExpectError: regexp.MustCompile(`only one of`),
			},
			{
				Config:      cloudflareAccessCredential("test-cf-cred-bad", mockCFAccountID, ""),
				ExpectError: regexp.MustCompile(`one of .*api_token.*api_token_wo.* must be specified`),
			},
		},
	})
}

func TestAccResourceCloudflareAccessCredential_DeploymentIDsImmutable(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("cloudflare_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: cloudflareAccessCredentialStep1(),
			},
			{
				Config: regexp.MustCompile(regexp.QuoteMeta(mockDeploymentID)).
					ReplaceAllString(cloudflareAccessCredentialStep1(), mockDeploymentID2),
				ExpectError: regexp.MustCompile(`deployment_ids cannot be changed after creation`),
			},
		},
	})
}

func TestAccResourceCloudflareAccessCredential_Import(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("cloudflare_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: cloudflareAccessCredential("test-cf-cred-import", mockCFAccountID,
					`api_token = "`+mockCFAPIToken+`"`),
			},
			{
				ResourceName:            cfCred,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"api_token", "api_token_wo", "api_token_wo_version"},
			},
		},
	})
}

func TestAccDataSourceCloudflareAccessCredential(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("cloudflare_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: cloudflareAccessCredentialStep1() + `
data "hush_cloudflare_access_credential" "test" {
  id = hush_cloudflare_access_credential.test.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.hush_cloudflare_access_credential.test", "id", cfCred, "id"),
					resource.TestCheckResourceAttr("data.hush_cloudflare_access_credential.test", "name", "test-cf-cred"),
					resource.TestCheckResourceAttr(
						"data.hush_cloudflare_access_credential.test", "account_id", mockCFAccountID,
					),
					resource.TestCheckResourceAttr("data.hush_cloudflare_access_credential.test", "type", "cloudflare"),
				),
			},
		},
	})
}

func cloudflareAccessCredentialStep1() string {
	return `
resource "hush_cloudflare_access_credential" "test" {
  name            = "test-cf-cred"
  description     = "test cloudflare credential"
  deployment_ids  = ["` + mockDeploymentID + `"]
  secret_store_id = "sst-mock-store-1"
  account_id      = "` + mockCFAccountID + `"
  api_token       = "` + mockCFAPIToken + `"
}
`
}

// cloudflareAccessCredential renders a credential with the given account and
// token attributes.
func cloudflareAccessCredential(name, accountID, token string) string {
	return `
resource "hush_cloudflare_access_credential" "test" {
  name           = "` + name + `"
  deployment_ids = ["` + mockDeploymentID + `"]
  account_id     = "` + accountID + `"
  ` + token + `
}
`
}

// rootCredMock copies how the Hush API treats a Cloudflare root credential.
type rootCredMock struct {
	// sentTokens holds, per credential name, the api_token the last accepted
	// create or PATCH sent, or nil when it sent none.
	sentTokens sync.Map
	// refused names the credentials whose next PATCH the mock refuses with
	// 409, as the API refuses an account change while a policy uses one.
	refused sync.Map
	// syncFails names the credentials whose next PATCH the mock takes, then
	// reports in error status, as when the access manager refuses the token.
	syncFails sync.Map
	// stored holds, per credential id, a copy of what the mock last stored:
	// the mock merges a PATCH before the hooks run, and a refused one changes
	// nothing.
	stored sync.Map
}

func (m *rootCredMock) register(ms *testutil.MockServer) {
	const route = "access_credentials/cloudflare"
	// The published fixtures predate Cloudflare; the routes are SendGrid's.
	ms.AliasRoutes("access_credentials/sendgrid", route)
	// The Hush API never stores or returns api_token, so dropping it here
	// makes its presence on the merged object mean this request sent it.
	record := func(_ testutil.Operation, obj map[string]any) *testutil.HookError {
		obj["type"] = "cloudflare"
		if name, ok := obj["name"].(string); ok {
			m.sentTokens.Store(name, obj["api_token"])
		}
		delete(obj, "api_token")
		return nil
	}
	ms.OnOperation(route, testutil.OpCreate, record)
	ms.OnOperation(route, testutil.OpUpdate, record)
	inject := func(op testutil.Operation, obj map[string]any) *testutil.HookError {
		name, _ := obj["name"].(string)
		id, _ := obj["id"].(string)
		if op == testutil.OpUpdate {
			if _, ok := m.refused.LoadAndDelete(name); ok {
				prev, _ := m.stored.Load(id)
				clear(obj)
				maps.Copy(obj, prev.(map[string]any))
				m.sentTokens.Delete(name)
				return &testutil.HookError{Status: http.StatusConflict, Detail: "Resource is busy"}
			}
			obj["status"], obj["status_detail"] = "ok", ""
			if _, ok := m.syncFails.LoadAndDelete(name); ok {
				obj["status"], obj["status_detail"] = "error", "the access manager refused the root token"
			}
		}
		m.stored.Store(id, maps.Clone(obj))
		return nil
	}
	ms.OnOperation(route, testutil.OpCreate, inject)
	ms.OnOperation(route, testutil.OpUpdate, inject)
}

// checkSentToken asserts what api_token the last request for the named
// credential sent: want, or none when want is nil.
func (m *rootCredMock) checkSentToken(name string, want any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got, ok := m.sentTokens.Load(name)
		if !ok {
			return fmt.Errorf("no request for credential %q reached the API", name)
		}
		if got != want {
			return fmt.Errorf("credential %q: the last request sent api_token %v, want %v", name, got, want)
		}
		return nil
	}
}
