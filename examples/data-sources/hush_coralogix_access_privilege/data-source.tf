data "hush_coralogix_access_privilege" "example" {
  id = "apr-eu12345678"
}

output "presets" {
  value = data.hush_coralogix_access_privilege.example.presets
}
