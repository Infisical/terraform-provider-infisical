package validators

import (
	"context"
	"fmt"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// MetadataString returns a validator for metadata keys and values, which Infisical core trims and limits with zod.
// It rejects what core would trim, so the value never reads back changed, and counts length the way core does.
func MetadataString(minLength, maxLength int) validator.String {
	return metadataStringValidator{minLength: minLength, maxLength: maxLength}
}

type metadataStringValidator struct {
	minLength int
	maxLength int
}

func (v metadataStringValidator) Description(_ context.Context) string {
	return fmt.Sprintf("value must be between %d and %d characters, with no leading or trailing whitespace", v.minLength, v.maxLength)
}

func (v metadataStringValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v metadataStringValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := req.ConfigValue.ValueString()

	first, _ := utf8.DecodeRuneInString(value)
	last, _ := utf8.DecodeLastRuneInString(value)
	if value != "" && (isTrimmedByCore(first) || isTrimmedByCore(last)) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid metadata", "Must not start or end with whitespace, which Infisical removes.")
		return
	}

	if length := utf16Length(value); length < v.minLength || length > v.maxLength {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid metadata length",
			fmt.Sprintf("Must be between %d and %d characters, got %d.", v.minLength, v.maxLength, length),
		)
	}
}

// JavaScript's String.prototype.trim, which zod's trim() calls, strips U+FEFF but keeps U+0085, the reverse of Go's
// unicode.IsSpace.
func isTrimmedByCore(r rune) bool {
	return r != '\u0085' && unicode.IsSpace(r) || r == '\ufeff'
}

// Core is JavaScript, where a string's length is its UTF-16 code units, so a character outside the BMP counts twice.
func utf16Length(value string) int {
	length := 0
	for _, r := range value {
		length += utf16.RuneLen(r)
	}
	return length
}
