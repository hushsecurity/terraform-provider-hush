data "hush_unit_access_credential" "example" {
  id = "acr-eu12345678"
}

output "user_id" {
  value = data.hush_unit_access_credential.example.user_id
}
