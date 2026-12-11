#!/bin/bash
set -e

# This script updates subcategories in generated Terraform documentation
# It runs after tfplugindocs to organize resources into logical groups
# for the Terraform Registry sidebar navigation.

DOCS_DIR="docs"

# Function to update subcategory in a file
update_subcategory() {
    local file="$1"
    local subcategory="$2"
    
    if [[ "$OSTYPE" == "darwin"* ]]; then
        # macOS
        sed -i '' "s/subcategory: \"\"/subcategory: \"$subcategory\"/" "$file"
    else
        # Linux
        sed -i "s/subcategory: \"\"/subcategory: \"$subcategory\"/" "$file"
    fi
}

echo "Removing hidden resource docs..."
HIDDEN_RESOURCES=()
for resource in "${HIDDEN_RESOURCES[@]}"; do
    rm -f "$DOCS_DIR/resources/${resource}.md"
done

echo "Updating documentation subcategories..."

# Resources
for file in "$DOCS_DIR/resources/"*.md; do
    [ -f "$file" ] || continue
    filename=$(basename "$file" .md)
    
    case "$filename" in
        # Secret Syncs
        secret_sync_*)
            update_subcategory "$file" "Secret Syncs";;

        # Certificate Syncs
        certificate_sync_*)
            update_subcategory "$file" "Certificate Syncs";;

        # Secret Rotations
        secret_rotation_*)
            update_subcategory "$file" "Secret Rotations";;

        # Secret Validation Rules
        secret_validation_rule_*)
            update_subcategory "$file" "Secret Validation Rules";;
        
        # Dynamic Secrets
        dynamic_secret_*)
            update_subcategory "$file" "Dynamic Secrets";;
        
        # Native Integrations (Deprecated)
        integration_*)
            update_subcategory "$file" "Native Integrations - DEPRECATED";;
        
        # App Connections
        app_connection_*)
            update_subcategory "$file" "App Connections";;
        
        # Identities
        identity|identity_*|sub_organization_identity)
            update_subcategory "$file" "Identities";;
						
        # Organization
        org|org_*|sub_organization)
            update_subcategory "$file" "Organization";;
        
        # Projects
        project|project_*)
            update_subcategory "$file" "Projects";;
        
        # Approval
        access_approval_policy|secret_approval_policy)
            update_subcategory "$file" "Approval";;
        
        # Groups
        group|group_user|sub_organization_group)
            update_subcategory "$file" "Groups";;
        
        # KMS
        kms_key)
            update_subcategory "$file" "KMS";;
        
        # Secrets
        secret|secret_folder|secret_tag|secret_import)
            update_subcategory "$file" "Secrets";;

        # Webhooks
        webhook)
            update_subcategory "$file" "Webhooks";;

        # External KMS
        external_kms_*)
            update_subcategory "$file" "External KMS";;

        # Certificate Management
        cert_manager_*)
            update_subcategory "$file" "Certificate Management";;

        # Alerts
        alert|alert_*)
            update_subcategory "$file" "Alerts";;

        # Gateways
        gateway|gateway_*)
            update_subcategory "$file" "Gateways";;

        # PAM
        pam_*)
            update_subcategory "$file" "PAM";;

        # SSO
        sso_*|email_domain|email_domain_*)
            update_subcategory "$file" "SSO";;
    esac
done

# Data Sources
for file in "$DOCS_DIR/data-sources/"*.md; do
    [ -f "$file" ] || continue
    filename=$(basename "$file" .md)
    
    case "$filename" in
        # Secrets
        secrets|secret_folders|secret_tag|secret_metadata)
            update_subcategory "$file" "Secrets";;

        # Secret Validation Rules
        secret_validation_rules)
            update_subcategory "$file" "Secret Validation Rules";;
        
        # Groups
        groups)
            update_subcategory "$file" "Groups";;
        
        # Projects
        project|project_*|projects|projects_*)
            update_subcategory "$file" "Projects";;

        # Identities
        identity|identity_details|identities_list|identity_*_auth_template)
            update_subcategory "$file" "Identities";;

        # Organization
        organization)
            update_subcategory "$file" "Organization";;

        # KMS
        kms_key_public_key)
            update_subcategory "$file" "KMS";;

        # Certificate Management
        cert_manager_*)
            update_subcategory "$file" "Certificate Management";;

        # Gateways
        gateway)
            update_subcategory "$file" "Gateways";;

        # Instance
        instance_deployment_aws_metadata)
            update_subcategory "$file" "Instance";;
    esac
done

# Ephemeral Resources
for file in "$DOCS_DIR/ephemeral-resources/"*.md; do
    [ -f "$file" ] || continue
    filename=$(basename "$file" .md)
    
    case "$filename" in
        # Secrets
        secret|secrets)
            update_subcategory "$file" "Secrets";;
    esac
done

echo "Subcategories updated successfully!"

