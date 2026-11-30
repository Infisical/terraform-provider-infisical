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

# Okta. The values come from the SAML app in Okta.
resource "infisical_sso_saml" "okta" {
  auth_provider   = "okta-saml"
  idp_entry_point = "https://<your-okta-domain>/app/<app-name>/<app-id>/sso/saml"
  sp_issuer       = "http://www.okta.com/<app-id>"
  idp_cert        = file("${path.module}/okta-signing-cert.pem")
  is_active       = true
}

# Enter these values in the SAML app in the identity provider.
output "saml_acs_url" {
  value = infisical_sso_saml.okta.acs_url
}

output "saml_sp_entity_id" {
  value = infisical_sso_saml.okta.sp_entity_id
}

# Google Workspace, with group sync and trust in the MFA that the identity provider reports.
# An organization has at most one SAML configuration, so use one of these examples, not both.
resource "infisical_sso_saml" "google" {
  auth_provider     = "google-saml"
  idp_entry_point   = "https://accounts.google.com/o/saml2/idp?idpid=<idp-id>"
  sp_issuer         = "https://app.infisical.com" # Your Infisical URL, the same value as sp_entity_id
  idp_cert          = file("${path.module}/google-signing-cert.pem")
  is_active         = true
  enable_group_sync = true

  mfa_authn_contexts = ["urn:oasis:names:tc:SAML:2.0:ac:classes:MobileTwoFactorContract"]
}
