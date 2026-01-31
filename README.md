# porkbun-go

Go client library for the [Porkbun API v3](https://porkbun.com/api/json/v3/documentation).

## Installation

```bash
go get github.com/greatliontech/porkbun-go
```

## Usage

```go
package main

import (
 "context"
 "fmt"
 "log"

 "github.com/greatliontech/porkbun-go"
)

func main() {
 client := porkbun.NewClient("your-api-key", "your-secret-api-key")

 // Test connectivity and get your IP
 resp, err := client.Ping(context.Background())
 if err != nil {
  log.Fatal(err)
 }
 fmt.Printf("Your IP: %s\n", resp.YourIP)
}
```

### DNS Records

```go
// Create an A record
resp, err := client.CreateDNSRecord(ctx, "example.com", &porkbun.CreateDNSRecordRequest{
 Name:    "www",
 Type:    porkbun.RecordTypeA,
 Content: "1.2.3.4",
 TTL:     600,
})

// List all records
records, err := client.RetrieveDNSRecords(ctx, "example.com")

// Edit a record
client.EditDNSRecord(ctx, "example.com", "record-id", &porkbun.EditDNSRecordRequest{
 Type:    porkbun.RecordTypeA,
 Content: "5.6.7.8",
})

// Delete a record
client.DeleteDNSRecord(ctx, "example.com", "record-id")
```

### Domains

```go
// List all domains
domains, err := client.ListDomains(ctx, &porkbun.ListDomainsOptions{
 IncludeLabels: true,
})

// Get nameservers
ns, err := client.GetNameServers(ctx, "example.com")

// Update nameservers
client.UpdateNameServers(ctx, "example.com", []string{"ns1.example.com", "ns2.example.com"})

// Check domain availability
check, err := client.CheckDomain(ctx, "example.com")
```

### URL Forwarding

```go
// Add URL forward
client.AddURLForward(ctx, "example.com", &porkbun.AddURLForwardRequest{
 Subdomain:   "blog",
 Location:    "https://blog.example.com",
 Type:        porkbun.ForwardPermanent,
 IncludePath: true,
 Wildcard:    false,
})

// Get URL forwards
forwards, err := client.GetURLForwarding(ctx, "example.com")

// Delete URL forward
client.DeleteURLForward(ctx, "example.com", "forward-id")
```

### SSL Certificates

```go
// Retrieve SSL bundle
ssl, err := client.RetrieveSSLBundle(ctx, "example.com")
fmt.Println(ssl.CertificateChain)
fmt.Println(ssl.PrivateKey)
```

### Pricing

```go
// Get TLD pricing (no auth required)
pricing, err := client.GetPricing(ctx)
fmt.Printf("com registration: $%s\n", pricing.Pricing["com"].Registration)
```

## Configuration

```go
client := porkbun.NewClient("api-key", "secret-key")

// Use IPv4-only endpoint
client.BaseURL = porkbun.IPv4BaseURL

// Custom HTTP client
client.HTTPClient = &http.Client{Timeout: 60 * time.Second}
```

## Error Handling

```go
resp, err := client.Ping(ctx)
if err != nil {
 var apiErr *porkbun.Error
 if errors.As(err, &apiErr) {
  fmt.Printf("API error: %s - %s\n", apiErr.Status, apiErr.Message)
 }
}
```

## License

MIT License - see [LICENSE](LICENSE)
