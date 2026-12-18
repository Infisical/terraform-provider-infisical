package infisicalclient

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	infisicalerrors "terraform-provider-infisical/internal/errors"

	"github.com/go-resty/resty/v2"
)

// identitySearchServer stands in for the identity search endpoint and hands back the
// request body the client sent. The outgoing filter is otherwise invisible -- the
// client returns only the decoded response -- and the filter is the part of this call
// that determines whether a name lookup is correct.
func identitySearchServer(t *testing.T, status int, body string) (Client, *[]byte) {
	t.Helper()

	var captured []byte

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/identities/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("the search endpoint is a POST, got %s", r.Method)
		}

		sent, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("reading request body: %v", err)
			return
		}
		captured = sent

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return Client{Config: Config{
		HostURL:               srv.URL,
		HttpClient:            resty.New().SetBaseURL(srv.URL),
		IsMachineIdentityAuth: true,
	}}, &captured
}

// A lookup by name has to mean that exact name. The API also accepts $contains and
// $in, either of which would let "prod" resolve to an identity named "prod-legacy":
// the operator is the difference between a lookup that is merely ambiguous and one
// that is quietly wrong. The page size matters for the same reason -- a page that
// cannot hold a second match makes duplicate names look unique to the caller.
func TestSearchIdentitiesByNameSendsExactMatchFilter(t *testing.T) {
	client, captured := identitySearchServer(t, http.StatusOK, `{"identities":[],"totalCount":0}`)

	if _, err := client.SearchIdentitiesByName("prod"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var sent struct {
		Limit  int `json:"limit"`
		Offset int `json:"offset"`
		Search struct {
			Name map[string]any `json:"name"`
		} `json:"search"`
	}
	if err := json.Unmarshal(*captured, &sent); err != nil {
		t.Fatalf("request body is not the JSON the API expects: %v (%s)", err, *captured)
	}

	if got, ok := sent.Search.Name["$eq"]; !ok || got != "prod" {
		t.Errorf("search.name.$eq must carry the requested name, got %v", sent.Search.Name)
	}
	for _, loose := range []string{"$contains", "$in"} {
		if _, ok := sent.Search.Name[loose]; ok {
			t.Errorf("%s matches names other than the one asked for, so it must not be sent", loose)
		}
	}
	if sent.Limit < 2 {
		t.Errorf("a page must be able to hold more than one match or duplicates look unique, got limit %d", sent.Limit)
	}
}

// Only the first page is fetched, so len(Identities) understates the duplicates once
// they overflow one page. TotalCount is the number a caller has to report, and the
// nested identity has to decode, since the ID inside it is the whole point of the call.
func TestSearchIdentitiesByNameKeepsTotalCountDistinctFromPage(t *testing.T) {
	client, _ := identitySearchServer(t, http.StatusOK,
		`{"identities":[{"identity":{"id":"id-1","name":"dup"}},{"identity":{"id":"id-2","name":"dup"}}],"totalCount":7}`)

	result, err := client.SearchIdentitiesByName("dup")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Identities) != 2 {
		t.Errorf("expected the 2 identities on the page, got %d", len(result.Identities))
	}
	if result.TotalCount != 7 {
		t.Errorf("totalCount must survive decoding so callers can report the real number of duplicates, got %d", result.TotalCount)
	}
	if result.Identities[0].Identity.ID != "id-1" {
		t.Errorf("the nested identity id must decode, got %q", result.Identities[0].Identity.ID)
	}
}

// A search that fails has not established that the name is unused. Reporting it as
// ErrNotFound would let a caller turn a permissions problem into "no such identity".
func TestSearchIdentitiesByNameDoesNotDisguiseFailureAsAbsence(t *testing.T) {
	client, _ := identitySearchServer(t, http.StatusForbidden,
		`{"statusCode":403,"message":"You do not have permission to read identities","reqId":"req-search"}`)

	_, err := client.SearchIdentitiesByName("prod")
	if err == nil {
		t.Fatal("expected an error when the search is rejected")
	}

	if errors.Is(err, ErrNotFound) {
		t.Error("a rejected search must not be reported as ErrNotFound: it cannot prove absence")
	}

	var apiErr *infisicalerrors.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("the API failure must stay classifiable, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("expected the 403 to be preserved, got %d", apiErr.StatusCode)
	}
}

// On create, isDisabled has three states on the wire: left out, true and false. A plain bool with
// omitempty could never send false, so the create requests use a pointer.
func TestIdentityCreateRequestsSendIsDisabledOnlyWhenSet(t *testing.T) {
	enabled, disabled := false, true

	for name, tc := range map[string]struct {
		isDisabled *bool
		want       string
	}{
		"not set": {isDisabled: nil, want: ""},
		"true":    {isDisabled: &disabled, want: "true"},
		"false":   {isDisabled: &enabled, want: "false"},
	} {
		t.Run(name, func(t *testing.T) {
			for _, request := range []any{
				CreateIdentityRequest{IsDisabled: tc.isDisabled},
				CreateProjectScopedIdentityRequest{IsDisabled: tc.isDisabled},
			} {
				if got := string(encodedField(t, request, "isDisabled")); got != tc.want {
					t.Errorf("%T: expected isDisabled %q, got %q", request, tc.want, got)
				}
			}
		})
	}
}

// The identity update endpoints drop isDisabled without an error, so sending it there would hide
// a missing status call.
func TestIdentityUpdateRequestsDoNotSendIsDisabled(t *testing.T) {
	for _, request := range []any{
		UpdateIdentityRequest{IdentityID: "i1", Name: "ci"},
		UpdateProjectScopedIdentityRequest{IdentityID: "i1", Name: "ci"},
	} {
		if got := encodedField(t, request, "isDisabled"); got != nil {
			t.Errorf("%T: expected no isDisabled, got %s", request, got)
		}
	}
}

func encodedField(t *testing.T, request any, field string) json.RawMessage {
	t.Helper()
	encoded, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &body); err != nil {
		t.Fatal(err)
	}
	return body[field]
}

// statusServer stands in for an identity status endpoint and records the request it received.
func statusServer(t *testing.T, status int, response string) (Client, *http.Request, *[]byte) {
	t.Helper()
	var received http.Request
	var body []byte
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		received = *r
		body, _ = io.ReadAll(r.Body)
		jsonResponse(status, response)(w, r)
	})
	return client, &received, &body
}

func TestUpdateIdentityStatusSendsFalse(t *testing.T) {
	client, received, body := statusServer(t, http.StatusOK, `{"identity":{"id":"i1","name":"ci","isDisabled":false}}`)

	response, err := client.UpdateIdentityStatus(UpdateIdentityStatusRequest{IdentityID: "i1", IsDisabled: false})
	if err != nil {
		t.Fatal(err)
	}
	if received.Method != http.MethodPatch || received.URL.Path != "/api/v1/identities/i1/status" {
		t.Errorf("expected PATCH /api/v1/identities/i1/status, got %s %s", received.Method, received.URL.Path)
	}
	if string(*body) != `{"isDisabled":false}` {
		t.Errorf("expected body {\"isDisabled\":false}, got %s", *body)
	}
	if response.Identity.ID != "i1" || response.Identity.IsDisabled {
		t.Errorf("unexpected response %+v", response.Identity)
	}
}

func TestUpdateProjectScopedIdentityStatusSendsTrue(t *testing.T) {
	client, received, body := statusServer(t, http.StatusOK, `{"identity":{"id":"i1","projectId":"p1","isDisabled":true}}`)

	identity, err := client.UpdateProjectScopedIdentityStatus(UpdateProjectScopedIdentityStatusRequest{ProjectID: "p1", IdentityID: "i1", IsDisabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if received.Method != http.MethodPatch || received.URL.Path != "/api/v1/projects/p1/identities/i1/status" {
		t.Errorf("expected PATCH /api/v1/projects/p1/identities/i1/status, got %s %s", received.Method, received.URL.Path)
	}
	if string(*body) != `{"isDisabled":true}` {
		t.Errorf("expected body {\"isDisabled\":true}, got %s", *body)
	}
	if !identity.IsDisabled {
		t.Error("expected isDisabled to be decoded from the response")
	}
}

func TestIdentityStatusReportsNotFound(t *testing.T) {
	notFound := `{"statusCode":404,"message":"Route PATCH:/api/v1/identities/i1/status not found"}`

	client, _, _ := statusServer(t, http.StatusNotFound, notFound)
	if _, err := client.UpdateIdentityStatus(UpdateIdentityStatusRequest{IdentityID: "i1"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("org: expected ErrNotFound, got %v", err)
	}

	client, _, _ = statusServer(t, http.StatusNotFound, notFound)
	if _, err := client.UpdateProjectScopedIdentityStatus(UpdateProjectScopedIdentityStatusRequest{ProjectID: "p1", IdentityID: "i1"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("project: expected ErrNotFound, got %v", err)
	}
}

func TestIdentityStatusKeepsAPIErrors(t *testing.T) {
	client, _, _ := statusServer(t, http.StatusBadRequest, `{"statusCode":400,"message":"Machine identity 'ci' belongs to another organization."}`)

	_, err := client.UpdateIdentityStatus(UpdateIdentityStatusRequest{IdentityID: "i1", IsDisabled: true})
	var apiErr *infisicalerrors.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("expected a 400 APIError, got %v", err)
	}
}

func TestGetIdentityDecodesIsDisabled(t *testing.T) {
	client := testClient(t, jsonResponse(http.StatusOK, `{"identity":{"identity":{"id":"i1","name":"ci","isDisabled":true},"role":"member","orgId":"o1"}}`))

	identity, err := client.GetIdentity(GetIdentityRequest{IdentityID: "i1"})
	if err != nil {
		t.Fatal(err)
	}
	if !identity.Identity.IsDisabled {
		t.Error("expected isDisabled to be decoded from the identity")
	}
}

func TestDeleteIdentityReportsNotFound(t *testing.T) {
	client := testClient(t, jsonResponse(http.StatusNotFound, `{"statusCode":404,"message":"Identity not found"}`))

	if _, err := client.DeleteIdentity(DeleteIdentityRequest{IdentityID: "gone"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
