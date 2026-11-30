package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// clearAuthEnv empties every environment variable that Configure reads, so that the shell of the
// person who runs the tests cannot change the result.
func clearAuthEnv(t *testing.T) {
	t.Helper()

	for _, name := range []string{
		infisical.INFISICAL_HOST_NAME,
		infisical.INFISICAL_SERVICE_TOKEN_NAME,
		infisical.INFISICAL_UNIVERSAL_AUTH_CLIENT_ID_NAME,
		infisical.INFISICAL_UNIVERSAL_AUTH_CLIENT_SECRET_NAME,
		infisical.INFISICAL_MACHINE_IDENTITY_ID_NAME,
		infisical.INFISICAL_OIDC_AUTH_TOKEN_NAME,
		infisical.INFISICAL_AUTH_JWT_NAME,
		infisical.INFISICAL_TOKEN_NAME,
		infisical.INFISICAL_KUBERNETES_SERVICE_ACCOUNT_TOKEN_NAME,
		infisical.INFISICAL_KUBERNETES_SERVICE_ACCOUNT_TOKEN_PATH_NAME,
		infisical.INFISICAL_AUTH_ORGANIZATION_SLUG_ENV_NAME,
		infisical.INFISICAL_AUTH_METHOD_NAME,
	} {
		t.Setenv(name, "")
	}
}

func newProviderServer(t *testing.T) tfprotov6.ProviderServer {
	t.Helper()

	server, err := providerserver.NewProtocol6WithError(New("test")())()
	if err != nil {
		t.Fatalf("expected the provider server to start, got: %v", err)
	}
	return server
}

// oidcProviderConfig builds a provider configuration that sets only host and auth.oidc. Every
// other attribute is null.
func oidcProviderConfig(t *testing.T, host string, oidc map[string]tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	ctx := context.Background()

	var schemaResp provider.SchemaResponse
	New("test")().Schema(ctx, provider.SchemaRequest{}, &schemaResp)

	rootType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("expected the provider schema to be an object")
	}
	authType, ok := rootType.AttributeTypes["auth"].(tftypes.Object)
	if !ok {
		t.Fatal("expected auth to be an object")
	}
	oidcType, ok := authType.AttributeTypes["oidc"].(tftypes.Object)
	if !ok {
		t.Fatal("expected auth.oidc to be an object")
	}

	oidcValue := tftypes.NewValue(oidcType, withNullAttributes(oidcType, oidc))
	authValue := tftypes.NewValue(authType, withNullAttributes(authType, map[string]tftypes.Value{"oidc": oidcValue}))
	rootValue := tftypes.NewValue(rootType, withNullAttributes(rootType, map[string]tftypes.Value{
		"host": tftypes.NewValue(tftypes.String, host),
		"auth": authValue,
	}))

	config, err := tfprotov6.NewDynamicValue(rootType, rootValue)
	if err != nil {
		t.Fatalf("expected the provider configuration to encode, got: %v", err)
	}
	return &config
}

func withNullAttributes(objectType tftypes.Object, values map[string]tftypes.Value) map[string]tftypes.Value {
	result := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		if value, ok := values[name]; ok {
			result[name] = value
			continue
		}
		result[name] = tftypes.NewValue(attributeType, nil)
	}
	return result
}

func errorSummaries(diagnostics []*tfprotov6.Diagnostic) []string {
	var summaries []string
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == tfprotov6.DiagnosticSeverityError {
			summaries = append(summaries, diagnostic.Summary+": "+diagnostic.Detail)
		}
	}
	return summaries
}

func TestProviderOidcAuthLogsInWithConfiguredJwt(t *testing.T) {
	clearAuthEnv(t)
	t.Setenv(infisical.INFISICAL_AUTH_JWT_NAME, "env-jwt")

	sentJwt := make(chan string, 1)
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/auth/oidc-auth/login" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}

		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("expected a JSON body, got: %v", err)
		}
		if body["identityId"] != "identity-id" {
			t.Errorf("expected identityId %q, got %q", "identity-id", body["identityId"])
		}
		sentJwt <- body["jwt"]

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"accessToken":"access-token"}`))
	}))
	t.Cleanup(backend.Close)

	resp, err := newProviderServer(t).ConfigureProvider(context.Background(), &tfprotov6.ConfigureProviderRequest{
		Config: oidcProviderConfig(t, backend.URL, map[string]tftypes.Value{
			"identity_id": tftypes.NewValue(tftypes.String, "identity-id"),
			"jwt":         tftypes.NewValue(tftypes.String, "config-jwt"),
		}),
	})
	if err != nil {
		t.Fatalf("expected ConfigureProvider to return, got: %v", err)
	}
	if errs := errorSummaries(resp.Diagnostics); len(errs) > 0 {
		t.Fatalf("expected no errors, got: %v", errs)
	}

	select {
	case got := <-sentJwt:
		if got != "config-jwt" {
			t.Errorf("expected the provider to log in with jwt %q, got %q", "config-jwt", got)
		}
	default:
		t.Fatal("expected the provider to call the OIDC login endpoint")
	}
}

func TestProviderOidcAuthJwtConflictsWithTokenEnvironmentVariableName(t *testing.T) {
	cases := []struct {
		name      string
		oidc      map[string]tftypes.Value
		wantError bool
	}{
		{
			name: "jwt only",
			oidc: map[string]tftypes.Value{
				"jwt": tftypes.NewValue(tftypes.String, "config-jwt"),
			},
		},
		{
			name: "token_environment_variable_name only",
			oidc: map[string]tftypes.Value{
				"token_environment_variable_name": tftypes.NewValue(tftypes.String, "CUSTOM_OIDC_JWT"),
			},
		},
		{
			name: "both",
			oidc: map[string]tftypes.Value{
				"jwt":                             tftypes.NewValue(tftypes.String, "config-jwt"),
				"token_environment_variable_name": tftypes.NewValue(tftypes.String, "CUSTOM_OIDC_JWT"),
			},
			wantError: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := newProviderServer(t).ValidateProviderConfig(context.Background(), &tfprotov6.ValidateProviderConfigRequest{
				Config: oidcProviderConfig(t, "https://app.infisical.com", tc.oidc),
			})
			if err != nil {
				t.Fatalf("expected ValidateProviderConfig to return, got: %v", err)
			}

			errs := errorSummaries(resp.Diagnostics)
			if tc.wantError && len(errs) == 0 {
				t.Error("expected an error when both jwt and token_environment_variable_name are set")
			}
			if !tc.wantError && len(errs) > 0 {
				t.Errorf("expected no errors, got: %v", errs)
			}
		})
	}
}

func TestProviderOidcAuthRejectsUnknownJwt(t *testing.T) {
	clearAuthEnv(t)

	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("expected no login with an unknown JWT, got: %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
	}))
	t.Cleanup(backend.Close)

	resp, err := newProviderServer(t).ConfigureProvider(context.Background(), &tfprotov6.ConfigureProviderRequest{
		Config: oidcProviderConfig(t, backend.URL, map[string]tftypes.Value{
			"identity_id": tftypes.NewValue(tftypes.String, "identity-id"),
			"jwt":         tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		}),
	})
	if err != nil {
		t.Fatalf("expected ConfigureProvider to return, got: %v", err)
	}

	errs := errorSummaries(resp.Diagnostics)
	if len(errs) != 1 || resp.Diagnostics[0].Summary != "Unknown OIDC JWT" {
		t.Errorf("expected one %q error, got: %v", "Unknown OIDC JWT", errs)
	}
}
