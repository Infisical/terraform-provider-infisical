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

resource "infisical_app_connection_open_router" "open-router-demo" {
  name        = "open-router-demo"
  description = "This is a demo OpenRouter connection."
  method      = "api-key"
  credentials = {
    api_key = "<OPENROUTER_MANAGEMENT_KEY>"
  }
}
