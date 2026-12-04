package resource

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	infisical "terraform-provider-infisical/internal/client"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	infisicalerrors "terraform-provider-infisical/internal/errors"
)

var (
	certificateRevocationReasonTable = []struct{ name, api string }{
		{"unspecified", "UNSPECIFIED"},
		{"key_compromise", "KEY_COMPROMISE"},
		{"ca_compromise", "CA_COMPROMISE"},
		{"affiliation_changed", "AFFILIATION_CHANGED"},
		{"superseded", "SUPERSEDED"},
		{"cessation_of_operation", "CESSATION_OF_OPERATION"},
		{"certificate_hold", "CERTIFICATE_HOLD"},
		{"privilege_withdrawn", "PRIVILEGE_WITHDRAWN"},
		{"aa_compromise", "A_A_COMPROMISE"},
	}
	SUPPORTED_CERT_REVOCATION_REASONS, certificateRevocationReasons = buildCertificateRevocationReasons()
)

var nowFunc = time.Now

func buildCertificateRevocationReasons() ([]string, map[string]string) {
	names := make([]string, 0, len(certificateRevocationReasonTable))
	apiValues := make(map[string]string, len(certificateRevocationReasonTable))
	for _, reason := range certificateRevocationReasonTable {
		names = append(names, reason.name)
		apiValues[reason.name] = reason.api
	}
	return names, apiValues
}

const (
	certificateStatusActive      = "active"
	certificateStatusRevoked     = "revoked"
	certificateStatusRenewed     = "renewed"
	certificateStatusDeleted     = "deleted"
	certificateIssuedFromCSRKey  = "issued_from_csr"
	certificatePendingRenewalKey = "pending_renewal"
	certificateMissingKeyKey     = "private_key_missing"
	certificateKeyNotReusableKey = "csr_key_not_reusable"
	certificateCSRDriftKey       = "csr_key_drift"
	certificateCaTypeInternal    = "internal"

	certificateRenewalKeySourceCSR   = "csr"
	certificateRenewalKeySourceReuse = "reuse"
)

func (r *certManagerCertificateResource) followLatestRenewal(ctx context.Context, state *certManagerCertificateResourceModel, latestId string, diagnostics *diag.Diagnostics) (infisical.Certificate, bool) {
	latestResponse, err := r.client.GetCertificate(infisical.GetCertificateRequest{CertificateId: latestId})
	if err == infisical.ErrNotFound {
		tflog.Warn(ctx, "Latest renewal of the certificate is no longer available, keeping the current certificate", map[string]interface{}{
			"certificate_id": state.Id.ValueString(),
			"renewal_id":     latestId,
		})
		return infisical.Certificate{}, false
	}
	if err != nil {
		diagnostics.AddError("Error reading renewed certificate", fmt.Sprintf("Failed to read certificate %s, which renewed %s: %v", latestId, state.Id.ValueString(), err))
		return infisical.Certificate{}, false
	}

	tflog.Info(ctx, "Certificate was renewed outside Terraform, following the latest renewal", map[string]interface{}{
		"previous_certificate_id": state.Id.ValueString(),
		"certificate_id":          latestId,
	})

	if !r.populateCertificateMaterial(state, latestId, latestResponse.Certificate.HasPrivateKey, diagnostics) {
		return infisical.Certificate{}, false
	}
	state.Id = types.StringValue(latestId)

	return latestResponse.Certificate, true
}

func (r *certManagerCertificateResource) populateCertificateMaterial(state *certManagerCertificateResourceModel, certificateId string, hasPrivateKey *bool, diagnostics *diag.Diagnostics) bool {
	if hasPrivateKey == nil || *hasPrivateKey {
		bundle, err := r.client.GetCertificateBundle(infisical.GetCertificateRequest{CertificateId: certificateId})
		if err == nil {
			state.Certificate = types.StringValue(bundle.Certificate)
			state.CertificateChain = types.StringValue(bundle.CertificateChain)
			state.PrivateKey = types.StringValue(bundle.PrivateKey)
			return true
		}
		var apiErr *infisicalerrors.APIError
		forbidden := errors.As(err, &apiErr) && apiErr.StatusCode == 403
		if !forbidden && err != infisical.ErrNotFound {
			diagnostics.AddError("Error reading certificate", fmt.Sprintf("Failed to read the certificate bundle of %s: %v", certificateId, err))
			return false
		}
		if forbidden {
			diagnostics.AddWarning(
				"Private key of certificate not available",
				fmt.Sprintf("This identity is not allowed to read the private key of certificate %s, so private_key is empty.", certificateId),
			)
		}
	}

	body, err := r.client.GetCertificateBody(infisical.GetCertificateRequest{CertificateId: certificateId})
	if err != nil {
		diagnostics.AddError("Error reading certificate", fmt.Sprintf("Failed to read the certificate body of %s: %v", certificateId, err))
		return false
	}
	state.Certificate = types.StringValue(body.Certificate)
	state.CertificateChain = types.StringValue(body.CertificateChain)
	state.PrivateKey = types.StringValue("")
	return true
}

type privateStateReader interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

type pendingRenewal struct {
	RequestId string `json:"requestId"`
	CSR       string `json:"csr,omitempty"`
}

func readPendingRenewal(ctx context.Context, private privateStateReader) (pendingRenewal, bool) {
	value, _ := private.GetKey(ctx, certificatePendingRenewalKey)
	var pending pendingRenewal
	if len(value) == 0 || json.Unmarshal(value, &pending) != nil || pending.RequestId == "" {
		return pendingRenewal{}, false
	}
	return pending, true
}

func privateFlagSet(ctx context.Context, private privateStateReader, key string) bool {
	value, _ := private.GetKey(ctx, key)
	return string(value) == "true"
}

func (r *certManagerCertificateResource) resolvePendingRenewal(ctx context.Context, cert infisical.Certificate, pending pendingRenewal, resp *resource.ReadResponse) bool {
	if cert.RenewedByCertificateId == "" {
		status, err := r.client.GetCertificateRequestStatus(infisical.GetCertificateRequestStatusRequest{RequestId: pending.RequestId})
		if err != nil || (!strings.EqualFold(status.Status, "failed") && !strings.EqualFold(status.Status, "rejected")) {
			return false
		}
		message := "no reason given"
		if status.ErrorMessage != nil && *status.ErrorMessage != "" {
			message = *status.ErrorMessage
		}
		resp.Diagnostics.AddWarning(
			"Certificate renewal failed",
			fmt.Sprintf("The renewal of certificate %s requested on a previous apply failed: %s. The next plan requests a new renewal if one is still needed.", cert.Id, message),
		)
		if resp.Private != nil {
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, certificatePendingRenewalKey, nil)...)
		}
		return false
	}
	if resp.Private != nil {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, certificatePendingRenewalKey, nil)...)
	}
	return true
}

func certificateDeletedButRevocable(state certManagerCertificateResourceModel, cert infisical.Certificate) bool {
	return state.RevokeOnDestroy.ValueBool() && cert.Status != certificateStatusRevoked && cert.CaId != "" && !notAfterPassed(cert.NotAfter)
}

func notAfterPassed(notAfter string) bool {
	parsed, err := time.Parse(time.RFC3339, notAfter)
	return err == nil && !nowFunc().Before(parsed)
}

func csrMatchesCertificateKey(csrPEM, certificatePEM string) bool {
	csrBlock, _ := pem.Decode([]byte(normalizeCSR(csrPEM)))
	certBlock, _ := pem.Decode([]byte(strings.TrimSpace(certificatePEM)))
	if csrBlock == nil || certBlock == nil {
		return true
	}
	csr, err := x509.ParseCertificateRequest(csrBlock.Bytes)
	if err != nil {
		return true
	}
	certificate, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return true
	}
	// Compare the encoded keys rather than the parsed ones: crypto/x509 can't parse ML-DSA before Go 1.27 or SLH-DSA
	// at all, and an unparsed key would otherwise look like a match.
	return bytes.Equal(csr.RawSubjectPublicKeyInfo, certificate.RawSubjectPublicKeyInfo)
}

func certificateReplacementPlanned(plan, state certManagerCertificateResourceModel, issuedFromCSR bool) bool {
	for _, pair := range [][2]attr.Value{
		{plan.ProfileId, state.ProfileId},
		{plan.ApplicationId, state.ApplicationId},
		{plan.CommonName, state.CommonName},
		{plan.Organization, state.Organization},
		{plan.OU, state.OU},
		{plan.Country, state.Country},
		{plan.Province, state.Province},
		{plan.Locality, state.Locality},
		{plan.KeyAlgorithm, state.KeyAlgorithm},
		{plan.SignatureAlgorithm, state.SignatureAlgorithm},
		{plan.TTL, state.TTL},
		{plan.AltNames, state.AltNames},
		{plan.DomainComponents, state.DomainComponents},
		{plan.KeyUsages, state.KeyUsages},
		{plan.ExtendedKeyUsages, state.ExtendedKeyUsages},
	} {
		if !pair[0].Equal(pair[1]) {
			return true
		}
	}
	if plan.CSR.Equal(state.CSR) {
		return false
	}
	stateHasCSR := hasCSRValue(state.CSR) || issuedFromCSR
	if plan.CSR.IsUnknown() {
		return !stateHasCSR
	}
	return stateHasCSR != hasCSRValue(plan.CSR)
}

func certificateDestroySettingsChanged(plan, state certManagerCertificateResourceModel) bool {
	return !plan.RevokeOnDestroy.Equal(state.RevokeOnDestroy) ||
		!plan.RevocationReason.Equal(state.RevocationReason) ||
		!plan.DeleteOnDestroy.Equal(state.DeleteOnDestroy)
}

func applyInPlaceChanges(state *certManagerCertificateResourceModel, plan certManagerCertificateResourceModel) {
	state.CSR = plan.CSR
	state.TimeoutSeconds = plan.TimeoutSeconds
	state.ManualRenewOnApplyWithinDays = plan.ManualRenewOnApplyWithinDays
	state.RevokeOnDestroy = plan.RevokeOnDestroy
	state.RevocationReason = plan.RevocationReason
	state.DeleteOnDestroy = plan.DeleteOnDestroy
	if !plan.Metadata.IsUnknown() {
		state.Metadata = plan.Metadata
	}
}

func certificateMetadataChanged(plan, state certManagerCertificateResourceModel) bool {
	if plan.Metadata.IsNull() || plan.Metadata.IsUnknown() || plan.Metadata.Equal(state.Metadata) {
		return false
	}
	// Infisical refuses to update a deleted certificate, and the next plan replaces it anyway.
	return state.Status.ValueString() != certificateStatusDeleted
}

func certificateMetadataFromSet(ctx context.Context, set types.Set, diagnostics *diag.Diagnostics) []infisical.MetaEntry {
	if set.IsNull() {
		return []infisical.MetaEntry{}
	}
	var entries []MetaEntry
	diagnostics.Append(set.ElementsAs(ctx, &entries, false)...)
	metadata := make([]infisical.MetaEntry, 0, len(entries))
	for _, entry := range entries {
		metadata = append(metadata, infisical.MetaEntry{Key: entry.Key.ValueString(), Value: entry.Value.ValueString()})
	}
	return metadata
}

// Infisical does not stop a certificate from holding the same pair twice, and a set cannot hold duplicates.
func certificateMetadataToSet(metadata []infisical.MetaEntry) types.Set {
	elements := make([]attr.Value, 0, len(metadata))
	seen := make(map[infisical.MetaEntry]bool, len(metadata))
	for _, entry := range metadata {
		if seen[entry] {
			continue
		}
		seen[entry] = true
		elements = append(elements, types.ObjectValueMust(certificateMetadataAttrTypes, map[string]attr.Value{
			"key":   types.StringValue(entry.Key),
			"value": types.StringValue(entry.Value),
		}))
	}
	return types.SetValueMust(certificateMetadataElementType, elements)
}

func certificateIssuanceFailed(diagnostics diag.Diagnostics) bool {
	for _, d := range diagnostics.Errors() {
		if d.Summary() == "Certificate issuance failed" {
			return true
		}
	}
	return false
}

func normalizeCSR(csr string) string {
	return strings.TrimSpace(strings.ReplaceAll(csr, "\r\n", "\n"))
}

func hasCSRValue(csr types.String) bool {
	return !csr.IsNull() && !csr.IsUnknown() && csr.ValueString() != ""
}

func certificateIssuanceModeChanged(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	if req.State.Raw.IsNull() {
		return
	}
	issuedFromCSR, diags := req.Private.GetKey(ctx, certificateIssuedFromCSRKey)
	resp.Diagnostics.Append(diags...)
	stateHasCSR := hasCSRValue(req.StateValue) || string(issuedFromCSR) == "true"
	if req.PlanValue.IsUnknown() {
		resp.RequiresReplace = !stateHasCSR
		return
	}
	resp.RequiresReplace = stateHasCSR != hasCSRValue(req.PlanValue)
}

func certificateCSRChanged(plan, state certManagerCertificateResourceModel) bool {
	if !hasCSRValue(state.CSR) {
		return hasCSRValue(plan.CSR) && !csrMatchesCertificateKey(plan.CSR.ValueString(), state.Certificate.ValueString())
	}
	if plan.CSR.IsUnknown() {
		return true
	}
	return hasCSRValue(plan.CSR) && normalizeCSR(plan.CSR.ValueString()) != normalizeCSR(state.CSR.ValueString())
}

func parseCertificateTTLDays(ttl string) (float64, bool) {
	ttl = strings.TrimSpace(ttl)
	if len(ttl) < 2 {
		return 0, false
	}
	var value float64
	if _, err := fmt.Sscanf(ttl[:len(ttl)-1], "%g", &value); err != nil || value <= 0 {
		return 0, false
	}
	switch ttl[len(ttl)-1] {
	case 's':
		return value / (24 * 60 * 60), true
	case 'm':
		return value / (24 * 60), true
	case 'h':
		return value / 24, true
	case 'd':
		return value, true
	case 'w':
		return value * 7, true
	case 'y':
		return value * 365, true
	}
	return 0, false
}

func certificateLifetimeDays(plan, state certManagerCertificateResourceModel) (float64, bool) {
	ttlChanged := !plan.TTL.IsUnknown() && !plan.TTL.Equal(state.TTL)
	if ttlChanged && !plan.TTL.IsNull() {
		if days, ok := parseCertificateTTLDays(plan.TTL.ValueString()); ok {
			return days, true
		}
	}
	notBefore, err := time.Parse(time.RFC3339, state.NotBefore.ValueString())
	if err != nil {
		return 0, false
	}
	notAfter, err := time.Parse(time.RFC3339, state.NotAfter.ValueString())
	if err != nil {
		return 0, false
	}
	return notAfter.Sub(notBefore).Hours() / 24, true
}

func certificateRenewalDue(plan, state certManagerCertificateResourceModel) bool {
	if plan.ManualRenewOnApplyWithinDays.IsNull() || plan.ManualRenewOnApplyWithinDays.IsUnknown() {
		return false
	}
	notAfter, err := time.Parse(time.RFC3339, state.NotAfter.ValueString())
	if err != nil {
		return false
	}
	renewAt := notAfter.Add(-time.Duration(plan.ManualRenewOnApplyWithinDays.ValueInt64()) * 24 * time.Hour)
	return !nowFunc().Before(renewAt)
}

func certificateExpired(state certManagerCertificateResourceModel) bool {
	notAfter, err := time.Parse(time.RFC3339, state.NotAfter.ValueString())
	return err == nil && !nowFunc().Before(notAfter)
}

func validateRenewalWindowOnCreate(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	var plan certManagerCertificateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() || plan.ManualRenewOnApplyWithinDays.IsNull() || plan.ManualRenewOnApplyWithinDays.IsUnknown() || plan.TTL.IsNull() || plan.TTL.IsUnknown() {
		return
	}
	lifetimeDays, ok := parseCertificateTTLDays(plan.TTL.ValueString())
	if ok && float64(plan.ManualRenewOnApplyWithinDays.ValueInt64()) >= lifetimeDays {
		resp.Diagnostics.AddAttributeError(
			path.Root("manual_renew_on_apply_within_days"),
			"Renewal window too large",
			fmt.Sprintf("manual_renew_on_apply_within_days (%d) must be smaller than the certificate lifetime (%.0f days), otherwise every apply renews the certificate again.", plan.ManualRenewOnApplyWithinDays.ValueInt64(), lifetimeDays),
		)
	}
}

func (r *certManagerCertificateResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.modifyPlan(ctx, req, req.Private, resp)
}

func (r *certManagerCertificateResource) modifyPlan(ctx context.Context, req resource.ModifyPlanRequest, private privateStateReader, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		var state certManagerCertificateResourceModel
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
		if state.Status.ValueString() == certificateStatusDeleted {
			resp.Diagnostics.AddWarning(
				"Certificate deleted outside Terraform",
				fmt.Sprintf("Certificate %s was deleted outside Terraform but is not revoked. Because revoke_on_destroy is set, destroying it revokes the deleted certificate. To skip the revoke, set revoke_on_destroy = false and apply before destroying.", state.Id.ValueString()),
			)
		}
		return
	}
	if req.State.Raw.IsNull() {
		validateRenewalWindowOnCreate(ctx, req, resp)
		return
	}

	var plan, state, config certManagerCertificateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if state.Status.ValueString() == certificateStatusDeleted {
		if certificateDestroySettingsChanged(plan, state) {
			resp.Diagnostics.AddWarning(
				"Certificate was deleted outside Terraform",
				fmt.Sprintf("Certificate %s was deleted outside Terraform. This apply only saves the new revoke_on_destroy, revocation_reason_on_destroy and delete_on_destroy values, and the next plan replaces the certificate using them.", state.Id.ValueString()),
			)
			return
		}
		resp.Diagnostics.AddWarning(
			"Certificate deleted outside Terraform",
			fmt.Sprintf("Certificate %s was deleted outside Terraform but is not revoked. Because revoke_on_destroy is set, Terraform replaces it and revokes the deleted certificate. To skip the revoke, set revoke_on_destroy = false and apply first.", state.Id.ValueString()),
		)
		plan.Status = types.StringUnknown()
		resp.RequiresReplace = append(resp.RequiresReplace, path.Root("status"))
		resp.Diagnostics.Append(resp.Plan.Set(ctx, plan)...)
		return
	}

	if config.CSR.IsNull() && hasCSRValue(state.CSR) {
		plan.CSR = types.StringNull()
		resp.RequiresReplace = append(resp.RequiresReplace, path.Root("csr"))
		resp.Diagnostics.Append(resp.Plan.Set(ctx, plan)...)
		return
	}

	if certificateReplacementPlanned(plan, state, privateFlagSet(ctx, private, certificateIssuedFromCSRKey)) {
		validateRenewalWindowOnCreate(ctx, req, resp)
		return
	}

	csrConfigChanged := certificateCSRChanged(plan, state)
	csrKeyDrifted := hasCSRValue(plan.CSR) && privateFlagSet(ctx, private, certificateCSRDriftKey)
	csrChanged := csrConfigChanged || csrKeyDrifted
	renewDays := plan.ManualRenewOnApplyWithinDays
	renewDaysSet := !renewDays.IsNull() && !renewDays.IsUnknown()
	if !csrChanged && !renewDaysSet {
		return
	}

	if renewDaysSet {
		if lifetimeDays, ok := certificateLifetimeDays(plan, state); ok && float64(renewDays.ValueInt64()) >= lifetimeDays {
			resp.Diagnostics.AddAttributeError(
				path.Root("manual_renew_on_apply_within_days"),
				"Renewal window too large",
				fmt.Sprintf("manual_renew_on_apply_within_days (%d) must be smaller than the certificate lifetime (%.0f days), otherwise every apply renews the certificate again.", renewDays.ValueInt64(), lifetimeDays),
			)
			return
		}
	}

	resumePending := false
	if pending, ok := readPendingRenewal(ctx, private); ok {
		switch {
		case csrChanged && pending.CSR != "" && !plan.CSR.IsUnknown() && normalizeCSR(pending.CSR) == normalizeCSR(plan.CSR.ValueString()):
			resumePending = true
			resp.Diagnostics.AddWarning(
				"Certificate renewal still pending",
				fmt.Sprintf("Certificate %s has a renewal with this CSR from a previous apply that is still pending (request %s). Applying resumes it instead of requesting a second one.", state.Id.ValueString(), pending.RequestId),
			)
		case csrConfigChanged:
			resp.Diagnostics.AddAttributeError(
				path.Root("csr"),
				"Certificate renewal still pending",
				fmt.Sprintf("Certificate %s has a renewal from a previous apply that is still pending (request %s) with a different CSR. Wait for it to finish before changing the CSR again.", state.Id.ValueString(), pending.RequestId),
			)
			return
		default:
			if certificateRenewalDue(plan, state) {
				resp.Diagnostics.AddWarning(
					"Certificate renewal still pending",
					fmt.Sprintf("Certificate %s has a renewal from a previous apply that is still pending (request %s), so no new renewal is planned. Terraform picks up the renewed certificate on a later refresh.", state.Id.ValueString(), pending.RequestId),
				)
			}
			return
		}
	}

	if !resumePending && (state.Status.ValueString() == certificateStatusRevoked || state.Status.ValueString() == certificateStatusRenewed || certificateExpired(state)) {
		if csrConfigChanged {
			resp.Diagnostics.AddWarning(
				"Certificate will be replaced",
				fmt.Sprintf("Certificate %s is revoked, expired, or already renewed by a certificate that is revoked, deleted or not readable by this identity, so it cannot be renewed with the new CSR. Terraform replaces it with a new certificate issued from the new CSR.", state.Id.ValueString()),
			)
			resp.RequiresReplace = append(resp.RequiresReplace, path.Root("csr"))
			return
		}
		if csrKeyDrifted {
			resp.Diagnostics.AddWarning(
				"Certificate can no longer be renewed",
				fmt.Sprintf("Certificate %s was renewed outside Terraform with a key that does not match csr, and it is now revoked, expired, or already renewed by a certificate that is revoked, deleted or not readable by this identity, so Terraform cannot renew it back to csr. Run terraform apply -replace on this resource to issue a new certificate from csr.", state.Id.ValueString()),
			)
			return
		}
		resp.Diagnostics.AddWarning(
			"Certificate can no longer be renewed",
			fmt.Sprintf("Certificate %s is revoked, expired, or already renewed by a certificate that is revoked, deleted or not readable by this identity, so manual_renew_on_apply_within_days has no effect on this resource. Create a new infisical_cert_manager_certificate resource to get a valid certificate.", state.Id.ValueString()),
		)
		return
	}

	if !csrChanged {
		if !certificateRenewalDue(plan, state) {
			return
		}
		if config.CSR.IsNull() && privateFlagSet(ctx, private, certificateKeyNotReusableKey) {
			resp.Diagnostics.AddAttributeError(
				path.Root("csr"),
				"Certificate cannot be renewed without its CSR",
				csrKeyNotReusableDetail(state.Id.ValueString()),
			)
			return
		}
		resp.Diagnostics.AddWarning(
			"Certificate will be renewed",
			fmt.Sprintf("Certificate %s expires at %s, which is within manual_renew_on_apply_within_days (%d days). It will be renewed in place on apply.", state.Id.ValueString(), state.NotAfter.ValueString(), renewDays.ValueInt64()),
		)
	}

	plan.Id = types.StringUnknown()
	plan.CertificateRequestId = types.StringUnknown()
	plan.Status = types.StringUnknown()
	plan.SerialNumber = types.StringUnknown()
	plan.NotBefore = types.StringUnknown()
	plan.NotAfter = types.StringUnknown()
	plan.Certificate = types.StringUnknown()
	plan.CertificateChain = types.StringUnknown()
	plan.PrivateKey = types.StringUnknown()
	if config.KeyAlgorithm.IsNull() {
		plan.KeyAlgorithm = types.StringUnknown()
	}
	if config.SignatureAlgorithm.IsNull() {
		plan.SignatureAlgorithm = types.StringUnknown()
	}

	if csrChanged {
		subjectStrings := map[*types.String]types.String{
			&plan.CommonName:   config.CommonName,
			&plan.Organization: config.Organization,
			&plan.OU:           config.OU,
			&plan.Country:      config.Country,
			&plan.Province:     config.Province,
			&plan.Locality:     config.Locality,
		}
		for planValue, configValue := range subjectStrings {
			if configValue.IsNull() {
				*planValue = types.StringUnknown()
			}
		}
		subjectLists := map[*types.List]types.List{
			&plan.AltNames:          config.AltNames,
			&plan.DomainComponents:  config.DomainComponents,
			&plan.KeyUsages:         config.KeyUsages,
			&plan.ExtendedKeyUsages: config.ExtendedKeyUsages,
		}
		for planValue, configValue := range subjectLists {
			if configValue.IsNull() {
				*planValue = types.ListUnknown(types.StringType)
			}
		}
	}

	resp.Diagnostics.Append(resp.Plan.Set(ctx, plan)...)
}
func (r *certManagerCertificateResource) keepCertificateWhileRenewalPending(ctx context.Context, plan, state certManagerCertificateResourceModel, pending pendingRenewal, pollDiagnostics diag.Diagnostics, resp *resource.UpdateResponse) {
	priorCSR := state.CSR
	applyInPlaceChanges(&state, plan)
	state.CSR = priorCSR
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	if resp.Private != nil {
		value, _ := json.Marshal(pending)
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, certificatePendingRenewalKey, value)...)
	}
	requestId := pending.RequestId
	reason := "it did not finish in time"
	if errs := pollDiagnostics.Errors(); len(errs) > 0 {
		reason = errs[0].Detail()
	}
	detail := fmt.Sprintf("The renewal of certificate %s was requested (request %s), but %s. The current certificate stays in state, no second renewal is requested, and Terraform picks up the renewed certificate on a later refresh.", state.Id.ValueString(), requestId, reason)
	if pending.CSR != "" {
		resp.Diagnostics.AddError("Certificate renewal still pending", detail+" The new CSR is applied once the renewal is issued; run apply again to resume it.")
		return
	}
	resp.Diagnostics.AddWarning("Certificate renewal still pending", detail)
}

func csrKeyNotReusableDetail(certificateId string) string {
	return fmt.Sprintf("Certificate %s was issued from a CSR by a CA that cannot reuse its key, so renewing it without csr would generate a new private key in Infisical that no longer matches yours. Set csr to the CSR of your key to renew it.", certificateId)
}

func (r *certManagerCertificateResource) certificateHasInternalCa(certificateId string) (bool, error) {
	certResponse, err := r.client.GetCertificate(infisical.GetCertificateRequest{CertificateId: certificateId})
	if err != nil {
		return false, err
	}
	return certResponse.Certificate.CaType != nil && *certResponse.Certificate.CaType == certificateCaTypeInternal, nil
}

func (r *certManagerCertificateResource) renewCertificate(ctx context.Context, plan, state certManagerCertificateResourceModel, issuedFromCSR, drifted bool, pending pendingRenewal, resuming bool, resp *resource.UpdateResponse) {
	if !r.client.Config.IsMachineIdentityAuth {
		resp.Diagnostics.AddError(
			"Unable to renew certificate",
			"Only Machine Identity authentication is supported for this operation",
		)
		return
	}

	isCSRCertificate := hasCSRValue(plan.CSR)
	renewRequest := infisical.RenewCertificateRequest{CertificateId: state.Id.ValueString()}
	csrChanged := isCSRCertificate && (certificateCSRChanged(plan, state) || drifted)
	internalCa := false
	if (isCSRCertificate || issuedFromCSR) && !csrChanged {
		var err error
		if internalCa, err = r.certificateHasInternalCa(state.Id.ValueString()); err != nil {
			resp.Diagnostics.AddError("Error renewing certificate", fmt.Sprintf("Failed to read certificate %s before renewing it: %v", state.Id.ValueString(), err))
			return
		}
	}
	if issuedFromCSR && !isCSRCertificate && !internalCa {
		resp.Diagnostics.AddAttributeError(path.Root("csr"), "Certificate cannot be renewed without its CSR", csrKeyNotReusableDetail(state.Id.ValueString()))
		return
	}
	if internalCa {
		renewRequest.RenewalKeySource = certificateRenewalKeySourceReuse
	} else if isCSRCertificate {
		renewRequest.RenewalKeySource = certificateRenewalKeySourceCSR
		renewRequest.CSR = normalizeCSR(plan.CSR.ValueString())
	}

	var renewResponse infisical.RenewCertificateResponse
	if resuming {
		renewResponse.CertificateRequestId = pending.RequestId
	} else {
		var err error
		renewResponse, err = r.client.RenewCertificate(renewRequest)
		if err != nil {
			resp.Diagnostics.AddError("Error renewing certificate", err.Error())
			return
		}
		pending = pendingRenewal{RequestId: renewResponse.CertificateRequestId}
		if csrChanged {
			pending.CSR = plan.CSR.ValueString()
		}
	}

	plan.CertificateRequestId = types.StringValue(renewResponse.CertificateRequestId)

	if !resuming && renewResponse.CertificateId != "" && renewResponse.Certificate != "" {
		r.populatePlanFromImmediateResponse(ctx, &plan, infisical.CertificateResponse{
			CertificateId:    renewResponse.CertificateId,
			Certificate:      renewResponse.Certificate,
			CertificateChain: renewResponse.CertificateChain,
			SerialNumber:     renewResponse.SerialNumber,
			PrivateKey:       renewResponse.PrivateKey,
		})
	} else {
		timeoutSeconds := int64(3600)
		if !plan.TimeoutSeconds.IsNull() && !plan.TimeoutSeconds.IsUnknown() {
			timeoutSeconds = plan.TimeoutSeconds.ValueInt64()
		}
		var pollDiagnostics diag.Diagnostics
		r.pollCertificateRequest(ctx, &plan, renewResponse.CertificateRequestId, timeoutSeconds, &pollDiagnostics)
		if certificateIssuanceFailed(pollDiagnostics) {
			if resuming && resp.Private != nil {
				resp.Diagnostics.Append(resp.Private.SetKey(ctx, certificatePendingRenewalKey, nil)...)
			}
			resp.Diagnostics.Append(pollDiagnostics...)
			return
		}
		if pollDiagnostics.HasError() {
			r.keepCertificateWhileRenewalPending(ctx, plan, state, pending, pollDiagnostics, resp)
			return
		}
	}

	if resuming && resp.Private != nil {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, certificatePendingRenewalKey, nil)...)
	}
	if drifted && resp.Private != nil {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, certificateCSRDriftKey, nil)...)
	}

	var bundleErr error
	if !isCSRCertificate && !issuedFromCSR && plan.PrivateKey.ValueString() == "" {
		var bundle infisical.GetCertificateBundleResponse
		bundle, bundleErr = r.client.GetCertificateBundle(infisical.GetCertificateRequest{CertificateId: plan.Id.ValueString()})
		if bundleErr == nil {
			plan.PrivateKey = types.StringValue(bundle.PrivateKey)
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)

	var apiErr *infisicalerrors.APIError
	if bundleErr != nil && errors.As(bundleErr, &apiErr) && apiErr.StatusCode == 403 {
		resp.Diagnostics.AddWarning(
			"Private key of certificate not available",
			fmt.Sprintf("Certificate %s was renewed as %s, but this identity is not allowed to read its private key, so private_key is empty.", state.Id.ValueString(), plan.Id.ValueString()),
		)
	} else if bundleErr != nil {
		if resp.Private != nil {
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, certificateMissingKeyKey, []byte("true"))...)
		}
		resp.Diagnostics.AddError(
			"Error reading private key of renewed certificate",
			fmt.Sprintf("Certificate %s was renewed as %s, but its private key could not be read: %v. The next refresh tries again.", state.Id.ValueString(), plan.Id.ValueString(), bundleErr),
		)
	}
}
