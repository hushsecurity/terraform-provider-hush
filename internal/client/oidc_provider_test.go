package client

import (
	"encoding/json"
	"strings"
	"testing"
)

// The API refuses jwks_uri on an aws provider, which the resource leaves empty.
func TestCreateOidcProviderInput_OmitsEmptyJwksURI(t *testing.T) {
	body, err := json.Marshal(CreateOidcProviderInput{
		Name: "aws", Type: OidcProviderTypeAws, Issuer: "https://x", Audience: "a",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "jwks_uri") {
		t.Errorf("expected no jwks_uri, got %s", body)
	}
}

// Moving a policy off JWT needs oidc_provider_id cleared, which takes an
// explicit null: midgard leaves an omitted field unchanged.
func TestUpdateAccessPolicyInput_OidcProviderID(t *testing.T) {
	tests := []struct {
		name  string
		input UpdateAccessPolicyInput
		want  string
	}{
		{"unchanged omits the field", UpdateAccessPolicyInput{}, ""},
		{"removal sends explicit null", UpdateAccessPolicyInput{OidcProviderID: NewNullableString("")}, `"oidc_provider_id":null`},
		{"set sends the id", UpdateAccessPolicyInput{OidcProviderID: NewNullableString("uca-1")}, `"oidc_provider_id":"uca-1"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(tt.input)
			if err != nil {
				t.Fatal(err)
			}
			if tt.want == "" {
				if strings.Contains(string(body), "oidc_provider_id") {
					t.Errorf("expected no oidc_provider_id, got %s", body)
				}
				return
			}
			if !strings.Contains(string(body), tt.want) {
				t.Errorf("expected %s in %s", tt.want, body)
			}
		})
	}
}
