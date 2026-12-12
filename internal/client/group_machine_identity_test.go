package infisicalclient

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"testing"
)

func TestListGroupMachineIdentitiesNotFound(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/groups/missing/machine-identities", jsonResponse(http.StatusNotFound, `{"statusCode":404,"message":"Failed to find group with ID missing"}`))
	client := testClient(t, mux.ServeHTTP)

	if _, err := client.ListGroupMachineIdentities(ListGroupMachineIdentitiesRequest{GroupID: "missing"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got: %v", err)
	}
}

func TestListGroupMachineIdentitiesForbidden(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/groups/g1/machine-identities", jsonResponse(http.StatusForbidden, `{"statusCode":403,"message":"forbidden"}`))
	client := testClient(t, mux.ServeHTTP)

	if _, err := client.ListGroupMachineIdentities(ListGroupMachineIdentitiesRequest{GroupID: "g1"}); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("expected a non-ErrNotFound error, got: %v", err)
	}
}

// Without filter=assignedMachineIdentities the API returns every machine identity in the organization,
// and without an explicit limit it returns only 10.
func TestListGroupMachineIdentitiesQuery(t *testing.T) {
	var queries []map[string][]string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/groups/g1/machine-identities", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		queries = append(queries, r.URL.Query())
		jsonResponse(http.StatusOK, `{"machineIdentities":[{"id":"i1","name":"ci","isPartOfGroup":true}],"totalCount":1}`)(w, r)
	})
	client := testClient(t, mux.ServeHTTP)

	got, err := client.ListGroupMachineIdentities(ListGroupMachineIdentitiesRequest{GroupID: "g1"})
	if err != nil {
		t.Fatalf("expected the list to succeed, got: %v", err)
	}
	if len(got.MachineIdentities) != 1 || got.MachineIdentities[0].ID != "i1" || !got.MachineIdentities[0].IsPartOfGroup {
		t.Errorf("unexpected machine identities: %+v", got.MachineIdentities)
	}

	if len(queries) != 1 {
		t.Fatalf("expected one request, got %d", len(queries))
	}
	for key, want := range map[string]string{"filter": "assignedMachineIdentities", "limit": "100", "offset": "0"} {
		if got := queries[0][key]; len(got) != 1 || got[0] != want {
			t.Errorf("expected %s=%s, got %v", key, want, got)
		}
	}
}

// The server below behaves like the API: it pages by offset and limit and returns 10 items when no limit is sent.
// A member that sorts after the tenth identity must still be found, or Read drops it from the state and the next
// apply fails with "Identity is already part of the group".
func TestListGroupMachineIdentitiesPaginates(t *testing.T) {
	for name, total := range map[string]int{
		"empty group":           0,
		"single page":           3,
		"more than ten":         15,
		"exactly one full page": 100,
		"second page":           150,
		"exactly two pages":     200,
	} {
		t.Run(name, func(t *testing.T) {
			requests := 0
			mux := http.NewServeMux()
			mux.HandleFunc("/api/v1/groups/g1/machine-identities", func(w http.ResponseWriter, r *http.Request) {
				requests++
				offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
				limit := 10
				if l := r.URL.Query().Get("limit"); l != "" {
					limit, _ = strconv.Atoi(l)
				}

				page := []GroupMachineIdentity{}
				for i := offset; i < total && i < offset+limit; i++ {
					page = append(page, GroupMachineIdentity{ID: fmt.Sprintf("i%d", i), Name: fmt.Sprintf("identity-%03d", i), IsPartOfGroup: true})
				}

				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(ListGroupMachineIdentitiesResponse{MachineIdentities: page, TotalCount: total})
			})
			client := testClient(t, mux.ServeHTTP)

			got, err := client.ListGroupMachineIdentities(ListGroupMachineIdentitiesRequest{GroupID: "g1"})
			if err != nil {
				t.Fatalf("expected the list to succeed, got: %v", err)
			}
			if len(got.MachineIdentities) != total {
				t.Fatalf("expected %d machine identities, got %d", total, len(got.MachineIdentities))
			}
			for i, identity := range got.MachineIdentities {
				if want := fmt.Sprintf("i%d", i); identity.ID != want {
					t.Fatalf("expected machine identity %s at position %d, got %s", want, i, identity.ID)
				}
			}

			wantRequests := (total + 99) / 100
			if wantRequests == 0 {
				wantRequests = 1
			}
			if requests != wantRequests {
				t.Errorf("expected %d request(s), got %d", wantRequests, requests)
			}
		})
	}
}
