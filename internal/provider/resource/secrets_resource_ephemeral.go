package resource

import (
	"context"
	"fmt"
	"sort"
	"strings"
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
	SecretPath             types.String                                   `tfsdk:"secret_path"`
	Environment            types.String                                   `tfsdk:"environment"`
	ProjectID              types.String                                   `tfsdk:"project_id"`
	IncludeImports         types.Bool                                     `tfsdk:"include_imports"`
	ViewSecretValue        types.Bool                                     `tfsdk:"view_secret_value"`
	ExpandSecretReferences types.Bool                                     `tfsdk:"expand_secret_references"`
	Secrets                map[string]ephemeralSecretsResourceSecretModel `tfsdk:"secrets"`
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
			"secret_path": schema.StringAttribute{
				Description: "The path of the folder to read secrets from",
				Required:    true,
			},
			"environment": schema.StringAttribute{
				Description: "The slug of the environment to read secrets from",
				Required:    true,
			},
			"project_id": schema.StringAttribute{
				Description: "The ID of the Infisical project",
				Required:    true,
			},
			"include_imports": schema.BoolAttribute{
				Description: "Whether to include secrets imported into the folder. When a key exists both in the folder and in an import, the folder's secret wins. Between imports, the import placed lower in the folder's import list wins. When `view_secret_value` is also `true` and the machine identity can't read the value that wins for a key, the read fails. Defaults to `true`.",
				Optional:    true,
				Computed:    true,
			},
			"view_secret_value": schema.BoolAttribute{
				Description: "Whether to return secret values. When `false`, every secret the machine identity can see is returned with a null `value`, which only needs permission to describe secrets. Defaults to `true`.",
				Optional:    true,
				Computed:    true,
			},
			"expand_secret_references": schema.BoolAttribute{
				Description: "Whether to replace secret references such as `${DB_HOST}` with the values they point to. When `true` and a secret in the folder references a secret the machine identity can't read, the whole read fails. Set it to `false` to get values with references as written. Defaults to `true`.",
				Optional:    true,
				Computed:    true,
			},
			"secrets": schema.MapNestedAttribute{
				Description: "The secrets in the folder, keyed by secret name. When `view_secret_value` is `true` and the machine identity can't read the value of a secret in the folder, the whole read fails.",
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
							Description: "Metadata associated with the secret as key-value pairs. Encrypted metadata values are returned decrypted.",
							Computed:    true,
							Sensitive:   true,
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
	expandSecretReferences := config.ExpandSecretReferences.IsNull() || config.ExpandSecretReferences.ValueBool()

	request := infisical.ListSecretsV4Request{
		ProjectID:              config.ProjectID.ValueString(),
		Environment:            config.Environment.ValueString(),
		SecretPath:             config.SecretPath.ValueString(),
		IncludeImports:         includeImports,
		ViewSecretValue:        viewSecretValue,
		ExpandSecretReferences: expandSecretReferences,
	}
	res, err := r.client.ListSecretsV4(request)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Infisical secrets",
			"Could not read Infisical secrets in folder "+config.SecretPath.ValueString()+": "+err.Error(),
		)
		return
	}

	// When values are requested, the API drops imported secrets whose value the identity can't read, so a
	// lower import's value would take their place. Listing without values shows which layer Infisical
	// resolves each key to, and any key whose winner was dropped fails the read instead.
	if viewSecretValue && len(res.Imports) > 0 {
		request.ViewSecretValue = false
		described, err := r.client.ListSecretsV4(request)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Reading Infisical secrets",
				"Could not read Infisical secrets in folder "+config.SecretPath.ValueString()+": "+err.Error(),
			)
			return
		}

		readable := winningSecrets(res)
		var unreadable []string
		for key, owner := range winningSecrets(described) {
			if readable[key].layer != owner.layer {
				unreadable = append(unreadable, key)
			}
		}
		if len(unreadable) > 0 {
			sort.Strings(unreadable)
			resp.Diagnostics.AddError(
				"Error Reading Infisical secrets",
				"The machine identity can't read the value of these imported secrets: "+strings.Join(unreadable, ", ")+
					". Grant it permission to read their values, or set include_imports to false.",
			)
			return
		}
	}

	secrets := make(map[string]ephemeralSecretsResourceSecretModel)
	for key, winner := range winningSecrets(res) {
		value := types.StringNull()
		if viewSecretValue {
			value = types.StringValue(winner.secret.SecretValue)
		}

		metadata, diags := secretMetadataToMap(ctx, winner.secret.SecretMetadata)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		secrets[key] = ephemeralSecretsResourceSecretModel{
			Value:    value,
			Metadata: metadata,
			Version:  types.Int64Value(int64(winner.secret.Version)),
		}
	}

	resp.Diagnostics.Append(resp.Result.Set(ctx, ephemeralSecretsResourceModel{
		SecretPath:             config.SecretPath,
		Environment:            config.Environment,
		ProjectID:              config.ProjectID,
		IncludeImports:         types.BoolValue(includeImports),
		ViewSecretValue:        types.BoolValue(viewSecretValue),
		ExpandSecretReferences: types.BoolValue(expandSecretReferences),
		Secrets:                secrets,
	})...)
}

type winningSecret struct {
	layer  string
	secret infisical.SecretV4
}

// winningSecrets resolves each shared key to the secret Infisical uses for it: imports in list order with
// later imports winning, then the folder itself, the same order the API uses for a single secret.
func winningSecrets(res infisical.ListSecretsV4Response) map[string]winningSecret {
	winners := make(map[string]winningSecret)
	add := func(layer string, secrets []infisical.SecretV4) {
		for _, secret := range secrets {
			if secret.Type == "shared" {
				winners[secret.SecretKey] = winningSecret{layer: layer, secret: secret}
			}
		}
	}
	for _, secretImport := range res.Imports {
		add("import "+secretImport.Environment+":"+secretImport.SecretPath, secretImport.Secrets)
	}
	add("folder", res.Secrets)
	return winners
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
