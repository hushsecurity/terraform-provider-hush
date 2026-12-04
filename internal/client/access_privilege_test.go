package client

import (
	"encoding/json"
	"testing"
)

// grants and client_ip are each sent whole or not at all: the Hush API keeps
// an omitted one and refuses a null.
func TestUpdateCloudflareAccessPrivilegeInput_Marshaling(t *testing.T) {
	name := "n"
	cases := []struct {
		name  string
		input UpdateCloudflareAccessPrivilegeInput
		want  string
	}{
		{"name only", UpdateCloudflareAccessPrivilegeInput{Name: &name}, `{"name":"n"}`},
		{
			"client_ip only, not_in removed",
			UpdateCloudflareAccessPrivilegeInput{ClientIP: &CloudflareClientIP{In: []string{"10.0.0.0/8"}}},
			`{"client_ip":{"in":["10.0.0.0/8"]}}`,
		},
		{
			"grants only",
			UpdateCloudflareAccessPrivilegeInput{Grants: &[]CloudflareGrant{{
				Effect:           "allow",
				PermissionGroups: []string{"DNS Write"},
				Resources:        CloudflareResources{Type: "zones", AllZones: true},
			}}},
			`{"grants":[{"effect":"allow","permission_groups":["DNS Write"],` +
				`"resources":{"type":"zones","all_zones":true}}]}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}
