package datasource

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"strings"

	infisical "terraform-provider-infisical/internal/client"
	infisicalerrors "terraform-provider-infisical/internal/errors"
	pkgcertificate "terraform-provider-infisical/internal/pkg/certificate"
	pkg "terraform-provider-infisical/internal/pkg/terraform"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &CertManagerCertificateDataSource{}

const certificateSourceIssued = "issued"

func NewCertManagerCertificateDataSource() datasource.DataSource {
	return &CertManagerCertificateDataSource{}
}

type CertManagerCertificateDataSource struct {
	client *infisical.Client
}

type CertManagerCertificateDataSourceModel struct {
	Id                         types.String `tfsdk:"id"`
	OrderId                    types.String `tfsdk:"order_id"`
	RenewedFromCertificateId   types.String `tfsdk:"renewed_from_certificate_id"`
	RenewedByCertificateId     types.String `tfsdk:"renewed_by_certificate_id"`
	LatestRenewalCertificateId types.String `tfsdk:"latest_renewal_certificate_id"`
	FriendlyName               types.String `tfsdk:"friendly_name"`
	Status                     types.String `tfsdk:"status"`
	Source                     types.String `tfsdk:"source"`
	CommonName                 types.String `tfsdk:"common_name"`
	AltNames                   types.List   `tfsdk:"alt_names"`
	Organization               types.String `tfsdk:"organization"`
	OU                         types.String `tfsdk:"ou"`
	Country                    types.String `tfsdk:"country"`
	Province                   types.String `tfsdk:"province"`
	Locality                   types.String `tfsdk:"locality"`
	DomainComponents           types.List   `tfsdk:"domain_components"`
	SerialNumber               types.String `tfsdk:"serial_number"`
	NotBefore                  types.String `tfsdk:"not_before"`
	NotAfter                   types.String `tfsdk:"not_after"`
	RevokedAt                  types.String `tfsdk:"revoked_at"`
	KeyAlgorithm               types.String `tfsdk:"key_algorithm"`
	SignatureAlgorithm         types.String `tfsdk:"signature_algorithm"`
	KeyUsages                  types.List   `tfsdk:"key_usages"`
	ExtendedKeyUsages          types.List   `tfsdk:"extended_key_usages"`
	IsCA                       types.Bool   `tfsdk:"is_ca"`
	FingerprintSha256          types.String `tfsdk:"fingerprint_sha256"`
	CaId                       types.String `tfsdk:"ca_id"`
	ProfileId                  types.String `tfsdk:"profile_id"`
	ApplicationId              types.String `tfsdk:"application_id"`
	Certificate                types.String `tfsdk:"certificate"`
	CertificateChain           types.String `tfsdk:"certificate_chain"`
	Metadata                   types.Set    `tfsdk:"metadata"`
}

func (d *CertManagerCertificateDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cert_manager_certificate"
}

func computedString(description string) schema.StringAttribute {
	return schema.StringAttribute{Description: description, Computed: true}
}

func computedStringList(description string) schema.ListAttribute {
	return schema.ListAttribute{Description: description, Computed: true, ElementType: types.StringType}
}

func (d *CertManagerCertificateDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Read an existing certificate in Certificate Manager by its ID, including certificates that were imported, issued or discovered. Returns the certificate and its chain in PEM format, never the private key.\n\n" +
			"The data source always reads the certificate with the ID you give it. Renewing a certificate creates a new certificate with a new ID, so check `renewed_by_certificate_id` and point `id` at `latest_renewal_certificate_id` when it is set. Revoked and expired certificates are returned too, so check `status` and `not_after` if your configuration needs an active certificate.\n\n" +
			"Only Machine Identity authentication is supported. The identity needs the Certificate Manager admin role or a role in the certificate's application. Requires Infisical v0.154.3 or later.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the certificate. Copy the **Certificate ID** from the certificate's page in Certificate Manager.",
				Required:    true,
				Validators:  []validator.String{pkg.UuidValidator},
			},
			"order_id":                      computedString("The ID of the certificate's order. The certificate and all of its renewals share it."),
			"renewed_from_certificate_id":   computedString("The ID of the certificate that this certificate renewed. Null if it is not a renewal."),
			"renewed_by_certificate_id":     computedString("The ID of the certificate that renewed this certificate. Null if it has not been renewed."),
			"latest_renewal_certificate_id": computedString("The ID of the newest renewal of this certificate that is still usable: active, not expired and readable by the identity. Null if there is none, even if the certificate was renewed. Requires Infisical v0.165.1 or later."),
			"friendly_name":                 computedString("The friendly name of the certificate."),
			"status":                        computedString("The status of the certificate in Infisical: `active` or `revoked`. A renewed or expired certificate stays `active`, so check `renewed_by_certificate_id` and `not_after`."),
			"source":                        computedString("How the certificate got into Infisical: `issued`, `imported` or `discovered`. Requires Infisical v0.158.3 or later; older versions do not report a source, so every certificate reads as `issued`."),
			"common_name":                   computedString("The common name (CN) of the certificate."),
			"alt_names":                     computedStringList("The subject alternative names (SANs) of the certificate. Null if it has none."),
			"organization":                  computedString("The organization (O) of the certificate subject."),
			"ou":                            computedString("The organizational unit (OU) of the certificate subject."),
			"country":                       computedString("The country (C) of the certificate subject."),
			"province":                      computedString("The state or province (ST) of the certificate subject."),
			"locality":                      computedString("The locality (L) of the certificate subject."),
			"domain_components":             computedStringList("The domain components (DC) of the certificate subject. Null if it has none."),
			"serial_number":                 computedString("The serial number of the certificate, in hexadecimal."),
			"not_before":                    computedString("The start of the certificate's validity period, in RFC 3339 format."),
			"not_after":                     computedString("The end of the certificate's validity period, in RFC 3339 format."),
			"revoked_at":                    computedString("When the certificate was revoked, in RFC 3339 format. Null if the certificate is not revoked."),
			"key_algorithm":                 computedString("The key algorithm of the certificate, such as `RSA_2048` or `EC_prime256v1`."),
			"signature_algorithm":           computedString("The signature algorithm of the certificate, such as `RSA-SHA256`."),
			"key_usages":                    computedStringList("The key usages of the certificate, such as `digital_signature` or `key_encipherment`. Null if it has none."),
			"extended_key_usages":           computedStringList("The extended key usages of the certificate, such as `server_auth` or `client_auth`. Null if it has none."),
			"is_ca": schema.BoolAttribute{
				Description: "Whether the certificate's basic constraints extension marks it as a CA certificate.",
				Computed:    true,
			},
			"fingerprint_sha256": computedString("The SHA-256 fingerprint of the certificate, in uppercase hexadecimal pairs separated by colons."),
			"ca_id":              computedString("The ID of the Infisical certificate authority that the certificate is linked to. This is usually the CA that issued it, but an imported certificate can also have one. Null if the certificate has no CA in Infisical."),
			"profile_id":         computedString("The ID of the certificate profile that the certificate is linked to. This is usually the profile that issued it, but an imported certificate can also be attached to a profile. Null if it has no profile."),
			"application_id":     computedString("The ID of the Certificate Manager application that the certificate belongs to. Null if it belongs to none."),
			"certificate":        computedString("The certificate in PEM format."),
			"certificate_chain":  computedString("The certificate chain in PEM format. Null if Infisical has no chain for the certificate."),
			"metadata": schema.SetNestedAttribute{
				Description: "Key-value pairs attached to the certificate, such as an owner or a cost center. Requires Infisical v0.158.7 or later.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key":   computedString("The metadata key."),
						"value": computedString("The metadata value."),
					},
				},
			},
		},
	}
}

func (d *CertManagerCertificateDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*infisical.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *infisical.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *CertManagerCertificateDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if !d.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to read certificate",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	var data CertManagerCertificateDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := infisical.GetCertificateRequest{CertificateId: data.Id.ValueString()}

	certResponse, err := d.client.GetCertificate(request)
	if err != nil {
		addCertificateReadError(&resp.Diagnostics, data.Id.ValueString(), err)
		return
	}

	bodyResponse, err := d.client.GetCertificateBody(request)
	if err != nil {
		if errors.Is(err, infisical.ErrNotFound) {
			resp.Diagnostics.AddError("Certificate body not found", fmt.Sprintf("Infisical has no PEM stored for certificate %s.", data.Id.ValueString()))
			return
		}
		addCertificateReadError(&resp.Diagnostics, data.Id.ValueString(), err)
		return
	}

	resp.Diagnostics.Append(mapCertificateToModel(ctx, certResponse.Certificate, bodyResponse, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func addCertificateReadError(diags *diag.Diagnostics, id string, err error) {
	if errors.Is(err, infisical.ErrNotFound) {
		diags.AddError("Certificate not found", fmt.Sprintf("No certificate with ID %s exists, or it was deleted.", id))
		return
	}
	var apiErr *infisicalerrors.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusForbidden {
		diags.AddError("Permission denied reading certificate", fmt.Sprintf("The machine identity cannot read certificate %s. Give it the Certificate Manager admin role or a role in the certificate's application. %s", id, err.Error()))
		return
	}
	diags.AddError("Error reading certificate", "Couldn't read certificate, unexpected error: "+err.Error())
}

func mapCertificateToModel(ctx context.Context, cert infisical.Certificate, body infisical.GetCertificateBodyResponse, data *CertManagerCertificateDataSourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	data.Id = types.StringValue(cert.Id)
	data.OrderId = stringOrNull(cert.OrderId)
	data.RenewedFromCertificateId = stringOrNull(cert.RenewedFromCertificateId)
	data.RenewedByCertificateId = stringOrNull(cert.RenewedByCertificateId)
	data.LatestRenewalCertificateId = types.StringNull()
	if cert.LatestRenewalCertificateId != nil {
		data.LatestRenewalCertificateId = stringOrNull(*cert.LatestRenewalCertificateId)
	}
	data.FriendlyName = stringOrNull(cert.FriendlyName)
	data.Status = types.StringValue(cert.Status)
	// Core stores no source on certificates it issues and reads a null source as issued.
	if cert.Source == "" {
		data.Source = types.StringValue(certificateSourceIssued)
	} else {
		data.Source = types.StringValue(cert.Source)
	}
	data.CommonName = stringOrNull(cert.CommonName)
	// Certificates created before Infisical stored parsed subject columns only carry the subject object.
	subject := infisical.CertificateSubject{}
	if cert.Subject != nil {
		subject = *cert.Subject
	}
	data.Organization = stringOrNull(firstNonEmpty(cert.SubjectOrganization, subject.Organization))
	data.OU = stringOrNull(firstNonEmpty(cert.SubjectOrganizationalUnit, subject.OrganizationalUnit))
	data.Country = stringOrNull(firstNonEmpty(cert.SubjectCountry, subject.Country))
	data.Province = stringOrNull(firstNonEmpty(cert.SubjectState, subject.State))
	data.Locality = stringOrNull(firstNonEmpty(cert.SubjectLocality, subject.Locality))
	data.SerialNumber = types.StringValue(cert.SerialNumber)
	data.NotBefore = types.StringValue(cert.NotBefore)
	data.NotAfter = types.StringValue(cert.NotAfter)
	data.RevokedAt = stringOrNull(cert.RevokedAt)
	data.KeyAlgorithm = stringOrNull(cert.KeyAlgorithm)
	data.SignatureAlgorithm = stringOrNull(cert.SignatureAlgorithm)
	data.CaId = stringOrNull(cert.CaId)
	data.ProfileId = stringOrNull(cert.ProfileId)
	data.ApplicationId = stringOrNull(cert.ApplicationId)
	data.Certificate = types.StringValue(body.Certificate)
	data.CertificateChain = stringOrNull(body.CertificateChain)

	fingerprint := cert.FingerprintSha256
	if cert.Fingerprints != nil && cert.Fingerprints.Sha256 != "" {
		fingerprint = cert.Fingerprints.Sha256
	}
	data.FingerprintSha256 = stringOrNull(fingerprint)

	if cert.BasicConstraints != nil {
		data.IsCA = types.BoolValue(cert.BasicConstraints.IsCA)
	} else {
		data.IsCA = isCAFromPem(body.Certificate)
	}

	data.AltNames = pkgcertificate.ParseAltNames(ctx, cert.AltNames)
	data.Metadata = pkgcertificate.MetadataToSet(cert.Metadata)

	domainComponents := splitCommaList(cert.SubjectDomainComponents)
	if len(domainComponents) == 0 {
		domainComponents = subject.DomainComponents
	}

	var listDiags diag.Diagnostics
	data.DomainComponents, listDiags = stringListOrNull(ctx, domainComponents)
	diags.Append(listDiags...)
	data.KeyUsages, listDiags = stringListOrNull(ctx, mapStrings(cert.KeyUsages, pkgcertificate.NormalizeKeyUsage))
	diags.Append(listDiags...)
	data.ExtendedKeyUsages, listDiags = stringListOrNull(ctx, mapStrings(cert.ExtendedKeyUsages, pkgcertificate.NormalizeExtendedKeyUsage))
	diags.Append(listDiags...)

	return diags
}

// Infisical omits basicConstraints when the certificate has no basic constraints extension, so a PEM Go cannot parse is not a CA.
func isCAFromPem(certificatePem string) types.Bool {
	block, _ := pem.Decode([]byte(certificatePem))
	if block == nil {
		return types.BoolValue(false)
	}
	parsed, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return types.BoolValue(false)
	}
	return types.BoolValue(parsed.BasicConstraintsValid && parsed.IsCA)
}

func stringOrNull(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func mapStrings(values []string, fn func(string) string) []string {
	mapped := make([]string, len(values))
	for i, v := range values {
		mapped[i] = fn(v)
	}
	return mapped
}

// Null for an empty list matches how infisical_cert_manager_certificate reports alt_names and key usages.
func stringListOrNull(ctx context.Context, values []string) (types.List, diag.Diagnostics) {
	if len(values) == 0 {
		return types.ListNull(types.StringType), nil
	}
	return types.ListValueFrom(ctx, types.StringType, values)
}

func splitCommaList(value string) []string {
	var parts []string
	for _, part := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return parts
}
