package unit_access_privilege

import (
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestCheckSourceIPs(t *testing.T) {
	ips := cty.SetVal([]cty.Value{cty.StringVal("203.0.113.7")})
	noIPs := cty.NullVal(cty.Set(cty.String))
	noFlag := cty.NullVal(cty.Bool)

	cases := []struct {
		name    string
		ips     cty.Value
		all     cty.Value
		wantErr string
	}{
		{"source ips", ips, noFlag, ""},
		{"source ips and the flag off", ips, cty.False, ""},
		{"every address", noIPs, cty.True, ""},
		// a missing value never means every address
		{"neither", noIPs, noFlag, ipsRequired},
		{"flag off alone", noIPs, cty.False, ipsRequired},
		{"both", ips, cty.True, notBoth},
		{"empty source ips", cty.SetValEmpty(cty.String), noFlag, "source_ips cannot be empty"},
		{"empty source ips and the flag", cty.SetValEmpty(cty.String), cty.True,
			"source_ips cannot be empty"},
		// Unknown at plan: left to apply.
		{"unknown flag", noIPs, cty.UnknownVal(cty.Bool), ""},
		{"unknown source ips", cty.UnknownVal(cty.Set(cty.String)), noFlag, ""},
		{"unknown source ip", cty.SetVal([]cty.Value{cty.UnknownVal(cty.String)}), noFlag, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkSourceIPs(tc.ips, tc.all)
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

func TestCheckResources(t *testing.T) {
	block := func(typ cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"type": typ,
			"ids":  cty.SetVal([]cty.Value{cty.StringVal("1")}),
		})
	}
	account, card := block(cty.StringVal("account")), block(cty.StringVal("card"))
	other := cty.ObjectVal(map[string]cty.Value{
		"type": cty.StringVal("account"),
		"ids":  cty.SetVal([]cty.Value{cty.StringVal("2")}),
	})

	cases := []struct {
		name      string
		resources cty.Value
		wantErr   string
	}{
		{"none", cty.NullVal(cty.Set(account.Type())), ""},
		{"one per type", cty.SetVal([]cty.Value{account, card}), ""},
		{"a type twice", cty.SetVal([]cty.Value{account, other}), `"account" is listed twice`},
		// Unknown at plan: left to apply.
		{"unknown type", cty.SetVal([]cty.Value{account, block(cty.UnknownVal(cty.String))}), ""},
		{"unknown set", cty.UnknownVal(cty.Set(account.Type())), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkResources(tc.resources)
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

// Unit's Identifier: Unit refuses 0 and a leading zero.
func TestResourceIdsAreUnitIdentifiers(t *testing.T) {
	ids := ResourceSchema()["resources"].Elem.(*schema.Resource).Schema["ids"]
	validate := ids.Elem.(*schema.Schema).ValidateFunc
	for id, ok := range map[string]bool{
		"10000": true, "7": true, "0": false, "07": false, "acc-1": false, "": false,
	} {
		_, errs := validate(id, "ids")
		if ok != (len(errs) == 0) {
			t.Errorf("%q: errors %v", id, errs)
		}
	}
}
