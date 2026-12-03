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

variable "ldap_bind_password" {
  type      = string
  sensitive = true
}

# Infisical binds to the directory on every create and update, so the URL must be reachable from Infisical.
resource "infisical_sso_ldap" "example" {
  url              = "ldaps://ldap.example.com:636"
  bind_dn          = "cn=infisical,ou=Users,dc=example,dc=com"
  user_search_base = "ou=people,dc=example,dc=com"

  # Write-only: the password is not stored in state. Requires Terraform 1.11 or later.
  # Increment bind_password_wo_version when the password changes.
  bind_password_wo         = var.ldap_bind_password
  bind_password_wo_version = 1

  # Required to map LDAP groups with infisical_sso_ldap_group_map.
  group_search_base = "ou=groups,dc=example,dc=com"

  ca_certificate = file("${path.module}/ldap-ca.pem")
  is_active      = true

  # Destroying this resource deletes the LDAP configuration, and users can no longer log in with LDAP.
  # prevent_destroy makes Terraform reject every plan that would destroy it.
  lifecycle {
    prevent_destroy = true
  }
}

# Mutual TLS: Infisical presents a client certificate to the directory.
# An organization has at most one LDAP configuration, so use one of these examples, not both.
# resource "infisical_sso_ldap" "mtls" {
#   url              = "ldaps://ldap.example.com:636"
#   bind_dn          = "cn=infisical,ou=Users,dc=example,dc=com"
#   user_search_base = "ou=people,dc=example,dc=com"
#
#   bind_password_wo         = var.ldap_bind_password
#   bind_password_wo_version = 1
#
#   ca_certificate     = file("${path.module}/ldap-ca.pem")
#   client_certificate = file("${path.module}/ldap-client.pem")
#
#   # Write-only: the key is never stored in state, and Infisical never returns it.
#   # Increment client_private_key_wo_version when the key changes.
#   client_private_key_wo         = file("${path.module}/ldap-client.key")
#   client_private_key_wo_version = 1
#
#   # Destroying this resource deletes the LDAP configuration, and users can no longer log in with LDAP.
#   # prevent_destroy makes Terraform reject every plan that would destroy it.
#   lifecycle {
#     prevent_destroy = true
#   }
# }
