# A folder holding SKILL.md and the files it references. Editing any of them
# uploads a new version on the next apply.
resource "hush_skill" "release_notes" {
  source         = "${path.module}/skills/release-notes"
  publish        = true
  deployment_ids = [hush_deployment.gateway.id]

  assignment {
    condition {
      match {
        source   = "user"
        property = "groups"
        op       = "in"
        values   = ["grp-engineering"]
      }
    }
  }
}
