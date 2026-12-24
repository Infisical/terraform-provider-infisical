package resource

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Fake of the raw secret routes that stores what it is sent. The value is normalized like the
// secretValue transform in backend/src/server/routes/v3/deprecated-secret-router.ts: surrounding
// whitespace is trimmed, but one trailing newline is kept. Every write moves updatedAt forward.
type fakeStoredSecretBackend struct {
	t      *testing.T
	value  string
	tagIDs []string
	writes int

	// needsApproval answers writes with an approval request that is already merged.
	needsApproval bool
}

func (b *fakeStoredSecretBackend) updatedAt() string {
	return fmt.Sprintf("2026-12-25T00:00:%02d.000Z", b.writes)
}

func (b *fakeStoredSecretBackend) writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(body); err != nil {
		b.t.Error(err)
	}
}

func (b *fakeStoredSecretBackend) secret() map[string]any {
	tags := []map[string]any{}
	for _, id := range b.tagIDs {
		tags = append(tags, map[string]any{"id": id})
	}
	return map[string]any{"secret": map[string]any{
		"id":          testSecretID,
		"workspace":   "project-id",
		"type":        "shared",
		"environment": "dev",
		"secretPath":  "/app",
		"secretKey":   "API_KEY",
		"secretValue": b.value,
		"tags":        tags,
		"updatedAt":   b.updatedAt(),
	}}
}

func (b *fakeStoredSecretBackend) handler() http.Handler {
	write := func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			SecretValue *string  `json:"secretValue"`
			TagIDs      []string `json:"tagIds"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			b.t.Error(err)
		}
		if body.SecretValue != nil {
			b.value = strings.TrimSpace(*body.SecretValue)
			if strings.HasSuffix(*body.SecretValue, "\n") {
				b.value += "\n"
			}
		}
		b.tagIDs = body.TagIDs
		b.writes++
		if b.needsApproval {
			b.writeJSON(w, map[string]any{"approval": map[string]any{"id": "approval-id"}})
			return
		}
		b.writeJSON(w, b.secret())
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/secrets/raw/{name}", write)
	mux.HandleFunc("PATCH /api/v3/secrets/raw/{name}", write)
	mux.HandleFunc("GET /api/v4/secrets/id/{id}", func(w http.ResponseWriter, _ *http.Request) {
		b.writeJSON(w, b.secret())
	})
	mux.HandleFunc("GET /api/v1/secret-approval-requests/{id}", func(w http.ResponseWriter, _ *http.Request) {
		b.writeJSON(w, map[string]any{"approval": map[string]any{
			"id":        "approval-id",
			"hasMerged": true,
			"status":    "close",
			"commits": []map[string]any{
				{"op": "create", "secretKey": "API_KEY", "secret": map[string]any{"id": testSecretID}},
			},
		}})
	})
	return mux
}

func secretTestConfig(value string, tagIDs ...string) map[string]any {
	config := map[string]any{
		"name":         "API_KEY",
		"env_slug":     "dev",
		"folder_path":  "/app",
		"workspace_id": "project-id",
		"value":        value,
	}
	if len(tagIDs) > 0 {
		tags := []tftypes.Value{}
		for _, id := range tagIDs {
			tags = append(tags, tftypes.NewValue(tftypes.String, id))
		}
		config["tag_ids"] = tags
	}
	return config
}

func TestSecretPlanIsStableAfterApply(t *testing.T) {
	for name, value := range map[string]string{
		"plain":                      "some-value",
		"one trailing newline":       "line one\nline two\n",
		"several trailing newlines":  "line one\nline two\n\n\n",
		"CRLF line endings":          "line one\r\nline two\r\n",
		"leading newline":            "\nline one\n",
		"surrounding spaces":         "  some-value  ",
		"only whitespace in between": "a \n b",
	} {
		t.Run(name, func(t *testing.T) {
			backend := &fakeStoredSecretBackend{t: t}
			h := newResourceTestHarness(t, backend.handler(), NewSecretResource)
			config := h.config(secretTestConfig(value))

			h.mustApply(config)
			h.refresh()
			h.requireNoChanges(config)

			if got, _ := h.stateString("value"); got != value {
				t.Errorf("expected state to keep the configured value %q, got %q", value, got)
			}
			if got, _ := h.stateString("last_updated"); got != backend.updatedAt() {
				t.Errorf("expected last_updated %q, got %q", backend.updatedAt(), got)
			}
		})
	}
}

func TestSecretPlanDetectsValueChanges(t *testing.T) {
	for name, stored := range map[string]string{
		"changed outside Terraform": "someone-elses-value\n",
		// The API keeps one trailing newline, so losing it is a real change.
		"trailing newline removed": "line one",
	} {
		t.Run(name, func(t *testing.T) {
			backend := &fakeStoredSecretBackend{t: t}
			h := newResourceTestHarness(t, backend.handler(), NewSecretResource)
			config := h.config(secretTestConfig("line one\n\n"))
			h.mustApply(config)

			backend.value = stored
			h.refresh()

			if got, _ := h.stateString("value"); got != stored {
				t.Fatalf("expected the refresh to pick up %q, got %q", stored, got)
			}
			h.mustApply(config)
			if backend.value != "line one\n" {
				t.Errorf("expected the apply to restore the configured value, got %q", backend.value)
			}
			h.refresh()
			h.requireNoChanges(config)
		})
	}
}

// A secret approval policy makes the provider read the merged secret back into state.
func TestSecretApprovalKeepsConfiguredValue(t *testing.T) {
	backend := &fakeStoredSecretBackend{t: t, needsApproval: true}
	h := newResourceTestHarness(t, backend.handler(), NewSecretResource)

	for _, value := range []string{"line one\n\n", "line two\r\n"} {
		config := h.config(secretTestConfig(value))
		h.mustApply(config)
		if got, _ := h.stateString("value"); got != value {
			t.Fatalf("expected the planned value %q after apply, got %q", value, got)
		}
		h.refresh()
		h.requireNoChanges(config)
	}
}

// Terraform applies ignore_changes to the plan that the provider returned, so the provider gets the
// prior last_updated as a planned value and must return exactly that.
func TestSecretUpdateWithIgnoredLastUpdated(t *testing.T) {
	for name, needsApproval := range map[string]bool{"direct": false, "with approval": true} {
		t.Run(name, func(t *testing.T) {
			backend := &fakeStoredSecretBackend{t: t, needsApproval: needsApproval}
			h := newResourceTestHarness(t, backend.handler(), NewSecretResource)
			h.mustApply(h.config(secretTestConfig("some-value", "tag-one")))
			prior, _ := h.stateString("last_updated")

			config := h.config(secretTestConfig("some-value"))
			planned, plannedPrivate, diags := h.plan(config)
			requireNoDiagnostics(t, diags)
			attributes := map[string]tftypes.Value{}
			if err := planned.As(&attributes); err != nil {
				t.Fatal(err)
			}
			if attributes["last_updated"].IsKnown() {
				t.Fatal("expected a real update to plan last_updated as unknown")
			}
			attributes["last_updated"] = tftypes.NewValue(tftypes.String, prior)

			applied, err := h.server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
				TypeName:       h.typeName,
				PriorState:     h.dynamic(h.state),
				PlannedState:   h.dynamic(tftypes.NewValue(h.objType, attributes)),
				Config:         h.dynamic(config),
				PlannedPrivate: plannedPrivate,
			})
			if err != nil {
				t.Fatal(err)
			}
			requireNoDiagnostics(t, applied.Diagnostics)
			h.state = h.value(applied.NewState)

			if len(backend.tagIDs) != 0 {
				t.Errorf("expected the update to remove the tag, got %v", backend.tagIDs)
			}
			if got, _ := h.stateString("last_updated"); got != prior {
				t.Errorf("expected the planned last_updated %q after apply, got %q", prior, got)
			}

			h.refresh()
			if got, _ := h.stateString("last_updated"); got != backend.updatedAt() {
				t.Errorf("expected the refresh to store last_updated %q, got %q", backend.updatedAt(), got)
			}
			h.requireNoChanges(config)
		})
	}
}
