data "hush_unit_access_privilege" "example" {
  id = "apr-eu12345678"
}

output "scopes" {
  value = data.hush_unit_access_privilege.example.scopes
}
