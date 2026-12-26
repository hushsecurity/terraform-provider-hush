package acc_tests

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

const ec2RoleArn = "arn:aws:iam::123456789012:role/payments"

// An aws-ec2: policy whose provider id and role come from other resources, so
// both are unknown at plan time; moved to k8s:, which must clear
// oidc_provider_id at the API, then back to aws-ec2:, which must set it again.
func TestAccResourceAccessPolicyAwsEc2(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("access_policy", "v1/access_policies"),
		Steps: []resource.TestStep{
			{
				Config: ec2PolicyProvider + ec2Policy,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"hush_access_policy.ec2", "oidc_provider_id", "hush_oidc_provider.ec2", "id"),
					resource.TestCheckResourceAttr("hush_access_policy.ec2", "attestation_criteria.0.type", "aws-ec2:role"),
					resource.TestCheckResourceAttr("hush_access_policy.ec2", "attestation_criteria.0.value", ec2RoleArn),
					resource.TestCheckResourceAttr("hush_access_policy.ec2", "attestation_criteria.1.type", "aws-ec2:role-tag"),
					resource.TestCheckResourceAttr("hush_access_policy.ec2", "attestation_criteria.1.key", "team"),
					resource.TestCheckResourceAttr("hush_access_policy.ec2", "attestation_criteria.1.value", "payments"),
				),
			},
			{
				Config: ec2PolicyProvider + `
resource "hush_access_policy" "ec2" {
  name                 = "ec2-policy"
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

data "hush_access_policy" "ec2" {
  id = hush_access_policy.ec2.id

  # Read after the update, not at plan time.
  depends_on = [hush_access_policy.ec2]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.hush_access_policy.ec2", "oidc_provider_id", ""),
					resource.TestCheckResourceAttr("data.hush_access_policy.ec2", "attestation_criteria.0.type", "k8s:ns"),
				),
			},
			{
				Config: ec2PolicyProvider + ec2Policy + `
data "hush_access_policy" "ec2" {
  id = hush_access_policy.ec2.id

  depends_on = [hush_access_policy.ec2]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"data.hush_access_policy.ec2", "oidc_provider_id", "hush_oidc_provider.ec2", "id"),
					resource.TestCheckResourceAttr("data.hush_access_policy.ec2", "attestation_criteria.0.type", "aws-ec2:role"),
				),
			},
		},
	})
}

func TestAccResourceAccessPolicyAwsEc2PlanChecks(t *testing.T) {
	withProvider := `oidc_provider_id = "uca-mock"`
	role := ec2Criterion("aws-ec2:role", "", ec2RoleArn)
	cases := map[string]struct {
		provider, criteria, delivery string
		err                          string
	}{
		"jwt criteria": {
			provider: withProvider,
			criteria: ec2Criterion("jwt:eq", `key = "sub"`, ec2RoleArn),
			err:      `expected attestation_criteria.0.type to be one of`,
		},
		"aws-ec2 and k8s criteria mixed": {
			provider: withProvider,
			criteria: role + k8sNsCriterion,
			err:      `'aws-ec2:' attestation criteria cannot be mixed with other types`,
		},
		"aws-ec2 criteria without a provider": {
			criteria: role,
			err:      `oidc_provider_id is required with 'aws-ec2:' attestation criteria`,
		},
		"a provider without aws-ec2 criteria": {
			provider: withProvider,
			criteria: k8sNsCriterion,
			err:      `oidc_provider_id requires at least one 'aws-ec2:' attestation criterion`,
		},
		// The role's ARN names the account already.
		"an account criterion": {
			provider: withProvider,
			criteria: role + ec2Criterion("aws-ec2:account", "", "123456789012"),
			err:      `expected attestation_criteria.1.type to be one of`,
		},
		"volume delivery to a token caller": {
			provider: withProvider,
			criteria: role,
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
			delivery := tc.delivery
			if delivery == "" {
				delivery = sdkDelivery
			}
			resource.ParallelTest(t, resource.TestCase{
				ProviderFactories: providerFactories,
				Steps: []resource.TestStep{{
					Config:      badPolicy(tc.provider, tc.criteria+delivery),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(regexp.QuoteMeta(tc.err)),
				}},
			})
		})
	}
}

// A criterion of a type unknown at plan time may be the aws-ec2: one a provider
// needs.
func TestAccResourceAccessPolicyAwsEc2PlanUnknowns(t *testing.T) {
	criterion := `
  attestation_criteria {
    type  = terraform_data.unknown.output
    value = "` + ec2RoleArn + `"
  }
`
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "terraform_data" "unknown" {
  input = "x"
}
` + badPolicy(`oidc_provider_id = "uca-mock"`, criterion+sdkDelivery),
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		}},
	})
}

func badPolicy(provider, body string) string {
	return `
resource "hush_access_policy" "bad" {
  name                 = "bad"
  access_credential_id = "` + mockAccessCredentialID + `"
  deployment_ids       = ["` + mockDeploymentID + `"]
  ` + provider + `
` + body + `
}
`
}

const ec2PolicyProvider = `
resource "hush_oidc_provider" "ec2" {
  name     = "ec2-policy-provider"
  type     = "aws"
  issuer   = "` + oidcAwsIssuer + `"
  audience = "hush"
}
`

const ec2Policy = `
resource "terraform_data" "role" {
  input = "` + ec2RoleArn + `"
}

resource "hush_access_policy" "ec2" {
  name                 = "ec2-policy"
  access_credential_id = "` + mockAccessCredentialID + `"
  deployment_ids       = ["` + mockDeploymentID + `"]
  oidc_provider_id     = hush_oidc_provider.ec2.id

  attestation_criteria {
    type  = "aws-ec2:role"
    value = terraform_data.role.output
  }

  attestation_criteria {
    type  = "aws-ec2:role-tag"
    key   = "team"
    value = "payments"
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

func ec2Criterion(typ, key, value string) string {
	return `
  attestation_criteria {
    type  = "` + typ + `"
    ` + key + `
    value = "` + value + `"
  }
`
}
