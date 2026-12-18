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

resource "infisical_secret_rotation_oracledb_credentials" "oracledb-credentials" {
  name          = "oracledb-credentials-secret-rotation-example"
  project_id    = "<project-id>"
  environment   = "<environment-slug>"
  secret_path   = "<secret-path>" # Root folder is /
  connection_id = "<app-connection-id>"

  # rotation_version = 1 # Increment to rotate the secrets immediately

  parameters = {
    username1 = "INFISICAL_USER_1"
    username2 = "INFISICAL_USER_2"
  }

  secrets_mapping = {
    username = "ORACLEDB_USERNAME"
    password = "ORACLEDB_PASSWORD"
  }
}