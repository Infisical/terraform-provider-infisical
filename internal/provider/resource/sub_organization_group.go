package resource

import (
	"context"
	"errors"
	"fmt"
	infisical "terraform-provider-infisical/internal/client"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                     = &subOrganizationGroupResource{}
	_ resource.ResourceWithImportState      = &subOrganizationGroupResource{}
	_ resource.ResourceWithConfigValidators = &subOrganizationGroupResource{}
	_ resource.ResourceWithValidateConfig   = &subOrganizationGroupResource{}
	_ resource.ResourceWithModifyPlan       = &subOrganizationGroupResource{}
)

func NewSubOrganizationGroupResource() resource.Resource {
	return &subOrganizationGroupResource{}
}

type subOrganizationGroupResource struct {
	client *infisical.Client
}

type subOrganizationGroupResourceModel struct {
	MembershipID   types.String                    `tfsdk:"membership_id"`
	OrganizationID types.String                    `tfsdk:"organization_id"`
	GroupID        types.String                    `tfsdk:"group_id"`
	GroupSlug      types.String                    `tfsdk:"group_slug"`
	GroupName      types.String                    `tfsdk:"group_name"`
	Roles          []subOrganizationMembershipRole `tfsdk:"roles"`
}

func (r *subOrganizationGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_sub_organization_group"
}

func (r *subOrganizationGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Link an existing group from the root organization into a sub-organization and assign it organization roles there. " +
			"This resource does not create groups; to create a group, use the `infisical_group` resource. " +
			"The group is linked into the organization the provider is scoped to, so the provider must be scoped to the target sub-organization, either through `auth.organization_slug` or with an `auth.token` minted for that sub-organization. " +
			"The machine identity needs the `Link Group` permission on sub-organizations in the root organization, and permission to manage groups in the sub-organization. " +
			"Destroying this resource unlinks the group from the sub-organization; the group itself is left untouched in the root organization. " +
			"Only Machine Identity authentication is supported for this resource.",
		Attributes: map[string]schema.Attribute{
			"membership_id": schema.StringAttribute{
				Description:   "The ID of the group's membership in the sub-organization.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"group_id": schema.StringAttribute{
				Description:   "The ID of the root-organization group to link. Exactly one of `group_id` or `group_slug` must be set.",
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"group_slug": schema.StringAttribute{
				Description: "The slug of the root-organization group to link. Exactly one of `group_id` or `group_slug` must be set. " +
					"Pointing it at a different group replaces the link. If the linked group's slug is renamed in the root organization, update this to the new slug and the link is kept.",
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"group_name": schema.StringAttribute{
				Description:   "The name of the linked group.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"organization_id": schema.StringAttribute{
				Description:   "The ID of the sub-organization the group is linked into.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"roles": subOrganizationRolesAttribute("The organization roles assigned to the group within the sub-organization. At least one role must be permanent."),
		},
	}
}

func (r *subOrganizationGroupResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.ExactlyOneOf(
			path.MatchRoot("group_id"),
			path.MatchRoot("group_slug"),
		),
	}
}

// Catches role mistakes at plan time. Temporary fields on a permanent role never reach the API,
// so state would keep them while every refresh clears them and the plan never settles. The API
// also refuses a role set with no permanent role, and that's better caught here than as a 400 at apply.
func (r *subOrganizationGroupResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	validateSubOrganizationRolesConfig(ctx, req.Config, &resp.Diagnostics, subOrgMemberGroup)
}

// group_slug can't simply RequiresReplace: a slug renamed in the root organization drifts from
// config, and replacing would unlink the group and then fail to find the old slug, leaving the
// sub-organization without access. So a changed slug is resolved here. The same group under a new
// slug updates in place, a different group replaces, and a slug that resolves to nothing stops the
// plan before anything is unlinked.
func (r *subOrganizationGroupResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var configSlug, stateSlug, stateGroupID types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("group_slug"), &configSlug)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("group_slug"), &stateSlug)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("group_id"), &stateGroupID)...)
	if resp.Diagnostics.HasError() || configSlug.IsNull() || configSlug.IsUnknown() || configSlug.ValueString() == stateSlug.ValueString() {
		return
	}

	slug := configSlug.ValueString()
	slugPath := path.Root("group_slug")

	membership, err := r.client.GetOrgGroupMembershipBySlug(slug)
	if err == nil {
		if membership.GroupID == stateGroupID.ValueString() {
			return
		}
		r.existingMembershipError(&resp.Diagnostics, slug, membership)
		return
	}
	if !errors.Is(err, infisical.ErrNotFound) {
		resp.Diagnostics.AddAttributeError(slugPath, "Error resolving group_slug", "Couldn't list the groups linked to the sub-organization, unexpected error: "+err.Error())
		return
	}

	if _, err := r.client.GetAvailableGroupBySlug(slug); err == nil {
		resp.RequiresReplace = append(resp.RequiresReplace, slugPath)
		return
	} else if !errors.Is(err, infisical.ErrNotFound) {
		resp.Diagnostics.AddAttributeError(slugPath, "Error resolving group_slug", "Couldn't list the root-organization groups available for linking, unexpected error: "+err.Error())
		return
	}

	resp.Diagnostics.AddAttributeError(
		slugPath,
		"Group not found",
		fmt.Sprintf("No root-organization group with slug %s is linked or available to link, so the existing link to group %s is left alone. If that group's slug was renamed, set group_slug to its current slug %s.", slug, stateGroupID.ValueString(), stateSlug.ValueString()),
	)
}

func (r *subOrganizationGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*infisical.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *infisical.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func setSubOrganizationGroupComputed(model *subOrganizationGroupResourceModel, membership infisical.OrgGroupMembership) {
	model.MembershipID = types.StringValue(membership.ID)
	model.GroupID = types.StringValue(membership.GroupID)
	model.GroupSlug = types.StringValue(membership.Group.Slug)
	model.GroupName = types.StringValue(membership.Group.Name)
}

// True when the group is owned by the session's own org (e.g. provider scoped to root). That's not
// a link, so this resource shouldn't touch it. A failed lookup is returned instead of guessed,
// since the API would happily delete a native membership on destroy.
func (r *subOrganizationGroupResource) isNativeMembership(membership infisical.OrgGroupMembership) (bool, error) {
	sessionOrgID, err := r.client.GetSessionOrganizationID()
	if err != nil {
		return false, err
	}
	return membership.Group.OrgID == sessionOrgID, nil
}

func nativeGroupError(diags *diag.Diagnostics, groupRef string) {
	diags.AddError(
		"Group belongs to the organization the provider is scoped to",
		fmt.Sprintf("Group %s is owned by the organization the provider is scoped to, so there is nothing to link. Groups can only be linked from the root organization into a sub-organization: set auth.organization_slug to the slug of the target sub-organization, or use a token scoped to it.", groupRef),
	)
}

// Returns the membership and the ID of the organization the session is on. expectedOrgID is the
// sub-organization recorded in state, empty when there's nothing to compare against yet.
func (r *subOrganizationGroupResource) getLinkedMembership(groupID, expectedOrgID string) (infisical.OrgGroupMembership, string, error) {
	sessionOrgID, err := r.client.GetSessionOrganizationID()
	if err != nil {
		return infisical.OrgGroupMembership{}, "", fmt.Errorf("couldn't verify the membership is a sub-organization link: %w", err)
	}

	membership, err := r.client.GetOrgGroupMembership(groupID)
	return membership, sessionOrgID, subOrganizationLinkScopeError(sessionOrgID, expectedOrgID, membership.Group.OrgID, err)
}

// Reports a membership lookup that landed in the wrong organization. False for any other error.
func reportScopeError(diags *diag.Diagnostics, err error, model subOrganizationGroupResourceModel) bool {
	switch {
	case errors.Is(err, errProviderScopedToMemberOrg):
		diags.AddError(
			"Provider is not scoped to the sub-organization",
			fmt.Sprintf("Group %s belongs to the organization the provider is scoped to, so the membership found there is the group's own, not the sub-organization link this resource manages. Scope the provider to the sub-organization the group was linked into, through auth.organization_slug or a token minted for it.", model.GroupID.ValueString()),
		)
	case errors.Is(err, errProviderScopedToOtherOrg):
		diags.AddError(
			"Provider is scoped to a different sub-organization",
			fmt.Sprintf("Group %s was linked into sub-organization %s, but the provider is scoped to another organization. Scope the provider to that sub-organization, through auth.organization_slug or a token minted for it.", model.GroupID.ValueString(), model.OrganizationID.ValueString()),
		)
	default:
		return false
	}
	return true
}

// The group is either native to the session's org or was linked outside Terraform. Only the
// second one gets the import hint.
func (r *subOrganizationGroupResource) existingMembershipError(diags *diag.Diagnostics, groupRef string, membership infisical.OrgGroupMembership) {
	native, err := r.isNativeMembership(membership)
	if err != nil {
		diags.AddError(
			"Group already has a membership in the organization",
			fmt.Sprintf("Group %s already has a membership in the organization the provider is scoped to, but couldn't tell whether it was linked or belongs to that organization: %s", groupRef, err.Error()),
		)
		return
	}
	if native {
		nativeGroupError(diags, groupRef)
		return
	}

	diags.AddError(
		"Group is already linked to the sub-organization",
		fmt.Sprintf("Group %s is already linked to the organization the provider is scoped to. To manage it with Terraform, import it: terraform import <resource address> %s", groupRef, membership.GroupID),
	)
}

func (r *subOrganizationGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to create sub-organization group",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var plan subOrganizationGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	roles, diags := buildSubOrganizationRoles(subOrgMemberGroup, plan.Roles)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	sessionOrgID, err := r.client.GetSessionOrganizationID()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error linking group to sub-organization",
			"Couldn't determine the organization the provider is scoped to, unexpected error: "+err.Error(),
		)
		return
	}

	groupID := plan.GroupID.ValueString()
	groupRef := groupID

	if plan.GroupID.IsUnknown() || plan.GroupID.IsNull() {
		groupSlug := plan.GroupSlug.ValueString()
		groupRef = groupSlug

		availableGroup, err := r.client.GetAvailableGroupBySlug(groupSlug)
		if err != nil {
			if !errors.Is(err, infisical.ErrNotFound) {
				resp.Diagnostics.AddError(
					"Error listing groups available to the sub-organization",
					"Couldn't list the root-organization groups available for linking, unexpected error: "+err.Error(),
				)
				return
			}

			if existing, lookupErr := r.client.GetOrgGroupMembershipBySlug(groupSlug); lookupErr == nil {
				r.existingMembershipError(&resp.Diagnostics, groupRef, existing)
				return
			}

			resp.Diagnostics.AddError(
				"Group not found",
				fmt.Sprintf("No root-organization group with slug %s is available to link. Check that the group exists in the root organization and that the provider is scoped to a sub-organization, through auth.organization_slug or a token minted for it.", groupSlug),
			)
			return
		}

		groupID = availableGroup.ID
	}

	membership, err := r.client.CreateOrgGroupMembership(infisical.CreateOrgGroupMembershipRequest{
		GroupID: groupID,
		Roles:   roles,
	})
	if err != nil {
		if existing, lookupErr := r.client.GetOrgGroupMembership(groupID); lookupErr == nil {
			r.existingMembershipError(&resp.Diagnostics, groupRef, existing)
			return
		}

		resp.Diagnostics.AddError(
			"Error linking group to sub-organization",
			"Couldn't link the group to the sub-organization, unexpected error: "+err.Error(),
		)
		return
	}

	setSubOrganizationGroupComputed(&plan, membership)
	plan.OrganizationID = types.StringValue(sessionOrgID)

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *subOrganizationGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to read sub-organization group",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var state subOrganizationGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	membership, sessionOrgID, err := r.getLinkedMembership(state.GroupID.ValueString(), state.OrganizationID.ValueString())
	if err != nil {
		if errors.Is(err, infisical.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		if reportScopeError(&resp.Diagnostics, err, state) {
			return
		}

		resp.Diagnostics.AddError(
			"Error reading sub-organization group",
			"Couldn't read the group's sub-organization membership, unexpected error: "+err.Error(),
		)
		return
	}

	setSubOrganizationGroupComputed(&state, membership)
	state.OrganizationID = types.StringValue(sessionOrgID)
	state.Roles = subOrganizationRolesFromAPI(membership.Roles, state.Roles)

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *subOrganizationGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to update sub-organization group",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var plan subOrganizationGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state subOrganizationGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	roles, diags := buildSubOrganizationRoles(subOrgMemberGroup, plan.Roles)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, sessionOrgID, err := r.getLinkedMembership(state.GroupID.ValueString(), state.OrganizationID.ValueString())
	if err != nil {
		switch {
		case reportScopeError(&resp.Diagnostics, err, state):
		case errors.Is(err, infisical.ErrNotFound):
			resp.Diagnostics.AddError(
				"Group is no longer linked to the sub-organization",
				fmt.Sprintf("Group %s has no membership in the organization the provider is scoped to. Run a plan with refresh to recreate the link.", state.GroupID.ValueString()),
			)
		default:
			resp.Diagnostics.AddError(
				"Error updating sub-organization group",
				"Couldn't read the group's sub-organization membership, unexpected error: "+err.Error(),
			)
		}
		return
	}

	membership, err := r.client.UpdateOrgGroupMembership(infisical.UpdateOrgGroupMembershipRequest{
		GroupID: state.GroupID.ValueString(),
		Roles:   roles,
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Error updating sub-organization group",
			"Couldn't update the group's roles in the sub-organization, unexpected error: "+err.Error(),
		)
		return
	}

	setSubOrganizationGroupComputed(&plan, membership)
	plan.OrganizationID = types.StringValue(sessionOrgID)

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *subOrganizationGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to delete sub-organization group",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var state subOrganizationGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, _, err := r.getLinkedMembership(state.GroupID.ValueString(), state.OrganizationID.ValueString()); err != nil {
		switch {
		case errors.Is(err, infisical.ErrNotFound):
		case reportScopeError(&resp.Diagnostics, err, state):
		default:
			resp.Diagnostics.AddError(
				"Error deleting sub-organization group",
				"Couldn't read the group's sub-organization membership, unexpected error: "+err.Error(),
			)
		}
		return
	}

	err := r.client.DeleteOrgGroupMembership(state.GroupID.ValueString())
	if err == nil || errors.Is(err, infisical.ErrNotFound) {
		return
	}

	// Unlinked groups come back as a 400, not a 404, so double check the link is really gone.
	if _, getErr := r.client.GetOrgGroupMembership(state.GroupID.ValueString()); errors.Is(getErr, infisical.ErrNotFound) {
		return
	}

	resp.Diagnostics.AddError(
		"Error deleting sub-organization group",
		"Couldn't unlink the group from the sub-organization, unexpected error: "+err.Error(),
	)
}

// Takes either the group ID or its slug.
func (r *subOrganizationGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to import sub-organization group",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var membership infisical.OrgGroupMembership
	var err error
	if _, parseErr := uuid.Parse(req.ID); parseErr == nil {
		membership, err = r.client.GetOrgGroupMembership(req.ID)
	} else {
		membership, err = r.client.GetOrgGroupMembershipBySlug(req.ID)
	}

	if err != nil {
		if errors.Is(err, infisical.ErrNotFound) {
			resp.Diagnostics.AddError(
				"Group not found",
				fmt.Sprintf("No group %s is linked to the organization the provider is scoped to.", req.ID),
			)
			return
		}

		resp.Diagnostics.AddError(
			"Error importing sub-organization group",
			"Couldn't read the group's sub-organization membership, unexpected error: "+err.Error(),
		)
		return
	}

	sessionOrgID, err := r.client.GetSessionOrganizationID()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error importing sub-organization group",
			"Couldn't verify the group is linked from the root organization, unexpected error: "+err.Error(),
		)
		return
	}
	if membership.Group.OrgID == sessionOrgID {
		nativeGroupError(&resp.Diagnostics, req.ID)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("group_id"), membership.GroupID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization_id"), sessionOrgID)...)
}
