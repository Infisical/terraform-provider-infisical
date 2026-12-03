package resource

import (
	"context"
	"fmt"
	infisical "terraform-provider-infisical/internal/client"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type SecretRotationOpenRouterApiKeyParametersModel struct {
	Name               types.String  `tfsdk:"name"`
	WorkspaceID        types.String  `tfsdk:"workspace_id"`
	Limit              types.Float64 `tfsdk:"limit"`
	LimitReset         types.String  `tfsdk:"limit_reset"`
	IncludeByokInLimit types.Bool    `tfsdk:"include_byok_in_limit"`
}

type SecretRotationOpenRouterApiKeySecretsMappingModel struct {
	ApiKey types.String `tfsdk:"api_key"`
}

var secretRotationOpenRouterApiKeyParametersAttrTypes = map[string]attr.Type{
	"name":                  types.StringType,
	"workspace_id":          types.StringType,
	"limit":                 types.Float64Type,
	"limit_reset":           types.StringType,
	"include_byok_in_limit": types.BoolType,
}

var secretRotationOpenRouterApiKeySecretsMappingAttrTypes = map[string]attr.Type{
	"api_key": types.StringType,
}

func NewSecretRotationOpenRouterApiKeyResource() resource.Resource {
	return &SecretRotationBaseResource{
		Provider:           infisical.SecretRotationProviderOpenRouterApiKey,
		SecretRotationName: "OpenRouter API Key",
		ResourceTypeName:   "_secret_rotation_open_router_api_key",
		AppConnection:      infisical.AppConnectionAppOpenRouter,
		ParametersAttributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the OpenRouter API keys that the rotation creates, up to 100 characters. A change applies to the next key that a rotation creates.",
			},
			"workspace_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the OpenRouter workspace to create the API keys in. Defaults to the management key's default workspace. Infisical can't move a rotation to another workspace, so changing this creates a new rotation. Requires Infisical v0.166.6 or later: older versions ignore it and use the default workspace.",
				// Infisical refuses to change it (throwOnImmutableParameterUpdate in secret-rotation-v2-fns.ts).
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"limit": schema.Float64Attribute{
				Optional:    true,
				Description: "The spending limit, in USD, of each API key that the rotation creates. Omit it for no limit. A change applies to the next key that a rotation creates.",
			},
			"limit_reset": schema.StringAttribute{
				Optional:    true,
				Description: "How often the spending limit resets. Possible values are: daily, weekly, monthly. Omit it for a limit that never resets. A change applies to the next key that a rotation creates.",
				Validators: []validator.String{
					stringvalidator.OneOf("daily", "weekly", "monthly"),
				},
			},
			"include_byok_in_limit": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether usage through your own provider keys (BYOK) counts toward the spending limit. A change applies to the next key that a rotation creates.",
			},
		},
		SecretsMappingAttributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Required:    true,
				Description: "The name of the secret that the rotated OpenRouter API key will be mapped to.",
			},
		},

		// Infisical stores the parameters it receives as a whole (updateSecretRotation in
		// secret-rotation-v2-service.ts spreads the payload into the row), so leaving an optional
		// field out of an update clears it.
		ReadParametersFromPlan: func(ctx context.Context, plan SecretRotationBaseResourceModel) (map[string]interface{}, diag.Diagnostics) {
			parametersMap := make(map[string]interface{})
			var parameters SecretRotationOpenRouterApiKeyParametersModel

			diags := plan.Parameters.As(ctx, &parameters, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, diags
			}

			parametersMap["name"] = parameters.Name.ValueString()

			if !parameters.WorkspaceID.IsNull() && !parameters.WorkspaceID.IsUnknown() {
				parametersMap["workspaceId"] = parameters.WorkspaceID.ValueString()
			}

			if !parameters.Limit.IsNull() && !parameters.Limit.IsUnknown() {
				parametersMap["limit"] = parameters.Limit.ValueFloat64()
			}

			if !parameters.LimitReset.IsNull() && !parameters.LimitReset.IsUnknown() {
				parametersMap["limitReset"] = parameters.LimitReset.ValueString()
			}

			if !parameters.IncludeByokInLimit.IsNull() && !parameters.IncludeByokInLimit.IsUnknown() {
				parametersMap["includeByokInLimit"] = parameters.IncludeByokInLimit.ValueBool()
			}

			return parametersMap, diags
		},

		ReadParametersFromApi: func(ctx context.Context, secretRotation infisical.SecretRotation) (types.Object, diag.Diagnostics) {
			var diags diag.Diagnostics
			parameters := make(map[string]attr.Value)

			nameVal, ok := secretRotation.Parameters["name"].(string)
			if !ok {
				diags.AddError("API Reading Error", "Expected 'name' (string) but got wrong type or missing")
				return types.ObjectNull(secretRotationOpenRouterApiKeyParametersAttrTypes), diags
			}
			parameters["name"] = types.StringValue(nameVal)

			optionalStrings := map[string]string{
				"workspaceId": "workspace_id",
				"limitReset":  "limit_reset",
			}
			for apiKey, tfKey := range optionalStrings {
				raw, exists := secretRotation.Parameters[apiKey]
				if !exists || raw == nil {
					parameters[tfKey] = types.StringNull()
					continue
				}
				val, ok := raw.(string)
				if !ok {
					diags.AddError("API Reading Error", fmt.Sprintf("Expected '%s' (string) but got wrong type", apiKey))
					return types.ObjectNull(secretRotationOpenRouterApiKeyParametersAttrTypes), diags
				}
				parameters[tfKey] = types.StringValue(val)
			}

			parameters["limit"] = types.Float64Null()
			if raw, exists := secretRotation.Parameters["limit"]; exists && raw != nil {
				val, ok := raw.(float64)
				if !ok {
					diags.AddError("API Reading Error", "Expected 'limit' (number) but got wrong type")
					return types.ObjectNull(secretRotationOpenRouterApiKeyParametersAttrTypes), diags
				}
				parameters["limit"] = types.Float64Value(val)
			}

			parameters["include_byok_in_limit"] = types.BoolNull()
			if raw, exists := secretRotation.Parameters["includeByokInLimit"]; exists && raw != nil {
				val, ok := raw.(bool)
				if !ok {
					diags.AddError("API Reading Error", "Expected 'includeByokInLimit' (boolean) but got wrong type")
					return types.ObjectNull(secretRotationOpenRouterApiKeyParametersAttrTypes), diags
				}
				parameters["include_byok_in_limit"] = types.BoolValue(val)
			}

			obj, objDiags := types.ObjectValue(secretRotationOpenRouterApiKeyParametersAttrTypes, parameters)
			diags.Append(objDiags...)
			if diags.HasError() {
				return types.ObjectNull(secretRotationOpenRouterApiKeyParametersAttrTypes), diags
			}

			return obj, diags
		},

		ReadSecretsMappingFromPlan: func(ctx context.Context, plan SecretRotationBaseResourceModel) (map[string]interface{}, diag.Diagnostics) {
			secretsMappingMap := make(map[string]interface{})
			var secretsMapping SecretRotationOpenRouterApiKeySecretsMappingModel

			diags := plan.SecretsMapping.As(ctx, &secretsMapping, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, diags
			}

			secretsMappingMap["apiKey"] = secretsMapping.ApiKey.ValueString()

			return secretsMappingMap, diags
		},

		ReadSecretsMappingFromApi: func(ctx context.Context, secretRotation infisical.SecretRotation) (types.Object, diag.Diagnostics) {
			var diags diag.Diagnostics
			secretsMapping := make(map[string]attr.Value)

			apiKeyVal, ok := secretRotation.SecretsMapping["apiKey"].(string)
			if !ok {
				diags.AddError("API Reading Error", "Expected 'apiKey' (string) but got wrong type or missing")
				return types.ObjectNull(secretRotationOpenRouterApiKeySecretsMappingAttrTypes), diags
			}
			secretsMapping["api_key"] = types.StringValue(apiKeyVal)

			obj, objDiags := types.ObjectValue(secretRotationOpenRouterApiKeySecretsMappingAttrTypes, secretsMapping)
			diags.Append(objDiags...)
			if diags.HasError() {
				return types.ObjectNull(secretRotationOpenRouterApiKeySecretsMappingAttrTypes), diags
			}

			return obj, diags
		},
	}
}
