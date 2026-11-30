package resource

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	infisical "terraform-provider-infisical/internal/client"
	"terraform-provider-infisical/internal/pkg/customtypes"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	ssoSamlTestOrgID    = "8a1f2b3c-4d5e-4f60-9a7b-8c9d0e1f2a3b"
	ssoSamlTestConfigID = "1e2d3c4b-5a69-4788-9a0b-1c2d3e4f5a6b"
	ssoSamlTestSiteURL  = "https://app.infisical.com"
)

type fakeSamlConfig struct {
	ID                 string   `json:"id"`
	OrgID              string   `json:"orgId"`
	AuthProvider       string   `json:"authProvider"`
	IsActive           bool     `json:"isActive"`
	EntryPoint         string   `json:"entryPoint"`
	Issuer             string   `json:"issuer"`
	Cert               string   `json:"cert"`
	EnableGroupSync    bool     `json:"enableGroupSync"`
	MfaSignalAttribute *string  `json:"mfaSignalAttribute"`
	MfaAuthnContexts   []string `json:"mfaAuthnContexts"`
	MfaAttributeValues []string `json:"mfaAttributeValues"`
}

type fakeSamlBackend struct {
	t                 *testing.T
	config            *fakeSamlConfig
	otherMethodActive bool
	requests          int
	bodies            []map[string]any
}

func newFakeSamlBackend(t *testing.T) *fakeSamlBackend {
	return &fakeSamlBackend{t: t}
}

func (b *fakeSamlBackend) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		b.t.Error(err)
	}
}

func (b *fakeSamlBackend) apiError(w http.ResponseWriter, status int, message string) {
	b.writeJSON(w, status, map[string]any{"statusCode": status, "message": message})
}

func (b *fakeSamlBackend) sanitized() map[string]any {
	return map[string]any{
		"id":                 b.config.ID,
		"orgId":              b.config.OrgID,
		"isActive":           b.config.IsActive,
		"authProvider":       b.config.AuthProvider,
		"mfaSignalAttribute": b.config.MfaSignalAttribute,
		"mfaAuthnContexts":   b.config.MfaAuthnContexts,
		"mfaAttributeValues": b.config.MfaAttributeValues,
	}
}

func (b *fakeSamlBackend) readBody(r *http.Request) map[string]any {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		b.t.Fatalf("request body is not JSON: %v", err)
	}
	b.bodies = append(b.bodies, body)
	return body
}

func (b *fakeSamlBackend) apply(body map[string]any) {
	trimmed := func(key string) (string, bool) {
		value, ok := body[key].(string)
		return strings.TrimSpace(value), ok
	}
	trimmedList := func(key string) ([]string, bool) {
		value, ok := body[key]
		if !ok {
			return nil, false
		}
		items, _ := value.([]any)
		if items == nil {
			return nil, true
		}
		list := make([]string, 0, len(items))
		for _, item := range items {
			text, _ := item.(string)
			list = append(list, strings.TrimSpace(text))
		}
		return list, true
	}

	if value, ok := trimmed("authProvider"); ok {
		b.config.AuthProvider = value
	}
	if value, ok := body["isActive"].(bool); ok {
		b.config.IsActive = value
	}
	if value, ok := trimmed("entryPoint"); ok {
		b.config.EntryPoint = value
	}
	if value, ok := trimmed("issuer"); ok {
		b.config.Issuer = value
	}
	if value, ok := trimmed("cert"); ok {
		b.config.Cert = value
	}
	if value, ok := body["enableGroupSync"].(bool); ok {
		b.config.EnableGroupSync = value
	}
	if raw, ok := body["mfaSignalAttribute"]; ok {
		if value, isString := raw.(string); isString {
			value = strings.TrimSpace(value)
			b.config.MfaSignalAttribute = &value
		} else {
			b.config.MfaSignalAttribute = nil
		}
	}
	if value, ok := trimmedList("mfaAuthnContexts"); ok {
		b.config.MfaAuthnContexts = value
	}
	if value, ok := trimmedList("mfaAttributeValues"); ok {
		b.config.MfaAttributeValues = value
	}
}

func (b *fakeSamlBackend) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/sso/saml/config", func(w http.ResponseWriter, r *http.Request) {
		b.requests++
		switch r.Method {
		case http.MethodGet:
			if b.config == nil {
				b.apiError(w, http.StatusNotFound, "SAML configuration for organization with ID '"+ssoSamlTestOrgID+"' not found")
				return
			}
			b.writeJSON(w, http.StatusOK, map[string]any{
				"id":                 b.config.ID,
				"organization":       b.config.OrgID,
				"orgId":              b.config.OrgID,
				"authProvider":       b.config.AuthProvider,
				"isActive":           b.config.IsActive,
				"entryPoint":         b.config.EntryPoint,
				"issuer":             b.config.Issuer,
				"cert":               b.config.Cert,
				"lastUsed":           nil,
				"enableGroupSync":    b.config.EnableGroupSync,
				"mfaSignalAttribute": b.config.MfaSignalAttribute,
				"mfaAuthnContexts":   b.config.MfaAuthnContexts,
				"mfaAttributeValues": b.config.MfaAttributeValues,
				"acsUrl":             ssoSamlTestSiteURL + "/api/v1/sso/saml2/" + b.config.ID,
				"spEntityId":         ssoSamlTestSiteURL,
			})
		case http.MethodPost:
			body := b.readBody(r)
			if b.config != nil {
				b.apiError(w, http.StatusConflict, "A SAML configuration already exists for organization with ID '"+ssoSamlTestOrgID+"'.")
				return
			}
			if active, _ := body["isActive"].(bool); active && b.otherMethodActive {
				b.apiError(w, http.StatusConflict, "Cannot activate SAML SSO because OIDC SSO is active for this organization. Deactivate OIDC SSO first.")
				return
			}
			b.config = &fakeSamlConfig{ID: ssoSamlTestConfigID, OrgID: ssoSamlTestOrgID}
			b.apply(body)
			b.writeJSON(w, http.StatusOK, b.sanitized())
		case http.MethodPatch:
			body := b.readBody(r)
			if b.config == nil {
				b.apiError(w, http.StatusNotFound, "SAML configuration for organization with ID '"+ssoSamlTestOrgID+"' not found")
				return
			}
			b.apply(body)
			b.writeJSON(w, http.StatusOK, b.sanitized())
		case http.MethodDelete:
			if b.config == nil {
				b.apiError(w, http.StatusNotFound, "SAML configuration for organization with ID '"+ssoSamlTestOrgID+"' not found")
				return
			}
			response := b.sanitized()
			b.config = nil
			b.writeJSON(w, http.StatusOK, response)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	return mux
}

func newSsoSamlTestResource(t *testing.T, backend *fakeSamlBackend) *SsoSamlResource {
	t.Helper()
	server := httptest.NewServer(backend.handler())
	t.Cleanup(server.Close)
	return &SsoSamlResource{client: &infisical.Client{Config: infisical.Config{
		HttpClient:            resty.New().SetBaseURL(server.URL),
		IsMachineIdentityAuth: true,
	}}}
}

func ssoSamlTestSchema(t *testing.T) schema.Schema {
	t.Helper()
	var resp resource.SchemaResponse
	NewSsoSamlResource().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", resp.Diagnostics)
	}
	return resp.Schema
}

func ssoSamlStringSet(t *testing.T, values ...string) types.Set {
	t.Helper()
	set, diags := types.SetValueFrom(context.Background(), types.StringType, values)
	if diags.HasError() {
		t.Fatal(diags)
	}
	return set
}

// ssoSamlBaseModel is an Okta configuration with the schema defaults and no MFA settings.
func ssoSamlBaseModel() SsoSamlResourceModel {
	return SsoSamlResourceModel{
		ID:                 types.StringUnknown(),
		AuthProvider:       types.StringValue("okta-saml"),
		IdpEntryPoint:      customtypes.NewTrimmedStringValue("https://example.okta.com/app/infisical/exk123/sso/saml"),
		SpIssuer:           customtypes.NewTrimmedStringValue("http://www.okta.com/exk123"),
		IdpCert:            customtypes.NewTrimmedStringValue("-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----"),
		IsActive:           types.BoolValue(false),
		EnableGroupSync:    types.BoolValue(false),
		MfaSignalAttribute: customtypes.NewTrimmedStringNull(),
		MfaAuthnContexts:   types.SetNull(types.StringType),
		MfaAttributeValues: types.SetNull(types.StringType),
		AcsURL:             types.StringUnknown(),
		SpEntityID:         types.StringUnknown(),
	}
}

func ssoSamlPlan(t *testing.T, s schema.Schema, model SsoSamlResourceModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: s}
	if diags := plan.Set(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	return plan
}

// ssoSamlConfig is the configuration the user wrote: computed attributes are null in it.
func ssoSamlConfig(t *testing.T, s schema.Schema, model SsoSamlResourceModel) tfsdk.Config {
	t.Helper()
	model.ID, model.AcsURL, model.SpEntityID = types.StringNull(), types.StringNull(), types.StringNull()
	state := tfsdk.State{Schema: s}
	if diags := state.Set(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	return tfsdk.Config{Schema: s, Raw: state.Raw}
}

func ssoSamlState(t *testing.T, s schema.Schema, model SsoSamlResourceModel) tfsdk.State {
	t.Helper()
	state := tfsdk.State{Schema: s}
	if diags := state.Set(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	return state
}

func ssoSamlModel(t *testing.T, state tfsdk.State) SsoSamlResourceModel {
	t.Helper()
	var model SsoSamlResourceModel
	if diags := state.Get(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	return model
}

func createSsoSaml(r *SsoSamlResource, plan tfsdk.Plan) resource.CreateResponse {
	resp := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}}
	r.Create(context.Background(), resource.CreateRequest{Plan: plan}, &resp)
	return resp
}

func mustCreateSsoSaml(t *testing.T, r *SsoSamlResource, s schema.Schema, model SsoSamlResourceModel) tfsdk.State {
	t.Helper()
	resp := createSsoSaml(r, ssoSamlPlan(t, s, model))
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return resp.State
}

func updateSsoSaml(t *testing.T, r *SsoSamlResource, state tfsdk.State, model SsoSamlResourceModel) resource.UpdateResponse {
	t.Helper()
	current := ssoSamlModel(t, state)
	model.ID, model.AcsURL, model.SpEntityID = current.ID, current.AcsURL, current.SpEntityID
	resp := resource.UpdateResponse{State: state}
	r.Update(context.Background(), resource.UpdateRequest{State: state, Plan: ssoSamlPlan(t, ssoSamlTestSchema(t), model)}, &resp)
	return resp
}

func readSsoSaml(r *SsoSamlResource, state tfsdk.State) resource.ReadResponse {
	resp := resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)
	return resp
}

func importSsoSaml(r *SsoSamlResource, s schema.Schema, id string) resource.ImportStateResponse {
	ctx := context.Background()
	resp := resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: id}, &resp)
	return resp
}

func TestSsoSamlLifecycle(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)

	model := ssoSamlBaseModel()
	model.IsActive = types.BoolValue(true)
	state := mustCreateSsoSaml(t, r, s, model)

	created := ssoSamlModel(t, state)
	if created.ID.ValueString() != ssoSamlTestConfigID {
		t.Errorf("expected id %s, got %s", ssoSamlTestConfigID, created.ID.ValueString())
	}
	if created.AcsURL.ValueString() != ssoSamlTestSiteURL+"/api/v1/sso/saml2/"+ssoSamlTestConfigID {
		t.Errorf("unexpected acs_url: %s", created.AcsURL.ValueString())
	}
	if created.SpEntityID.ValueString() != ssoSamlTestSiteURL {
		t.Errorf("unexpected sp_entity_id: %s", created.SpEntityID.ValueString())
	}
	if !created.IsActive.ValueBool() || created.AuthProvider.ValueString() != "okta-saml" ||
		!created.IdpEntryPoint.Equal(model.IdpEntryPoint) || !created.SpIssuer.Equal(model.SpIssuer) || !created.IdpCert.Equal(model.IdpCert) {
		t.Errorf("unexpected state after create: %+v", created)
	}
	if !created.MfaSignalAttribute.IsNull() || !created.MfaAuthnContexts.IsNull() || !created.MfaAttributeValues.IsNull() {
		t.Errorf("expected unset MFA attributes to stay null, got %+v", created)
	}

	readResp := readSsoSaml(r, state)
	if readResp.Diagnostics.HasError() {
		t.Fatal(readResp.Diagnostics)
	}
	if refreshed := ssoSamlModel(t, readResp.State); !reflect.DeepEqual(refreshed, created) {
		t.Errorf("expected no drift after a refresh:\n got: %+v\nwant: %+v", refreshed, created)
	}

	update := ssoSamlBaseModel()
	update.IsActive = types.BoolValue(true)
	update.SpIssuer = customtypes.NewTrimmedStringValue("http://www.okta.com/exk456")
	updateResp := updateSsoSaml(t, r, state, update)
	if updateResp.Diagnostics.HasError() {
		t.Fatal(updateResp.Diagnostics)
	}
	if updated := ssoSamlModel(t, updateResp.State); updated.SpIssuer.ValueString() != "http://www.okta.com/exk456" || updated.ID.ValueString() != ssoSamlTestConfigID {
		t.Errorf("unexpected state after update: %+v", updated)
	}

	var deleteResp resource.DeleteResponse
	r.Delete(context.Background(), resource.DeleteRequest{State: updateResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatal(deleteResp.Diagnostics)
	}
	if backend.config != nil {
		t.Error("expected delete to remove the config")
	}
}

func TestSsoSamlCreateRequestBody(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)

	mustCreateSsoSaml(t, r, s, ssoSamlBaseModel())

	want := map[string]any{
		"authProvider":       "okta-saml",
		"isActive":           false,
		"entryPoint":         "https://example.okta.com/app/infisical/exk123/sso/saml",
		"issuer":             "http://www.okta.com/exk123",
		"cert":               "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----",
		"enableGroupSync":    false,
		"mfaSignalAttribute": nil,
		"mfaAuthnContexts":   nil,
		"mfaAttributeValues": nil,
	}
	if !reflect.DeepEqual(backend.bodies[0], want) {
		t.Errorf("unexpected create body:\n got: %v\nwant: %v", backend.bodies[0], want)
	}
}

func TestSsoSamlUpdateSendsFullConfigAndClearsMfa(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)

	model := ssoSamlBaseModel()
	model.AuthProvider = types.StringValue("google-saml")
	model.EnableGroupSync = types.BoolValue(true)
	model.MfaSignalAttribute = customtypes.NewTrimmedStringValue("session.amr")
	model.MfaAuthnContexts = ssoSamlStringSet(t, "ctx-a", "ctx-b")
	model.MfaAttributeValues = ssoSamlStringSet(t, "swk")
	state := mustCreateSsoSaml(t, r, s, model)

	created := ssoSamlModel(t, state)
	if created.MfaSignalAttribute.ValueString() != "session.amr" ||
		!created.MfaAuthnContexts.Equal(ssoSamlStringSet(t, "ctx-a", "ctx-b")) ||
		!created.MfaAttributeValues.Equal(ssoSamlStringSet(t, "swk")) || !created.EnableGroupSync.ValueBool() {
		t.Errorf("unexpected state after create: %+v", created)
	}

	update := model
	update.EnableGroupSync = types.BoolValue(false)
	update.MfaSignalAttribute = customtypes.NewTrimmedStringNull()
	update.MfaAuthnContexts = types.SetNull(types.StringType)
	update.MfaAttributeValues = types.SetNull(types.StringType)
	updateResp := updateSsoSaml(t, r, state, update)
	if updateResp.Diagnostics.HasError() {
		t.Fatal(updateResp.Diagnostics)
	}

	patch := backend.bodies[len(backend.bodies)-1]
	if len(patch) != 9 {
		t.Errorf("expected the update to send all 9 fields, got %d: %v", len(patch), patch)
	}
	for _, key := range []string{"mfaSignalAttribute", "mfaAuthnContexts", "mfaAttributeValues"} {
		if value, ok := patch[key]; !ok || value != nil {
			t.Errorf("expected %s to be sent as null, got %v (present: %v)", key, value, ok)
		}
	}
	if value, ok := patch["enableGroupSync"]; !ok || value != false {
		t.Errorf("expected enableGroupSync to be sent as false, got %v (present: %v)", value, ok)
	}

	updated := ssoSamlModel(t, updateResp.State)
	if !updated.MfaSignalAttribute.IsNull() || !updated.MfaAuthnContexts.IsNull() || !updated.MfaAttributeValues.IsNull() || updated.EnableGroupSync.ValueBool() {
		t.Errorf("expected the MFA attributes and group sync to be cleared, got %+v", updated)
	}
	if backend.config.MfaSignalAttribute != nil || backend.config.MfaAuthnContexts != nil || backend.config.MfaAttributeValues != nil {
		t.Errorf("expected the backend to clear the MFA fields, got %+v", backend.config)
	}
}

func TestSsoSamlReadEmptyMfaListsAsNull(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)

	state := mustCreateSsoSaml(t, r, s, ssoSamlBaseModel())
	backend.config.MfaAuthnContexts = []string{}
	backend.config.MfaAttributeValues = []string{}

	readResp := readSsoSaml(r, state)
	if readResp.Diagnostics.HasError() {
		t.Fatal(readResp.Diagnostics)
	}
	refreshed := ssoSamlModel(t, readResp.State)
	if !refreshed.MfaAuthnContexts.IsNull() || !refreshed.MfaAttributeValues.IsNull() {
		t.Errorf("expected empty MFA lists to read back as null, got %+v", refreshed)
	}
}

func TestSsoSamlTrimmedFieldsMatchPlan(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)

	model := ssoSamlBaseModel()
	model.IdpCert = customtypes.NewTrimmedStringValue("-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n")
	model.IdpEntryPoint = customtypes.NewTrimmedStringValue("https://example.okta.com/sso \n")
	model.SpIssuer = customtypes.NewTrimmedStringValue(" http://www.okta.com/exk123")
	model.MfaSignalAttribute = customtypes.NewTrimmedStringValue("session.amr\n")
	state := mustCreateSsoSaml(t, r, s, model)

	if strings.HasSuffix(backend.config.Cert, "\n") {
		t.Fatal("expected the fake backend to trim the certificate like the API")
	}

	created := ssoSamlModel(t, state)
	ctx := context.Background()
	for name, pair := range map[string][2]customtypes.TrimmedStringValue{
		"idp_cert":             {model.IdpCert, created.IdpCert},
		"idp_entry_point":      {model.IdpEntryPoint, created.IdpEntryPoint},
		"sp_issuer":            {model.SpIssuer, created.SpIssuer},
		"mfa_signal_attribute": {model.MfaSignalAttribute, created.MfaSignalAttribute},
	} {
		equal, diags := pair[0].StringSemanticEquals(ctx, pair[1])
		if diags.HasError() {
			t.Fatal(diags)
		}
		if !equal {
			t.Errorf("%s: planned %q and stored %q must be semantically equal", name, pair[0].ValueString(), pair[1].ValueString())
		}
	}
}

func TestSsoSamlCreateAlreadyExists(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)
	backend.config = &fakeSamlConfig{ID: ssoSamlTestConfigID, OrgID: ssoSamlTestOrgID, AuthProvider: "okta-saml"}

	resp := createSsoSaml(r, ssoSamlPlan(t, s, ssoSamlBaseModel()))
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error when a SAML config already exists")
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "already exists") || !strings.Contains(detail, "terraform import") {
		t.Errorf("expected the API message and the import hint, got: %s", detail)
	}
}

func TestSsoSamlCreateWhileOtherMethodActive(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	backend.otherMethodActive = true
	r := newSsoSamlTestResource(t, backend)

	model := ssoSamlBaseModel()
	model.IsActive = types.BoolValue(true)
	resp := createSsoSaml(r, ssoSamlPlan(t, s, model))
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error while another SSO method is active")
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "OIDC SSO is active") || !strings.Contains(detail, "is_active = false") {
		t.Errorf("expected the API message and the deactivate hint, got: %s", detail)
	}

	// An inactive config is allowed next to another active method.
	model.IsActive = types.BoolValue(false)
	if resp := createSsoSaml(r, ssoSamlPlan(t, s, model)); resp.Diagnostics.HasError() {
		t.Fatalf("expected an inactive config to be created, got: %v", resp.Diagnostics)
	}
}

func TestSsoSamlReadDropsDeletedConfig(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)

	state := mustCreateSsoSaml(t, r, s, ssoSamlBaseModel())
	backend.config = nil

	resp := readSsoSaml(r, state)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Error("expected a 404 to remove the resource from state")
	}
}

func TestSsoSamlReadEmptyID(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)

	model := ssoSamlBaseModel()
	model.ID, model.AcsURL, model.SpEntityID = types.StringValue(""), types.StringNull(), types.StringNull()
	resp := readSsoSaml(r, ssoSamlState(t, s, model))
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Error("expected an empty ID to remove the resource from state")
	}
	if backend.requests != 0 {
		t.Errorf("expected no API call for an empty ID, got %d", backend.requests)
	}
}

func TestSsoSamlReadRejectsOtherConfig(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)

	state := mustCreateSsoSaml(t, r, s, ssoSamlBaseModel())
	backend.config.ID = "00000000-0000-4000-8000-000000000000"

	resp := readSsoSaml(r, state)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error when the API returns another config")
	}
	if !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "terraform state rm") {
		t.Errorf("expected the state rm hint, got: %s", resp.Diagnostics.Errors()[0].Detail())
	}
}

func TestSsoSamlUpdateDeletedConfig(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)

	state := mustCreateSsoSaml(t, r, s, ssoSamlBaseModel())
	backend.config = nil

	resp := updateSsoSaml(t, r, state, ssoSamlBaseModel())
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error when the config was deleted outside Terraform")
	}
	if !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "no longer exists") {
		t.Errorf("unexpected error: %s", resp.Diagnostics.Errors()[0].Detail())
	}
}

func TestSsoSamlDeleteNotFound(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)

	state := mustCreateSsoSaml(t, r, s, ssoSamlBaseModel())
	backend.config = nil

	var resp resource.DeleteResponse
	r.Delete(context.Background(), resource.DeleteRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Errorf("expected a 404 on delete to count as success, got: %v", resp.Diagnostics)
	}
}

func TestSsoSamlImport(t *testing.T) {
	s := ssoSamlTestSchema(t)
	backend := newFakeSamlBackend(t)
	r := newSsoSamlTestResource(t, backend)

	model := ssoSamlBaseModel()
	model.MfaAuthnContexts = ssoSamlStringSet(t, "ctx-a")
	created := ssoSamlModel(t, mustCreateSsoSaml(t, r, s, model))

	resp := importSsoSaml(r, s, ssoSamlTestOrgID)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if imported := ssoSamlModel(t, resp.State); !reflect.DeepEqual(imported, created) {
		t.Errorf("expected import to produce the same state as create:\n got: %+v\nwant: %+v", imported, created)
	}
}

func TestSsoSamlImportErrors(t *testing.T) {
	s := ssoSamlTestSchema(t)

	cases := map[string]struct {
		id        string
		hasConfig bool
		want      string
	}{
		"not a UUID":         {id: "my-org", hasConfig: true, want: "must be the ID of the organization"},
		"other organization": {id: "00000000-0000-4000-8000-000000000000", hasConfig: true, want: "belongs to organization " + ssoSamlTestOrgID},
		"no config":          {id: ssoSamlTestOrgID, hasConfig: false, want: "has no SAML configuration"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			backend := newFakeSamlBackend(t)
			r := newSsoSamlTestResource(t, backend)
			if tc.hasConfig {
				mustCreateSsoSaml(t, r, s, ssoSamlBaseModel())
			}

			resp := importSsoSaml(r, s, tc.id)
			if !resp.Diagnostics.HasError() {
				t.Fatal("expected an import error")
			}
			if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, tc.want) {
				t.Errorf("expected %q in the error, got: %s", tc.want, detail)
			}
		})
	}
}

func TestSsoSamlValidateGroupSync(t *testing.T) {
	s := ssoSamlTestSchema(t)
	r := &SsoSamlResource{}

	cases := map[string]struct {
		provider  string
		groupSync bool
		wantError bool
	}{
		"okta with group sync":   {provider: "okta-saml", groupSync: true, wantError: true},
		"google with group sync": {provider: "google-saml", groupSync: true, wantError: false},
		"okta without":           {provider: "okta-saml", groupSync: false, wantError: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			model := ssoSamlBaseModel()
			model.AuthProvider = types.StringValue(tc.provider)
			model.EnableGroupSync = types.BoolValue(tc.groupSync)

			var resp resource.ValidateConfigResponse
			r.ValidateConfig(context.Background(), resource.ValidateConfigRequest{Config: ssoSamlConfig(t, s, model)}, &resp)
			if resp.Diagnostics.HasError() != tc.wantError {
				t.Errorf("expected error: %v, got: %v", tc.wantError, resp.Diagnostics)
			}
		})
	}
}
