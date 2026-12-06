package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const defaultBaseURL = "https://api.us.hush-security.com/"

type Token struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

type Client struct {
	BaseURL           string
	ClientID          string
	ClientSecret      string
	Token             *Token
	TokenCreationTime int64
	httpClient        *http.Client
	mu                sync.RWMutex // Protect token refresh
}

func NewClient(ctx context.Context, clientID, clientSecret, baseURL string) (*Client, error) {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	client := &Client{
		BaseURL:      baseURL,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		httpClient:   http.DefaultClient,
	}

	// Get initial token
	if err := client.refreshToken(ctx); err != nil {
		return nil, err
	}

	return client, nil
}

func (c *Client) refreshToken(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	data := url.Values{}
	data.Set("grant_type", "client_credentials")

	authURL := c.BaseURL + "/v1/oauth/token"
	req, err := http.NewRequestWithContext(ctx, "POST", authURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to build auth request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(c.ClientID, c.ClientSecret)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("auth request failed: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Ignore close error
	}()

	if resp.StatusCode != http.StatusOK {
		return ParseErrorResponse(resp, "POST", authURL)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read auth response: %w", err)
	}

	var token Token
	if err := json.Unmarshal(bodyBytes, &token); err != nil {
		return fmt.Errorf("auth decode failed: %w", err)
	}
	if token.AccessToken == "" {
		return fmt.Errorf("auth succeeded but access_token is empty")
	}

	c.Token = &token
	c.TokenCreationTime = time.Now().Unix()
	return nil
}

func (c *Client) doRequest(ctx context.Context, method, path string, body any, result any) error {
	var bodyReader io.Reader
	contentType := ""
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(buf)
		contentType = "application/json"
	}
	return c.do(ctx, method, path, contentType, bodyReader, result)
}

// doUpload sends data as the multipart form field `field`.
func (c *Client) doUpload(ctx context.Context, method, path, field, filename string, data []byte, result any) error {
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile(field, filename)
	if err != nil {
		return fmt.Errorf("build upload: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return fmt.Errorf("build upload: %w", err)
	}
	if err := form.Close(); err != nil {
		return fmt.Errorf("build upload: %w", err)
	}
	return c.do(ctx, method, path, form.FormDataContentType(), bytes.NewReader(buf.Bytes()), result)
}

func (c *Client) do(ctx context.Context, method, path, contentType string, body io.Reader, result any) error {
	// Check if token needs refresh (refresh if expiring within 30 seconds)
	now := time.Now().Unix()
	c.mu.RLock()
	needsRefresh := c.Token == nil || c.TokenCreationTime+c.Token.ExpiresIn-now < 30
	c.mu.RUnlock()

	if needsRefresh {
		if err := c.refreshToken(ctx); err != nil {
			return fmt.Errorf("token refresh failed: %w", err)
		}
	}

	fullURL := c.BaseURL + path
	req, err := http.NewRequestWithContext(ctx, method, fullURL, body)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	c.mu.RLock()
	accessToken := c.Token.AccessToken
	c.mu.RUnlock()

	req.Header.Set("Authorization", "Bearer "+accessToken)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close() // Ignore close error
	}()

	if resp.StatusCode >= 400 {
		return ParseErrorResponse(resp, method, fullURL)
	}

	if result != nil {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("read response: %w", err)
		}

		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("unmarshal response: %w", err)
		}
	}
	return nil
}
