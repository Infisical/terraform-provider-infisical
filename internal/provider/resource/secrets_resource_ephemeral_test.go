package resource

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The response follows GET /api/v4/secrets in Infisical core (backend/src/server/routes/v4/secret-router.ts):
// the folder's own secrets in `secrets`, and one entry per import in `imports`, ordered by import position.
const ephemeralSecretsTestResponse = `{
  "secrets": [
    {"id": "1", "type": "shared", "version": 3, "secretKey": "DB_HOST", "secretValue": "folder-host", "secretValueHidden": false,
     "secretMetadata": [{"key": "owner", "value": "platform", "isEncrypted": false}]},
    {"id": "2", "type": "shared", "version": 1, "secretKey": "RESTRICTED", "secretValue": "<hidden-by-infisical>", "secretValueHidden": true},
    {"id": "3", "type": "personal", "version": 1, "secretKey": "PERSONAL", "secretValue": "mine", "secretValueHidden": false}
  ],
  "imports": [
    {"secretPath": "/shared", "environment": "prod", "secrets": [
      {"id": "4", "type": "shared", "version": 1, "secretKey": "DB_HOST", "secretValue": "first-import-host", "secretValueHidden": false},
      {"id": "5", "type": "shared", "version": 1, "secretKey": "API_KEY", "secretValue": "first-import-key", "secretValueHidden": false},
      {"id": "6", "type": "shared", "version": 1, "secretKey": "RESTRICTED", "secretValue": "imported-restricted", "secretValueHidden": false}
    ]},
    {"secretPath": "/common", "environment": "prod", "secrets": [
      {"id": "7", "type": "shared", "version": 2, "secretKey": "API_KEY", "secretValue": "second-import-key", "secretValueHidden": false},
      {"id": "8", "type": "shared", "version": 1, "secretKey": "LOG_LEVEL", "secretValue": "debug", "secretValueHidden": false}
    ]}
  ]
}`

type ephemeralSecretsFakeBackend struct {
	queries []url.Values
	status  int
	body    string
}

func newEphemeralSecretsTestResource(t *testing.T, backend *ephemeralSecretsFakeBackend) *ephemeralSecretsResource {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v4/secrets", func(w http.ResponseWriter, r *http.Request) {
		backend.queries = append(backend.queries, r.URL.Query())
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(backend.status)
		_, _ = w.Write([]byte(backend.body))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return &ephemeralSecretsResource{client: &infisical.Client{Config: infisical.Config{
		HttpClient:            resty.New().SetBaseURL(server.URL),
		IsMachineIdentityAuth: true,
	}}}
}

func openEphemeralSecrets(t *testing.T, r *ephemeralSecretsResource, includeImports *bool) (ephemeralSecretsResourceModel, *ephemeral.OpenResponse) {
	t.Helper()
	ctx := context.Background()

	var schemaResp ephemeral.SchemaResponse
	r.Schema(ctx, ephemeral.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("expected the schema to be an object type")
	}

	includeImportsValue := tftypes.NewValue(tftypes.Bool, nil)
	if includeImports != nil {
		includeImportsValue = tftypes.NewValue(tftypes.Bool, *includeImports)
	}
	config := tftypes.NewValue(objectType, map[string]tftypes.Value{
		"folder_path":     tftypes.NewValue(tftypes.String, "/app"),
		"env_slug":        tftypes.NewValue(tftypes.String, "prod"),
		"workspace_id":    tftypes.NewValue(tftypes.String, "project-id"),
		"include_imports": includeImportsValue,
		"secrets":         tftypes.NewValue(objectType.AttributeTypes["secrets"], nil),
	})

	resp := &ephemeral.OpenResponse{Result: tfsdk.EphemeralResultData{Schema: schemaResp.Schema, Raw: config}}
	r.Open(ctx, ephemeral.OpenRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: config}}, resp)

	var result ephemeralSecretsResourceModel
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.Result.Get(ctx, &result)...)
	}
	return result, resp
}

func TestEphemeralSecretsSendsListQuery(t *testing.T) {
	for _, tc := range []struct {
		name           string
		includeImports *bool
		want           string
	}{
		{name: "include_imports unset defaults to true", includeImports: nil, want: "true"},
		{name: "include_imports false", includeImports: new(bool), want: "false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &ephemeralSecretsFakeBackend{status: http.StatusOK, body: `{"secrets": []}`}
			result, resp := openEphemeralSecrets(t, newEphemeralSecretsTestResource(t, backend), tc.includeImports)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Open() diagnostics: %v", resp.Diagnostics)
			}
			if len(backend.queries) != 1 {
				t.Fatalf("expected one list request, got %d", len(backend.queries))
			}

			want := map[string]string{
				"projectId":                "project-id",
				"environment":              "prod",
				"secretPath":               "/app",
				"includeImports":           tc.want,
				"viewSecretValue":          "true",
				"expandSecretReferences":   "true",
				"recursive":                "false",
				"includePersonalOverrides": "false",
			}
			query := backend.queries[0]
			if len(query) != len(want) {
				t.Errorf("expected query %v, got %v", want, query)
			}
			for key, value := range want {
				if got := query.Get(key); got != value {
					t.Errorf("expected query param %s=%q, got %q", key, value, got)
				}
			}

			if result.IncludeImports.ValueBool() != (tc.want == "true") {
				t.Errorf("expected include_imports to be %s in the result, got %v", tc.want, result.IncludeImports)
			}
			if len(result.Secrets) != 0 {
				t.Errorf("expected no secrets, got %v", result.Secrets)
			}
		})
	}
}

func TestEphemeralSecretsMergesFolderAndImports(t *testing.T) {
	backend := &ephemeralSecretsFakeBackend{status: http.StatusOK, body: ephemeralSecretsTestResponse}
	result, resp := openEphemeralSecrets(t, newEphemeralSecretsTestResource(t, backend), nil)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Open() diagnostics: %v", resp.Diagnostics)
	}

	values := map[string]string{}
	for key, secret := range result.Secrets {
		values[key] = secret.Value.ValueString()
	}
	want := map[string]string{
		"DB_HOST":   "folder-host",
		"API_KEY":   "second-import-key",
		"LOG_LEVEL": "debug",
	}
	gotJSON, _ := json.Marshal(values)
	wantJSON, _ := json.Marshal(want)
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("expected secrets %s, got %s", wantJSON, gotJSON)
	}

	dbHost := result.Secrets["DB_HOST"]
	if dbHost.Version.ValueInt64() != 3 {
		t.Errorf("expected DB_HOST version 3, got %v", dbHost.Version)
	}
	wantMetadata := types.MapValueMust(types.StringType, map[string]attr.Value{"owner": types.StringValue("platform")})
	if !dbHost.Metadata.Equal(wantMetadata) {
		t.Errorf("expected DB_HOST metadata %v, got %v", wantMetadata, dbHost.Metadata)
	}
	if !result.Secrets["LOG_LEVEL"].Metadata.IsNull() {
		t.Errorf("expected LOG_LEVEL metadata to be null, got %v", result.Secrets["LOG_LEVEL"].Metadata)
	}
}

func TestEphemeralSecretsReportsAPIError(t *testing.T) {
	backend := &ephemeralSecretsFakeBackend{
		status: http.StatusNotFound,
		body:   `{"statusCode": 404, "message": "Folder with path '/app' in environment 'prod' was not found. Please ensure the environment slug and secret path is correct."}`,
	}
	_, resp := openEphemeralSecrets(t, newEphemeralSecretsTestResource(t, backend), nil)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Open() to fail when the folder does not exist")
	}
}
