# Create a Unit dynamic access credential from an Org API token holding every
# scope the privileges hand out
resource "hush_unit_access_credential" "example" {
  name           = "unit-live"
  description    = "Unit live environment"
  deployment_ids = [hush_deployment.example.id]
  environment    = "live"

  api_token_wo         = var.unit_org_api_token
  api_token_wo_version = "1"
}
