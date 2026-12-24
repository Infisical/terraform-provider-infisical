package customtypes

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// SecretValueType is a string type whose values are considered semantically equal when Infisical
// stores them as the same secret value.
//
// TrimmedStringType does not fit here: the API keeps one trailing newline on a secret value, so
// "a" and "a\n" are two different secrets.
type SecretValueType struct {
	basetypes.StringType
}

var _ basetypes.StringTypable = SecretValueType{}

func (t SecretValueType) Equal(o attr.Type) bool {
	other, ok := o.(SecretValueType)
	if !ok {
		return false
	}
	return t.StringType.Equal(other.StringType)
}

func (t SecretValueType) String() string {
	return "customtypes.SecretValueType"
}

func (t SecretValueType) ValueFromString(_ context.Context, in basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return SecretValue{StringValue: in}, nil
}

func (t SecretValueType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.StringType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}

	stringValue, ok := attrValue.(basetypes.StringValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value type %T", attrValue)
	}

	stringValuable, diags := t.ValueFromString(ctx, stringValue)
	if diags.HasError() {
		return nil, fmt.Errorf("unexpected error converting StringValue to StringValuable: %v", diags)
	}

	return stringValuable, nil
}

func (t SecretValueType) ValueType(_ context.Context) attr.Value {
	return SecretValue{}
}

// SecretValue is the value type produced by SecretValueType.
type SecretValue struct {
	basetypes.StringValue
}

var (
	_ basetypes.StringValuable                   = SecretValue{}
	_ basetypes.StringValuableWithSemanticEquals = SecretValue{}
)

// NewSecretValue returns a known SecretValue for the given string.
func NewSecretValue(value string) SecretValue {
	return SecretValue{StringValue: basetypes.NewStringValue(value)}
}

// NewSecretValueNull returns a null SecretValue.
func NewSecretValueNull() SecretValue {
	return SecretValue{StringValue: basetypes.NewStringNull()}
}

func (v SecretValue) Type(_ context.Context) attr.Type {
	return SecretValueType{}
}

func (v SecretValue) Equal(o attr.Value) bool {
	other, ok := o.(SecretValue)
	if !ok {
		return false
	}
	return v.StringValue.Equal(other.StringValue)
}

// StringSemanticEquals treats two values as equal when the API stores both as the same value.
func (v SecretValue) StringSemanticEquals(_ context.Context, newValuable basetypes.StringValuable) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics

	newValue, ok := newValuable.(SecretValue)
	if !ok {
		diags.AddError(
			"Semantic Equality Check Error",
			fmt.Sprintf("expected value type %T but got %T", v, newValuable),
		)
		return false, diags
	}

	// Only compare when both sides are known; null/unknown are handled by the framework.
	if v.IsNull() || v.IsUnknown() || newValue.IsNull() || newValue.IsUnknown() {
		return false, diags
	}

	return normalizeSecretValue(v.ValueString()) == normalizeSecretValue(newValue.ValueString()), diags
}

// normalizeSecretValue mirrors the secretValue transform of the secret create and update routes in
// Infisical core: val.at(-1) === "\n" ? `${val.trim()}\n` : val.trim().
func normalizeSecretValue(value string) string {
	trimmed := strings.TrimFunc(value, isJavaScriptWhitespace)
	if strings.HasSuffix(value, "\n") {
		return trimmed + "\n"
	}
	return trimmed
}

// isJavaScriptWhitespace reports whether String.prototype.trim removes r. Unlike Go, JavaScript
// trims the byte order mark and keeps U+0085.
func isJavaScriptWhitespace(r rune) bool {
	return r == '\uFEFF' || (r != '\u0085' && unicode.IsSpace(r))
}
