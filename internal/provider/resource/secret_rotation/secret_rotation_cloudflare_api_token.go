package resource

import (
	"context"
	"fmt"
	infisical "terraform-provider-infisical/internal/client"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const (
	cloudflareApiTokenPolicyScopeAccount  = "account"
	cloudflareApiTokenPolicyScopeAllZones = "all-zones"
	cloudflareApiTokenPolicyScopeZones    = "zones"

	// CLOUDFLARE_TOKEN_NAME_MAX_LENGTH in Infisical core: Cloudflare caps token names at 120 characters
	// and Infisical appends a timestamp suffix to each generated token.
	cloudflareApiTokenNameMaxLength = 100
)

type SecretRotationCloudflareApiTokenParametersModel struct {
	Name          types.String `tfsdk:"name"`
	Policies      types.List   `tfsdk:"policies"`
	AllowedIps    types.List   `tfsdk:"allowed_ips"`
	DisallowedIps types.List   `tfsdk:"disallowed_ips"`
}

type SecretRotationCloudflareApiTokenPolicyModel struct {
	Effect             types.String `tfsdk:"effect"`
	Scope              types.String `tfsdk:"scope"`
	ZoneIds            types.List   `tfsdk:"zone_ids"`
	PermissionGroupIds types.List   `tfsdk:"permission_group_ids"`
}

type SecretRotationCloudflareApiTokenSecretsMappingModel struct {
	TokenID  types.String `tfsdk:"token_id"`
	ApiToken types.String `tfsdk:"api_token"`
}

var cloudflareApiTokenPolicyAttrTypes = map[string]attr.Type{
	"effect":               types.StringType,
	"scope":                types.StringType,
	"zone_ids":             types.ListType{ElemType: types.StringType},
	"permission_group_ids": types.ListType{ElemType: types.StringType},
}

var cloudflareApiTokenParametersAttrTypes = map[string]attr.Type{
	"name":           types.StringType,
	"policies":       types.ListType{ElemType: types.ObjectType{AttrTypes: cloudflareApiTokenPolicyAttrTypes}},
	"allowed_ips":    types.ListType{ElemType: types.StringType},
	"disallowed_ips": types.ListType{ElemType: types.StringType},
}

func NewSecretRotationCloudflareApiTokenResource() resource.Resource {
	return &SecretRotationBaseResource{
		Provider:           infisical.SecretRotationProviderCloudflareApiToken,
		SecretRotationName: "Cloudflare API Token",
		ResourceTypeName:   "_secret_rotation_cloudflare_api_token",
		AppConnection:      infisical.AppConnectionAppCloudflare,
		ParametersAttributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:    true,
				Description: fmt.Sprintf("The name for the generated Cloudflare API token. Infisical appends a timestamp so each rotated token is distinct. At most %d characters.", cloudflareApiTokenNameMaxLength),
				Validators:  []validator.String{stringvalidator.LengthBetween(1, cloudflareApiTokenNameMaxLength)},
			},
			"policies": schema.ListNestedAttribute{
				Required:    true,
				Description: "The access policies to attach to the generated Cloudflare API token. Each policy scopes a set of permission groups to the entire account, to all zones in the account, or to a specific set of zones.",
				Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
				NestedObject: schema.NestedAttributeObject{
					Validators: []validator.Object{cloudflareApiTokenPolicyZonesValidator{}},
					Attributes: map[string]schema.Attribute{
						"effect": schema.StringAttribute{
							Required:    true,
							Description: "Whether the policy grants or denies the permission groups. Supported values: `allow`, `deny`.",
							Validators:  []validator.String{stringvalidator.OneOf("allow", "deny")},
						},
						"scope": schema.StringAttribute{
							Required:    true,
							Description: "The resources the policy applies to. Supported values: `account` (the entire account of the connection), `all-zones` (every zone in the account), `zones` (the zones in `zone_ids`).",
							Validators: []validator.String{stringvalidator.OneOf(
								cloudflareApiTokenPolicyScopeAccount,
								cloudflareApiTokenPolicyScopeAllZones,
								cloudflareApiTokenPolicyScopeZones,
							)},
						},
						"zone_ids": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "The IDs of the Cloudflare zones the policy applies to. Required when `scope` is `zones`, and not allowed for the other scopes.",
							Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
						},
						"permission_group_ids": schema.ListAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "The IDs of the Cloudflare permission groups the policy grants or denies.",
							Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
						},
					},
				},
			},
			"allowed_ips": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The IP addresses or CIDR blocks the generated Cloudflare API token is restricted to. When omitted, the token can be used from any IP address.",
				Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
			},
			"disallowed_ips": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The IP addresses or CIDR blocks the generated Cloudflare API token is denied from.",
				Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
			},
		},
		SecretsMappingAttributes: map[string]schema.Attribute{
			"token_id": schema.StringAttribute{
				Required:    true,
				Description: "The name of the secret that the rotated Cloudflare API token ID will be mapped to.",
			},
			"api_token": schema.StringAttribute{
				Required:    true,
				Description: "The name of the secret that the rotated Cloudflare API token value will be mapped to.",
			},
		},

		ReadParametersFromPlan: func(ctx context.Context, plan SecretRotationBaseResourceModel) (map[string]interface{}, diag.Diagnostics) {
			parametersMap := make(map[string]interface{})
			var parameters SecretRotationCloudflareApiTokenParametersModel

			diags := plan.Parameters.As(ctx, &parameters, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, diags
			}

			parametersMap["name"] = parameters.Name.ValueString()

			var policies []SecretRotationCloudflareApiTokenPolicyModel
			diags.Append(parameters.Policies.ElementsAs(ctx, &policies, false)...)
			if diags.HasError() {
				return nil, diags
			}

			apiPolicies := make([]map[string]interface{}, 0, len(policies))
			for _, policy := range policies {
				apiPolicy := map[string]interface{}{
					"effect": policy.Effect.ValueString(),
					"scope":  policy.Scope.ValueString(),
				}

				permissionGroupIds, listDiags := cloudflareStringListFromPlan(ctx, policy.PermissionGroupIds)
				diags.Append(listDiags...)
				if diags.HasError() {
					return nil, diags
				}
				apiPolicy["permissionGroupIds"] = permissionGroupIds

				if !policy.ZoneIds.IsNull() && !policy.ZoneIds.IsUnknown() {
					zoneIds, listDiags := cloudflareStringListFromPlan(ctx, policy.ZoneIds)
					diags.Append(listDiags...)
					if diags.HasError() {
						return nil, diags
					}
					apiPolicy["zoneIds"] = zoneIds
				}

				apiPolicies = append(apiPolicies, apiPolicy)
			}
			parametersMap["policies"] = apiPolicies

			for tfKey, list := range map[string]types.List{"allowedIps": parameters.AllowedIps, "disallowedIps": parameters.DisallowedIps} {
				if list.IsNull() || list.IsUnknown() {
					continue
				}
				values, listDiags := cloudflareStringListFromPlan(ctx, list)
				diags.Append(listDiags...)
				if diags.HasError() {
					return nil, diags
				}
				parametersMap[tfKey] = values
			}

			return parametersMap, diags
		},

		ReadParametersFromApi: func(ctx context.Context, secretRotation infisical.SecretRotation) (types.Object, diag.Diagnostics) {
			var diags diag.Diagnostics
			parameters := make(map[string]attr.Value)
			policyType := types.ObjectType{AttrTypes: cloudflareApiTokenPolicyAttrTypes}

			nameVal, ok := secretRotation.Parameters["name"].(string)
			if !ok {
				diags.AddError("API Reading Error", "Expected 'name' (string) but got wrong type or missing")
				return types.ObjectNull(cloudflareApiTokenParametersAttrTypes), diags
			}
			parameters["name"] = types.StringValue(nameVal)

			rawPolicies, ok := secretRotation.Parameters["policies"].([]interface{})
			if !ok {
				diags.AddError("API Reading Error", "Expected 'policies' (array) but got wrong type or missing")
				return types.ObjectNull(cloudflareApiTokenParametersAttrTypes), diags
			}

			policyValues := make([]attr.Value, 0, len(rawPolicies))
			for i, rawPolicy := range rawPolicies {
				policy, ok := rawPolicy.(map[string]interface{})
				if !ok {
					diags.AddError("API Reading Error", fmt.Sprintf("Expected 'policies[%d]' (object) but got wrong type", i))
					return types.ObjectNull(cloudflareApiTokenParametersAttrTypes), diags
				}

				effect, ok := policy["effect"].(string)
				if !ok {
					diags.AddError("API Reading Error", fmt.Sprintf("Expected 'policies[%d].effect' (string) but got wrong type or missing", i))
					return types.ObjectNull(cloudflareApiTokenParametersAttrTypes), diags
				}

				scope, ok := policy["scope"].(string)
				if !ok {
					diags.AddError("API Reading Error", fmt.Sprintf("Expected 'policies[%d].scope' (string) but got wrong type or missing", i))
					return types.ObjectNull(cloudflareApiTokenParametersAttrTypes), diags
				}

				permissionGroupIds, listDiags := cloudflareStringListFromApi(policy["permissionGroupIds"], fmt.Sprintf("policies[%d].permissionGroupIds", i))
				diags.Append(listDiags...)
				if diags.HasError() {
					return types.ObjectNull(cloudflareApiTokenParametersAttrTypes), diags
				}

				zoneIds, listDiags := cloudflareStringListFromApi(policy["zoneIds"], fmt.Sprintf("policies[%d].zoneIds", i))
				diags.Append(listDiags...)
				if diags.HasError() {
					return types.ObjectNull(cloudflareApiTokenParametersAttrTypes), diags
				}

				policyValue, objDiags := types.ObjectValue(cloudflareApiTokenPolicyAttrTypes, map[string]attr.Value{
					"effect":               types.StringValue(effect),
					"scope":                types.StringValue(scope),
					"zone_ids":             zoneIds,
					"permission_group_ids": permissionGroupIds,
				})
				diags.Append(objDiags...)
				if diags.HasError() {
					return types.ObjectNull(cloudflareApiTokenParametersAttrTypes), diags
				}
				policyValues = append(policyValues, policyValue)
			}

			policiesList, listDiags := types.ListValue(policyType, policyValues)
			diags.Append(listDiags...)
			if diags.HasError() {
				return types.ObjectNull(cloudflareApiTokenParametersAttrTypes), diags
			}
			parameters["policies"] = policiesList

			for apiKey, tfKey := range map[string]string{"allowedIps": "allowed_ips", "disallowedIps": "disallowed_ips"} {
				list, listDiags := cloudflareStringListFromApi(secretRotation.Parameters[apiKey], apiKey)
				diags.Append(listDiags...)
				if diags.HasError() {
					return types.ObjectNull(cloudflareApiTokenParametersAttrTypes), diags
				}
				parameters[tfKey] = list
			}

			obj, objDiags := types.ObjectValue(cloudflareApiTokenParametersAttrTypes, parameters)
			diags.Append(objDiags...)
			if diags.HasError() {
				return types.ObjectNull(cloudflareApiTokenParametersAttrTypes), diags
			}

			return obj, diags
		},

		ReadSecretsMappingFromPlan: func(ctx context.Context, plan SecretRotationBaseResourceModel) (map[string]interface{}, diag.Diagnostics) {
			secretsMappingMap := make(map[string]interface{})
			var secretsMapping SecretRotationCloudflareApiTokenSecretsMappingModel

			diags := plan.SecretsMapping.As(ctx, &secretsMapping, basetypes.ObjectAsOptions{})
			if diags.HasError() {
				return nil, diags
			}

			secretsMappingMap["tokenId"] = secretsMapping.TokenID.ValueString()
			secretsMappingMap["apiToken"] = secretsMapping.ApiToken.ValueString()

			return secretsMappingMap, diags
		},

		ReadSecretsMappingFromApi: func(ctx context.Context, secretRotation infisical.SecretRotation) (types.Object, diag.Diagnostics) {
			var diags diag.Diagnostics
			secretsMapping := make(map[string]attr.Value)
			secretsMappingSchema := map[string]attr.Type{
				"token_id":  types.StringType,
				"api_token": types.StringType,
			}

			tokenIdVal, ok := secretRotation.SecretsMapping["tokenId"].(string)
			if !ok {
				diags.AddError("API Reading Error", "Expected 'tokenId' (string) but got wrong type or missing")
				return types.ObjectNull(secretsMappingSchema), diags
			}
			secretsMapping["token_id"] = types.StringValue(tokenIdVal)

			apiTokenVal, ok := secretRotation.SecretsMapping["apiToken"].(string)
			if !ok {
				diags.AddError("API Reading Error", "Expected 'apiToken' (string) but got wrong type or missing")
				return types.ObjectNull(secretsMappingSchema), diags
			}
			secretsMapping["api_token"] = types.StringValue(apiTokenVal)

			obj, objDiags := types.ObjectValue(secretsMappingSchema, secretsMapping)
			diags.Append(objDiags...)
			if diags.HasError() {
				return types.ObjectNull(secretsMappingSchema), diags
			}

			return obj, diags
		},
	}
}

func cloudflareStringListFromPlan(ctx context.Context, list types.List) ([]string, diag.Diagnostics) {
	values := make([]string, 0, len(list.Elements()))
	diags := list.ElementsAs(ctx, &values, false)
	return values, diags
}

// The API stores lists as sent, and the UI sends zoneIds as an empty array for account and all-zones
// policies. The schema rejects empty lists, so an empty array is read as null to keep imports of
// UI-created rotations free of diffs.
func cloudflareStringListFromApi(raw interface{}, apiKey string) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	if raw == nil {
		return types.ListNull(types.StringType), diags
	}

	items, ok := raw.([]interface{})
	if !ok {
		diags.AddError("API Reading Error", fmt.Sprintf("Expected '%s' (array) but got wrong type", apiKey))
		return types.ListNull(types.StringType), diags
	}
	if len(items) == 0 {
		return types.ListNull(types.StringType), diags
	}

	values := make([]attr.Value, 0, len(items))
	for _, item := range items {
		value, ok := item.(string)
		if !ok {
			diags.AddError("API Reading Error", fmt.Sprintf("Expected '%s' to contain only strings", apiKey))
			return types.ListNull(types.StringType), diags
		}
		values = append(values, types.StringValue(value))
	}

	list, listDiags := types.ListValue(types.StringType, values)
	diags.Append(listDiags...)
	return list, diags
}

// Mirrors the superRefine on CloudflareApiTokenPolicySchema in Infisical core, so the error shows at
// plan time instead of as a 400 on apply.
type cloudflareApiTokenPolicyZonesValidator struct{}

func (v cloudflareApiTokenPolicyZonesValidator) Description(_ context.Context) string {
	return "zone_ids must be set when scope is zones, and must not be set for other scopes"
}

func (v cloudflareApiTokenPolicyZonesValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v cloudflareApiTokenPolicyZonesValidator) ValidateObject(_ context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	attributes := req.ConfigValue.Attributes()
	scope, ok := attributes["scope"].(types.String)
	if !ok || scope.IsNull() || scope.IsUnknown() {
		return
	}
	zoneIds, ok := attributes["zone_ids"].(types.List)
	if !ok || zoneIds.IsUnknown() {
		return
	}

	if scope.ValueString() == cloudflareApiTokenPolicyScopeZones && zoneIds.IsNull() {
		resp.Diagnostics.AddAttributeError(
			req.Path.AtName("zone_ids"),
			"Missing zone_ids",
			"At least one zone is required when the policy scope is \"zones\".",
		)
	}

	if scope.ValueString() != cloudflareApiTokenPolicyScopeZones && !zoneIds.IsNull() {
		resp.Diagnostics.AddAttributeError(
			req.Path.AtName("zone_ids"),
			"Unexpected zone_ids",
			fmt.Sprintf("zone_ids can only be set when the policy scope is \"zones\", but the scope is %q.", scope.ValueString()),
		)
	}
}
