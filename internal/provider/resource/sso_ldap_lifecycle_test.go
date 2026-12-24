package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	ssoLdapTestOrgID    = "5b6c7d8e-9f01-4a23-8b45-6c7d8e9f0a1b"
	ssoLdapTestConfigID = "0a1b2c3d-4e5f-4061-8273-9a0b1c2d3e4f"
)

type fakeLdapConfig struct {
	IsActive             bool
	URL                  string
	BindDN               string
	BindPass             string
	UniqueUserAttribute  string
	SearchBase           string
	SearchFilter         string
	GroupSearchBase      string
	GroupSearchFilter    string
	CaCert               string
	ClientCertificate    string
	ClientKeyCertificate string
}

type fakeLdapGroupMap struct {
	ID          string
	LdapGroupCN string
	GroupSlug   string
}

type fakeLdapBackend struct {
	t           *testing.T
	config      *fakeLdapConfig
	postBodies  []map[string]any
	patchBodies []map[string]any

	directoryGroups []string
	groupSlugs      map[string]bool
	groupMaps       []fakeLdapGroupMap
	nextGroupMapID  int
}

func (b *fakeLdapBackend) writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		b.t.Error(err)
	}
}

func (b *fakeLdapBackend) apiError(w http.ResponseWriter, status int, message string) {
	b.writeJSON(w, status, map[string]any{"statusCode": status, "message": message})
}

func (b *fakeLdapBackend) apply(c *fakeLdapConfig, body map[string]any) {
	stringFields := map[string]*string{
		"url": &c.URL, "bindDN": &c.BindDN, "bindPass": &c.BindPass, "uniqueUserAttribute": &c.UniqueUserAttribute,
		"searchBase": &c.SearchBase, "searchFilter": &c.SearchFilter, "groupSearchBase": &c.GroupSearchBase,
		"groupSearchFilter": &c.GroupSearchFilter, "caCert": &c.CaCert, "clientCertificate": &c.ClientCertificate,
		"clientKeyCertificate": &c.ClientKeyCertificate,
	}
	for key, value := range body {
		if field, ok := stringFields[key]; ok {
			s, _ := value.(string)
			*field = strings.TrimSpace(s)
		}
		if key == "isActive" {
			c.IsActive, _ = value.(bool)
		}
	}
}

func (b *fakeLdapBackend) handler() http.Handler {
	const path = "/api/v1/sso/ldap/config"
	const mtlsMismatch = "clientCertificate and clientKeyCertificate must be provided together for mTLS."
	mux := http.NewServeMux()

	mux.HandleFunc("GET "+path, func(w http.ResponseWriter, _ *http.Request) {
		if b.config == nil {
			b.apiError(w, http.StatusNotFound, "Failed to find LDAP config")
			return
		}
		c := b.config
		b.writeJSON(w, http.StatusOK, map[string]any{
			"id": ssoLdapTestConfigID, "orgId": ssoLdapTestOrgID, "isActive": c.IsActive, "url": c.URL,
			"bindDN": c.BindDN, "bindPass": c.BindPass, "uniqueUserAttribute": c.UniqueUserAttribute,
			"searchBase": c.SearchBase, "searchFilter": c.SearchFilter, "groupSearchBase": c.GroupSearchBase,
			"groupSearchFilter": c.GroupSearchFilter, "caCert": c.CaCert, "clientCertificate": c.ClientCertificate,
			"hasClientKeyCertificate": c.ClientKeyCertificate != "",
		})
	})

	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			b.apiError(w, http.StatusUnprocessableEntity, "Invalid body")
			return
		}
		b.postBodies = append(b.postBodies, body)
		if b.config != nil {
			b.apiError(w, http.StatusConflict, "An LDAP configuration already exists for this organization.")
			return
		}
		c := &fakeLdapConfig{
			UniqueUserAttribute: "uidNumber",
			SearchFilter:        "(uid={{username}})",
			GroupSearchFilter:   "(|(memberUid={{.Username}})(member={{.UserDN}})(uniqueMember={{.UserDN}}))",
		}
		b.apply(c, body)
		if (c.ClientCertificate == "") != (c.ClientKeyCertificate == "") {
			b.apiError(w, http.StatusBadRequest, mtlsMismatch)
			return
		}
		b.config = c
		b.writeJSON(w, http.StatusOK, map[string]any{"id": ssoLdapTestConfigID, "orgId": ssoLdapTestOrgID})
	})

	mux.HandleFunc("PATCH "+path, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			b.apiError(w, http.StatusUnprocessableEntity, "Invalid body")
			return
		}
		b.patchBodies = append(b.patchBodies, body)
		if b.config == nil {
			b.apiError(w, http.StatusNotFound, "Failed to find LDAP config")
			return
		}
		updated := *b.config
		b.apply(&updated, body)
		if (updated.ClientCertificate == "") != (updated.ClientKeyCertificate == "") {
			b.apiError(w, http.StatusBadRequest, mtlsMismatch)
			return
		}
		b.config = &updated
		b.writeJSON(w, http.StatusOK, map[string]any{"id": ssoLdapTestConfigID, "orgId": ssoLdapTestOrgID})
	})

	mux.HandleFunc("DELETE "+path, func(w http.ResponseWriter, _ *http.Request) {
		if b.config == nil {
			b.apiError(w, http.StatusNotFound, "Failed to find LDAP config")
			return
		}
		b.config = nil
		b.groupMaps = nil
		b.writeJSON(w, http.StatusOK, map[string]any{"id": ssoLdapTestConfigID})
	})

	b.groupMapRoutes(mux, path+"/{configId}/group-maps")
	return mux
}

func (b *fakeLdapBackend) groupMapRoutes(mux *http.ServeMux, path string) {
	configMissing := func(w http.ResponseWriter, r *http.Request) bool {
		if b.config == nil || r.PathValue("configId") != ssoLdapTestConfigID {
			b.apiError(w, http.StatusNotFound, "Failed to find organization LDAP data")
			return true
		}
		return false
	}

	mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
		if configMissing(w, r) {
			return
		}
		list := []map[string]any{}
		for _, m := range b.groupMaps {
			list = append(list, map[string]any{
				"id": m.ID, "ldapConfigId": ssoLdapTestConfigID, "ldapGroupCN": m.LdapGroupCN,
				"group": map[string]any{"id": "group-" + m.GroupSlug, "name": m.GroupSlug, "slug": m.GroupSlug},
			})
		}
		b.writeJSON(w, http.StatusOK, list)
	})

	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			LdapGroupCN string `json:"ldapGroupCN"`
			GroupSlug   string `json:"groupSlug"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			b.apiError(w, http.StatusUnprocessableEntity, "Invalid body")
			return
		}
		if configMissing(w, r) {
			return
		}
		if b.config.GroupSearchBase == "" {
			b.apiError(w, http.StatusBadRequest, "Configure a group search base in your LDAP configuration in order to proceed.")
			return
		}

		// The directory matches cn without regard to case; Infisical prefers the exact spelling and stores the
		// directory's spelling.
		var matched string
		for _, cn := range b.directoryGroups {
			if cn == body.LdapGroupCN {
				matched = cn
				break
			}
			if strings.EqualFold(cn, body.LdapGroupCN) {
				matched = cn
			}
		}
		if matched == "" {
			b.apiError(w, http.StatusNotFound, "Failed to find LDAP Group CN")
			return
		}
		if !b.groupSlugs[body.GroupSlug] {
			b.apiError(w, http.StatusNotFound, fmt.Sprintf("Failed to find group with slug '%s'", body.GroupSlug))
			return
		}
		for _, m := range b.groupMaps {
			if m.LdapGroupCN == matched && m.GroupSlug == body.GroupSlug {
				b.apiError(w, http.StatusConflict, fmt.Sprintf("LDAP group '%s' is already mapped to group '%s'.", matched, body.GroupSlug))
				return
			}
		}

		b.nextGroupMapID++
		m := fakeLdapGroupMap{ID: fmt.Sprintf("00000000-0000-4000-8000-%012d", b.nextGroupMapID), LdapGroupCN: matched, GroupSlug: body.GroupSlug}
		b.groupMaps = append(b.groupMaps, m)
		b.writeJSON(w, http.StatusOK, map[string]any{"id": m.ID, "ldapConfigId": ssoLdapTestConfigID, "ldapGroupCN": m.LdapGroupCN, "groupId": "group-" + m.GroupSlug})
	})

	mux.HandleFunc("DELETE "+path+"/{groupMapId}", func(w http.ResponseWriter, r *http.Request) {
		if configMissing(w, r) {
			return
		}
		for i, m := range b.groupMaps {
			if m.ID == r.PathValue("groupMapId") {
				b.groupMaps = append(b.groupMaps[:i], b.groupMaps[i+1:]...)
				b.writeJSON(w, http.StatusOK, map[string]any{"id": m.ID})
				return
			}
		}
		b.apiError(w, http.StatusNotFound, "LDAP group map not found")
	})
}

func (b *fakeLdapBackend) lastPatch(t *testing.T) map[string]any {
	t.Helper()
	if len(b.patchBodies) == 0 {
		t.Fatal("expected a PATCH request")
	}
	return b.patchBodies[len(b.patchBodies)-1]
}

type ssoLdapTestProvider struct {
	client      *infisical.Client
	newResource func() resource.Resource
}

func (p *ssoLdapTestProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "infisical"
}

func (p *ssoLdapTestProvider) Schema(_ context.Context, _ provider.SchemaRequest, _ *provider.SchemaResponse) {
}

func (p *ssoLdapTestProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData = p.client
}

func (p *ssoLdapTestProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{p.newResource}
}

func (p *ssoLdapTestProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}

type ssoLdapHarness struct {
	t        *testing.T
	typeName string
	backend  *fakeLdapBackend
	server   tfprotov6.ProviderServer
	schema   schema.Schema
	objType  tftypes.Object
	state    tftypes.Value
	private  []byte

	// lastReplace holds the attributes that forced a replacement in the last plan.
	lastReplace []*tftypes.AttributePath
}

func newSsoLdapHarness(t *testing.T) *ssoLdapHarness {
	t.Helper()
	return newSsoTestHarness(t, &fakeLdapBackend{t: t}, NewSsoLdapResource)
}

func newSsoTestHarness(t *testing.T, backend *fakeLdapBackend, newResource func() resource.Resource) *ssoLdapHarness {
	t.Helper()
	h := newResourceTestHarness(t, backend.handler(), newResource)
	h.backend = backend
	return h
}

func newResourceTestHarness(t *testing.T, handler http.Handler, newResource func() resource.Resource) *ssoLdapHarness {
	t.Helper()
	ctx := context.Background()

	httpServer := httptest.NewServer(handler)
	t.Cleanup(httpServer.Close)
	client := &infisical.Client{Config: infisical.Config{
		HttpClient:            resty.New().SetBaseURL(httpServer.URL),
		IsMachineIdentityAuth: true,
	}}

	server := providerserver.NewProtocol6(&ssoLdapTestProvider{client: client, newResource: newResource})()
	emptyType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
	emptyConfig, err := tfprotov6.NewDynamicValue(emptyType, tftypes.NewValue(emptyType, map[string]tftypes.Value{}))
	if err != nil {
		t.Fatal(err)
	}
	configured, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &emptyConfig})
	if err != nil {
		t.Fatal(err)
	}
	requireNoDiagnostics(t, configured.Diagnostics)

	r := newResource()
	var metadata resource.MetadataResponse
	r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "infisical"}, &metadata)
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	s := schemaResp.Schema
	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema type is not an object")
	}

	return &ssoLdapHarness{t: t, typeName: metadata.TypeName, server: server, schema: s, objType: objType, state: tftypes.NewValue(objType, nil)}
}

func (h *ssoLdapHarness) config(attributes map[string]any) tftypes.Value {
	h.t.Helper()
	for name := range attributes {
		if _, ok := h.objType.AttributeTypes[name]; !ok {
			h.t.Fatalf("unknown attribute %q", name)
		}
	}
	values := map[string]tftypes.Value{}
	for name, attributeType := range h.objType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, attributes[name])
	}
	return tftypes.NewValue(h.objType, values)
}

func (h *ssoLdapHarness) dynamic(value tftypes.Value) *tfprotov6.DynamicValue {
	h.t.Helper()
	dv, err := tfprotov6.NewDynamicValue(h.objType, value)
	if err != nil {
		h.t.Fatal(err)
	}
	return &dv
}

func (h *ssoLdapHarness) value(dv *tfprotov6.DynamicValue) tftypes.Value {
	h.t.Helper()
	value, err := dv.Unmarshal(h.objType)
	if err != nil {
		h.t.Fatal(err)
	}
	return value
}

func (h *ssoLdapHarness) proposedNewState(config tftypes.Value) tftypes.Value {
	var configValues, priorValues map[string]tftypes.Value
	if err := config.As(&configValues); err != nil {
		h.t.Fatal(err)
	}
	if !h.state.IsNull() {
		if err := h.state.As(&priorValues); err != nil {
			h.t.Fatal(err)
		}
	}
	proposed := map[string]tftypes.Value{}
	for name, attributeType := range h.objType.AttributeTypes {
		attribute := h.schema.Attributes[name]
		switch {
		case attribute.IsWriteOnly():
			proposed[name] = tftypes.NewValue(attributeType, nil)
		case configValues[name].IsNull() && attribute.IsComputed() && priorValues != nil:
			proposed[name] = priorValues[name]
		default:
			proposed[name] = configValues[name]
		}
	}
	return tftypes.NewValue(h.objType, proposed)
}

func (h *ssoLdapHarness) plan(config tftypes.Value) (tftypes.Value, []byte, []*tfprotov6.Diagnostic) {
	h.t.Helper()
	ctx := context.Background()

	validated, err := h.server.ValidateResourceConfig(ctx, &tfprotov6.ValidateResourceConfigRequest{
		TypeName:           h.typeName,
		Config:             h.dynamic(config),
		ClientCapabilities: &tfprotov6.ValidateResourceConfigClientCapabilities{WriteOnlyAttributesAllowed: true},
	})
	if err != nil {
		h.t.Fatal(err)
	}
	if hasErrorDiagnostic(validated.Diagnostics) {
		return tftypes.Value{}, nil, validated.Diagnostics
	}

	planned, err := h.server.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         h.typeName,
		PriorState:       h.dynamic(h.state),
		ProposedNewState: h.dynamic(h.proposedNewState(config)),
		Config:           h.dynamic(config),
		PriorPrivate:     h.private,
	})
	if err != nil {
		h.t.Fatal(err)
	}
	if hasErrorDiagnostic(planned.Diagnostics) {
		return tftypes.Value{}, nil, planned.Diagnostics
	}
	h.lastReplace = planned.RequiresReplace
	return h.value(planned.PlannedState), planned.PlannedPrivate, nil
}

func (h *ssoLdapHarness) apply(config tftypes.Value) []*tfprotov6.Diagnostic {
	h.t.Helper()
	planned, plannedPrivate, diags := h.plan(config)
	if diags != nil {
		return diags
	}
	if len(h.lastReplace) > 0 && !h.state.IsNull() {
		if diags := h.destroy(); hasErrorDiagnostic(diags) {
			return diags
		}
		h.state, h.private = tftypes.NewValue(h.objType, nil), nil
		if planned, plannedPrivate, diags = h.plan(config); diags != nil {
			return diags
		}
	}
	applied, err := h.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:       h.typeName,
		PriorState:     h.dynamic(h.state),
		PlannedState:   h.dynamic(planned),
		Config:         h.dynamic(config),
		PlannedPrivate: plannedPrivate,
	})
	if err != nil {
		h.t.Fatal(err)
	}
	if hasErrorDiagnostic(applied.Diagnostics) {
		return applied.Diagnostics
	}
	h.state = h.value(applied.NewState)
	h.private = applied.Private
	return nil
}

func (h *ssoLdapHarness) mustApply(config tftypes.Value) {
	h.t.Helper()
	requireNoDiagnostics(h.t, h.apply(config))
}

func (h *ssoLdapHarness) refresh() {
	h.t.Helper()
	read, err := h.server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{
		TypeName:     h.typeName,
		CurrentState: h.dynamic(h.state),
		Private:      h.private,
	})
	if err != nil {
		h.t.Fatal(err)
	}
	requireNoDiagnostics(h.t, read.Diagnostics)
	h.state = h.value(read.NewState)
	h.private = read.Private
}

func (h *ssoLdapHarness) requireNoChanges(config tftypes.Value) {
	h.t.Helper()
	h.refresh()
	planned, _, diags := h.plan(config)
	requireNoDiagnostics(h.t, diags)
	if diff, err := planned.Diff(h.state); err != nil || len(diff) > 0 {
		h.t.Fatalf("expected no changes, got %v (err %v)", diff, err)
	}
}

func (h *ssoLdapHarness) importID(id string) []*tfprotov6.Diagnostic {
	h.t.Helper()
	imported, err := h.server.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{
		TypeName: h.typeName,
		ID:       id,
	})
	if err != nil {
		h.t.Fatal(err)
	}
	if hasErrorDiagnostic(imported.Diagnostics) {
		return imported.Diagnostics
	}
	h.state = h.value(imported.ImportedResources[0].State)
	h.private = imported.ImportedResources[0].Private
	h.refresh()
	return nil
}

func (h *ssoLdapHarness) destroy() []*tfprotov6.Diagnostic {
	h.t.Helper()
	null := tftypes.NewValue(h.objType, nil)
	applied, err := h.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     h.typeName,
		PriorState:   h.dynamic(h.state),
		PlannedState: h.dynamic(null),
		Config:       h.dynamic(null),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return applied.Diagnostics
}

func (h *ssoLdapHarness) stateAttribute(name string) tftypes.Value {
	h.t.Helper()
	var values map[string]tftypes.Value
	if err := h.state.As(&values); err != nil {
		h.t.Fatal(err)
	}
	return values[name]
}

func (h *ssoLdapHarness) stateString(name string) (string, bool) {
	h.t.Helper()
	value := h.stateAttribute(name)
	if value.IsNull() {
		return "", true
	}
	var s string
	if err := value.As(&s); err != nil {
		h.t.Fatal(err)
	}
	return s, false
}

func (h *ssoLdapHarness) stateInt(name string) int64 {
	h.t.Helper()
	value := h.stateAttribute(name)
	if value.IsNull() {
		return 0
	}
	var n big.Float
	if err := value.As(&n); err != nil {
		h.t.Fatal(err)
	}
	i, _ := n.Int64()
	return i
}

func hasErrorDiagnostic(diags []*tfprotov6.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			return true
		}
	}
	return false
}

func formatDiagnostics(diags []*tfprotov6.Diagnostic) string {
	var parts []string
	for _, d := range diags {
		parts = append(parts, fmt.Sprintf("%s: %s", d.Summary, d.Detail))
	}
	return strings.Join(parts, "; ")
}

func requireNoDiagnostics(t *testing.T, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	if hasErrorDiagnostic(diags) {
		t.Fatalf("unexpected error: %s", formatDiagnostics(diags))
	}
}

func requireErrorContaining(t *testing.T, diags []*tfprotov6.Diagnostic, text string) {
	t.Helper()
	if !hasErrorDiagnostic(diags) {
		t.Fatalf("expected an error containing %q, got none", text)
	}
	if !strings.Contains(formatDiagnostics(diags), text) {
		t.Fatalf("expected an error containing %q, got: %s", text, formatDiagnostics(diags))
	}
}

const (
	ssoLdapTestCert = "-----BEGIN CERTIFICATE-----\nCLIENT\n-----END CERTIFICATE-----"
	ssoLdapTestKey  = "-----BEGIN PRIVATE KEY-----\nKEY-1\n-----END PRIVATE KEY-----"
)

func ssoLdapBaseConfig() map[string]any {
	return map[string]any{
		"url":              "ldaps://ldap.example.com:636",
		"bind_dn":          "cn=infisical,ou=Users,dc=example,dc=com",
		"bind_password":    "bind-secret",
		"user_search_base": "ou=people,dc=example,dc=com",
	}
}

func ssoLdapWithMtls(attributes map[string]any, key string, version int) map[string]any {
	attributes["client_certificate"] = ssoLdapTestCert + "\n" // As read with file(), which ends in a newline.
	attributes["client_private_key_wo"] = key
	attributes["client_private_key_wo_version"] = version
	return attributes
}

func ssoLdapTestSchema(t *testing.T) schema.Schema {
	t.Helper()
	var resp resource.SchemaResponse
	NewSsoLdapResource().Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", resp.Diagnostics)
	}
	return resp.Schema
}

func TestSsoLdapSchema(t *testing.T) {
	ctx := context.Background()
	s := ssoLdapTestSchema(t)

	if diags := s.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("schema is invalid: %v", diags)
	}

	var model SsoLdapResourceModel
	state := tfsdk.State{Schema: s}
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatalf("model does not match the schema: %v", diags)
	}

	for _, name := range []string{"bind_password_wo", "client_private_key_wo"} {
		attribute := s.Attributes[name]
		if !attribute.IsWriteOnly() || !attribute.IsSensitive() {
			t.Errorf("expected %s to be write-only and sensitive", name)
		}
	}
	if _, ok := s.Attributes["client_private_key"]; ok {
		t.Error("the client key must only be settable as a write-only value")
	}
}

func TestSsoLdapCreateAndUpdate(t *testing.T) {
	h := newSsoLdapHarness(t)
	config := ssoLdapWithMtls(ssoLdapBaseConfig(), ssoLdapTestKey, 1)
	h.mustApply(h.config(config))

	post := h.backend.postBodies[0]
	if post["clientKeyCertificate"] != ssoLdapTestKey || post["bindPass"] != "bind-secret" {
		t.Fatalf("create must send the bind password and the key, got %v", post)
	}
	if value, ok := post["groupSearchBase"]; !ok || value != "" {
		t.Fatalf("create must send groupSearchBase as \"\", got %v", post)
	}
	if id, _ := h.stateString("id"); id != ssoLdapTestConfigID {
		t.Fatalf("expected id %s, got %s", ssoLdapTestConfigID, id)
	}
	h.requireNoChanges(h.config(config))

	config["is_active"] = true
	config["user_search_filter"] = "(sAMAccountName={{username}})"
	h.mustApply(h.config(config))

	patch := h.backend.lastPatch(t)
	if _, sent := patch["clientKeyCertificate"]; sent {
		t.Fatalf("the key must not be sent while its version is unchanged, got %v", patch)
	}
	if !h.backend.config.IsActive || h.backend.config.SearchFilter != "(sAMAccountName={{username}})" {
		t.Fatal("the update did not reach Infisical")
	}
	h.requireNoChanges(h.config(config))

	delete(config, "user_search_filter")
	h.mustApply(h.config(config))
	if h.backend.config.SearchFilter != ssoLdapDefaultUserSearchFilter {
		t.Fatalf("expected the default search filter back, got %q", h.backend.config.SearchFilter)
	}
	h.requireNoChanges(h.config(config))
}

func TestSsoLdapWriteOnlyBindPassword(t *testing.T) {
	h := newSsoLdapHarness(t)
	config := ssoLdapBaseConfig()
	delete(config, "bind_password")
	config["bind_password_wo"] = "first-secret"
	config["bind_password_wo_version"] = 1
	h.mustApply(h.config(config))

	if h.backend.config.BindPass != "first-secret" {
		t.Fatalf("create must send bind_password_wo, Infisical has %q", h.backend.config.BindPass)
	}
	if _, null := h.stateString("bind_password"); !null {
		t.Fatal("the password must not be in state")
	}
	h.requireNoChanges(h.config(config))

	// A new value without a version bump is not sent: Terraform cannot see write-only changes.
	config["bind_password_wo"] = "second-secret"
	config["is_active"] = true
	h.mustApply(h.config(config))
	if _, sent := h.backend.lastPatch(t)["bindPass"]; sent || h.backend.config.BindPass != "first-secret" {
		t.Fatal("the password must not be sent while its version is unchanged")
	}

	config["bind_password_wo_version"] = 2
	h.mustApply(h.config(config))
	if h.backend.config.BindPass != "second-secret" {
		t.Fatalf("a version bump must send the new password, Infisical has %q", h.backend.config.BindPass)
	}
	if _, null := h.stateString("bind_password"); !null {
		t.Fatal("the password must not be in state after an update")
	}
}

// Infisical stores the certificate and the key together, so each way of changing mTLS has to keep them in step.
func TestSsoLdapMtlsChanges(t *testing.T) {
	t.Run("removing mTLS clears the certificate and the key", func(t *testing.T) {
		h := newSsoLdapHarness(t)
		h.mustApply(h.config(ssoLdapWithMtls(ssoLdapBaseConfig(), ssoLdapTestKey, 1)))

		h.mustApply(h.config(ssoLdapBaseConfig()))
		if h.backend.config.ClientCertificate != "" || h.backend.config.ClientKeyCertificate != "" {
			t.Fatalf("expected no certificate and no key, got %+v", h.backend.config)
		}
		h.requireNoChanges(h.config(ssoLdapBaseConfig()))
	})

	t.Run("a version bump sends the new key", func(t *testing.T) {
		h := newSsoLdapHarness(t)
		h.mustApply(h.config(ssoLdapWithMtls(ssoLdapBaseConfig(), ssoLdapTestKey, 1)))

		h.mustApply(h.config(ssoLdapWithMtls(ssoLdapBaseConfig(), "KEY-2", 2)))
		if h.backend.config.ClientKeyCertificate != "KEY-2" {
			t.Fatalf("expected the new key, Infisical has %q", h.backend.config.ClientKeyCertificate)
		}
	})

	t.Run("mTLS added outside Terraform is removed", func(t *testing.T) {
		h := newSsoLdapHarness(t)
		h.mustApply(h.config(ssoLdapBaseConfig()))
		h.backend.config.ClientCertificate = ssoLdapTestCert
		h.backend.config.ClientKeyCertificate = ssoLdapTestKey

		h.refresh()
		h.mustApply(h.config(ssoLdapBaseConfig()))
		if h.backend.config.ClientCertificate != "" || h.backend.config.ClientKeyCertificate != "" {
			t.Fatalf("expected no certificate and no key, got %+v", h.backend.config)
		}
	})

	t.Run("mTLS removed outside Terraform fails the plan until the key version is bumped", func(t *testing.T) {
		h := newSsoLdapHarness(t)
		config := ssoLdapWithMtls(ssoLdapBaseConfig(), ssoLdapTestKey, 1)
		h.mustApply(h.config(config))
		h.backend.config.ClientCertificate = ""
		h.backend.config.ClientKeyCertificate = ""

		h.refresh()
		patches := len(h.backend.patchBodies)
		requireErrorContaining(t, h.apply(h.config(config)), "client_private_key_wo_version")
		if len(h.backend.patchBodies) != patches {
			t.Fatal("the plan error must stop the apply before any request")
		}

		h.mustApply(h.config(ssoLdapWithMtls(ssoLdapBaseConfig(), ssoLdapTestKey, 2)))
		if h.backend.config.ClientKeyCertificate != ssoLdapTestKey || h.backend.config.ClientCertificate != ssoLdapTestCert {
			t.Fatalf("expected mTLS to be restored, got %+v", h.backend.config)
		}
	})
}

func TestSsoLdapImport(t *testing.T) {
	existing := func() *fakeLdapConfig {
		return &fakeLdapConfig{
			URL: "ldaps://ldap.example.com:636", BindDN: "cn=infisical,ou=Users,dc=example,dc=com", BindPass: "bind-secret",
			UniqueUserAttribute: "uidNumber", SearchBase: "ou=people,dc=example,dc=com", SearchFilter: "(uid={{username}})",
			GroupSearchFilter:    "(|(memberUid={{.Username}})(member={{.UserDN}})(uniqueMember={{.UserDN}}))",
			ClientCertificate:    ssoLdapTestCert,
			ClientKeyCertificate: ssoLdapTestKey,
		}
	}

	t.Run("plain import plans clean and does not resend the key", func(t *testing.T) {
		h := newSsoLdapHarness(t)
		h.backend.config = existing()
		requireNoDiagnostics(t, h.importID(ssoLdapTestOrgID))

		if password, _ := h.stateString("bind_password"); password != "bind-secret" {
			t.Fatalf("expected the password from Infisical in state, got %q", password)
		}
		h.requireNoChanges(h.config(ssoLdapWithMtls(ssoLdapBaseConfig(), ssoLdapTestKey, 1)))
	})

	t.Run("write-only import keeps the password out of state", func(t *testing.T) {
		h := newSsoLdapHarness(t)
		h.backend.config = existing()
		requireNoDiagnostics(t, h.importID("write-only:"+ssoLdapTestOrgID))

		if _, null := h.stateString("bind_password"); !null {
			t.Fatal("the password must not be in state")
		}
		if version := h.stateInt("bind_password_wo_version"); version != 1 {
			t.Fatalf("expected bind_password_wo_version 1, got %d", version)
		}
		config := ssoLdapWithMtls(ssoLdapBaseConfig(), ssoLdapTestKey, 1)
		delete(config, "bind_password")
		config["bind_password_wo"] = "bind-secret"
		config["bind_password_wo_version"] = 1
		h.requireNoChanges(h.config(config))
	})

	t.Run("a key version other than 1 sends the key once", func(t *testing.T) {
		h := newSsoLdapHarness(t)
		h.backend.config = existing()
		requireNoDiagnostics(t, h.importID(ssoLdapTestOrgID))

		config := ssoLdapWithMtls(ssoLdapBaseConfig(), "KEY-FROM-CONFIG", 3)
		h.mustApply(h.config(config))
		if h.backend.config.ClientKeyCertificate != "KEY-FROM-CONFIG" {
			t.Fatalf("expected the key from config, Infisical has %q", h.backend.config.ClientKeyCertificate)
		}
		h.requireNoChanges(h.config(config))
	})

	t.Run("no key in Infisical imports without a key version", func(t *testing.T) {
		h := newSsoLdapHarness(t)
		h.backend.config = existing()
		h.backend.config.ClientCertificate, h.backend.config.ClientKeyCertificate = "", ""
		requireNoDiagnostics(t, h.importID(ssoLdapTestOrgID))
		h.requireNoChanges(h.config(ssoLdapBaseConfig()))
	})

	t.Run("rejects another organization", func(t *testing.T) {
		h := newSsoLdapHarness(t)
		h.backend.config = existing()
		requireErrorContaining(t, h.importID("ffffffff-ffff-4fff-8fff-ffffffffffff"), ssoLdapTestOrgID)
	})
}

// A configuration deleted outside Terraform is created again, and destroying it then is not an error.
func TestSsoLdapDeletedOutsideTerraform(t *testing.T) {
	h := newSsoLdapHarness(t)
	h.mustApply(h.config(ssoLdapBaseConfig()))
	h.backend.config = nil

	h.refresh()
	if !h.state.IsNull() {
		t.Fatal("expected the resource to be removed from state")
	}
	h.mustApply(h.config(ssoLdapBaseConfig()))
	if h.backend.config == nil || len(h.backend.postBodies) != 2 {
		t.Fatal("expected the configuration to be created again")
	}

	h.backend.config = nil
	requireNoDiagnostics(t, h.destroy())
}

func TestSsoLdapPlanValidation(t *testing.T) {
	h := newSsoLdapHarness(t)

	certWithoutKey := ssoLdapBaseConfig()
	certWithoutKey["client_certificate"] = ssoLdapTestCert
	requireErrorContaining(t, h.apply(h.config(certWithoutKey)), "client_private_key_wo")

	bothPasswords := ssoLdapBaseConfig()
	bothPasswords["bind_password_wo"] = "other"
	bothPasswords["bind_password_wo_version"] = 1
	requireErrorContaining(t, h.apply(h.config(bothPasswords)), "bind_password")

	if len(h.backend.postBodies) != 0 {
		t.Fatal("an invalid configuration must not reach Infisical")
	}
}
