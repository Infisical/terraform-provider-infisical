package resource

import (
	"encoding/json"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"testing"
)

// projectRoleConditionsForState decides when Read may keep the prior text. It keeps it only when the
// prior text and the API's conditions are the same JSON value, so the state always means what Infisical
// stored. Each case says whether the two count as equal.
func TestProjectRoleConditionsForState(t *testing.T) {
	cases := []struct {
		name     string
		prior    types.String
		api      string // JSON object, decoded the way the client decodes API responses
		keepText bool
	}{
		{"same compact text", types.StringValue(`{"environment":{"$eq":"dev"}}`), `{"environment":{"$eq":"dev"}}`, true},
		{"key order", types.StringValue(`{"secretPath":{"$eq":"/app"},"environment":{"$eq":"dev"}}`), `{"environment":{"$eq":"dev"},"secretPath":{"$eq":"/app"}}`, true},
		{"whitespace and newlines", types.StringValue("{\n  \"environment\" : { \"$eq\" : \"dev\" }\n}\n"), `{"environment":{"$eq":"dev"}}`, true},
		{"nested key order", types.StringValue(`{"secretPath":{"$ne":"/a/b","$glob":"/a/**"}}`), `{"secretPath":{"$glob":"/a/**","$ne":"/a/b"}}`, true},
		{"array in the same order", types.StringValue(`{"environment":{"$in":["dev","staging"]}}`), `{"environment":{"$in":["dev","staging"]}}`, true},
		// Arrays are compared in order. Infisical keeps the order it was sent, so a reordered array only
		// happens when someone changed the role outside Terraform, and it shows up as drift.
		{"array in another order", types.StringValue(`{"environment":{"$in":["staging","dev"]}}`), `{"environment":{"$in":["dev","staging"]}}`, false},
		{"array with an extra element", types.StringValue(`{"environment":{"$in":["dev"]}}`), `{"environment":{"$in":["dev","prod"]}}`, false},
		{"null value on both sides", types.StringValue(`{"secretName":null}`), `{"secretName":null}`, true},
		{"null value against a missing key", types.StringValue(`{"secretName":null}`), `{}`, false},
		{"empty object", types.StringValue(`{ }`), `{}`, true},
		{"key that Infisical dropped", types.StringValue(`{"environment":{"$eq":"dev"}}`), `{}`, false},
		{"changed value", types.StringValue(`{"environment":{"$eq":"dev"}}`), `{"environment":{"$eq":"prod"}}`, false},
		{"operator changed", types.StringValue(`{"environment":{"$ne":"dev"}}`), `{"environment":{"$eq":"dev"}}`, false},
		{"string against number", types.StringValue(`{"n":"1"}`), `{"n":1}`, false},
		{"1 and 1.0 are the same JSON number", types.StringValue(`{"n":1.0}`), `{"n":1}`, true},
		{"exponent form", types.StringValue(`{"n":1e2}`), `{"n":100}`, true},
		// Known limit: numbers decode to float64 on both sides (the client decodes API responses the same
		// way), so integers past 2^53 can't be told apart. Infisical conditions hold strings, not numbers.
		{"integers past 2^53", types.StringValue(`{"n":9007199254740993}`), `{"n":9007199254740992}`, true},
		{"unicode escape", types.StringValue(`{"environment":{"$eq":"\u0064ev"}}`), `{"environment":{"$eq":"dev"}}`, true},
		{"prior null", types.StringNull(), `{"environment":{"$eq":"dev"}}`, false},
		{"prior unknown", types.StringUnknown(), `{"environment":{"$eq":"dev"}}`, false},
		{"prior not JSON", types.StringValue(`not json`), `{"environment":{"$eq":"dev"}}`, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var api map[string]any
			if err := json.Unmarshal([]byte(tc.api), &api); err != nil {
				t.Fatal(err)
			}
			apiText, err := json.Marshal(api)
			if err != nil {
				t.Fatal(err)
			}

			got, err := projectRoleConditionsForState(tc.prior, api)
			if err != nil {
				t.Fatal(err)
			}
			want := types.StringValue(string(apiText))
			if tc.keepText {
				want = tc.prior
			}
			if !got.Equal(want) {
				t.Fatalf("got %q, want %q", got.ValueString(), want.ValueString())
			}
		})
	}
}
