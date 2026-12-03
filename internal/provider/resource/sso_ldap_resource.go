package resource

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	infisical "terraform-provider-infisical/internal/client"
	infisicalerrors "terraform-provider-infisical/internal/errors"
	"terraform-provider-infisical/internal/pkg/customtypes"
	pkg "terraform-provider-infisical/internal/pkg/modifiers"
	infisicalstrings "terraform-provider-infisical/internal/pkg/strings"
	infisicaltf "terraform-provider-infisical/internal/pkg/terraform"

	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	ssoLdapDefaultUniqueUserAttribute = "uidNumber"
	ssoLdapDefaultUserSearchFilter    = "(uid={{username}})"
	ssoLdapDefaultGroupSearchFilter   = "(|(memberUid={{.Username}})(member={{.UserDN}})(uniqueMember={{.UserDN}}))"
)

var (
	_ resource.Resource                = &SsoLdapResource{}
	_ resource.ResourceWithConfigure   = &SsoLdapResource{}
	_ resource.ResourceWithImportState = &SsoLdapResource{}
	_ resource.ResourceWithModifyPlan  = &SsoLdapResource{}
)

func NewSsoLdapResource() resource.Resource {
	return &SsoLdapResource{}
}

type SsoLdapResource struct {
	client *infisical.Client
}

type SsoLdapResourceModel struct {
	ID                        types.String                   `tfsdk:"id"`
	URL                       types.String                   `tfsdk:"url"`
	BindDN                    customtypes.TrimmedStringValue `tfsdk:"bind_dn"`
	BindPassword              customtypes.TrimmedStringValue `tfsdk:"bind_password"`
	BindPasswordWO            types.String                   `tfsdk:"bind_password_wo"`
	BindPasswordWOVersion     types.Int64                    `tfsdk:"bind_password_wo_version"`
	UserSearchBase            customtypes.TrimmedStringValue `tfsdk:"user_search_base"`
	UniqueUserAttribute       customtypes.TrimmedStringValue `tfsdk:"unique_user_attribute"`
	UserSearchFilter          customtypes.TrimmedStringValue `tfsdk:"user_search_filter"`
	GroupSearchBase           customtypes.TrimmedStringValue `tfsdk:"group_search_base"`
	GroupSearchFilter         customtypes.TrimmedStringValue `tfsdk:"group_search_filter"`
	CaCertificate             customtypes.TrimmedStringValue `tfsdk:"ca_certificate"`
	ClientCertificate         customtypes.TrimmedStringValue `tfsdk:"client_certificate"`
	ClientPrivateKeyWO        types.String                   `tfsdk:"client_private_key_wo"`
	ClientPrivateKeyWOVersion types.Int64                    `tfsdk:"client_private_key_wo_version"`
	IsActive                  types.Bool                     `tfsdk:"is_active"`
}

func (r *SsoLdapResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_sso_ldap"
}

func (r *SsoLdapResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	notBlank := stringvalidator.RegexMatches(regexp.MustCompile(`\S`), "must not be empty")
	trimEqual := []planmodifier.String{pkg.TrimEqualityModifier{}}

	resp.Schema = schema.Schema{
		Description: "Manage the LDAP SSO configuration of the organization. " +
			"The organization needs a verified email domain before LDAP can be configured. " +
			"Infisical connects to the directory with `bind_dn` and the bind password on every create and update, so `url` must be reachable from the Infisical instance and the credentials must be valid when Terraform applies. " +
			"A private or local address is rejected unless the Infisical instance allows internal connections. " +
			"Only one SSO method (SAML, OIDC or LDAP) can be active at a time: setting `is_active` to `true` fails while another method is active. " +
			"Destroying this resource also deletes its LDAP group mappings. " +
			"Only Machine Identity authentication is supported for this resource, and only for a root organization: sub-organizations cannot manage SSO.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The ID of the LDAP configuration. Use it as `ldap_config_id` in `infisical_sso_ldap_group_map`.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"url": schema.StringAttribute{
				Description: "The LDAP server to connect to, such as `ldap://ldap.example.com:389`, or `ldaps://ldap.example.com:636` for a connection over SSL/TLS.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^ldaps?://\S+$`), "must start with ldap:// or ldaps:// and contain no whitespace"),
				},
			},
			"bind_dn": schema.StringAttribute{
				Description:   "The distinguished name of the object Infisical binds as when it searches for users, such as `cn=infisical,ou=Users,dc=example,dc=com`.",
				Required:      true,
				CustomType:    customtypes.TrimmedStringType{},
				PlanModifiers: trimEqual,
				Validators:    []validator.String{notBlank},
			},
			"bind_password": schema.StringAttribute{
				Description:   "The password to use along with `bind_dn`. It is stored in the Terraform state. Exactly one of `bind_password` and `bind_password_wo` must be set. Surrounding whitespace is ignored. Called `bindPass` in the Infisical API.",
				Optional:      true,
				Sensitive:     true,
				CustomType:    customtypes.TrimmedStringType{},
				PlanModifiers: trimEqual,
				Validators: []validator.String{
					notBlank,
					stringvalidator.ExactlyOneOf(path.MatchRoot("bind_password_wo")),
					stringvalidator.ConflictsWith(path.MatchRoot("bind_password_wo_version")),
				},
			},
			"bind_password_wo": schema.StringAttribute{
				Description: "The password to use along with `bind_dn`, as a write-only value that is not stored in state. Exactly one of `bind_password` and `bind_password_wo` must be set. It is sent to Infisical on create, and afterwards only when `bind_password_wo_version` changes. Called `bindPass` in the Infisical API. Requires Terraform version 1.11.0 or higher.",
				Optional:    true,
				Sensitive:   true,
				WriteOnly:   true,
				Validators: []validator.String{
					notBlank,
					stringvalidator.AlsoRequires(path.MatchRoot("bind_password_wo_version")),
				},
			},
			"bind_password_wo_version": schema.Int64Attribute{
				Description: "Used together with `bind_password_wo` to trigger an update. Increment this value when `bind_password_wo` changes.",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
					int64validator.AlsoRequires(path.MatchRoot("bind_password_wo")),
				},
			},
			"user_search_base": schema.StringAttribute{
				Description:   "The base DN under which Infisical searches for users, such as `ou=people,dc=example,dc=com` (UI: User Search Base / User DN). Called `searchBase` in the Infisical API.",
				Required:      true,
				CustomType:    customtypes.TrimmedStringType{},
				PlanModifiers: trimEqual,
				Validators:    []validator.String{notBlank},
			},
			"unique_user_attribute": schema.StringAttribute{
				Description:   "The attribute that uniquely identifies an LDAP user, such as `sAMAccountName`, `cn`, `uid` or `objectGUID`. Defaults to `" + ssoLdapDefaultUniqueUserAttribute + "`.",
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString(ssoLdapDefaultUniqueUserAttribute),
				CustomType:    customtypes.TrimmedStringType{},
				PlanModifiers: trimEqual,
				Validators:    []validator.String{notBlank},
			},
			"user_search_filter": schema.StringAttribute{
				Description:   "The template of the LDAP filter that finds the user who logs in. The literal `{{username}}` is replaced with the username entered at login. Defaults to `" + ssoLdapDefaultUserSearchFilter + "`. Called `searchFilter` in the Infisical API.",
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString(ssoLdapDefaultUserSearchFilter),
				CustomType:    customtypes.TrimmedStringType{},
				PlanModifiers: trimEqual,
				Validators:    []validator.String{notBlank},
			},
			"group_search_base": schema.StringAttribute{
				Description:   "The base DN under which Infisical searches for groups, such as `ou=groups,dc=example,dc=com`. Required before an `infisical_sso_ldap_group_map` can be created. When not set, group memberships are not read from the directory.",
				Optional:      true,
				CustomType:    customtypes.TrimmedStringType{},
				PlanModifiers: trimEqual,
				Validators:    []validator.String{notBlank},
			},
			"group_search_filter": schema.StringAttribute{
				Description:   "The template of the LDAP filter that finds the groups of a user, such as `(&(objectClass=posixGroup)(memberUid={{.Username}}))`. `{{.Username}}` and `{{.UserDN}}` are replaced with the user's username and DN. Defaults to `" + ssoLdapDefaultGroupSearchFilter + "`.",
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString(ssoLdapDefaultGroupSearchFilter),
				CustomType:    customtypes.TrimmedStringType{},
				PlanModifiers: trimEqual,
				Validators:    []validator.String{notBlank},
			},
			"ca_certificate": schema.StringAttribute{
				Description:   "The CA certificate Infisical uses to verify the certificate of the LDAP server, in PEM format. Surrounding whitespace is ignored, so `file()` works as is. Called `caCert` in the Infisical API.",
				Optional:      true,
				CustomType:    customtypes.TrimmedStringType{},
				PlanModifiers: trimEqual,
				Validators:    []validator.String{notBlank},
			},
			"client_certificate": schema.StringAttribute{
				Description:   "The client certificate Infisical presents to the LDAP server for mutual TLS (mTLS), in PEM format. Must be set together with `client_private_key_wo`. Surrounding whitespace is ignored, so `file()` works as is.",
				Optional:      true,
				CustomType:    customtypes.TrimmedStringType{},
				PlanModifiers: trimEqual,
				Validators: []validator.String{
					notBlank,
					stringvalidator.AlsoRequires(path.MatchRoot("client_private_key_wo")),
				},
			},
			"client_private_key_wo": schema.StringAttribute{
				Description: "The private key that matches `client_certificate`, in PEM format, as a write-only value that is not stored in state. Must be set together with `client_certificate`. " +
					"It is sent to Infisical on create, and afterwards only when `client_private_key_wo_version` changes. " +
					"Infisical never returns the key, so Terraform cannot detect a key that was replaced outside Terraform. Called `clientKeyCertificate` in the Infisical API. Requires Terraform version 1.11.0 or higher.",
				Optional:  true,
				Sensitive: true,
				WriteOnly: true,
				Validators: []validator.String{
					notBlank,
					stringvalidator.AlsoRequires(path.MatchRoot("client_certificate"), path.MatchRoot("client_private_key_wo_version")),
				},
			},
			"client_private_key_wo_version": schema.Int64Attribute{
				Description: "Used together with `client_private_key_wo` to trigger an update. Increment this value when `client_private_key_wo` changes.",
				Optional:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
					int64validator.AlsoRequires(path.MatchRoot("client_private_key_wo")),
				},
			},
			"is_active": schema.BoolAttribute{
				Description: "Whether users can log in with LDAP (UI: Enable LDAP). Cannot be `true` while Google OAuth is enforced or another SSO method (SAML or OIDC) is active. Defaults to `false`.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
		},
	}
}

func (r *SsoLdapResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// ssoLdapClientKeyMissingKey is set in private state when GET reports no client private key. GET never returns the
// key itself, so this is the only way for ModifyPlan to know that it is missing.
const ssoLdapClientKeyMissingKey = "client_private_key_missing"

func ssoLdapClientKeyMissing(config infisical.LdapConfig) []byte {
	if config.HasClientKeyCertificate {
		return nil
	}
	return []byte("true")
}

func ssoLdapModelFromAPI(config infisical.LdapConfig, prior SsoLdapResourceModel) SsoLdapResourceModel {
	model := SsoLdapResourceModel{
		ID:                        types.StringValue(config.ID),
		URL:                       types.StringValue(config.URL),
		BindDN:                    customtypes.NewTrimmedStringValue(config.BindDN),
		BindPassword:              customtypes.NewTrimmedStringNull(),
		BindPasswordWO:            types.StringNull(),
		BindPasswordWOVersion:     prior.BindPasswordWOVersion,
		UserSearchBase:            customtypes.NewTrimmedStringValue(config.SearchBase),
		UniqueUserAttribute:       customtypes.NewTrimmedStringValue(config.UniqueUserAttribute),
		UserSearchFilter:          customtypes.NewTrimmedStringValue(config.SearchFilter),
		GroupSearchBase:           customtypes.TrimmedStringValue{StringValue: stringValueOrNull(config.GroupSearchBase)},
		GroupSearchFilter:         customtypes.NewTrimmedStringValue(config.GroupSearchFilter),
		CaCertificate:             customtypes.TrimmedStringValue{StringValue: stringValueOrNull(config.CaCert)},
		ClientCertificate:         customtypes.TrimmedStringValue{StringValue: stringValueOrNull(config.ClientCertificate)},
		ClientPrivateKeyWO:        types.StringNull(),
		ClientPrivateKeyWOVersion: prior.ClientPrivateKeyWOVersion,
		IsActive:                  types.BoolValue(config.IsActive),
	}

	if !prior.BindPassword.IsNull() {
		model.BindPassword = customtypes.NewTrimmedStringValue(config.BindPass)
	}

	return model
}

func ssoLdapRequestFromPlan(plan SsoLdapResourceModel) infisical.LdapConfigRequest {
	return infisical.LdapConfigRequest{
		IsActive:            plan.IsActive.ValueBool(),
		URL:                 plan.URL.ValueString(),
		BindDN:              plan.BindDN.ValueString(),
		UniqueUserAttribute: plan.UniqueUserAttribute.ValueString(),
		SearchBase:          plan.UserSearchBase.ValueString(),
		SearchFilter:        plan.UserSearchFilter.ValueString(),
		GroupSearchBase:     plan.GroupSearchBase.ValueString(),
		GroupSearchFilter:   plan.GroupSearchFilter.ValueString(),
		CaCert:              plan.CaCertificate.ValueString(),
		ClientCertificate:   plan.ClientCertificate.ValueString(),
	}
}

func ssoLdapWriteOnlyValue(ctx context.Context, config tfsdk.Config, name string) (*string, diag.Diagnostics) {
	var value types.String
	diags := config.GetAttribute(ctx, path.Root(name), &value)
	return infisicaltf.OptionalStringPointer(value), diags
}

func (r *SsoLdapResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var plan, state SsoLdapResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.ClientCertificate.IsNull() || plan.ClientCertificate.IsUnknown() {
		return
	}
	if !plan.ClientPrivateKeyWOVersion.Equal(state.ClientPrivateKeyWOVersion) {
		return
	}

	keyMissing, diags := req.Private.GetKey(ctx, ssoLdapClientKeyMissingKey)
	resp.Diagnostics.Append(diags...)
	if string(keyMissing) != "true" {
		return
	}

	resp.Diagnostics.AddAttributeError(
		path.Root("client_private_key_wo_version"),
		"Client private key must be sent again",
		"Infisical has no client private key for this LDAP configuration, so client_certificate cannot be set without it. "+
			"This happens when mTLS was removed outside Terraform. Increment client_private_key_wo_version so that Terraform sends client_private_key_wo again.",
	)
}

func (r *SsoLdapResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to create LDAP SSO configuration",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var plan SsoLdapResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := ssoLdapRequestFromPlan(plan)

	request.BindPass = infisicaltf.OptionalStringPointer(plan.BindPassword.StringValue)
	if request.BindPass == nil {
		bindPass, diags := ssoLdapWriteOnlyValue(ctx, req.Config, "bind_password_wo")
		resp.Diagnostics.Append(diags...)
		request.BindPass = bindPass
	}

	clientKey, diags := ssoLdapWriteOnlyValue(ctx, req.Config, "client_private_key_wo")
	resp.Diagnostics.Append(diags...)
	request.ClientKeyCertificate = clientKey

	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.CreateLdapConfig(request); err != nil {
		var apiErr *infisicalerrors.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict {
			resp.Diagnostics.AddError(
				"Error creating LDAP SSO configuration",
				apiErr.ErrorMessage+"\n\n"+
					"If the organization already has an LDAP configuration, import it with the organization ID: terraform import <resource address> <organization-id>. "+
					"If another SSO method is active, deactivate it first, or set is_active = false.",
			)
			return
		}
		resp.Diagnostics.AddError(
			"Error creating LDAP SSO configuration",
			"Couldn't create LDAP SSO configuration, unexpected error: "+err.Error(),
		)
		return
	}

	config, err := r.client.GetLdapConfig()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading LDAP SSO configuration",
			"Created the LDAP SSO configuration, but couldn't read it back, unexpected error: "+err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, ssoLdapModelFromAPI(config, plan))...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, ssoLdapClientKeyMissingKey, ssoLdapClientKeyMissing(config))...)
}

func (r *SsoLdapResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to read LDAP SSO configuration",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var state SsoLdapResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	config, err := r.client.GetLdapConfig()
	if err != nil {
		if err == infisical.ErrNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Error reading LDAP SSO configuration",
			"Couldn't read LDAP SSO configuration from Infisical, unexpected error: "+err.Error(),
		)
		return
	}

	if config.ID != state.ID.ValueString() {
		resp.Diagnostics.AddError(
			"LDAP SSO configuration does not match state",
			fmt.Sprintf("The provider credentials see LDAP configuration %s in organization %s, but state holds configuration %s. "+
				"Either the credentials belong to a different organization, or the configuration was recreated outside Terraform. "+
				"Use the credentials of the organization that owns this resource, or run terraform state rm and import it again with the organization ID.",
				config.ID, config.OrgID, state.ID.ValueString()),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, ssoLdapModelFromAPI(config, state))...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, ssoLdapClientKeyMissingKey, ssoLdapClientKeyMissing(config))...)
}

func (r *SsoLdapResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to update LDAP SSO configuration",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var plan, state SsoLdapResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := ssoLdapRequestFromPlan(plan)

	request.BindPass = infisicaltf.OptionalStringPointer(plan.BindPassword.StringValue)
	if request.BindPass == nil && !plan.BindPasswordWOVersion.Equal(state.BindPasswordWOVersion) {
		bindPass, diags := ssoLdapWriteOnlyValue(ctx, req.Config, "bind_password_wo")
		resp.Diagnostics.Append(diags...)
		request.BindPass = bindPass
	}

	if plan.ClientPrivateKeyWOVersion.IsNull() {
		// mTLS is removed.
		request.ClientKeyCertificate = infisicalstrings.StringToPtr("")
	} else if !plan.ClientPrivateKeyWOVersion.Equal(state.ClientPrivateKeyWOVersion) {
		clientKey, diags := ssoLdapWriteOnlyValue(ctx, req.Config, "client_private_key_wo")
		resp.Diagnostics.Append(diags...)
		request.ClientKeyCertificate = clientKey
	}

	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.UpdateLdapConfig(request); err != nil {
		if err == infisical.ErrNotFound {
			resp.Diagnostics.AddError(
				"Error updating LDAP SSO configuration",
				"The LDAP SSO configuration no longer exists in Infisical. Run terraform apply again to create it.",
			)
			return
		}
		resp.Diagnostics.AddError(
			"Error updating LDAP SSO configuration",
			"Couldn't update LDAP SSO configuration, unexpected error: "+err.Error(),
		)
		return
	}

	config, err := r.client.GetLdapConfig()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading LDAP SSO configuration",
			"Updated the LDAP SSO configuration, but couldn't read it back, unexpected error: "+err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, ssoLdapModelFromAPI(config, plan))...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, ssoLdapClientKeyMissingKey, ssoLdapClientKeyMissing(config))...)
}

func (r *SsoLdapResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to delete LDAP SSO configuration",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	if err := r.client.DeleteLdapConfig(); err != nil {
		if err == infisical.ErrNotFound {
			return
		}
		resp.Diagnostics.AddError(
			"Error deleting LDAP SSO configuration",
			"Couldn't delete LDAP SSO configuration, unexpected error: "+err.Error(),
		)
	}
}

const ssoLdapWriteOnlyImportPrefix = "write-only:"

func (r *SsoLdapResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to import LDAP SSO configuration",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	writeOnly := strings.HasPrefix(req.ID, ssoLdapWriteOnlyImportPrefix)
	orgID := strings.TrimPrefix(req.ID, ssoLdapWriteOnlyImportPrefix)

	if _, err := uuid.ParseUUID(orgID); err != nil {
		resp.Diagnostics.AddError(
			"Invalid import ID",
			"Import ID must be the ID of the organization (a UUID), or 'write-only:<organization-id>' for a configuration that uses bind_password_wo",
		)
		return
	}

	config, err := r.client.GetLdapConfig()
	if err != nil {
		if err == infisical.ErrNotFound {
			resp.Diagnostics.AddError("Error importing LDAP SSO configuration", "The organization has no LDAP configuration")
			return
		}
		resp.Diagnostics.AddError(
			"Error importing LDAP SSO configuration",
			"Couldn't read LDAP SSO configuration from Infisical, unexpected error: "+err.Error(),
		)
		return
	}

	if config.OrgID != orgID {
		resp.Diagnostics.AddError(
			"Error importing LDAP SSO configuration",
			fmt.Sprintf("The machine identity belongs to organization %s, not %s. Use the provider credentials of a machine identity in the organization to import.", config.OrgID, orgID),
		)
		return
	}

	prior := SsoLdapResourceModel{
		BindPassword:              customtypes.NewTrimmedStringValue(""),
		BindPasswordWOVersion:     types.Int64Null(),
		ClientPrivateKeyWOVersion: types.Int64Null(),
	}
	if writeOnly {
		prior.BindPassword = customtypes.NewTrimmedStringNull()
		prior.BindPasswordWOVersion = types.Int64Value(1)
	}
	if config.HasClientKeyCertificate {
		prior.ClientPrivateKeyWOVersion = types.Int64Value(1)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, ssoLdapModelFromAPI(config, prior))...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, ssoLdapClientKeyMissingKey, ssoLdapClientKeyMissing(config))...)
}
