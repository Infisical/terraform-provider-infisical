package infisicalclient

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	infisicalerrors "terraform-provider-infisical/internal/errors"
)

const samlConfigURL = "/api/v1/sso/saml/config"

func TestGetSamlConfig(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != samlConfigURL {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("expected no query, the API reads the organization from the token, got %q", r.URL.RawQuery)
		}
		jsonResponse(http.StatusOK, `{
			"id": "cfg-1",
			"organization": "org-1",
			"orgId": "org-1",
			"authProvider": "okta-saml",
			"isActive": true,
			"entryPoint": "https://example.okta.com/sso",
			"issuer": "http://www.okta.com/exk123",
			"cert": "PEM",
			"lastUsed": null,
			"enableGroupSync": false,
			"mfaSignalAttribute": "session.amr",
			"mfaAuthnContexts": ["ctx-a"],
			"mfaAttributeValues": null,
			"acsUrl": "https://app.infisical.com/api/v1/sso/saml2/cfg-1",
			"spEntityId": "https://app.infisical.com"
		}`)(w, r)
	})

	config, err := client.GetSamlConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if config.ID != "cfg-1" || config.OrgID != "org-1" || config.AuthProvider != "okta-saml" || !config.IsActive {
		t.Errorf("unexpected identity fields: %+v", config)
	}
	if config.EntryPoint != "https://example.okta.com/sso" || config.Issuer != "http://www.okta.com/exk123" || config.Cert != "PEM" {
		t.Errorf("unexpected connection fields: %+v", config)
	}
	if config.MfaSignalAttribute == nil || *config.MfaSignalAttribute != "session.amr" {
		t.Errorf("unexpected mfaSignalAttribute: %v", config.MfaSignalAttribute)
	}
	if len(config.MfaAuthnContexts) != 1 || config.MfaAuthnContexts[0] != "ctx-a" {
		t.Errorf("unexpected mfaAuthnContexts: %v", config.MfaAuthnContexts)
	}
	if config.MfaAttributeValues != nil {
		t.Errorf("expected null mfaAttributeValues to decode as nil, got %v", config.MfaAttributeValues)
	}
	if config.AcsURL != "https://app.infisical.com/api/v1/sso/saml2/cfg-1" || config.SpEntityID != "https://app.infisical.com" {
		t.Errorf("unexpected acsUrl or spEntityId: %+v", config)
	}
}

// The request must carry false and null explicitly. On PATCH an omitted field keeps its stored value, so
// dropping them would make it impossible to turn a flag off or clear an MFA field.
func TestSamlConfigRequestSendsFalseAndNull(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPatch} {
		t.Run(method, func(t *testing.T) {
			var body map[string]any
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != method || r.URL.Path != samlConfigURL {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				raw, _ := io.ReadAll(r.Body)
				if err := json.Unmarshal(raw, &body); err != nil {
					t.Fatalf("request body is not JSON: %v", err)
				}
				jsonResponse(http.StatusOK, `{"id":"cfg-1","orgId":"org-1","isActive":false,"authProvider":"okta-saml"}`)(w, r)
			})

			request := SamlConfigRequest{
				AuthProvider: "okta-saml",
				EntryPoint:   "https://example.okta.com/sso",
				Issuer:       "issuer",
				Cert:         "PEM",
			}

			var err error
			if method == http.MethodPost {
				err = client.CreateSamlConfig(request)
			} else {
				err = client.UpdateSamlConfig(request)
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			want := map[string]any{
				"authProvider":       "okta-saml",
				"isActive":           false,
				"entryPoint":         "https://example.okta.com/sso",
				"issuer":             "issuer",
				"cert":               "PEM",
				"enableGroupSync":    false,
				"mfaSignalAttribute": nil,
				"mfaAuthnContexts":   nil,
				"mfaAttributeValues": nil,
			}
			if len(body) != len(want) {
				t.Errorf("expected %d fields, got %d: %v", len(want), len(body), body)
			}
			for key, value := range want {
				got, ok := body[key]
				if !ok {
					t.Errorf("field %q missing from the request body", key)
					continue
				}
				if got != value {
					t.Errorf("field %q: expected %v, got %v", key, value, got)
				}
			}
		})
	}
}

func TestSamlConfigNotFound(t *testing.T) {
	client := testClient(t, jsonResponse(http.StatusNotFound,
		`{"statusCode":404,"message":"SAML configuration for organization with ID 'org-1' not found","error":"NotFound"}`))

	if _, err := client.GetSamlConfig(); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound from get, got: %v", err)
	}
	if err := client.UpdateSamlConfig(SamlConfigRequest{}); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound from update, got: %v", err)
	}
	if err := client.DeleteSamlConfig(); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound from delete, got: %v", err)
	}
}

func TestCreateSamlConfigConflict(t *testing.T) {
	client := testClient(t, jsonResponse(http.StatusConflict,
		`{"statusCode":409,"message":"A SAML configuration already exists for organization with ID 'org-1'.","error":"Conflict"}`))

	err := client.CreateSamlConfig(SamlConfigRequest{AuthProvider: "okta-saml"})
	var apiErr *infisicalerrors.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected an APIError, got: %v", err)
	}
	if apiErr.StatusCode != http.StatusConflict {
		t.Errorf("expected status 409, got %d", apiErr.StatusCode)
	}
}
