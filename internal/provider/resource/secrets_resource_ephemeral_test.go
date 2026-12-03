package resource

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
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
    {"id": "3", "type": "personal", "version": 1, "secretKey": "PERSONAL", "secretValue": "mine", "secretValueHidden": false}
  ],
  "imports": [
    {"secretPath": "/shared", "environment": "prod", "secrets": [
      {"id": "4", "type": "shared", "version": 1, "secretKey": "DB_HOST", "secretValue": "first-import-host", "secretValueHidden": false},
      {"id": "5", "type": "shared", "version": 1, "secretKey": "API_KEY", "secretValue": "first-import-key", "secretValueHidden": false}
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
	// Served instead of body when the request sets viewSecretValue=false, if set.
	bodyWithoutValues string
}

func newEphemeralSecretsTestResource(t *testing.T, backend *ephemeralSecretsFakeBackend) *ephemeralSecretsResource {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v4/secrets", func(w http.ResponseWriter, r *http.Request) {
		backend.queries = append(backend.queries, r.URL.Query())
		body := backend.body
		if r.URL.Query().Get("viewSecretValue") == "false" && backend.bodyWithoutValues != "" {
			body = backend.bodyWithoutValues
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(backend.status)
		_, _ = w.Write([]byte(body))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return &ephemeralSecretsResource{client: &infisical.Client{Config: infisical.Config{
		HttpClient:            resty.New().SetBaseURL(server.URL),
		IsMachineIdentityAuth: true,
	}}}
}

// openEphemeralSecrets opens the resource with the given optional bool attributes set; the ones left out are null.
func openEphemeralSecrets(t *testing.T, r *ephemeralSecretsResource, options map[string]bool) (ephemeralSecretsResourceModel, *ephemeral.OpenResponse) {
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

	attributes := map[string]tftypes.Value{
		"secret_path":              tftypes.NewValue(tftypes.String, "/app"),
		"environment":              tftypes.NewValue(tftypes.String, "prod"),
		"project_id":               tftypes.NewValue(tftypes.String, "project-id"),
		"include_imports":          tftypes.NewValue(tftypes.Bool, nil),
		"view_secret_value":        tftypes.NewValue(tftypes.Bool, nil),
		"expand_secret_references": tftypes.NewValue(tftypes.Bool, nil),
		"secrets":                  tftypes.NewValue(objectType.AttributeTypes["secrets"], nil),
	}
	for name, value := range options {
		attributes[name] = tftypes.NewValue(tftypes.Bool, value)
	}
	config := tftypes.NewValue(objectType, attributes)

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
		name                string
		options             map[string]bool
		wantIncludeImports  bool
		wantViewSecretValue bool
		wantExpand          bool
	}{
		{name: "unset options default to true", wantIncludeImports: true, wantViewSecretValue: true, wantExpand: true},
		{name: "include_imports false", options: map[string]bool{"include_imports": false}, wantViewSecretValue: true, wantExpand: true},
		{name: "view_secret_value false", options: map[string]bool{"view_secret_value": false}, wantIncludeImports: true, wantExpand: true},
		{name: "expand_secret_references false", options: map[string]bool{"expand_secret_references": false}, wantIncludeImports: true, wantViewSecretValue: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &ephemeralSecretsFakeBackend{status: http.StatusOK, body: `{"secrets": []}`}
			result, resp := openEphemeralSecrets(t, newEphemeralSecretsTestResource(t, backend), tc.options)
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
				"includeImports":           strconv.FormatBool(tc.wantIncludeImports),
				"viewSecretValue":          strconv.FormatBool(tc.wantViewSecretValue),
				"expandSecretReferences":   strconv.FormatBool(tc.wantExpand),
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

			if result.IncludeImports.ValueBool() != tc.wantIncludeImports {
				t.Errorf("expected include_imports to be %v in the result, got %v", tc.wantIncludeImports, result.IncludeImports)
			}
			if result.ExpandSecretReferences.ValueBool() != tc.wantExpand {
				t.Errorf("expected expand_secret_references to be %v in the result, got %v", tc.wantExpand, result.ExpandSecretReferences)
			}
			if result.ViewSecretValue.ValueBool() != tc.wantViewSecretValue {
				t.Errorf("expected view_secret_value to be %v in the result, got %v", tc.wantViewSecretValue, result.ViewSecretValue)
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

// With viewSecretValue=false the API masks every value and sets secretValueHidden on every secret, in the
// folder and in imports (reshapeBridgeSecret and fnSecretsV2FromImports in Infisical core).
const ephemeralSecretsHiddenValuesTestResponse = `{
  "secrets": [
    {"id": "1", "type": "shared", "version": 3, "secretKey": "DB_HOST", "secretValue": "<hidden-by-infisical>", "secretValueHidden": true},
    {"id": "3", "type": "personal", "version": 1, "secretKey": "PERSONAL", "secretValue": "<hidden-by-infisical>", "secretValueHidden": true}
  ],
  "imports": [
    {"secretPath": "/shared", "environment": "prod", "secrets": [
      {"id": "4", "type": "shared", "version": 1, "secretKey": "DB_HOST", "secretValue": "<hidden-by-infisical>", "secretValueHidden": true},
      {"id": "5", "type": "shared", "version": 2, "secretKey": "API_KEY", "secretValue": "<hidden-by-infisical>", "secretValueHidden": true}
    ]}
  ]
}`

func TestEphemeralSecretsWithoutValuesKeepsEveryKey(t *testing.T) {
	backend := &ephemeralSecretsFakeBackend{status: http.StatusOK, body: ephemeralSecretsHiddenValuesTestResponse}
	result, resp := openEphemeralSecrets(t, newEphemeralSecretsTestResource(t, backend), map[string]bool{"view_secret_value": false})
	if resp.Diagnostics.HasError() {
		t.Fatalf("Open() diagnostics: %v", resp.Diagnostics)
	}

	versions := map[string]int64{}
	for key, secret := range result.Secrets {
		if !secret.Value.IsNull() {
			t.Errorf("expected %s to have a null value, got %v", key, secret.Value)
		}
		versions[key] = secret.Version.ValueInt64()
	}
	gotJSON, _ := json.Marshal(versions)
	wantJSON, _ := json.Marshal(map[string]int64{"DB_HOST": 3, "API_KEY": 2})
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("expected secret versions %s, got %s", wantJSON, gotJSON)
	}
	if len(backend.queries) != 1 {
		t.Errorf("expected one list request without values, got %d", len(backend.queries))
	}
}

func TestEphemeralSecretsChecksImportOwnershipWithoutValues(t *testing.T) {
	backend := &ephemeralSecretsFakeBackend{status: http.StatusOK, body: ephemeralSecretsTestResponse}
	_, resp := openEphemeralSecrets(t, newEphemeralSecretsTestResource(t, backend), nil)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Open() diagnostics: %v", resp.Diagnostics)
	}
	if len(backend.queries) != 2 {
		t.Fatalf("expected a list with values and one without, got %d requests", len(backend.queries))
	}
	if got := backend.queries[1].Get("viewSecretValue"); got != "false" {
		t.Errorf("expected the second list to set viewSecretValue=false, got %q", got)
	}
}

// With values requested, fnSecretsV2FromImports in Infisical core drops imported secrets whose value the identity
// can't read. Without values it keeps every secret the identity can describe, so /prod still owns DB_PASSWORD.
func TestEphemeralSecretsFailsWhenWinningImportIsUnreadable(t *testing.T) {
	backend := &ephemeralSecretsFakeBackend{
		status: http.StatusOK,
		body: `{
  "secrets": [],
  "imports": [
    {"secretPath": "/defaults", "environment": "prod", "secrets": [
      {"id": "1", "type": "shared", "version": 1, "secretKey": "DB_PASSWORD", "secretValue": "dev", "secretValueHidden": false},
      {"id": "2", "type": "shared", "version": 1, "secretKey": "LOG_LEVEL", "secretValue": "info", "secretValueHidden": false}
    ]},
    {"secretPath": "/prod", "environment": "prod", "secrets": []}
  ]
}`,
		bodyWithoutValues: `{
  "secrets": [],
  "imports": [
    {"secretPath": "/defaults", "environment": "prod", "secrets": [
      {"id": "1", "type": "shared", "version": 1, "secretKey": "DB_PASSWORD", "secretValue": "<hidden-by-infisical>", "secretValueHidden": true},
      {"id": "2", "type": "shared", "version": 1, "secretKey": "LOG_LEVEL", "secretValue": "<hidden-by-infisical>", "secretValueHidden": true}
    ]},
    {"secretPath": "/prod", "environment": "prod", "secrets": [
      {"id": "3", "type": "shared", "version": 4, "secretKey": "DB_PASSWORD", "secretValue": "<hidden-by-infisical>", "secretValueHidden": true},
      {"id": "4", "type": "shared", "version": 1, "secretKey": "PROD_ONLY", "secretValue": "<hidden-by-infisical>", "secretValueHidden": true}
    ]}
  ]
}`,
	}
	_, resp := openEphemeralSecrets(t, newEphemeralSecretsTestResource(t, backend), nil)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected Open() to fail when the import Infisical resolves a key to is unreadable")
	}
	detail := resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(detail, "DB_PASSWORD, PROD_ONLY") || strings.Contains(detail, "LOG_LEVEL") {
		t.Errorf("expected the error to name DB_PASSWORD and PROD_ONLY only, got %q", detail)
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
