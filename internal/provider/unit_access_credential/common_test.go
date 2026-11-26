package unit_access_credential

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestValidateToken(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr string
	}{
		{"token", "v2.public.eyJ1c2VySWQiOiIxIn0abc", ""},
		{"long token", "v2.public." + strings.Repeat("a", 2000), ""},
		{"empty", "", "must not be empty"},
		{"trailing newline", "v2.public.abc\n", "whitespace or control characters"},
		{"inner space", "v2.public.a bc", "whitespace or control characters"},
		{"control character", "v2.public.a\x00bc", "whitespace or control characters"},
		{"non-breaking space", "v2.public.a\u00a0bc", "whitespace or control characters"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := validateToken(tc.value, "api_token")
			if tc.wantErr == "" {
				if len(errs) > 0 {
					t.Fatalf("unexpected errors: %v", errs)
				}
				return
			}
			if len(errs) == 0 || !strings.Contains(errs[0].Error(), tc.wantErr) {
				t.Fatalf("errs = %v, want one containing %q", errs, tc.wantErr)
			}
		})
	}
}

// The SDK runs ValidateFunc on a write-only value too, so the write-only token
// cannot slip a pasted newline past the check.
func TestWriteOnlyTokenIsValidated(t *testing.T) {
	diags := Resource().Validate(terraform.NewResourceConfigRaw(map[string]any{
		"name":                 "n",
		"deployment_ids":       []any{"dep-1"},
		"environment":          "sandbox",
		"api_token_wo":         "v2.public.abc\n",
		"api_token_wo_version": "1",
	}))
	if !diags.HasError() {
		t.Fatal("api_token_wo with a trailing newline was accepted")
	}
	if !strings.Contains(diags[0].Summary, "whitespace or control characters") {
		t.Fatalf("unexpected error: %v", diags[0].Summary)
	}
}

type fakeDiff struct {
	id      string
	changed map[string]bool
	unknown map[string]bool
}

func (f fakeDiff) Id() string                  { return f.id }
func (f fakeDiff) HasChange(k string) bool     { return f.changed[k] }
func (f fakeDiff) NewValueKnown(k string) bool { return !f.unknown[k] }

func changed(keys ...string) map[string]bool {
	m := map[string]bool{}
	for _, k := range keys {
		m[k] = true
	}
	return m
}

func TestValidateEnvironmentChange(t *testing.T) {
	cases := []struct {
		name    string
		diff    fakeDiff
		wantErr bool
	}{
		{"create", fakeDiff{changed: changed("environment")}, false},
		{"environment unchanged", fakeDiff{id: "acr-1", changed: changed("name")}, false},
		{"environment and token", fakeDiff{id: "acr-1", changed: changed("environment", "api_token")}, false},
		{"environment and wo version", fakeDiff{
			id: "acr-1", changed: changed("environment", "api_token_wo_version")}, false},
		{"environment alone", fakeDiff{id: "acr-1", changed: changed("environment")}, true},
		{"environment and name", fakeDiff{id: "acr-1", changed: changed("environment", "name")}, true},
		{
			"unknown environment is left to the API",
			fakeDiff{id: "acr-1", changed: changed("environment"), unknown: changed("environment")},
			false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateEnvironmentChange(tc.diff)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}
