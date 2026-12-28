# Edit the DNS records of two zones, from the office network only
resource "hush_cloudflare_access_privilege" "example" {
  name        = "dns-edit-two-zones"
  description = "Edit DNS of example.com and example.net"

  grants {
    effect            = "allow"
    permission_groups = ["DNS Write", "Zone Read"]
    resources {
      type  = "zones"
      zones = ["023e105f4ecef8ad9ca31a8372d0c353", "9a7806061c88ada191ed06f989cc3dac"]
    }
  }

  client_ip {
    in     = ["192.0.2.0/24"]
    not_in = ["192.0.2.128/25"]
  }
}

# Deploy one Worker, given by its tag, from any address
resource "hush_cloudflare_access_privilege" "worker_deploy" {
  name = "deploy-api-worker"

  grants {
    effect            = "allow"
    permission_groups = ["Individual Workers Editor"]
    resources {
      type    = "worker_scripts"
      scripts = ["8ee82b3a2c0f42928b8f14dae4a97121"]
    }
  }

  client_ip {
    all_ips = true
  }
}

# Read and write every R2 bucket in the EU jurisdiction
resource "hush_cloudflare_access_privilege" "r2_eu" {
  name = "r2-eu-read-write"

  grants {
    effect            = "allow"
    permission_groups = ["Workers R2 Storage Bucket Item Write"]
    resources {
      type         = "r2_buckets"
      all_buckets  = true
      jurisdiction = "eu"
    }
  }

  client_ip {
    all_ips = true
  }
}
