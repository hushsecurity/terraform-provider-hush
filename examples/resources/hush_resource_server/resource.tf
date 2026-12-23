resource "hush_resource_server" "orders_api" {
  name         = "orders-api"
  display_name = "Orders API"
  audience     = "https://api.example.com/orders"

  scope {
    name        = "accounts:read"
    description = "Read accounts"
  }
  scope {
    name        = "trades:write"
    description = "Place trades"
  }

  token_lifetime = 900

  token_claim {
    name  = "teams"
    type  = "attribute"
    value = "groups"
  }
  token_claim {
    name  = "full_name"
    type  = "cel"
    value = "user.given_name + \" \" + user.family_name"
  }
  token_claim {
    name  = "app"
    type  = "cel"
    value = "{\"client_id\": \"orders-api\"}"
  }
}
