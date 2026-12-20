package client

import "testing"

func TestCoralogixPrivilegeCreate(t *testing.T) {
	got := marshalJSON(t, &CreateCoralogixAccessPrivilegeInput{
		Name:  "n",
		Grant: CoralogixGrant{Presets: []string{"SendData"}},
	})
	want := `{"name":"n","permissions":null,"presets":["SendData"]}`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// A rename leaves the grant alone. A grant change sends both lists, an emptied
// one as null, as a list left out keeps what the Hush API stored.
func TestCoralogixPrivilegeUpdate(t *testing.T) {
	name := "renamed"
	if got := marshalJSON(t, &UpdateCoralogixAccessPrivilegeInput{Name: &name}); got != `{"name":"renamed"}` {
		t.Fatalf("rename sent %s", got)
	}

	got := marshalJSON(t, &UpdateCoralogixAccessPrivilegeInput{
		Grant: &CoralogixGrant{Permissions: []string{"metrics.data-api#high:ReadData"}},
	})
	want := `{"permissions":["metrics.data-api#high:ReadData"],"presets":null}`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
