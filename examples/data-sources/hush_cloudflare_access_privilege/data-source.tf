data "hush_cloudflare_access_privilege" "example" {
  id = "apr-eu12345678"
}

output "cloudflare_grants" {
  value = data.hush_cloudflare_access_privilege.example.grants
}

output "cloudflare_client_ip" {
  value = data.hush_cloudflare_access_privilege.example.client_ip
}
