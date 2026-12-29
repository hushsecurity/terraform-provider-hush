resource "hush_microsoft_purview_scan_engine" "purview" {
  name           = "purview"
  display_name   = "Microsoft Purview"
  deployment_ids = [hush_deployment.example.id]

  tenant_id = "11111111-1111-1111-1111-111111111111"

  # Evaluate for the caller, and for this user when the caller isn't in the tenant.
  use_entra_user = true
  user_id        = "22222222-2222-2222-2222-222222222222"

  credential {
    type              = "entra_client_secret"
    client_id         = "33333333-3333-3333-3333-333333333333"
    secret_wo         = var.purview_client_secret
    secret_wo_version = "1"
  }
}

# An on-prem gateway can use the Entra app its pod is federated with, with no secret.
resource "hush_microsoft_purview_scan_engine" "purview_on_prem" {
  name           = "purview-on-prem"
  display_name   = "Microsoft Purview (on-prem)"
  deployment_ids = [hush_deployment.example.id]

  tenant_id = "11111111-1111-1111-1111-111111111111"
  user_id   = "22222222-2222-2222-2222-222222222222"

  credential {
    type = "entra_identity"
  }
}
