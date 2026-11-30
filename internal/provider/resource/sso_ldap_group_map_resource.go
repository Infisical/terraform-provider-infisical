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
	pkg "terraform-provider-infisical/internal/pkg/modifiers"
	infisicaltf "terraform-provider-infisical/internal/pkg/terraform"

	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &SsoLdapGroupMapResource{}
	_ resource.ResourceWithConfigure   = &SsoLdapGroupMapResource{}
	_ resource.ResourceWithImportState = &SsoLdapGroupMapResource{}
)

func NewSsoLdapGroupMapResource() resource.Resource {
	return &SsoLdapGroupMapResource{}
}

type SsoLdapGroupMapResource struct {
	client *infisical.Client
}

type SsoLdapGroupMapResourceModel struct {
	ID           types.String `tfsdk:"id"`
	LdapConfigID types.String `tfsdk:"ldap_config_id"`
	LdapGroupCN  types.String `tfsdk:"ldap_group_cn"`
	GroupSlug    types.String `tfsdk:"group_slug"`
}

func (r *SsoLdapGroupMapResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_sso_ldap_group_map"
}

func (r *SsoLdapGroupMapResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	trimmedName := []validator.String{
		stringvalidator.LengthBetween(1, 255),
		stringvalidator.RegexMatches(regexp.MustCompile(`^\S(.*\S)?$`), "must not be empty or start or end with whitespace"),
	}

	resp.Schema = schema.Schema{
		Description: "Map an LDAP group to an Infisical group. When a user logs in with LDAP, Infisical adds them to the Infisical groups mapped to their LDAP groups and removes them from mapped groups they are no longer in. " +
			"The LDAP configuration needs `group_search_base`, and Infisical looks up the group in the directory when the mapping is created, so the directory must be reachable from the Infisical instance. " +
			"Any change replaces the mapping. " +
			"Only Machine Identity authentication is supported for this resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The ID of the group mapping.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"ldap_config_id": schema.StringAttribute{
				Description:   "The ID of the LDAP configuration, the `id` of `infisical_sso_ldap`.",
				Required:      true,
				Validators:    []validator.String{infisicaltf.UuidValidator},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"ldap_group_cn": schema.StringAttribute{
				Description: "The common name (CN) of the LDAP group, such as `engineering`. The group must exist under the `group_search_base` of the LDAP configuration. " +
					"CNs are compared without regard to case, and Infisical stores the CN as the directory spells it.",
				Required:   true,
				Validators: trimmedName,
				PlanModifiers: []planmodifier.String{
					pkg.CaseInsensitiveEqualityModifier{},
					stringplanmodifier.RequiresReplace(),
				},
			},
			"group_slug": schema.StringAttribute{
				Description:   "The slug of the Infisical group that members of the LDAP group are added to.",
				Required:      true,
				Validators:    trimmedName,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *SsoLdapGroupMapResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *SsoLdapGroupMapResource) findSsoLdapGroupMap(ldapConfigID, groupMapID string) (infisical.LdapGroupMap, error) {
	groupMaps, err := r.client.ListLdapGroupMaps(ldapConfigID)
	if err != nil {
		return infisical.LdapGroupMap{}, err
	}
	for _, groupMap := range groupMaps {
		if groupMap.ID == groupMapID {
			return groupMap, nil
		}
	}
	return infisical.LdapGroupMap{}, infisical.ErrNotFound
}

func (r *SsoLdapGroupMapResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to create LDAP group mapping",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var plan SsoLdapGroupMapResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	groupMap, err := r.client.CreateLdapGroupMap(infisical.CreateLdapGroupMapRequest{
		LdapConfigID: plan.LdapConfigID.ValueString(),
		LdapGroupCN:  plan.LdapGroupCN.ValueString(),
		GroupSlug:    plan.GroupSlug.ValueString(),
	})
	if err != nil {
		var apiErr *infisicalerrors.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict {
			resp.Diagnostics.AddError(
				"Error creating LDAP group mapping",
				apiErr.ErrorMessage+"\n\n"+
					"To manage the existing mapping with Terraform, import it: terraform import <resource address> <ldap-config-id>,<group-map-id>",
			)
			return
		}
		resp.Diagnostics.AddError(
			"Error creating LDAP group mapping",
			"Couldn't create LDAP group mapping, unexpected error: "+err.Error(),
		)
		return
	}

	plan.ID = types.StringValue(groupMap.ID)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *SsoLdapGroupMapResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to read LDAP group mapping",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var state SsoLdapGroupMapResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.ID.ValueString() == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	// A 404 means the LDAP configuration is gone, which deletes its mappings too.
	groupMap, err := r.findSsoLdapGroupMap(state.LdapConfigID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err == infisical.ErrNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Error reading LDAP group mapping",
			"Couldn't read LDAP group mapping from Infisical, unexpected error: "+err.Error(),
		)
		return
	}

	if !strings.EqualFold(state.LdapGroupCN.ValueString(), groupMap.LdapGroupCN) {
		state.LdapGroupCN = types.StringValue(groupMap.LdapGroupCN)
	}
	state.GroupSlug = types.StringValue(groupMap.Group.Slug)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *SsoLdapGroupMapResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
	// ldap_config_id, ldap_group_cn and group_slug all require replacement; Update is never called.
}

func (r *SsoLdapGroupMapResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to delete LDAP group mapping",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var state SsoLdapGroupMapResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteLdapGroupMap(infisical.DeleteLdapGroupMapRequest{
		LdapConfigID: state.LdapConfigID.ValueString(),
		GroupMapID:   state.ID.ValueString(),
	})
	if err != nil && err != infisical.ErrNotFound {
		resp.Diagnostics.AddError(
			"Error deleting LDAP group mapping",
			"Couldn't delete LDAP group mapping, unexpected error: "+err.Error(),
		)
	}
}

func (r *SsoLdapGroupMapResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to import LDAP group mapping",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	const invalidID = "Import ID must be '<ldap-config-id>,<group-map-id>', both UUIDs"
	parts := strings.Split(req.ID, ",")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid import ID", invalidID)
		return
	}
	for _, id := range parts {
		if _, err := uuid.ParseUUID(id); err != nil {
			resp.Diagnostics.AddError("Invalid import ID", invalidID)
			return
		}
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("ldap_config_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
