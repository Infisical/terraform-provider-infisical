terraform {
  required_providers {
    infisical = {
      # version = <latest version>
      source = "infisical/infisical"
    }
  }
}

# Identities get linked into whatever org the provider is scoped to, so point it at the
# sub-org with auth.organization_slug, or use an auth.token minted for that sub-org.
provider "infisical" {
  host = "https://app.infisical.com" # Only required if using self hosted instance of Infisical, default is https://app.infisical.com
  auth = {
    organization_slug = "<sub-organization-slug>"
    universal = {
      client_id     = "<machine-identity-client-id>"
      client_secret = "<machine-identity-client-secret>"
    }
  }
}

# Link a root-organization machine identity
resource "infisical_sub_organization_identity" "ci" {
  identity_id = "<root-organization-identity-id>"
  roles = [
    {
      role_slug = "member"
    }
  ]
}

# Link a root-organization machine identity with a custom role and a temporary admin role
resource "infisical_sub_organization_identity" "deployer" {
  identity_id = "<root-organization-identity-id>"
  roles = [
    {
      role_slug = "my-custom-org-role"
    },
    {
      role_slug                   = "admin"
      is_temporary                = true
      temporary_range             = "7d"
      temporary_access_start_time = "2026-10-01T09:00:00Z"
    }
  ]
}

# Link many root-organization machine identities at once
variable "linked_identities" {
  type = map(string)
  default = {
    "<root-organization-identity-id-1>" = "member"
    "<root-organization-identity-id-2>" = "no-access"
  }
}

resource "infisical_sub_organization_identity" "linked" {
  for_each    = var.linked_identities
  identity_id = each.key
  roles = [
    {
      role_slug = each.value
    }
  ]
}
