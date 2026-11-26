# A token that reads customers and accounts, from two egress addresses
resource "hush_unit_access_privilege" "example" {
  name        = "unit-read-customers"
  description = "Read customers and accounts"
  scopes      = ["customers", "accounts"]
  source_ips  = ["203.0.113.7", "203.0.113.8"]
}

# A token that reads statements, from any address
resource "hush_unit_access_privilege" "anywhere" {
  name           = "unit-read-statements"
  scopes         = ["statements"]
  all_source_ips = true
}

# A token that reads one account and what is under it, from any address
resource "hush_unit_access_privilege" "one_account" {
  name           = "unit-read-one-account"
  scopes         = ["accounts", "transactions"]
  all_source_ips = true

  resources {
    type = "account"
    ids  = ["10000"]
  }
}
