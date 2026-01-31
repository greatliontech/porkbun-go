package porkbun

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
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
