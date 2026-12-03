package infisicalclient

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"

	infisicalerrors "terraform-provider-infisical/internal/errors"
)

const (
	ldapConfigURL    = "/api/v1/sso/ldap/config"
	ldapGroupMapsURL = "/api/v1/sso/ldap/config/cfg-1/group-maps"
)

func TestGetLdapConfig(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != ldapConfigURL {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("expected no query, the API reads the organization from the token, got %q", r.URL.RawQuery)
		}
		jsonResponse(http.StatusOK, `{
			"id": "cfg-1",
			"orgId": "org-1",
			"organization": "org-1",
			"isActive": true,
			"url": "ldaps://ldap.example.com:636",
			"bindDN": "cn=infisical,dc=example,dc=com",
			"bindPass": "secret",
			"uniqueUserAttribute": "uidNumber",
			"searchBase": "ou=people,dc=example,dc=com",
			"searchFilter": "(uid={{username}})",
			"groupSearchBase": "ou=groups,dc=example,dc=com",
			"groupSearchFilter": "(member={{.UserDN}})",
			"caCert": "CA",
			"clientCertificate": "CERT",
			"hasClientKeyCertificate": true
		}`)(w, r)
	})

	config, err := client.GetLdapConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := LdapConfig{
		ID:                      "cfg-1",
		OrgID:                   "org-1",
		IsActive:                true,
		URL:                     "ldaps://ldap.example.com:636",
		BindDN:                  "cn=infisical,dc=example,dc=com",
		BindPass:                "secret",
		UniqueUserAttribute:     "uidNumber",
		SearchBase:              "ou=people,dc=example,dc=com",
		SearchFilter:            "(uid={{username}})",
		GroupSearchBase:         "ou=groups,dc=example,dc=com",
		GroupSearchFilter:       "(member={{.UserDN}})",
		CaCert:                  "CA",
		ClientCertificate:       "CERT",
		HasClientKeyCertificate: true,
	}
	if config != want {
		t.Errorf("unexpected config:\n got: %+v\nwant: %+v", config, want)
	}
}

func TestLdapConfigRequestBody(t *testing.T) {
	empty := ""
	bindPass := "secret"

	tests := []struct {
		name    string
		request LdapConfigRequest
		want    map[string]any
	}{
		{
			name:    "nil secrets are omitted",
			request: LdapConfigRequest{URL: "ldap://ldap.example.com", BindDN: "cn=admin", SearchBase: "dc=example"},
			want: map[string]any{
				"isActive": false, "url": "ldap://ldap.example.com", "bindDN": "cn=admin",
				"uniqueUserAttribute": "", "searchBase": "dc=example", "searchFilter": "",
				"groupSearchBase": "", "groupSearchFilter": "", "caCert": "", "clientCertificate": "",
			},
		},
		{
			name: "set secrets are sent, an empty client key clears it",
			request: LdapConfigRequest{
				URL: "ldap://ldap.example.com", BindDN: "cn=admin", SearchBase: "dc=example",
				BindPass: &bindPass, ClientKeyCertificate: &empty,
			},
			want: map[string]any{
				"isActive": false, "url": "ldap://ldap.example.com", "bindDN": "cn=admin",
				"uniqueUserAttribute": "", "searchBase": "dc=example", "searchFilter": "",
				"groupSearchBase": "", "groupSearchFilter": "", "caCert": "", "clientCertificate": "",
				"bindPass": "secret", "clientKeyCertificate": "",
			},
		},
	}

	for _, test := range tests {
		for _, method := range []string{http.MethodPost, http.MethodPatch} {
			t.Run(test.name+" "+method, func(t *testing.T) {
				var body map[string]any
				client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Method != method || r.URL.Path != ldapConfigURL {
						t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					}
					raw, _ := io.ReadAll(r.Body)
					if err := json.Unmarshal(raw, &body); err != nil {
						t.Fatalf("request body is not JSON: %v", err)
					}
					jsonResponse(http.StatusOK, `{"id":"cfg-1","orgId":"org-1","isActive":false}`)(w, r)
				})

				var err error
				if method == http.MethodPost {
					err = client.CreateLdapConfig(test.request)
				} else {
					err = client.UpdateLdapConfig(test.request)
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if !reflect.DeepEqual(body, test.want) {
					t.Errorf("unexpected request body:\n got: %v\nwant: %v", body, test.want)
				}
			})
		}
	}
}

func TestLdapConfigNotFound(t *testing.T) {
	client := testClient(t, jsonResponse(http.StatusNotFound,
		`{"statusCode":404,"message":"LDAP configuration for organization with ID 'org-1' not found","error":"NotFound"}`))

	if _, err := client.GetLdapConfig(); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound from get, got: %v", err)
	}
	if err := client.UpdateLdapConfig(LdapConfigRequest{}); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound from update, got: %v", err)
	}
	if err := client.DeleteLdapConfig(); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound from delete, got: %v", err)
	}
	if _, err := client.ListLdapGroupMaps("cfg-1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound from group map list, got: %v", err)
	}
	if err := client.DeleteLdapGroupMap(DeleteLdapGroupMapRequest{LdapConfigID: "cfg-1", GroupMapID: "map-1"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound from group map delete, got: %v", err)
	}
}

func TestCreateLdapConfigConflict(t *testing.T) {
	client := testClient(t, jsonResponse(http.StatusConflict,
		`{"statusCode":409,"message":"An LDAP configuration already exists for organization with ID 'org-1'.","error":"Conflict"}`))

	err := client.CreateLdapConfig(LdapConfigRequest{})
	var apiErr *infisicalerrors.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected an APIError, got: %v", err)
	}
	if apiErr.StatusCode != http.StatusConflict {
		t.Errorf("expected status 409, got %d", apiErr.StatusCode)
	}
}

func TestDeleteLdapConfig(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != ldapConfigURL {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(http.StatusOK, `{"id":"cfg-1","orgId":"org-1","isActive":false}`)(w, r)
	})

	if err := client.DeleteLdapConfig(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestListLdapGroupMaps(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != ldapGroupMapsURL {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(http.StatusOK, `[
			{"id":"map-1","ldapConfigId":"cfg-1","ldapGroupCN":"Engineering","group":{"id":"grp-1","name":"Engineering","slug":"engineering"}},
			{"id":"map-2","ldapConfigId":"cfg-1","ldapGroupCN":"ops","group":{"id":"grp-2","name":"Ops","slug":"ops"}}
		]`)(w, r)
	})

	groupMaps, err := client.ListLdapGroupMaps("cfg-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []LdapGroupMap{
		{ID: "map-1", LdapGroupCN: "Engineering", Group: LdapGroupMapGroup{Slug: "engineering"}},
		{ID: "map-2", LdapGroupCN: "ops", Group: LdapGroupMapGroup{Slug: "ops"}},
	}
	if !reflect.DeepEqual(groupMaps, want) {
		t.Errorf("unexpected group maps:\n got: %+v\nwant: %+v", groupMaps, want)
	}
}

func TestCreateLdapGroupMap(t *testing.T) {
	var body map[string]any
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != ldapGroupMapsURL {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("request body is not JSON: %v", err)
		}
		jsonResponse(http.StatusOK, `{"id":"map-1","ldapConfigId":"cfg-1","ldapGroupCN":"Engineering","groupId":"grp-1"}`)(w, r)
	})

	groupMap, err := client.CreateLdapGroupMap(CreateLdapGroupMapRequest{
		LdapConfigID: "cfg-1",
		LdapGroupCN:  "engineering",
		GroupSlug:    "engineering",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if groupMap.ID != "map-1" || groupMap.LdapGroupCN != "Engineering" {
		t.Errorf("unexpected group map: %+v", groupMap)
	}

	want := map[string]any{"ldapGroupCN": "engineering", "groupSlug": "engineering"}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("unexpected request body:\n got: %v\nwant: %v", body, want)
	}
}

func TestDeleteLdapGroupMap(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != ldapGroupMapsURL+"/map-1" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		jsonResponse(http.StatusOK, `{"id":"map-1","ldapConfigId":"cfg-1","ldapGroupCN":"Engineering","groupId":"grp-1"}`)(w, r)
	})

	if err := client.DeleteLdapGroupMap(DeleteLdapGroupMapRequest{LdapConfigID: "cfg-1", GroupMapID: "map-1"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
