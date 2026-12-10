package certificate

// The API returns key usages in camelCase, while the provider accepts and exposes them in snake_case.
var (
	keyUsageMap = map[string]string{
		"digitalSignature": "digital_signature",
		"keyEncipherment":  "key_encipherment",
		"nonRepudiation":   "non_repudiation",
		"dataEncipherment": "data_encipherment",
		"keyAgreement":     "key_agreement",
		"keyCertSign":      "key_cert_sign",
		"cRLSign":          "crl_sign",
		"encipherOnly":     "encipher_only",
		"decipherOnly":     "decipher_only",
	}
	extendedKeyUsageMap = map[string]string{
		"clientAuth":          "client_auth",
		"serverAuth":          "server_auth",
		"codeSigning":         "code_signing",
		"emailProtection":     "email_protection",
		"ocspSigning":         "ocsp_signing",
		"timeStamping":        "time_stamping",
		"smartCardLogon":      "smart_card_logon",
		"anyExtendedKeyUsage": "any_purpose",
	}
)

func NormalizeKeyUsage(usage string) string {
	if v, ok := keyUsageMap[usage]; ok {
		return v
	}
	return usage
}

func NormalizeExtendedKeyUsage(usage string) string {
	if v, ok := extendedKeyUsageMap[usage]; ok {
		return v
	}
	return usage
}
