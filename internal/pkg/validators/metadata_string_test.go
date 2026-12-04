package validators

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Each case records whether Infisical core would store the value unchanged, so it reads back the same.
func TestMetadataString(t *testing.T) {
	cases := []struct {
		name      string
		value     string
		minLength int
		maxLength int
		valid     bool
	}{
		{"plain", "payments", 1, 255, true},
		{"inner space", "cost center", 1, 255, true},
		{"inner newline", "line one\nline two", 0, 1020, true},
		{"empty value", "", 0, 1020, true},
		{"empty key", "", 1, 255, false},
		{"ascii space", " team", 1, 255, false},
		{"trailing no-break space", "pay\u00a0", 0, 1020, false},
		{"only no-break space", "\u00a0", 1, 255, false},
		{"vertical tab", "team\v", 1, 255, false},
		{"byte order mark", "\ufeffteam", 1, 255, false},
		{"ideographic space", "team\u3000", 1, 255, false},
		{"zero width space is kept by core", "team\u200b", 1, 255, true},
		{"next line is kept by core", "team\u0085", 1, 255, true},
		{"cjk counts one each", strings.Repeat("日", 400), 0, 1020, true},
		{"cjk at the limit", strings.Repeat("日", 1020), 0, 1020, true},
		{"cjk over the limit", strings.Repeat("日", 1021), 0, 1020, false},
		{"emoji counts two each", strings.Repeat("😀", 510), 0, 1020, true},
		{"emoji over the limit", strings.Repeat("😀", 511), 0, 1020, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := &validator.StringResponse{}
			MetadataString(c.minLength, c.maxLength).ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("metadata"),
				ConfigValue: types.StringValue(c.value),
			}, resp)

			if accepted := !resp.Diagnostics.HasError(); accepted != c.valid {
				t.Errorf("value %q: accepted=%v, want %v (%v)", c.value, accepted, c.valid, resp.Diagnostics)
			}
		})
	}
}
