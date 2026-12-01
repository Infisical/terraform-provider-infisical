package resource

import (
	"context"
	"fmt"
	infisical "terraform-provider-infisical/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ ephemeral.EphemeralResourceWithConfigure = &ephemeralSecretsResource{}
)

func NewEphemeralSecretsResource() ephemeral.EphemeralResourceWithConfigure {
	return &ephemeralSecretsResource{}
}

type ephemeralSecretsResource struct {
	client *infisical.Client
}

type ephemeralSecretsResourceModel struct {
	FolderPath      types.String                                   `tfsdk:"folder_path"`
	EnvSlug         types.String                                   `tfsdk:"env_slug"`
	WorkspaceId     types.String                                   `tfsdk:"workspace_id"`
	IncludeImports  types.Bool                                     `tfsdk:"include_imports"`
	ViewSecretValue types.Bool                                     `tfsdk:"view_secret_value"`
	Secrets         map[string]ephemeralSecretsResourceSecretModel `tfsdk:"secrets"`
}

type ephemeralSecretsResourceSecretModel struct {
	Value    types.String `tfsdk:"value"`
	Metadata types.Map    `tfsdk:"metadata"`
	Version  types.Int64  `tfsdk:"version"`
}

func (r *ephemeralSecretsResource) Metadata(_ context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_secrets"
}

func (r *ephemeralSecretsResource) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Read all shared secrets in a folder from Infisical without storing them in state. Secrets in sub-folders and personal secrets are not included.",
		Attributes: map[string]schema.Attribute{
			"folder_path": schema.StringAttribute{
				Description: "The path to the folder to read secrets from",
				Required:    true,
			},
			"env_slug": schema.StringAttribute{
				Description: "The environment slug of the secrets to fetch",
				Required:    true,
			},
			"workspace_id": schema.StringAttribute{
				Description: "The Infisical project ID",
				Required:    true,
			},
			"include_imports": schema.BoolAttribute{
				Description: "Whether to include secrets imported into the folder. When a key exists both in the folder and in an import, the folder's secret wins. Between imports, the import placed lower in the folder's import list wins. Defaults to `true`.",
				Optional:    true,
				Computed:    true,
			},
			"view_secret_value": schema.BoolAttribute{
				Description: "Whether to return secret values. When `false`, every secret the machine identity can see is returned with a null `value`, which only needs permission to describe secrets. Defaults to `true`.",
				Optional:    true,
				Computed:    true,
			},
			"secrets": schema.MapNestedAttribute{
				Description: "The secrets in the folder, keyed by secret name. When `view_secret_value` is `true`, secrets whose value the machine identity is not allowed to read are left out.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"value": schema.StringAttribute{
							Description: "The value of the secret. Null when `view_secret_value` is `false`.",
							Computed:    true,
							Sensitive:   true,
						},
						"metadata": schema.MapAttribute{
							ElementType: types.StringType,
							Description: "Metadata associated with the secret as key-value pairs.",
							Computed:    true,
						},
						"version": schema.Int64Attribute{
							Description: "The version number of the secret",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (r *ephemeralSecretsResource) Configure(_ context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*infisical.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Ephemeral Resource Configure Type",
			fmt.Sprintf("Expected *infisical.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *ephemeralSecretsResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError(
			"Client not configured",
			"The provider client is nil. Please report this issue to the Infisical provider developers.",
		)
		return
	}

	var config ephemeralSecretsResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Error Reading Infisical secrets",
			"Unknown authentication strategy",
		)
		return
	}

	includeImports := config.IncludeImports.IsNull() || config.IncludeImports.ValueBool()
	viewSecretValue := config.ViewSecretValue.IsNull() || config.ViewSecretValue.ValueBool()

	res, err := r.client.ListSecretsV4(infisical.ListSecretsV4Request{
		ProjectID:       config.WorkspaceId.ValueString(),
		Environment:     config.EnvSlug.ValueString(),
		SecretPath:      config.FolderPath.ValueString(),
		IncludeImports:  includeImports,
		ViewSecretValue: viewSecretValue,
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Infisical secrets",
			"Could not read Infisical secrets in folder "+config.FolderPath.ValueString()+": "+err.Error(),
		)
		return
	}

	// Layers go from lowest to highest precedence: imports in list order, then the folder itself. This
	// matches how the API resolves a single secret with includeImports.
	layers := make([][]infisical.SecretV4, 0, len(res.Imports)+1)
	for _, secretImport := range res.Imports {
		layers = append(layers, secretImport.Secrets)
	}
	layers = append(layers, res.Secrets)

	secrets := make(map[string]ephemeralSecretsResourceSecretModel)
	for _, layer := range layers {
		for _, secret := range layer {
			if secret.Type != "shared" {
				continue
			}
			// When values were requested, a hidden one means the identity cannot read it. It still
			// shadows the same key from lower layers, so it is never replaced by an imported value.
			if viewSecretValue && secret.SecretValueHidden {
				delete(secrets, secret.SecretKey)
				continue
			}

			value := types.StringNull()
			if viewSecretValue {
				value = types.StringValue(secret.SecretValue)
			}

			metadata, diags := secretMetadataToMap(ctx, secret.SecretMetadata)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}

			secrets[secret.SecretKey] = ephemeralSecretsResourceSecretModel{
				Value:    value,
				Metadata: metadata,
				Version:  types.Int64Value(int64(secret.Version)),
			}
		}
	}

	resp.Diagnostics.Append(resp.Result.Set(ctx, ephemeralSecretsResourceModel{
		FolderPath:      config.FolderPath,
		EnvSlug:         config.EnvSlug,
		WorkspaceId:     config.WorkspaceId,
		IncludeImports:  types.BoolValue(includeImports),
		ViewSecretValue: types.BoolValue(viewSecretValue),
		Secrets:         secrets,
	})...)
}

func secretMetadataToMap(ctx context.Context, items []infisical.SecretMetadataItem) (types.Map, diag.Diagnostics) {
	if len(items) == 0 {
		return types.MapNull(types.StringType), nil
	}

	metadata := make(map[string]string, len(items))
	for _, item := range items {
		metadata[item.Key] = item.Value
	}
	return types.MapValueFrom(ctx, types.StringType, metadata)
}
