package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	testIdentityID      = "00000000-0000-4000-8000-0000000000a1"
	testOtherIdentityID = "00000000-0000-4000-8000-0000000000a2"
	testGoneIdentityID  = "00000000-0000-4000-8000-0000000000a9"
)

var fakeUUIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

//   - every route acts on the organization of the session and takes the identity ID as a UUID path
//     param (422 otherwise),
//   - POST, PATCH and DELETE answer with {id, orgId, identityId} only, GET adds the roles and the identity,
//   - a second link is refused with a 400 "already a member",
//   - GET and DELETE answer 404 for an identity that isn't linked or doesn't exist,
//   - PATCH answers 400 for an identity that isn't linked,
//   - a custom role comes back as role "custom" with its slug in customRoleSlug,
//   - the roles of a membership come back in no particular order (the query has no ORDER BY).
type fakeSubOrgIdentityBackend struct {
	t             *testing.T
	sessionOrgID  string
	identityOrgID string
	detailsFail   bool
	getFail       bool
	forbidWrites  bool
	identities    map[string]infisical.OrgIdentityMembershipIdentity
	links         map[string]infisical.OrgIdentityMembership
	lastBody      map[string]json.RawMessage
}

func newFakeSubOrgIdentityBackend(t *testing.T) *fakeSubOrgIdentityBackend {
	return &fakeSubOrgIdentityBackend{
		t:            t,
		sessionOrgID: testSubOrgID,
		identities: map[string]infisical.OrgIdentityMembershipIdentity{
			testIdentityID:      {ID: testIdentityID, Name: "ci-runner", OrgID: testRootOrgID},
			testOtherIdentityID: {ID: testOtherIdentityID, Name: "deployer", OrgID: testRootOrgID},
		},
		links: map[string]infisical.OrgIdentityMembership{},
	}
}

func (b *fakeSubOrgIdentityBackend) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		b.t.Error(err)
	}
}

func (b *fakeSubOrgIdentityBackend) apiError(w http.ResponseWriter, status int, message string) {
	b.writeJSON(w, status, map[string]any{"statusCode": status, "message": message})
}

func (b *fakeSubOrgIdentityBackend) decodeRoles(w http.ResponseWriter, r *http.Request) ([]infisical.OrgMembershipRole, bool) {
	b.lastBody = map[string]json.RawMessage{}
	if err := json.NewDecoder(r.Body).Decode(&b.lastBody); err != nil {
		b.apiError(w, http.StatusUnprocessableEntity, err.Error())
		return nil, false
	}
	var requestRoles []infisical.OrgMembershipRoleRequest
	if err := json.Unmarshal(b.lastBody["roles"], &requestRoles); err != nil || len(requestRoles) == 0 {
		b.apiError(w, http.StatusUnprocessableEntity, "roles must contain at least 1 element")
		return nil, false
	}

	builtIn := []string{"admin", "member", "no-access"}
	roles := make([]infisical.OrgMembershipRole, 0, len(requestRoles))
	for i, role := range requestRoles {
		apiRole := infisical.OrgMembershipRole{ID: fmt.Sprintf("role-%d", i), Role: role.Role, IsTemporary: role.IsTemporary}
		if !slices.Contains(builtIn, role.Role) {
			slug := role.Role
			apiRole.Role = "custom"
			apiRole.CustomRoleSlug = &slug
		}
		if role.IsTemporary {
			// Mirrors the API's z.string().datetime(), which only takes UTC.
			if role.TemporaryAccessStartTime == nil || role.TemporaryAccessStartTime.Location() != time.UTC {
				b.apiError(w, http.StatusUnprocessableEntity, "Invalid datetime")
				return nil, false
			}
			apiRole.TemporaryRange = &role.TemporaryRange
			apiRole.TemporaryAccessStartTime = role.TemporaryAccessStartTime
		}
		roles = append(roles, apiRole)
	}
	// No ORDER BY in the API, so don't hand the roles back in the order they were sent.
	slices.Reverse(roles)
	return roles, true
}

func (b *fakeSubOrgIdentityBackend) summary(id string, link infisical.OrgIdentityMembership) map[string]any {
	return map[string]any{"identityMembership": map[string]string{"id": link.ID, "orgId": b.sessionOrgID, "identityId": id}}
}

func (b *fakeSubOrgIdentityBackend) handler() http.Handler {
	mux := http.NewServeMux()
	const route = "/api/v1/organization/identity-memberships/{id}"

	// The path param is z.string().uuid() on every route.
	identityID := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		id := r.PathValue("id")
		if !fakeUUIDPattern.MatchString(id) {
			b.apiError(w, http.StatusUnprocessableEntity, "Invalid uuid")
			return "", false
		}
		return id, true
	}

	mux.HandleFunc("GET /api/v1/identities/details", func(w http.ResponseWriter, _ *http.Request) {
		if b.detailsFail {
			b.apiError(w, http.StatusInternalServerError, "Something went wrong")
			return
		}
		orgID := b.identityOrgID
		if orgID == "" {
			orgID = b.sessionOrgID
		}
		b.writeJSON(w, http.StatusOK, map[string]any{"identityDetails": map[string]any{
			"organization": map[string]string{"id": orgID, "name": orgID, "slug": orgID},
		}})
	})

	mux.HandleFunc("POST "+route, func(w http.ResponseWriter, r *http.Request) {
		id, ok := identityID(w, r)
		if !ok {
			return
		}
		if b.forbidWrites {
			b.apiError(w, http.StatusForbidden, "You are not allowed to link-identity on sub-organization")
			return
		}
		identity, exists := b.identities[id]
		if !exists || identity.OrgID != testRootOrgID {
			b.apiError(w, http.StatusBadRequest, "Only identities from parent organization can be invited")
			return
		}
		if _, linked := b.links[id]; linked {
			b.apiError(w, http.StatusBadRequest, "Identity is already a member")
			return
		}
		roles, ok := b.decodeRoles(w, r)
		if !ok {
			return
		}
		b.links[id] = infisical.OrgIdentityMembership{ID: "m-" + id, Identity: identity, Roles: roles}
		b.writeJSON(w, http.StatusOK, b.summary(id, b.links[id]))
	})

	mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
		id, ok := identityID(w, r)
		if !ok {
			return
		}
		if b.getFail {
			b.apiError(w, http.StatusInternalServerError, "Something went wrong")
			return
		}
		link, linked := b.links[id]
		if !linked {
			b.apiError(w, http.StatusNotFound, "Identity membership not found")
			return
		}
		b.writeJSON(w, http.StatusOK, infisical.OrgIdentityMembershipResponse{IdentityMembership: link})
	})

	mux.HandleFunc("PATCH "+route, func(w http.ResponseWriter, r *http.Request) {
		id, ok := identityID(w, r)
		if !ok {
			return
		}
		if b.forbidWrites {
			b.apiError(w, http.StatusForbidden, "You are not allowed to link-identity on sub-organization")
			return
		}
		link, linked := b.links[id]
		if !linked {
			b.apiError(w, http.StatusBadRequest, "Identity doesn't have membership")
			return
		}
		roles, ok := b.decodeRoles(w, r)
		if !ok {
			return
		}
		link.Roles = roles
		b.links[id] = link
		b.writeJSON(w, http.StatusOK, b.summary(id, link))
	})

	mux.HandleFunc("DELETE "+route, func(w http.ResponseWriter, r *http.Request) {
		id, ok := identityID(w, r)
		if !ok {
			return
		}
		if b.forbidWrites {
			b.apiError(w, http.StatusForbidden, "You are not allowed to link-identity on sub-organization")
			return
		}
		if _, exists := b.identities[id]; !exists {
			b.apiError(w, http.StatusNotFound, fmt.Sprintf("Machine identity with ID '%s' not found", id))
			return
		}
		link, linked := b.links[id]
		if !linked {
			b.apiError(w, http.StatusNotFound, "Identity doesn't have membership")
			return
		}
		delete(b.links, id)
		b.writeJSON(w, http.StatusOK, b.summary(id, link))
	})

	return mux
}

func newSubOrgIdentityTestResource(t *testing.T, backend *fakeSubOrgIdentityBackend) *subOrganizationIdentityResource {
	t.Helper()
	server := httptest.NewServer(backend.handler())
	t.Cleanup(server.Close)
	return &subOrganizationIdentityResource{client: &infisical.Client{Config: infisical.Config{
		HttpClient:            resty.New().SetBaseURL(server.URL),
		IsMachineIdentityAuth: true,
	}}}
}

func subOrgIdentityTestSchema(t *testing.T) schema.Schema {
	t.Helper()
	var resp resource.SchemaResponse
	NewSubOrganizationIdentityResource().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", resp.Diagnostics)
	}
	return resp.Schema
}

func permanentRole(slug string) subOrganizationMembershipRole {
	return subOrganizationMembershipRole{
		RoleSlug:                 types.StringValue(slug),
		IsTemporary:              types.BoolValue(false),
		TemporaryRange:           types.StringNull(),
		TemporaryAccessStartTime: types.StringNull(),
	}
}

// What the plan looks like on create: computed attributes are still unknown.
func subOrgIdentityCreatePlan(t *testing.T, s schema.Schema, identityID string, roles ...subOrganizationMembershipRole) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: s}
	if diags := plan.Set(context.Background(), &subOrganizationIdentityResourceModel{
		MembershipID:   types.StringUnknown(),
		OrganizationID: types.StringUnknown(),
		IdentityID:     types.StringValue(identityID),
		IdentityName:   types.StringUnknown(),
		Roles:          roles,
	}); diags.HasError() {
		t.Fatal(diags)
	}
	return plan
}

func subOrgIdentityModel(t *testing.T, state tfsdk.State) subOrganizationIdentityResourceModel {
	t.Helper()
	var model subOrganizationIdentityResourceModel
	if diags := state.Get(context.Background(), &model); diags.HasError() {
		t.Fatal(diags)
	}
	return model
}

func subOrgIdentityRole(t *testing.T, model subOrganizationIdentityResourceModel, slug string) subOrganizationMembershipRole {
	t.Helper()
	for _, role := range model.Roles {
		if role.RoleSlug.ValueString() == slug {
			return role
		}
	}
	t.Fatalf("role %s not found in %+v", slug, model.Roles)
	return subOrganizationMembershipRole{}
}

func createSubOrgIdentity(t *testing.T, r *subOrganizationIdentityResource, plan tfsdk.Plan) tfsdk.State {
	t.Helper()
	resp := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}}
	r.Create(context.Background(), resource.CreateRequest{Plan: plan}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return resp.State
}

func readSubOrgIdentity(t *testing.T, r *subOrganizationIdentityResource, state tfsdk.State) tfsdk.State {
	t.Helper()
	resp := resource.ReadResponse{State: state}
	r.Read(context.Background(), resource.ReadRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return resp.State
}

func TestSubOrganizationIdentityLifecycle(t *testing.T) {
	ctx := context.Background()
	s := subOrgIdentityTestSchema(t)
	backend := newFakeSubOrgIdentityBackend(t)
	r := newSubOrgIdentityTestResource(t, backend)

	state := createSubOrgIdentity(t, r, subOrgIdentityCreatePlan(t, s, testIdentityID, permanentRole("member"), permanentRole("auditor")))
	created := subOrgIdentityModel(t, state)
	if created.IdentityID.ValueString() != testIdentityID || created.MembershipID.ValueString() != "m-"+testIdentityID || created.IdentityName.ValueString() != "ci-runner" || created.OrganizationID.ValueString() != testSubOrgID {
		t.Errorf("unexpected state after create: %+v", created)
	}
	if _, linked := backend.links[testIdentityID]; !linked {
		t.Fatal("expected the identity to be linked on the backend")
	}

	// The body carries only the roles: the identity is in the path and the org comes from the token.
	if len(backend.lastBody) != 1 {
		t.Errorf("expected only roles in the create body, got keys: %v", backend.lastBody)
	}
	var sentRoles []map[string]json.RawMessage
	if err := json.Unmarshal(backend.lastBody["roles"], &sentRoles); err != nil || len(sentRoles) != 2 {
		t.Fatalf("expected 2 roles in the create body, got %s (err: %v)", backend.lastBody["roles"], err)
	}
	for _, role := range sentRoles {
		if string(role["isTemporary"]) != "false" {
			t.Errorf("expected isTemporary false to be sent, got %s", role["isTemporary"])
		}
		if _, ok := role["temporaryRange"]; ok {
			t.Error("a permanent role must not send temporary fields")
		}
	}

	// The custom role comes back as "custom" plus its slug, and in another order. Neither is drift.
	refreshed := subOrgIdentityModel(t, readSubOrgIdentity(t, r, state))
	if len(refreshed.Roles) != 2 {
		t.Fatalf("expected 2 roles after refresh, got %+v", refreshed.Roles)
	}
	subOrgIdentityRole(t, refreshed, "member")
	subOrgIdentityRole(t, refreshed, "auditor")

	updatePlan := tfsdk.Plan{Schema: s, Raw: state.Raw}
	if diags := updatePlan.SetAttribute(ctx, path.Root("roles"), []subOrganizationMembershipRole{
		permanentRole("member"),
		{
			RoleSlug:                 types.StringValue("admin"),
			IsTemporary:              types.BoolValue(true),
			TemporaryRange:           types.StringNull(),
			TemporaryAccessStartTime: types.StringValue("2026-10-01T11:00:00+02:00"),
		},
	}); diags.HasError() {
		t.Fatal(diags)
	}
	updateResp := resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: updatePlan, State: state}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatal(updateResp.Diagnostics)
	}
	backendRoles := backend.links[testIdentityID].Roles
	if len(backendRoles) != 2 {
		t.Fatalf("expected the update to replace the role set, got %+v", backendRoles)
	}
	updated := subOrgIdentityModel(t, updateResp.State)
	if updated.MembershipID.ValueString() != "m-"+testIdentityID || updated.IdentityName.ValueString() != "ci-runner" {
		t.Errorf("unexpected state after update: %+v", updated)
	}

	refreshed = subOrgIdentityModel(t, readSubOrgIdentity(t, r, updateResp.State))
	admin := subOrgIdentityRole(t, refreshed, "admin")
	if !admin.IsTemporary.ValueBool() || !admin.TemporaryRange.IsNull() || admin.TemporaryAccessStartTime.ValueString() != "2026-10-01T11:00:00+02:00" {
		t.Errorf("expected the configured form to survive a refresh, got %+v", admin)
	}

	deleteResp := resource.DeleteResponse{State: updateResp.State}
	r.Delete(ctx, resource.DeleteRequest{State: updateResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatal(deleteResp.Diagnostics)
	}
	if _, linked := backend.links[testIdentityID]; linked {
		t.Error("expected the identity to be unlinked after delete")
	}
}

// A token minted for the sub-org (auth.token with no organization_slug) scopes every call to the
// sub-org, but GET /identities/details still reports the root org. The resource must follow the token.
func TestSubOrganizationIdentityFollowsTokenScope(t *testing.T) {
	s := subOrgIdentityTestSchema(t)
	backend := newFakeSubOrgIdentityBackend(t)
	backend.identityOrgID = testRootOrgID
	r := newSubOrgIdentityTestResource(t, backend)
	r.client.Config.HttpClient.SetAuthToken(fakeAccessToken(testSubOrgID))

	state := createSubOrgIdentity(t, r, subOrgIdentityCreatePlan(t, s, testIdentityID, permanentRole("member")))
	if got := subOrgIdentityModel(t, state).OrganizationID.ValueString(); got != testSubOrgID {
		t.Fatalf("expected organization_id %q after create, got %q", testSubOrgID, got)
	}
	if got := subOrgIdentityModel(t, readSubOrgIdentity(t, r, state)).OrganizationID.ValueString(); got != testSubOrgID {
		t.Errorf("expected organization_id %q after read, got %q", testSubOrgID, got)
	}
}

// The membership API is scoped to the session's organization. Linking in the sub-org and then
// pointing the provider at the root org, where the identity has its own membership, or at another
// sub-org must not refresh from, patch or remove that other membership.
func TestSubOrganizationIdentityRefusesProviderScopedToWrongOrg(t *testing.T) {
	ctx := context.Background()
	s := subOrgIdentityTestSchema(t)

	for name, tc := range map[string]struct {
		sessionOrgID string
		detailsFail  bool
		unlinked     bool
		wantError    string
	}{
		"root org":                        {sessionOrgID: testRootOrgID, wantError: "belongs to the organization the provider is scoped to"},
		"other sub-org, also linked":      {sessionOrgID: "other-sub-org", wantError: "different sub-organization"},
		"other sub-org, not linked there": {sessionOrgID: "other-sub-org", unlinked: true, wantError: "different sub-organization"},
		"session org lookup fails":        {sessionOrgID: testRootOrgID, detailsFail: true, wantError: "couldn't verify"},
	} {
		t.Run(name, func(t *testing.T) {
			backend := newFakeSubOrgIdentityBackend(t)
			r := newSubOrgIdentityTestResource(t, backend)

			state := createSubOrgIdentity(t, r, subOrgIdentityCreatePlan(t, s, testIdentityID, permanentRole("member")))
			backend.sessionOrgID = tc.sessionOrgID
			backend.detailsFail = tc.detailsFail
			// The fake has one membership table for every org, so hide the link to act as an org it isn't linked in.
			if tc.unlinked {
				delete(backend.links, testIdentityID)
			}

			readResp := resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, &readResp)
			if !readResp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(readResp.Diagnostics), tc.wantError) {
				t.Errorf("Read: expected an error containing %q, got: %v", tc.wantError, readResp.Diagnostics)
			}
			if readResp.State.Raw.IsNull() {
				t.Error("Read must not drop the resource from state")
			}

			updatePlan := tfsdk.Plan{Schema: s, Raw: state.Raw}
			if diags := updatePlan.SetAttribute(ctx, path.Root("roles"), []subOrganizationMembershipRole{permanentRole("admin")}); diags.HasError() {
				t.Fatal(diags)
			}
			updateResp := resource.UpdateResponse{State: state}
			r.Update(ctx, resource.UpdateRequest{Plan: updatePlan, State: state}, &updateResp)
			if !updateResp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(updateResp.Diagnostics), tc.wantError) {
				t.Errorf("Update: expected an error containing %q, got: %v", tc.wantError, updateResp.Diagnostics)
			}
			if roles := backend.links[testIdentityID].Roles; !tc.unlinked && (len(roles) != 1 || roles[0].Role != "member") {
				t.Errorf("Update must not touch the membership, got roles: %+v", roles)
			}

			deleteResp := resource.DeleteResponse{State: state}
			r.Delete(ctx, resource.DeleteRequest{State: state}, &deleteResp)
			if !deleteResp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(deleteResp.Diagnostics), tc.wantError) {
				t.Errorf("Delete: expected an error containing %q, got: %v", tc.wantError, deleteResp.Diagnostics)
			}
			if _, linked := backend.links[testIdentityID]; !linked && !tc.unlinked {
				t.Error("Delete must not remove the membership")
			}
		})
	}
}

// Someone unlinks the identity in the UI: refresh drops it so the next plan re-creates the link.
func TestSubOrganizationIdentityReadDropsExternallyUnlinkedIdentity(t *testing.T) {
	s := subOrgIdentityTestSchema(t)
	backend := newFakeSubOrgIdentityBackend(t)
	r := newSubOrgIdentityTestResource(t, backend)

	state := createSubOrgIdentity(t, r, subOrgIdentityCreatePlan(t, s, testIdentityID, permanentRole("member")))
	delete(backend.links, testIdentityID)

	if refreshed := readSubOrgIdentity(t, r, state); !refreshed.Raw.IsNull() {
		t.Error("expected the resource to be removed from state")
	}
}

// Crossplane can call Read with nothing in state yet. That must lead to a create, not an API call.
func TestSubOrganizationIdentityReadRemovesEmptyID(t *testing.T) {
	ctx := context.Background()
	s := subOrgIdentityTestSchema(t)
	backend := newFakeSubOrgIdentityBackend(t)
	backend.detailsFail = true
	backend.getFail = true
	r := newSubOrgIdentityTestResource(t, backend)

	state := tfsdk.State{Schema: s}
	if diags := state.Set(ctx, &subOrganizationIdentityResourceModel{}); diags.HasError() {
		t.Fatal(diags)
	}
	if refreshed := readSubOrgIdentity(t, r, state); !refreshed.Raw.IsNull() {
		t.Error("expected the resource to be removed from state")
	}
}

func TestSubOrganizationIdentityUpdateOfUnlinkedIdentity(t *testing.T) {
	ctx := context.Background()
	s := subOrgIdentityTestSchema(t)
	backend := newFakeSubOrgIdentityBackend(t)
	r := newSubOrgIdentityTestResource(t, backend)

	state := createSubOrgIdentity(t, r, subOrgIdentityCreatePlan(t, s, testIdentityID, permanentRole("member")))
	delete(backend.links, testIdentityID)

	updatePlan := tfsdk.Plan{Schema: s, Raw: state.Raw}
	if diags := updatePlan.SetAttribute(ctx, path.Root("roles"), []subOrganizationMembershipRole{permanentRole("admin")}); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: updatePlan, State: state}, &resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "no longer linked") {
		t.Errorf("expected a no longer linked error, got: %v", resp.Diagnostics)
	}
}

func TestSubOrganizationIdentityDelete(t *testing.T) {
	s := subOrgIdentityTestSchema(t)

	for name, tc := range map[string]struct {
		identityID   string
		unlink       bool
		forbidWrites bool
		wantError    string
	}{
		"already unlinked":             {identityID: testIdentityID, unlink: true},
		"identity no longer exists":    {identityID: testGoneIdentityID},
		"still linked after a failure": {identityID: testIdentityID, forbidWrites: true, wantError: "link-identity"},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			backend := newFakeSubOrgIdentityBackend(t)
			r := newSubOrgIdentityTestResource(t, backend)

			state := createSubOrgIdentity(t, r, subOrgIdentityCreatePlan(t, s, testIdentityID, permanentRole("member")))
			if diags := state.SetAttribute(ctx, path.Root("identity_id"), tc.identityID); diags.HasError() {
				t.Fatal(diags)
			}
			if tc.unlink {
				delete(backend.links, testIdentityID)
			}
			backend.forbidWrites = tc.forbidWrites

			resp := resource.DeleteResponse{State: state}
			r.Delete(ctx, resource.DeleteRequest{State: state}, &resp)
			if tc.wantError == "" {
				if resp.Diagnostics.HasError() {
					t.Errorf("expected no error, got: %v", resp.Diagnostics)
				}
				return
			}
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.wantError) {
				t.Errorf("expected an error containing %q, got: %v", tc.wantError, resp.Diagnostics)
			}
			if _, linked := backend.links[testIdentityID]; !linked {
				t.Error("the link must survive a refused delete")
			}
		})
	}
}

// The link is gone between the pre-check and the DELETE, so the API answers 404. That is the
// outcome the delete wanted.
func TestSubOrganizationIdentityDeleteTreats404AsSuccess(t *testing.T) {
	ctx := context.Background()
	s := subOrgIdentityTestSchema(t)
	backend := newFakeSubOrgIdentityBackend(t)
	inner := backend.handler()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			delete(backend.links, testIdentityID)
		}
		inner.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	r := &subOrganizationIdentityResource{client: &infisical.Client{Config: infisical.Config{
		HttpClient:            resty.New().SetBaseURL(server.URL),
		IsMachineIdentityAuth: true,
	}}}

	state := createSubOrgIdentity(t, r, subOrgIdentityCreatePlan(t, s, testIdentityID, permanentRole("member")))
	resp := resource.DeleteResponse{State: state}
	r.Delete(ctx, resource.DeleteRequest{State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Errorf("expected a 404 on delete to count as success, got: %v", resp.Diagnostics)
	}
}

func TestSubOrganizationIdentityImport(t *testing.T) {
	s := subOrgIdentityTestSchema(t)

	for name, tc := range map[string]struct {
		importID     string
		sessionOrgID string
		detailsFail  bool
		wantError    string
	}{
		"by id":                       {importID: testIdentityID},
		"uppercase id":                {importID: strings.ToUpper(testIdentityID)},
		"not a uuid":                  {importID: "ci-runner", wantError: "Invalid import ID"},
		"not linked":                  {importID: testOtherIdentityID, wantError: "Identity not found"},
		"native identity in root org": {importID: testIdentityID, sessionOrgID: testRootOrgID, wantError: "belongs to the organization the provider is scoped to"},
		"session org lookup fails":    {importID: testIdentityID, detailsFail: true, wantError: "couldn't verify"},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			backend := newFakeSubOrgIdentityBackend(t)
			slug := "auditor"
			backend.links[testIdentityID] = infisical.OrgIdentityMembership{
				ID:       "m-1",
				Identity: backend.identities[testIdentityID],
				Roles: []infisical.OrgMembershipRole{
					{ID: "r1", Role: "custom", CustomRoleSlug: &slug},
					{ID: "r2", Role: "member"},
				},
			}
			if tc.sessionOrgID != "" {
				backend.sessionOrgID = tc.sessionOrgID
			}
			backend.detailsFail = tc.detailsFail
			r := newSubOrgIdentityTestResource(t, backend)

			importState := tfsdk.State{Schema: s}
			if diags := importState.Set(ctx, &subOrganizationIdentityResourceModel{}); diags.HasError() {
				t.Fatal(diags)
			}
			resp := resource.ImportStateResponse{State: importState}
			r.ImportState(ctx, resource.ImportStateRequest{ID: tc.importID}, &resp)

			if tc.wantError != "" {
				if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.wantError) {
					t.Errorf("expected an error containing %q, got: %v", tc.wantError, resp.Diagnostics)
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}

			// Import only records the ID and the org. Read builds the rest of the state from the API.
			imported := subOrgIdentityModel(t, readSubOrgIdentity(t, r, resp.State))
			if imported.IdentityID.ValueString() != testIdentityID || imported.IdentityName.ValueString() != "ci-runner" || imported.MembershipID.ValueString() != "m-1" || imported.OrganizationID.ValueString() != testSubOrgID {
				t.Errorf("unexpected state after import: %+v", imported)
			}
			if len(imported.Roles) != 2 {
				t.Fatalf("expected 2 roles after import, got %+v", imported.Roles)
			}
			subOrgIdentityRole(t, imported, "auditor")
			subOrgIdentityRole(t, imported, "member")
		})
	}
}

func TestSubOrganizationIdentityCreateErrors(t *testing.T) {
	s := subOrgIdentityTestSchema(t)

	for name, tc := range map[string]struct {
		identityID   string
		sessionOrgID string
		detailsFail  bool
		preLinked    bool
		forbidWrites bool
		wantError    string
	}{
		"already linked":           {identityID: testIdentityID, preLinked: true, wantError: "terraform import"},
		"root scoped":              {identityID: testIdentityID, sessionOrgID: testRootOrgID, preLinked: true, wantError: "auth.organization_slug"},
		"session org lookup fails": {identityID: testIdentityID, detailsFail: true, wantError: "Couldn't determine the organization"},
		"missing link-identity":    {identityID: testIdentityID, forbidWrites: true, wantError: "You are not allowed to link-identity"},
		"not a root identity":      {identityID: testGoneIdentityID, wantError: "Only identities from parent organization"},
	} {
		t.Run(name, func(t *testing.T) {
			backend := newFakeSubOrgIdentityBackend(t)
			if tc.sessionOrgID != "" {
				backend.sessionOrgID = tc.sessionOrgID
			}
			backend.detailsFail = tc.detailsFail
			backend.forbidWrites = tc.forbidWrites
			if tc.preLinked {
				backend.links[testIdentityID] = infisical.OrgIdentityMembership{ID: "m-1", Identity: backend.identities[testIdentityID]}
			}
			r := newSubOrgIdentityTestResource(t, backend)

			resp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
			r.Create(context.Background(), resource.CreateRequest{Plan: subOrgIdentityCreatePlan(t, s, tc.identityID, permanentRole("member"))}, &resp)
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.wantError) {
				t.Errorf("expected an error containing %q, got: %v", tc.wantError, resp.Diagnostics)
			}
			if !tc.preLinked {
				if _, linked := backend.links[tc.identityID]; linked {
					t.Error("a refused create must not link anything")
				}
			}
		})
	}
}

// The link exists once POST succeeds. If reading it back fails, the resource must still land in
// state, or the next apply would try to link again and be refused.
func TestSubOrganizationIdentityCreateKeepsStateWhenReadBackFails(t *testing.T) {
	s := subOrgIdentityTestSchema(t)
	backend := newFakeSubOrgIdentityBackend(t)
	backend.getFail = true
	r := newSubOrgIdentityTestResource(t, backend)

	resp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
	r.Create(context.Background(), resource.CreateRequest{Plan: subOrgIdentityCreatePlan(t, s, testIdentityID, permanentRole("member"))}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("expected a warning, not an error: %v", resp.Diagnostics)
	}
	if resp.Diagnostics.WarningsCount() != 1 {
		t.Errorf("expected one warning, got: %v", resp.Diagnostics)
	}
	created := subOrgIdentityModel(t, resp.State)
	if created.MembershipID.ValueString() != "m-"+testIdentityID || created.OrganizationID.ValueString() != testSubOrgID || !created.IdentityName.IsNull() {
		t.Errorf("unexpected state: %+v", created)
	}

	backend.getFail = false
	if got := subOrgIdentityModel(t, readSubOrgIdentity(t, r, resp.State)).IdentityName.ValueString(); got != "ci-runner" {
		t.Errorf("expected the next refresh to fill in identity_name, got %q", got)
	}
}

func TestSubOrganizationIdentityValidateConfigRoles(t *testing.T) {
	s := subOrgIdentityTestSchema(t)
	temporary := subOrganizationMembershipRole{
		RoleSlug:                 types.StringValue("admin"),
		IsTemporary:              types.BoolValue(true),
		TemporaryRange:           types.StringValue("2h"),
		TemporaryAccessStartTime: types.StringValue("2026-10-01T09:00:00Z"),
	}
	permanentWithRange := permanentRole("member")
	permanentWithRange.TemporaryRange = types.StringValue("2h")

	for name, tc := range map[string]struct {
		roles     []subOrganizationMembershipRole
		wantError string
	}{
		"permanent":               {roles: []subOrganizationMembershipRole{permanentRole("member")}},
		"permanent and temporary": {roles: []subOrganizationMembershipRole{permanentRole("member"), temporary}},
		"only temporary roles":    {roles: []subOrganizationMembershipRole{temporary}, wantError: "Identity must have at least one permanent role"},
		"permanent with range":    {roles: []subOrganizationMembershipRole{permanentWithRange}, wantError: "Temporary fields set on a permanent role"},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			// Plan and config share a shape, so Plan.Set is a handy way to build the raw config.
			raw := tfsdk.Plan{Schema: s}
			if diags := raw.Set(ctx, &subOrganizationIdentityResourceModel{
				MembershipID:   types.StringNull(),
				OrganizationID: types.StringNull(),
				IdentityID:     types.StringValue(testIdentityID),
				IdentityName:   types.StringNull(),
				Roles:          tc.roles,
			}); diags.HasError() {
				t.Fatal(diags)
			}

			resp := resource.ValidateConfigResponse{}
			(&subOrganizationIdentityResource{}).ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: s, Raw: raw.Raw}}, &resp)

			if tc.wantError == "" {
				if resp.Diagnostics.HasError() {
					t.Errorf("expected no error, got: %v", resp.Diagnostics)
				}
				return
			}
			if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), tc.wantError) {
				t.Errorf("expected an error containing %q, got: %v", tc.wantError, resp.Diagnostics)
			}
		})
	}
}
