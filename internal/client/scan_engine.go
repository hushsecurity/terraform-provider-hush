package client

import (
	"context"
	"net/http"
)

type ScanEngine struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Name string `json:"name"`
}

type scanEngineListResponse struct {
	Items    []ScanEngine `json:"items"`
	NextPage *string      `json:"next_page"`
}

func ListScanEngines(ctx context.Context, c *Client) ([]ScanEngine, error) {
	return collectPages(func(cursor string) ([]ScanEngine, *string, error) {
		var resp scanEngineListResponse
		if err := c.doRequest(ctx, http.MethodGet, withCursor("/v1/scan_engines", cursor), nil, &resp); err != nil {
			return nil, nil, err
		}
		return resp.Items, resp.NextPage, nil
	})
}
