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

# The SAML app in the identity provider and this resource each need a value from the other,
# so set them up in three steps:
#
# 1. Create the SAML app in the identity provider. Set its entity ID (audience) to your Infisical URL,
#    and set its ACS URL to a placeholder such as https://app.infisical.com/api/v1/sso/saml2/placeholder.
#    The real ACS URL contains the ID of the SAML configuration, which does not exist yet.
# 2. Apply this resource with the sign-on URL, the issuer and the signing certificate of that SAML app.
# 3. Replace the placeholder in the SAML app with the saml_acs_url output below.
#    Users can log in with SAML only after this step.
#
# If Terraform also manages the SAML app, do not make the app reference acs_url directly:
# this resource already references the app, so that is a dependency cycle.
# Pass the ACS URL to the app through a variable that defaults to the placeholder,
# then set the variable to the saml_acs_url output and apply again.

# Okta. The values come from the SAML app in Okta (step 1).
resource "infisical_sso_saml" "okta" {
  auth_provider   = "okta-saml"
  idp_entry_point = "https://<your-okta-domain>/app/<app-name>/<app-id>/sso/saml"
  sp_issuer       = "http://www.okta.com/<app-id>"
  idp_cert        = file("${path.module}/okta-signing-cert.pem")
  is_active       = true

  # Destroying this resource deletes the SAML configuration, and users can no longer log in with SAML.
  # prevent_destroy makes Terraform reject every plan that would destroy it.
  lifecycle {
    prevent_destroy = true
  }
}

# Step 3: enter this value in the SAML app in place of the placeholder ACS URL.
output "saml_acs_url" {
  value = infisical_sso_saml.okta.acs_url
}

# Your Infisical URL. It does not depend on the resource, so step 1 can use it before the first apply.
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

  # Destroying this resource deletes the SAML configuration, and users can no longer log in with SAML.
  # prevent_destroy makes Terraform reject every plan that would destroy it.
  lifecycle {
    prevent_destroy = true
  }
}
