package resource

import (
	"context"
	"errors"
	"fmt"
	infisical "terraform-provider-infisical/internal/client"
	pkg "terraform-provider-infisical/internal/pkg/terraform"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &subOrganizationIdentityResource{}
	_ resource.ResourceWithImportState    = &subOrganizationIdentityResource{}
	_ resource.ResourceWithValidateConfig = &subOrganizationIdentityResource{}
)

func NewSubOrganizationIdentityResource() resource.Resource {
	return &subOrganizationIdentityResource{}
}

type subOrganizationIdentityResource struct {
	client *infisical.Client
}

type subOrganizationIdentityResourceModel struct {
	MembershipID   types.String                    `tfsdk:"membership_id"`
	OrganizationID types.String                    `tfsdk:"organization_id"`
	IdentityID     types.String                    `tfsdk:"identity_id"`
	IdentityName   types.String                    `tfsdk:"identity_name"`
	Roles          []subOrganizationMembershipRole `tfsdk:"roles"`
}

func (r *subOrganizationIdentityResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_sub_organization_identity"
}

func (r *subOrganizationIdentityResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Link an existing machine identity from the root organization into a sub-organization and assign it organization roles there. " +
			"This resource does not create machine identities; to create one, use the `infisical_identity` resource. " +
			"The identity is linked into the organization the provider is scoped to, so the provider must be scoped to the target sub-organization, either through `auth.organization_slug` or with an `auth.token` minted for that sub-organization. " +
			"The machine identity that runs Terraform needs the `Link Identity` permission on sub-organizations in the root organization, and permission to create, edit, delete and grant privileges to machine identities in the sub-organization. " +
			"Destroying this resource unlinks the identity from the sub-organization and revokes its access to the projects of that sub-organization; the identity itself is left untouched in the root organization. " +
			"Only Machine Identity authentication is supported for this resource. " +
			"Requires an Infisical version that accepts machine identity tokens on the organization identity membership endpoints.",
		Attributes: map[string]schema.Attribute{
			"membership_id": schema.StringAttribute{
				Description:   "The ID of the identity's membership in the sub-organization.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"identity_id": schema.StringAttribute{
				Description:   "The ID of the root-organization machine identity to link. Changing it replaces the link.",
				Required:      true,
				Validators:    []validator.String{pkg.UuidValidator},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"identity_name": schema.StringAttribute{
				Description:   "The name of the linked machine identity.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"organization_id": schema.StringAttribute{
				Description:   "The ID of the sub-organization the identity is linked into.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"roles": subOrganizationRolesAttribute("The organization roles assigned to the identity within the sub-organization. At least one role must be permanent."),
		},
	}
}

func (r *subOrganizationIdentityResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	validateSubOrganizationRolesConfig(ctx, req.Config, &resp.Diagnostics, subOrgMemberIdentity)
}

func (r *subOrganizationIdentityResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func setSubOrganizationIdentityComputed(model *subOrganizationIdentityResourceModel, membership infisical.OrgIdentityMembership) {
	model.MembershipID = types.StringValue(membership.ID)
	model.IdentityID = types.StringValue(membership.Identity.ID)
	model.IdentityName = types.StringValue(membership.Identity.Name)
}

func nativeIdentityError(diags *diag.Diagnostics, identityID string) {
	diags.AddError(
		"Identity belongs to the organization the provider is scoped to",
		fmt.Sprintf("Machine identity %s is owned by the organization the provider is scoped to, so there is nothing to link. Identities can only be linked from the root organization into a sub-organization: set auth.organization_slug to the slug of the target sub-organization, or use a token scoped to it.", identityID),
	)
}

// Returns the membership and the ID of the organization the session is on. expectedOrgID is the
// sub-organization recorded in state, empty when there's nothing to compare against yet.
func (r *subOrganizationIdentityResource) getLinkedMembership(identityID, expectedOrgID string) (infisical.OrgIdentityMembership, string, error) {
	sessionOrgID, err := r.client.GetSessionOrganizationID()
	if err != nil {
		return infisical.OrgIdentityMembership{}, "", fmt.Errorf("couldn't verify the membership is a sub-organization link: %w", err)
	}

	membership, err := r.client.GetOrgIdentityMembership(identityID)
	return membership, sessionOrgID, subOrganizationLinkScopeError(sessionOrgID, expectedOrgID, membership.Identity.OrgID, err)
}

// Reports a membership lookup that landed in the wrong organization. False for any other error.
func reportIdentityScopeError(diags *diag.Diagnostics, err error, model subOrganizationIdentityResourceModel) bool {
	switch {
	case errors.Is(err, errProviderScopedToMemberOrg):
		diags.AddError(
			"Provider is not scoped to the sub-organization",
			fmt.Sprintf("Machine identity %s belongs to the organization the provider is scoped to, so the membership found there is the identity's own, not the sub-organization link this resource manages. Scope the provider to the sub-organization the identity was linked into, through auth.organization_slug or a token minted for it.", model.IdentityID.ValueString()),
		)
	case errors.Is(err, errProviderScopedToOtherOrg):
		diags.AddError(
			"Provider is scoped to a different sub-organization",
			fmt.Sprintf("Machine identity %s was linked into sub-organization %s, but the provider is scoped to another organization. Scope the provider to that sub-organization, through auth.organization_slug or a token minted for it.", model.IdentityID.ValueString(), model.OrganizationID.ValueString()),
		)
	default:
		return false
	}
	return true
}

// The identity is either native to the session's org or was linked outside Terraform. Only the
// second one gets the import hint.
func existingIdentityMembershipError(diags *diag.Diagnostics, sessionOrgID string, membership infisical.OrgIdentityMembership) {
	if membership.Identity.OrgID == sessionOrgID {
		nativeIdentityError(diags, membership.Identity.ID)
		return
	}

	diags.AddError(
		"Identity is already linked to the sub-organization",
		fmt.Sprintf("Machine identity %s is already linked to the organization the provider is scoped to. To manage it with Terraform, import it: terraform import <resource address> %s", membership.Identity.ID, membership.Identity.ID),
	)
}

func (r *subOrganizationIdentityResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to create sub-organization identity",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var plan subOrganizationIdentityResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	roles, diags := buildSubOrganizationRoles(subOrgMemberIdentity, plan.Roles)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	sessionOrgID, err := r.client.GetSessionOrganizationID()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error linking identity to sub-organization",
			"Couldn't determine the organization the provider is scoped to, unexpected error: "+err.Error(),
		)
		return
	}

	identityID := plan.IdentityID.ValueString()

	created, err := r.client.CreateOrgIdentityMembership(infisical.CreateOrgIdentityMembershipRequest{
		IdentityID: identityID,
		Roles:      roles,
	})
	if err != nil {
		// A second link is refused with a 400, so look for the membership to explain why.
		if existing, lookupErr := r.client.GetOrgIdentityMembership(identityID); lookupErr == nil {
			existingIdentityMembershipError(&resp.Diagnostics, sessionOrgID, existing)
			return
		}

		resp.Diagnostics.AddError(
			"Error linking identity to sub-organization",
			"Couldn't link the identity to the sub-organization, unexpected error: "+err.Error(),
		)
		return
	}

	plan.MembershipID = types.StringValue(created.ID)
	plan.OrganizationID = types.StringValue(sessionOrgID)
	plan.IdentityName = types.StringNull()

	// The create response has no identity details. The link exists at this point, so a failed
	// read must not lose it from state: the next refresh fills in the name.
	membership, err := r.client.GetOrgIdentityMembership(identityID)
	if err != nil {
		resp.Diagnostics.AddWarning(
			"Couldn't read the linked identity",
			"The identity was linked to the sub-organization, but reading the membership back failed, so identity_name is empty until the next refresh: "+err.Error(),
		)
	} else {
		setSubOrganizationIdentityComputed(&plan, membership)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *subOrganizationIdentityResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to read sub-organization identity",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var state subOrganizationIdentityResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.IdentityID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	membership, sessionOrgID, err := r.getLinkedMembership(state.IdentityID.ValueString(), state.OrganizationID.ValueString())
	if err != nil {
		if errors.Is(err, infisical.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		if reportIdentityScopeError(&resp.Diagnostics, err, state) {
			return
		}

		resp.Diagnostics.AddError(
			"Error reading sub-organization identity",
			"Couldn't read the identity's sub-organization membership, unexpected error: "+err.Error(),
		)
		return
	}

	setSubOrganizationIdentityComputed(&state, membership)
	state.OrganizationID = types.StringValue(sessionOrgID)
	state.Roles = subOrganizationRolesFromAPI(membership.Roles, state.Roles)

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *subOrganizationIdentityResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to update sub-organization identity",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var plan subOrganizationIdentityResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state subOrganizationIdentityResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	roles, diags := buildSubOrganizationRoles(subOrgMemberIdentity, plan.Roles)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	membership, sessionOrgID, err := r.getLinkedMembership(state.IdentityID.ValueString(), state.OrganizationID.ValueString())
	if err != nil {
		switch {
		case reportIdentityScopeError(&resp.Diagnostics, err, state):
		case errors.Is(err, infisical.ErrNotFound):
			resp.Diagnostics.AddError(
				"Identity is no longer linked to the sub-organization",
				fmt.Sprintf("Machine identity %s has no membership in the organization the provider is scoped to. Run a plan with refresh to recreate the link.", state.IdentityID.ValueString()),
			)
		default:
			resp.Diagnostics.AddError(
				"Error updating sub-organization identity",
				"Couldn't read the identity's sub-organization membership, unexpected error: "+err.Error(),
			)
		}
		return
	}

	// PATCH replaces the whole role set, so the full set is always sent.
	if _, err := r.client.UpdateOrgIdentityMembership(infisical.UpdateOrgIdentityMembershipRequest{
		IdentityID: state.IdentityID.ValueString(),
		Roles:      roles,
	}); err != nil {
		resp.Diagnostics.AddError(
			"Error updating sub-organization identity",
			"Couldn't update the identity's roles in the sub-organization, unexpected error: "+err.Error(),
		)
		return
	}

	setSubOrganizationIdentityComputed(&plan, membership)
	plan.OrganizationID = types.StringValue(sessionOrgID)

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *subOrganizationIdentityResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to delete sub-organization identity",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var state subOrganizationIdentityResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, _, err := r.getLinkedMembership(state.IdentityID.ValueString(), state.OrganizationID.ValueString()); err != nil {
		switch {
		case errors.Is(err, infisical.ErrNotFound):
		case reportIdentityScopeError(&resp.Diagnostics, err, state):
		default:
			resp.Diagnostics.AddError(
				"Error deleting sub-organization identity",
				"Couldn't read the identity's sub-organization membership, unexpected error: "+err.Error(),
			)
		}
		return
	}

	// The API answers 404 for an identity that is gone or no longer linked, which is what the delete wanted.
	if err := r.client.DeleteOrgIdentityMembership(state.IdentityID.ValueString()); err != nil && !errors.Is(err, infisical.ErrNotFound) {
		resp.Diagnostics.AddError(
			"Error deleting sub-organization identity",
			"Couldn't unlink the identity from the sub-organization, unexpected error: "+err.Error(),
		)
	}
}

// Takes the ID of the linked machine identity.
func (r *subOrganizationIdentityResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to import sub-organization identity",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	parsedID, err := uuid.Parse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid import ID",
			fmt.Sprintf("Expected the ID of the linked machine identity (a UUID), got %q.", req.ID),
		)
		return
	}
	// The API returns IDs in lowercase, and identity_id only accepts that form.
	identityID := parsedID.String()

	membership, sessionOrgID, err := r.getLinkedMembership(identityID, "")
	if err != nil {
		switch {
		case errors.Is(err, infisical.ErrNotFound):
			resp.Diagnostics.AddError(
				"Identity not found",
				fmt.Sprintf("No machine identity %s is linked to the organization the provider is scoped to.", identityID),
			)
		case errors.Is(err, errProviderScopedToMemberOrg):
			nativeIdentityError(&resp.Diagnostics, identityID)
		default:
			resp.Diagnostics.AddError(
				"Error importing sub-organization identity",
				"Couldn't read the identity's sub-organization membership, unexpected error: "+err.Error(),
			)
		}
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("identity_id"), membership.Identity.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization_id"), sessionOrgID)...)
}
