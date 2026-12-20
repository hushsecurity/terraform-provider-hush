# A Send-Your-Data key, for OpenTelemetry collectors and log shippers.
# SendData cannot be mixed with any other preset or permission.
resource "hush_coralogix_access_privilege" "send_data" {
  name    = "coralogix-send-data"
  presets = ["SendData"]
}

# A team key that runs PromQL queries, and nothing else
resource "hush_coralogix_access_privilege" "metrics_read" {
  name        = "coralogix-metrics-read"
  description = "Query metrics"
  permissions = ["metrics.data-api#high:ReadData"]
}

# A team key that queries metrics and logs
resource "hush_coralogix_access_privilege" "data_querying" {
  name    = "coralogix-data-querying"
  presets = ["DataQuerying"]
}
