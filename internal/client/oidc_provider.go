package client

import (
	"context"
	"fmt"
	"net/http"
)

const oidcProvidersEndpoint = "/v1/oidc_providers"

// OIDC provider types. custom takes every field; aws takes the account's
// outbound identity federation issuer, and the API derives the jwks_uri.
const (
	OidcProviderTypeCustom = "custom"
	OidcProviderTypeAws    = "aws"
)

var OidcProviderTypes = []string{OidcProviderTypeCustom, OidcProviderTypeAws}

type OidcProvider struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type"`
	JwksURI     string `json:"jwks_uri"`
	Issuer      string `json:"issuer,omitempty"`
	Audience    string `json:"audience,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	ModifiedAt  string `json:"modified_at,omitempty"`
	CreatedBy   string `json:"created_by,omitempty"`
	ModifiedBy  string `json:"modified_by,omitempty"`
}

// CreateOidcProviderInput leaves JwksURI out when empty: the API refuses it
// on an aws provider, which derives it.
type CreateOidcProviderInput struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type"`
	JwksURI     string `json:"jwks_uri,omitempty"`
	Issuer      string `json:"issuer"`
	Audience    string `json:"audience"`
}

// UpdateOidcProviderInput carries the fields to change. The type is fixed at
// create, so it is absent.
type UpdateOidcProviderInput struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	JwksURI     *string `json:"jwks_uri,omitempty"`
	Issuer      *string `json:"issuer,omitempty"`
	Audience    *string `json:"audience,omitempty"`
}

type OidcProviderListResponse struct {
	Items    []OidcProvider `json:"items"`
	NextPage *string        `json:"next_page"`
}

func CreateOidcProvider(ctx context.Context, c *Client, input *CreateOidcProviderInput) (*OidcProvider, error) {
	var resp OidcProvider
	if err := c.doRequest(ctx, http.MethodPost, oidcProvidersEndpoint, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetOidcProvider(ctx context.Context, c *Client, id string) (*OidcProvider, error) {
	path := fmt.Sprintf("%s/%s", oidcProvidersEndpoint, id)
	var resp OidcProvider
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateOidcProvider(ctx context.Context, c *Client, id string, input *UpdateOidcProviderInput) (*OidcProvider, error) {
	path := fmt.Sprintf("%s/%s", oidcProvidersEndpoint, id)
	var resp OidcProvider
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func DeleteOidcProvider(ctx context.Context, c *Client, id string) error {
	path := fmt.Sprintf("%s/%s", oidcProvidersEndpoint, id)
	return c.doRequest(ctx, http.MethodDelete, path, nil, nil)
}

// GetOidcProvidersByName pages through every provider and keeps those named
// name: the API has no name filter, and names are not unique.
func GetOidcProvidersByName(ctx context.Context, c *Client, name string) ([]OidcProvider, error) {
	all, err := collectPages(func(cursor string) ([]OidcProvider, *string, error) {
		var page OidcProviderListResponse
		if err := c.doRequest(ctx, http.MethodGet, withCursor(oidcProvidersEndpoint, cursor), nil, &page); err != nil {
			return nil, nil, err
		}
		return page.Items, page.NextPage, nil
	})
	if err != nil {
		return nil, err
	}
	var matches []OidcProvider
	for _, p := range all {
		if p.Name == name {
			matches = append(matches, p)
		}
	}
	return matches, nil
}
