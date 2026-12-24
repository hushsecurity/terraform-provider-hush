# The policy Hush adds with an application's first Cedar policy.
data "hush_cedar_policy" "github_default" {
  application_id = hush_mcp_application.github.id
  name           = "Allow by default"
  depends_on     = [hush_cedar_policy.github_destructive]
}
