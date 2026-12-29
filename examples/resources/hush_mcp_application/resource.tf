# Datadog, in its EU region, on the gateway of one deployment. The catalog
# entry lists the regions to pick from.
data "hush_mcp_catalog_entry" "datadog_app" {
  app_catalog_id = "datadog"
}

resource "hush_mcp_application" "datadog" {
  app_catalog_id = data.hush_mcp_catalog_entry.datadog_app.app_catalog_id
  display_name   = "Datadog"
  deployment_ids = [hush_deployment.gateway.id]
  url_label      = "EU"

  # Ask before any write, and let one destructive tool through with consent
  # rather than blocking it like the rest of its class.
  tool_defaults {
    write = "user_consent"
  }
  tool_operation {
    name      = "delete_datadog_dashboard"
    operation = "user_consent"
  }
  rate_limit {
    target_type = "group"
    target      = "write"
    max_calls   = 30
    window      = 300
  }

  # Mask personal data in every call, but leave one tool alone.
  scan {
    engine_id   = hush_google_dlp_scan_engine.personal_data.id
    target_type = "app"
    action      = "mask"
  }
  scan {
    engine_id   = hush_google_dlp_scan_engine.personal_data.id
    target_type = "tool"
    target      = "search_datadog_logs"
    action      = "disable"
  }

  lifecycle {
    precondition {
      condition     = contains(data.hush_mcp_catalog_entry.datadog_app.urls[*].label, "EU")
      error_message = "Datadog no longer offers an EU address."
    }
    precondition {
      condition     = contains(data.hush_mcp_catalog_entry.datadog_app.tools[*].name, "delete_datadog_dashboard")
      error_message = "Datadog no longer has a delete_datadog_dashboard tool."
    }
  }
}

# GitHub needs an OAuth app you registered with it, and is limited to two
# kinds of agent.
resource "hush_mcp_application" "github" {
  app_catalog_id = "github"
  display_name   = "GitHub"
  description    = "Repositories of the platform team"
  deployment_ids = [hush_deployment.gateway.id]
  allowed_agents = ["claude", "cursor"]
  scopes         = ["repo", "read:org"]

  client_id                = "Iv1.0123456789abcdef"
  client_secret_wo         = var.github_oauth_client_secret
  client_secret_wo_version = "1"

  # Granted to the platform and SRE groups, or to the CTO -- through any agent
  # but one.
  assignment {
    condition {
      match {
        source   = "user"
        property = "groups"
        op       = "in"
        values   = ["grp-platform", "grp-sre"]
      }
      match {
        source   = "user"
        property = "email"
        op       = "eq"
        value    = "cto@example.com"
      }
    }
    condition {
      match {
        source   = "agent"
        property = "id"
        op       = "neq"
        value    = "agt-shared-ci"
      }
    }
  }
}

# Google Workspace servers bill their quota to a Google Cloud project.
resource "hush_mcp_application" "gmail" {
  app_catalog_id    = "gmail"
  display_name      = "Gmail"
  deployment_ids    = [hush_deployment.gateway.id]
  google_project_id = "acme-workspace-mcp"
  assign_all        = true

  client_id                = "0123456789-abcdef.apps.googleusercontent.com"
  client_secret_wo         = var.google_oauth_client_secret
  client_secret_wo_version = "1"
}

# An application of a custom MCP server.
resource "hush_mcp_application" "internal_tools_eu" {
  app_catalog_id = hush_custom_mcp_application.internal_tools.app_catalog_id
  display_name   = "Internal tools (EU)"
  deployment_ids = [hush_deployment.gateway.id]
  url_label      = "eu"
}

# CrowdStrike Falcon takes only client credentials: pick the region, and the
# entry sets the token URL.
resource "hush_mcp_application" "falcon" {
  app_catalog_id = "crowdstrike"
  display_name   = "CrowdStrike Falcon"
  deployment_ids = [hush_deployment.hosted_gateway.id]
  url_label      = "EU-1"

  auth {
    type              = "client_credentials"
    client_id         = "0123456789abcdef0123456789abcdef"
    secret_wo         = var.falcon_client_secret
    secret_wo_version = "1"
  }
}

# Coralogix with team API keys Hush issues from a Coralogix access credential,
# which must serve the application's deployment. The gateway sends the issued
# key in the header the catalog entry sets.
resource "hush_coralogix_access_credential" "gateway" {
  name           = "coralogix-gateway"
  deployment_ids = [hush_deployment.gateway.id]
  region         = "eu2"
  team_id        = "4011234"

  api_key_wo         = var.coralogix_root_api_key
  api_key_wo_version = "1"
}

resource "hush_mcp_application" "coralogix" {
  app_catalog_id = "coralogix"
  display_name   = "Coralogix"
  deployment_ids = [hush_deployment.gateway.id]
  url_label      = "EU2"

  auth {
    type                 = "connector"
    access_credential_id = hush_coralogix_access_credential.gateway.id
    access_privilege_ids = [hush_coralogix_access_privilege.data_querying.id]
  }
}
