# Single account AWS integration with onboarding module
resource "hush_aws_integration" "example" {
  name        = "my-aws-integration"
  description = "AWS integration using IAM role"

  # Role ARN from onboarding module
  role_arn = module.hush_aws_onboard.role_arn
}

# AWS onboarding module creates IAM role with required permissions
module "hush_aws_onboard" {
  source = "hushsecurity/onboard/aws"

  hush_org_id = "org-xxxxxxxxxxxx" # Your Hush org ID

  # Optional: restrict to specific regions
  # allowed_regions = ["us-east-1", "us-west-2"]
}

# Multi-account AWS integration through a StackSet
resource "hush_aws_integration" "stackset" {
  name            = "my-aws-stackset-integration"
  cf_stackset_arn = module.hush_aws_stackset.stackset_arn
  unique_suffix   = module.hush_aws_stackset.unique_suffix
  role_prefix     = module.hush_aws_stackset.role_prefix
}

module "hush_aws_stackset" {
  source = "hushsecurity/onboard/aws"

  type                    = "stackset"
  hush_org_id             = "org-xxxxxxxxxxxx" # Your Hush org ID
  organizational_unit_ids = ["ou-xxxx-xxxxxxxx"]
}
