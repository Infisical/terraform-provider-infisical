package resource

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const immediateCreateResponse = `{"certificate":{"certificate":"CERT-NEW","issuingCaCertificate":"CA","certificateChain":"CHAIN-NEW","privateKey":"KEY-NEW","serialNumber":"serial-new","certificateId":"cert-new"},"certificateRequestId":"req-new"}`

func testMetadataSet(pairs ...string) types.Set {
	entries := make([]infisical.MetaEntry, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		entries = append(entries, infisical.MetaEntry{Key: pairs[i], Value: pairs[i+1]})
	}
	return certificateMetadataToSet(entries)
}

func certDetailsWithMetadataJSON(id, serial, metadata string) string {
	details := certDetailsJSON(id, serial)
	return strings.TrimSuffix(details, "}}") + `,"metadata":` + metadata + "}}"
}

func createPlanModel(metadata types.Set) certManagerCertificateResourceModel {
	plan := fieldCertModel()
	plan.Metadata = metadata
	for _, value := range []*types.String{&plan.Id, &plan.OrderId, &plan.CertificateRequestId, &plan.Status, &plan.SerialNumber, &plan.NotBefore, &plan.NotAfter, &plan.Certificate, &plan.PrivateKey, &plan.CertificateChain} {
		*value = types.StringUnknown()
	}
	return plan
}

func runCreate(t *testing.T, r *certManagerCertificateResource, plan certManagerCertificateResourceModel) certManagerCertificateResourceModel {
	t.Helper()
	s := certTestSchema(t)
	resp := resource.CreateResponse{State: certState(t, s, nil)}
	r.Create(context.Background(), resource.CreateRequest{Plan: certPlan(t, s, &plan)}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return stateModel(t, resp.State)
}

func metadataFromBody(t *testing.T, body map[string]interface{}) []infisical.MetaEntry {
	t.Helper()
	raw, err := json.Marshal(body["metadata"])
	if err != nil {
		t.Fatal(err)
	}
	var metadata []infisical.MetaEntry
	if err := json.Unmarshal(raw, &metadata); err != nil {
		t.Fatal(err)
	}
	return metadata
}

func TestCertCreateSendsMetadata(t *testing.T) {
	r := fakeAPI(t, nil, map[string]apiReply{
		"POST /api/v1/cert-manager/certificates": {body: immediateCreateResponse, check: func(body map[string]interface{}) {
			want := []infisical.MetaEntry{{Key: "team", Value: "payments"}}
			if got := metadataFromBody(t, body); !reflect.DeepEqual(got, want) {
				t.Errorf("metadata = %v, want %v", got, want)
			}
		}},
		"GET " + certAPI + "cert-new": reply(certDetailsWithMetadataJSON("cert-new", "serial-new", `[{"key":"team","value":"payments"}]`)),
	})
	got := runCreate(t, r, createPlanModel(testMetadataSet("team", "payments")))
	if !got.Metadata.Equal(testMetadataSet("team", "payments")) {
		t.Errorf("metadata in state = %v", got.Metadata)
	}
}

func TestCertCreateWithoutMetadataLeavesItUnmanaged(t *testing.T) {
	r := fakeAPI(t, nil, map[string]apiReply{
		"POST /api/v1/cert-manager/certificates": {body: immediateCreateResponse, check: func(body map[string]interface{}) {
			if _, ok := body["metadata"]; ok {
				t.Errorf("unconfigured metadata must not be sent, got %v", body["metadata"])
			}
		}},
		"GET " + certAPI + "cert-new": reply(certDetailsWithMetadataJSON("cert-new", "serial-new", `[{"key":"owner","value":"set-in-infisical"}]`)),
	})
	got := runCreate(t, r, createPlanModel(types.SetNull(certificateMetadataElementType)))
	if !got.Metadata.IsNull() {
		t.Errorf("unconfigured metadata must stay null in state, got %v", got.Metadata)
	}
}

func TestCertReadSetsMetadataFromAPI(t *testing.T) {
	for name, tt := range map[string]struct {
		state    types.Set
		metadata string
		want     types.Set
	}{
		"changed_in_infisical":      {testMetadataSet("team", "payments"), `[{"key":"team","value":"billing"},{"key":"env","value":"prod"}]`, testMetadataSet("team", "billing", "env", "prod")},
		"removed_in_infisical":      {testMetadataSet("team", "payments"), `[]`, testMetadataSet()},
		"unmanaged_stays_untracked": {types.SetNull(certificateMetadataElementType), `[{"key":"owner","value":"set-in-infisical"}]`, types.SetNull(certificateMetadataElementType)},
	} {
		t.Run(name, func(t *testing.T) {
			state := fieldCertModel()
			state.Metadata = tt.state
			r := fakeAPI(t, nil, map[string]apiReply{"GET " + certAPI + "cert-old": reply(certDetailsWithMetadataJSON("cert-old", "serial-old", tt.metadata))})
			resp := runRead(t, r, state)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if got := stateModel(t, resp.State); !got.Metadata.Equal(tt.want) {
				t.Errorf("metadata = %v, want %v", got.Metadata, tt.want)
			}
		})
	}
}

func TestCertUpdateMetadataInPlace(t *testing.T) {
	for name, tt := range map[string]struct {
		state types.Set
		plan  types.Set
		want  []infisical.MetaEntry
	}{
		"changed_sends_the_whole_set": {testMetadataSet("team", "payments"), testMetadataSet("team", "billing", "env", "prod"), []infisical.MetaEntry{{Key: "env", Value: "prod"}, {Key: "team", Value: "billing"}}},
		"empty_list_clears_it":        {testMetadataSet("team", "payments"), testMetadataSet(), []infisical.MetaEntry{}},
		"removed_attribute_clears_it": {testMetadataSet("team", "payments"), types.SetNull(certificateMetadataElementType), []infisical.MetaEntry{}},
		"first_set_on_old_state":      {types.SetNull(certificateMetadataElementType), testMetadataSet("team", "payments"), []infisical.MetaEntry{{Key: "team", Value: "payments"}}},
	} {
		t.Run(name, func(t *testing.T) {
			state := fieldCertModel()
			state.Metadata = tt.state
			plan := state
			plan.Metadata = tt.plan
			log := &certRequestLog{}
			r := fakeAPI(t, log, map[string]apiReply{
				"PATCH " + certAPI + "cert-old": {body: `{"metadata":[]}`, check: func(body map[string]interface{}) {
					raw, ok := body["metadata"]
					if !ok || raw == nil {
						t.Fatalf("metadata must always be sent so an empty list clears it, got %v", body)
					}
					got := metadataFromBody(t, body)
					if got == nil {
						got = []infisical.MetaEntry{}
					}
					slices.SortFunc(got, func(a, b infisical.MetaEntry) int { return strings.Compare(a.Key, b.Key) })
					if !reflect.DeepEqual(got, tt.want) {
						t.Errorf("metadata = %v, want %v", got, tt.want)
					}
				}},
			})
			resp, got := runUpdate(t, r, certPlan(t, certTestSchema(t), &plan), state)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if !got.Metadata.Equal(tt.plan) || got.Id.ValueString() != "cert-old" {
				t.Errorf("state after update: metadata %v, id %s", got.Metadata, got.Id.ValueString())
			}
			if reqs := log.all(); len(reqs) != 1 {
				t.Errorf("requests = %v, want one PATCH", reqs)
			}
		})
	}
}

func TestCertUpdateMetadataBeforeRenewal(t *testing.T) {
	setTestNow(t, "2026-10-25T00:00:00Z")
	state := fieldCertModel()
	state.ManualRenewOnApplyWithinDays = types.Int64Value(10)
	state.Metadata = testMetadataSet("team", "payments")
	plan := state
	plan.Metadata = testMetadataSet("team", "billing")
	log := &certRequestLog{}
	r := fakeAPI(t, log, map[string]apiReply{
		"PATCH " + certAPI + "cert-old":      {body: `{"metadata":[{"key":"team","value":"billing"}]}`},
		"POST " + certAPI + "cert-old/renew": reply(syncRenewResponse),
		"GET " + certAPI + "cert-new":        reply(certDetailsWithMetadataJSON("cert-new", "serial-new", `[{"key":"team","value":"billing"}]`)),
		"GET " + certAPI + "cert-new/bundle": reply(newBundle),
	})
	resp, got := runUpdate(t, r, renewalPlan(t, plan, state), state)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	want := []string{"PATCH " + certAPI + "cert-old", "POST " + certAPI + "cert-old/renew", "GET " + certAPI + "cert-new", "GET " + certAPI + "cert-new/bundle"}
	if strings.Join(log.all(), ",") != strings.Join(want, ",") {
		t.Errorf("requests = %v, want %v so the renewal inherits the new metadata", log.all(), want)
	}
	if got.Id.ValueString() != "cert-new" || !got.Metadata.Equal(testMetadataSet("team", "billing")) {
		t.Errorf("state after renewal: id %s, metadata %v", got.Id.ValueString(), got.Metadata)
	}
}

func TestCertUpdateMetadataSkipsDeletedCertificate(t *testing.T) {
	state := fieldCertModel()
	state.Status = types.StringValue(certificateStatusDeleted)
	state.Metadata = testMetadataSet("team", "payments")
	plan := state
	plan.Metadata = testMetadataSet("team", "billing")
	resp, _ := runUpdate(t, newCertTestResource(t, failOnRequest(t)), certPlan(t, certTestSchema(t), &plan), state)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
}

func TestCertMetadataRejectsSurroundingWhitespace(t *testing.T) {
	for value, want := range map[string]bool{"payments": true, "two words": true, "": false, " team": false, "team ": false, "a\nb": true} {
		if got := CERT_METADATA_KEY_REGEX.MatchString(value); got != want {
			t.Errorf("key %q: match = %t, want %t", value, got, want)
		}
	}
	for value, want := range map[string]bool{"": true, "prod": true, " prod": false, "prod\n": false} {
		if got := CERT_METADATA_VALUE_REGEX.MatchString(value); got != want {
			t.Errorf("value %q: match = %t, want %t", value, got, want)
		}
	}
}
