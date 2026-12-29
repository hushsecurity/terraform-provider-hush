resource "hush_lua_scan_engine" "project_names" {
  name           = "project-names"
  display_name   = "Internal project names"
  deployment_ids = [hush_deployment.example.id]
  supports_mask  = true

  script = <<-EOT
    function scan(text)
      local findings = {}
      for _, name in ipairs(params.names) do
        if text:find(name, 1, true) then
          findings[#findings + 1] = {
            detection = name, detection_type = "PROJECT_NAME", confidence = 100,
          }
        end
      end
      return findings
    end
  EOT

  params = jsonencode({
    names = ["bluebird", "nightfall"]
  })
}
