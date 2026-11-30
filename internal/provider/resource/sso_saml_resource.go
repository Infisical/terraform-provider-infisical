package resource

import (
	"context"
	"fmt"
	"regexp"

	infisical "terraform-provider-infisical/internal/client"
	"terraform-provider-infisical/internal/pkg/customtypes"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const ssoSamlGroupSyncProvider = "google-saml"

var ssoSamlAuthProviders = []string{"okta-saml", "azure-saml", "jumpcloud-saml", "google-saml", "keycloak-saml", "auth0-saml"}

var ssoSamlNoSurroundingWhitespace = regexp.MustCompile(`^\S(.*\S)?$`)

type SsoSamlResource struct {
	client *infisical.Client
}

type SsoSamlResourceModel struct {
	ID                 types.String                   `tfsdk:"id"`
	AuthProvider       types.String                   `tfsdk:"auth_provider"`
	IdpEntryPoint      customtypes.TrimmedStringValue `tfsdk:"idp_entry_point"`
	Issuer             customtypes.TrimmedStringValue `tfsdk:"issuer"`
	IdpCert            customtypes.TrimmedStringValue `tfsdk:"idp_cert"`
	IsActive           types.Bool                     `tfsdk:"is_active"`
	EnableGroupSync    types.Bool                     `tfsdk:"enable_group_sync"`
	MfaSignalAttribute types.String                   `tfsdk:"mfa_signal_attribute"`
	MfaAuthnContexts   types.Set                      `tfsdk:"mfa_authn_contexts"`
	MfaAttributeValues types.Set                      `tfsdk:"mfa_attribute_values"`
	AcsURL             types.String                   `tfsdk:"acs_url"`
	SpEntityID         types.String                   `tfsdk:"sp_entity_id"`
}

func (r *SsoSamlResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_sso_saml"
}

func (r *SsoSamlResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	notBlank := []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`\S`), "must not be empty")}
	mfaValues := []validator.Set{
		setvalidator.SizeBetween(1, 20),
		setvalidator.ValueStringsAre(
			stringvalidator.LengthAtMost(512),
			stringvalidator.RegexMatches(ssoSamlNoSurroundingWhitespace, "must not be empty or start or end with whitespace"),
		),
	}

	resp.Schema = schema.Schema{
		Description: "Manage the SAML SSO configuration of the organization. An organization has at most one SAML configuration, and it belongs to the organization of the machine identity. " +
			"The organization needs a verified email domain before SAML can be configured. " +
			"Only one SSO method (SAML, OIDC or LDAP) can be active at a time: setting `is_active` to `true` fails while another method is active. " +
			"While the configuration is active, a change to `auth_provider`, `is_active`, `enable_group_sync`, `idp_entry_point`, `issuer` or `idp_cert` turns off SSO enforcement and SCIM for the organization in Infisical, and destroying an active configuration turns them off too. " +
			"A change to the MFA attributes alone keeps them on. " +
			"Use `acs_url` and `sp_entity_id` to set up the SAML app in the identity provider. " +
			"Only Machine Identity authentication is supported for this resource, and only for a root organization: sub-organizations cannot manage SSO.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The ID of the SAML configuration.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"auth_provider": schema.StringAttribute{
				Description: "The identity provider that hosts the SAML app. One of `okta-saml`, `azure-saml` (Azure / Entra ID), `jumpcloud-saml`, `google-saml` (Google Workspace), `keycloak-saml` or `auth0-saml`. This decides how Infisical checks the SAML response (signature and audience), so it must match the identity provider.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.OneOf(ssoSamlAuthProviders...)},
			},
			"idp_entry_point": schema.StringAttribute{
				Description: "The URL where Infisical sends users to log in at the identity provider. Okta: Identity Provider Single Sign-On URL. Azure: Login URL. JumpCloud and Keycloak: IdP URL. Google: SSO URL. Auth0: Identity Provider Login URL.",
				Required:    true,
				CustomType:  customtypes.TrimmedStringType{},
				Validators:  notBlank,
			},
			"issuer": schema.StringAttribute{
				Description: "The issuer value from the identity provider's SAML app. What to enter depends on `auth_provider`. Okta: Identity Provider Issuer. Azure: Application ID. JumpCloud: IdP Entity ID. Keycloak: Client ID. Google: Entity ID. Auth0: Issuer.",
				Required:    true,
				CustomType:  customtypes.TrimmedStringType{},
				Validators:  notBlank,
			},
			"idp_cert": schema.StringAttribute{
				Description: "The X.509 certificate the identity provider signs SAML responses with, in PEM format (`-----BEGIN CERTIFICATE-----`). Infisical uses it to check that a login really comes from the identity provider. Surrounding whitespace is ignored, so `file()` works as is.",
				Required:    true,
				CustomType:  customtypes.TrimmedStringType{},
				Validators:  notBlank,
			},
			"is_active": schema.BoolAttribute{
				Description: "Whether users can log in with SAML (UI: Enable SAML). Cannot be `true` while Google OAuth is enforced or another SSO method (OIDC or LDAP) is active. Defaults to `false`.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"enable_group_sync": schema.BoolAttribute{
				Description: "Whether Infisical updates the user's group memberships from the identity provider at each login (UI: SAML Group Membership Mapping). Only `google-saml` supports it, and the organization's plan must include groups. Defaults to `false`.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"mfa_signal_attribute": schema.StringAttribute{
				Description: "The name of the SAML attribute in which the identity provider lists the login methods the user completed, for example an Okta attribute set to `session.amr`. When not set, Infisical reads `http://schemas.microsoft.com/claims/authnmethodsreferences` for `azure-saml` and `amr` for every other provider. Only used when the organization trusts MFA done at the identity provider.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtMost(512),
					stringvalidator.RegexMatches(ssoSamlNoSurroundingWhitespace, "must not be empty or start or end with whitespace"),
				},
			},
			"mfa_authn_contexts": schema.SetAttribute{
				Description: "Extra `AuthnContextClassRef` values that Infisical treats as proof of MFA at the identity provider, on top of the standard two-factor classes. At most 20. Only used when the organization trusts MFA done at the identity provider.",
				Optional:    true,
				ElementType: types.StringType,
				Validators:  mfaValues,
			},
			"mfa_attribute_values": schema.SetAttribute{
				Description: "Extra values of the MFA signal attribute that Infisical treats as proof of MFA, on top of `mfa` and `http://schemas.microsoft.com/claims/multipleauthn`. For example `swk` for an Okta login with a passkey. At most 20. Only used when the organization trusts MFA done at the identity provider.",
				Optional:    true,
				ElementType: types.StringType,
				Validators:  mfaValues,
			},
			"acs_url": schema.StringAttribute{
				Description: "The Assertion Consumer Service (ACS) URL: the Infisical address that receives the signed SAML response after a user logs in at the identity provider, in the form `<site-url>/api/v1/sso/saml2/<id>`. " +
					"Copy it into the identity provider's SAML app, where it is called Single Sign-On URL (Okta), Reply URL (Azure), ACS URL (JumpCloud, Google), Valid Redirect URI (Keycloak) or Application Callback URL (Auth0).",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"sp_entity_id": schema.StringAttribute{
				Description: "The service provider (SP) entity ID: the name that identifies Infisical to the identity provider, which is the Infisical site URL, for example `https://app.infisical.com`. " +
					"Copy it into the identity provider's SAML app, where it is called Audience URI (Okta), Identifier (Azure), SP Entity ID (JumpCloud), Client ID (Keycloak), Entity ID (Google) or Audience (Auth0).",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *SsoSamlResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *SsoSamlResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var enableGroupSync types.Bool
	var authProvider types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("enable_group_sync"), &enableGroupSync)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("auth_provider"), &authProvider)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if authProvider.IsUnknown() || authProvider.IsNull() || !enableGroupSync.ValueBool() {
		return
	}

	if authProvider.ValueString() != ssoSamlGroupSyncProvider {
		resp.Diagnostics.AddAttributeError(
			path.Root("enable_group_sync"),
			"Group sync is not supported for this provider",
			fmt.Sprintf("`enable_group_sync` can only be `true` when `auth_provider` is `%s`, got `%s`.", ssoSamlGroupSyncProvider, authProvider.ValueString()),
		)
	}
}
