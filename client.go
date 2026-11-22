// Package porkbun provides a Go client for the Porkbun API v3.
//
// The Porkbun API allows you to manage domains, DNS records, DNSSEC DS records,
// glue records, SSL certificates, and pricing programmatically.
package porkbun

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// DefaultBaseURL is the default Porkbun API endpoint.
	DefaultBaseURL = "https://api.porkbun.com/api/json/v3"

	// IPv4BaseURL is the IPv4-only API endpoint.
	IPv4BaseURL = "https://api-ipv4.porkbun.com/api/json/v3"

	// DefaultMaxResponseBytes bounds response body reads when Client.MaxResponseBytes <= 0 (16 MiB).
	DefaultMaxResponseBytes int64 = 16 << 20

	maxErrorBodyBytes = 512
)

// ValidationError is a constant-allocatable client input or transport validation error.
type ValidationError string

func (e ValidationError) Error() string { return string(e) }

const (
	ErrNilRequest       ValidationError = "porkbun: nil request"
	ErrEmptyDomain      ValidationError = "porkbun: empty domain"
	ErrEmptyIdentifier  ValidationError = "porkbun: empty identifier"
	ErrInvalidSegment   ValidationError = "porkbun: invalid dot-segment in URL path parameter"
	ErrResponseTooLarge ValidationError = "porkbun: response body exceeds maximum allowed size"
)

// Client is a Porkbun API client.
type Client struct {
	// APIKey is your Porkbun API key.
	APIKey string

	// SecretAPIKey is your Porkbun secret API key.
	SecretAPIKey string

	// BaseURL is the API base URL. Defaults to DefaultBaseURL when empty.
	BaseURL string

	// HTTPClient is the HTTP client used for requests. Defaults to http.DefaultClient when nil.
	HTTPClient *http.Client

	// MaxResponseBytes caps HTTP response reads. Defaults to DefaultMaxResponseBytes when <= 0.
	MaxResponseBytes int64
}

// NewClient creates a new Porkbun API client with the given credentials.
func NewClient(apiKey, secretAPIKey string) *Client {
	return &Client{
		APIKey:           apiKey,
		SecretAPIKey:     secretAPIKey,
		BaseURL:          DefaultBaseURL,
		HTTPClient:       &http.Client{Timeout: 30 * time.Second},
		MaxResponseBytes: DefaultMaxResponseBytes,
	}
}

// baseResponse is the base response structure returned by all API calls.
type baseResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// statusCarrier is implemented by response structs that carry Porkbun's top-level status field.
type statusCarrier interface {
	apiStatus() string
}

// Error represents a Porkbun API or HTTP error.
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

func escapeDomain(domain string) (string, error) {
	trimmed := strings.TrimSpace(domain)
	if trimmed == "" || trimmed == "." {
		return "", ErrEmptyDomain
	}
	d := strings.TrimSuffix(trimmed, ".")
	if d == "" {
		return "", ErrEmptyDomain
	}
	if d == "." || d == ".." || strings.HasSuffix(d, ".") {
		return "", ErrInvalidSegment
	}
	return url.PathEscape(d), nil
}

func escapeRequiredSegment(seg string) (string, error) {
	if seg == "" {
		return "", ErrEmptyIdentifier
	}
	if seg == "." || seg == ".." {
		return "", ErrInvalidSegment
	}
	return url.PathEscape(seg), nil
}

func escapeOptionalSegment(seg string) (string, error) {
	if seg == "" {
		return "", nil
	}
	if seg == "." || seg == ".." {
		return "", ErrInvalidSegment
	}
	return url.PathEscape(seg), nil
}

func unmarshalMapOrEmptyArray[V any](raw json.RawMessage) (map[string]V, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	if trimmed[0] == '[' {
		var arr []json.RawMessage
		if err := json.Unmarshal(trimmed, &arr); err != nil {
			return nil, err
		}
		if len(arr) != 0 {
			return nil, fmt.Errorf("porkbun: expected JSON object or empty array, got %d-element array", len(arr))
		}
		return map[string]V{}, nil
	}
	var out map[string]V
	if err := json.Unmarshal(trimmed, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func unmarshalStringOrInt(raw json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "", nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return "", err
		}
		return s, nil
	}
	var n int64
	if err := json.Unmarshal(trimmed, &n); err != nil {
		return "", err
	}
	return strconv.FormatInt(n, 10), nil
}

func unmarshalIntOrString(raw json.RawMessage) (int, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0, nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return 0, err
		}
		if s == "" {
			return 0, nil
		}
		return strconv.Atoi(s)
	}
	var n int
	if err := json.Unmarshal(trimmed, &n); err != nil {
		return 0, err
	}
	return n, nil
}

func formatTruncatedBody(raw []byte) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) <= maxErrorBodyBytes {
		return strings.ToValidUTF8(string(trimmed), "\uFFFD")
	}
	cut := trimmed[:maxErrorBodyBytes]
	for n := 1; n < utf8.UTFMax && n <= len(cut); n++ {
		idx := len(cut) - n
		if utf8.RuneStart(cut[idx]) {
			if !utf8.FullRune(cut[idx:]) {
				cut = cut[:idx]
			}
			break
		}
	}
	return strings.ToValidUTF8(string(cut), "\uFFFD") + "..."
}

// do performs an HTTP request to the Porkbun API.
func (c *Client) do(ctx context.Context, endpoint string, reqBody, respBody any) error {
	baseURL := strings.TrimSpace(c.BaseURL)
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")
	reqURL := baseURL + endpoint

	var body io.Reader
	if reqBody != nil {
		data, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("marshaling request: %w", err)
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, body)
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

	maxBytes := c.MaxResponseBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxResponseBytes
	}
	var respData []byte
	if maxBytes == math.MaxInt64 {
		respData, err = io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("reading response: %w", err)
		}
	} else {
		respData, err = io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
		if err != nil {
			return fmt.Errorf("reading response: %w", err)
		}
		if int64(len(respData)) > maxBytes {
			return ErrResponseTooLarge
		}
	}

	// Check for non-200 HTTP errors.
	if resp.StatusCode != http.StatusOK {
		var baseResp baseResponse
		if err := json.Unmarshal(respData, &baseResp); err == nil && (baseResp.Message != "" || baseResp.Status != "") {
			st := baseResp.Status
			if st == "" {
				st = "ERROR"
			}
			return &Error{
				StatusCode: resp.StatusCode,
				Status:     st,
				Message:    baseResp.Message,
			}
		}
		return &Error{
			StatusCode: resp.StatusCode,
			Status:     "ERROR",
			Message:    fmt.Sprintf("HTTP %d: %s", resp.StatusCode, formatTruncatedBody(respData)),
		}
	}

	if respBody == nil {
		var baseResp baseResponse
		if err := json.Unmarshal(respData, &baseResp); err != nil {
			return fmt.Errorf("unmarshaling response: %w", err)
		}
		if baseResp.Status == "ERROR" {
			return &Error{
				StatusCode: resp.StatusCode,
				Status:     baseResp.Status,
				Message:    baseResp.Message,
			}
		}
		return nil
	}

	// Single-pass happy path: unmarshal directly into respBody once.
	if err := json.Unmarshal(respData, respBody); err != nil {
		var baseResp baseResponse
		if berr := json.Unmarshal(respData, &baseResp); berr == nil && baseResp.Status == "ERROR" {
			return &Error{
				StatusCode: resp.StatusCode,
				Status:     baseResp.Status,
				Message:    baseResp.Message,
			}
		}
		return fmt.Errorf("unmarshaling response: %w", err)
	}

	if sc, ok := respBody.(statusCarrier); ok {
		if sc.apiStatus() != "ERROR" {
			return nil
		}
		var baseResp baseResponse
		_ = json.Unmarshal(respData, &baseResp)
		return &Error{
			StatusCode: resp.StatusCode,
			Status:     "ERROR",
			Message:    baseResp.Message,
		}
	}

	var baseResp baseResponse
	if err := json.Unmarshal(respData, &baseResp); err == nil && baseResp.Status == "ERROR" {
		return &Error{
			StatusCode: resp.StatusCode,
			Status:     baseResp.Status,
			Message:    baseResp.Message,
		}
	}
	return nil
}

// withAuth creates a request map with authentication fields and additional fields.
func (c *Client) withAuth(fields map[string]any) map[string]any {
	result := make(map[string]any, len(fields)+2)
	for k, v := range fields {
		result[k] = v
	}
	result["apikey"] = c.APIKey
	result["secretapikey"] = c.SecretAPIKey
	return result
}

// authOnly returns a request with only authentication fields.
func (c *Client) authOnly() map[string]any {
	return map[string]any{
		"apikey":       c.APIKey,
		"secretapikey": c.SecretAPIKey,
	}
}
