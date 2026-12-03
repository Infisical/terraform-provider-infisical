package resource

import (
	"context"
	infisical "terraform-provider-infisical/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type AppConnectionOpenRouterCredentialsModel struct {
	ApiKey types.String `tfsdk:"api_key"`
}

const AppConnectionOpenRouterAuthMethodApiKey = "api-key"

func NewAppConnectionOpenRouterResource() resource.Resource {
	return &AppConnectionBaseResource{
		App:               infisical.AppConnectionAppOpenRouter,
		AppConnectionName: "OpenRouter",
		ResourceTypeName:  "_app_connection_open_router",
		DocsURL:           "https://infisical.com/docs/integrations/app-connections/openrouter",
		// The OpenRouter connection routes first shipped in Infisical v0.158.0.
		MinimumInfisicalVersion: "v0.158.0",
		AllowedMethods:          []string{AppConnectionOpenRouterAuthMethodApiKey},
		CredentialsAttributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Required:    true,
				Description: "The OpenRouter management key that Infisical uses to create and delete API keys.",
				Sensitive:   true,
			},
		},
		ReadCredentialsForCreateFromPlan: func(ctx context.Context, plan AppConnectionBaseResourceModel) (map[string]any, diag.Diagnostics) {
			credentialsConfig := make(map[string]any)

			var credentials AppConnectionOpenRouterCredentialsModel
			diags := plan.Credentials.As(ctx, &credentials, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, diags
			}

			if plan.Method.ValueString() != AppConnectionOpenRouterAuthMethodApiKey {
				diags.AddError(
					"Unable to create OpenRouter app connection",
					"Invalid method. Only api-key method is supported",
				)
				return nil, diags
			}

			credentialsConfig["apiKey"] = credentials.ApiKey.ValueString()

			return credentialsConfig, diags
		},
		ReadCredentialsForUpdateFromPlan: func(ctx context.Context, plan AppConnectionBaseResourceModel, state AppConnectionBaseResourceModel) (map[string]any, diag.Diagnostics) {
			credentialsConfig := make(map[string]any)

			var credentialsFromPlan AppConnectionOpenRouterCredentialsModel
			diags := plan.Credentials.As(ctx, &credentialsFromPlan, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, diags
			}

			var credentialsFromState AppConnectionOpenRouterCredentialsModel
			diags = state.Credentials.As(ctx, &credentialsFromState, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, diags
			}

			if plan.Method.ValueString() != AppConnectionOpenRouterAuthMethodApiKey {
				diags.AddError(
					"Unable to update OpenRouter app connection",
					"Invalid method. Only api-key method is supported",
				)
				return nil, diags
			}

			apiKey := credentialsFromPlan.ApiKey
			if credentialsFromPlan.ApiKey.IsUnknown() {
				apiKey = credentialsFromState.ApiKey
			}
			if !apiKey.IsNull() {
				credentialsConfig["apiKey"] = apiKey.ValueString()
			}

			return credentialsConfig, diags
		},
		OverwriteCredentialsFields: func(state *AppConnectionBaseResourceModel) diag.Diagnostics {
			credentialsConfig := map[string]attr.Value{
				"api_key": types.StringNull(),
			}

			var diags diag.Diagnostics
			state.Credentials, diags = types.ObjectValue(map[string]attr.Type{
				"api_key": types.StringType,
			}, credentialsConfig)

			return diags
		},
	}
}
