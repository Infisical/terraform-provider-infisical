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

resource "infisical_group" "engineering" {
  name = "Engineering"
  slug = "engineering"
  role = "member"
}

# Members of the LDAP group "engineering" are added to the Infisical group when they log in with LDAP.
# The LDAP configuration must set group_search_base, and the group must exist under it.
resource "infisical_sso_ldap_group_map" "engineering" {
  ldap_config_id = infisical_sso_ldap.example.id
  ldap_group_cn  = "engineering"
  group_slug     = infisical_group.engineering.slug
}
