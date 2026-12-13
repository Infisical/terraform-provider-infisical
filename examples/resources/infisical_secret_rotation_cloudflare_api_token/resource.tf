terraform {
  required_providers {
    infisical = {
      # version = <latest version>
      source = "infisical/infisical"
    }
  }
}

provider "infisical" {
  host = "https://app.infisical.com" # Only required if using self hosted instance of Infisical, default is https://app.infisical.com
  auth = {
    universal = {
      client_id     = "<machine-identity-client-id>"
      client_secret = "<machine-identity-client-secret>"
    }
  }
}

resource "infisical_secret_rotation_cloudflare_api_token" "cloudflare-api-token" {
  name          = "cloudflare-api-token-rotation-example"
  project_id    = "<project-id>"
  environment   = "<environment-slug>"
  secret_path   = "<secret-path>" # Root folder is /
  connection_id = "<cloudflare-app-connection-id>"

  parameters = {
    name = "infisical-rotated-token"

    policies = [
      {
        effect               = "allow"
        scope                = "account"
        permission_group_ids = ["<account-permission-group-id>"]
      },
      {
        effect               = "allow"
        scope                = "zones"
        zone_ids             = ["<zone-id>"]
        permission_group_ids = ["<zone-permission-group-id>"]
      }
    ]

    allowed_ips = ["203.0.113.0/24"]
  }

  secrets_mapping = {
    token_id  = "CLOUDFLARE_API_TOKEN_ID"
    api_token = "CLOUDFLARE_API_TOKEN"
  }
}
