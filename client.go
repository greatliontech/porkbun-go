// Package porkbun provides a Go client for the Porkbun API v3.
//
// The Porkbun API allows you to manage domains, DNS records, SSL certificates,
// and more programmatically.
//
// Example usage:
//
//	client := porkbun.NewClient("your-api-key", "your-secret-api-key")
//
//	// Test connectivity
//	resp, err := client.Ping(context.Background())
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Your IP: %s\n", resp.YourIP)
//
//	// List all domains
//	domains, err := client.ListDomains(context.Background(), nil)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	for _, d := range domains.Domains {
//	    fmt.Printf("Domain: %s\n", d.Domain)
//	}
package porkbun

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// DefaultBaseURL is the default Porkbun API endpoint.
	DefaultBaseURL = "https://api.porkbun.com/api/json/v3"

	// IPv4BaseURL is the IPv4-only API endpoint.
	IPv4BaseURL = "https://api-ipv4.porkbun.com/api/json/v3"
)

// Client is a Porkbun API client.
type Client struct {
	// APIKey is your Porkbun API key.
	APIKey string

	// SecretAPIKey is your Porkbun secret API key.
	SecretAPIKey string

	// BaseURL is the API base URL. Defaults to DefaultBaseURL.
	BaseURL string

	// HTTPClient is the HTTP client used for requests. Defaults to http.DefaultClient.
	HTTPClient *http.Client
}

// NewClient creates a new Porkbun API client with the given credentials.
func NewClient(apiKey, secretAPIKey string) *Client {
	return &Client{
		APIKey:       apiKey,
		SecretAPIKey: secretAPIKey,
		BaseURL:      DefaultBaseURL,
		HTTPClient:   &http.Client{Timeout: 30 * time.Second},
	}
}

// authRequest contains the authentication fields required by all API calls.
type authRequest struct {
	APIKey       string `json:"apikey"`
	SecretAPIKey string `json:"secretapikey"`
}

// baseResponse is the base response structure returned by all API calls.
type baseResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// Error represents an API error.
type Error struct {
	StatusCode int
	Status     string
	Message    string
}

func (e *Error) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("porkbun: %s - %s", e.Status, e.Message)
	}
	return fmt.Sprintf("porkbun: %s", e.Status)
}

// do performs an HTTP request to the Porkbun API.
func (c *Client) do(ctx context.Context, endpoint string, reqBody, respBody any) error {
	url := c.BaseURL + endpoint

	var body io.Reader
	if reqBody != nil {
		data, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("marshaling request: %w", err)
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("performing request: %w", err)
	}
	defer resp.Body.Close()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	// Check for HTTP errors
	if resp.StatusCode != http.StatusOK {
		var baseResp baseResponse
		if err := json.Unmarshal(respData, &baseResp); err == nil && baseResp.Message != "" {
			return &Error{
				StatusCode: resp.StatusCode,
				Status:     baseResp.Status,
				Message:    baseResp.Message,
			}
		}
		return &Error{
			StatusCode: resp.StatusCode,
			Status:     "ERROR",
			Message:    fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(respData)),
		}
	}

	// Parse response
	if respBody != nil {
		if err := json.Unmarshal(respData, respBody); err != nil {
			return fmt.Errorf("unmarshaling response: %w", err)
		}
	}

	// Check for API-level errors
	var baseResp baseResponse
	if err := json.Unmarshal(respData, &baseResp); err == nil {
		if baseResp.Status == "ERROR" {
			return &Error{
				StatusCode: resp.StatusCode,
				Status:     baseResp.Status,
				Message:    baseResp.Message,
			}
		}
	}

	return nil
}

// withAuth creates a request map with authentication fields and additional fields.
func (c *Client) withAuth(fields map[string]any) map[string]any {
	result := map[string]any{
		"apikey":       c.APIKey,
		"secretapikey": c.SecretAPIKey,
	}
	for k, v := range fields {
		result[k] = v
	}
	return result
}

// authOnly returns a request with only authentication fields.
func (c *Client) authOnly() map[string]any {
	return map[string]any{
		"apikey":       c.APIKey,
		"secretapikey": c.SecretAPIKey,
	}
}
