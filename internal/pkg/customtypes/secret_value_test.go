package customtypes

import (
	"context"
	"testing"
)

func TestSecretValueSemanticEquals(t *testing.T) {
	for name, tc := range map[string]struct {
		configured string
		stored     string
		want       bool
	}{
		"identical":                       {"a", "a", true},
		"several trailing newlines":       {"a\n\n\n", "a\n", true},
		"CRLF ending":                     {"a\r\nb\r\n", "a\r\nb\n", true},
		"surrounding spaces":              {"  a  ", "a", true},
		"space after the last newline":    {"a\n ", "a", true},
		"byte order mark":                 {"\uFEFFa", "a", true},
		"only a newline":                  {"\n", "\n", true},
		"trailing newline is significant": {"a\n", "a", false},
		"inner whitespace is significant": {"a  b", "a b", false},
		"next line character is kept":     {"a\u0085", "a", false},
		"different values":                {"a", "b", false},
	} {
		t.Run(name, func(t *testing.T) {
			got, diags := NewSecretValue(tc.configured).StringSemanticEquals(context.Background(), NewSecretValue(tc.stored))
			if diags.HasError() {
				t.Fatal(diags)
			}
			if got != tc.want {
				t.Errorf("%q and %q: got %t, want %t", tc.configured, tc.stored, got, tc.want)
			}
		})
	}
}

func TestSecretValueNullIsNotSemanticallyEqual(t *testing.T) {
	got, diags := NewSecretValueNull().StringSemanticEquals(context.Background(), NewSecretValue(""))
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got {
		t.Error("expected null and an empty value to differ")
	}
}
