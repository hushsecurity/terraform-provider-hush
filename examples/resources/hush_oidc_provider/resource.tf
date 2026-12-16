# An AWS account's outbound identity federation issuer, the issuer_identifier
# of the aws provider's aws_iam_outbound_web_identity_federation. Workloads
# whose IAM role may call sts:GetWebIdentityToken present that token to an
# access manager running without SPIRE, such as on EC2, instead of a SPIRE
# identity. Hush derives the jwks_uri from the issuer.
resource "hush_oidc_provider" "aws" {
  name     = "prod-aws-account"
  type     = "aws"
  issuer   = "https://0123abcd-0000-4000-8000-0123456789ab.tokens.sts.global.api.aws"
  audience = "hush-access-manager"

  # Changing type replaces the provider, and Hush refuses to delete one an
  # access policy still uses: create the new one first.
  lifecycle {
    create_before_destroy = true
  }
}

# Any other issuer, such as a self-hosted GitLab's CI job tokens.
resource "hush_oidc_provider" "gitlab" {
  name        = "gitlab-ci"
  description = "CI jobs of gitlab.example.com"
  issuer      = "https://gitlab.example.com"
  audience    = "hush-access-manager"
  jwks_uri    = "https://gitlab.example.com/oauth/discovery/keys"
}
