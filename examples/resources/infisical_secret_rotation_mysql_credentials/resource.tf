terraform {
  required_providers {
    infisical = {
      # version = <latest version>
      source = "infisical/infisical"
    }
  }
}

provider "infisical" {
  host = "http://localhost:8080"
  auth = {
    universal = {
      client_id     = "41125ab4-1f35-4c7f-ba6b-71173e153511"
      client_secret = "4049cd15fa4755fc2df9c830963689b410c84e653694b5e1d376540422a49f36"
    }
  }
}

variable "project_id" {
  type        = string
  description = "The ID of the project the machine identity belongs to."
}

resource "infisical_app_connection_mysql" "mysql" {
  name       = "rotation-test-mysql"
  project_id = var.project_id
  method     = "username-and-password"
  credentials = {
    # The Infisical API runs in Docker, so it reaches MySQL by container name on the infisical_default network.
    host        = "infisical-rotation-mysql"
    port        = 3306
    database    = "rotation_test"
    username    = "infisical_admin"
    password    = "5c2ecf10d0a4747cdd70b418ec21038a"
    ssl_enabled = false
  }
}

resource "infisical_secret_rotation_mysql_credentials" "mysql-credentials" {
  name          = "mysql-credentials-rotation-test"
  project_id    = var.project_id
  environment   = "dev"
  secret_path   = "/"
  connection_id = infisical_app_connection_mysql.mysql.id

  rotation_version = 3 # Increment to rotate the secrets immediately

  parameters = {
    username1 = "infisical_user_1"
    username2 = "infisical_user_2"
  }
  auto_rotation_enabled = true

  secrets_mapping = {
    username = "MYSQL_USERNAME"
    password = "MYSQL_PASSWORD"
  }
}
