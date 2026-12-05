data "hush_cloudflare_access_credential" "example" {
  id = "acr-eu12345678"
}

output "cloudflare_account_id" {
  value = data.hush_cloudflare_access_credential.example.account_id
}
