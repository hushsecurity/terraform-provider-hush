package acc_tests

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

const jwtRoleArn = "arn:aws:iam::123456789012:role/payments"

// A JWT policy whose provider id and sub value come from other resources, so
// both are unknown at plan time; moved to k8s:, which must clear
// oidc_provider_id at the API, then back to jwt:, which must set it again.
func TestAccResourceAccessPolicyJwt(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("access_policy", "v1/access_policies"),
		Steps: []resource.TestStep{
			{
				Config: jwtPolicyProvider + jwtPolicy,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"hush_access_policy.jwt", "oidc_provider_id", "hush_oidc_provider.jwt", "id"),
					resource.TestCheckResourceAttr("hush_access_policy.jwt", "attestation_criteria.0.type", "jwt:eq"),
					resource.TestCheckResourceAttr("hush_access_policy.jwt", "attestation_criteria.0.key", "sub"),
					resource.TestCheckResourceAttr("hush_access_policy.jwt", "attestation_criteria.0.value", jwtRoleArn),
				),
			},
			{
				Config: jwtPolicyProvider + `
resource "hush_access_policy" "jwt" {
  name                 = "jwt-policy"
  access_credential_id = "` + mockAccessCredentialID + `"
  deployment_ids       = ["` + mockDeploymentID + `"]

  attestation_criteria {
    type  = "k8s:ns"
    value = "payments"
  }

  sdk_delivery_config {
    secret_name = "payments"
    items {
      name = "password"
    }
  }
}

data "hush_access_policy" "jwt" {
  id = hush_access_policy.jwt.id

  # Read after the update, not at plan time.
  depends_on = [hush_access_policy.jwt]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.hush_access_policy.jwt", "oidc_provider_id", ""),
					resource.TestCheckResourceAttr("data.hush_access_policy.jwt", "attestation_criteria.0.type", "k8s:ns"),
				),
			},
			{
				Config: jwtPolicyProvider + jwtPolicy + `
data "hush_access_policy" "jwt" {
  id = hush_access_policy.jwt.id

  depends_on = [hush_access_policy.jwt]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"data.hush_access_policy.jwt", "oidc_provider_id", "hush_oidc_provider.jwt", "id"),
					resource.TestCheckResourceAttr("data.hush_access_policy.jwt", "attestation_criteria.0.type", "jwt:eq"),
				),
			},
		},
	})
}

func TestAccResourceAccessPolicyJwtPlanChecks(t *testing.T) {
	cases := map[string]struct {
		provider, criteria, delivery string
		err                          string
	}{
		"jwt and k8s criteria mixed": {
			provider: `oidc_provider_id = "uca-mock"`,
			criteria: jwtCriterion("jwt:eq", `key = "sub"`, jwtRoleArn) + k8sNsCriterion,
			delivery: sdkDelivery,
			err:      `'jwt:' attestation criteria cannot be mixed with other types`,
		},
		"jwt criteria without a provider": {
			criteria: jwtCriterion("jwt:eq", `key = "sub"`, jwtRoleArn),
			delivery: sdkDelivery,
			err:      `oidc_provider_id is required with 'jwt:' attestation criteria`,
		},
		"a provider without jwt criteria": {
			provider: `oidc_provider_id = "uca-mock"`,
			criteria: k8sNsCriterion,
			delivery: sdkDelivery,
			err:      `oidc_provider_id requires at least one 'jwt:' attestation criterion`,
		},
		"jwt criterion without key": {
			provider: `oidc_provider_id = "uca-mock"`,
			criteria: jwtCriterion("jwt:eq", "", jwtRoleArn),
			delivery: sdkDelivery,
			err:      `attestation criterion jwt:eq needs key, the claim name`,
		},
		"jwt key with a colon": {
			provider: `oidc_provider_id = "uca-mock"`,
			criteria: jwtCriterion("jwt:pfx", `key = "https://sts.amazonaws.com/:account"`, "1"),
			delivery: sdkDelivery,
			err:      `attestation criterion jwt:pfx: key cannot contain ':'`,
		},
		"jwt criterion with an empty value": {
			provider: `oidc_provider_id = "uca-mock"`,
			criteria: jwtCriterion("jwt:sfx", `key = "sub"`, ""),
			delivery: sdkDelivery,
			err:      `attestation criterion jwt:sfx needs a value`,
		},
		"volume delivery to a JWT caller": {
			provider: `oidc_provider_id = "uca-mock"`,
			criteria: jwtCriterion("jwt:eq", `key = "sub"`, jwtRoleArn),
			delivery: `
  volume_delivery_config {
    mount_point = "/etc/secrets"
    item {
      path = "password"
    }
  }
`,
			err: `delivery type 'volume' is not supported with oidc_provider_id`,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			resource.ParallelTest(t, resource.TestCase{
				ProviderFactories: providerFactories,
				Steps: []resource.TestStep{{
					Config: `
resource "hush_access_policy" "bad" {
  name                 = "bad"
  access_credential_id = "` + mockAccessCredentialID + `"
  deployment_ids       = ["` + mockDeploymentID + `"]
  ` + tc.provider + `
` + tc.criteria + tc.delivery + `
}
`,
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(regexp.QuoteMeta(tc.err)),
				}},
			})
		})
	}
}

const jwtPolicyProvider = `
resource "hush_oidc_provider" "jwt" {
  name     = "jwt-policy-provider"
  type     = "aws"
  issuer   = "` + oidcAwsIssuer + `"
  audience = "hush"
}
`

const jwtPolicy = `
resource "terraform_data" "role" {
  input = "` + jwtRoleArn + `"
}

resource "hush_access_policy" "jwt" {
  name                 = "jwt-policy"
  access_credential_id = "` + mockAccessCredentialID + `"
  deployment_ids       = ["` + mockDeploymentID + `"]
  oidc_provider_id     = hush_oidc_provider.jwt.id

  attestation_criteria {
    type  = "jwt:eq"
    key   = "sub"
    value = terraform_data.role.output
  }

  sdk_delivery_config {
    secret_name = "payments"
    items {
      name = "password"
    }
  }
}
`

const k8sNsCriterion = `
  attestation_criteria {
    type  = "k8s:ns"
    value = "payments"
  }
`

const sdkDelivery = `
  sdk_delivery_config {
    secret_name = "payments"
    items {
      name = "password"
    }
  }
`

func jwtCriterion(typ, key, value string) string {
	return `
  attestation_criteria {
    type  = "` + typ + `"
    ` + key + `
    value = "` + value + `"
  }
`
}
