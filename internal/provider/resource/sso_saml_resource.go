package resource

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"

	infisical "terraform-provider-infisical/internal/client"
	infisicalerrors "terraform-provider-infisical/internal/errors"
	"terraform-provider-infisical/internal/pkg/customtypes"
	pkg "terraform-provider-infisical/internal/pkg/modifiers"
	infisicaltf "terraform-provider-infisical/internal/pkg/terraform"

	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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

var (
	_ resource.Resource                   = &SsoSamlResource{}
	_ resource.ResourceWithConfigure      = &SsoSamlResource{}
	_ resource.ResourceWithImportState    = &SsoSamlResource{}
	_ resource.ResourceWithValidateConfig = &SsoSamlResource{}
)

func NewSsoSamlResource() resource.Resource {
	return &SsoSamlResource{}
}

type SsoSamlResource struct {
	client *infisical.Client
}

type SsoSamlResourceModel struct {
	ID                 types.String                   `tfsdk:"id"`
	AuthProvider       types.String                   `tfsdk:"auth_provider"`
	IdpEntryPoint      customtypes.TrimmedStringValue `tfsdk:"idp_entry_point"`
	SpIssuer           customtypes.TrimmedStringValue `tfsdk:"sp_issuer"`
	IdpCert            customtypes.TrimmedStringValue `tfsdk:"idp_cert"`
	IsActive           types.Bool                     `tfsdk:"is_active"`
	EnableGroupSync    types.Bool                     `tfsdk:"enable_group_sync"`
	MfaSignalAttribute customtypes.TrimmedStringValue `tfsdk:"mfa_signal_attribute"`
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
	trimEqual := []planmodifier.String{pkg.TrimEqualityModifier{}}
	mfaValues := []validator.Set{
		setvalidator.SizeBetween(1, 20),
		setvalidator.ValueStringsAre(
			stringvalidator.LengthAtMost(512),
			stringvalidator.RegexMatches(regexp.MustCompile(`^\S(.*\S)?$`), "must not be empty or start or end with whitespace"),
		),
	}

	resp.Schema = schema.Schema{
		Description: "Manage the SAML SSO configuration of the organization. An organization has at most one SAML configuration, and it belongs to the organization of the machine identity. " +
			"The organization needs a verified email domain before SAML can be configured. " +
			"Only one SSO method (SAML, OIDC or LDAP) can be active at a time: setting `is_active` to `true` fails while another method is active. " +
			"While the configuration is active, a change to `auth_provider`, `is_active`, `enable_group_sync`, `idp_entry_point`, `sp_issuer` or `idp_cert` turns off SSO enforcement and SCIM for the organization in Infisical, and destroying an active configuration turns them off too. " +
			"A change to the MFA attributes alone keeps them on. " +
			"The SAML app in the identity provider and this resource each need a value from the other: this resource needs the sign-on URL, issuer and certificate of the SAML app, and the SAML app needs `acs_url`, which exists only after this resource is created. " +
			"So set them up in three steps. First, create the SAML app in the identity provider with your Infisical URL as the entity ID (the value of `sp_entity_id`, known in advance) and a placeholder ACS URL such as `https://app.infisical.com/api/v1/sso/saml2/placeholder`. " +
			"Second, create this resource with the values of that SAML app. " +
			"Third, replace the placeholder in the SAML app with `acs_url`. Users can log in with SAML only after the third step. " +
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
				Description:   "The URL where Infisical sends users to log in at the identity provider. Okta: Identity Provider Single Sign-On URL. Azure: Login URL. JumpCloud and Keycloak: IdP URL. Google: SSO URL. Auth0: Identity Provider Login URL.",
				Required:      true,
				CustomType:    customtypes.TrimmedStringType{},
				Validators:    notBlank,
				PlanModifiers: trimEqual,
			},
			"sp_issuer": schema.StringAttribute{
				Description:   "The value Infisical sends as the Issuer in SAML requests to your identity provider. For Google and Keycloak, use the SP Entity ID or Client ID configured in the IdP (usually your Infisical URL). For Entra ID, use the Application ID. For Okta, Auth0 and JumpCloud, the IdP does not check this value.",
				Required:      true,
				CustomType:    customtypes.TrimmedStringType{},
				Validators:    notBlank,
				PlanModifiers: trimEqual,
			},
			"idp_cert": schema.StringAttribute{
				Description:   "The X.509 certificate the identity provider signs SAML responses with, in PEM format (`-----BEGIN CERTIFICATE-----`). Infisical uses it to check that a login really comes from the identity provider. Surrounding whitespace is ignored, so `file()` works as is.",
				Required:      true,
				CustomType:    customtypes.TrimmedStringType{},
				Validators:    notBlank,
				PlanModifiers: trimEqual,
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
				Description:   "The name of the SAML attribute in which the identity provider lists the login methods the user completed, for example an Okta attribute set to `session.amr`. When not set, Infisical reads `http://schemas.microsoft.com/claims/authnmethodsreferences` for `azure-saml` and `amr` for every other provider. Only used when the organization trusts MFA done at the identity provider.",
				Optional:      true,
				CustomType:    customtypes.TrimmedStringType{},
				Validators:    append([]validator.String{stringvalidator.LengthAtMost(512)}, notBlank...),
				PlanModifiers: trimEqual,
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
					"It contains the ID of the SAML configuration, so it is known only after this resource is created, and it stays the same until the resource is destroyed. " +
					"Create the identity provider's SAML app with a placeholder first, then replace the placeholder with this value. In the SAML app it is called Single Sign-On URL (Okta), Reply URL (Azure), ACS URL (JumpCloud, Google), Valid Redirect URI (Keycloak) or Application Callback URL (Auth0).",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"sp_entity_id": schema.StringAttribute{
				Description: "The service provider (SP) entity ID: the name that identifies Infisical to the identity provider, which is the Infisical site URL, for example `https://app.infisical.com`. " +
					"It does not depend on this resource, so you can enter your Infisical URL in the identity provider's SAML app before the resource exists. In the SAML app it is called Audience URI (Okta), Identifier (Azure), SP Entity ID (JumpCloud), Client ID (Keycloak), Entity ID (Google) or Audience (Auth0).",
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

func ssoSamlModelFromAPI(ctx context.Context, config infisical.SamlConfig) (SsoSamlResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	// The schema requires at least one value, so an empty list from the API means the attribute is not set.
	mfaAuthnContexts := types.SetNull(types.StringType)
	if len(config.MfaAuthnContexts) > 0 {
		var d diag.Diagnostics
		mfaAuthnContexts, d = types.SetValueFrom(ctx, types.StringType, config.MfaAuthnContexts)
		diags.Append(d...)
	}
	mfaAttributeValues := types.SetNull(types.StringType)
	if len(config.MfaAttributeValues) > 0 {
		var d diag.Diagnostics
		mfaAttributeValues, d = types.SetValueFrom(ctx, types.StringType, config.MfaAttributeValues)
		diags.Append(d...)
	}

	model := SsoSamlResourceModel{
		ID:                 types.StringValue(config.ID),
		AuthProvider:       types.StringValue(config.AuthProvider),
		IdpEntryPoint:      customtypes.NewTrimmedStringValue(config.EntryPoint),
		SpIssuer:           customtypes.NewTrimmedStringValue(config.Issuer),
		IdpCert:            customtypes.NewTrimmedStringValue(config.Cert),
		IsActive:           types.BoolValue(config.IsActive),
		EnableGroupSync:    types.BoolValue(config.EnableGroupSync),
		MfaSignalAttribute: customtypes.TrimmedStringValue{StringValue: infisicaltf.StringPointerToTypesString(config.MfaSignalAttribute)},
		MfaAuthnContexts:   mfaAuthnContexts,
		MfaAttributeValues: mfaAttributeValues,
		AcsURL:             types.StringValue(config.AcsURL),
		SpEntityID:         types.StringValue(config.SpEntityID),
	}
	return model, diags
}

func ssoSamlRequestFromPlan(ctx context.Context, plan SsoSamlResourceModel) (infisical.SamlConfigRequest, diag.Diagnostics) {
	var diags diag.Diagnostics

	// A null set becomes a nil slice, which is sent as null and clears the stored value.
	var mfaAuthnContexts, mfaAttributeValues []string
	diags.Append(plan.MfaAuthnContexts.ElementsAs(ctx, &mfaAuthnContexts, false)...)
	diags.Append(plan.MfaAttributeValues.ElementsAs(ctx, &mfaAttributeValues, false)...)

	return infisical.SamlConfigRequest{
		AuthProvider:       plan.AuthProvider.ValueString(),
		IsActive:           plan.IsActive.ValueBool(),
		EntryPoint:         plan.IdpEntryPoint.ValueString(),
		Issuer:             plan.SpIssuer.ValueString(),
		Cert:               plan.IdpCert.ValueString(),
		EnableGroupSync:    plan.EnableGroupSync.ValueBool(),
		MfaSignalAttribute: infisicaltf.OptionalStringPointer(plan.MfaSignalAttribute.StringValue),
		MfaAuthnContexts:   mfaAuthnContexts,
		MfaAttributeValues: mfaAttributeValues,
	}, diags
}

func (r *SsoSamlResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to create SAML SSO configuration",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var plan SsoSamlResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request, diags := ssoSamlRequestFromPlan(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.CreateSamlConfig(request); err != nil {
		// The API returns 409 for two reasons: a SAML config already exists, or another SSO method is active.
		var apiErr *infisicalerrors.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict {
			resp.Diagnostics.AddError(
				"Error creating SAML SSO configuration",
				apiErr.ErrorMessage+"\n\n"+
					"If the organization already has a SAML configuration, import it with the organization ID: terraform import <resource address> <organization-id>. "+
					"If another SSO method is active, deactivate it first, or set is_active = false.",
			)
			return
		}
		resp.Diagnostics.AddError(
			"Error creating SAML SSO configuration",
			"Couldn't create SAML SSO configuration, unexpected error: "+err.Error(),
		)
		return
	}

	config, err := r.client.GetSamlConfig()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading SAML SSO configuration",
			"Created the SAML SSO configuration, but couldn't read it back, unexpected error: "+err.Error(),
		)
		return
	}

	model, diags := ssoSamlModelFromAPI(ctx, config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *SsoSamlResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to read SAML SSO configuration",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var state SsoSamlResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	config, err := r.client.GetSamlConfig()
	if err != nil {
		if err == infisical.ErrNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Error reading SAML SSO configuration",
			"Couldn't read SAML SSO configuration from Infisical, unexpected error: "+err.Error(),
		)
		return
	}

	if config.ID != state.ID.ValueString() {
		resp.Diagnostics.AddError(
			"SAML SSO configuration does not match state",
			fmt.Sprintf("The provider credentials see SAML configuration %s in organization %s, but state holds configuration %s. "+
				"Either the credentials belong to a different organization, or the configuration was recreated outside Terraform. "+
				"Use the credentials of the organization that owns this resource, or run terraform state rm and import it again with the organization ID.",
				config.ID, config.OrgID, state.ID.ValueString()),
		)
		return
	}

	model, diags := ssoSamlModelFromAPI(ctx, config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *SsoSamlResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to update SAML SSO configuration",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var plan SsoSamlResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request, diags := ssoSamlRequestFromPlan(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.UpdateSamlConfig(request); err != nil {
		if err == infisical.ErrNotFound {
			resp.Diagnostics.AddError(
				"Error updating SAML SSO configuration",
				"The SAML SSO configuration no longer exists in Infisical. Run terraform apply again to create it.",
			)
			return
		}
		resp.Diagnostics.AddError(
			"Error updating SAML SSO configuration",
			"Couldn't update SAML SSO configuration, unexpected error: "+err.Error(),
		)
		return
	}

	config, err := r.client.GetSamlConfig()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading SAML SSO configuration",
			"Updated the SAML SSO configuration, but couldn't read it back, unexpected error: "+err.Error(),
		)
		return
	}

	model, diags := ssoSamlModelFromAPI(ctx, config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *SsoSamlResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to delete SAML SSO configuration",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	if err := r.client.DeleteSamlConfig(); err != nil {
		if err == infisical.ErrNotFound {
			return
		}
		resp.Diagnostics.AddError(
			"Error deleting SAML SSO configuration",
			"Couldn't delete SAML SSO configuration, unexpected error: "+err.Error(),
		)
	}
}

func (r *SsoSamlResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to import SAML SSO configuration",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	if _, err := uuid.ParseUUID(req.ID); err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "Import ID must be the ID of the organization (a UUID)")
		return
	}

	config, err := r.client.GetSamlConfig()
	if err != nil {
		if err == infisical.ErrNotFound {
			resp.Diagnostics.AddError("Error importing SAML SSO configuration", "The organization has no SAML configuration")
			return
		}
		resp.Diagnostics.AddError(
			"Error importing SAML SSO configuration",
			"Couldn't read SAML SSO configuration from Infisical, unexpected error: "+err.Error(),
		)
		return
	}

	if config.OrgID != req.ID {
		resp.Diagnostics.AddError(
			"Error importing SAML SSO configuration",
			fmt.Sprintf("The machine identity belongs to organization %s, not %s. Use the provider credentials of a machine identity in the organization to import.", config.OrgID, req.ID),
		)
		return
	}

	model, diags := ssoSamlModelFromAPI(ctx, config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}
