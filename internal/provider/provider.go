package provider

import (
	"context"
	"fmt"
	"os"
	"strings"

	infisical "terraform-provider-infisical/internal/client"
	infisicalDatasource "terraform-provider-infisical/internal/provider/datasource"
	infisicalResource "terraform-provider-infisical/internal/provider/resource"
	alertResource "terraform-provider-infisical/internal/provider/resource/alert"
	appConnectionResource "terraform-provider-infisical/internal/provider/resource/app_connection"
	certificateSyncResource "terraform-provider-infisical/internal/provider/resource/certificate_sync"
	dynamicSecretResource "terraform-provider-infisical/internal/provider/resource/dynamic_secret"
	externalKmsResource "terraform-provider-infisical/internal/provider/resource/external_kms"
	pamResource "terraform-provider-infisical/internal/provider/resource/pam"
	secretRotationResource "terraform-provider-infisical/internal/provider/resource/secret_rotation"
	secretSyncResource "terraform-provider-infisical/internal/provider/resource/secret_sync"
	secretValidationRuleResource "terraform-provider-infisical/internal/provider/resource/secret_validation_rule"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ provider.Provider = &infisicalProvider{}
)

// New is a helper function to simplify provider server and testing implementation.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &infisicalProvider{
			version: version,
		}
	}
}

// infisicalProvider is the provider implementation.
type infisicalProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// infisicalProviderModel maps provider schema data to a Go type.
type infisicalProviderModel struct {
	Host         types.String `tfsdk:"host"`
	ServiceToken types.String `tfsdk:"service_token"`

	ClientId     types.String `tfsdk:"client_id"`
	ClientSecret types.String `tfsdk:"client_secret"`

	Auth *authModel `tfsdk:"auth"`
}

// authMethodToStrategy maps user-facing auth_method values to their auth strategy.
var authMethodToStrategy = map[string]infisical.AuthStrategyType{
	"token":      infisical.AuthStrategy.TOKEN_MACHINE_IDENTITY,
	"universal":  infisical.AuthStrategy.UNIVERSAL_MACHINE_IDENTITY,
	"oidc":       infisical.AuthStrategy.OIDC_MACHINE_IDENTITY,
	"kubernetes": infisical.AuthStrategy.KUBERNETES_MACHINE_IDENTITY,
	"aws_iam":    infisical.AuthStrategy.AWS_IAM_MACHINE_IDENTITY,
}

type authModel struct {
	OrganizationSlug types.String         `tfsdk:"organization_slug"`
	Oidc             *oidcAuthModel       `tfsdk:"oidc"`
	Token            types.String         `tfsdk:"token"`
	Universal        *universalAuthModel  `tfsdk:"universal"`
	Kubernetes       *kubernetesAuthModel `tfsdk:"kubernetes"`
	AWS              *awsIamAuthModel     `tfsdk:"aws_iam"`
}

type oidcAuthModel struct {
	IdentityId   types.String `tfsdk:"identity_id"`
	TokenEnvName types.String `tfsdk:"token_environment_variable_name"`
	Jwt          types.String `tfsdk:"jwt"`
}

type universalAuthModel struct {
	ClientId     types.String `tfsdk:"client_id"`
	ClientSecret types.String `tfsdk:"client_secret"`
}

type awsIamAuthModel struct {
	IdentityId types.String `tfsdk:"identity_id"`
}

type kubernetesAuthModel struct {
	IdentityId types.String `tfsdk:"identity_id"`
	TokenPath  types.String `tfsdk:"service_account_token_path"`
	Token      types.String `tfsdk:"service_account_token"`
}

// Metadata returns the provider type name.
func (p *infisicalProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "infisical"
	resp.Version = p.version
}

// Schema defines the provider-level schema for configuration data.
func (p *infisicalProvider) Schema(ctx context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This provider allows you to interact with Infisical",
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				Optional:    true,
				Description: "Used to point the client to fetch secrets from your self hosted instance of Infisical. If not host is provided, https://app.infisical.com is the default host. This attribute can also be set using the `INFISICAL_HOST` environment variable",
			},
			"service_token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: " (DEPRECATED, Use machine identity auth), Used to fetch/modify secrets for a given project",
			},
			"client_id": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "(DEPRECATED, Use the `auth` attribute), Machine identity client ID. Used to fetch/modify secrets for a given project.",
			},
			"client_secret": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "(DEPRECATED, use `auth` attribute), Machine identity client secret. Used to fetch/modify secrets for a given project",
			},
			"auth": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "The configuration values for authentication",
				Attributes: map[string]schema.Attribute{
					"organization_slug": schema.StringAttribute{
						Optional:    true,
						Description: "When set, this will scope the login session to the specified organization the machine identity has access to. If left empty, the session defaults to the organization where the machine identity was created in.",
					},
					"token": schema.StringAttribute{
						Optional:    true,
						Sensitive:   true,
						Description: "The authentication token for Machine Identity Token Auth. This attribute can also be set using the `INFISICAL_TOKEN` environment variable",
					},
					"universal": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "The configuration values for Universal Auth",
						Attributes: map[string]schema.Attribute{
							"client_id": schema.StringAttribute{
								Optional:    true,
								Sensitive:   true,
								Description: "Machine identity client ID. This attribute can also be set using the `INFISICAL_UNIVERSAL_AUTH_CLIENT_ID` environment variable",
							},
							"client_secret": schema.StringAttribute{
								Optional:    true,
								Sensitive:   true,
								Description: "Machine identity client secret. This attribute can also be set using the `INFISICAL_UNIVERSAL_AUTH_CLIENT_SECRET` environment variable",
							},
						},
					},
					"oidc": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "The configuration values for OIDC Auth",
						Attributes: map[string]schema.Attribute{
							"identity_id": schema.StringAttribute{
								Optional:    true,
								Sensitive:   true,
								Description: "Machine identity ID. This attribute can also be set using the `INFISICAL_MACHINE_IDENTITY_ID` environment variable",
							},
							"token_environment_variable_name": schema.StringAttribute{
								Optional:    true,
								Sensitive:   false,
								Description: "The environment variable name for the OIDC JWT token. This attribute can also be set using the `INFISICAL_OIDC_AUTH_TOKEN_KEY_NAME` environment variable. Default is `INFISICAL_AUTH_JWT`.",
							},
							"jwt": schema.StringAttribute{
								Optional:    true,
								Sensitive:   true,
								Description: "The OIDC JWT to log in with. Use this attribute when the JWT comes from a Terraform value, such as a variable or a data source. In most cases, use `token_environment_variable_name` instead. If you do not set `jwt`, the provider reads the JWT from the environment variable that `token_environment_variable_name` names, or from `INFISICAL_AUTH_JWT` by default. Conflicts with `token_environment_variable_name`.",
								Validators: []validator.String{
									stringvalidator.ConflictsWith(path.MatchRelative().AtParent().AtName("token_environment_variable_name")),
								},
							},
						},
					},
					"kubernetes": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "The configuration values for Kubernetes Auth",
						Attributes: map[string]schema.Attribute{
							"identity_id": schema.StringAttribute{
								Optional:    true,
								Sensitive:   true,
								Description: "Machine identity ID. This attribute can also be set using the `INFISICAL_MACHINE_IDENTITY_ID` environment variable",
							},
							"service_account_token_path": schema.StringAttribute{
								Optional:    true,
								Sensitive:   false,
								Description: "The path to the service account token. This attribute can also be set using the `INFISICAL_KUBERNETES_SERVICE_ACCOUNT_TOKEN_PATH` environment variable. Default is `/var/run/secrets/kubernetes.io/serviceaccount/token`.",
							},
							"service_account_token": schema.StringAttribute{
								Optional:    true,
								Sensitive:   true,
								Description: "The service account token. This attribute can also be set using the `INFISICAL_KUBERNETES_SERVICE_ACCOUNT_TOKEN` environment variable",
							},
						},
					},
					"aws_iam": schema.SingleNestedAttribute{
						Optional:    true,
						Description: "The configuration values for AWS IAM Auth",
						Attributes: map[string]schema.Attribute{
							"identity_id": schema.StringAttribute{
								Optional:    true,
								Sensitive:   true,
								Description: "Machine identity ID. This attribute can also be set using the `INFISICAL_MACHINE_IDENTITY_ID` environment variable",
							},
						},
					},
				},
			},
		},
	}
}

func (p *infisicalProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Retrieve provider data from configuration

	var config infisicalProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	if config.ServiceToken.IsUnknown() {
		resp.Diagnostics.AddError("No authentication credentials provided", "You must define service_token field of the provider")
	}

	host := os.Getenv(infisical.INFISICAL_HOST_NAME)

	// Service Token
	serviceToken := os.Getenv(infisical.INFISICAL_SERVICE_TOKEN_NAME)

	// Machine Identity
	clientId := os.Getenv(infisical.INFISICAL_UNIVERSAL_AUTH_CLIENT_ID_NAME)
	clientSecret := os.Getenv(infisical.INFISICAL_UNIVERSAL_AUTH_CLIENT_SECRET_NAME)
	identityId := os.Getenv(infisical.INFISICAL_MACHINE_IDENTITY_ID_NAME)
	oidcTokenEnvName := os.Getenv(infisical.INFISICAL_OIDC_AUTH_TOKEN_NAME)
	token := os.Getenv(infisical.INFISICAL_TOKEN_NAME)
	serviceAccountToken := os.Getenv(infisical.INFISICAL_KUBERNETES_SERVICE_ACCOUNT_TOKEN_NAME)
	serviceAccountTokenPath := os.Getenv(infisical.INFISICAL_KUBERNETES_SERVICE_ACCOUNT_TOKEN_PATH_NAME)
	organizationSlug := os.Getenv(infisical.INFISICAL_AUTH_ORGANIZATION_SLUG_ENV_NAME)
	authMethodName := os.Getenv(infisical.INFISICAL_AUTH_METHOD_NAME)

	oidcJwt := ""

	if !config.Host.IsNull() {
		host = config.Host.ValueString()
	}

	if !config.ServiceToken.IsNull() {
		serviceToken = config.ServiceToken.ValueString()
	}

	if !config.ClientId.IsNull() {
		clientId = config.ClientId.ValueString()
	}

	if !config.ClientSecret.IsNull() {
		clientSecret = config.ClientSecret.ValueString()
	}

	// set default to cloud infisical if host is empty
	if host == "" {
		host = "https://app.infisical.com"
	}

	if resp.Diagnostics.HasError() {
		return
	}

	var authStrategy infisical.AuthStrategyType = ""

	if config.Auth != nil {
		if !config.Auth.OrganizationSlug.IsNull() {
			organizationSlug = config.Auth.OrganizationSlug.ValueString()
		}

		if config.Auth.Oidc != nil {
			authStrategy = infisical.AuthStrategy.OIDC_MACHINE_IDENTITY
			if !config.Auth.Oidc.IdentityId.IsNull() {
				identityId = config.Auth.Oidc.IdentityId.ValueString()
			}

			// An unknown value reads as "" and would make the client fall back to the
			// environment variable, which gives a misleading "not present" error.
			if config.Auth.Oidc.Jwt.IsUnknown() {
				resp.Diagnostics.AddAttributeError(
					path.Root("auth").AtName("oidc").AtName("jwt"),
					"Unknown OIDC JWT",
					"The provider cannot log in to Infisical because the value of `jwt` is not known yet. "+
						"Set `jwt` to a value that Terraform knows during plan, or use `token_environment_variable_name`.",
				)
				return
			}

			if !config.Auth.Oidc.TokenEnvName.IsNull() {
				oidcTokenEnvName = config.Auth.Oidc.TokenEnvName.ValueString()
			}
			if !config.Auth.Oidc.Jwt.IsNull() {
				oidcJwt = config.Auth.Oidc.Jwt.ValueString()
			}
		} else if config.Auth.Universal != nil {
			authStrategy = infisical.AuthStrategy.UNIVERSAL_MACHINE_IDENTITY
			if !config.Auth.Universal.ClientId.IsNull() {
				clientId = config.Auth.Universal.ClientId.ValueString()
			}
			if !config.Auth.Universal.ClientSecret.IsNull() {
				clientSecret = config.Auth.Universal.ClientSecret.ValueString()
			}
		} else if config.Auth.Kubernetes != nil {
			authStrategy = infisical.AuthStrategy.KUBERNETES_MACHINE_IDENTITY
			if !config.Auth.Kubernetes.IdentityId.IsNull() {
				identityId = config.Auth.Kubernetes.IdentityId.ValueString()
			}

			if !config.Auth.Kubernetes.TokenPath.IsNull() {
				serviceAccountTokenPath = config.Auth.Kubernetes.TokenPath.ValueString()
			}

			if !config.Auth.Kubernetes.Token.IsNull() {
				serviceAccountToken = config.Auth.Kubernetes.Token.ValueString()
			}
		} else if config.Auth.AWS != nil {
			authStrategy = infisical.AuthStrategy.AWS_IAM_MACHINE_IDENTITY
			if !config.Auth.AWS.IdentityId.IsNull() {
				identityId = config.Auth.AWS.IdentityId.ValueString()
			}
		} else if config.Auth.Token.ValueString() != "" {
			authStrategy = infisical.AuthStrategy.TOKEN_MACHINE_IDENTITY
			token = config.Auth.Token.ValueString()
		}
	}

	if authStrategy == "" {
		if strings.TrimSpace(strings.ToLower(authMethodName)) != "" {
			strategy, ok := authMethodToStrategy[authMethodName]
			if !ok {
				resp.Diagnostics.AddError(
					"Invalid auth method",
					fmt.Sprintf("%q is not a valid authentication method. Valid values are: token, universal, oidc, kubernetes, aws_iam.", authMethodName),
				)
				return
			}
			authStrategy = strategy
		} else {

			// Legacy fallback: when no auth method is specified anywhere, fall back to token auth
			// if INFISICAL_TOKEN is set. Otherwise leave the strategy empty so the client can still
			// detect universal auth from its client id/secret.
			if envVarToken := os.Getenv(infisical.INFISICAL_TOKEN_NAME); envVarToken != "" {
				authStrategy = infisical.AuthStrategy.TOKEN_MACHINE_IDENTITY
				token = envVarToken
			}
		}

	}

	client, err := infisical.NewClient(infisical.Config{
		HostURL:                 host,
		AuthStrategy:            authStrategy,
		ServiceToken:            serviceToken,
		ClientId:                clientId,
		ClientSecret:            clientSecret,
		IdentityId:              identityId,
		OidcTokenEnvName:        oidcTokenEnvName,
		OidcJwt:                 oidcJwt,
		Token:                   token,
		ServiceAccountToken:     serviceAccountToken,
		ServiceAccountTokenPath: serviceAccountTokenPath,
		OrganizationSlug:        organizationSlug,
	})

	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Infisical API Client",
			"An unexpected error occurred when creating the Infisical API client. "+
				"If the error is not clear, please get in touch at infisical.com/slack.\n\n"+
				"Infisical Client Error: "+err.Error(),
		)
		return
	}

	// type Configure methods.
	resp.DataSourceData = client
	resp.ResourceData = client
	resp.EphemeralResourceData = client

}

// DataSources defines the data sources implemented in the provider.
func (p *infisicalProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		infisicalDatasource.NewSecretDataSource,
		infisicalDatasource.NewProjectDataSource,
		infisicalDatasource.NewProjectsListDataSource,
		infisicalDatasource.NewSecretTagDataSource,
		infisicalDatasource.NewSecretFolderDataSource,
		infisicalDatasource.NewGroupsDataSource,
		infisicalDatasource.NewIdentityDetailsDataSource,
		infisicalDatasource.NewIdentityDataSource,
		infisicalDatasource.NewIdentitiesListDataSource,
		infisicalDatasource.NewKMSKeyDataSource,
		infisicalDatasource.NewCertManagerCertificateDataSource,
		infisicalDatasource.NewSecretMetadataDataSource,
		infisicalDatasource.NewProjectIdentityDataSource,
		infisicalDatasource.NewProjectRoleDataSource,
		infisicalDatasource.NewProjectEnvironmentDataSource,
		infisicalDatasource.NewProjectUserDataSource,
		infisicalDatasource.NewOrganizationDataSource,
		infisicalDatasource.NewGatewayDataSource,
		infisicalDatasource.NewIdentityKubernetesAuthTemplateDataSource,
		infisicalDatasource.NewIdentityOidcAuthTemplateDataSource,
		infisicalDatasource.NewProjectUsersListDataSource,
		infisicalDatasource.NewSecretValidationRulesDataSource,
		infisicalDatasource.NewInstanceDeploymentAwsMetadataDataSource,
	}
}

// Resources defines the resources implemented in the provider.
func (p *infisicalProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		infisicalResource.NewSecretResource,
		infisicalResource.NewProjectResource,
		infisicalResource.NewProjectUserResource,
		infisicalResource.NewProjectIdentityResource,
		infisicalResource.NewProjectRoleResource,
		infisicalResource.NewOrgRoleResource,
		infisicalResource.NewSubOrganizationResource,
		infisicalResource.NewProjectIdentitySpecificPrivilegeResource,
		infisicalResource.NewProjectGroupResource,
		infisicalResource.NewProjectSecretTagResource,
		infisicalResource.NewProjectSecretFolderResource,
		infisicalResource.NewWebhookResource,
		infisicalResource.NewProjectEnvironmentResource,
		infisicalResource.NewIdentityResource,
		infisicalResource.NewIdentityUniversalAuthResource,
		infisicalResource.NewIdentityUniversalAuthClientSecretResource,
		infisicalResource.NewIdentityAwsAuthResource,
		infisicalResource.NewIdentityKubernetesAuthResource,
		infisicalResource.NewIdentityGcpAuthResource,
		infisicalResource.NewIdentityAzureAuthResource,
		infisicalResource.NewIdentityOidcAuthResource,
		infisicalResource.NewIdentityJwtAuthResource,
		infisicalResource.NewIdentityTlsCertAuthResource,
		infisicalResource.NewIdentityTokenAuthResource,
		infisicalResource.NewIdentityTokenAuthTokenResource,
		infisicalResource.NewIdentityKubernetesAuthTemplateResource,
		infisicalResource.NewIdentityOidcAuthTemplateResource,
		infisicalResource.NewIntegrationGcpSecretManagerResource,
		infisicalResource.NewIntegrationAwsParameterStoreResource,
		infisicalResource.NewIntegrationAwsSecretsManagerResource,
		infisicalResource.NewIntegrationCircleCiResource,
		infisicalResource.NewIntegrationDatabricksResource,
		infisicalResource.NewSecretApprovalPolicyResource,
		infisicalResource.NewAccessApprovalPolicyResource,
		infisicalResource.NewProjectSecretImportResource,
		infisicalResource.NewGroupResource,
		infisicalResource.NewGroupUserResource,
		infisicalResource.NewEmailDomainResource,
		infisicalResource.NewEmailDomainVerificationResource,
		infisicalResource.NewSsoOidcResource,
		infisicalResource.NewSsoSettingsResource,
		infisicalResource.NewSsoSamlResource,
		infisicalResource.NewSsoLdapResource,
		infisicalResource.NewSsoLdapGroupMapResource,
		infisicalResource.NewGroupMachineIdentityResource,
		infisicalResource.NewSubOrganizationGroupResource,
		infisicalResource.NewProjectScopedIdentityResource,
		appConnectionResource.NewAppConnectionGcpResource,
		appConnectionResource.NewAppConnectionAwsResource,
		appConnectionResource.NewAppConnectionAzureResource,
		appConnectionResource.NewAppConnectionAzureKeyVaultResource,
		appConnectionResource.NewAppConnection1PasswordResource,
		appConnectionResource.NewAppConnectionAzureAppConfigurationResource,
		appConnectionResource.NewAppConnectionAzureBlobStorageResource,
		appConnectionResource.NewAppConnectionRenderResource,
		appConnectionResource.NewAppConnectionAzureDevOpsResource,
		appConnectionResource.NewAppConnectionMySqlResource,
		appConnectionResource.NewAppConnectionMsSqlResource,
		appConnectionResource.NewAppConnectionPostgresResource,
		appConnectionResource.NewAppConnectionOracleDbResource,
		appConnectionResource.NewAppConnectionBitbucketResource,
		appConnectionResource.NewAppConnectionDatabricksResource,
		appConnectionResource.NewAppConnectionCloudflareResource,
		appConnectionResource.NewAppConnectionSupabaseResource,
		appConnectionResource.NewAppConnectionFlyioResource,
		appConnectionResource.NewAppConnectionLdapResource,
		appConnectionResource.NewAppConnectionGitlabResource,
		appConnectionResource.NewAppConnectionGithubResource,
		appConnectionResource.NewAppConnectionHashicorpVaultResource,
		appConnectionResource.NewAppConnectionDatadogResource,
		appConnectionResource.NewAppConnectionCircleCIResource,
		appConnectionResource.NewAppConnectionDigiCertResource,
		appConnectionResource.NewAppConnectionChefResource,
		appConnectionResource.NewAppConnectionF5BigIpResource,
		appConnectionResource.NewAppConnectionKempLoadMasterResource,
		appConnectionResource.NewAppConnectionNetScalerResource,
		appConnectionResource.NewAppConnectionNutanixPrismCentralResource,
		appConnectionResource.NewAppConnectionPaloAltoNetworksResource,
		appConnectionResource.NewAppConnectionSshResource,
		appConnectionResource.NewAppConnectionWinRMResource,
		appConnectionResource.NewAppConnectionADCSResource,
		appConnectionResource.NewAppConnectionSpaceliftResource,
		appConnectionResource.NewAppConnectionLiteLLMResource,
		appConnectionResource.NewAppConnectionOpenRouterResource,
		secretSyncResource.NewSecretSyncGcpSecretManagerResource,
		secretSyncResource.NewSecretSyncAzureAppConfigurationResource,
		secretSyncResource.NewSecretSyncAzureKeyVaultResource,
		secretSyncResource.NewSecretSyncAwsParameterStoreResource,
		secretSyncResource.NewSecretSyncAwsSecretsManagerResource,
		secretSyncResource.NewSecretSyncGithubResource,
		secretSyncResource.NewSecretSync1PasswordResource,
		secretSyncResource.NewSecretSyncAzureDevOpsResource,
		secretSyncResource.NewSecretSyncRenderResource,
		secretSyncResource.NewSecretSyncBitbucketResource,
		secretSyncResource.NewSecretSyncDatabricksResource,
		secretSyncResource.NewSecretSyncCloudflareWorkersResource,
		secretSyncResource.NewSecretSyncCloudflarePagesResource,
		secretSyncResource.NewSecretSyncSupabaseResource,
		secretSyncResource.NewSecretSyncFlyioResource,
		secretSyncResource.NewSecretSyncGitlabResource,
		secretSyncResource.NewSecretSyncCircleCIResource,
		secretSyncResource.NewSecretSyncSpaceliftResource,
		certificateSyncResource.NewCertificateSyncAwsCertificateManagerResource,
		certificateSyncResource.NewCertificateSyncAwsElasticLoadBalancerResource,
		certificateSyncResource.NewCertificateSyncAwsSecretsManagerResource,
		certificateSyncResource.NewCertificateSyncAzureKeyVaultResource,
		certificateSyncResource.NewCertificateSyncChefResource,
		certificateSyncResource.NewCertificateSyncF5BigIpResource,
		certificateSyncResource.NewCertificateSyncKempLoadMasterResource,
		certificateSyncResource.NewCertificateSyncNetScalerResource,
		certificateSyncResource.NewCertificateSyncNutanixPrismCentralResource,
		certificateSyncResource.NewCertificateSyncPaloAltoNetworksResource,
		certificateSyncResource.NewCertificateSyncPaloAltoNetworksSslTlsProfileResource,
		certificateSyncResource.NewCertificateSyncCloudflareCustomCertificateResource,
		certificateSyncResource.NewCertificateSyncGcpCertificateManagerResource,
		certificateSyncResource.NewCertificateSyncLinuxServerResource,
		certificateSyncResource.NewCertificateSyncWindowsServerResource,
		certificateSyncResource.NewCertificateSyncCertificateResource,
		dynamicSecretResource.NewDynamicSecretSqlDatabaseResource,
		dynamicSecretResource.NewDynamicSecretAwsIamResource,
		dynamicSecretResource.NewDynamicSecretKubernetesResource,
		dynamicSecretResource.NewDynamicSecretMongoAtlasResource,
		dynamicSecretResource.NewDynamicSecretMongoDbResource,
		dynamicSecretResource.NewDynamicSecretOpenRouterResource,
		secretRotationResource.NewSecretRotationMySqlCredentialsResource,
		secretRotationResource.NewSecretRotationMsSqlCredentialsResource,
		secretRotationResource.NewSecretRotationPostgresCredentialsResource,
		secretRotationResource.NewSecretRotationOracleDbCredentialsResource,
		secretRotationResource.NewSecretRotationAzureClientSecretResource,
		secretRotationResource.NewSecretRotationAwsIamUserSecretResource,
		secretRotationResource.NewSecretRotationLdapPasswordResource,
		secretRotationResource.NewSecretRotationDatadogApiKeyResource,
		secretRotationResource.NewSecretRotationAuth0ClientSecretResource,
		secretRotationResource.NewSecretRotationLiteLLMApiKeyResource,
		secretRotationResource.NewSecretRotationGcpServiceAccountKeyResource,
		secretRotationResource.NewSecretRotationOpenRouterApiKeyResource,
		secretValidationRuleResource.NewSecretValidationRuleStaticSecretsResource,
		secretValidationRuleResource.NewSecretValidationRuleDynamicSecretsResource,
		secretValidationRuleResource.NewSecretValidationRuleSecretRotationsResource,
		infisicalResource.NewProjectTemplateResource,
		infisicalResource.NewKMSKeyResource,
		infisicalResource.NewCertManagerInternalCAResource,
		infisicalResource.NewCertManagerExternalCAACMEResource,
		infisicalResource.NewCertManagerExternalCAADCSResource,
		infisicalResource.NewCertManagerExternalCAMicrosoftADCSResource,
		infisicalResource.NewCertManagerExternalCADigiCertResource,
		infisicalResource.NewCertManagerCertificatePolicyResource,
		infisicalResource.NewCertManagerCertificateProfileResource,
		infisicalResource.NewCertManagerCertificateResource,
		infisicalResource.NewCertManagerCACertificateResource,
		infisicalResource.NewCertManagerApplicationResource,
		infisicalResource.NewCertManagerApplicationProfileResource,
		infisicalResource.NewCertManagerApplicationApprovalPolicyResource,
		infisicalResource.NewCertManagerApplicationUserResource,
		infisicalResource.NewCertManagerApplicationGroupResource,
		infisicalResource.NewCertManagerApplicationIdentityResource,
		infisicalResource.NewCertManagerUserResource,
		infisicalResource.NewCertManagerGroupResource,
		infisicalResource.NewCertManagerIdentityResource,
		externalKmsResource.NewExternalKmsAwsResource,
		alertResource.NewAlertResource,
		infisicalResource.NewGatewayResource,
		infisicalResource.NewGatewayEnrollmentTokenResource,
		pamResource.NewPamFolderResource,
		pamResource.NewPamFolderApprovalPolicyResource,
		pamResource.NewPamAccountTemplateResource,
		pamResource.NewPamAccountSshResource,
		pamResource.NewPamAccountPostgresResource,
		pamResource.NewPamAccountKubernetesResource,
		pamResource.NewPamAccountWindowsAdResource,
		pamResource.NewPamAccountMongoDBResource,
		pamResource.NewPamAccountAwsIamResource,
		pamResource.NewPamUserResource,
		pamResource.NewPamGroupResource,
		pamResource.NewPamIdentityResource,
		pamResource.NewPamFolderUserResource,
		pamResource.NewPamFolderGroupResource,
		pamResource.NewPamFolderIdentityResource,
		pamResource.NewPamAccountUserResource,
		pamResource.NewPamAccountGroupResource,
		pamResource.NewPamAccountIdentityResource,
	}
}

// EphemeralResources defines the ephemeral resources implemented in the provider.
func (p *infisicalProvider) EphemeralResources(_ context.Context) []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{
		func() ephemeral.EphemeralResource {
			return infisicalResource.NewEphemeralSecretResource()
		},
		func() ephemeral.EphemeralResource {
			return infisicalResource.NewEphemeralSecretsResource()
		},
	}
}
