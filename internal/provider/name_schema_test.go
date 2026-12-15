package provider

import (
	"strings"
	"testing"
)

// The plan takes exactly the access names the API takes: 1 to 128
// characters, counted as characters, so a new resource cannot drift.
func TestAccessNameLengthOnEveryCredentialPrivilegeAndPolicy(t *testing.T) {
	cases := []struct {
		desc    string
		value   string
		wantErr bool
	}{
		{"empty", "", true},
		// 256 bytes: a byte count would refuse it, the API takes it.
		{"128 two-byte characters", strings.Repeat("é", 128), false},
		{"129 characters", strings.Repeat("a", 129), true},
	}
	found := 0
	for name, res := range New("test")().ResourcesMap {
		if name != "hush_access_policy" &&
			!strings.HasSuffix(name, "_access_credential") &&
			!strings.HasSuffix(name, "_access_privilege") {
			continue
		}
		found++
		validate := res.Schema["name"].ValidateFunc
		if validate == nil {
			t.Errorf("%s: name has no ValidateFunc", name)
			continue
		}
		for _, tc := range cases {
			_, errs := validate(tc.value, "name")
			if gotErr := len(errs) > 0; gotErr != tc.wantErr {
				t.Errorf("%s: name %s: errors = %v, want error %v",
					name, tc.desc, errs, tc.wantErr)
			}
		}
	}
	if found < 61 {
		t.Errorf("found %d access resources, want at least 61", found)
	}
}
