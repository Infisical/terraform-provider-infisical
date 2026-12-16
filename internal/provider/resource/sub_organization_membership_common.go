package resource

import (
	"context"
	"errors"
	"fmt"
	infisical "terraform-provider-infisical/internal/client"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// Code shared by the resources that link a root-organization member (a group or a machine
// identity) into a sub-organization.

var (
	errProviderScopedToMemberOrg = errors.New("provider is scoped to the organization that owns the linked member")
	errProviderScopedToOtherOrg  = errors.New("provider is scoped to a different sub-organization")
)

// Decides whether a membership lookup landed in the sub-organization the link lives in.
// expectedOrgID is the sub-organization recorded in state, empty when there's nothing to compare
// against yet. ownerOrgID is the organization that owns the group or identity, and lookupErr is
// what the lookup returned. A membership found in the member's own organization is its native
// membership, not a link, and the API would happily patch or delete it.
func subOrganizationLinkScopeError(sessionOrgID, expectedOrgID, ownerOrgID string, lookupErr error) error {
	scopedToOtherOrg := expectedOrgID != "" && sessionOrgID != expectedOrgID
	if lookupErr != nil {
		if errors.Is(lookupErr, infisical.ErrNotFound) && scopedToOtherOrg {
			return errProviderScopedToOtherOrg
		}
		return lookupErr
	}
	if ownerOrgID == sessionOrgID {
		return errProviderScopedToMemberOrg
	}
	if scopedToOtherOrg {
		return errProviderScopedToOtherOrg
	}
	return nil
}

// What is being linked. Only used to word diagnostics.
type subOrganizationMemberKind string

const (
	subOrgMemberGroup    subOrganizationMemberKind = "Group"
	subOrgMemberIdentity subOrganizationMemberKind = "Identity"
)

type subOrganizationMembershipRole struct {
	RoleSlug                 types.String `tfsdk:"role_slug"`
	IsTemporary              types.Bool   `tfsdk:"is_temporary"`
	TemporaryRange           types.String `tfsdk:"temporary_range"`
	TemporaryAccessStartTime types.String `tfsdk:"temporary_access_start_time"`
}

func subOrganizationRolesAttribute(description string) schema.SetNestedAttribute {
	return schema.SetNestedAttribute{
		Description: description,
		Required:    true,
		Validators:  []validator.Set{setvalidator.SizeAtLeast(1)},
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"role_slug": schema.StringAttribute{
					Description: "The slug of the organization role, e.g. `admin`, `member`, `no-access`, or the slug of a custom role of the sub-organization.",
					Required:    true,
				},
				"is_temporary": schema.BoolAttribute{
					Description: "Flag to indicate the assigned role is temporary or not. When is_temporary is true, temporary_access_start_time is required.",
					Optional:    true,
					Computed:    true,
					Default:     booldefault.StaticBool(false),
				},
				"temporary_range": schema.StringAttribute{
					Description: "TTL for the temporary time. Eg: 1m, 1h, 1d. Default: 1h",
					Optional:    true,
				},
				"temporary_access_start_time": schema.StringAttribute{
					Description: "ISO time for which temporary access should begin. This is in the format YYYY-MM-DDTHH:MM:SSZ e.g. 2024-09-19T12:43:13Z",
					Optional:    true,
				},
			},
		},
	}
}

func isKnownAndSet(value types.String) bool {
	return !value.IsNull() && !value.IsUnknown()
}

const (
	permanentRoleTemporaryFieldsSummary = "Temporary fields set on a permanent role"
	noPermanentRoleDetail               = "Every role is temporary. The sub-organization requires at least one role with is_temporary = false."
)

func noPermanentRoleSummary(kind subOrganizationMemberKind) string {
	return string(kind) + " must have at least one permanent role"
}

func permanentRoleTemporaryFieldsDetail(role subOrganizationMembershipRole) string {
	return fmt.Sprintf("Role %s isn't temporary, so temporary_range and temporary_access_start_time do nothing. Set is_temporary = true or remove them.", role.RoleSlug.ValueString())
}

// Catches role mistakes at plan time. Temporary fields on a permanent role never reach the API,
// so state would keep them while every refresh clears them and the plan never settles. The API
// also refuses a role set with no permanent role, and that's better caught here than as a 400 at apply.
func validateSubOrganizationRolesConfig(ctx context.Context, config tfsdk.Config, diags *diag.Diagnostics, kind subOrganizationMemberKind) {
	var roles types.Set
	diags.Append(config.GetAttribute(ctx, path.Root("roles"), &roles)...)
	if diags.HasError() || roles.IsNull() || roles.IsUnknown() {
		return
	}

	hasPermanentRole := false
	// A role whose is_temporary isn't known yet might turn out permanent, so hold off on that check.
	undecided := false
	for _, element := range roles.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsUnknown() || object.IsNull() {
			undecided = true
			continue
		}

		var role subOrganizationMembershipRole
		diags.Append(object.As(ctx, &role, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return
		}
		if role.IsTemporary.IsUnknown() {
			undecided = true
			continue
		}

		rolePath := path.Root("roles").AtSetValue(element)
		if role.IsTemporary.ValueBool() {
			if role.TemporaryAccessStartTime.IsNull() {
				diags.AddAttributeError(
					rolePath,
					"Field temporary_access_start_time is required for temporary roles",
					fmt.Sprintf("Must provide valid ISO timestamp (YYYY-MM-DDTHH:MM:SSZ) for field temporary_access_start_time, role %s", role.RoleSlug.ValueString()),
				)
			}
			continue
		}

		hasPermanentRole = true
		if isKnownAndSet(role.TemporaryRange) || isKnownAndSet(role.TemporaryAccessStartTime) {
			diags.AddAttributeError(rolePath, permanentRoleTemporaryFieldsSummary, permanentRoleTemporaryFieldsDetail(role))
		}
	}

	// An empty set is already reported by the SizeAtLeast validator.
	if !hasPermanentRole && !undecided && len(roles.Elements()) > 0 {
		diags.AddAttributeError(path.Root("roles"), noPermanentRoleSummary(kind), noPermanentRoleDetail)
	}
}

func buildSubOrganizationRoles(kind subOrganizationMemberKind, roles []subOrganizationMembershipRole) ([]infisical.OrgMembershipRoleRequest, diag.Diagnostics) {
	var diags diag.Diagnostics
	requestRoles := make([]infisical.OrgMembershipRoleRequest, 0, len(roles))

	hasPermanentRole := false
	for _, role := range roles {
		requestRole := infisical.OrgMembershipRoleRequest{
			Role:        role.RoleSlug.ValueString(),
			IsTemporary: role.IsTemporary.ValueBool(),
		}
		if !requestRole.IsTemporary {
			hasPermanentRole = true
		}

		if !requestRole.IsTemporary && (!role.TemporaryRange.IsNull() || !role.TemporaryAccessStartTime.IsNull()) {
			diags.AddError(permanentRoleTemporaryFieldsSummary, permanentRoleTemporaryFieldsDetail(role))
			continue
		}

		if requestRole.IsTemporary {
			if role.TemporaryAccessStartTime.ValueString() == "" {
				diags.AddError(
					"Field temporary_access_start_time is required for temporary roles",
					fmt.Sprintf("Must provide valid ISO timestamp (YYYY-MM-DDTHH:MM:SSZ) for field temporary_access_start_time, role %s", role.RoleSlug.ValueString()),
				)
				continue
			}

			startTime, err := time.Parse(time.RFC3339, role.TemporaryAccessStartTime.ValueString())
			if err != nil {
				diags.AddError(
					"Error parsing field temporary_access_start_time",
					fmt.Sprintf("Must provide valid ISO timestamp for field temporary_access_start_time %s, role %s", role.TemporaryAccessStartTime.ValueString(), role.RoleSlug.ValueString()),
				)
				continue
			}

			requestRole.TemporaryMode = TEMPORARY_MODE_RELATIVE
			requestRole.TemporaryRange = role.TemporaryRange.ValueString()
			if requestRole.TemporaryRange == "" {
				requestRole.TemporaryRange = TEMPORARY_RANGE_DEFAULT
			}
			// The API only takes UTC, an offset like +02:00 gets a 422.
			startTime = startTime.UTC()
			requestRole.TemporaryAccessStartTime = &startTime
		}

		requestRoles = append(requestRoles, requestRole)
	}

	if !hasPermanentRole {
		diags.AddError(noPermanentRoleSummary(kind), noPermanentRoleDetail)
	}

	return requestRoles, diags
}

// Keeps the user's form for values the API fills in or reformats (default range, start time
// offset), otherwise every plan shows drift.
func subOrganizationRolesFromAPI(apiRoles []infisical.OrgMembershipRole, priorRoles []subOrganizationMembershipRole) []subOrganizationMembershipRole {
	priorBySlug := make(map[string]subOrganizationMembershipRole, len(priorRoles))
	for _, role := range priorRoles {
		priorBySlug[role.RoleSlug.ValueString()] = role
	}

	roles := make([]subOrganizationMembershipRole, 0, len(apiRoles))
	for _, apiRole := range apiRoles {
		// A custom role comes back as role "custom" with its slug in customRoleSlug.
		roleSlug := apiRole.Role
		if apiRole.CustomRoleSlug != nil && *apiRole.CustomRoleSlug != "" {
			roleSlug = *apiRole.CustomRoleSlug
		}

		role := subOrganizationMembershipRole{
			RoleSlug:                 types.StringValue(roleSlug),
			IsTemporary:              types.BoolValue(apiRole.IsTemporary),
			TemporaryRange:           types.StringNull(),
			TemporaryAccessStartTime: types.StringNull(),
		}

		if apiRole.IsTemporary {
			prior, hasPrior := priorBySlug[roleSlug]

			if apiRole.TemporaryRange != nil {
				role.TemporaryRange = types.StringValue(*apiRole.TemporaryRange)
				if hasPrior && prior.TemporaryRange.IsNull() && *apiRole.TemporaryRange == TEMPORARY_RANGE_DEFAULT {
					role.TemporaryRange = types.StringNull()
				}
			}

			if apiRole.TemporaryAccessStartTime != nil {
				role.TemporaryAccessStartTime = types.StringValue(apiRole.TemporaryAccessStartTime.UTC().Format(time.RFC3339))
				if hasPrior {
					priorStart, err := time.Parse(time.RFC3339, prior.TemporaryAccessStartTime.ValueString())
					if err == nil && priorStart.Equal(*apiRole.TemporaryAccessStartTime) {
						role.TemporaryAccessStartTime = prior.TemporaryAccessStartTime
					}
				}
			}
		}

		roles = append(roles, role)
	}

	return roles
}
