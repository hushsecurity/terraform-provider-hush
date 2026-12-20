package coralogix_access_credential

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestValidateKey(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr string
	}{
		{"key", "cxtp_0123456789abcdefABCDEF", ""},
		{"longest key", strings.Repeat("a", maxKeyLen), ""},
		// the API counts characters, not bytes
		{"longest key in two-byte characters", strings.Repeat("\u00e9", maxKeyLen), ""},
		{"too long", strings.Repeat("a", maxKeyLen+1), "must be 1 to 4096 characters, got 4097"},
		{"empty", "", "must be 1 to 4096 characters, got 0"},
		{"trailing newline", "cxtp_abc\n", "whitespace or control characters"},
		{"inner space", "cxtp_a bc", "whitespace or control characters"},
		{"control character", "cxtp_a\x00bc", "whitespace or control characters"},
		{"non-breaking space", "cxtp_a\u00a0bc", "whitespace or control characters"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := validateKey(tc.value, "api_key")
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

// The SDK runs ValidateFunc on a write-only value too, so the write-only key
// cannot slip a pasted newline past the check.
func TestWriteOnlyKeyIsValidated(t *testing.T) {
	diags := Resource().Validate(terraform.NewResourceConfigRaw(map[string]any{
		"name":               "n",
		"deployment_ids":     []any{"dep-1"},
		"region":             "eu2",
		"team_id":            "4011234",
		"api_key_wo":         "cxtp_abc\n",
		"api_key_wo_version": "1",
	}))
	if !diags.HasError() {
		t.Fatal("api_key_wo with a trailing newline was accepted")
	}
	if !strings.Contains(diags[0].Summary, "whitespace or control characters") {
		t.Fatalf("unexpected error: %v", diags[0].Summary)
	}
}

func TestTeamIDPattern(t *testing.T) {
	for id, ok := range map[string]bool{
		"4011234": true, "7": true, "999999999999999999": true,
		"1000000000000000000": false, "0": false, "0401": false, "team": false, "": false,
	} {
		if teamIDPattern.MatchString(id) != ok {
			t.Errorf("%q: match = %v, want %v", id, !ok, ok)
		}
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

func TestValidateTeamChange(t *testing.T) {
	cases := []struct {
		name    string
		diff    fakeDiff
		wantErr string
	}{
		{"create", fakeDiff{changed: changed("region", "team_id")}, ""},
		{"team unchanged", fakeDiff{id: "acr-1", changed: changed("name")}, ""},
		{"region and key", fakeDiff{id: "acr-1", changed: changed("region", "api_key")}, ""},
		{"team and wo version", fakeDiff{
			id: "acr-1", changed: changed("team_id", "api_key_wo_version")}, ""},
		{"region alone", fakeDiff{id: "acr-1", changed: changed("region")}, "changing region requires"},
		{"team alone", fakeDiff{id: "acr-1", changed: changed("team_id", "name")}, "changing team_id requires"},
		{"both", fakeDiff{id: "acr-1", changed: changed("region", "team_id")},
			"changing region and team_id requires"},
		{
			"unknown team is left to the API",
			fakeDiff{id: "acr-1", changed: changed("team_id"), unknown: changed("team_id")},
			"",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateTeamChange(tc.diff)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestDescriptionCountsCharacters(t *testing.T) {
	validate := ResourceSchema()["description"].ValidateFunc
	if _, errs := validate(strings.Repeat("\u00e9", 200), "description"); len(errs) > 0 {
		t.Fatalf("200 two-byte characters refused: %v", errs)
	}
	if _, errs := validate(strings.Repeat("a", 201), "description"); len(errs) == 0 {
		t.Fatal("201 characters accepted")
	}
}
