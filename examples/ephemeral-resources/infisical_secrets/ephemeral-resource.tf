terraform {
  required_providers {
    infisical = {
      # version = <latest version>
      source = "infisical/infisical"
    }
    postgresql = {
      source  = "cyrilgdn/postgresql"
      version = "1.25.0"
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

ephemeral "infisical_secrets" "postgres" {
  env_slug          = "dev"
  workspace_id      = "PROJECT_ID"
  folder_path       = "/postgres"
  include_imports   = true
  view_secret_value = true
}

provider "postgresql" {
  host     = ephemeral.infisical_secrets.postgres.secrets["POSTGRES_HOST"].value
  port     = tonumber(ephemeral.infisical_secrets.postgres.secrets["POSTGRES_PORT"].value)
  username = ephemeral.infisical_secrets.postgres.secrets["POSTGRES_USERNAME"].value
  password = ephemeral.infisical_secrets.postgres.secrets["POSTGRES_PASSWORD"].value
}
