terraform import infisical_alert.example <alert_id>

# An imported alert keys each of its channels by the name it has in Infisical, so write the
# channels in your configuration under those same keys, or the import deletes them and creates
# new ones that notify about everything still expiring, even though the imported channels
# already did. The keys are yours to choose from then on, since only the name attribute reaches
# Infisical.
#
# Write-only channel secrets (a Slack webhook URL, a PagerDuty integration key, a webhook
# signing secret) are never returned by the API, so the first plan after an import shows them
# being set. A signing secret left out of the configuration keeps whatever is stored.
#
# An imported alert uses event_type and condition. Importing it into a configuration that still uses
# the deprecated expiry block shows one in-place update that changes nothing in Infisical.
#
# Write event_type in full in an imported alert's configuration, such as
# secret.change-policy.change-requested. An import reads the full form back, so the short form shows
# one in-place update on the first plan, which changes nothing in Infisical.
