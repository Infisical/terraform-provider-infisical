package infisicalclient

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// oidcLoginServer stands in for POST /api/v1/auth/oidc-auth/login and sends the JWT from the
// "jwt" field of the body to sentJwt.
func oidcLoginServer(t *testing.T, sentJwt chan<- string) http.HandlerFunc {
	t.Helper()

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/auth/oidc-auth/login" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}

		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("expected a JSON body, got: %v", err)
		}
		if body["identityId"] != "identity-id" {
			t.Errorf("expected identityId %q, got %q", "identity-id", body["identityId"])
		}
		sentJwt <- body["jwt"]

		jsonResponse(http.StatusOK, `{"accessToken":"access-token"}`)(w, r)
	}
}

func TestOidcMachineIdentityAuthJwtSource(t *testing.T) {
	cases := []struct {
		name         string
		configJwt    string
		tokenEnvName string
		env          map[string]string
		wantJwt      string
	}{
		{
			name:      "configured jwt wins over the environment",
			configJwt: "config-jwt",
			env:       map[string]string{INFISICAL_AUTH_JWT_NAME: "env-jwt"},
			wantJwt:   "config-jwt",
		},
		{
			name:    "default environment variable",
			env:     map[string]string{INFISICAL_AUTH_JWT_NAME: "env-jwt"},
			wantJwt: "env-jwt",
		},
		{
			name:         "custom environment variable",
			tokenEnvName: "CUSTOM_OIDC_JWT",
			env:          map[string]string{"CUSTOM_OIDC_JWT": "custom-env-jwt", INFISICAL_AUTH_JWT_NAME: "env-jwt"},
			wantJwt:      "custom-env-jwt",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for name, value := range tc.env {
				t.Setenv(name, value)
			}

			sentJwt := make(chan string, 1)
			client := testClient(t, oidcLoginServer(t, sentJwt))
			client.Config.IdentityId = "identity-id"
			client.Config.OidcJwt = tc.configJwt
			client.Config.OidcTokenEnvName = tc.tokenEnvName

			accessToken, err := client.OidcMachineIdentityAuth()
			if err != nil {
				t.Fatalf("expected the login to succeed, got: %v", err)
			}
			if accessToken != "access-token" {
				t.Errorf("expected access token %q, got %q", "access-token", accessToken)
			}
			if got := <-sentJwt; got != tc.wantJwt {
				t.Errorf("expected the client to send jwt %q, got %q", tc.wantJwt, got)
			}
		})
	}
}

func TestOidcMachineIdentityAuthWithoutJwt(t *testing.T) {
	t.Setenv(INFISICAL_AUTH_JWT_NAME, "")

	client := testClient(t, func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("expected no request without a JWT, got: %s %s", r.Method, r.URL.Path)
	})
	client.Config.IdentityId = "identity-id"

	_, err := client.OidcMachineIdentityAuth()
	if err == nil {
		t.Fatal("expected an error when no JWT is configured")
	}
	if !strings.Contains(err.Error(), "jwt") || !strings.Contains(err.Error(), INFISICAL_AUTH_JWT_NAME) {
		t.Errorf("expected the error to name the jwt attribute and %s, got: %v", INFISICAL_AUTH_JWT_NAME, err)
	}
}
