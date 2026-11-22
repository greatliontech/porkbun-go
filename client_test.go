package porkbun

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNewClient(t *testing.T) {
	client := NewClient("api-key", "secret-key")

	if client.APIKey != "api-key" {
		t.Errorf("expected APIKey to be 'api-key', got %q", client.APIKey)
	}
	if client.SecretAPIKey != "secret-key" {
		t.Errorf("expected SecretAPIKey to be 'secret-key', got %q", client.SecretAPIKey)
	}
	if client.BaseURL != DefaultBaseURL {
		t.Errorf("expected BaseURL to be %q, got %q", DefaultBaseURL, client.BaseURL)
	}
	if client.HTTPClient == nil {
		t.Error("expected HTTPClient to be non-nil")
	}
}

func TestPing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST request, got %s", r.Method)
		}
		if r.URL.Path != "/ping" {
			t.Errorf("expected path /ping, got %s", r.URL.Path)
		}

		var req map[string]string
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		if req["apikey"] != "test-api-key" {
			t.Errorf("expected apikey 'test-api-key', got %q", req["apikey"])
		}
		if req["secretapikey"] != "test-secret-key" {
			t.Errorf("expected secretapikey 'test-secret-key', got %q", req["secretapikey"])
		}

		resp := PingResponse{
			Status: "SUCCESS",
			YourIP: "192.168.1.1",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", "test-secret-key")
	client.BaseURL = server.URL

	resp, err := client.Ping(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != "SUCCESS" {
		t.Errorf("expected status 'SUCCESS', got %q", resp.Status)
	}
	if resp.YourIP != "192.168.1.1" {
		t.Errorf("expected YourIP '192.168.1.1', got %q", resp.YourIP)
	}
}

func TestGetPricing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pricing/get" {
			t.Errorf("expected path /pricing/get, got %s", r.URL.Path)
		}

		resp := PricingResponse{
			Status: "SUCCESS",
			Pricing: map[string]TLDPricing{
				"com": {
					Registration: "9.68",
					Renewal:      "9.68",
					Transfer:     "9.68",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", "test-secret-key")
	client.BaseURL = server.URL

	resp, err := client.GetPricing(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != "SUCCESS" {
		t.Errorf("expected status 'SUCCESS', got %q", resp.Status)
	}
	if len(resp.Pricing) != 1 {
		t.Errorf("expected 1 TLD, got %d", len(resp.Pricing))
	}
	if com, ok := resp.Pricing["com"]; !ok {
		t.Error("expected 'com' TLD in pricing")
	} else if com.Registration != "9.68" {
		t.Errorf("expected registration price '9.68', got %q", com.Registration)
	}
}

func TestListDomains(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/listAll" {
			t.Errorf("expected path /domain/listAll, got %s", r.URL.Path)
		}

		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		if req["includeLabels"] != "yes" {
			t.Errorf("expected includeLabels 'yes', got %v", req["includeLabels"])
		}

		resp := ListDomainsResponse{
			Status: "SUCCESS",
			Domains: []Domain{
				{
					Domain:     "example.com",
					Status:     "ACTIVE",
					TLD:        "com",
					CreateDate: "2020-01-01 00:00:00",
					ExpireDate: "2025-01-01 00:00:00",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", "test-secret-key")
	client.BaseURL = server.URL

	resp, err := client.ListDomains(context.Background(), &ListDomainsOptions{
		IncludeLabels: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != "SUCCESS" {
		t.Errorf("expected status 'SUCCESS', got %q", resp.Status)
	}
	if len(resp.Domains) != 1 {
		t.Fatalf("expected 1 domain, got %d", len(resp.Domains))
	}
	if resp.Domains[0].Domain != "example.com" {
		t.Errorf("expected domain 'example.com', got %q", resp.Domains[0].Domain)
	}
}

func TestCreateDNSRecord(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/create/example.com" {
			t.Errorf("expected path /dns/create/example.com, got %s", r.URL.Path)
		}

		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		if req["type"] != "A" {
			t.Errorf("expected type 'A', got %v", req["type"])
		}
		if req["content"] != "1.2.3.4" {
			t.Errorf("expected content '1.2.3.4', got %v", req["content"])
		}
		if req["name"] != "www" {
			t.Errorf("expected name 'www', got %v", req["name"])
		}

		resp := CreateDNSRecordResponse{
			Status: "SUCCESS",
			ID:     "123456",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", "test-secret-key")
	client.BaseURL = server.URL

	resp, err := client.CreateDNSRecord(context.Background(), "example.com", &CreateDNSRecordRequest{
		Name:    "www",
		Type:    RecordTypeA,
		Content: "1.2.3.4",
		TTL:     600,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != "SUCCESS" {
		t.Errorf("expected status 'SUCCESS', got %q", resp.Status)
	}
	if resp.ID != "123456" {
		t.Errorf("expected ID '123456', got %q", resp.ID)
	}
}

func TestRetrieveDNSRecords(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/retrieve/example.com" {
			t.Errorf("expected path /dns/retrieve/example.com, got %s", r.URL.Path)
		}

		resp := RetrieveDNSRecordsResponse{
			Status: "SUCCESS",
			Records: []DNSRecord{
				{
					ID:      "123",
					Name:    "example.com",
					Type:    "A",
					Content: "1.2.3.4",
					TTL:     "600",
					Prio:    "0",
				},
				{
					ID:      "124",
					Name:    "www.example.com",
					Type:    "A",
					Content: "1.2.3.4",
					TTL:     "600",
					Prio:    "0",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", "test-secret-key")
	client.BaseURL = server.URL

	resp, err := client.RetrieveDNSRecords(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != "SUCCESS" {
		t.Errorf("expected status 'SUCCESS', got %q", resp.Status)
	}
	if len(resp.Records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(resp.Records))
	}
}

func TestDeleteDNSRecord(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/delete/example.com/123456" {
			t.Errorf("expected path /dns/delete/example.com/123456, got %s", r.URL.Path)
		}

		resp := DeleteDNSRecordResponse{
			Status: "SUCCESS",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", "test-secret-key")
	client.BaseURL = server.URL

	resp, err := client.DeleteDNSRecord(context.Background(), "example.com", "123456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != "SUCCESS" {
		t.Errorf("expected status 'SUCCESS', got %q", resp.Status)
	}
}

func TestErrorHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]string{
			"status":  "ERROR",
			"message": "Invalid API key",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("invalid-key", "invalid-secret")
	client.BaseURL = server.URL

	_, err := client.Ping(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	apiErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T", err)
	}

	if apiErr.Status != "ERROR" {
		t.Errorf("expected status 'ERROR', got %q", apiErr.Status)
	}
	if apiErr.Message != "Invalid API key" {
		t.Errorf("expected message 'Invalid API key', got %q", apiErr.Message)
	}
}

func TestHTTPErrorHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()

	client := NewClient("test-key", "test-secret")
	client.BaseURL = server.URL

	_, err := client.Ping(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	apiErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T", err)
	}

	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected status code 500, got %d", apiErr.StatusCode)
	}
}

func TestRetrieveSSLBundle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ssl/retrieve/example.com" {
			t.Errorf("expected path /ssl/retrieve/example.com, got %s", r.URL.Path)
		}

		resp := SSLBundleResponse{
			Status:           "SUCCESS",
			CertificateChain: "-----BEGIN CERTIFICATE-----\nMIIC...\n-----END CERTIFICATE-----\n",
			PrivateKey:       "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----\n",
			PublicKey:        "-----BEGIN PUBLIC KEY-----\nMIIB...\n-----END PUBLIC KEY-----\n",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", "test-secret-key")
	client.BaseURL = server.URL

	resp, err := client.RetrieveSSLBundle(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != "SUCCESS" {
		t.Errorf("expected status 'SUCCESS', got %q", resp.Status)
	}
	if resp.CertificateChain == "" {
		t.Error("expected non-empty certificate chain")
	}
	if resp.PrivateKey == "" {
		t.Error("expected non-empty private key")
	}
	if resp.PublicKey == "" {
		t.Error("expected non-empty public key")
	}
}

func TestGetNameServers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/getNs/example.com" {
			t.Errorf("expected path /domain/getNs/example.com, got %s", r.URL.Path)
		}

		resp := GetNameServersResponse{
			Status: "SUCCESS",
			NameServers: []string{
				"ns1.porkbun.com",
				"ns2.porkbun.com",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", "test-secret-key")
	client.BaseURL = server.URL

	resp, err := client.GetNameServers(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != "SUCCESS" {
		t.Errorf("expected status 'SUCCESS', got %q", resp.Status)
	}
	if len(resp.NameServers) != 2 {
		t.Errorf("expected 2 nameservers, got %d", len(resp.NameServers))
	}
}

func TestUpdateNameServers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/domain/updateNs/example.com" {
			t.Errorf("expected path /domain/updateNs/example.com, got %s", r.URL.Path)
		}

		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		ns, ok := req["ns"].([]any)
		if !ok || len(ns) != 2 {
			t.Errorf("expected 2 nameservers, got %v", req["ns"])
		}

		resp := UpdateNameServersResponse{
			Status: "SUCCESS",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient("test-api-key", "test-secret-key")
	client.BaseURL = server.URL

	resp, err := client.UpdateNameServers(context.Background(), "example.com", []string{"ns1.example.com", "ns2.example.com"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != "SUCCESS" {
		t.Errorf("expected status 'SUCCESS', got %q", resp.Status)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDNSSECOmitemptyAndEmptyArrayUnmarshaling(t *testing.T) {
	ctx := context.Background()

	var capturedBody map[string]any
	mode := "empty-array"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/dns/createDnssecRecord/example.com":
			if err := json.NewDecoder(r.Body).Decode(&capturedBody); err != nil {
				t.Fatalf("decode createDnssecRecord: %v", err)
			}
			_, _ = w.Write([]byte(`{"status":"SUCCESS"}`))
		case r.URL.Path == "/dns/getDnssecRecords/example.com":
			switch mode {
			case "empty-array":
				_, _ = w.Write([]byte(`{"status":"SUCCESS","records":[]}`))
			case "empty-object":
				_, _ = w.Write([]byte(`{"status":"SUCCESS","records":{}}`))
			case "populated":
				_, _ = w.Write([]byte(`{"status":"SUCCESS","records":{"1":{"keyTag":"12345","alg":"15","digestType":"2","digest":"ABCDEF"}}}`))
			case "non-empty-array":
				_, _ = w.Write([]byte(`{"status":"SUCCESS","records":[1,2]}`))
			case "api-error-with-array":
				_, _ = w.Write([]byte(`{"status":"ERROR","message":"DNSSEC not supported","records":"bad"}`))
			}
		case r.URL.Path == "/dns/deleteDnssecRecord/example.com/12345":
			_, _ = w.Write([]byte(`{"status":"SUCCESS"}`))
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	cli := NewClient("pk1_key", "sk1_secret")
	cli.BaseURL = server.URL + "/" // trailing slash must be normalized

	// 1. CreateDNSSECRecord with trailing-dot FQDN, KeyTag "0", and empty optional fields omits maxSigLife & keyData* while sending required fields!
	if _, err := cli.CreateDNSSECRecord(ctx, "example.com.", &CreateDNSSECRecordRequest{
		KeyTag:     "0",
		Alg:        "15",
		DigestType: "2",
		Digest:     "ABCDEF",
	}); err != nil {
		t.Fatalf("CreateDNSSECRecord(minimal): %v", err)
	}
	if capturedBody["apikey"] != "pk1_key" || capturedBody["secretapikey"] != "sk1_secret" ||
		capturedBody["keyTag"] != "0" || capturedBody["alg"] != "15" ||
		capturedBody["digestType"] != "2" || capturedBody["digest"] != "ABCDEF" {
		t.Fatalf("missing or wrong required fields in payload: %v", capturedBody)
	}
	for _, omitted := range []string{"maxSigLife", "keyDataFlags", "keyDataProtocol", "keyDataAlgo", "keyDataPubKey"} {
		if _, present := capturedBody[omitted]; present {
			t.Fatalf("expected optional field %q to be omitted when empty, got %v", omitted, capturedBody)
		}
	}

	// Non-empty optional fields are preserved.
	capturedBody = nil
	if _, err := cli.CreateDNSSECRecord(ctx, "example.com", &CreateDNSSECRecordRequest{
		KeyTag:          "12345",
		Alg:             "15",
		DigestType:      "2",
		Digest:          "ABCDEF",
		MaxSigLife:      "86400",
		KeyDataFlags:    "257",
		KeyDataProtocol: "3",
		KeyDataAlgo:     "15",
		KeyDataPubKey:   "BASE64PUBKEY==",
	}); err != nil {
		t.Fatalf("CreateDNSSECRecord(full): %v", err)
	}
	if capturedBody["keyDataPubKey"] != "BASE64PUBKEY==" || capturedBody["maxSigLife"] != "86400" {
		t.Fatalf("expected populated optional fields in payload, got %v", capturedBody)
	}

	// 2. GetDNSSECRecords handles PHP `[]`, `{}`, populated object, rejects non-empty array, and surfaces API ERROR!
	gotArr, err := cli.GetDNSSECRecords(ctx, "example.com.")
	if err != nil || len(gotArr.Records) != 0 {
		t.Fatalf("GetDNSSECRecords(empty-array): got (%+v, %v)", gotArr, err)
	}

	mode = "empty-object"
	gotObj, err := cli.GetDNSSECRecords(ctx, "example.com")
	if err != nil || len(gotObj.Records) != 0 {
		t.Fatalf("GetDNSSECRecords(empty-object): got (%+v, %v)", gotObj, err)
	}

	mode = "populated"
	gotPop, err := cli.GetDNSSECRecords(ctx, "example.com")
	if err != nil || len(gotPop.Records) != 1 || gotPop.Records["1"].KeyTag != "12345" {
		t.Fatalf("GetDNSSECRecords(populated): got (%+v, %v)", gotPop, err)
	}

	mode = "non-empty-array"
	if _, err := cli.GetDNSSECRecords(ctx, "example.com"); err == nil {
		t.Fatal("expected error for malformed non-empty array in records")
	}

	mode = "api-error-with-array"
	_, err = cli.GetDNSSECRecords(ctx, "example.com")
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Message != "DNSSEC not supported" {
		t.Fatalf("expected *Error with 'DNSSEC not supported', got %v", err)
	}

	// 3. DeleteDNSSECRecord
	if _, err := cli.DeleteDNSSECRecord(ctx, "example.com.", "12345"); err != nil {
		t.Fatalf("DeleteDNSSECRecord: %v", err)
	}
}

func TestPathEscapingNilGuardsDefaultBaseURLAndBoundedReads(t *testing.T) {
	ctx := context.Background()

	// 1. Zero-initialized Client with empty BaseURL falls back to DefaultBaseURL!
	var gotURL string
	zeroCli := &Client{
		APIKey:       "k",
		SecretAPIKey: "s",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotURL = r.URL.String()
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"status":"SUCCESS","yourIp":"198.51.100.1"}`)),
				}, nil
			}),
		},
	}
	if _, err := zeroCli.Ping(ctx); err != nil {
		t.Fatalf("Ping with empty BaseURL: %v", err)
	}
	if gotURL != DefaultBaseURL+"/ping" {
		t.Fatalf("expected %q, got %q", DefaultBaseURL+"/ping", gotURL)
	}

	// 2. Path traversal / query injection in domain, recordID, keyTag, and subdomain is escaped!
	var gotEscapedPath, gotRawQuery string
	escCli := &Client{
		BaseURL: "https://example.invalid/api/json/v3",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotEscapedPath = r.URL.EscapedPath()
				gotRawQuery = r.URL.RawQuery
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"status":"SUCCESS"}`)),
				}, nil
			}),
		},
	}
	if _, err := escCli.DeleteDNSSECRecord(ctx, "evil/../../domain?x=1", "tag/with?slash#frag"); err != nil {
		t.Fatalf("DeleteDNSSECRecord(escaped): %v", err)
	}
	if gotRawQuery != "" {
		t.Fatalf("query string injection leaked: %q", gotRawQuery)
	}
	if !strings.HasPrefix(gotEscapedPath, "/api/json/v3/dns/deleteDnssecRecord/") || strings.Contains(gotEscapedPath, "/../") {
		t.Fatalf("path traversal was not escaped: %q", gotEscapedPath)
	}

	// 3. Nil request guards and empty identifier rejections!
	if _, err := escCli.CreateDNSSECRecord(ctx, "example.com", nil); !errors.Is(err, ErrNilRequest) {
		t.Fatalf("CreateDNSSECRecord(nil): got %v, want ErrNilRequest", err)
	}
	if _, err := escCli.CreateDNSRecord(ctx, "example.com", nil); !errors.Is(err, ErrNilRequest) {
		t.Fatalf("CreateDNSRecord(nil): got %v, want ErrNilRequest", err)
	}
	if _, err := escCli.EditDNSRecord(ctx, "example.com", "1", nil); !errors.Is(err, ErrNilRequest) {
		t.Fatalf("EditDNSRecord(nil): got %v, want ErrNilRequest", err)
	}
	if _, err := escCli.EditDNSRecordByNameType(ctx, "example.com", RecordTypeA, "www", nil); !errors.Is(err, ErrNilRequest) {
		t.Fatalf("EditDNSRecordByNameType(nil): got %v, want ErrNilRequest", err)
	}
	if _, err := escCli.AddURLForward(ctx, "example.com", nil); !errors.Is(err, ErrNilRequest) {
		t.Fatalf("AddURLForward(nil): got %v, want ErrNilRequest", err)
	}
	if _, err := escCli.CreateDomain(ctx, "example.com", nil); !errors.Is(err, ErrNilRequest) {
		t.Fatalf("CreateDomain(nil): got %v, want ErrNilRequest", err)
	}
	if _, err := escCli.GetDNSSECRecords(ctx, "."); !errors.Is(err, ErrEmptyDomain) {
		t.Fatalf("GetDNSSECRecords('.'): got %v, want ErrEmptyDomain", err)
	}
	if _, err := escCli.DeleteDNSSECRecord(ctx, "example.com", ""); !errors.Is(err, ErrEmptyIdentifier) {
		t.Fatalf("DeleteDNSSECRecord(empty keyTag): got %v, want ErrEmptyIdentifier", err)
	}
	if _, err := escCli.CreateGlueRecord(ctx, "example.com", "", []string{"192.0.2.1"}); !errors.Is(err, ErrEmptyIdentifier) {
		t.Fatalf("CreateGlueRecord(empty subdomain): got %v, want ErrEmptyIdentifier", err)
	}

	// 4. Bounded response reads: exact boundary len==64 succeeds, len==65 fails with ErrResponseTooLarge, and MaxInt64 does not overflow!
	exactBody := `{"status":"SUCCESS","yourIp":"198.51.100.1","pad":"123456789012"}`
	if len(exactBody) != 65 {
		t.Fatalf("test setup: len(exactBody)=%d, want 65", len(exactBody))
	}
	exact64 := exactBody[:62] + `"}`
	if len(exact64) != 64 {
		t.Fatalf("test setup: len(exact64)=%d, want 64", len(exact64))
	}

	serveLen := exact64
	boundedCli := &Client{
		BaseURL:          "https://example.invalid/api/json/v3",
		MaxResponseBytes: 64,
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(serveLen)),
				}, nil
			}),
		},
	}
	if _, err := boundedCli.Ping(ctx); err != nil {
		t.Fatalf("expected exact 64-byte response to succeed at MaxResponseBytes=64, got %v", err)
	}
	serveLen = exactBody // 65 bytes
	if _, err := boundedCli.Ping(ctx); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("expected 65-byte response to fail with ErrResponseTooLarge at MaxResponseBytes=64, got %v", err)
	}
	boundedCli.MaxResponseBytes = math.MaxInt64
	if _, err := boundedCli.Ping(ctx); err != nil {
		t.Fatalf("expected MaxResponseBytes=math.MaxInt64 to succeed without overflow, got %v", err)
	}

	// 5. Dot-segment rejections (".", "..", "...", "example.com.."), wildcard "*", withAuth collision safety, numeric IDs, string/int Domain flags, and non-200 body truncation!
	for _, badDom := range []string{"", ".", "..", "...", "example.com.."} {
		if _, err := escCli.GetDNSSECRecords(ctx, badDom); err == nil {
			t.Fatalf("expected GetDNSSECRecords(%q) to fail", badDom)
		}
	}
	for _, badSeg := range []string{".", ".."} {
		if _, err := escCli.DeleteDNSRecord(ctx, "example.com", badSeg); !errors.Is(err, ErrInvalidSegment) {
			t.Fatalf("DeleteDNSRecord(%q): got %v, want ErrInvalidSegment", badSeg, err)
		}
		if _, err := escCli.DeleteDNSRecordByNameType(ctx, "example.com", RecordTypeA, badSeg); !errors.Is(err, ErrInvalidSegment) {
			t.Fatalf("DeleteDNSRecordByNameType(%q): got %v, want ErrInvalidSegment", badSeg, err)
		}
	}
	if _, err := escCli.RetrieveDNSRecordsByNameType(ctx, "example.com", RecordTypeA, "*"); err != nil {
		t.Fatalf("RetrieveDNSRecordsByNameType('*'): %v", err)
	}
	if !strings.HasSuffix(gotEscapedPath, "/example.com/A/%2A") {
		t.Fatalf("unexpected wildcard path: %q", gotEscapedPath)
	}

	authMap := escCli.withAuth(map[string]any{"apikey": "attacker", "secretapikey": "attacker"})
	cliWithCreds := NewClient("real-k", "real-s")
	authMap = cliWithCreds.withAuth(map[string]any{"apikey": "attacker", "secretapikey": "attacker"})
	if authMap["apikey"] != "real-k" || authMap["secretapikey"] != "real-s" {
		t.Fatalf("withAuth failed to override collided auth keys: %v", authMap)
	}

	var nilGlue *GetGlueRecordsResponse
	if nilGlue.ParsedGlueRecords() != nil {
		t.Fatal("expected nil ParsedGlueRecords on nil receiver")
	}

	// Numeric CreateDNSRecordResponse.ID & mixed string/int Domain flags & truncated 502 error body!
	liveQuirksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dns/create/example.com":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","id":302181389}`))
		case "/domain/listAll":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","domains":[` +
				`{"domain":"str.example","status":"ACTIVE","tld":"example","securityLock":"1","whoisPrivacy":"1","autoRenew":"1","notLocal":"0"},` +
				`{"domain":"int.example","status":"ACTIVE","tld":"example","securityLock":1,"whoisPrivacy":0,"autoRenew":1,"notLocal":1}` +
				`]}`))
		case "/dns/getDnssecRecords/example.com":
			_, _ = w.Write([]byte(`{"status":"SUCCESS","records":null}`))
		case "/ping":
			w.WriteHeader(http.StatusBadGateway)
			// Place a 3-byte UTF-8 rune ('€' = 0xE2 0x82 0xAC) straddling byte 512 + invalid raw byte 0xFF!
			buf := append(bytes.Repeat([]byte("X"), 510), 0xFF)
			buf = append(buf, []byte("€")...)
			buf = append(buf, bytes.Repeat([]byte("Y"), 200)...)
			_, _ = w.Write(buf)
		}
	}))
	defer liveQuirksSrv.Close()
	qCli := NewClient("k", "s")
	qCli.BaseURL = liveQuirksSrv.URL

	crResp, err := qCli.CreateDNSRecord(ctx, "example.com", &CreateDNSRecordRequest{Type: RecordTypeA, Content: "192.0.2.1"})
	if err != nil || crResp.ID != "302181389" {
		t.Fatalf("CreateDNSRecord numeric ID: got (%+v, %v)", crResp, err)
	}
	domResp, err := qCli.ListDomains(ctx, nil)
	if err != nil || len(domResp.Domains) != 2 ||
		domResp.Domains[0].AutoRenew != 1 || domResp.Domains[0].SecurityLock != "1" ||
		domResp.Domains[1].SecurityLock != "1" || domResp.Domains[1].NotLocal != 1 {
		t.Fatalf("ListDomains string/int flags: got (%+v, %v)", domResp, err)
	}
	nullDS, err := qCli.GetDNSSECRecords(ctx, "example.com")
	if err != nil || len(nullDS.Records) != 0 {
		t.Fatalf("GetDNSSECRecords(null): got (%+v, %v)", nullDS, err)
	}
	_, err = qCli.Ping(ctx)
	var gwErr *Error
	if !errors.As(err, &gwErr) || len(gwErr.Message) > 600 || !strings.HasSuffix(gwErr.Message, "...") || !utf8.ValidString(gwErr.Error()) {
		t.Fatalf("expected valid-UTF8 truncated 502 error message (<=600 bytes ending with '...'), got len=%d validUTF8=%v err=%v", len(gwErr.Message), utf8.ValidString(gwErr.Error()), err)
	}
}
