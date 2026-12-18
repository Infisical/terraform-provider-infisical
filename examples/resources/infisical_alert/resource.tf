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

# Email the security team 30 days before an organization level machine identity's
# authentication credentials expire
resource "infisical_alert" "ci_identity" {
  resource_type = "identity.authentication"
  resource_id   = "<your-machine-identity-id>" # A machine identity, for this resource type
  name          = "CI identity credentials expiring"
  description   = "Rotate the CI machine identity client secret before it expires"

  # The event the alert fires on, written in full ("identity.authentication.expiry") or without the
  # resource_type prefix. condition holds the settings that event takes.
  event_type = "expiry"
  condition = {
    alert_before_days = 30
  }

  # Each channel is keyed by a name of your choosing, and the block it carries is what gives it
  # its type. The key is never sent to Infisical: it is only how Terraform recognizes the
  # channel, so its name can be changed freely. Changing the key, on the other hand, deletes the
  # channel and creates a new one, which notifies about everything that is still expiring, even
  # if the old one already did.
  channels = {
    security_team = {
      name = "Security team"
      email = {
        recipients = [
          {
            type = "user"
            id   = "<your-user-id>"
          },
          {
            type = "group"
            id   = "<your-group-id>"
          },
        ]
      }
    }
  }
}

# Remind a project level machine identity's owners every day for the last week, over
# Slack, a signed webhook and PagerDuty
resource "infisical_alert" "deploy_identity" {
  resource_type = "identity.authentication"
  resource_id   = "<your-machine-identity-id>"
  project_id    = "<your-project-id>" # Required for resources that belong to a project
  name          = "Deploy identity credentials expiring"
  event_type    = "expiry"

  condition = {
    alert_before_days = 7
    daily_reminder    = true
  }

  channels = {
    platform_slack = {
      name = "Platform Slack"
      slack = {
        webhook_url = "https://hooks.slack.com/services/<your-slack-webhook-path>"
      }
    }

    internal_automation = {
      name = "Internal automation"
      webhook = {
        url            = "https://example.com/infisical-alerts"
        signing_secret = "<signing-secret>" # Optional: used to sign the payload so the receiver can verify it
      }
    }

    on_call = {
      name    = "On-call"
      enabled = false # Configured up front, but not paging anyone yet
      pagerduty = {
        integration_key = "<your-pagerduty-events-api-v2-integration-key>"
      }
    }
  }
}

# Ask the security team whenever any auth method of a machine identity changes. Events without
# settings take no condition.
resource "infisical_alert" "ci_identity_auth_changes" {
  resource_type = "identity.authentication"
  resource_id   = "<your-machine-identity-id>"
  name          = "CI identity auth method changed"
  event_type    = "auth-method-changed"

  channels = {
    security_team = {
      name = "Security team"
      email = {
        recipients = [{ type = "group", id = "<your-group-id>" }]
      }
    }
  }
}

# Email a team before any certificate in a Certificate Manager application expires
resource "infisical_alert" "payments_certificates_expiring" {
  resource_type = "cert-manager.application"
  resource_id   = "<your-certificate-manager-application-id>"
  name          = "Payments certificates expiring"
  event_type    = "certificate.expiry"

  condition = {
    alert_before_days = 60
  }

  channels = {
    payments_team = {
      name = "Payments team"
      email = {
        recipients = [
          { type = "user", id = "<your-user-id>" },
          { type = "email", id = "payments-oncall@example.com" }, # Must be on a verified domain
        ]
      }
    }
  }
}

# Email the project's admins when a scheduled secret rotation fails after all of its retries.
# Rotations created through Terraform have no failure alert until you add one like this.
resource "infisical_alert" "rotation_failed" {
  resource_type = "secret.rotation"
  resource_id   = "<your-secret-rotation-id>"
  name          = "Rotation failure alert"
  event_type    = "failed"

  channels = {
    project_admins = {
      name = "Project admins"
      email = {
        recipients = [{ type = "project-admins", id = "<your-project-id>" }] # The rotation's project
      }
    }
  }
}

# Syncs created through Terraform need an explicit failure alert.
resource "infisical_alert" "sync_failed" {
  resource_type = "secret.sync"
  resource_id   = "<your-secret-sync-id>"
  name          = "Secret sync failure alert"
  event_type    = "failed"

  channels = {
    project_admins = {
      name = "Project admins"
      email = {
        recipients = [{ type = "project-admins", id = "<your-project-id>" }]
      }
    }
  }
}

# Email an access policy's approvers when someone requests access under it. Approvers are emailed
# only through alerts, and a policy created through Terraform has none until you add them.
resource "infisical_alert" "prod_access_requested" {
  resource_type = "secret.access-policy"
  resource_id   = "<your-access-approval-policy-id>"
  project_id    = "<your-project-id>" # Required for approval policy alerts
  name          = "Access requested"
  event_type    = "access-requested"

  channels = {
    approvers = {
      name = "Approvers"
      email = {
        # Reaches the approvers of the step the request just reached.
        recipients = [{ type = "approvers", id = "<your-project-id>" }]
      }
    }
  }
}

# Tell the approvers and the security team when someone merges a change request without the
# approvals it needs.
resource "infisical_alert" "prod_changes_bypassed" {
  resource_type = "secret.change-policy"
  resource_id   = "<your-secret-approval-policy-id>"
  project_id    = "<your-project-id>"
  name          = "Merged without approval"
  event_type    = "change-request-bypassed"

  channels = {
    approvers = {
      name = "Approvers and security"
      email = {
        recipients = [
          { type = "approvers", id = "<your-project-id>" },
          { type = "group", id = "<your-security-group-id>" },
        ]
      }
    }
  }
}
