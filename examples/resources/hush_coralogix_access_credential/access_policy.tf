# Send-Your-Data keys for the OpenTelemetry collectors, under the name
# Coralogix's otel-integration Helm chart reads
resource "hush_access_policy" "coralogix_collectors" {
  name                 = "coralogix-otel-collectors"
  access_credential_id = hush_coralogix_access_credential.example.id
  access_privilege_ids = [hush_coralogix_access_privilege.send_data.id]
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "observability"
  }

  env_delivery_config {
    name = "CORALOGIX_PRIVATE_KEY"
    key  = "api_key"
  }
}

# Team keys for a metrics query job, with a URL built on the domain
resource "hush_access_policy" "coralogix_metrics_query" {
  name                 = "coralogix-metrics-query"
  access_credential_id = hush_coralogix_access_credential.example.id
  access_privilege_ids = [hush_coralogix_access_privilege.metrics_read.id]
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "reporting"
  }

  env_delivery_config {
    name = "CORALOGIX_API_KEY"
    key  = "api_key"
  }

  env_delivery_config {
    name = "CORALOGIX_METRICS_URL"
    type = "template"
    key  = "https://api.$${domain}/metrics/api/v1"
  }
}
