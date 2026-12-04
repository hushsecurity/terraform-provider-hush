package cloudflare_access_privilege

import (
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
)

const (
	zone1 = "0123456789abcdef0123456789abcdef"
	tag1  = "fedcba9876543210fedcba9876543210"
)

var (
	str      = cty.StringVal
	nullStr  = cty.NullVal(cty.String)
	nullBool = cty.NullVal(cty.Bool)
	nullSet  = cty.NullVal(cty.Set(cty.String))
)

func set(vals ...string) cty.Value {
	if len(vals) == 0 {
		return cty.SetValEmpty(cty.String)
	}
	out := make([]cty.Value, len(vals))
	for i, v := range vals {
		out[i] = str(v)
	}
	return cty.SetVal(out)
}

// resources renders a resources object with every field null except fields.
func resources(typ cty.Value, fields map[string]cty.Value) cty.Value {
	attrs := map[string]cty.Value{
		"type":         typ,
		"zones":        nullSet,
		"all_zones":    nullBool,
		"buckets":      nullSet,
		"all_buckets":  nullBool,
		"jurisdiction": nullStr,
		"scripts":      nullSet,
		"all_scripts":  nullBool,
	}
	for k, v := range fields {
		attrs[k] = v
	}
	return cty.ObjectVal(attrs)
}

func grant(effect string, res cty.Value) cty.Value {
	return cty.ObjectVal(map[string]cty.Value{
		"effect":            str(effect),
		"permission_groups": set("Zone Read"),
		"resources":         cty.ListVal([]cty.Value{res}),
	})
}

func grants(gs ...cty.Value) cty.Value {
	return cty.ListVal(gs)
}

type fields = map[string]cty.Value

func TestCheckGrants(t *testing.T) {
	account := resources(str("account"), nil)
	allZones := resources(str("zones"), fields{"all_zones": cty.True})
	r2 := func(j cty.Value) cty.Value {
		return resources(str("r2_buckets"), fields{"buckets": set("photos"), "jurisdiction": j})
	}
	cases := []struct {
		name    string
		grants  cty.Value
		wantErr string
	}{
		{"account", grants(grant("allow", account)), ""},
		{"zones listed", grants(grant("allow", resources(str("zones"), fields{"zones": set(zone1)}))), ""},
		{"all zones", grants(grant("allow", allZones)), ""},
		{"zones listed, all_zones false", grants(grant("allow",
			resources(str("zones"), fields{"zones": set(zone1), "all_zones": cty.False}))), ""},
		{"all buckets", grants(grant("allow", resources(str("r2_buckets"), fields{"all_buckets": cty.True}))), ""},
		{"scripts", grants(grant("allow", resources(str("worker_scripts"), fields{"scripts": set(tag1)}))), ""},
		{"all scripts", grants(grant("allow", resources(str("worker_scripts"), fields{"all_scripts": cty.True}))), ""},
		{"allow and deny", grants(grant("allow", allZones), grant("deny", account)), ""},
		{"one jurisdiction, default spelled out", grants(grant("allow", r2(nullStr)), grant("allow", r2(str("default")))), ""},

		{"deny alone", grants(grant("deny", account)), `no grant has effect "allow"`},
		{"two jurisdictions", grants(grant("allow", r2(str("eu"))), grant("allow", r2(nullStr))),
			"jurisdictions [default eu]"},
		{"zones neither", grants(grant("allow", resources(str("zones"), nil))),
			"grants.0.resources: set zones, or all_zones = true for every zone"},
		{"zones empty", grants(grant("allow", resources(str("zones"), fields{"zones": set()}))),
			"zones cannot be empty; set all_zones = true"},
		{"zones and all_zones", grants(grant("allow", resources(str("zones"),
			fields{"zones": set(zone1), "all_zones": cty.True}))), "set zones or all_zones = true, not both"},
		{"all_zones false alone", grants(grant("allow", resources(str("zones"), fields{"all_zones": cty.False}))),
			"set zones, or all_zones = true"},
		{"buckets neither", grants(grant("allow", allZones), grant("allow", resources(str("r2_buckets"), nil))),
			"grants.1.resources: set buckets, or all_buckets = true for every bucket"},
		{"scripts neither", grants(grant("allow", resources(str("worker_scripts"), nil))),
			"set scripts, or all_scripts = true for every Worker"},
		// A field of another type is refused even as false or empty.
		{"zones on account", grants(grant("allow", resources(str("account"), fields{"zones": set(zone1)}))),
			`zones applies only to type "zones"`},
		{"all_zones false on account", grants(grant("allow", resources(str("account"), fields{"all_zones": cty.False}))),
			`all_zones applies only to type "zones"`},
		{"jurisdiction on zones", grants(grant("allow", resources(str("zones"),
			fields{"all_zones": cty.True, "jurisdiction": str("default")}))), `jurisdiction applies only to type "r2_buckets"`},
		{"buckets on worker_scripts", grants(grant("allow", resources(str("worker_scripts"),
			fields{"all_scripts": cty.True, "buckets": set()}))), `buckets applies only to type "r2_buckets"`},

		// Unknown at plan: left to apply.
		{"unknown grants", cty.UnknownVal(cty.List(cty.DynamicPseudoType)), ""},
		{"unknown type", grants(grant("allow", resources(cty.UnknownVal(cty.String), fields{"zones": set(zone1)}))), ""},
		{"unknown effect", grants(cty.ObjectVal(map[string]cty.Value{
			"effect":            cty.UnknownVal(cty.String),
			"permission_groups": set("Zone Read"),
			"resources":         cty.ListVal([]cty.Value{account}),
		})), ""},
		{"unknown zones", grants(grant("allow", resources(str("zones"),
			fields{"zones": cty.UnknownVal(cty.Set(cty.String))}))), ""},
		{"unknown field of another type", grants(grant("allow", resources(str("account"),
			fields{"zones": cty.UnknownVal(cty.Set(cty.String))}))), ""},
		{"unknown jurisdiction", grants(grant("allow", r2(str("eu"))), grant("allow", r2(cty.UnknownVal(cty.String)))), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkErr(t, checkGrants(tc.grants), tc.wantErr)
		})
	}
}

func clientIP(in, notIn, allIPs cty.Value) cty.Value {
	return cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
		"in": in, "not_in": notIn, "all_ips": allIPs,
	})})
}

func TestCheckClientIP(t *testing.T) {
	cases := []struct {
		name     string
		clientIP cty.Value
		wantErr  string
	}{
		{"in", clientIP(set("10.0.0.0/8"), nullSet, nullBool), ""},
		{"all ips", clientIP(nullSet, nullSet, cty.True), ""},
		{"all ips but some", clientIP(nullSet, set("10.0.0.0/8"), cty.True), ""},
		{"not_in inside in", clientIP(set("10.0.0.0/8"), set("10.0.0.1/32"), nullBool), ""},
		{"other IP version", clientIP(set("2001:db8::/32"), set("10.0.0.0/8"), nullBool), ""},

		{"neither", clientIP(nullSet, nullSet, nullBool), "client_ip: set in, or all_ips = true"},
		{"not_in alone", clientIP(nullSet, set("10.0.0.0/8"), cty.False), "client_ip: set in, or all_ips = true"},
		{"empty in", clientIP(set(), nullSet, nullBool), "in cannot be empty; set all_ips = true"},
		{"both", clientIP(set("10.0.0.0/8"), nullSet, cty.True), "set in or all_ips = true, not both"},
		{"in covered", clientIP(set("10.1.0.0/16"), set("10.0.0.0/8"), nullBool),
			"in 10.1.0.0/16 is covered by not_in 10.0.0.0/8"},
		{"in equal to not_in", clientIP(set("2001:db8::/32"), set("2001:db8::/32"), nullBool), "is covered by not_in"},

		{"unknown in", clientIP(cty.UnknownVal(cty.Set(cty.String)), nullSet, nullBool), ""},
		{"unknown block", cty.UnknownVal(cty.List(cty.DynamicPseudoType)), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkErr(t, checkClientIP(tc.clientIP), tc.wantErr)
		})
	}
}

func TestValidateCIDR(t *testing.T) {
	cases := []struct {
		cidr    string
		wantErr string
	}{
		{"10.0.0.0/8", ""},
		{"192.0.2.1/32", ""},
		{"2001:db8::/32", ""},
		{"2001:db8:0:1:1:1:1:0/128", ""},
		{"192.0.2.1", "invalid CIDR"},
		{"fe80::%eth0/64", "invalid CIDR"},
		{"10.0.0.0/33", "invalid CIDR"},
		{"0.0.0.0/0", "covers every address"},
		{"::/0", "covers every address"},
		{"10.0.0.1/8", `use 10.0.0.0/8 for the network, or 10.0.0.1/32 for one address`},
		{"2001:db8::1/32", `use 2001:db8::/32 for the network, or 2001:db8::1/128 for one address`},
		{"2001:0DB8::/32", `write "2001:0DB8::/32" as "2001:db8::/32"`},
		{"2001:db8:0:0:1:0:0:0/128", `as "2001:db8:0:0:1::/128"`},
		{"::ffff:192.0.2.0/120", "IPv4-mapped"},
	}
	for _, tc := range cases {
		t.Run(tc.cidr, func(t *testing.T) {
			_, errs := validateCIDR(tc.cidr, "in")
			var err error
			if len(errs) > 0 {
				err = errs[0]
			}
			checkErr(t, err, tc.wantErr)
		})
	}
}

func TestValidateScriptTag(t *testing.T) {
	if _, errs := validateScriptTag(tag1, "scripts"); len(errs) != 0 {
		t.Fatalf("a tag was refused: %v", errs)
	}
	for _, name := range []string{"my-worker", strings.ToUpper(tag1), tag1 + "0", "*"} {
		_, errs := validateScriptTag(name, "scripts")
		if len(errs) == 0 || !strings.Contains(errs[0].Error(), "the Worker's tag") {
			t.Errorf("%q: errs = %v, want a tag error", name, errs)
		}
	}
}

func TestSuppressDefaultJurisdiction(t *testing.T) {
	for _, tc := range []struct {
		old, new string
		want     bool
	}{
		{"default", "", true},
		{"", "default", true},
		{"", "", true},
		{"eu", "eu", true},
		{"eu", "", false},
		{"default", "eu", false},
	} {
		if got := suppressDefaultJurisdiction("", tc.old, tc.new, nil); got != tc.want {
			t.Errorf("(%q, %q) = %v, want %v", tc.old, tc.new, got, tc.want)
		}
	}
}

func checkErr(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want it to contain %q", err, want)
	}
}

func TestBucketNames(t *testing.T) {
	for name, want := range map[string]bool{
		"photos":    true,
		"a1-b2":     true,
		"abc":       true,
		"ab":        false, // under 3 characters
		"Photos":    false,
		"my_bucket": false,
		"-photos":   false,
		"photos-":   false,
		"photos*":   false, // would widen the token
		"*":         false,
	} {
		if got := bucketRe.MatchString(name); got != want {
			t.Errorf("%q: match = %v, want %v", name, got, want)
		}
	}
	if long := strings.Repeat("a", 63); !bucketRe.MatchString(long) {
		t.Error("a 63-character name was refused")
	}
	if tooLong := strings.Repeat("a", 64); bucketRe.MatchString(tooLong) {
		t.Error("a 64-character name was accepted")
	}
}

// The API counts characters, so a name it takes must pass the plan.
func TestNameAndDescriptionCountCharacters(t *testing.T) {
	s := ResourceSchema()
	cases := []struct {
		name    string
		field   string
		value   string
		wantErr bool
	}{
		{"name, 60 two-byte characters", "name", strings.Repeat("é", 60), false},
		{"name, 61 characters", "name", strings.Repeat("a", 61), true},
		{"name, empty", "name", "", true},
		{"description, 200 two-byte characters", "description", strings.Repeat("é", 200), false},
		{"description, 201 characters", "description", strings.Repeat("a", 201), true},
		{"description, empty", "description", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := s[tc.field].ValidateFunc(tc.value, tc.field)
			if (len(errs) > 0) != tc.wantErr {
				t.Fatalf("errs = %v, wantErr = %v", errs, tc.wantErr)
			}
		})
	}
}
