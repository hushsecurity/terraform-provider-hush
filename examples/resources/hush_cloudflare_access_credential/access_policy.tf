# Deliver the token under the names wrangler, the Cloudflare Terraform
# provider and cloudflare-go read
resource "hush_access_policy" "cloudflare_example" {
  name                 = "prod-cloudflare-dns-policy"
  access_credential_id = hush_cloudflare_access_credential.example.id
  access_privilege_ids = [hush_cloudflare_access_privilege.example.id]
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  env_delivery_config {
    name = "CLOUDFLARE_API_TOKEN"
    key  = "api_token"
  }

  env_delivery_config {
    name = "CLOUDFLARE_ACCOUNT_ID"
    key  = "account_id"
  }
}
