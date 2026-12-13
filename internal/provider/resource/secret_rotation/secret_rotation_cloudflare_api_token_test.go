package resource

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Fake backend that mimics the v2 secret rotation routes for cloudflare-api-token
// (registerSecretRotationEndpoints in secret-rotation-v2-endpoints.ts). Parameters are stored as sent,
// GET and DELETE return 404 for an unknown ID, and PATCH spreads the payload over the stored row
// (secretRotationV2DAL.updateById in updateSecretRotation), so a sent parameters object replaces the
// stored one as a whole.
type fakeCloudflareApiTokenRotationBackend struct {
	t           *testing.T
	rotations   map[string]map[string]any
	lastRequest map[string]any
	requests    int
}

func (b *fakeCloudflareApiTokenRotationBackend) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		b.t.Error(err)
	}
}

func (b *fakeCloudflareApiTokenRotationBackend) respond(w http.ResponseWriter, id string) {
	stored := b.rotations[id]
	b.writeJSON(w, http.StatusOK, map[string]any{"secretRotation": map[string]any{
		"id":                    id,
		"name":                  stored["name"],
		"description":           stored["description"],
		"isAutoRotationEnabled": stored["isAutoRotationEnabled"],
		"projectId":             stored["projectId"],
		"connectionId":          stored["connectionId"],
		"connection":            map[string]any{"id": stored["connectionId"]},
		"environment":           map[string]any{"slug": stored["environment"]},
		"folder":                map[string]any{"path": stored["secretPath"]},
		"rotationInterval":      stored["rotationInterval"],
		"rotateAtUtc":           stored["rotateAtUtc"],
		"parameters":            stored["parameters"],
		"secretsMapping":        stored["secretsMapping"],
	}})
}

func (b *fakeCloudflareApiTokenRotationBackend) decode(w http.ResponseWriter, r *http.Request) bool {
	b.lastRequest = map[string]any{}
	if err := json.NewDecoder(r.Body).Decode(&b.lastRequest); err != nil {
		b.writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": err.Error()})
		return false
	}
	return true
}

func (b *fakeCloudflareApiTokenRotationBackend) handler() http.Handler {
	mux := http.NewServeMux()
	const base = "/api/v2/secret-rotations/cloudflare-api-token"
	notFound := func(w http.ResponseWriter, id string) bool {
		if _, ok := b.rotations[id]; !ok {
			b.writeJSON(w, http.StatusNotFound, map[string]any{"message": "Could not find Cloudflare API Token Rotation with ID " + id})
			return true
		}
		return false
	}

	mux.HandleFunc("POST "+base, func(w http.ResponseWriter, r *http.Request) {
		if !b.decode(w, r) {
			return
		}
		b.rotations["rotation-1"] = b.lastRequest
		b.respond(w, "rotation-1")
	})

	mux.HandleFunc("GET "+base+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if notFound(w, id) {
			return
		}
		b.respond(w, id)
	})

	mux.HandleFunc("PATCH "+base+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if notFound(w, id) || !b.decode(w, r) {
			return
		}
		for key, value := range b.lastRequest {
			b.rotations[id][key] = value
		}
		b.respond(w, id)
	})

	mux.HandleFunc("DELETE "+base+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if notFound(w, id) {
			return
		}
		b.respond(w, id)
		delete(b.rotations, id)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b.requests++
		mux.ServeHTTP(w, r)
	})
}

func newCloudflareApiTokenTestResource(t *testing.T) (*SecretRotationBaseResource, *fakeCloudflareApiTokenRotationBackend, schema.Schema) {
	t.Helper()
	backend := &fakeCloudflareApiTokenRotationBackend{t: t, rotations: map[string]map[string]any{}}
	server := httptest.NewServer(backend.handler())
	t.Cleanup(server.Close)

	r, ok := NewSecretRotationCloudflareApiTokenResource().(*SecretRotationBaseResource)
	if !ok {
		t.Fatal("expected a *SecretRotationBaseResource")
	}
	r.client = &infisical.Client{Config: infisical.Config{
		HttpClient:            resty.New().SetBaseURL(server.URL),
		IsMachineIdentityAuth: true,
	}}

	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", resp.Diagnostics)
	}
	return r, backend, resp.Schema
}

func cloudflareStringList(t *testing.T, values ...string) types.List {
	t.Helper()
	if values == nil {
		return types.ListNull(types.StringType)
	}
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}
	list, diags := types.ListValue(types.StringType, elements)
	if diags.HasError() {
		t.Fatal(diags)
	}
	return list
}

func cloudflarePolicy(t *testing.T, effect, scope string, zoneIds types.List, permissionGroupIds ...string) attr.Value {
	t.Helper()
	obj, diags := types.ObjectValue(cloudflareApiTokenPolicyAttrTypes, map[string]attr.Value{
		"effect":               types.StringValue(effect),
		"scope":                types.StringValue(scope),
		"zone_ids":             zoneIds,
		"permission_group_ids": cloudflareStringList(t, permissionGroupIds...),
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return obj
}

func cloudflareParameters(t *testing.T, policies []attr.Value, allowedIps, disallowedIps types.List) types.Object {
	t.Helper()
	policyList, diags := types.ListValue(types.ObjectType{AttrTypes: cloudflareApiTokenPolicyAttrTypes}, policies)
	if diags.HasError() {
		t.Fatal(diags)
	}
	obj, diags := types.ObjectValue(cloudflareApiTokenParametersAttrTypes, map[string]attr.Value{
		"name":           types.StringValue("infisical-rotated-token"),
		"policies":       policyList,
		"allowed_ips":    allowedIps,
		"disallowed_ips": disallowedIps,
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return obj
}

func cloudflarePlan(t *testing.T, s schema.Schema, id types.String, parameters types.Object) tfsdk.Plan {
	t.Helper()
	secretsMapping, diags := types.ObjectValue(map[string]attr.Type{"token_id": types.StringType, "api_token": types.StringType}, map[string]attr.Value{
		"token_id":  types.StringValue("CLOUDFLARE_API_TOKEN_ID"),
		"api_token": types.StringValue("CLOUDFLARE_API_TOKEN"),
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	model := SecretRotationBaseResourceModel{
		ID:                  id,
		Name:                types.StringValue("cloudflare-api-token"),
		Description:         types.StringNull(),
		AutoRotationEnabled: types.BoolValue(true),
		ProjectID:           types.StringValue("project-1"),
		ConnectionID:        types.StringValue("connection-1"),
		Environment:         types.StringValue("dev"),
		SecretPath:          types.StringValue("/"),
		RotationInterval:    types.Int32Value(30),
		RotateAtUtc:         &RotateAtUtc{Hours: types.Int64Value(0), Minutes: types.Int64Value(0)},
		Parameters:          parameters,
		SecretsMapping:      secretsMapping,
		TemporaryParameters: types.ObjectNull(map[string]attr.Type{}),
	}
	plan := tfsdk.Plan{Schema: s}
	if diags := plan.Set(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	return plan
}

func readCloudflareApiToken(t *testing.T, r *SecretRotationBaseResource, state tfsdk.State) tfsdk.State {
	t.Helper()
	resp := resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return resp.State
}

func cloudflareStateParameters(t *testing.T, state tfsdk.State) types.Object {
	t.Helper()
	var parameters types.Object
	if diags := state.GetAttribute(context.Background(), path.Root("parameters"), &parameters); diags.HasError() {
		t.Fatal(diags)
	}
	return parameters
}

func TestSecretRotationCloudflareApiTokenLifecycle(t *testing.T) {
	ctx := context.Background()
	r, backend, s := newCloudflareApiTokenTestResource(t)

	parameters := cloudflareParameters(t, []attr.Value{
		cloudflarePolicy(t, "allow", "account", types.ListNull(types.StringType), "account-group-1"),
		cloudflarePolicy(t, "deny", "zones", cloudflareStringList(t, "zone-1", "zone-2"), "zone-group-1", "zone-group-2"),
	}, cloudflareStringList(t, "203.0.113.0/24"), types.ListNull(types.StringType))

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
	r.Create(ctx, resource.CreateRequest{Plan: cloudflarePlan(t, s, types.StringUnknown(), parameters)}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatal(createResp.Diagnostics)
	}

	wantParameters := map[string]any{
		"name": "infisical-rotated-token",
		"policies": []any{
			map[string]any{"effect": "allow", "scope": "account", "permissionGroupIds": []any{"account-group-1"}},
			map[string]any{"effect": "deny", "scope": "zones", "zoneIds": []any{"zone-1", "zone-2"}, "permissionGroupIds": []any{"zone-group-1", "zone-group-2"}},
		},
		"allowedIps": []any{"203.0.113.0/24"},
	}
	if got := backend.lastRequest["parameters"]; !reflect.DeepEqual(got, wantParameters) {
		t.Errorf("unexpected parameters on create:\n got: %#v\nwant: %#v", got, wantParameters)
	}
	wantMapping := map[string]any{"tokenId": "CLOUDFLARE_API_TOKEN_ID", "apiToken": "CLOUDFLARE_API_TOKEN"}
	if got := backend.lastRequest["secretsMapping"]; !reflect.DeepEqual(got, wantMapping) {
		t.Errorf("unexpected secretsMapping on create: %#v", got)
	}

	state := readCloudflareApiToken(t, r, createResp.State)
	if got := cloudflareStateParameters(t, state); !got.Equal(parameters) {
		t.Errorf("expected parameters to round trip unchanged, got %v", got)
	}

	updated := cloudflareParameters(t, []attr.Value{
		cloudflarePolicy(t, "allow", "all-zones", types.ListNull(types.StringType), "zone-group-1"),
	}, types.ListNull(types.StringType), cloudflareStringList(t, "198.51.100.7"))
	updateResp := resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: cloudflarePlan(t, s, types.StringValue("rotation-1"), updated), State: state}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatal(updateResp.Diagnostics)
	}
	storedParameters, _ := backend.rotations["rotation-1"]["parameters"].(map[string]any)
	if _, exists := storedParameters["allowedIps"]; exists {
		t.Errorf("expected allowedIps to be cleared by sending the full parameters object, got %v", storedParameters["allowedIps"])
	}

	state = readCloudflareApiToken(t, r, updateResp.State)
	if got := cloudflareStateParameters(t, state); !got.Equal(updated) {
		t.Errorf("expected updated parameters after read, got %v", got)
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

// A rotation created in the UI stores zoneIds as [] on account and all-zones policies
// (mergePolicyRows in the frontend secret rotation schemas).
func TestSecretRotationCloudflareApiTokenImport(t *testing.T) {
	ctx := context.Background()
	r, backend, s := newCloudflareApiTokenTestResource(t)
	backend.rotations["rotation-1"] = map[string]any{
		"name":                  "cloudflare-api-token",
		"description":           "",
		"isAutoRotationEnabled": true,
		"projectId":             "project-1",
		"connectionId":          "connection-1",
		"environment":           "dev",
		"secretPath":            "/",
		"rotationInterval":      30,
		"rotateAtUtc":           map[string]any{"hours": 0, "minutes": 0},
		"parameters": map[string]any{
			"name": "infisical-rotated-token",
			"policies": []any{
				map[string]any{"effect": "allow", "scope": "account", "zoneIds": []any{}, "permissionGroupIds": []any{"account-group-1"}},
			},
			"allowedIps":    []any{},
			"disallowedIps": []any{},
		},
		"secretsMapping": map[string]any{"tokenId": "CLOUDFLARE_API_TOKEN_ID", "apiToken": "CLOUDFLARE_API_TOKEN"},
	}

	importResp := resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "rotation-1"}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatal(importResp.Diagnostics)
	}

	state := readCloudflareApiToken(t, r, importResp.State)
	want := cloudflareParameters(t, []attr.Value{
		cloudflarePolicy(t, "allow", "account", types.ListNull(types.StringType), "account-group-1"),
	}, types.ListNull(types.StringType), types.ListNull(types.StringType))
	if got := cloudflareStateParameters(t, state); !got.Equal(want) {
		t.Errorf("expected empty lists to import as null, got %v", got)
	}

	var model SecretRotationBaseResourceModel
	if diags := state.Get(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	if model.ProjectID.ValueString() != "project-1" || model.ConnectionID.ValueString() != "connection-1" || model.Environment.ValueString() != "dev" || model.SecretPath.ValueString() != "/" {
		t.Errorf("expected the import to fill in the parent fields, got %+v", model)
	}
	if !model.Description.IsNull() {
		t.Errorf("expected an empty description to stay null, got %v", model.Description)
	}
}

func TestSecretRotationCloudflareApiTokenReadWithoutID(t *testing.T) {
	r, backend, s := newCloudflareApiTokenTestResource(t)

	parameters := cloudflareParameters(t, []attr.Value{
		cloudflarePolicy(t, "allow", "account", types.ListNull(types.StringType), "account-group-1"),
	}, types.ListNull(types.StringType), types.ListNull(types.StringType))
	plan := cloudflarePlan(t, s, types.StringValue(""), parameters)
	state := tfsdk.State{Schema: s, Raw: plan.Raw}

	readResp := resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatal(readResp.Diagnostics)
	}
	if !readResp.State.Raw.IsNull() {
		t.Error("expected a read without an ID to remove the resource from state")
	}
	if backend.requests != 0 {
		t.Errorf("expected no API call for an empty ID, got %d", backend.requests)
	}
}

func TestCloudflareApiTokenPolicyZonesValidator(t *testing.T) {
	cases := []struct {
		name    string
		scope   string
		zoneIds types.List
		wantErr bool
	}{
		{name: "zones scope with zones", scope: "zones", zoneIds: cloudflareStringList(t, "zone-1")},
		{name: "zones scope without zones", scope: "zones", zoneIds: types.ListNull(types.StringType), wantErr: true},
		{name: "account scope without zones", scope: "account", zoneIds: types.ListNull(types.StringType)},
		{name: "account scope with zones", scope: "account", zoneIds: cloudflareStringList(t, "zone-1"), wantErr: true},
		{name: "all-zones scope with zones", scope: "all-zones", zoneIds: cloudflareStringList(t, "zone-1"), wantErr: true},
		{name: "unknown zones", scope: "zones", zoneIds: types.ListUnknown(types.StringType)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy, ok := cloudflarePolicy(t, "allow", tc.scope, tc.zoneIds, "group-1").(types.Object)
			if !ok {
				t.Fatal("expected a policy object")
			}
			resp := validator.ObjectResponse{}
			cloudflareApiTokenPolicyZonesValidator{}.ValidateObject(context.Background(), validator.ObjectRequest{
				Path:        path.Root("parameters").AtName("policies").AtListIndex(0),
				ConfigValue: policy,
			}, &resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantErr {
				t.Errorf("expected error=%v, got %v", tc.wantErr, resp.Diagnostics)
			}
		})
	}
}
