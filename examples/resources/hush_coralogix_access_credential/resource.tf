# Create a Coralogix dynamic access credential from a team API key with the
# APIKeys preset
resource "hush_coralogix_access_credential" "example" {
  name           = "coralogix-production"
  description    = "Coralogix production team"
  deployment_ids = [hush_deployment.example.id]
  region         = "eu2"
  team_id        = "4011234"

  api_key_wo         = var.coralogix_root_api_key
  api_key_wo_version = "1"
}
