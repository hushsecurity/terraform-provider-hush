package acc_tests

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// Tags set at create reach the resource and its data source; changing them
// updates in place, and removing them from the config clears them. Each update
// is read back through the data source in a step of its own, as right after
// apply the resource state holds the planned value.
func TestAccResourcePlaintextAccessCredential_tags(t *testing.T) {
	const addr = "hush_plaintext_access_credential.test"
	const ds = "data.hush_plaintext_access_credential.test"
	var id string
	set := map[string]string{"owner": "payments", "team.name": "core", "pci": ""}
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("plaintext_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: plaintextTagsConfig(`{ owner = "payments", "team.name" = "core", pci = "" }`) +
					plaintextAccessCredentialDataSource,
				Check: resource.ComposeTestCheckFunc(
					checkTags(addr, set),
					checkTags(ds, set),
					recordID(addr, &id),
				),
			},
			{
				Config: plaintextTagsConfig(`{ env = "prod" }`),
				Check:  checkIDUnchanged(addr, &id),
			},
			{
				Config: plaintextTagsConfig(`{ env = "prod" }`) + plaintextAccessCredentialDataSource,
				Check:  checkTags(ds, map[string]string{"env": "prod"}),
			},
			{
				Config: plaintextTagsConfig(""),
				Check:  checkIDUnchanged(addr, &id),
			},
			{
				Config: plaintextTagsConfig("") + plaintextAccessCredentialDataSource,
				Check:  checkTags(ds, map[string]string{}),
			},
		},
	})
}

// A dynamic credential type carries tags through the same create and update.
func TestAccResourcePostgresAccessCredential_tags(t *testing.T) {
	const addr = "hush_postgres_access_credential.test"
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("postgres_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: postgresTagsConfig(`{ owner = "payments" }`),
				Check:  checkTags(addr, map[string]string{"owner": "payments"}),
			},
			{
				Config: postgresTagsConfig(`{ owner = "identity", criticality = "high" }`),
			},
			{
				Config: postgresTagsConfig(`{ owner = "identity", criticality = "high" }`) + postgresTagsDataSource,
				Check: checkTags("data.hush_postgres_access_credential.test",
					map[string]string{"owner": "identity", "criticality": "high"}),
			},
		},
	})
}

func TestAccResourceCloudflareAccessCredential_tags(t *testing.T) {
	const ds = "data.hush_cloudflare_access_credential.test"
	config := func(tags string) string {
		return cloudflareAccessCredential("test-cf-tags", mockCFAccountID,
			`api_token = "`+mockCFAPIToken+`"`+"\n"+tagsLine(tags)) + `
data "hush_cloudflare_access_credential" "test" {
  id = hush_cloudflare_access_credential.test.id
}
`
	}
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("cloudflare_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: config(`{ owner = "payments" }`),
				Check: resource.ComposeTestCheckFunc(
					checkTags(cfCred, map[string]string{"owner": "payments"}),
					checkTags(ds, map[string]string{"owner": "payments"}),
				),
			},
			{Config: config(`{ owner = "identity" }`)},
			{
				Config: config(`{ owner = "identity" }`),
				Check:  checkTags(ds, map[string]string{"owner": "identity"}),
			},
		},
	})
}

func TestAccResourceAccessPolicy_tags(t *testing.T) {
	const addr = "hush_access_policy.test"
	var id string
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("access_policy", "v1/access_policies"),
		Steps: []resource.TestStep{
			{
				Config: policyTagsConfig(`{ owner = "payments", env = "prod" }`),
				Check: resource.ComposeTestCheckFunc(
					checkTags(addr, map[string]string{"owner": "payments", "env": "prod"}),
					recordID(addr, &id),
				),
			},
			{
				Config: policyTagsConfig(""),
				Check:  checkIDUnchanged(addr, &id),
			},
			{
				Config: policyTagsConfig("") + policyTagsDataSource,
				Check:  checkTags("data.hush_access_policy.test", map[string]string{}),
			},
		},
	})
}

// A tag value known only at apply, here another credential's id, passes the
// plan-time checks and reaches the API.
func TestAccResourceAccessPolicy_tagsUnknownAtPlan(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("access_policy", "v1/access_policies"),
		Steps: []resource.TestStep{
			{
				Config: `
resource "hush_plaintext_access_credential" "other" {
  name           = "other"
  deployment_ids = ["` + mockDeploymentID + `"]
  secret         = "s3cr3t-value"
}
` + policyTagsConfig(`{ source = hush_plaintext_access_credential.other.id }`),
				Check: resource.TestCheckResourceAttrPair(
					"hush_access_policy.test", "tags.source",
					"hush_plaintext_access_credential.other", "id"),
			},
		},
	})
}

// Midgard counts a value's characters, not bytes: 63 two-byte letters fit.
func TestAccResourcePlaintextAccessCredential_tagsNonASCII(t *testing.T) {
	value := strings.Repeat("é", 63)
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("plaintext_access_credential", "v1/access_credentials"),
		Steps: []resource.TestStep{
			{
				Config: plaintextTagsConfig(`{ owner = "` + value + `" }`),
				Check:  checkTags("hush_plaintext_access_credential.test", map[string]string{"owner": value}),
			},
		},
	})
}

// Tags midgard would refuse fail the plan instead of the apply.
func TestAccTags_invalid(t *testing.T) {
	many := make([]string, 21)
	for i := range many {
		many[i] = fmt.Sprintf("k%d = \"v\"", i)
	}
	cases := []struct {
		tags string
		err  string
	}{
		{`{ "9owner" = "payments" }`, `tag key "9owner" must be 1-63 characters`},
		{`{ "` + strings.Repeat("a", 64) + `" = "x" }`, `must be 1-63 characters`},
		{`{ owner = "` + strings.Repeat("a", 64) + `" }`, `tag "owner": the value must be at most 63 characters, got 64`},
		{`{ owner = "` + strings.Repeat("é", 64) + `" }`, `tag "owner": the value must be at most 63 characters, got 64`},
		{"{ " + strings.Join(many, ", ") + " }", `at most 20 tags are allowed, got 21`},
	}
	for _, tc := range cases {
		resource.UnitTest(t, resource.TestCase{
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{
				{Config: plaintextTagsConfig(tc.tags), ExpectError: regexp.MustCompile(tc.err)},
				{Config: policyTagsConfig(tc.tags), ExpectError: regexp.MustCompile(tc.err)},
			},
		})
	}
}

func checkTags(addr string, want map[string]string) resource.TestCheckFunc {
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(addr, "tags.%", fmt.Sprint(len(want))),
	}
	for k, v := range want {
		checks = append(checks, resource.TestCheckResourceAttr(addr, "tags."+k, v))
	}
	return resource.ComposeTestCheckFunc(checks...)
}

func tagsLine(tags string) string {
	if tags == "" {
		return ""
	}
	return "  tags = " + tags + "\n"
}

func plaintextTagsConfig(tags string) string {
	return `
resource "hush_plaintext_access_credential" "test" {
  name           = "test-plaintext-cred"
  deployment_ids = ["` + mockDeploymentID + `"]
  secret         = "s3cr3t-value"
` + tagsLine(tags) + `}
`
}

func postgresTagsConfig(tags string) string {
	return `
resource "hush_postgres_access_credential" "test" {
  name           = "test-postgres-cred"
  deployment_ids = ["` + mockDeploymentID + `"]
  db_name        = "testdb"
  host           = "test-db.example.com"
  username       = "testuser"
  password       = "testpassword123"
` + tagsLine(tags) + `}
`
}

func policyTagsConfig(tags string) string {
	return `
resource "hush_access_policy" "test" {
  name                 = "test-policy"
  access_credential_id = "` + mockAccessCredentialID + `"
  deployment_ids       = ["` + mockDeploymentID + `"]
` + tagsLine(tags) + `
  attestation_criteria {
    type  = "k8s:ns"
    value = "default"
  }

  env_delivery_config {
    key  = "port"
    name = "PORT"
    type = "key"
  }
}
`
}

const postgresTagsDataSource = `
data "hush_postgres_access_credential" "test" {
  id = hush_postgres_access_credential.test.id
}
`

const policyTagsDataSource = `
data "hush_access_policy" "test" {
  id = hush_access_policy.test.id
}
`
