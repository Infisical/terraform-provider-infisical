package datasource

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	infisical "terraform-provider-infisical/internal/client"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	testCertificateId   = "11111111-1111-1111-1111-111111111111"
	testCertificatePath = "/api/v1/cert-manager/certificates/" + testCertificateId
)

type fakeCertificateRoute struct {
	status int
	body   string
}

// Mirrors GET /api/v1/cert-manager/certificates/:id and /:id/certificate in Infisical (certificate-router.ts).
// Every other path is recorded and answered with 404, so tests can assert exactly which routes Read called.
func certificateClient(t *testing.T, details, body fakeCertificateRoute) (*infisical.Client, *[]string) {
	t.Helper()

	var paths []string
	mux := http.NewServeMux()
	serve := func(route fakeCertificateRoute) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			paths = append(paths, r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(route.status)
			_, _ = w.Write([]byte(route.body))
		}
	}
	mux.HandleFunc(testCertificatePath, serve(details))
	mux.HandleFunc(testCertificatePath+"/certificate", serve(body))
	mux.HandleFunc("/", serve(fakeCertificateRoute{http.StatusNotFound, `{"statusCode":404,"message":"Route not found"}`}))

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return &infisical.Client{Config: infisical.Config{
		HostURL:               srv.URL,
		HttpClient:            resty.New().SetBaseURL(srv.URL),
		IsMachineIdentityAuth: true,
	}}, &paths
}

func readCertificate(t *testing.T, client *infisical.Client) datasource.ReadResponse {
	t.Helper()
	ctx := context.Background()

	ds := &CertManagerCertificateDataSource{client: client}

	var schemaResp datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("invalid schema: %v", schemaResp.Diagnostics.Errors())
	}
	s := schemaResp.Schema

	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("expected the schema to be an object type, got %T", s.Type().TerraformType(ctx))
	}
	values := map[string]tftypes.Value{}
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	values["id"] = tftypes.NewValue(tftypes.String, testCertificateId)

	config := tfsdk.Config{Schema: s, Raw: tftypes.NewValue(objType, values)}
	resp := datasource.ReadResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(objType, nil)}}
	ds.Read(ctx, datasource.ReadRequest{Config: config}, &resp)

	return resp
}

func stateModel(t *testing.T, resp datasource.ReadResponse) CertManagerCertificateDataSourceModel {
	t.Helper()
	if resp.Diagnostics.HasError() {
		t.Fatalf("a successful read must not error, got %v", resp.Diagnostics.Errors())
	}
	var data CertManagerCertificateDataSourceModel
	if diags := resp.State.Get(context.Background(), &data); diags.HasError() {
		t.Fatalf("state does not match the model: %v", diags.Errors())
	}
	return data
}

func bodyRoute(t *testing.T, certificatePem string, chain any) fakeCertificateRoute {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"certificate": certificatePem, "certificateChain": chain, "serialNumber": "0a1b2c"})
	if err != nil {
		t.Fatal(err)
	}
	return fakeCertificateRoute{http.StatusOK, string(raw)}
}

func selfSignedPem(t *testing.T, withBasicConstraints, isCA bool) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "pem.example.com"},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(time.Hour),
		BasicConstraintsValid: withBasicConstraints,
		IsCA:                  isCA,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

// Shaped like the Infisical response for an imported leaf: camelCase usages, and no basicConstraints
// because the certificate has no basic constraints extension.
const importedCertificateDetails = `{"certificate":{
	"id":"11111111-1111-1111-1111-111111111111",
	"projectId":"proj-1",
	"orderId":"22222222-2222-2222-2222-222222222222",
	"status":"active",
	"source":"imported",
	"friendlyName":"Public edge cert",
	"commonName":"edge.example.com",
	"altNames":"edge.example.com, www.example.com",
	"serialNumber":"0a1b2c",
	"notBefore":"2026-01-01T00:00:00.000Z",
	"notAfter":"2027-01-01T00:00:00.000Z",
	"revokedAt":null,
	"keyAlgorithm":"RSA_2048",
	"signatureAlgorithm":"RSA-SHA256",
	"keyUsages":["digitalSignature","keyEncipherment"],
	"extendedKeyUsages":["serverAuth","clientAuth","smartCardLogon","anyExtendedKeyUsage"],
	"subjectOrganization":"Example Inc",
	"subjectCountry":"US",
	"caId":null,
	"profileId":null,
	"applicationId":null,
	"renewedByCertificateId":null,
	"renewedFromCertificateId":null,
	"latestRenewalCertificateId":null,
	"fingerprintSha256":"AB:CD",
	"hasPrivateKey":true,
	"createdAt":"2026-01-01T00:00:00.000Z",
	"updatedAt":"2026-01-01T00:00:00.000Z"
}}`

func TestCertManagerCertificateDataSourceReadMapsImportedCertificate(t *testing.T) {
	leafPem := selfSignedPem(t, false, false)
	client, paths := certificateClient(t,
		fakeCertificateRoute{http.StatusOK, importedCertificateDetails},
		bodyRoute(t, leafPem, nil),
	)

	data := stateModel(t, readCertificate(t, client))

	checks := map[string][2]string{
		"status":        {"active", data.Status.ValueString()},
		"source":        {"imported", data.Source.ValueString()},
		"friendly_name": {"Public edge cert", data.FriendlyName.ValueString()},
		"common_name":   {"edge.example.com", data.CommonName.ValueString()},
		"serial_number": {"0a1b2c", data.SerialNumber.ValueString()},
		"not_before":    {"2026-01-01T00:00:00.000Z", data.NotBefore.ValueString()},
		"not_after":     {"2027-01-01T00:00:00.000Z", data.NotAfter.ValueString()},
		"order_id":      {"22222222-2222-2222-2222-222222222222", data.OrderId.ValueString()},
		"key_algorithm": {"RSA_2048", data.KeyAlgorithm.ValueString()},
		"signature_alg": {"RSA-SHA256", data.SignatureAlgorithm.ValueString()},
		"organization":  {"Example Inc", data.Organization.ValueString()},
		"fingerprint":   {"AB:CD", data.FingerprintSha256.ValueString()},
		"certificate":   {leafPem, data.Certificate.ValueString()},
	}
	for name, c := range checks {
		if c[0] != c[1] {
			t.Errorf("%s: expected %q, got %q", name, c[0], c[1])
		}
	}

	for name, isNull := range map[string]bool{
		"renewed_by_certificate_id":     data.RenewedByCertificateId.IsNull(),
		"latest_renewal_certificate_id": data.LatestRenewalCertificateId.IsNull(),
		"certificate_chain":             data.CertificateChain.IsNull(),
		"revoked_at":                    data.RevokedAt.IsNull(),
		"ca_id":                         data.CaId.IsNull(),
		"profile_id":                    data.ProfileId.IsNull(),
		"application_id":                data.ApplicationId.IsNull(),
		"ou":                            data.OU.IsNull(),
		"domain_components":             data.DomainComponents.IsNull(),
	} {
		if !isNull {
			t.Errorf("%s must be null when the API returns null or nothing", name)
		}
	}

	ctx := context.Background()
	var altNames, keyUsages, extendedKeyUsages []string
	data.AltNames.ElementsAs(ctx, &altNames, false)
	data.KeyUsages.ElementsAs(ctx, &keyUsages, false)
	data.ExtendedKeyUsages.ElementsAs(ctx, &extendedKeyUsages, false)
	if !slices.Equal(altNames, []string{"edge.example.com", "www.example.com"}) {
		t.Errorf("unexpected alt_names %v", altNames)
	}
	if !slices.Equal(keyUsages, []string{"digital_signature", "key_encipherment"}) {
		t.Errorf("key_usages must use the resource's snake_case values, got %v", keyUsages)
	}
	if !slices.Equal(extendedKeyUsages, []string{"server_auth", "client_auth", "smart_card_logon", "any_purpose"}) {
		t.Errorf("extended_key_usages must use the resource's snake_case values, got %v", extendedKeyUsages)
	}

	if data.IsCA.IsNull() || data.IsCA.ValueBool() {
		t.Errorf("is_ca must come from the PEM when Infisical returns no basicConstraints, got %v", data.IsCA)
	}
	if len(data.Metadata.Elements()) != 0 {
		t.Errorf("metadata must be empty when the API returns none, got %v", data.Metadata)
	}

	if !slices.Equal(*paths, []string{testCertificatePath, testCertificatePath + "/certificate"}) {
		t.Errorf("Read must call only the details and body routes, never the private key routes, called %v", *paths)
	}
}

func TestCertManagerCertificateDataSourceReadExposesRenewals(t *testing.T) {
	details := strings.NewReplacer(
		`"renewedByCertificateId":null`, `"renewedByCertificateId":"33333333-3333-3333-3333-333333333333"`,
		`"renewedFromCertificateId":null`, `"renewedFromCertificateId":"55555555-5555-5555-5555-555555555555"`,
		`"latestRenewalCertificateId":null`, `"latestRenewalCertificateId":"44444444-4444-4444-4444-444444444444"`,
	).Replace(importedCertificateDetails)
	client, _ := certificateClient(t, fakeCertificateRoute{http.StatusOK, details}, bodyRoute(t, "PEM", "CHAIN"))

	data := stateModel(t, readCertificate(t, client))

	checks := map[string][2]string{
		"order_id":                      {"22222222-2222-2222-2222-222222222222", data.OrderId.ValueString()},
		"renewed_by_certificate_id":     {"33333333-3333-3333-3333-333333333333", data.RenewedByCertificateId.ValueString()},
		"renewed_from_certificate_id":   {"55555555-5555-5555-5555-555555555555", data.RenewedFromCertificateId.ValueString()},
		"latest_renewal_certificate_id": {"44444444-4444-4444-4444-444444444444", data.LatestRenewalCertificateId.ValueString()},
		"status":                        {"active", data.Status.ValueString()},
		"certificate_chain":             {"CHAIN", data.CertificateChain.ValueString()},
	}
	for name, c := range checks {
		if c[0] != c[1] {
			t.Errorf("%s: expected %q, got %q", name, c[0], c[1])
		}
	}
}

func TestCertManagerCertificateDataSourceReadReturnsRevokedIssuedCertificate(t *testing.T) {
	client, _ := certificateClient(t,
		fakeCertificateRoute{http.StatusOK, `{"certificate":{"id":"11111111-1111-1111-1111-111111111111","projectId":"proj-1","status":"revoked","commonName":"old.example.com","serialNumber":"01","notBefore":"2025-01-01T00:00:00.000Z","notAfter":"2025-06-01T00:00:00.000Z","revokedAt":"2025-03-01T00:00:00.000Z","altNames":"","keyUsages":[],"basicConstraints":{"isCA":false},"createdAt":"","updatedAt":""}}`},
		bodyRoute(t, "PEM", "CHAIN"),
	)

	data := stateModel(t, readCertificate(t, client))

	if data.Status.ValueString() != "revoked" || data.RevokedAt.ValueString() != "2025-03-01T00:00:00.000Z" {
		t.Errorf("unexpected status %q revoked_at %q", data.Status.ValueString(), data.RevokedAt.ValueString())
	}
	if data.Source.ValueString() != "issued" {
		t.Errorf("a null source must read as issued, like Infisical does, got %q", data.Source.ValueString())
	}
	if !data.AltNames.IsNull() || !data.KeyUsages.IsNull() {
		t.Errorf("empty alt names and key usages must be null, like the resource, got %v and %v", data.AltNames, data.KeyUsages)
	}
	if data.IsCA.IsNull() || data.IsCA.ValueBool() {
		t.Errorf("is_ca must come from basicConstraints, got %v", data.IsCA)
	}
}

func TestCertManagerCertificateDataSourceReadMapsLinkedIdsAndMetadata(t *testing.T) {
	details := strings.NewReplacer(
		`"source":"imported",`, ``,
		`"caId":null`, `"caId":"66666666-6666-6666-6666-666666666666"`,
		`"profileId":null`, `"profileId":"77777777-7777-7777-7777-777777777777"`,
		`"applicationId":null`, `"applicationId":"88888888-8888-8888-8888-888888888888"`,
		`"fingerprintSha256":"AB:CD",`, `"fingerprintSha256":"AB:CD","fingerprints":{"sha256":"12:34","sha1":"EF"},"basicConstraints":{"isCA":true},"subjectDomainComponents":"example, com","metadata":[{"key":"team","value":"edge"},{"key":"owner","value":"platform"}],`,
	).Replace(importedCertificateDetails)
	client, _ := certificateClient(t, fakeCertificateRoute{http.StatusOK, details}, bodyRoute(t, "PEM", nil))

	data := stateModel(t, readCertificate(t, client))

	checks := map[string][2]string{
		"source":             {"issued", data.Source.ValueString()},
		"ca_id":              {"66666666-6666-6666-6666-666666666666", data.CaId.ValueString()},
		"profile_id":         {"77777777-7777-7777-7777-777777777777", data.ProfileId.ValueString()},
		"application_id":     {"88888888-8888-8888-8888-888888888888", data.ApplicationId.ValueString()},
		"fingerprint_sha256": {"12:34", data.FingerprintSha256.ValueString()},
	}
	for name, c := range checks {
		if c[0] != c[1] {
			t.Errorf("%s: expected %q, got %q", name, c[0], c[1])
		}
	}
	if !data.IsCA.ValueBool() {
		t.Errorf("is_ca must come from basicConstraints, got %v", data.IsCA)
	}

	ctx := context.Background()
	var domainComponents []string
	data.DomainComponents.ElementsAs(ctx, &domainComponents, false)
	if !slices.Equal(domainComponents, []string{"example", "com"}) {
		t.Errorf("unexpected domain_components %v", domainComponents)
	}
	var metadata []struct {
		Key   string `tfsdk:"key"`
		Value string `tfsdk:"value"`
	}
	data.Metadata.ElementsAs(ctx, &metadata, false)
	got := map[string]string{}
	for _, m := range metadata {
		got[m.Key] = m.Value
	}
	if len(got) != 2 || got["team"] != "edge" || got["owner"] != "platform" {
		t.Errorf("unexpected metadata %v", got)
	}
}

// Infisical added the parsed subject columns later; older certificates only carry the subject object.
func TestCertManagerCertificateDataSourceReadFallsBackToSubjectObject(t *testing.T) {
	client, _ := certificateClient(t,
		fakeCertificateRoute{http.StatusOK, `{"certificate":{"id":"11111111-1111-1111-1111-111111111111","projectId":"proj-1","status":"active","commonName":"legacy.example.com","serialNumber":"01","notBefore":"","notAfter":"","isCA":null,"subject":{"commonName":"legacy.example.com","organization":"Legacy Org","organizationalUnit":"Ops","country":"DE","state":"Berlin","locality":"Mitte","domainComponents":["legacy","example"]},"createdAt":"","updatedAt":""}}`},
		bodyRoute(t, selfSignedPem(t, true, true), nil),
	)

	data := stateModel(t, readCertificate(t, client))

	got := []string{data.Organization.ValueString(), data.OU.ValueString(), data.Country.ValueString(), data.Province.ValueString(), data.Locality.ValueString()}
	if !slices.Equal(got, []string{"Legacy Org", "Ops", "DE", "Berlin", "Mitte"}) {
		t.Errorf("subject fields must fall back to the subject object, got %v", got)
	}
	var domainComponents []string
	data.DomainComponents.ElementsAs(context.Background(), &domainComponents, false)
	if !slices.Equal(domainComponents, []string{"legacy", "example"}) {
		t.Errorf("domain_components must fall back to the subject object, got %v", domainComponents)
	}
	if !data.IsCA.ValueBool() {
		t.Errorf("is_ca must come from the PEM, got %v", data.IsCA)
	}
}

func TestCertManagerCertificateDataSourceReadErrors(t *testing.T) {
	okBody := bodyRoute(t, "PEM", nil)

	cases := map[string]struct {
		details fakeCertificateRoute
		body    fakeCertificateRoute
		summary string
	}{
		"not found": {
			details: fakeCertificateRoute{http.StatusNotFound, `{"statusCode":404,"message":"Certificate not found"}`},
			body:    okBody,
			summary: "Certificate not found",
		},
		"forbidden": {
			details: fakeCertificateRoute{http.StatusForbidden, `{"statusCode":403,"message":"You are not allowed to read on Certificates"}`},
			body:    okBody,
			summary: "Permission denied reading certificate",
		},
		"body not found": {
			details: fakeCertificateRoute{http.StatusOK, importedCertificateDetails},
			body:    fakeCertificateRoute{http.StatusNotFound, `{"statusCode":404,"message":"Certificate body not found"}`},
			summary: "Certificate body not found",
		},
		"body fails": {
			details: fakeCertificateRoute{http.StatusOK, importedCertificateDetails},
			body:    fakeCertificateRoute{http.StatusInternalServerError, `{"statusCode":500,"message":"boom"}`},
			summary: "Error reading certificate",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			client, _ := certificateClient(t, tc.details, tc.body)
			resp := readCertificate(t, client)

			if !resp.Diagnostics.HasError() {
				t.Fatal("expected an error")
			}
			if got := resp.Diagnostics.Errors()[0].Summary(); got != tc.summary {
				t.Errorf("expected summary %q, got %q", tc.summary, got)
			}
			if !resp.State.Raw.IsNull() {
				t.Errorf("state must be left unset on error, got %v", resp.State.Raw)
			}
		})
	}
}

func TestCertManagerCertificateDataSourceReadRequiresMachineIdentity(t *testing.T) {
	client, paths := certificateClient(t, fakeCertificateRoute{http.StatusOK, importedCertificateDetails}, bodyRoute(t, "PEM", nil))
	client.Config.IsMachineIdentityAuth = false

	resp := readCertificate(t, client)

	if !resp.Diagnostics.HasError() {
		t.Fatal("expected an error for non machine identity auth")
	}
	if len(*paths) != 0 {
		t.Errorf("Read must not call the API without machine identity auth, called %v", *paths)
	}
}

func TestIsCAFromPem(t *testing.T) {
	unparsable := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("not der")}))
	cases := map[string]struct {
		pem      string
		expected bool
	}{
		"no basic constraints": {selfSignedPem(t, false, false), false},
		"ca":                   {selfSignedPem(t, true, true), true},
		"not a pem":            {"garbage", false},
		"unparsable":           {unparsable, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := isCAFromPem(tc.pem)
			if got.IsNull() || got.ValueBool() != tc.expected {
				t.Errorf("expected %v, got %v", tc.expected, got)
			}
		})
	}
}
