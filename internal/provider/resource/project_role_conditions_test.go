package resource

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	infisical "terraform-provider-infisical/internal/client"
	pkg "terraform-provider-infisical/internal/pkg/modifiers"
	infisicaltf "terraform-provider-infisical/internal/pkg/terraform"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	testRoleProjectID   = "proj-1"
	testRoleProjectSlug = "proj-slug"
	testRoleID          = "role-1"
)

// Condition keys that Infisical keeps for a subject. The API parses each permission with a zod
// discriminated union on `subject` (ProjectPermissionV2Schema in project-permission-set.ts in Infisical
// core). Every condition schema there is a plain z.object, so zod drops keys that it doesn't know
// without an error. Only the subjects that these tests use are listed.
var fakeRoleConditionKeys = map[string][]string{
	// SecretConditionV2Schema.
	"secrets": {"environment", "secretPath", "secretName", "secretTags", "eventType"},
	// AppConnectionConditionSchema.
	"app-connections": {"connectionId"},
	// IdentityManagementConditionSchema.
	"identity": {"identityId", "assignableAction", "assignableRole", "assignableSubject"},
}

// Fake backend for the v2 project role routes. It stores the permissions it accepted and returns them
// in the same order, like the API does with packRules and unpackRules.
type fakeProjectRoleBackend struct {
	t           *testing.T
	mu          sync.Mutex
	role        *infisical.ProjectRole
	updateCalls int
}

func (b *fakeProjectRoleBackend) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		b.t.Error(err)
	}
}

// Mirrors the zod parse of the request body: unknown condition keys are dropped silently.
func (b *fakeProjectRoleBackend) parsePermissions(raw []map[string]any) []map[string]any {
	parsed := make([]map[string]any, 0, len(raw))
	for _, perm := range raw {
		out := map[string]any{"subject": perm["subject"], "action": perm["action"]}
		if inverted, ok := perm["inverted"].(bool); ok && inverted {
			out["inverted"] = true
		}
		if conditions, ok := perm["conditions"].(map[string]any); ok {
			subject, _ := perm["subject"].(string)
			kept := map[string]any{}
			for _, key := range fakeRoleConditionKeys[subject] {
				if value, ok := conditions[key]; ok {
					kept[key] = value
				}
			}
			out["conditions"] = kept
		}
		parsed = append(parsed, out)
	}
	return parsed
}

func (b *fakeProjectRoleBackend) handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/workspace/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != testRoleProjectID {
			b.writeJSON(w, http.StatusNotFound, map[string]any{"message": "Project not found"})
			return
		}
		b.writeJSON(w, http.StatusOK, map[string]any{"workspace": map[string]any{"id": testRoleProjectID, "slug": testRoleProjectSlug}})
	})

	mux.HandleFunc("POST /api/v2/workspace/{projectId}/roles", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Slug        string           `json:"slug"`
			Name        string           `json:"name"`
			Description string           `json:"description"`
			Permissions []map[string]any `json:"permissions"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			b.writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": err.Error()})
			return
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		b.role = &infisical.ProjectRole{
			ID:          testRoleID,
			Name:        body.Name,
			Description: body.Description,
			Slug:        body.Slug,
			ProjectID:   r.PathValue("projectId"),
			Permissions: b.parsePermissions(body.Permissions),
		}
		b.writeJSON(w, http.StatusOK, map[string]any{"role": b.roleJSON()})
	})

	mux.HandleFunc("PATCH /api/v2/workspace/{projectId}/roles/{roleId}", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Permissions []map[string]any `json:"permissions"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			b.writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": err.Error()})
			return
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.role == nil || r.PathValue("roleId") != b.role.ID {
			b.writeJSON(w, http.StatusNotFound, map[string]any{"message": "Role not found"})
			return
		}
		b.updateCalls++
		b.role.Permissions = b.parsePermissions(body.Permissions)
		b.writeJSON(w, http.StatusOK, map[string]any{"role": b.roleJSON()})
	})

	mux.HandleFunc("GET /api/v1/projects/roles/{roleId}", func(w http.ResponseWriter, r *http.Request) {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.role == nil || r.PathValue("roleId") != b.role.ID {
			b.writeJSON(w, http.StatusNotFound, map[string]any{"message": "Role not found"})
			return
		}
		b.writeJSON(w, http.StatusOK, map[string]any{"role": b.roleJSON()})
	})

	mux.HandleFunc("GET /api/v2/workspace/{projectId}/roles/slug/{slug}", func(w http.ResponseWriter, r *http.Request) {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.role == nil || r.PathValue("slug") != b.role.Slug {
			b.writeJSON(w, http.StatusNotFound, map[string]any{"message": "Role not found"})
			return
		}
		b.writeJSON(w, http.StatusOK, map[string]any{"role": b.roleJSON()})
	})

	return mux
}

func (b *fakeProjectRoleBackend) roleJSON() map[string]any {
	return map[string]any{
		"id":          b.role.ID,
		"name":        b.role.Name,
		"description": b.role.Description,
		"slug":        b.role.Slug,
		"projectId":   b.role.ProjectID,
		"permissions": b.role.Permissions,
	}
}

func newProjectRoleTestResource(t *testing.T) (*projectRoleResource, *fakeProjectRoleBackend) {
	t.Helper()
	backend := &fakeProjectRoleBackend{t: t}
	server := httptest.NewServer(backend.handler())
	t.Cleanup(server.Close)
	return &projectRoleResource{client: &infisical.Client{Config: infisical.Config{
		HttpClient:            resty.New().SetBaseURL(server.URL),
		IsMachineIdentityAuth: true,
	}}}, backend
}

func projectRoleTestSchema(t *testing.T) schema.Schema {
	t.Helper()
	var resp resource.SchemaResponse
	NewProjectRoleResource().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", resp.Diagnostics)
	}
	return resp.Schema
}

func projectRolePermission(t *testing.T, subject string, actions []string, conditions types.String) ProjectRolePermissionV2Entry {
	t.Helper()
	actionSet, diags := types.SetValueFrom(context.Background(), types.StringType, actions)
	if diags.HasError() {
		t.Fatal(diags)
	}
	// Run the schema's validator, so a test can't use conditions that Terraform would reject before
	// they reach the resource (it rejects JSON with newlines, such as a heredoc).
	validation := &validator.StringResponse{}
	infisicaltf.JsonStringValidator.ValidateString(context.Background(), validator.StringRequest{ConfigValue: conditions}, validation)
	if validation.Diagnostics.HasError() {
		t.Fatalf("Terraform would reject these conditions: %v", validation.Diagnostics)
	}
	return ProjectRolePermissionV2Entry{
		Action:     actionSet,
		Subject:    types.StringValue(subject),
		Inverted:   types.BoolValue(false),
		Conditions: conditions,
	}
}

func projectRolePlan(t *testing.T, s schema.Schema, id types.String, permissions ...ProjectRolePermissionV2Entry) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: s}
	if diags := plan.Set(context.Background(), &projectRoleResourceModel{
		Name:          types.StringValue("Deployers"),
		Description:   types.StringValue(""),
		Slug:          types.StringValue("deployers"),
		ProjectSlug:   types.StringNull(),
		ProjectID:     types.StringValue(testRoleProjectID),
		ID:            id,
		Permissions:   types.ListNull(permissionsObjectType),
		PermissionsV2: permissions,
	}); diags.HasError() {
		t.Fatal(diags)
	}
	return plan
}

func projectRoleModel(t *testing.T, state tfsdk.State) projectRoleResourceModel {
	t.Helper()
	var model projectRoleResourceModel
	if diags := state.Get(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	return model
}

func createProjectRole(t *testing.T, r *projectRoleResource, plan tfsdk.Plan) (tfsdk.State, diag.Diagnostics) {
	t.Helper()
	resp := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}}
	r.Create(context.Background(), resource.CreateRequest{Plan: plan}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return resp.State, resp.Diagnostics
}

func readProjectRole(t *testing.T, r *projectRoleResource, state tfsdk.State) tfsdk.State {
	t.Helper()
	resp := resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	// Read runs on every plan and refresh, so it must never add warnings.
	if resp.Diagnostics.WarningsCount() != 0 {
		t.Fatalf("Read returned warnings: %v", resp.Diagnostics)
	}
	return resp.State
}

func updateProjectRole(t *testing.T, r *projectRoleResource, plan tfsdk.Plan, state tfsdk.State) (tfsdk.State, diag.Diagnostics) {
	t.Helper()
	resp := resource.UpdateResponse{State: tfsdk.State{Schema: plan.Schema}}
	r.Update(context.Background(), resource.UpdateRequest{Plan: plan, State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return resp.State, resp.Diagnostics
}

// Runs the conditions plan modifier the way Terraform does on the next plan, and reports whether the
// plan would show a change for the attribute.
func conditionsPlanShowsChange(t *testing.T, config, state types.String) bool {
	t.Helper()
	req := planmodifier.StringRequest{
		Path:        path.Root("permissions_v2").AtListIndex(0).AtName("conditions"),
		ConfigValue: config,
		PlanValue:   config,
		StateValue:  state,
	}
	resp := planmodifier.StringResponse{PlanValue: req.PlanValue}
	pkg.JsonEquivalentModifier{}.PlanModifyString(context.Background(), req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return !resp.PlanValue.Equal(state)
}

// Conditions written on one line with spaces or another key order are valid JSON, but the API returns them
// compact with sorted keys.
// Before the fix, Read replaced the configured text with the compact JSON. The plan modifier has to keep
// the configured text (Terraform rejects a planned value that differs from the configuration for an
// attribute that isn't computed), so every plan showed a change.
func TestProjectRoleReadKeepsEquivalentConditionsText(t *testing.T) {
	s := projectRoleTestSchema(t)
	r, _ := newProjectRoleTestResource(t)

	configured := types.StringValue(`{ "secretPath": {"$glob": "/app/**"}, "environment": {"$eq": "dev"} }`)
	plan := projectRolePlan(t, s, types.StringUnknown(),
		projectRolePermission(t, "secrets", []string{"read"}, configured),
		projectRolePermission(t, "secrets", []string{"create", "edit"}, types.StringNull()),
	)

	state, diags := createProjectRole(t, r, plan)
	if diags.WarningsCount() != 0 {
		t.Fatalf("unexpected warnings: %v", diags)
	}

	refreshed := projectRoleModel(t, readProjectRole(t, r, state))
	if got := refreshed.PermissionsV2[0].Conditions; !got.Equal(configured) {
		t.Fatalf("Read replaced equivalent conditions: got %q, want %q", got.ValueString(), configured.ValueString())
	}
	if conditionsPlanShowsChange(t, configured, refreshed.PermissionsV2[0].Conditions) {
		t.Fatal("the next plan shows a change for conditions that Infisical stored as configured")
	}
	if !refreshed.PermissionsV2[1].Conditions.IsNull() {
		t.Fatalf("permission without conditions got %q", refreshed.PermissionsV2[1].Conditions.ValueString())
	}
}

// Read still reports real drift: a change made outside Terraform shows up in state.
func TestProjectRoleReadReportsChangedConditions(t *testing.T) {
	s := projectRoleTestSchema(t)
	r, backend := newProjectRoleTestResource(t)

	configured := types.StringValue(`{"environment":{"$eq":"dev"}}`)
	state, _ := createProjectRole(t, r, projectRolePlan(t, s, types.StringUnknown(),
		projectRolePermission(t, "secrets", []string{"read"}, configured)))

	backend.mu.Lock()
	backend.role.Permissions[0]["conditions"] = map[string]any{"environment": map[string]any{"$eq": "prod"}}
	backend.mu.Unlock()

	refreshed := projectRoleModel(t, readProjectRole(t, r, state))
	if got := refreshed.PermissionsV2[0].Conditions.ValueString(); got != `{"environment":{"$eq":"prod"}}` {
		t.Fatalf("Read hid drift: got %q", got)
	}
}

// The JSON in issue #348 on the secrets subject, where Infisical supports `environment`. It round-trips,
// so repeated refreshes and plans show no change, whether the configuration used jsonencode() (compact,
// sorted keys) or a hand-written string with spaces.
func TestProjectRoleIssueConditionsOnSecretsConverge(t *testing.T) {
	for name, configured := range map[string]types.String{
		"jsonencode":  types.StringValue(`{"environment":{"$eq":"dev"}}`),
		"with_spaces": types.StringValue(`{ "environment": { "$eq": "dev" } }`),
	} {
		t.Run(name, func(t *testing.T) {
			s := projectRoleTestSchema(t)
			r, backend := newProjectRoleTestResource(t)

			state, _ := createProjectRole(t, r, projectRolePlan(t, s, types.StringUnknown(),
				projectRolePermission(t, "secrets", []string{"read"}, configured)))

			for cycle := 0; cycle < 3; cycle++ {
				state = readProjectRole(t, r, state)
				if conditionsPlanShowsChange(t, configured, projectRoleModel(t, state).PermissionsV2[0].Conditions) {
					t.Fatalf("plan %d shows a change for %q", cycle, configured.ValueString())
				}
			}
			if backend.updateCalls != 0 {
				t.Fatalf("no update expected, got %d", backend.updateCalls)
			}
		})
	}
}

// When Infisical drops a condition key (here `environment`, which the identity subject doesn't support),
// the role is broader than configured. Read must not hide that: every plan keeps showing the change, and
// applying it again doesn't make it go away.
func TestProjectRoleDroppedConditionStaysVisible(t *testing.T) {
	s := projectRoleTestSchema(t)
	r, backend := newProjectRoleTestResource(t)

	configured := types.StringValue(`{ "environment": {"$eq": "dev"} }`)
	plan := projectRolePlan(t, s, types.StringUnknown(),
		projectRolePermission(t, "identity", []string{"read"}, configured))
	state, _ := createProjectRole(t, r, plan)

	for cycle := 0; cycle < 3; cycle++ {
		state = readProjectRole(t, r, state)
		stored := projectRoleModel(t, state).PermissionsV2[0].Conditions
		if stored.ValueString() != `{}` {
			t.Fatalf("cycle %d: state should hold what Infisical stored, got %q", cycle, stored.ValueString())
		}
		if !conditionsPlanShowsChange(t, configured, stored) {
			t.Fatalf("cycle %d: the plan hides that Infisical dropped the condition", cycle)
		}
		// Apply the plan again, like `terraform apply` would.
		state, _ = updateProjectRole(t, r, projectRolePlan(t, s, types.StringValue(testRoleID),
			projectRolePermission(t, "identity", []string{"read"}, configured)), state)
	}
	if backend.updateCalls != 3 {
		t.Fatalf("expected 3 updates, got %d", backend.updateCalls)
	}
}

// Import has no prior conditions text, so Read stores the API's compact JSON. A configuration that
// formats the JSON another way shows one change; after that apply, plans converge.
func TestProjectRoleImportConverges(t *testing.T) {
	ctx := context.Background()
	s := projectRoleTestSchema(t)
	r, backend := newProjectRoleTestResource(t)

	configured := types.StringValue(`{ "secretPath": {"$glob": "/app/**"}, "environment": {"$eq": "dev"} }`)
	// The role exists in Infisical before Terraform manages it.
	createProjectRole(t, r, projectRolePlan(t, s, types.StringUnknown(),
		projectRolePermission(t, "secrets", []string{"read"}, configured)))
	backend.mu.Lock()
	backend.role.Permissions = backend.parsePermissions([]map[string]any{{
		"subject": "secrets", "action": []any{"read"},
		"conditions": map[string]any{"environment": map[string]any{"$eq": "dev"}, "secretPath": map[string]any{"$glob": "/app/**"}},
	}})
	backend.mu.Unlock()

	importResp := resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: testRoleID}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatal(importResp.Diagnostics)
	}

	state := readProjectRole(t, r, importResp.State)
	imported := projectRoleModel(t, state)
	if got := imported.PermissionsV2[0].Conditions.ValueString(); got != `{"environment":{"$eq":"dev"},"secretPath":{"$glob":"/app/**"}}` {
		t.Fatalf("import should store the API's conditions, got %q", got)
	}
	if imported.Slug.ValueString() != "deployers" || imported.ID.ValueString() != testRoleID {
		t.Fatalf("import lost id or slug: %+v", imported)
	}

	// The first plan after import shows a formatting-only change, which a single apply settles.
	if !conditionsPlanShowsChange(t, configured, imported.PermissionsV2[0].Conditions) {
		t.Fatal("expected one formatting change after import")
	}
	state, diags := updateProjectRole(t, r, projectRolePlan(t, s, types.StringValue(testRoleID),
		projectRolePermission(t, "secrets", []string{"read"}, configured)), state)
	if diags.WarningsCount() != 0 {
		t.Fatalf("unexpected warnings: %v", diags)
	}

	for cycle := 0; cycle < 3; cycle++ {
		state = readProjectRole(t, r, state)
		if conditionsPlanShowsChange(t, configured, projectRoleModel(t, state).PermissionsV2[0].Conditions) {
			t.Fatalf("plan %d after import and apply still shows a change", cycle)
		}
	}
}

// AGENTS.md asks every changed resource to follow the Crossplane rules: Read removes a resource whose
// state has no ID, so Terraform creates it again.
func TestProjectRoleReadRemovesResourceWithoutID(t *testing.T) {
	s := projectRoleTestSchema(t)
	r, _ := newProjectRoleTestResource(t)

	plan := projectRolePlan(t, s, types.StringNull(),
		projectRolePermission(t, "secrets", []string{"read"}, types.StringNull()))
	state := tfsdk.State{Schema: s, Raw: plan.Raw}

	resp := resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected Read to remove the resource")
	}
}

// An externally deleted role must be removed from state so Terraform can recreate it.
func TestProjectRoleReadRemovesResourceOnNotFound(t *testing.T) {
	s := projectRoleTestSchema(t)
	r, backend := newProjectRoleTestResource(t)
	state, _ := createProjectRole(t, r, projectRolePlan(t, s, types.StringUnknown(),
		projectRolePermission(t, "secrets", []string{"read"}, types.StringNull())))
	backend.mu.Lock()
	backend.role = nil
	backend.mu.Unlock()
	refreshed := readProjectRole(t, r, state)
	if !refreshed.Raw.IsNull() {
		t.Fatal("expected Read to remove externally deleted role from state")
	}
}
