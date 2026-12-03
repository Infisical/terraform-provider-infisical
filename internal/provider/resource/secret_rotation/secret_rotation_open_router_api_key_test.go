package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Fake backend that mimics the secret rotation API for OpenRouter API keys: PATCH stores each
// top-level field it receives as a whole and keeps the ones it doesn't receive
// (updateSecretRotation in secret-rotation-v2-service.ts spreads the payload into the row), it
// refuses to change parameters.workspaceId (throwOnImmutableParameterUpdate in
// secret-rotation-v2-fns.ts), and GET, PATCH and DELETE return 404 for an unknown rotation.
type fakeOpenRouterRotationBackend struct {
	t           *testing.T
	rotations   map[string]map[string]any
	lastRequest map[string]any
	created     int
}

func (b *fakeOpenRouterRotationBackend) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		b.t.Error(err)
	}
}

func (b *fakeOpenRouterRotationBackend) respond(w http.ResponseWriter, id string) {
	stored := b.rotations[id]
	b.writeJSON(w, http.StatusOK, map[string]any{"secretRotation": map[string]any{
		"id":                    id,
		"name":                  stored["name"],
		"description":           stored["description"],
		"isAutoRotationEnabled": stored["isAutoRotationEnabled"],
		"projectId":             stored["projectId"],
		"connectionId":          stored["connectionId"],
		"connection":            map[string]any{"id": stored["connectionId"], "app": "open-router"},
		"environment":           map[string]any{"slug": stored["environment"]},
		"folder":                map[string]any{"path": stored["secretPath"]},
		"rotationInterval":      stored["rotationInterval"],
		"rotateAtUtc":           stored["rotateAtUtc"],
		"parameters":            stored["parameters"],
		"secretsMapping":        stored["secretsMapping"],
		"type":                  "open-router-api-key",
	}})
}

func (b *fakeOpenRouterRotationBackend) decode(w http.ResponseWriter, r *http.Request) bool {
	b.lastRequest = map[string]any{}
	if err := json.NewDecoder(r.Body).Decode(&b.lastRequest); err != nil {
		b.writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": err.Error()})
		return false
	}
	return true
}

func (b *fakeOpenRouterRotationBackend) handler() http.Handler {
	mux := http.NewServeMux()
	const route = "/api/v2/secret-rotations/open-router-api-key"
	notFound := func(w http.ResponseWriter, id string) bool {
		if _, ok := b.rotations[id]; !ok {
			b.writeJSON(w, http.StatusNotFound, map[string]any{"message": fmt.Sprintf("Could not find OpenRouter API Key Rotation with ID %s", id)})
			return true
		}
		return false
	}

	mux.HandleFunc("POST "+route, func(w http.ResponseWriter, r *http.Request) {
		if !b.decode(w, r) {
			return
		}
		b.created++
		id := fmt.Sprintf("rotation-%d", b.created)
		b.rotations[id] = b.lastRequest
		b.respond(w, id)
	})

	mux.HandleFunc("GET "+route+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if notFound(w, id) {
			return
		}
		b.respond(w, id)
	})

	mux.HandleFunc("PATCH "+route+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if notFound(w, id) || !b.decode(w, r) {
			return
		}
		if parameters, ok := b.lastRequest["parameters"].(map[string]any); ok {
			stored, _ := b.rotations[id]["parameters"].(map[string]any)
			if parameters["workspaceId"] != stored["workspaceId"] {
				b.writeJSON(w, http.StatusBadRequest, map[string]any{"message": "Cannot update the OpenRouter workspace of an existing rotation. Create a new rotation to use a different workspace."})
				return
			}
		}
		for key, value := range b.lastRequest {
			b.rotations[id][key] = value
		}
		b.respond(w, id)
	})

	mux.HandleFunc("DELETE "+route+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if notFound(w, id) {
			return
		}
		b.respond(w, id)
		delete(b.rotations, id)
	})

	return mux
}

func openRouterRotationParameters(t *testing.T, model SecretRotationOpenRouterApiKeyParametersModel) types.Object {
	t.Helper()
	obj, diags := types.ObjectValue(secretRotationOpenRouterApiKeyParametersAttrTypes, map[string]attr.Value{
		"name":                  model.Name,
		"workspace_id":          model.WorkspaceID,
		"limit":                 model.Limit,
		"limit_reset":           model.LimitReset,
		"include_byok_in_limit": model.IncludeByokInLimit,
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return obj
}

func openRouterRotationPlan(t *testing.T, s schema.Schema, id types.String, parameters SecretRotationOpenRouterApiKeyParametersModel) tfsdk.Plan {
	t.Helper()
	secretsMapping, diags := types.ObjectValue(secretRotationOpenRouterApiKeySecretsMappingAttrTypes, map[string]attr.Value{
		"api_key": types.StringValue("OPENROUTER_API_KEY"),
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	model := SecretRotationBaseResourceModel{
		ID:                  id,
		Name:                types.StringValue("openrouter-rotation"),
		Description:         types.StringNull(),
		AutoRotationEnabled: types.BoolValue(true),
		ProjectID:           types.StringValue("project-id"),
		ConnectionID:        types.StringValue("connection-id"),
		Environment:         types.StringValue("prod"),
		SecretPath:          types.StringValue("/"),
		RotationInterval:    types.Int32Value(30),
		RotateAtUtc:         &RotateAtUtc{Hours: types.Int64Value(3), Minutes: types.Int64Value(0)},
		Parameters:          openRouterRotationParameters(t, parameters),
		SecretsMapping:      secretsMapping,
		TemporaryParameters: types.ObjectNull(map[string]attr.Type{}),
	}
	plan := tfsdk.Plan{Schema: s}
	if diags := plan.Set(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	return plan
}

func openRouterRotationStateParameters(t *testing.T, state tfsdk.State) SecretRotationOpenRouterApiKeyParametersModel {
	t.Helper()
	var parameters SecretRotationOpenRouterApiKeyParametersModel
	if diags := state.GetAttribute(context.Background(), path.Root("parameters"), &parameters); diags.HasError() {
		t.Fatal(diags)
	}
	return parameters
}

func readSecretRotation(t *testing.T, r *SecretRotationBaseResource, state tfsdk.State) tfsdk.State {
	t.Helper()
	resp := resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return resp.State
}

func TestSecretRotationOpenRouterApiKeyLifecycle(t *testing.T) {
	ctx := context.Background()
	backend := &fakeOpenRouterRotationBackend{t: t, rotations: map[string]map[string]any{}}
	r, s := newTestSecretRotationResource(t, NewSecretRotationOpenRouterApiKeyResource, backend.handler())

	full := SecretRotationOpenRouterApiKeyParametersModel{
		Name:               types.StringValue("gateway"),
		WorkspaceID:        types.StringValue("ws-1"),
		Limit:              types.Float64Value(1000),
		LimitReset:         types.StringValue("monthly"),
		IncludeByokInLimit: types.BoolValue(true),
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
	r.Create(ctx, resource.CreateRequest{Plan: openRouterRotationPlan(t, s, types.StringUnknown(), full)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatal(createResp.Diagnostics)
	}

	wantParameters := map[string]any{"name": "gateway", "workspaceId": "ws-1", "limit": float64(1000), "limitReset": "monthly", "includeByokInLimit": true}
	if got := backend.lastRequest["parameters"]; !reflect.DeepEqual(got, wantParameters) {
		t.Errorf("parameters sent on create = %v, want %v", got, wantParameters)
	}
	if got := backend.lastRequest["secretsMapping"]; !reflect.DeepEqual(got, map[string]any{"apiKey": "OPENROUTER_API_KEY"}) {
		t.Errorf("secretsMapping sent on create = %v", got)
	}

	state := readSecretRotation(t, r, createResp.State)
	if refreshed := openRouterRotationStateParameters(t, state); !reflect.DeepEqual(refreshed, full) {
		t.Errorf("parameters after read = %+v, want %+v", refreshed, full)
	}

	cleared := SecretRotationOpenRouterApiKeyParametersModel{
		Name:               types.StringValue("gateway"),
		WorkspaceID:        types.StringValue("ws-1"),
		Limit:              types.Float64Null(),
		LimitReset:         types.StringNull(),
		IncludeByokInLimit: types.BoolNull(),
	}
	updateResp := resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: openRouterRotationPlan(t, s, types.StringValue("rotation-1"), cleared), State: state}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatal(updateResp.Diagnostics)
	}
	wantParameters = map[string]any{"name": "gateway", "workspaceId": "ws-1"}
	if got := backend.rotations["rotation-1"]["parameters"]; !reflect.DeepEqual(got, wantParameters) {
		t.Errorf("stored parameters after clearing the optional fields = %v, want %v", got, wantParameters)
	}

	state = readSecretRotation(t, r, updateResp.State)
	if refreshed := openRouterRotationStateParameters(t, state); !reflect.DeepEqual(refreshed, cleared) {
		t.Errorf("parameters after clearing = %+v, want %+v", refreshed, cleared)
	}

	deleteResp := resource.DeleteResponse{State: state}
	r.Delete(ctx, resource.DeleteRequest{State: state}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatal(deleteResp.Diagnostics)
	}
	if _, exists := backend.rotations["rotation-1"]; exists {
		t.Error("expected the rotation to be deleted")
	}

	deleteAgainResp := resource.DeleteResponse{State: state}
	r.Delete(ctx, resource.DeleteRequest{State: state}, &deleteAgainResp)
	if deleteAgainResp.Diagnostics.HasError() {
		t.Errorf("expected a 404 on delete to count as deleted, got %v", deleteAgainResp.Diagnostics)
	}

	readResp := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatal(readResp.Diagnostics)
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("expected a 404 on read to remove the resource from state")
	}
}

// A rotation created in the Infisical UI, imported by its ID: Read must fill in every attribute
// from the API alone, and leave the optional parameters the UI didn't send null.
func TestSecretRotationOpenRouterApiKeyImport(t *testing.T) {
	ctx := context.Background()
	backend := &fakeOpenRouterRotationBackend{t: t, rotations: map[string]map[string]any{
		"rotation-ui": {
			"name":                  "gateway-openrouter",
			"description":           "",
			"isAutoRotationEnabled": true,
			"projectId":             "project-id",
			"connectionId":          "connection-id",
			"environment":           "prod",
			"secretPath":            "/infra/gateway",
			"rotationInterval":      30,
			"rotateAtUtc":           map[string]any{"hours": 3, "minutes": 0},
			"parameters":            map[string]any{"name": "gateway", "limit": 1000, "limitReset": "monthly", "includeByokInLimit": false},
			"secretsMapping":        map[string]any{"apiKey": "OPENROUTER_GATEWAY_API_KEY"},
		},
	}}
	r, s := newTestSecretRotationResource(t, NewSecretRotationOpenRouterApiKeyResource, backend.handler())

	importResp := resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "rotation-ui"}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatal(importResp.Diagnostics)
	}

	var model SecretRotationBaseResourceModel
	if diags := readSecretRotation(t, r, importResp.State).Get(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	if model.ID.ValueString() != "rotation-ui" || model.Name.ValueString() != "gateway-openrouter" || !model.Description.IsNull() ||
		!model.AutoRotationEnabled.ValueBool() || model.ProjectID.ValueString() != "project-id" ||
		model.ConnectionID.ValueString() != "connection-id" || model.Environment.ValueString() != "prod" ||
		model.SecretPath.ValueString() != "/infra/gateway" || model.RotationInterval.ValueInt32() != 30 ||
		model.RotateAtUtc == nil || model.RotateAtUtc.Hours.ValueInt64() != 3 || model.RotateAtUtc.Minutes.ValueInt64() != 0 {
		t.Errorf("unexpected state after import: %+v", model)
	}

	var parameters SecretRotationOpenRouterApiKeyParametersModel
	if diags := model.Parameters.As(ctx, &parameters, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatal(diags)
	}
	want := SecretRotationOpenRouterApiKeyParametersModel{
		Name:               types.StringValue("gateway"),
		WorkspaceID:        types.StringNull(),
		Limit:              types.Float64Value(1000),
		LimitReset:         types.StringValue("monthly"),
		IncludeByokInLimit: types.BoolValue(false),
	}
	if !reflect.DeepEqual(parameters, want) {
		t.Errorf("parameters after import = %+v, want %+v", parameters, want)
	}

	var secretsMapping SecretRotationOpenRouterApiKeySecretsMappingModel
	if diags := model.SecretsMapping.As(ctx, &secretsMapping, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatal(diags)
	}
	if secretsMapping.ApiKey.ValueString() != "OPENROUTER_GATEWAY_API_KEY" {
		t.Errorf("secrets mapping after import = %+v", secretsMapping)
	}
}

// Infisical refuses to move a rotation to another workspace, so a change must plan a replacement
// instead of an update that the API rejects.
func TestSecretRotationOpenRouterApiKeyWorkspaceRequiresReplace(t *testing.T) {
	ctx := context.Background()
	backend := &fakeOpenRouterRotationBackend{t: t, rotations: map[string]map[string]any{}}
	_, s := newTestSecretRotationResource(t, NewSecretRotationOpenRouterApiKeyResource, backend.handler())

	parameters, ok := s.Attributes["parameters"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatal("expected parameters to be a single nested attribute")
	}
	workspaceID, ok := parameters.Attributes["workspace_id"].(schema.StringAttribute)
	if !ok {
		t.Fatal("expected workspace_id to be a string attribute")
	}
	requiresReplace := stringplanmodifier.RequiresReplace().Description(ctx)
	found := false
	for _, modifier := range workspaceID.PlanModifiers {
		if modifier.Description(ctx) == requiresReplace {
			found = true
		}
	}
	if !found {
		t.Error("expected workspace_id to require replacement")
	}
}
