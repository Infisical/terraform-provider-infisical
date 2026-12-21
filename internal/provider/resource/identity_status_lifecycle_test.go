package resource

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	infisical "terraform-provider-infisical/internal/client"
	tfpkg "terraform-provider-infisical/internal/pkg/terraform"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	testStatusIdentityID = "11111111-1111-4111-8111-111111111111"
	testStatusProjectID  = "p1"
)

type fakeIdentityStatusBackend struct {
	t                 *testing.T
	disabled          bool
	ownedByOtherOrg   bool
	noStatusRoute     bool
	updateFails       bool
	rolesFail         bool
	enableFails       bool
	calls             []string
	statusBodies      []string
	updateHadDisabled bool
}

func (b *fakeIdentityStatusBackend) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		b.t.Error(err)
	}
}

func (b *fakeIdentityStatusBackend) apiError(w http.ResponseWriter, status int, message string) {
	b.writeJSON(w, status, map[string]any{"statusCode": status, "message": message})
}

func (b *fakeIdentityStatusBackend) identity() map[string]any {
	return map[string]any{
		"id":                  testStatusIdentityID,
		"name":                "ci",
		"orgId":               "o1",
		"projectId":           testStatusProjectID,
		"hasDeleteProtection": false,
		"isDisabled":          b.disabled,
		"authMethods":         []string{},
		"metadata":            []any{},
	}
}

func (b *fakeIdentityStatusBackend) status(w http.ResponseWriter, r *http.Request) {
	if b.noStatusRoute {
		b.apiError(w, http.StatusNotFound, "Route "+r.Method+":"+r.URL.Path+" not found")
		return
	}
	var raw json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		b.apiError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	b.statusBodies = append(b.statusBodies, string(raw))
	var body struct {
		IsDisabled *bool `json:"isDisabled"`
	}
	if err := json.Unmarshal(raw, &body); err != nil || body.IsDisabled == nil {
		b.apiError(w, http.StatusUnprocessableEntity, "isDisabled: Required")
		return
	}
	if b.ownedByOtherOrg {
		b.apiError(w, http.StatusBadRequest, "Machine identity 'ci' belongs to another organization. Only the organization that owns it can disable or enable it.")
		return
	}
	if b.enableFails && !*body.IsDisabled {
		b.apiError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}
	b.disabled = *body.IsDisabled
	// The status response has no authMethods or metadata.
	identity := b.identity()
	delete(identity, "authMethods")
	delete(identity, "metadata")
	b.writeJSON(w, http.StatusOK, map[string]any{"identity": identity})
}

func (b *fakeIdentityStatusBackend) update(w http.ResponseWriter, r *http.Request) {
	var body map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		b.apiError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	_, b.updateHadDisabled = body["isDisabled"]
	if b.updateFails {
		b.apiError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}
	b.writeJSON(w, http.StatusOK, map[string]any{"identity": b.identity()})
}

func (b *fakeIdentityStatusBackend) handler() http.Handler {
	mux := http.NewServeMux()
	record := func(name string, next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b.calls = append(b.calls, name)
			next(w, r)
		}
	}

	mux.HandleFunc("PATCH /api/v1/identities/{id}/status", record("status", b.status))
	mux.HandleFunc("PATCH /api/v1/identities/{id}", record("update", b.update))
	mux.HandleFunc("PATCH /api/v1/projects/{projectId}/identities/{id}/status", record("status", b.status))
	mux.HandleFunc("PATCH /api/v1/projects/{projectId}/identities/{id}", record("update", b.update))
	mux.HandleFunc("PATCH /api/v1/projects/{projectId}/memberships/identities/{id}", record("roles", func(w http.ResponseWriter, _ *http.Request) {
		if b.rolesFail {
			b.apiError(w, http.StatusInternalServerError, "Something went wrong")
			return
		}
		b.writeJSON(w, http.StatusOK, map[string]any{})
	}))
	mux.HandleFunc("GET /api/v1/projects/{projectId}/memberships/identities/{id}", record("membership", func(w http.ResponseWriter, _ *http.Request) {
		b.writeJSON(w, http.StatusOK, map[string]any{"identityMembership": map[string]any{
			"roles": []map[string]any{{"id": "r1", "role": "member", "isTemporary": false}},
		}})
	}))
	return mux
}

func (b *fakeIdentityStatusBackend) client() *infisical.Client {
	server := httptest.NewServer(b.handler())
	b.t.Cleanup(server.Close)
	return &infisical.Client{Config: infisical.Config{
		HttpClient:            resty.New().SetBaseURL(server.URL),
		IsMachineIdentityAuth: true,
	}}
}

func resourceSchema(t *testing.T, r resource.Resource) schema.Schema {
	t.Helper()
	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", resp.Diagnostics)
	}
	return resp.Schema
}

func orgIdentityModel(isDisabled bool) IdentityResourceModel {
	return IdentityResourceModel{
		ID:                  types.StringValue(testStatusIdentityID),
		Name:                types.StringValue("ci"),
		HasDeleteProtection: types.BoolValue(false),
		IsDisabled:          types.BoolValue(isDisabled),
		AuthModes:           types.ListNull(types.StringType),
		Role:                types.StringValue("member"),
		OrgID:               types.StringValue("o1"),
	}
}

// updateOrgIdentity runs Update from a state with stateDisabled to a plan with planDisabled.
// The plan renames the identity, so the identity update PATCH always has something to send.
func updateOrgIdentity(t *testing.T, backend *fakeIdentityStatusBackend, stateDisabled, planDisabled bool) resource.UpdateResponse {
	t.Helper()
	r := &IdentityResource{client: backend.client()}
	s := resourceSchema(t, r)

	state := tfsdk.State{Schema: s}
	if diags := state.Set(context.Background(), orgIdentityModel(stateDisabled)); diags.HasError() {
		t.Fatal(diags)
	}
	planModel := orgIdentityModel(planDisabled)
	planModel.Name = types.StringValue("ci-renamed")
	plan := tfsdk.Plan{Schema: s}
	if diags := plan.Set(context.Background(), planModel); diags.HasError() {
		t.Fatal(diags)
	}

	resp := resource.UpdateResponse{State: tfsdk.State{Schema: s}}
	r.Update(context.Background(), resource.UpdateRequest{Plan: plan, State: state}, &resp)
	return resp
}

func stateIsDisabled(t *testing.T, state tfsdk.State) types.Bool {
	t.Helper()
	if state.Raw.IsNull() {
		t.Fatal("expected state to be set")
	}
	var model IdentityResourceModel
	if diags := state.Get(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	return model.IsDisabled
}

func assertCalls(t *testing.T, backend *fakeIdentityStatusBackend, want ...string) {
	t.Helper()
	if strings.Join(backend.calls, ",") != strings.Join(want, ",") {
		t.Errorf("expected calls %v, got %v", want, backend.calls)
	}
}

func TestIdentityUpdateDisablesThroughStatusEndpoint(t *testing.T) {
	backend := &fakeIdentityStatusBackend{t: t}

	resp := updateOrgIdentity(t, backend, false, true)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}

	assertCalls(t, backend, "status", "update")
	if len(backend.statusBodies) != 1 || backend.statusBodies[0] != `{"isDisabled":true}` {
		t.Errorf("expected status body {\"isDisabled\":true}, got %v", backend.statusBodies)
	}
	if backend.updateHadDisabled {
		t.Error("the identity update PATCH must not carry isDisabled")
	}
	if got := stateIsDisabled(t, resp.State); !got.ValueBool() {
		t.Errorf("expected is_disabled true in state, got %s", got)
	}
}

func TestIdentityUpdateEnablesThroughStatusEndpoint(t *testing.T) {
	backend := &fakeIdentityStatusBackend{t: t, disabled: true}

	resp := updateOrgIdentity(t, backend, true, false)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}

	// Enabling runs after the identity update, so a failed update never leaves it enabled.
	assertCalls(t, backend, "update", "status")
	if len(backend.statusBodies) != 1 || backend.statusBodies[0] != `{"isDisabled":false}` {
		t.Errorf("expected status body {\"isDisabled\":false}, got %v", backend.statusBodies)
	}
	if got := stateIsDisabled(t, resp.State); got.ValueBool() {
		t.Errorf("expected is_disabled false in state, got %s", got)
	}
}

// An identity that another organization owns gets a 400 from the status endpoint even for an
// unchanged value, so an update that leaves is_disabled alone must not call it.
func TestIdentityUpdateSkipsStatusEndpointWhenUnchanged(t *testing.T) {
	backend := &fakeIdentityStatusBackend{t: t, disabled: true, ownedByOtherOrg: true}

	resp := updateOrgIdentity(t, backend, true, true)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}

	assertCalls(t, backend, "update")
}

func TestIdentityUpdateStopsWhenStatusIsRefused(t *testing.T) {
	backend := &fakeIdentityStatusBackend{t: t, ownedByOtherOrg: true}

	resp := updateOrgIdentity(t, backend, false, true)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error")
	}
	if detail := resp.Diagnostics[0].Detail(); !strings.Contains(detail, "belongs to another organization") {
		t.Errorf("expected the API message in the error, got %q", detail)
	}
	assertCalls(t, backend, "status")
}

func TestIdentityUpdateReportsMissingStatusRoute(t *testing.T) {
	backend := &fakeIdentityStatusBackend{t: t, noStatusRoute: true}

	resp := updateOrgIdentity(t, backend, false, true)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error")
	}
	if detail := resp.Diagnostics[0].Detail(); !strings.Contains(detail, "does not support disabling machine identities") {
		t.Errorf("expected the error to name the Infisical version, got %q", detail)
	}
	assertCalls(t, backend, "status")
}

// When the status call succeeds and the identity update fails, state keeps the new is_disabled,
// so the next plan does not offer the status change again.
func TestIdentityUpdateKeepsStatusWhenUpdateFails(t *testing.T) {
	backend := &fakeIdentityStatusBackend{t: t, updateFails: true}

	resp := updateOrgIdentity(t, backend, false, true)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error")
	}
	assertCalls(t, backend, "status", "update")

	var model IdentityResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	if !model.IsDisabled.ValueBool() {
		t.Error("expected is_disabled true in state after the status call succeeded")
	}
	if model.Name.ValueString() != "ci" {
		t.Errorf("expected the prior name in state, got %q", model.Name.ValueString())
	}
}

// When the identity update fails, the enable is never sent: the identity stays disabled with its old role.
func TestIdentityUpdateDoesNotEnableWhenUpdateFails(t *testing.T) {
	backend := &fakeIdentityStatusBackend{t: t, disabled: true, updateFails: true}

	resp := updateOrgIdentity(t, backend, true, false)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error")
	}
	assertCalls(t, backend, "update")
	if !backend.disabled {
		t.Error("expected the identity to stay disabled in Infisical")
	}
	if got := stateIsDisabled(t, resp.State); !got.ValueBool() {
		t.Errorf("expected is_disabled true in state, got %s", got)
	}
}

// When the enable itself fails, state keeps the update that landed and is_disabled stays true,
// so the next plan offers only the enable.
func TestIdentityUpdateKeepsWritesWhenEnableFails(t *testing.T) {
	backend := &fakeIdentityStatusBackend{t: t, disabled: true, enableFails: true}

	resp := updateOrgIdentity(t, backend, true, false)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error")
	}
	assertCalls(t, backend, "update", "status")

	var model IdentityResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	if !model.IsDisabled.ValueBool() {
		t.Error("expected is_disabled true in state after the enable failed")
	}
	if model.Name.ValueString() != "ci-renamed" {
		t.Errorf("expected the updated name in state, got %q", model.Name.ValueString())
	}
}

func projectScopedIdentityModel(isDisabled bool) ProjectScopedIdentityResourceModel {
	return ProjectScopedIdentityResourceModel{
		ID:                  types.StringValue(testStatusIdentityID),
		ProjectID:           types.StringValue(testStatusProjectID),
		Name:                types.StringValue("ci"),
		HasDeleteProtection: types.BoolValue(false),
		IsDisabled:          types.BoolValue(isDisabled),
		AuthMethods:         types.ListNull(types.StringType),
		Roles: []tfpkg.IdentityRole{{
			ID:                      types.StringValue("r1"),
			RoleSlug:                types.StringValue("member"),
			CustomRoleID:            types.StringNull(),
			IsTemporary:             types.BoolValue(false),
			TemporaryMode:           types.StringNull(),
			TemporaryRange:          types.StringNull(),
			TemporaryAccesStartTime: types.StringNull(),
			TemporaryAccessEndTime:  types.StringNull(),
		}},
	}
}

func TestProjectScopedIdentityUpdateDisablesThroughStatusEndpoint(t *testing.T) {
	backend := &fakeIdentityStatusBackend{t: t}
	r := &ProjectScopedIdentityResource{client: backend.client()}
	s := resourceSchema(t, r)

	state := tfsdk.State{Schema: s}
	if diags := state.Set(context.Background(), projectScopedIdentityModel(false)); diags.HasError() {
		t.Fatal(diags)
	}
	plan := tfsdk.Plan{Schema: s}
	if diags := plan.Set(context.Background(), projectScopedIdentityModel(true)); diags.HasError() {
		t.Fatal(diags)
	}

	resp := resource.UpdateResponse{State: tfsdk.State{Schema: s}}
	r.Update(context.Background(), resource.UpdateRequest{Plan: plan, State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}

	assertCalls(t, backend, "status", "update", "roles", "membership")
	if len(backend.statusBodies) != 1 || backend.statusBodies[0] != `{"isDisabled":true}` {
		t.Errorf("expected status body {\"isDisabled\":true}, got %v", backend.statusBodies)
	}
	if backend.updateHadDisabled {
		t.Error("the identity update PATCH must not carry isDisabled")
	}
	var model ProjectScopedIdentityResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	if !model.IsDisabled.ValueBool() {
		t.Error("expected is_disabled true in state")
	}
}

// updateProjectScopedIdentity runs Update from a state with stateDisabled to a plan with planDisabled.
func updateProjectScopedIdentity(t *testing.T, backend *fakeIdentityStatusBackend, stateDisabled, planDisabled bool) resource.UpdateResponse {
	t.Helper()
	r := &ProjectScopedIdentityResource{client: backend.client()}
	s := resourceSchema(t, r)

	state := tfsdk.State{Schema: s}
	if diags := state.Set(context.Background(), projectScopedIdentityModel(stateDisabled)); diags.HasError() {
		t.Fatal(diags)
	}
	plan := tfsdk.Plan{Schema: s}
	if diags := plan.Set(context.Background(), projectScopedIdentityModel(planDisabled)); diags.HasError() {
		t.Fatal(diags)
	}

	resp := resource.UpdateResponse{State: tfsdk.State{Schema: s}}
	r.Update(context.Background(), resource.UpdateRequest{Plan: plan, State: state}, &resp)
	return resp
}

func TestProjectScopedIdentityUpdateEnablesAfterRoles(t *testing.T) {
	backend := &fakeIdentityStatusBackend{t: t, disabled: true}

	resp := updateProjectScopedIdentity(t, backend, true, false)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}

	assertCalls(t, backend, "update", "roles", "membership", "status")
	var model ProjectScopedIdentityResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	if model.IsDisabled.ValueBool() {
		t.Error("expected is_disabled false in state")
	}
}

// When the role write fails, the enable is never sent: the identity stays disabled with its old roles.
func TestProjectScopedIdentityUpdateDoesNotEnableWhenRolesFail(t *testing.T) {
	backend := &fakeIdentityStatusBackend{t: t, disabled: true, rolesFail: true}

	resp := updateProjectScopedIdentity(t, backend, true, false)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error")
	}

	assertCalls(t, backend, "update", "roles", "membership")
	if !backend.disabled {
		t.Error("expected the identity to stay disabled in Infisical")
	}
	var model ProjectScopedIdentityResourceModel
	if diags := resp.State.Get(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	if !model.IsDisabled.ValueBool() {
		t.Error("expected is_disabled true in state")
	}
}

func TestIdentityIsDisabledForUpdate(t *testing.T) {
	for name, tc := range map[string]struct {
		plan, state types.Bool
		want        *bool
	}{
		"unchanged true":  {types.BoolValue(true), types.BoolValue(true), nil},
		"unchanged false": {types.BoolValue(false), types.BoolValue(false), nil},
		"disable":         {types.BoolValue(true), types.BoolValue(false), boolPtr(true)},
		"enable":          {types.BoolValue(false), types.BoolValue(true), boolPtr(false)},
		"null state":      {types.BoolValue(false), types.BoolNull(), boolPtr(false)},
		"unknown plan":    {types.BoolUnknown(), types.BoolValue(false), nil},
	} {
		t.Run(name, func(t *testing.T) {
			got := identityIsDisabledForUpdate(tc.plan, tc.state)
			if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
				t.Errorf("expected %v, got %v", fmtBoolPtr(tc.want), fmtBoolPtr(got))
			}
		})
	}
}

func fmtBoolPtr(v *bool) string {
	if v == nil {
		return "nil"
	}
	if *v {
		return "true"
	}
	return "false"
}
