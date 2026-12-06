package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const accessCredentialsEndpoint = "/v1/access_credentials"

type AccessCredentialType string

const (
	AccessCredentialTypePlaintext AccessCredentialType = "plaintext"
	AccessCredentialTypeKV        AccessCredentialType = "kv"
)

type AccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Keys          []string             `json:"keys,omitempty"`
	CreatedBy     string               `json:"created_by,omitempty"`
}

type PlaintextAccessCredential struct {
	AccessCredential
	Secret string `json:"secret,omitempty"` // Only present in create requests
}

type KVItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type KVAccessCredential struct {
	AccessCredential
	Items []KVItem `json:"items,omitempty"` // Only present in create requests
}

type CreatePlaintextAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	Secret        string   `json:"secret"`
}

type CreateKVAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	Items         []KVItem `json:"items"`
}

type UpdatePlaintextAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	Secret        *string              `json:"secret,omitempty"`
}

type UpdateKVAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	Items         []KVItem             `json:"items,omitempty"`
}

// secretStoreIDUpdate marshals to null when ID is empty (detaching the credential
// from its secret store) and to the id otherwise. A nil wrapper on an update input
// is omitted, meaning no change. secret_store_id needs three states on update --
// omitted (unchanged), an id (re-point), and explicit null (detach) -- which
// omitempty on a plain *string cannot express: a pointer to "" marshals as "",
// which midgard rejects (the field must be a valid sst- id or null). This mirrors
// oidcProviderUpdate in deployment.go.
type secretStoreIDUpdate struct{ ID string }

func (s secretStoreIDUpdate) MarshalJSON() ([]byte, error) {
	if s.ID == "" {
		return []byte("null"), nil
	}
	return json.Marshal(s.ID)
}

// NewSecretStoreIDUpdate wraps a secret_store_id (empty to detach) for an update
// request, forcing the secret_store_id field to be sent.
func NewSecretStoreIDUpdate(id string) *secretStoreIDUpdate {
	return &secretStoreIDUpdate{ID: id}
}

// nullableString serves the same three-state need as secretStoreIDUpdate for
// plain string fields that midgard constrains to a non-empty value: omitted
// (unchanged), a value, or explicit null (unset).
type nullableString struct{ Value string }

func (n nullableString) MarshalJSON() ([]byte, error) {
	if n.Value == "" {
		return []byte("null"), nil
	}
	return json.Marshal(n.Value)
}

// NewNullableString wraps a string (empty to unset) for an update request,
// forcing the field to be sent.
func NewNullableString(v string) *nullableString {
	return &nullableString{Value: v}
}

func CreatePlaintextAccessCredential(ctx context.Context, c *Client, input *CreatePlaintextAccessCredentialInput) (*AccessCredential, error) {
	path := accessCredentialsEndpoint + "/plaintext"
	var resp AccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func CreateKVAccessCredential(ctx context.Context, c *Client, input *CreateKVAccessCredentialInput) (*AccessCredential, error) {
	path := accessCredentialsEndpoint + "/kv"
	var resp AccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetAccessCredential(ctx context.Context, c *Client, id string) (*AccessCredential, error) {
	path := fmt.Sprintf("%s/%s", accessCredentialsEndpoint, id)
	var cred AccessCredential
	err := c.doRequest(ctx, http.MethodGet, path, nil, &cred)
	if err != nil {
		return nil, err
	}
	return &cred, nil
}

func GetPlaintextAccessCredential(ctx context.Context, c *Client, id string) (*AccessCredential, error) {
	path := fmt.Sprintf("%s/plaintext/%s", accessCredentialsEndpoint, id)
	var cred AccessCredential
	err := c.doRequest(ctx, http.MethodGet, path, nil, &cred)
	if err != nil {
		return nil, err
	}
	return &cred, nil
}

func GetKVAccessCredential(ctx context.Context, c *Client, id string) (*AccessCredential, error) {
	path := fmt.Sprintf("%s/kv/%s", accessCredentialsEndpoint, id)
	var cred AccessCredential
	err := c.doRequest(ctx, http.MethodGet, path, nil, &cred)
	if err != nil {
		return nil, err
	}
	return &cred, nil
}

func UpdatePlaintextAccessCredential(ctx context.Context, c *Client, id string, input *UpdatePlaintextAccessCredentialInput) (*AccessCredential, error) {
	path := fmt.Sprintf("%s/plaintext/%s", accessCredentialsEndpoint, id)
	var result AccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func UpdateKVAccessCredential(ctx context.Context, c *Client, id string, input *UpdateKVAccessCredentialInput) (*AccessCredential, error) {
	path := fmt.Sprintf("%s/kv/%s", accessCredentialsEndpoint, id)
	var result AccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func DeleteAccessCredential(ctx context.Context, c *Client, id string) error {
	path := fmt.Sprintf("%s/%s", accessCredentialsEndpoint, id)
	err := c.doRequest(ctx, http.MethodDelete, path, nil, nil)
	if err != nil {
		return err
	}
	return nil
}

// Tag is a key/value tag on an access credential or access policy; an empty
// value is a key-only tag.
type Tag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
