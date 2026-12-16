package infisicalclient

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	infisicalerrors "terraform-provider-infisical/internal/errors"

	"github.com/go-resty/resty/v2"
)

// orgLookupServer stands in for the two endpoints GetOrganizationBySlug consults.
// A handler is registered per path so a test can fail one source, both, or neither.
// Retries are deliberately not configured: these tests assert error plumbing, and a
// 5xx would otherwise be retried before the error surfaces.
func orgLookupServer(t *testing.T, details, subOrgs http.HandlerFunc) Client {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/identities/details", details)
	mux.HandleFunc("/api/v1/sub-organizations", subOrgs)

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return Client{Config: Config{
		HostURL:               srv.URL,
		HttpClient:            resty.New().SetBaseURL(srv.URL),
		IsMachineIdentityAuth: true,
	}}
}

// A machine identity created inside a sub-organization is rejected by both sources:
// the details endpoint 500s because the identity belongs to no root organization, and
// the sub-organization list is authorized against that same root. Neither cause may be
// flattened into text -- a caller must still be able to classify both -- and the result
// must not masquerade as ErrNotFound, since an unavailable source cannot prove absence.
func TestGetOrganizationBySlugBothLookupsFail(t *testing.T) {
	client := orgLookupServer(t,
		jsonResponse(http.StatusInternalServerError, `{"statusCode":500,"message":"Something went wrong","reqId":"req-details"}`),
		jsonResponse(http.StatusForbidden, `{"statusCode":403,"message":"You are not a member of this organization","reqId":"req-list"}`),
	)

	_, err := client.GetOrganizationBySlug("some-sub-org")
	if err == nil {
		t.Fatal("expected an error when both organization lookups fail")
	}

	if errors.Is(err, ErrNotFound) {
		t.Error("a failed lookup must not be reported as ErrNotFound: an unavailable source cannot prove absence")
	}

	// Both causes must stay classifiable, so a caller can tell a 403 from a 500.
	// What matters is that both are reachable in the error tree, not how the tree is
	// shaped: two %w verbs, a wrapper around errors.Join, or any other arrangement
	// errors.Is/errors.As can traverse are all acceptable.
	statuses := map[int]bool{}
	for _, apiErr := range collectAPIErrors(err) {
		statuses[apiErr.StatusCode] = true
	}
	for _, want := range []int{http.StatusInternalServerError, http.StatusForbidden} {
		if !statuses[want] {
			t.Errorf("status %d is not discoverable in the error tree of %T: %v", want, err, err)
		}
	}

	// errors.As on the joined error must reach a cause too, not just the leaves.
	var apiErr *infisicalerrors.APIError
	if !errors.As(err, &apiErr) {
		t.Error("errors.As must traverse the joined error to reach an APIError cause")
	}

	// The actionable guidance stays in the message the user actually reads.
	if got := err.Error(); !strings.Contains(got, "created inside a sub-organization") {
		t.Errorf("error message should explain the sub-organization identity cause, got: %s", got)
	}
}

// Only the details endpoint fails: the slug is genuinely absent from the sub-org list,
// but absence cannot be claimed while a source is down, so the cause must surface.
func TestGetOrganizationBySlugDetailsFailureIsNotAbsence(t *testing.T) {
	client := orgLookupServer(t,
		jsonResponse(http.StatusInternalServerError, `{"statusCode":500,"message":"boom","reqId":"req-details"}`),
		jsonResponse(http.StatusOK, `{"organizations":[],"totalCount":0}`),
	)

	_, err := client.GetOrganizationBySlug("missing")
	if err == nil {
		t.Fatal("expected an error when the identity organization lookup fails")
	}
	if errors.Is(err, ErrNotFound) {
		t.Error("must not report ErrNotFound while the identity organization lookup is failing")
	}

	var apiErr *infisicalerrors.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("cause should stay classifiable, got %T", err)
	}
	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected the 500 cause to surface, got %d", apiErr.StatusCode)
	}
}

// Only the sub-organization list fails, and the slug does not match the identity's own
// organization: same rule, the cause must surface rather than a bare not-found.
func TestGetOrganizationBySlugListFailureIsNotAbsence(t *testing.T) {
	client := orgLookupServer(t,
		jsonResponse(http.StatusOK, `{"identityDetails":{"organization":{"id":"11111111-1111-1111-1111-111111111111","name":"Root","slug":"root-org"}}}`),
		jsonResponse(http.StatusForbidden, `{"statusCode":403,"message":"forbidden","reqId":"req-list"}`),
	)

	_, err := client.GetOrganizationBySlug("some-sub-org")
	if err == nil {
		t.Fatal("expected an error when the sub-organization lookup fails")
	}
	if errors.Is(err, ErrNotFound) {
		t.Error("must not report ErrNotFound while the sub-organization lookup is failing")
	}

	var apiErr *infisicalerrors.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("cause should stay classifiable, got %T", err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("expected the 403 cause to surface, got %d", apiErr.StatusCode)
	}
}

// ErrNotFound is reserved for the one case that proves absence: both sources answered
// and neither carried the slug. The data source relies on this to raise "not found"
// rather than an opaque failure.
func TestGetOrganizationBySlugNotFoundOnlyWhenBothSourcesAnswer(t *testing.T) {
	client := orgLookupServer(t,
		jsonResponse(http.StatusOK, `{"identityDetails":{"organization":{"id":"11111111-1111-1111-1111-111111111111","name":"Root","slug":"root-org"}}}`),
		jsonResponse(http.StatusOK, `{"organizations":[{"id":"22222222-2222-2222-2222-222222222222","name":"Sub","slug":"sub-org","parentOrgId":"11111111-1111-1111-1111-111111111111"}],"totalCount":1}`),
	)

	if _, err := client.GetOrganizationBySlug("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound when both lookups succeed and neither matches, got %v", err)
	}
}

// The two resolution paths: the identity's own organization and the sub-organization
// list. Matching is exact -- a case variant must not resolve.
func TestGetOrganizationBySlugResolves(t *testing.T) {
	details := jsonResponse(http.StatusOK, `{"identityDetails":{"organization":{"id":"11111111-1111-1111-1111-111111111111","name":"Root","slug":"root-org"}}}`)
	subOrgs := jsonResponse(http.StatusOK, `{"organizations":[{"id":"22222222-2222-2222-2222-222222222222","name":"Sub","slug":"sub-org","parentOrgId":"11111111-1111-1111-1111-111111111111"}],"totalCount":1}`)

	cases := []struct {
		name     string
		slug     string
		wantID   string
		wantName string
		wantErr  bool
	}{
		{name: "own organization", slug: "root-org", wantID: "11111111-1111-1111-1111-111111111111", wantName: "Root"},
		{name: "sub-organization", slug: "sub-org", wantID: "22222222-2222-2222-2222-222222222222", wantName: "Sub"},
		{name: "case variant does not match", slug: "Sub-Org", wantErr: true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := orgLookupServer(t, details, subOrgs)
			org, err := client.GetOrganizationBySlug(c.slug)
			if c.wantErr {
				if !errors.Is(err, ErrNotFound) {
					t.Fatalf("expected ErrNotFound for %q, got %v", c.slug, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if org.ID != c.wantID || org.Name != c.wantName || org.Slug != c.slug {
				t.Errorf("got %+v, want id=%s name=%s slug=%s", org, c.wantID, c.wantName, c.slug)
			}
		})
	}
}

func fakeJWT(t *testing.T, payload string) string {
	t.Helper()
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + enc([]byte(payload)) + ".sig"
}

func TestAccessTokenOrgID(t *testing.T) {
	for name, tc := range map[string]struct {
		token string
		want  string
	}{
		"sub-org scoped token": {token: fakeJWT(t, `{"identityId":"i1","orgId":"sub-org","rootOrgId":"root-org"}`), want: "sub-org"},
		"root scoped token":    {token: fakeJWT(t, `{"identityId":"i1","orgId":"root-org","rootOrgId":"root-org"}`), want: "root-org"},
		"token without claim":  {token: fakeJWT(t, `{"identityId":"i1"}`), want: ""},
		"padded payload":       {token: "h." + base64.URLEncoding.EncodeToString([]byte(`{"orgId":"sub-org"}`)) + ".s", want: "sub-org"},
		"opaque token":         {token: "st.abc.def.ghi", want: ""},
		"empty":                {token: "", want: ""},
		"payload not base64":   {token: "h.%%%.s", want: ""},
		"payload not json":     {token: "h." + base64.RawURLEncoding.EncodeToString([]byte("nope")) + ".s", want: ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got := accessTokenOrgID(tc.token); got != tc.want {
				t.Errorf("accessTokenOrgID(%q) = %q, want %q", tc.token, got, tc.want)
			}
		})
	}
}

// Identity details always report the root org, so a token scoped to a sub-org must win over it.
func TestGetSessionOrganizationIDPrefersTokenScope(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/identities/details",
		jsonResponse(http.StatusOK, `{"identityDetails":{"organization":{"id":"root-org","name":"Root","slug":"root"}}}`))
	client := testClient(t, mux.ServeHTTP)

	client.Config.HttpClient.SetAuthToken(fakeJWT(t, `{"orgId":"sub-org","rootOrgId":"root-org"}`))
	if got, err := client.GetSessionOrganizationID(); err != nil || got != "sub-org" {
		t.Errorf("expected the token's org, got %q, %v", got, err)
	}

	client.Config.HttpClient.SetAuthToken("opaque-token")
	if got, err := client.GetSessionOrganizationID(); err != nil || got != "root-org" {
		t.Errorf("expected the identity's org without a claim, got %q, %v", got, err)
	}
}
