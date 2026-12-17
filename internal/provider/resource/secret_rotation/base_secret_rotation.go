package resource

import (
	"context"
	"fmt"
	infisical "terraform-provider-infisical/internal/client"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &SecretRotationBaseResource{}
	_ resource.ResourceWithConfigure   = &SecretRotationBaseResource{}
	_ resource.ResourceWithImportState = &SecretRotationBaseResource{}
	_ resource.ResourceWithModifyPlan  = &SecretRotationBaseResource{}
)

type RotateAtUtc struct {
	Hours   types.Int64 `tfsdk:"hours"`
	Minutes types.Int64 `tfsdk:"minutes"`
}

// SecretRotationBaseResource is the resource implementation.
type SecretRotationBaseResource struct {
	Provider           infisical.SecretRotationProvider
	ResourceTypeName   string // terraform resource name suffix
	SecretRotationName string // complete descriptive name of the secret rotation
	AppConnection      infisical.AppConnectionApp
	client             *infisical.Client

	ParametersAttributes   map[string]schema.Attribute
	ReadParametersFromPlan func(ctx context.Context, plan SecretRotationBaseResourceModel) (map[string]interface{}, diag.Diagnostics)
	ReadParametersFromApi  func(ctx context.Context, secretRotation infisical.SecretRotation) (types.Object, diag.Diagnostics)

	SecretsMappingAttributes   map[string]schema.Attribute
	ReadSecretsMappingFromPlan func(ctx context.Context, plan SecretRotationBaseResourceModel) (map[string]interface{}, diag.Diagnostics)
	ReadSecretsMappingFromApi  func(ctx context.Context, secretRotation infisical.SecretRotation) (types.Object, diag.Diagnostics)

	TemporaryParametersAttributes   map[string]schema.Attribute
	ReadTemporaryParametersFromPlan func(ctx context.Context, plan SecretRotationBaseResourceModel) (map[string]interface{}, diag.Diagnostics)
	ReadTemporaryParametersFromApi  func(ctx context.Context, secretRotation infisical.SecretRotation) (types.Object, diag.Diagnostics)
}

type SecretRotationBaseResourceModel struct {
	ID                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	Description         types.String `tfsdk:"description"`
	AutoRotationEnabled types.Bool   `tfsdk:"auto_rotation_enabled"`
	ProjectID           types.String `tfsdk:"project_id"`
	ConnectionID        types.String `tfsdk:"connection_id"`
	Environment         types.String `tfsdk:"environment"`
	SecretPath          types.String `tfsdk:"secret_path"`

	RotationInterval types.Int32  `tfsdk:"rotation_interval"`
	RotateAtUtc      *RotateAtUtc `tfsdk:"rotate_at_utc"`
	RotationVersion  types.Int64  `tfsdk:"rotation_version"`

	Parameters          types.Object `tfsdk:"parameters"`
	SecretsMapping      types.Object `tfsdk:"secrets_mapping"`
	TemporaryParameters types.Object `tfsdk:"temporary_parameters"`
}

// Metadata returns the resource type name.
func (r *SecretRotationBaseResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + r.ResourceTypeName
}

func (r *SecretRotationBaseResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Create and manage %s Secret Rotations", r.SecretRotationName),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The ID of the secret rotation.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description: "The name of the secret rotation.",
				Required:    true,
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The description of the secret rotation.",
			},
			"auto_rotation_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether secrets should be automatically rotated.",
				Default:     booldefault.StaticBool(true),
			},
			"project_id": schema.StringAttribute{
				Required:      true,
				Description:   "The ID of the Infisical project to create the secret rotation in.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"connection_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the connection to use for the secret rotation.",
			},
			"environment": schema.StringAttribute{
				Required:      true,
				Description:   "The slug of the project environment to rotate secrets from.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"secret_path": schema.StringAttribute{
				Required:      true,
				Description:   "The folder path to rotate secrets from.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},

			"rotation_interval": schema.Int32Attribute{
				Optional:    true,
				Computed:    true,
				Description: "How many days to wait between each rotation.",
				Default:     int32default.StaticInt32(30),
			},
			"rotate_at_utc": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "At which UTC time the rotation should occur.",
				Attributes: map[string]schema.Attribute{
					"hours": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "The hour at which the rotation should occur (UTC).",
						Default:     int64default.StaticInt64(0),
					},
					"minutes": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "The minute at which the rotation should occur (UTC).",
						Default:     int64default.StaticInt64(0),
					},
				},
				Default: objectdefault.StaticValue(types.ObjectValueMust(
					map[string]attr.Type{
						"hours":   types.Int64Type,
						"minutes": types.Int64Type,
					},
					map[string]attr.Value{
						"hours":   types.Int64Value(0),
						"minutes": types.Int64Value(0),
					},
				)),
			},

			"rotation_version": schema.Int64Attribute{
				Optional: true,
				Description: "Increment this value to rotate the generated credentials on the next apply. " +
					"Setting it for the first time on an existing rotation (including after an import) also triggers a rotation. " +
					"Creating a rotation does not trigger an extra rotation. The value cannot decrease. " +
					"If the same apply also changes other attributes, such as `parameters` or `secrets_mapping`, the rotation can still use their previous values. " +
					"To avoid this, apply those changes first and increment `rotation_version` in a separate apply. " +
					"The machine identity needs the Rotate Secrets permission on the rotation.",
				Validators: []validator.Int64{int64validator.AtLeast(1)},
			},

			"parameters": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Parameters to modify how secrets are rotated.",
				Attributes:  r.ParametersAttributes,
			},
			"secrets_mapping": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Secret mappings to modify how secrets are rotated.",
				Attributes:  r.SecretsMappingAttributes,
			},
			"temporary_parameters": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "Temporary parameters to modify how secrets are rotated.",
				Attributes:  r.TemporaryParametersAttributes,
			},
		},
	}
}

// Configure adds the provider configured client to the resource.
func (r *SecretRotationBaseResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*infisical.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Source Configure Type",
			fmt.Sprintf("Expected *http.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

// Create creates the resource and sets the initial Terraform state.
func (r *SecretRotationBaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to create secret rotation",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	// Retrieve values from plan
	var plan SecretRotationBaseResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	parameters, diags := r.ReadParametersFromPlan(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	secretsMapping, diags := r.ReadSecretsMappingFromPlan(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var temporaryParameters map[string]interface{}
	if r.ReadTemporaryParametersFromPlan != nil {
		if !(plan.TemporaryParameters.IsNull() || plan.TemporaryParameters.IsUnknown()) {
			temporaryParameters, diags = r.ReadTemporaryParametersFromPlan(ctx, plan)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
		} else {
			temporaryParameters = nil
		}
	} else {
		temporaryParameters = nil
	}

	secretRotation, err := r.client.CreateSecretRotation(infisical.CreateSecretRotationRequest{
		Provider:            r.Provider,
		Name:                plan.Name.ValueString(),
		Description:         plan.Description.ValueString(),
		AutoRotationEnabled: plan.AutoRotationEnabled.ValueBool(),
		ProjectID:           plan.ProjectID.ValueString(),
		ConnectionID:        plan.ConnectionID.ValueString(),
		Environment:         plan.Environment.ValueString(),
		SecretPath:          plan.SecretPath.ValueString(),

		RotationInterval: plan.RotationInterval.ValueInt32(),
		RotateAtUtc: infisical.SecretRotationRotateAtUtc{
			Hours:   plan.RotateAtUtc.Hours.ValueInt64(),
			Minutes: plan.RotateAtUtc.Minutes.ValueInt64(),
		},

		Parameters:          parameters,
		SecretsMapping:      secretsMapping,
		TemporaryParameters: temporaryParameters,
	})

	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating secret rotation",
			"Couldn't create secret rotation, unexpected error: "+err.Error(),
		)
		return
	}

	plan.ID = types.StringValue(secretRotation.ID)

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Read refreshes the Terraform state with the latest data.
func (r *SecretRotationBaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to read secret rotation",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	// Get current state
	var state SecretRotationBaseResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	secretRotation, err := r.client.GetSecretRotationById(infisical.GetSecretRotationByIdRequest{
		Provider: r.Provider,
		ID:       state.ID.ValueString(),
	})

	if err != nil {
		if err == infisical.ErrNotFound {
			resp.State.RemoveResource(ctx)
			return
		} else {
			resp.Diagnostics.AddError(
				"Error reading secret rotation",
				"Couldn't read secret rotation, unexpected error: "+err.Error(),
			)
			return
		}
	}

	state.Name = types.StringValue(secretRotation.Name)

	if !(state.Description.IsNull() && secretRotation.Description == "") {
		state.Description = types.StringValue(secretRotation.Description)
	}

	state.AutoRotationEnabled = types.BoolValue(secretRotation.AutoRotationEnabled)
	state.ProjectID = types.StringValue(secretRotation.ProjectID)
	state.ConnectionID = types.StringValue(secretRotation.Connection.ConnectionID)
	state.Environment = types.StringValue(secretRotation.Environment.Slug)
	state.SecretPath = types.StringValue(secretRotation.SecretFolder.Path)

	state.RotationInterval = types.Int32Value(secretRotation.RotationInterval)
	// RotateAtUtc is nil when the resource is imported
	if state.RotateAtUtc == nil {
		state.RotateAtUtc = &RotateAtUtc{}
	}
	if secretRotation.RotateAtUtc != nil {
		state.RotateAtUtc.Hours = types.Int64Value(secretRotation.RotateAtUtc.Hours)
		state.RotateAtUtc.Minutes = types.Int64Value(secretRotation.RotateAtUtc.Minutes)
	} else {
		state.RotateAtUtc.Hours = types.Int64Value(0)
		state.RotateAtUtc.Minutes = types.Int64Value(0)
	}

	state.Parameters, diags = r.ReadParametersFromApi(ctx, secretRotation)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state.SecretsMapping, diags = r.ReadSecretsMappingFromApi(ctx, secretRotation)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.ReadTemporaryParametersFromApi != nil {
		state.TemporaryParameters, diags = r.ReadTemporaryParametersFromApi(ctx, secretRotation)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

func (r *SecretRotationBaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to update secret rotation",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	// Retrieve values from plan
	var plan SecretRotationBaseResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state SecretRotationBaseResourceModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	parameters, diags := r.ReadParametersFromPlan(ctx, plan)
	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	secretsMapping, diags := r.ReadSecretsMappingFromPlan(ctx, plan)
	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	var temporaryParameters map[string]interface{}
	if r.ReadTemporaryParametersFromPlan != nil {
		if !(plan.TemporaryParameters.IsNull() || plan.TemporaryParameters.IsUnknown()) {
			temporaryParameters, diags = r.ReadTemporaryParametersFromPlan(ctx, plan)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
		} else {
			temporaryParameters = nil
		}
	} else {
		temporaryParameters = nil
	}

	updatedSecretRotation, err := r.client.UpdateSecretRotation(infisical.UpdateSecretRotationRequest{
		Provider:            r.Provider,
		ID:                  state.ID.ValueString(),
		Name:                plan.Name.ValueString(),
		Description:         plan.Description.ValueString(),
		AutoRotationEnabled: plan.AutoRotationEnabled.ValueBool(),
		ConnectionID:        plan.ConnectionID.ValueString(),

		RotationInterval: plan.RotationInterval.ValueInt32(),
		RotateAtUtc: infisical.SecretRotationRotateAtUtc{
			Hours:   plan.RotateAtUtc.Hours.ValueInt64(),
			Minutes: plan.RotateAtUtc.Minutes.ValueInt64(),
		},

		Parameters:          parameters,
		SecretsMapping:      secretsMapping,
		TemporaryParameters: temporaryParameters,
	})

	if err != nil {
		resp.Diagnostics.AddError(
			"Error updating secret rotation",
			"Couldn't update secret rotation, unexpected error: "+err.Error(),
		)
		return
	}

	if shouldRotateSecretRotation(state.RotationVersion, plan.RotationVersion) {
		// Save the PATCHed values with the old rotation_version first, so a failed rotation is
		// tried again on the next apply instead of being recorded as done.
		pendingState := plan
		pendingState.RotationVersion = state.RotationVersion
		diags = resp.State.Set(ctx, pendingState)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		_, err = r.client.RotateSecretRotation(infisical.RotateSecretRotationRequest{
			Provider: r.Provider,
			ID:       state.ID.ValueString(),
		})

		if err != nil {
			// An error does not always mean that nothing rotated. The API saves the new credentials
			// before it writes the audit log, clears the secret cache and queues the secret syncs,
			// and it still returns an error when one of those steps fails. Recording the old
			// rotation_version then would rotate a second time on the next apply.
			if !r.rotatedSince(state.ID.ValueString(), updatedSecretRotation.LastRotatedAt) {
				resp.Diagnostics.AddError(
					"Error rotating secret rotation",
					"Couldn't rotate secret rotation, unexpected error: "+err.Error(),
				)
				return
			}

			// Record the new rotation_version, but still fail the apply. The steps after the save
			// did not all run, so resources that depend on this one must not continue as if the
			// rotation had finished.
			diags = resp.State.Set(ctx, plan)
			resp.Diagnostics.Append(diags...)
			resp.Diagnostics.AddError(
				"Error rotating secret rotation",
				"The new credentials were saved, but the rotation did not finish: "+err.Error()+
					". rotation_version was recorded, so the next apply does not rotate again. "+
					"Check the rotation status and its secret syncs in Infisical.",
			)
			return
		}
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *SecretRotationBaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to delete secret rotation",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var state SecretRotationBaseResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.DeleteSecretRotation(infisical.DeleteSecretRotationRequest{
		Provider: r.Provider,
		ID:       state.ID.ValueString(),
	})

	if err != nil {
		if err == infisical.ErrNotFound {
			return
		}
		resp.Diagnostics.AddError(
			"Error deleting secret rotation",
			"Couldn't delete secret rotation from Infisical, unexpected error: "+err.Error(),
		)
	}
}

// ModifyPlan rejects a lower rotation_version at plan time, so it is never mistaken for a bump.
func (r *SecretRotationBaseResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Nothing to compare on create or destroy.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var stateVersion, planVersion types.Int64
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("rotation_version"), &stateVersion)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("rotation_version"), &planVersion)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if stateVersion.IsNull() || stateVersion.IsUnknown() || planVersion.IsNull() || planVersion.IsUnknown() {
		return
	}

	if planVersion.ValueInt64() < stateVersion.ValueInt64() {
		resp.Diagnostics.AddAttributeError(
			path.Root("rotation_version"),
			"Invalid rotation_version",
			fmt.Sprintf("rotation_version cannot decrease (from %d to %d). Increment it to trigger a rotation.", stateVersion.ValueInt64(), planVersion.ValueInt64()),
		)
	}
}

func shouldRotateSecretRotation(stateVersion, planVersion types.Int64) bool {
	if planVersion.IsNull() || planVersion.IsUnknown() {
		return false
	}

	// since the plan version is not null, it triggers the first time the version is added
	if stateVersion.IsNull() || stateVersion.IsUnknown() {
		return true
	}
	return planVersion.ValueInt64() != stateVersion.ValueInt64()
}

func (r *SecretRotationBaseResource) rotatedSince(id string, since time.Time) bool {
	if since.IsZero() {
		return false
	}

	secretRotation, err := r.client.GetSecretRotationById(infisical.GetSecretRotationByIdRequest{
		Provider: r.Provider,
		ID:       id,
	})
	if err != nil {
		return false
	}

	return secretRotation.LastRotatedAt.After(since)
}

// ImportState imports the secret rotation using its ID.
func (r *SecretRotationBaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
