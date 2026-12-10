terraform {
  required_version = ">= 1.5" # plantimestamp() in the postcondition needs Terraform 1.5 or later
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

data "infisical_cert_manager_certificate" "example" {
  id = "<your-certificate-id>"

  lifecycle {
    postcondition {
      condition     = self.status == "active" && self.renewed_by_certificate_id == null && timecmp(self.not_after, plantimestamp()) > 0
      error_message = "The certificate is revoked, renewed or expired. If it was renewed, set id to latest_renewal_certificate_id. If that is null, the renewal was revoked, expired or is not readable by this identity."
    }
  }
}

output "certificate" {
  value = data.infisical_cert_manager_certificate.example.certificate
}

output "certificate_chain" {
  value = data.infisical_cert_manager_certificate.example.certificate_chain
}

output "not_after" {
  value = data.infisical_cert_manager_certificate.example.not_after
}
