package infisicalclient

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"
)

const testLinkedIdentityID = "3f1c9a8e-2b4d-4c6e-9f10-1a2b3c4d5e6f"

const orgIdentityMembershipPath = "/api/v1/organization/identity-memberships/" + testLinkedIdentityID

// Terraform relies on ErrNotFound to know the link is gone. The API answers 404 on both get and
// delete for an identity that isn't linked (identity-org-membership-router.ts in Infisical core).
func TestOrgIdentityMembershipNotFound(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(orgIdentityMembershipPath,
		jsonResponse(http.StatusNotFound, `{"statusCode":404,"message":"Identity membership not found"}`))
	client := testClient(t, mux.ServeHTTP)

	if _, err := client.GetOrgIdentityMembership(testLinkedIdentityID); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound from get, got: %v", err)
	}

	if err := client.DeleteOrgIdentityMembership(testLinkedIdentityID); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound from delete, got: %v", err)
	}
}

// A 403 must not look like a missing link, or Terraform would drop it from state.
func TestOrgIdentityMembershipForbidden(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(orgIdentityMembershipPath,
		jsonResponse(http.StatusForbidden, `{"statusCode":403,"message":"You are not allowed to link-identity on sub-organization"}`))
	client := testClient(t, mux.ServeHTTP)

	if _, err := client.GetOrgIdentityMembership(testLinkedIdentityID); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("expected a non-ErrNotFound error from get, got: %v", err)
	}
	if err := client.DeleteOrgIdentityMembership(testLinkedIdentityID); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("expected a non-ErrNotFound error from delete, got: %v", err)
	}
}

func TestGetOrgIdentityMembershipDecodesResponse(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(orgIdentityMembershipPath, jsonResponse(http.StatusOK, `{"identityMembership":{
		"id":"m1",
		"roles":[
			{"id":"r1","role":"custom","customRoleId":"cr1","customRoleSlug":"auditor","isTemporary":false},
			{"id":"r2","role":"admin","isTemporary":true,"temporaryMode":"relative","temporaryRange":"1h","temporaryAccessStartTime":"2026-10-01T09:00:00.000Z"}
		],
		"identity":{"id":"`+testLinkedIdentityID+`","name":"ci","orgId":"root-org","authMethods":["universal-auth"]}
	}}`))
	client := testClient(t, mux.ServeHTTP)

	membership, err := client.GetOrgIdentityMembership(testLinkedIdentityID)
	if err != nil {
		t.Fatal(err)
	}
	if membership.ID != "m1" || membership.Identity.ID != testLinkedIdentityID || membership.Identity.Name != "ci" || membership.Identity.OrgID != "root-org" {
		t.Errorf("unexpected membership %+v", membership)
	}
	if len(membership.Roles) != 2 {
		t.Fatalf("expected 2 roles, got %d", len(membership.Roles))
	}
	if slug := membership.Roles[0].CustomRoleSlug; slug == nil || *slug != "auditor" {
		t.Errorf("expected the custom role slug, got %v", slug)
	}
	want := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	if start := membership.Roles[1].TemporaryAccessStartTime; start == nil || !start.Equal(want) {
		t.Errorf("unexpected temporaryAccessStartTime %v", start)
	}
}

// The API rejects temporary fields on a permanent role, and identityId belongs in the path.
func TestOrgIdentityMembershipRequestBody(t *testing.T) {
	start := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	roles := []OrgMembershipRoleRequest{
		{Role: "member"},
		{Role: "admin", IsTemporary: true, TemporaryMode: "relative", TemporaryRange: "1h", TemporaryAccessStartTime: &start},
	}

	for name, tc := range map[string]struct {
		method string
		call   func(Client) (OrgIdentityMembership, error)
	}{
		"create": {method: http.MethodPost, call: func(c Client) (OrgIdentityMembership, error) {
			return c.CreateOrgIdentityMembership(CreateOrgIdentityMembershipRequest{IdentityID: testLinkedIdentityID, Roles: roles})
		}},
		"update": {method: http.MethodPatch, call: func(c Client) (OrgIdentityMembership, error) {
			return c.UpdateOrgIdentityMembership(UpdateOrgIdentityMembershipRequest{IdentityID: testLinkedIdentityID, Roles: roles})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			// Raw fields so the test can tell an omitted key from an empty one.
			var body struct {
				IdentityID *string                      `json:"identityId"`
				Roles      []map[string]json.RawMessage `json:"roles"`
			}
			mux := http.NewServeMux()
			mux.HandleFunc(orgIdentityMembershipPath, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.method {
					t.Errorf("expected %s, got %s", tc.method, r.Method)
				}
				raw, _ := io.ReadAll(r.Body)
				_ = json.Unmarshal(raw, &body)
				jsonResponse(http.StatusOK, `{"identityMembership":{"id":"m1","orgId":"sub-org","identityId":"`+testLinkedIdentityID+`"}}`)(w, r)
			})
			client := testClient(t, mux.ServeHTTP)

			membership, err := tc.call(client)
			if err != nil {
				t.Fatal(err)
			}
			if membership.ID != "m1" {
				t.Errorf("expected membership m1, got %s", membership.ID)
			}

			if body.IdentityID != nil {
				t.Error("identityId belongs in the path, not the body")
			}
			if len(body.Roles) != 2 {
				t.Fatalf("expected 2 roles in the body, got %d", len(body.Roles))
			}
			if got := string(body.Roles[0]["isTemporary"]); got != "false" {
				t.Errorf("expected isTemporary false to be sent on a permanent role, got %q", got)
			}
			for _, field := range []string{"temporaryMode", "temporaryRange", "temporaryAccessStartTime"} {
				if _, ok := body.Roles[0][field]; ok {
					t.Errorf("permanent role must not send %s", field)
				}
			}
			if got := string(body.Roles[1]["temporaryAccessStartTime"]); got != `"2026-10-01T09:00:00Z"` {
				t.Errorf("unexpected temporaryAccessStartTime %s", got)
			}
		})
	}
}
