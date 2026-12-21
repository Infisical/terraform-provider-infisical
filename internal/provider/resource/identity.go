package resource

import (
	"context"
	"fmt"
	infisical "terraform-provider-infisical/internal/client"
	tfpkg "terraform-provider-infisical/internal/pkg/terraform"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// NewIdentityResource is a helper function to simplify the provider implementation.
func NewIdentityResource() resource.Resource {
	return &IdentityResource{}
}

// IdentityResource is the resource implementation.
type IdentityResource struct {
	client *infisical.Client
}

type MetaEntry struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

// IdentityResourceSourceModel describes the data source data model.
type IdentityResourceModel struct {
	ID                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	HasDeleteProtection types.Bool   `tfsdk:"has_delete_protection"`
	IsDisabled          types.Bool   `tfsdk:"is_disabled"`
	AuthModes           types.List   `tfsdk:"auth_modes"`
	Role                types.String `tfsdk:"role"`
	OrgID               types.String `tfsdk:"org_id"`
	Metadata            []MetaEntry  `tfsdk:"metadata"`
}

const identityIsDisabledDescription = "Whether the identity is disabled. A disabled identity cannot log in with any auth method, and Infisical refuses its existing access tokens until it is enabled again. " +
	"Defaults to false, so an apply re-enables an identity that was disabled outside of Terraform. If you disable identities outside of Terraform, for example in the Infisical UI during an incident, add `is_disabled` to `lifecycle.ignore_changes`. " +
	"To change this value, the provider's identity needs the Edit permission on identities and a role that is not less privileged than the target identity. " +
	"Requires an Infisical version that supports disabling machine identities."

func identityIsDisabledForUpdate(plan, state types.Bool) *bool {
	if plan.Equal(state) {
		return nil
	}
	return tfpkg.BoolPtrIfKnown(plan)
}

func addIdentityStatusError(diags *diag.Diagnostics, isDisabled bool, err error) {
	if err == infisical.ErrNotFound {
		diags.AddError(
			"Error updating identity status",
			fmt.Sprintf("Couldn't set is_disabled to %t: Infisical returned 404 for the identity status endpoint. The identity was deleted, or the Infisical instance is on a version that does not support disabling machine identities. Upgrade Infisical, or remove is_disabled from the configuration.", isDisabled),
		)
		return
	}
	diags.AddError(
		"Error updating identity status",
		"Couldn't update identity status in Infisical, unexpected error: "+err.Error(),
	)
}

// addIdentityIsDisabledNotAppliedError reports an older Infisical version that silently ignored
// isDisabled on create, so an identity the user asked to disable is not left enabled without an error.
func addIdentityIsDisabledNotAppliedError(diags *diag.Diagnostics, planned types.Bool, actual bool) {
	if planned.IsNull() || planned.IsUnknown() || planned.ValueBool() == actual {
		return
	}
	diags.AddError(
		"Infisical did not apply is_disabled",
		fmt.Sprintf("is_disabled was set to %t, but Infisical reports %t for the identity. The Infisical instance is probably on a version that does not support disabling machine identities. Upgrade Infisical, or remove is_disabled from the configuration.", planned.ValueBool(), actual),
	)
}

// Metadata returns the resource type name.
func (r *IdentityResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity"
}

// Schema defines the schema for the resource.
func (r *IdentityResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Create and manage identity in Infisical.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Description: "The name for the identity",
				Required:    true,
			},
			"has_delete_protection": schema.BoolAttribute{
				Description: "Whether the identity has delete protection, defaults to false",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"is_disabled": schema.BoolAttribute{
				Description: identityIsDisabledDescription,
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"org_id": schema.StringAttribute{
				Description:   "The ID of the organization for the identity",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"role": schema.StringAttribute{
				Description: "The role for the identity. Available default role options are 'admin', 'member', and 'no-access'. If you've created custom roles, you can use their slugs as well.",
				Required:    true,
			},
			"id": schema.StringAttribute{
				Description:   "The ID of the identity",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"auth_modes": schema.ListAttribute{
				ElementType: types.StringType,
				Description: "The authentication types of the identity",
				Computed:    true,
			},
			"metadata": schema.SetNestedAttribute{
				Description: "The metadata associated with this identity",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key": schema.StringAttribute{
							Description: "The key of the metadata object",
							Required:    true,
						},
						"value": schema.StringAttribute{
							Description: "The value of the metadata object",
							Required:    true,
						},
					},
				},
			},
		},
	}
}

// Configure adds the provider configured client to the resource.
func (r *IdentityResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*infisical.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected resource Configure Type",
			fmt.Sprintf("Expected *http.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

// Create creates the resource and sets the initial Terraform state.
func (r *IdentityResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to create identity",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	// Retrieve values from plan
	var plan IdentityResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	metadata := []infisical.CreateMetaEntry{}
	if plan.Metadata != nil {
		for _, el := range plan.Metadata {
			metadata = append(metadata, infisical.CreateMetaEntry{
				Key:   el.Key.ValueString(),
				Value: el.Value.ValueString(),
			})
		}
	}

	newIdentity, err := r.client.CreateIdentity(infisical.CreateIdentityRequest{
		OrgID:               plan.OrgID.ValueString(),
		Name:                plan.Name.ValueString(),
		HasDeleteProtection: plan.HasDeleteProtection.ValueBool(),
		IsDisabled:          tfpkg.BoolPtrIfKnown(plan.IsDisabled),
		Role:                plan.Role.ValueString(),
		Metadata:            metadata,
	})

	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating identity",
			"Couldn't save tag to Infisical, unexpected error: "+err.Error(),
		)
		return
	}

	addIdentityIsDisabledNotAppliedError(&resp.Diagnostics, plan.IsDisabled, newIdentity.Identity.IsDisabled)

	plan.ID = types.StringValue(newIdentity.Identity.ID)
	plan.HasDeleteProtection = types.BoolValue(newIdentity.Identity.HasDeleteProtection)
	plan.IsDisabled = types.BoolValue(newIdentity.Identity.IsDisabled)

	if len(newIdentity.Identity.AuthMethods) > 0 {
		elements := make([]attr.Value, len(newIdentity.Identity.AuthMethods))
		for i, method := range newIdentity.Identity.AuthMethods {
			elements[i] = types.StringValue(method)
		}
		plan.AuthModes = types.ListValueMust(types.StringType, elements)
	} else {
		plan.AuthModes = types.ListNull(types.StringType)
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

}

// Read refreshes the Terraform state with the latest data.
func (r *IdentityResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to read identity role",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	// Get current state
	var state IdentityResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	// Get the latest data from the API
	orgIdentity, err := r.client.GetIdentity(infisical.GetIdentityRequest{
		IdentityID: state.ID.ValueString(),
	})

	if err != nil {
		if err == infisical.ErrNotFound {
			resp.State.RemoveResource(ctx)
			return
		} else {
			resp.Diagnostics.AddError(
				"Error reading identity",
				"Couldn't read identity from Infisical, unexpected error: "+err.Error(),
			)
			return
		}
	}

	state.Name = types.StringValue(orgIdentity.Identity.Name)
	state.HasDeleteProtection = types.BoolValue(orgIdentity.Identity.HasDeleteProtection)
	state.IsDisabled = types.BoolValue(orgIdentity.Identity.IsDisabled)
	if len(orgIdentity.Identity.AuthMethods) > 0 {
		elements := make([]attr.Value, len(orgIdentity.Identity.AuthMethods))
		for i, method := range orgIdentity.Identity.AuthMethods {
			elements[i] = types.StringValue(method)
		}
		state.AuthModes = types.ListValueMust(types.StringType, elements)
	} else {
		state.AuthModes = types.ListNull(types.StringType)
	}

	if orgIdentity.CustomRole != nil {
		state.Role = types.StringValue(orgIdentity.CustomRole.Slug)
	} else {
		state.Role = types.StringValue(orgIdentity.Role)
	}

	if state.Metadata != nil {
		if len(orgIdentity.Metadata) > 0 {
			var converted []MetaEntry
			for _, m := range orgIdentity.Metadata {
				converted = append(converted, MetaEntry{
					Key:   types.StringValue(m.Key),
					Value: types.StringValue(m.Value),
				})
			}
			state.Metadata = converted
		} else {
			state.Metadata = []MetaEntry{}
		}
	}

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *IdentityResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to update identity",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	// Retrieve values from plan
	var plan IdentityResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state IdentityResourceModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	metadata := []infisical.CreateMetaEntry{}
	if plan.Metadata != nil {
		for _, el := range plan.Metadata {
			metadata = append(metadata, infisical.CreateMetaEntry{
				Key:   el.Key.ValueString(),
				Value: el.Value.ValueString(),
			})
		}
	}

	// Disabling runs before the other writes and enabling after them, so a failed write never leaves
	// the identity enabled with permissions that the plan was going to lower.
	isDisabled := identityIsDisabledForUpdate(plan.IsDisabled, state.IsDisabled)
	if isDisabled != nil && *isDisabled {
		status, err := r.client.UpdateIdentityStatus(infisical.UpdateIdentityStatusRequest{
			IdentityID: state.ID.ValueString(),
			IsDisabled: true,
		})
		if err != nil {
			addIdentityStatusError(&resp.Diagnostics, true, err)
			return
		}
		state.IsDisabled = types.BoolValue(status.Identity.IsDisabled)
	}

	orgIdentity, err := r.client.UpdateIdentity(infisical.UpdateIdentityRequest{
		IdentityID:          state.ID.ValueString(),
		Name:                plan.Name.ValueString(),
		HasDeleteProtection: plan.HasDeleteProtection.ValueBool(),
		Role:                plan.Role.ValueString(),
		Metadata:            metadata,
	})

	if err != nil {
		// Keep the status change in state, so the next plan does not offer to apply it again.
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
		resp.Diagnostics.AddError(
			"Error updating identity",
			"Couldn't update identity from Infisical, unexpected error: "+err.Error(),
		)
		return
	}

	plan.HasDeleteProtection = types.BoolValue(orgIdentity.Identity.HasDeleteProtection)
	plan.IsDisabled = types.BoolValue(orgIdentity.Identity.IsDisabled)

	if len(orgIdentity.Identity.AuthMethods) > 0 {
		elements := make([]attr.Value, len(orgIdentity.Identity.AuthMethods))
		for i, method := range orgIdentity.Identity.AuthMethods {
			elements[i] = types.StringValue(method)
		}
		plan.AuthModes = types.ListValueMust(types.StringType, elements)
	} else {
		plan.AuthModes = types.ListNull(types.StringType)
	}

	if isDisabled != nil && !*isDisabled {
		status, err := r.client.UpdateIdentityStatus(infisical.UpdateIdentityStatusRequest{
			IdentityID: state.ID.ValueString(),
			IsDisabled: false,
		})
		if err != nil {
			// The other writes landed and the identity is still disabled, so the next plan offers only the enable.
			resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
			addIdentityStatusError(&resp.Diagnostics, false, err)
			return
		}
		plan.IsDisabled = types.BoolValue(status.Identity.IsDisabled)
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *IdentityResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {

	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to delete identity",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var state IdentityResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DeleteIdentity(infisical.DeleteIdentityRequest{
		IdentityID: state.ID.ValueString(),
	})

	if err != nil {
		// The identity is already gone, which is the result that the delete wanted.
		if err == infisical.ErrNotFound {
			return
		}
		resp.Diagnostics.AddError(
			"Error deleting identity",
			"Couldn't delete identity from Infisical, unexpected error: "+err.Error(),
		)
		return
	}

}

func (r *IdentityResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to import identity role",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	orgIdentity, err := r.client.GetIdentity(infisical.GetIdentityRequest{
		IdentityID: req.ID,
	})

	if err != nil {
		if err == infisical.ErrNotFound {
			resp.Diagnostics.AddError(
				"Error importing identity",
				fmt.Sprintf("No identity found with ID: %s", req.ID),
			)
			return
		} else {
			resp.Diagnostics.AddError(
				"Error importing identity",
				"Couldn't read identity from Infisical, unexpected error: "+err.Error(),
			)
			return
		}
	}

	var state IdentityResourceModel
	state.ID = types.StringValue(req.ID)
	state.Name = types.StringValue(orgIdentity.Identity.Name)
	state.HasDeleteProtection = types.BoolValue(orgIdentity.Identity.HasDeleteProtection)
	state.IsDisabled = types.BoolValue(orgIdentity.Identity.IsDisabled)

	if len(orgIdentity.Identity.AuthMethods) > 0 {
		elements := make([]attr.Value, len(orgIdentity.Identity.AuthMethods))
		for i, method := range orgIdentity.Identity.AuthMethods {
			elements[i] = types.StringValue(method)
		}
		state.AuthModes = types.ListValueMust(types.StringType, elements)
	} else {
		state.AuthModes = types.ListNull(types.StringType)
	}

	if orgIdentity.CustomRole != nil {
		state.Role = types.StringValue(orgIdentity.CustomRole.Slug)
	} else {
		state.Role = types.StringValue(orgIdentity.Role)
	}

	state.OrgID = types.StringValue(orgIdentity.OrgID)

	if len(orgIdentity.Metadata) > 0 {
		var converted []MetaEntry
		for _, m := range orgIdentity.Metadata {
			converted = append(converted, MetaEntry{
				Key:   types.StringValue(m.Key),
				Value: types.StringValue(m.Value),
			})
		}
		state.Metadata = converted
	} else {
		state.Metadata = []MetaEntry{}
	}

	diags := resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

}
