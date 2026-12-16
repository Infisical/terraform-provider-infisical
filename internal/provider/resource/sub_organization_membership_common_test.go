package resource

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Fixtures shared by the sub-organization group and identity lifecycle tests.
const (
	testRootOrgID = "root-org"
	testSubOrgID  = "sub-org"
)

// An unsigned stand-in for a machine identity access token scoped to orgID.
func fakeAccessToken(orgID string) string {
	enc := base64.RawURLEncoding.EncodeToString
	payload := fmt.Sprintf(`{"identityId":"i1","orgId":%q,"rootOrgId":%q}`, orgID, testRootOrgID)
	return enc([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + enc([]byte(payload)) + ".sig"
}

// Values the API fills in or reformats keep the user's form, otherwise every plan shows drift.
func TestSubOrganizationRolesFromAPIKeepsPriorForm(t *testing.T) {
	start := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	apiRoles := []infisical.OrgMembershipRole{
		{Role: "member"},
		{Role: "custom", CustomRoleSlug: strPtr("auditor")},
		{Role: "admin", IsTemporary: true, TemporaryRange: strPtr(TEMPORARY_RANGE_DEFAULT), TemporaryAccessStartTime: &start},
	}
	prior := []subOrganizationMembershipRole{
		{
			RoleSlug:                 types.StringValue("admin"),
			IsTemporary:              types.BoolValue(true),
			TemporaryRange:           types.StringNull(),
			TemporaryAccessStartTime: types.StringValue("2026-10-01T11:00:00+02:00"),
		},
	}

	roles := subOrganizationRolesFromAPI(apiRoles, prior)
	if len(roles) != 3 {
		t.Fatalf("expected 3 roles, got %d", len(roles))
	}

	if roles[0].RoleSlug.ValueString() != "member" || !roles[0].TemporaryRange.IsNull() {
		t.Errorf("unexpected permanent role %+v", roles[0])
	}

	if roles[1].RoleSlug.ValueString() != "auditor" {
		t.Errorf("expected custom role to map to its slug, got %s", roles[1].RoleSlug.ValueString())
	}

	if !roles[2].TemporaryRange.IsNull() {
		t.Errorf("expected defaulted temporary_range to stay null, got %s", roles[2].TemporaryRange.ValueString())
	}
	if roles[2].TemporaryAccessStartTime.ValueString() != "2026-10-01T11:00:00+02:00" {
		t.Errorf("expected the same instant to keep the configured offset, got %s", roles[2].TemporaryAccessStartTime.ValueString())
	}
}

func TestSubOrganizationRolesFromAPIReportsDrift(t *testing.T) {
	start := time.Date(2026, 10, 2, 9, 0, 0, 0, time.UTC)
	apiRoles := []infisical.OrgMembershipRole{
		{Role: "admin", IsTemporary: true, TemporaryRange: strPtr("2h"), TemporaryAccessStartTime: &start},
	}
	prior := []subOrganizationMembershipRole{
		{
			RoleSlug:                 types.StringValue("admin"),
			IsTemporary:              types.BoolValue(true),
			TemporaryRange:           types.StringNull(),
			TemporaryAccessStartTime: types.StringValue("2026-10-01T09:00:00Z"),
		},
	}

	roles := subOrganizationRolesFromAPI(apiRoles, prior)
	if roles[0].TemporaryRange.ValueString() != "2h" {
		t.Errorf("expected a changed range to surface, got %s", roles[0].TemporaryRange.ValueString())
	}
	if roles[0].TemporaryAccessStartTime.ValueString() != "2026-10-02T09:00:00Z" {
		t.Errorf("expected a changed start time to surface, got %s", roles[0].TemporaryAccessStartTime.ValueString())
	}
}

// The API only takes UTC, so offsets get converted before sending.
func TestBuildSubOrganizationRolesSendsUTC(t *testing.T) {
	roles, diags := buildSubOrganizationRoles(subOrgMemberGroup, []subOrganizationMembershipRole{
		{
			RoleSlug:                 types.StringValue("admin"),
			IsTemporary:              types.BoolValue(true),
			TemporaryRange:           types.StringNull(),
			TemporaryAccessStartTime: types.StringValue("2026-10-01T11:00:00+02:00"),
		},
		{
			RoleSlug:                 types.StringValue("member"),
			IsTemporary:              types.BoolValue(false),
			TemporaryRange:           types.StringNull(),
			TemporaryAccessStartTime: types.StringNull(),
		},
	})
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	start := roles[0].TemporaryAccessStartTime
	if start.Location() != time.UTC || !start.Equal(time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)) {
		t.Errorf("expected 2026-10-01T09:00:00Z, got %s", start.Format(time.RFC3339))
	}
	if roles[0].TemporaryRange != TEMPORARY_RANGE_DEFAULT {
		t.Errorf("expected the default range, got %s", roles[0].TemporaryRange)
	}
}

func TestBuildSubOrganizationRolesRejectsTemporaryFieldsOnPermanentRole(t *testing.T) {
	_, diags := buildSubOrganizationRoles(subOrgMemberGroup, []subOrganizationMembershipRole{{
		RoleSlug:                 types.StringValue("member"),
		IsTemporary:              types.BoolValue(false),
		TemporaryRange:           types.StringValue("2h"),
		TemporaryAccessStartTime: types.StringNull(),
	}})
	if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "permanent role") {
		t.Errorf("expected the permanent role to be rejected, got: %v", diags)
	}
}

func TestBuildSubOrganizationRolesRejectsOnlyTemporaryRoles(t *testing.T) {
	start := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	_, diags := buildSubOrganizationRoles(subOrgMemberGroup, []subOrganizationMembershipRole{{
		RoleSlug:                 types.StringValue("admin"),
		IsTemporary:              types.BoolValue(true),
		TemporaryRange:           types.StringValue("2h"),
		TemporaryAccessStartTime: types.StringValue(start.Format(time.RFC3339)),
	}})
	if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "at least one permanent role") {
		t.Errorf("expected the all-temporary role set to be rejected, got: %v", diags)
	}
}
