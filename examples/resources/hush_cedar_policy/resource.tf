# Only the platform group can use GitHub's destructive tools.
resource "hush_cedar_policy" "github_destructive" {
  application_id = hush_mcp_application.github.id
  name           = "Destructive tools for platform only"

  policy = <<-EOT
    forbid (principal, action, resource)
    when { resource.class == "destructive" }
    unless { principal in Group::"platform" };
  EOT
}

# Log what a policy would block before enforcing it. Days are in UTC. To keep policies in their
# own files, use policy = file("${path.module}/weekdays.cedar").
resource "hush_cedar_policy" "github_weekdays" {
  application_id = hush_mcp_application.github.id
  name           = "No writes on weekends"
  mode           = "monitor"

  policy = <<-EOT
    forbid (principal, action, resource)
    when {
      resource.class != "read" &&
      ["Saturday", "Sunday"].contains(context.weekday)
    };
  EOT
}
