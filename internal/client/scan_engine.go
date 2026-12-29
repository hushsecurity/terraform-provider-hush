package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// The types of scan engines the provider creates. The organization may have
// others, which the calls that take no type work with too.
const (
	ScanEngineTypeLua              = "lua"
	ScanEngineTypeGoogleDLP        = "google_dlp"
	ScanEngineTypeMicrosoftPurview = "microsoft_purview"
)

// The types of credential a Google DLP engine takes.
const (
	GCPAPIKey         = "gcp_api_key"
	GCPServiceAccount = "gcp_service_account"
	GCPIdentity       = "gcp_identity"
)

// The types of credential a Microsoft Purview engine takes.
const (
	EntraClientSecret = "entra_client_secret"
	EntraIdentity     = "entra_identity"
)

// ScanEngine is what every type of scan engine has.
type ScanEngine struct {
	ID            string   `json:"id"`
	Type          string   `json:"type"`
	Name          string   `json:"name"`
	DisplayName   string   `json:"display_name"`
	DeploymentIDs []string `json:"deployment_ids"`
	SupportsMask  bool     `json:"supports_mask"`
}

// Common gives generic code the shared part of any type that embeds it.
func (e ScanEngine) Common() ScanEngine { return e }

type LuaScanEngine struct {
	ScanEngine
	Config struct {
		Script string          `json:"script"`
		Params json.RawMessage `json:"params"`
	} `json:"config"`
	Auth *MCPAuth `json:"auth"`
}

type GoogleDLPScanEngine struct {
	ScanEngine
	Config struct {
		ProjectID       string   `json:"project_id"`
		InfoTypes       []string `json:"info_types"`
		Region          string   `json:"region"`
		InspectTemplate string   `json:"inspect_template"`
	} `json:"config"`
	Credential struct {
		Type string `json:"type"`
	} `json:"credential"`
}

type MicrosoftPurviewScanEngine struct {
	ScanEngine
	Config struct {
		TenantID     string `json:"tenant_id"`
		UserID       string `json:"user_id"`
		UseEntraUser bool   `json:"use_entra_user"`
	} `json:"config"`
	Credential struct {
		Type     string `json:"type"`
		ClientID string `json:"client_id"`
	} `json:"credential"`
}

const scanEnginesPath = "/v1/scan_engines"

func scanEnginePath(id string) string {
	return scanEnginesPath + "/" + url.PathEscape(id)
}

func CreateScanEngine[T any](ctx context.Context, c *Client, typ string, input map[string]any) (*T, error) {
	var out T
	if err := c.doRequest(ctx, http.MethodPost, scanEnginesPath+"/"+typ, input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTypedScanEngine answers 404 for an engine of another type.
func GetTypedScanEngine[T any](ctx context.Context, c *Client, id, typ string) (*T, error) {
	var out T
	if err := c.doRequest(ctx, http.MethodGet, scanEnginePath(id)+"/"+typ, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateTypedScanEngine changes the settings of the engine's type. The display
// name and the deployments are changed by UpdateScanEngine.
func UpdateTypedScanEngine(ctx context.Context, c *Client, id, typ string, changes map[string]any) error {
	return c.doRequest(ctx, http.MethodPatch, scanEnginePath(id)+"/"+typ, changes, nil)
}

func UpdateScanEngine(ctx context.Context, c *Client, id string, changes map[string]any) error {
	return c.doRequest(ctx, http.MethodPatch, scanEnginePath(id), changes, nil)
}

func GetScanEngine(ctx context.Context, c *Client, id string) (*ScanEngine, error) {
	var out ScanEngine
	if err := c.doRequest(ctx, http.MethodGet, scanEnginePath(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteScanEngine also removes the engine's scans from every application.
func DeleteScanEngine(ctx context.Context, c *Client, id string) error {
	return c.doRequest(ctx, http.MethodDelete, scanEnginePath(id), nil, nil)
}

type scanEngineListResponse struct {
	Items    []ScanEngine `json:"items"`
	NextPage *string      `json:"next_page"`
}

func ListScanEngines(ctx context.Context, c *Client) ([]ScanEngine, error) {
	return collectPages(func(cursor string) ([]ScanEngine, *string, error) {
		var resp scanEngineListResponse
		if err := c.doRequest(ctx, http.MethodGet, withCursor(scanEnginesPath, cursor), nil, &resp); err != nil {
			return nil, nil, err
		}
		return resp.Items, resp.NextPage, nil
	})
}
