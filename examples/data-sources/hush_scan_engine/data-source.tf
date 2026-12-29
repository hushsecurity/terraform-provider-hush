data "hush_scan_engine" "company_dlp" {
  name = "company-dlp"
}

output "company_dlp_scan_engine_id" {
  value = data.hush_scan_engine.company_dlp.id
}
