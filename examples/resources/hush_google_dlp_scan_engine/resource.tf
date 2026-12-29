resource "hush_google_dlp_scan_engine" "personal_data" {
  name           = "personal-data"
  display_name   = "Personal data (Google DLP)"
  deployment_ids = [hush_deployment.example.id]

  project_id = "acme-dlp"
  region     = "europe-west3"
  info_types = ["EMAIL_ADDRESS", "PHONE_NUMBER", "CREDIT_CARD_NUMBER"]

  credential {
    type              = "gcp_service_account"
    secret_wo         = var.dlp_service_account_key
    secret_wo_version = "1"
  }
}

# An on-prem gateway can use the Google identity it runs as, with no secret.
resource "hush_google_dlp_scan_engine" "on_prem" {
  name           = "personal-data-on-prem"
  display_name   = "Personal data (on-prem)"
  deployment_ids = [hush_deployment.example.id]

  project_id       = "acme-dlp"
  inspect_template = "customer-ids"

  credential {
    type = "gcp_identity"
  }
}
