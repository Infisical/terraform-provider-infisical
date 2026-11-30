package resource

import (
	"testing"
)

func newSsoLdapGroupMapHarness(t *testing.T) *ssoLdapHarness {
	t.Helper()
	backend := &fakeLdapBackend{
		t:               t,
		config:          &fakeLdapConfig{GroupSearchBase: "ou=groups,dc=example,dc=com"},
		directoryGroups: []string{"Engineering", "platform"},
		groupSlugs:      map[string]bool{"eng-team": true},
	}
	return newSsoTestHarness(t, backend, NewSsoLdapGroupMapResource)
}

func ssoLdapGroupMapConfig(cn string) map[string]any {
	return map[string]any{"ldap_config_id": ssoLdapTestConfigID, "ldap_group_cn": cn, "group_slug": "eng-team"}
}

func (h *ssoLdapHarness) requireReplaces(attribute string) {
	h.t.Helper()
	for _, p := range h.lastReplace {
		if p.String() == `AttributeName("`+attribute+`")` {
			return
		}
	}
	h.t.Fatalf("expected the plan to replace because of %s, got %v", attribute, h.lastReplace)
}

func TestSsoLdapGroupMapCaseDifference(t *testing.T) {
	t.Run("create", func(t *testing.T) {
		h := newSsoLdapGroupMapHarness(t)
		config := h.config(ssoLdapGroupMapConfig("engineering"))
		h.mustApply(config)

		if cn := h.backend.groupMaps[0].LdapGroupCN; cn != "Engineering" {
			t.Fatalf("expected Infisical to store the directory spelling, got %q", cn)
		}
		h.requireNoChanges(config)
		if cn, _ := h.stateString("ldap_group_cn"); cn != "engineering" {
			t.Fatalf("expected refresh to keep the configured CN, got %q", cn)
		}
	})

	t.Run("import", func(t *testing.T) {
		h := newSsoLdapGroupMapHarness(t)
		const mapID = "11111111-2222-4333-8444-555555555555"
		h.backend.groupMaps = []fakeLdapGroupMap{{ID: mapID, LdapGroupCN: "Engineering", GroupSlug: "eng-team"}}

		requireNoDiagnostics(t, h.importID(ssoLdapTestConfigID+","+mapID))
		if cn, _ := h.stateString("ldap_group_cn"); cn != "Engineering" {
			t.Fatalf("expected the CN from Infisical in state, got %q", cn)
		}
		h.requireNoChanges(h.config(ssoLdapGroupMapConfig("engineering")))
	})
}

func TestSsoLdapGroupMapReplacement(t *testing.T) {
	t.Run("a different CN replaces the mapping", func(t *testing.T) {
		h := newSsoLdapGroupMapHarness(t)
		h.mustApply(h.config(ssoLdapGroupMapConfig("engineering")))
		oldID, _ := h.stateString("id")

		config := h.config(ssoLdapGroupMapConfig("platform"))
		_, _, diags := h.plan(config)
		requireNoDiagnostics(t, diags)
		h.requireReplaces("ldap_group_cn")

		h.mustApply(config)
		if len(h.backend.groupMaps) != 1 || h.backend.groupMaps[0].LdapGroupCN != "platform" {
			t.Fatalf("expected only the new mapping in Infisical, got %+v", h.backend.groupMaps)
		}
		if newID, _ := h.stateString("id"); newID == oldID || newID != h.backend.groupMaps[0].ID {
			t.Fatalf("expected state to hold the new mapping, got %s", newID)
		}
	})

	t.Run("a group renamed outside Terraform shows as drift", func(t *testing.T) {
		h := newSsoLdapGroupMapHarness(t)
		config := h.config(ssoLdapGroupMapConfig("engineering"))
		h.mustApply(config)
		h.backend.groupMaps[0].GroupSlug = "eng-team-renamed"

		h.refresh()
		if slug, _ := h.stateString("group_slug"); slug != "eng-team-renamed" {
			t.Fatalf("expected the renamed slug in state, got %q", slug)
		}
		_, _, diags := h.plan(config)
		requireNoDiagnostics(t, diags)
		h.requireReplaces("group_slug")
	})
}

func TestSsoLdapGroupMapGoneOutsideTerraform(t *testing.T) {
	t.Run("mapping deleted", func(t *testing.T) {
		h := newSsoLdapGroupMapHarness(t)
		config := h.config(ssoLdapGroupMapConfig("engineering"))
		h.mustApply(config)
		h.backend.groupMaps = nil

		h.refresh()
		if !h.state.IsNull() {
			t.Fatal("expected the mapping to be removed from state")
		}
		h.mustApply(config)
		if len(h.backend.groupMaps) != 1 {
			t.Fatal("expected the mapping to be created again")
		}
	})

	t.Run("LDAP configuration deleted", func(t *testing.T) {
		h := newSsoLdapGroupMapHarness(t)
		h.mustApply(h.config(ssoLdapGroupMapConfig("engineering")))
		h.backend.config, h.backend.groupMaps = nil, nil

		h.refresh()
		if !h.state.IsNull() {
			t.Fatal("expected the mapping to be removed from state when its configuration is gone")
		}
	})

	t.Run("destroy after the mapping is gone", func(t *testing.T) {
		h := newSsoLdapGroupMapHarness(t)
		h.mustApply(h.config(ssoLdapGroupMapConfig("engineering")))
		h.backend.groupMaps = nil

		requireNoDiagnostics(t, h.destroy())
	})
}

func TestSsoLdapGroupMapAlreadyMapped(t *testing.T) {
	h := newSsoLdapGroupMapHarness(t)
	h.backend.groupMaps = []fakeLdapGroupMap{{ID: "11111111-2222-4333-8444-555555555555", LdapGroupCN: "Engineering", GroupSlug: "eng-team"}}

	diags := h.apply(h.config(ssoLdapGroupMapConfig("engineering")))
	requireErrorContaining(t, diags, "is already mapped")
	requireErrorContaining(t, diags, "terraform import")
}
