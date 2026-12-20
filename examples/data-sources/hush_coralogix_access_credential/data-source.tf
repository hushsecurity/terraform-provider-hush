data "hush_coralogix_access_credential" "example" {
  id = "acr-eu12345678"
}

output "team_id" {
  value = data.hush_coralogix_access_credential.example.team_id
}
