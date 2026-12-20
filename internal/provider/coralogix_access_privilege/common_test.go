package coralogix_access_privilege

import (
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
)

func names(vs ...string) cty.Value {
	if len(vs) == 0 {
		return cty.SetValEmpty(cty.String)
	}
	out := make([]cty.Value, 0, len(vs))
	for _, v := range vs {
		out = append(out, cty.StringVal(v))
	}
	return cty.SetVal(out)
}

func TestCheckGrant(t *testing.T) {
	none := cty.NullVal(cty.Set(cty.String))
	unknownSet := cty.UnknownVal(cty.Set(cty.String))
	unknownName := cty.SetVal([]cty.Value{cty.UnknownVal(cty.String)})

	cases := []struct {
		name        string
		presets     cty.Value
		permissions cty.Value
		wantErr     string
	}{
		{"presets", names("SendData"), none, ""},
		{"permissions", none, names("metrics.data-api#high:ReadData"), ""},
		{"both", names("DataQuerying"), names("metrics.data-api#high:ReadData"), ""},
		// an empty list is the same as none, as in the API
		{"empty presets beside permissions", names(), names("logs.data-api#high:ReadData"), ""},
		{"neither", none, none, grantRequired},
		{"both empty", names(), names(), grantRequired},
		{"a name twice in another case", names("DataQuerying", "dataquerying"), none,
			`presets: list each name once, in any case`},
		{"the same name in both lists", names("APIKeys"), names("apikeys"), ""},
		// Unknown at plan: left to apply.
		{"unknown presets", unknownSet, none, ""},
		{"unknown name", unknownName, none, ""},
		{"unknown name beside a known one", cty.SetVal([]cty.Value{
			cty.StringVal("DataQuerying"), cty.UnknownVal(cty.String)}), none, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkGrant(tc.presets, tc.permissions)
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

func TestValidateName(t *testing.T) {
	for name, ok := range map[string]bool{
		"DataQuerying":                    true,
		"metrics.data-api#high:ReadData":  true,
		strings.Repeat("a", maxNameLen):   true,
		strings.Repeat("a", maxNameLen+1): false,
		// the API counts characters, not bytes
		strings.Repeat("\u00e9", maxNameLen): true,
		"":                                   false,
		" DataQuerying":                      false,
		"DataQuerying\n":                     false,
	} {
		_, errs := validateName(name, "presets")
		if ok != (len(errs) == 0) {
			t.Errorf("%q: errors %v", name, errs)
		}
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
