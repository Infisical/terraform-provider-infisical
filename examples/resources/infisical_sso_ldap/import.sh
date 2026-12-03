# Import the LDAP configuration by the ID of the organization. An organization has at most one LDAP configuration.
# The bind password is written to state under `bind_password`.
terraform import infisical_sso_ldap.example <organization_id>

# For a configuration that uses `bind_password_wo`, prefix the ID with `write-only:`. The bind password is NOT written to state,
# and `bind_password_wo_version` starts at 1.
terraform import infisical_sso_ldap.example 'write-only:<organization_id>'

# When Infisical holds a client private key, `client_private_key_wo_version` starts at 1 with either form, so a configuration
# with version 1 plans no changes and the key is not sent. Infisical never returns the key, so if you are not sure that the
# stored key matches `client_private_key_wo`, set the version to 2: the next apply sends the key once.
