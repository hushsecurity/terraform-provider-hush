package client

import (
	"context"
	"net/http"
	"net/url"
)

type CedarPolicy struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Policy  string `json:"policy"`
	Enabled bool   `json:"enabled"`
	Mode    string `json:"mode"`
	OnError string `json:"on_error"`
}

type CedarPolicyInput struct {
	Name    string `json:"name"`
	Policy  string `json:"policy,omitempty"` // left out of an update that keeps it
	Enabled bool   `json:"enabled"`
	Mode    string `json:"mode"`
	OnError string `json:"on_error"`
}

func cedarPoliciesPath(appID string) string {
	return "/v1/applications/" + url.PathEscape(appID) + "/cedar_policies"
}

// ListCedarPolicies returns the application's policies. So do the calls that change them.
func ListCedarPolicies(ctx context.Context, c *Client, appID string) ([]CedarPolicy, error) {
	var out []CedarPolicy
	err := c.doRequest(ctx, http.MethodGet, cedarPoliciesPath(appID), nil, &out)
	return out, err
}

func AddCedarPolicy(ctx context.Context, c *Client, appID string, input *CedarPolicyInput) ([]CedarPolicy, error) {
	var out []CedarPolicy
	err := c.doRequest(ctx, http.MethodPost, cedarPoliciesPath(appID), input, &out)
	return out, err
}

func UpdateCedarPolicy(ctx context.Context, c *Client, appID, id string, input *CedarPolicyInput) ([]CedarPolicy, error) {
	var out []CedarPolicy
	err := c.doRequest(ctx, http.MethodPatch, cedarPoliciesPath(appID)+"/"+url.PathEscape(id), input, &out)
	return out, err
}

func DeleteCedarPolicy(ctx context.Context, c *Client, appID, id string) error {
	return c.doRequest(ctx, http.MethodDelete, cedarPoliciesPath(appID)+"/"+url.PathEscape(id), nil, nil)
}
