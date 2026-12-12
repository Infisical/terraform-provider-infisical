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

resource "infisical_secret_rotation_open_router_api_key" "open-router-api-key" {
  name          = "open-router-api-key-rotation-example"
  project_id    = "<project-id>"
  environment   = "<environment-slug>"
  secret_path   = "<secret-path>" # Root folder is /
  connection_id = "<app-connection-id>"

  parameters = {
    name                  = "<openrouter-api-key-name>"
    workspace_id          = "<openrouter-workspace-id>" # Optional, defaults to the management key's default workspace
    limit                 = 100                         # Optional, spending limit in USD per created API key
    limit_reset           = "monthly"                   # Optional, one of daily, weekly or monthly
    include_byok_in_limit = false                       # Optional
  }

  secrets_mapping = {
    api_key = "OPENROUTER_API_KEY"
  }
}
