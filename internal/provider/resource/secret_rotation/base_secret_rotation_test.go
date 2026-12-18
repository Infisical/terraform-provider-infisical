package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// fakeRotationBackend answers like the secret rotation v2 routes in Infisical core
// (ee/routes/v2/secret-rotation-v2-routers/secret-rotation-v2-endpoints.ts and the service
// rotateSecretRotation): 404 for an unknown ID, 400 when the type in the path does not match the
// rotation, 400 while another rotation holds the lock, and 500 when the rotation itself fails.
// lastRotatedAt moves only when a rotation saves new credentials. rotateGeneratedCredentials saves
// them before it writes the audit log and syncs the secrets, so a failure in one of those steps
// returns the 500 with the credentials already rotated (rotateFailsAfterSaving).
type fakeRotationBackend struct {
	t                      *testing.T
	nextID                 int
	rotations              map[string]infisical.SecretRotation
	types                  map[string]string
	calls                  []string
	clock                  time.Time
	inProgress             bool
	rotateFails            bool
	rotateFailsAfterSaving bool
	getFails               bool
}

// now returns a later time on every call, so the tests do not depend on the wall clock.
func (b *fakeRotationBackend) now() time.Time {
	b.clock = b.clock.Add(time.Minute)
	return b.clock
}

func newFakeRotationBackend(t *testing.T) *fakeRotationBackend {
	return &fakeRotationBackend{
		t:         t,
		rotations: map[string]infisical.SecretRotation{},
		types:     map[string]string{},
		clock:     time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	}
}

func (b *fakeRotationBackend) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		b.t.Error(err)
	}
}

func (b *fakeRotationBackend) apiError(w http.ResponseWriter, status int, message string) {
	b.writeJSON(w, status, map[string]any{"statusCode": status, "message": message})
}

func (b *fakeRotationBackend) rotateCalls() int {
	count := 0
	for _, call := range b.calls {
		if call == "ROTATE" {
			count++
		}
	}
	return count
}

func applyRotationBody(rotation *infisical.SecretRotation, body map[string]any) {
	if v, ok := body["name"].(string); ok {
		rotation.Name = v
	}
	if v, ok := body["description"].(string); ok {
		rotation.Description = v
	}
	if v, ok := body["isAutoRotationEnabled"].(bool); ok {
		rotation.AutoRotationEnabled = v
	}
	if v, ok := body["connectionId"].(string); ok {
		rotation.ConnectionID = v
		rotation.Connection.ConnectionID = v
	}
	if v, ok := body["rotationInterval"].(float64); ok {
		rotation.RotationInterval = int32(v)
	}
	if v, ok := body["rotateAtUtc"].(map[string]any); ok {
		hours, _ := v["hours"].(float64)
		minutes, _ := v["minutes"].(float64)
		rotation.RotateAtUtc = &infisical.SecretRotationRotateAtUtc{Hours: int64(hours), Minutes: int64(minutes)}
	}
	if v, ok := body["parameters"].(map[string]any); ok {
		rotation.Parameters = v
	}
	if v, ok := body["secretsMapping"].(map[string]any); ok {
		rotation.SecretsMapping = v
	}
	if v, ok := body["temporaryParameters"].(map[string]any); ok {
		rotation.TemporaryParameters = v
	}
}

func (b *fakeRotationBackend) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		segments := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v2/secret-rotations/"), "/")
		rotationType := segments[0]

		var body map[string]any
		if r.Method == http.MethodPost || r.Method == http.MethodPatch {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil && err.Error() != "EOF" {
				b.apiError(w, http.StatusUnprocessableEntity, err.Error())
				return
			}
		}

		if len(segments) == 1 && r.Method == http.MethodPost {
			b.calls = append(b.calls, "CREATE")
			b.nextID++
			id := fmt.Sprintf("00000000-0000-0000-0000-%012d", b.nextID)
			// Create generates the first credentials, so it sets lastRotatedAt.
			rotation := infisical.SecretRotation{ID: id, LastRotatedAt: b.now()}
			applyRotationBody(&rotation, body)
			rotation.ProjectID, _ = body["projectId"].(string)
			rotation.Environment.Slug, _ = body["environment"].(string)
			rotation.SecretFolder.Path, _ = body["secretPath"].(string)
			b.rotations[id] = rotation
			b.types[id] = rotationType
			b.writeJSON(w, http.StatusOK, map[string]any{"secretRotation": rotation})
			return
		}

		if len(segments) < 2 {
			b.apiError(w, http.StatusNotFound, "Route not found")
			return
		}

		id := segments[1]
		rotation, ok := b.rotations[id]
		if !ok {
			b.apiError(w, http.StatusNotFound, fmt.Sprintf("Could not find Rotation with ID %q", id))
			return
		}
		if b.types[id] != rotationType {
			b.apiError(w, http.StatusBadRequest, fmt.Sprintf("Secret Rotation with ID %q is not configured for %s", id, rotationType))
			return
		}

		switch {
		case len(segments) == 3 && segments[2] == "rotate-secrets" && r.Method == http.MethodPost:
			b.calls = append(b.calls, "ROTATE")
			if b.inProgress {
				b.apiError(w, http.StatusBadRequest, "A rotation is already in progress. Please try again shortly.")
				return
			}
			if b.rotateFails {
				b.apiError(w, http.StatusInternalServerError, "Failed to rotate secrets: check Rotation status for details.")
				return
			}
			rotation.LastRotatedAt = b.now()
			b.rotations[id] = rotation
			if b.rotateFailsAfterSaving {
				b.apiError(w, http.StatusInternalServerError, "Failed to create audit log")
				return
			}
			b.writeJSON(w, http.StatusOK, map[string]any{"secretRotation": rotation})
		case len(segments) == 2 && r.Method == http.MethodGet:
			b.calls = append(b.calls, "GET")
			if b.getFails {
				b.apiError(w, http.StatusInternalServerError, "Something went wrong")
				return
			}
			b.writeJSON(w, http.StatusOK, map[string]any{"secretRotation": rotation})
		case len(segments) == 2 && r.Method == http.MethodPatch:
			b.calls = append(b.calls, "PATCH")
			applyRotationBody(&rotation, body)
			b.rotations[id] = rotation
			b.writeJSON(w, http.StatusOK, map[string]any{"secretRotation": rotation})
		case len(segments) == 2 && r.Method == http.MethodDelete:
			b.calls = append(b.calls, "DELETE")
			delete(b.rotations, id)
			b.writeJSON(w, http.StatusOK, map[string]any{"secretRotation": rotation})
		default:
			b.apiError(w, http.StatusNotFound, "Route not found")
		}
	})
}

// rotationVariant is a variant the base tests run against. parameters builds a valid parameters
// object for variants whose parameters are not all strings; when it is nil, every parameter gets a
// placeholder string.
type rotationVariant struct {
	name        string
	newResource func() resource.Resource
	parameters  func(t *testing.T) types.Object
}

// rotationVariants are the variants the base tests run against, to show that the behavior comes
// from the base and not from one variant.
var rotationVariants = []rotationVariant{
	{name: "postgres_credentials", newResource: NewSecretRotationPostgresCredentialsResource},
	{name: "aws_iam_user_secret", newResource: NewSecretRotationAwsIamUserSecretResource},
	{name: "cloudflare_api_token", newResource: NewSecretRotationCloudflareApiTokenResource, parameters: func(t *testing.T) types.Object {
		return cloudflareParameters(t,
			[]attr.Value{cloudflarePolicy(t, "allow", cloudflareApiTokenPolicyScopeAccount, types.ListNull(types.StringType), "permission-group-1")},
			types.ListNull(types.StringType),
			types.ListNull(types.StringType),
		)
	}},
}

type rotationHarness struct {
	t            *testing.T
	r            *SecretRotationBaseResource
	schema       schema.Schema
	backend      *fakeRotationBackend
	parametersFn func(t *testing.T) types.Object
}

func newVariantHarness(t *testing.T, variant rotationVariant) *rotationHarness {
	t.Helper()
	h := newRotationHarness(t, variant.newResource)
	h.parametersFn = variant.parameters
	return h
}

func newRotationHarness(t *testing.T, newResource func() resource.Resource) *rotationHarness {
	t.Helper()
	backend := newFakeRotationBackend(t)
	server := httptest.NewServer(backend.handler())
	t.Cleanup(server.Close)

	r, ok := newResource().(*SecretRotationBaseResource)
	if !ok {
		t.Fatalf("expected a *SecretRotationBaseResource")
	}
	r.client = &infisical.Client{Config: infisical.Config{
		HttpClient:            resty.New().SetBaseURL(server.URL),
		IsMachineIdentityAuth: true,
	}}

	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", schemaResp.Diagnostics)
	}

	return &rotationHarness{t: t, r: r, schema: schemaResp.Schema, backend: backend}
}

// stringObject fills every attribute of a nested object with a placeholder value. It only handles
// string attributes; a variant with other parameter types sets rotationVariant.parameters.
func (h *rotationHarness) stringObject(attribute string) types.Object {
	h.t.Helper()
	objectType, ok := h.schema.Attributes[attribute].GetType().(types.ObjectType)
	if !ok {
		h.t.Fatalf("expected %s to be an object", attribute)
	}
	values := map[string]attr.Value{}
	for name, attrType := range objectType.AttrTypes {
		if attrType != types.StringType {
			h.t.Fatalf("%s.%s is not a string; extend stringObject", attribute, name)
		}
		values[name] = types.StringValue("tf-" + name)
	}
	return types.ObjectValueMust(objectType.AttrTypes, values)
}

// parameters returns the parameters object the harness creates the rotation with.
func (h *rotationHarness) parameters() types.Object {
	h.t.Helper()
	if h.parametersFn != nil {
		return h.parametersFn(h.t)
	}
	return h.stringObject("parameters")
}

func (h *rotationHarness) createModel(version types.Int64) SecretRotationBaseResourceModel {
	h.t.Helper()
	temporaryType, ok := h.schema.Attributes["temporary_parameters"].GetType().(types.ObjectType)
	if !ok {
		h.t.Fatalf("expected temporary_parameters to be an object")
	}
	return SecretRotationBaseResourceModel{
		ID:                  types.StringUnknown(),
		Name:                types.StringValue("rotation"),
		Description:         types.StringNull(),
		AutoRotationEnabled: types.BoolValue(true),
		ProjectID:           types.StringValue("project-1"),
		ConnectionID:        types.StringValue("connection-1"),
		Environment:         types.StringValue("dev"),
		SecretPath:          types.StringValue("/"),
		RotationInterval:    types.Int32Value(30),
		RotateAtUtc:         &RotateAtUtc{Hours: types.Int64Value(0), Minutes: types.Int64Value(0)},
		RotationVersion:     version,
		Parameters:          h.parameters(),
		SecretsMapping:      h.stringObject("secrets_mapping"),
		TemporaryParameters: types.ObjectNull(temporaryType.AttrTypes),
	}
}

func (h *rotationHarness) plan(model SecretRotationBaseResourceModel) tfsdk.Plan {
	h.t.Helper()
	plan := tfsdk.Plan{Schema: h.schema}
	if diags := plan.Set(context.Background(), &model); diags.HasError() {
		h.t.Fatal(diags)
	}
	return plan
}

func (h *rotationHarness) model(state tfsdk.State) SecretRotationBaseResourceModel {
	h.t.Helper()
	var model SecretRotationBaseResourceModel
	if diags := state.Get(context.Background(), &model); diags.HasError() {
		h.t.Fatal(diags)
	}
	return model
}

func (h *rotationHarness) create(version types.Int64) tfsdk.State {
	h.t.Helper()
	resp := resource.CreateResponse{State: tfsdk.State{Schema: h.schema}}
	h.r.Create(context.Background(), resource.CreateRequest{Plan: h.plan(h.createModel(version))}, &resp)
	if resp.Diagnostics.HasError() {
		h.t.Fatalf("Create() diagnostics: %v", resp.Diagnostics)
	}
	return resp.State
}

// update applies change to the current state and runs Update. The response state starts as the
// plan, as the framework does before it calls Update (see resource.UpdateResponse.State), so a
// test only sees the old values if Update writes them back itself.
func (h *rotationHarness) update(state tfsdk.State, change func(*SecretRotationBaseResourceModel)) resource.UpdateResponse {
	h.t.Helper()
	planned := h.model(state)
	change(&planned)
	plan := h.plan(planned)
	resp := resource.UpdateResponse{State: tfsdk.State{Schema: h.schema, Raw: plan.Raw.Copy()}}
	h.r.Update(context.Background(), resource.UpdateRequest{Plan: plan, State: state}, &resp)
	return resp
}

func mustSucceed(t *testing.T, resp resource.UpdateResponse) tfsdk.State {
	t.Helper()
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update() diagnostics: %v", resp.Diagnostics)
	}
	return resp.State
}

func TestSecretRotationSchemaHasRotationVersion(t *testing.T) {
	for _, variant := range rotationVariants {
		t.Run(variant.name, func(t *testing.T) {
			h := newVariantHarness(t, variant)
			attribute, ok := h.schema.Attributes["rotation_version"].(schema.Int64Attribute)
			if !ok {
				t.Fatalf("expected rotation_version to be an Int64Attribute")
			}
			if !attribute.Optional || attribute.Required || attribute.Computed {
				t.Errorf("expected rotation_version to be optional only, got %+v", attribute)
			}
			if len(attribute.Validators) == 0 {
				t.Errorf("expected rotation_version to validate a minimum of 1")
			}
		})
	}
}

func TestSecretRotationRotationVersionLifecycle(t *testing.T) {
	for _, variant := range rotationVariants {
		t.Run(variant.name, func(t *testing.T) {
			h := newVariantHarness(t, variant)

			// Create already generates fresh credentials, so it never calls rotate.
			state := h.create(types.Int64Value(1))
			if h.backend.rotateCalls() != 0 {
				t.Fatalf("expected no rotation on create, got %d", h.backend.rotateCalls())
			}
			if got := h.model(state).RotationVersion; !got.Equal(types.Int64Value(1)) {
				t.Fatalf("expected rotation_version 1 after create, got %s", got)
			}

			// A bump PATCHes first, so the rotation uses the new settings, then rotates.
			h.backend.calls = nil
			state = mustSucceed(t, h.update(state, func(m *SecretRotationBaseResourceModel) {
				m.RotationVersion = types.Int64Value(2)
			}))
			if strings.Join(h.backend.calls, ",") != "PATCH,ROTATE" {
				t.Fatalf("expected PATCH then ROTATE, got %v", h.backend.calls)
			}
			if got := h.model(state).RotationVersion; !got.Equal(types.Int64Value(2)) {
				t.Fatalf("expected rotation_version 2, got %s", got)
			}

			// Other changes with the same version do not rotate.
			h.backend.calls = nil
			state = mustSucceed(t, h.update(state, func(m *SecretRotationBaseResourceModel) {
				m.Name = types.StringValue("renamed")
			}))
			if strings.Join(h.backend.calls, ",") != "PATCH" {
				t.Fatalf("expected only PATCH, got %v", h.backend.calls)
			}

			// Removing the attribute does not rotate.
			h.backend.calls = nil
			state = mustSucceed(t, h.update(state, func(m *SecretRotationBaseResourceModel) {
				m.RotationVersion = types.Int64Null()
			}))
			if h.backend.rotateCalls() != 0 {
				t.Fatalf("expected no rotation when rotation_version is removed, got %v", h.backend.calls)
			}
			if got := h.model(state).RotationVersion; !got.IsNull() {
				t.Fatalf("expected rotation_version to be null, got %s", got)
			}

			// Setting it for the first time on an existing rotation rotates.
			h.backend.calls = nil
			state = mustSucceed(t, h.update(state, func(m *SecretRotationBaseResourceModel) {
				m.RotationVersion = types.Int64Value(1)
			}))
			if strings.Join(h.backend.calls, ",") != "PATCH,ROTATE" {
				t.Fatalf("expected PATCH then ROTATE when rotation_version is first set, got %v", h.backend.calls)
			}
			if got := h.model(state).RotationVersion; !got.Equal(types.Int64Value(1)) {
				t.Fatalf("expected rotation_version 1, got %s", got)
			}
		})
	}
}

func TestSecretRotationFailedRotationKeepsOldVersion(t *testing.T) {
	for _, variant := range rotationVariants {
		t.Run(variant.name, func(t *testing.T) {
			h := newVariantHarness(t, variant)
			state := h.create(types.Int64Value(1))

			h.backend.rotateFails = true
			bump := func(m *SecretRotationBaseResourceModel) {
				m.Name = types.StringValue("renamed")
				m.RotationVersion = types.Int64Value(2)
			}
			resp := h.update(state, bump)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("expected an error when the rotation fails")
			}
			if summary := resp.Diagnostics.Errors()[0].Summary(); summary != "Error rotating secret rotation" {
				t.Errorf("unexpected error summary %q", summary)
			}

			// The PATCH is saved, but the version is not, so the next apply rotates again.
			failed := h.model(resp.State)
			if !failed.Name.Equal(types.StringValue("renamed")) {
				t.Errorf("expected the PATCHed name in state, got %s", failed.Name)
			}
			if !failed.RotationVersion.Equal(types.Int64Value(1)) {
				t.Errorf("expected rotation_version to stay 1 after a failed rotation, got %s", failed.RotationVersion)
			}

			h.backend.rotateFails = false
			h.backend.calls = nil
			state = mustSucceed(t, h.update(resp.State, bump))
			if h.backend.rotateCalls() != 1 {
				t.Fatalf("expected the next apply to rotate, got %v", h.backend.calls)
			}
			if got := h.model(state).RotationVersion; !got.Equal(types.Int64Value(2)) {
				t.Fatalf("expected rotation_version 2 after the retry, got %s", got)
			}
		})
	}
}

// The API can return an error after it saved the new credentials (see fakeRotationBackend). The
// apply still fails, because the steps after the save did not all run, but the new version is
// recorded so the next apply does not rotate a second time.
func TestSecretRotationRotateErrorAfterCredentialsSaved(t *testing.T) {
	for _, variant := range rotationVariants {
		t.Run(variant.name, func(t *testing.T) {
			h := newVariantHarness(t, variant)
			state := h.create(types.Int64Value(1))

			h.backend.rotateFailsAfterSaving = true
			h.backend.calls = nil
			resp := h.update(state, func(m *SecretRotationBaseResourceModel) {
				m.RotationVersion = types.Int64Value(2)
			})
			if strings.Join(h.backend.calls, ",") != "PATCH,ROTATE,GET" {
				t.Fatalf("expected PATCH, ROTATE, then a GET to verify, got %v", h.backend.calls)
			}
			if !resp.Diagnostics.HasError() {
				t.Fatalf("expected an error when the rotation did not finish, got %v", resp.Diagnostics)
			}
			rotateError := resp.Diagnostics.Errors()[0]
			if rotateError.Summary() != "Error rotating secret rotation" {
				t.Errorf("unexpected error summary %q", rotateError.Summary())
			}
			if detail := rotateError.Detail(); !strings.Contains(detail, "Failed to create audit log") || !strings.Contains(detail, "new credentials were saved") {
				t.Errorf("expected the API message and the saved credentials in the error, got %q", detail)
			}
			if got := h.model(resp.State).RotationVersion; !got.Equal(types.Int64Value(2)) {
				t.Fatalf("expected rotation_version 2 to be recorded, got %s", got)
			}

			h.backend.rotateFailsAfterSaving = false
			h.backend.calls = nil
			mustSucceed(t, h.update(resp.State, func(m *SecretRotationBaseResourceModel) {
				m.Name = types.StringValue("renamed")
			}))
			if h.backend.rotateCalls() != 0 {
				t.Fatalf("expected the next apply not to rotate again, got %v", h.backend.calls)
			}
		})
	}
}

// When the provider cannot confirm that the credentials were rotated, it reports the rotate error
// and keeps the old version, so the next apply tries again.
func TestSecretRotationRotateErrorNotConfirmed(t *testing.T) {
	bump := func(m *SecretRotationBaseResourceModel) {
		m.RotationVersion = types.Int64Value(2)
	}

	cases := []struct {
		name      string
		configure func(*fakeRotationBackend)
		message   string
	}{
		{
			name:      "rotation did not happen",
			configure: func(b *fakeRotationBackend) { b.rotateFails = true },
			message:   "Failed to rotate secrets",
		},
		{
			name: "verification read fails",
			configure: func(b *fakeRotationBackend) {
				b.rotateFailsAfterSaving = true
				b.getFails = true
			},
			message: "Failed to create audit log",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newRotationHarness(t, NewSecretRotationPostgresCredentialsResource)
			state := h.create(types.Int64Value(1))

			tc.configure(h.backend)
			h.backend.calls = nil
			resp := h.update(state, bump)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("expected an error when the rotation is not confirmed")
			}
			if strings.Join(h.backend.calls, ",") != "PATCH,ROTATE,GET" {
				t.Fatalf("expected PATCH, ROTATE, then a GET to verify, got %v", h.backend.calls)
			}
			rotateError := resp.Diagnostics.Errors()[0]
			if rotateError.Summary() != "Error rotating secret rotation" || !strings.Contains(rotateError.Detail(), tc.message) {
				t.Errorf("expected the rotate error, got %q: %q", rotateError.Summary(), rotateError.Detail())
			}
			if got := h.model(resp.State).RotationVersion; !got.Equal(types.Int64Value(1)) {
				t.Errorf("expected rotation_version to stay 1, got %s", got)
			}
		})
	}
}

func TestSecretRotationRotationInProgress(t *testing.T) {
	h := newRotationHarness(t, NewSecretRotationPostgresCredentialsResource)
	state := h.create(types.Int64Value(1))

	h.backend.inProgress = true
	resp := h.update(state, func(m *SecretRotationBaseResourceModel) {
		m.RotationVersion = types.Int64Value(2)
	})
	if !resp.Diagnostics.HasError() {
		t.Fatalf("expected an error while a rotation is in progress")
	}
	if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "already in progress") {
		t.Errorf("expected the API message in the error, got %q", detail)
	}
}

func TestSecretRotationModifyPlanRejectsDecrease(t *testing.T) {
	h := newRotationHarness(t, NewSecretRotationPostgresCredentialsResource)
	ctx := context.Background()

	modifyPlan := func(state tfsdk.State, plan tfsdk.Plan) resource.ModifyPlanResponse {
		resp := resource.ModifyPlanResponse{Plan: plan}
		h.r.ModifyPlan(ctx, resource.ModifyPlanRequest{State: state, Plan: plan}, &resp)
		return resp
	}

	stateModel := h.createModel(types.Int64Value(3))
	stateModel.ID = types.StringValue("00000000-0000-0000-0000-000000000001")
	statePlan := h.plan(stateModel)
	state := tfsdk.State{Schema: h.schema, Raw: statePlan.Raw}

	lower := stateModel
	lower.RotationVersion = types.Int64Value(2)
	resp := modifyPlan(state, h.plan(lower))
	if !resp.Diagnostics.HasError() {
		t.Fatalf("expected a plan error when rotation_version decreases")
	}

	higher := stateModel
	higher.RotationVersion = types.Int64Value(4)
	if resp := modifyPlan(state, h.plan(higher)); resp.Diagnostics.HasError() {
		t.Fatalf("expected no error when rotation_version increases, got %v", resp.Diagnostics)
	}

	removed := stateModel
	removed.RotationVersion = types.Int64Null()
	if resp := modifyPlan(state, h.plan(removed)); resp.Diagnostics.HasError() {
		t.Fatalf("expected no error when rotation_version is removed, got %v", resp.Diagnostics)
	}

	// Create and destroy have no prior value to compare.
	emptyState := tfsdk.State{Schema: h.schema, Raw: tftypes.NewValue(h.schema.Type().TerraformType(ctx), nil)}
	if resp := modifyPlan(emptyState, h.plan(lower)); resp.Diagnostics.HasError() {
		t.Fatalf("expected no error on create, got %v", resp.Diagnostics)
	}
	destroyPlan := tfsdk.Plan{Schema: h.schema, Raw: tftypes.NewValue(h.schema.Type().TerraformType(ctx), nil)}
	if resp := modifyPlan(state, destroyPlan); resp.Diagnostics.HasError() {
		t.Fatalf("expected no error on destroy, got %v", resp.Diagnostics)
	}
}

func TestSecretRotationRead(t *testing.T) {
	for _, variant := range rotationVariants {
		t.Run(variant.name, func(t *testing.T) {
			h := newVariantHarness(t, variant)
			ctx := context.Background()
			state := h.create(types.Int64Value(5))

			// The API does not store rotation_version, so Read keeps it from state.
			resp := resource.ReadResponse{State: state}
			h.r.Read(ctx, resource.ReadRequest{State: state}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read() diagnostics: %v", resp.Diagnostics)
			}
			read := h.model(resp.State)
			if !read.RotationVersion.Equal(types.Int64Value(5)) {
				t.Errorf("expected Read to keep rotation_version 5, got %s", read.RotationVersion)
			}
			if !read.Parameters.Equal(h.parameters()) || !read.SecretsMapping.Equal(h.stringObject("secrets_mapping")) {
				t.Errorf("expected Read to map parameters and secrets_mapping from the API")
			}

			// Import passes only the ID; Read fills in the rest and leaves rotation_version null.
			importResp := resource.ImportStateResponse{State: tfsdk.State{Schema: h.schema, Raw: tftypes.NewValue(h.schema.Type().TerraformType(ctx), nil)}}
			h.r.ImportState(ctx, resource.ImportStateRequest{ID: read.ID.ValueString()}, &importResp)
			if importResp.Diagnostics.HasError() {
				t.Fatalf("ImportState() diagnostics: %v", importResp.Diagnostics)
			}
			importRead := resource.ReadResponse{State: importResp.State}
			h.r.Read(ctx, resource.ReadRequest{State: importResp.State}, &importRead)
			if importRead.Diagnostics.HasError() {
				t.Fatalf("Read() after import diagnostics: %v", importRead.Diagnostics)
			}
			imported := h.model(importRead.State)
			if !imported.RotationVersion.IsNull() {
				t.Errorf("expected rotation_version to be null after import, got %s", imported.RotationVersion)
			}
			if !imported.Name.Equal(read.Name) || !imported.Environment.Equal(read.Environment) || !imported.Parameters.Equal(read.Parameters) {
				t.Errorf("expected import to build the same state as Read")
			}

			// An empty ID removes the resource.
			emptyID := tfsdk.State{Schema: h.schema, Raw: state.Raw.Copy()}
			if diags := emptyID.SetAttribute(ctx, path.Root("id"), types.StringValue("")); diags.HasError() {
				t.Fatal(diags)
			}
			emptyResp := resource.ReadResponse{State: emptyID}
			h.r.Read(ctx, resource.ReadRequest{State: emptyID}, &emptyResp)
			if emptyResp.Diagnostics.HasError() || !emptyResp.State.Raw.IsNull() {
				t.Errorf("expected an empty ID to remove the resource, diagnostics: %v", emptyResp.Diagnostics)
			}

			// A 404 removes the resource.
			delete(h.backend.rotations, read.ID.ValueString())
			goneResp := resource.ReadResponse{State: state}
			h.r.Read(ctx, resource.ReadRequest{State: state}, &goneResp)
			if goneResp.Diagnostics.HasError() || !goneResp.State.Raw.IsNull() {
				t.Errorf("expected a 404 to remove the resource, diagnostics: %v", goneResp.Diagnostics)
			}
		})
	}
}

func TestSecretRotationDeleteNotFound(t *testing.T) {
	h := newRotationHarness(t, NewSecretRotationPostgresCredentialsResource)
	ctx := context.Background()
	state := h.create(types.Int64Null())

	resp := resource.DeleteResponse{State: state}
	h.r.Delete(ctx, resource.DeleteRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Delete() diagnostics: %v", resp.Diagnostics)
	}

	// The rotation is already gone, so a second delete gets a 404 and still succeeds.
	again := resource.DeleteResponse{State: state}
	h.r.Delete(ctx, resource.DeleteRequest{State: state}, &again)
	if again.Diagnostics.HasError() {
		t.Fatalf("expected a 404 on delete to count as success, got %v", again.Diagnostics)
	}
}

// The PATCH schema treats a missing isAutoRotationEnabled as "keep the current value"
// (BaseUpdateSecretRotationSchema in secret-rotation-v2-schemas.ts), so the provider must send false
// explicitly to turn auto rotation off.
func TestSecretRotationUpdateDisablesAutoRotation(t *testing.T) {
	for _, variant := range rotationVariants {
		t.Run(variant.name, func(t *testing.T) {
			h := newVariantHarness(t, variant)
			ctx := context.Background()
			state := h.create(types.Int64Null())

			state = mustSucceed(t, h.update(state, func(m *SecretRotationBaseResourceModel) {
				m.AutoRotationEnabled = types.BoolValue(false)
			}))

			resp := resource.ReadResponse{State: state}
			h.r.Read(ctx, resource.ReadRequest{State: state}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Read() diagnostics: %v", resp.Diagnostics)
			}
			if got := h.model(resp.State).AutoRotationEnabled; !got.Equal(types.BoolValue(false)) {
				t.Fatalf("expected auto_rotation_enabled to be false after the update, got %s", got)
			}
		})
	}
}
