package client

import "testing"

func TestUnitPrivilegeCreateSendsTheFlags(t *testing.T) {
	got := marshalJSON(t, &CreateUnitAccessPrivilegeInput{
		Name:  "n",
		Grant: UnitGrant{Scopes: []string{"customers"}, AllSourceIPs: true},
	})
	want := `{"all_resources":true,"all_source_ips":true,"name":"n","resources":null,"scopes":["customers"],"source_ips":null}`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// A rename leaves the grant alone; a grant change sends every field, and a
// list goes without its flag.
func TestUnitPrivilegeUpdate(t *testing.T) {
	name := "renamed"
	if got := marshalJSON(t, &UpdateUnitAccessPrivilegeInput{Name: &name}); got != `{"name":"renamed"}` {
		t.Fatalf("rename sent %s", got)
	}

	got := marshalJSON(t, &UpdateUnitAccessPrivilegeInput{
		Description: new(string),
		Grant: &UnitGrant{
			Scopes:    []string{"customers", "events"},
			SourceIPs: []string{"203.0.113.7"},
			Resources: []UnitResource{{Type: "account", Ids: []string{"10000"}}},
		},
	})
	want := `{"description":"","resources":[{"type":"account","ids":["10000"]}],"scopes":["customers","events"],"source_ips":["203.0.113.7"]}`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
