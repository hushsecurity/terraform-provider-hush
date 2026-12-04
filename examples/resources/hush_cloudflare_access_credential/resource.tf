# Create a Cloudflare dynamic access credential
resource "hush_cloudflare_access_credential" "example" {
  name           = "prod-cloudflare"
  description    = "Production Cloudflare account"
  deployment_ids = [hush_deployment.example.id]
  account_id     = "0123456789abcdef0123456789abcdef"

  api_token_wo         = var.cloudflare_root_api_token
  api_token_wo_version = "1"
}
