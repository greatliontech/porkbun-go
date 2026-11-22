package porkbun

import (
	"context"
	"encoding/json"
	"fmt"
)

// RecordType represents a DNS record type.
type RecordType string

const (
	RecordTypeA     RecordType = "A"
	RecordTypeMX    RecordType = "MX"
	RecordTypeCNAME RecordType = "CNAME"
	RecordTypeALIAS RecordType = "ALIAS"
	RecordTypeTXT   RecordType = "TXT"
	RecordTypeNS    RecordType = "NS"
	RecordTypeAAAA  RecordType = "AAAA"
	RecordTypeSRV   RecordType = "SRV"
	RecordTypeTLSA  RecordType = "TLSA"
	RecordTypeCAA   RecordType = "CAA"
	RecordTypeHTTPS RecordType = "HTTPS"
	RecordTypeSVCB  RecordType = "SVCB"
	RecordTypeSSHFP RecordType = "SSHFP"
)

// DNSRecord represents a DNS record.
type DNSRecord struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
	TTL     string `json:"ttl"`
	Prio    string `json:"prio"`
	Notes   string `json:"notes"`
}

// CreateDNSRecordRequest contains the parameters for creating a DNS record.
type CreateDNSRecordRequest struct {
	// Name is the subdomain for the record (not including the domain).
	// Leave blank for root domain. Use * for wildcard.
	Name string
	// Type is the record type (A, AAAA, CNAME, etc).
	Type RecordType
	// Content is the answer content for the record.
	Content string
	// TTL is the time to live in seconds (minimum and default is 600).
	TTL int
	// Prio is the priority for records that support it (e.g., MX).
	Prio int
	// Notes are optional notes for the record.
	Notes string
}

// CreateDNSRecordResponse is the response from the CreateDNSRecord API call.
type CreateDNSRecordResponse struct {
	Status string `json:"status"`
	ID     string `json:"id"`
}

func (r *CreateDNSRecordResponse) apiStatus() string { return r.Status }

// UnmarshalJSON accepts both Porkbun's numeric `"id": 302181389` and string `"id": "302181389"`.
func (r *CreateDNSRecordResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Status string          `json:"status"`
		ID     json.RawMessage `json:"id"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	id, err := unmarshalStringOrInt(raw.ID)
	if err != nil {
		return err
	}
	r.Status = raw.Status
	r.ID = id
	return nil
}

// CreateDNSRecord creates a DNS record for a domain.
func (c *Client) CreateDNSRecord(ctx context.Context, domain string, record *CreateDNSRecordRequest) (*CreateDNSRecordResponse, error) {
	if record == nil {
		return nil, ErrNilRequest
	}
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}

	req := c.withAuth(map[string]any{
		"type":    string(record.Type),
		"content": record.Content,
	})

	if record.Name != "" {
		req["name"] = record.Name
	}
	if record.TTL > 0 {
		req["ttl"] = fmt.Sprintf("%d", record.TTL)
	}
	if record.Prio > 0 {
		req["prio"] = fmt.Sprintf("%d", record.Prio)
	}
	if record.Notes != "" {
		req["notes"] = record.Notes
	}

	var resp CreateDNSRecordResponse
	if err := c.do(ctx, "/dns/create/"+escDomain, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// EditDNSRecordRequest contains the parameters for editing a DNS record.
type EditDNSRecordRequest struct {
	// Name is the subdomain for the record (not including the domain).
	// Leave blank for root domain. Use * for wildcard.
	Name string
	// Type is the record type (A, AAAA, CNAME, etc).
	Type RecordType
	// Content is the answer content for the record.
	Content string
	// TTL is the time to live in seconds (minimum and default is 600).
	TTL int
	// Prio is the priority for records that support it (e.g., MX).
	Prio int
	// Notes are optional notes. Empty string clears notes, nil makes no changes.
	Notes *string
}

// EditDNSRecordResponse is the response from the EditDNSRecord API call.
type EditDNSRecordResponse struct {
	Status string `json:"status"`
}

func (r *EditDNSRecordResponse) apiStatus() string { return r.Status }

// EditDNSRecord edits a DNS record by domain and record ID.
func (c *Client) EditDNSRecord(ctx context.Context, domain, recordID string, record *EditDNSRecordRequest) (*EditDNSRecordResponse, error) {
	if record == nil {
		return nil, ErrNilRequest
	}
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	escID, err := escapeRequiredSegment(recordID)
	if err != nil {
		return nil, err
	}

	req := c.withAuth(map[string]any{
		"type":    string(record.Type),
		"content": record.Content,
	})

	if record.Name != "" {
		req["name"] = record.Name
	}
	if record.TTL > 0 {
		req["ttl"] = fmt.Sprintf("%d", record.TTL)
	}
	if record.Prio > 0 {
		req["prio"] = fmt.Sprintf("%d", record.Prio)
	}
	if record.Notes != nil {
		req["notes"] = *record.Notes
	}

	var resp EditDNSRecordResponse
	if err := c.do(ctx, "/dns/edit/"+escDomain+"/"+escID, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// EditDNSRecordByNameTypeRequest contains the parameters for editing DNS records by name and type.
type EditDNSRecordByNameTypeRequest struct {
	// Content is the answer content for the record.
	Content string
	// TTL is the time to live in seconds (minimum and default is 600).
	TTL int
	// Prio is the priority for records that support it (e.g., MX).
	Prio int
	// Notes are optional notes. Empty string clears notes, nil makes no changes.
	Notes *string
}

// EditDNSRecordByNameTypeResponse is the response from the EditDNSRecordByNameType API call.
type EditDNSRecordByNameTypeResponse struct {
	Status string `json:"status"`
}

func (r *EditDNSRecordByNameTypeResponse) apiStatus() string { return r.Status }

// EditDNSRecordByNameType edits all DNS records matching a subdomain and type.
func (c *Client) EditDNSRecordByNameType(ctx context.Context, domain string, recordType RecordType, subdomain string, record *EditDNSRecordByNameTypeRequest) (*EditDNSRecordByNameTypeResponse, error) {
	if record == nil {
		return nil, ErrNilRequest
	}
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	escType, err := escapeRequiredSegment(string(recordType))
	if err != nil {
		return nil, err
	}

	req := c.withAuth(map[string]any{
		"content": record.Content,
	})

	if record.TTL > 0 {
		req["ttl"] = fmt.Sprintf("%d", record.TTL)
	}
	if record.Prio > 0 {
		req["prio"] = fmt.Sprintf("%d", record.Prio)
	}
	if record.Notes != nil {
		req["notes"] = *record.Notes
	}

	endpoint := "/dns/editByNameType/" + escDomain + "/" + escType
	if subdomain != "" {
		escSub, err := escapeOptionalSegment(subdomain)
		if err != nil {
			return nil, err
		}
		endpoint += "/" + escSub
	}

	var resp EditDNSRecordByNameTypeResponse
	if err := c.do(ctx, endpoint, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteDNSRecordResponse is the response from the DeleteDNSRecord API call.
type DeleteDNSRecordResponse struct {
	Status string `json:"status"`
}

func (r *DeleteDNSRecordResponse) apiStatus() string { return r.Status }

// DeleteDNSRecord deletes a DNS record by domain and record ID.
func (c *Client) DeleteDNSRecord(ctx context.Context, domain, recordID string) (*DeleteDNSRecordResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	escID, err := escapeRequiredSegment(recordID)
	if err != nil {
		return nil, err
	}
	var resp DeleteDNSRecordResponse
	if err := c.do(ctx, "/dns/delete/"+escDomain+"/"+escID, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteDNSRecordByNameTypeResponse is the response from the DeleteDNSRecordByNameType API call.
type DeleteDNSRecordByNameTypeResponse struct {
	Status string `json:"status"`
}

func (r *DeleteDNSRecordByNameTypeResponse) apiStatus() string { return r.Status }

// DeleteDNSRecordByNameType deletes all DNS records matching a subdomain and type.
func (c *Client) DeleteDNSRecordByNameType(ctx context.Context, domain string, recordType RecordType, subdomain string) (*DeleteDNSRecordByNameTypeResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	escType, err := escapeRequiredSegment(string(recordType))
	if err != nil {
		return nil, err
	}
	endpoint := "/dns/deleteByNameType/" + escDomain + "/" + escType
	if subdomain != "" {
		escSub, err := escapeOptionalSegment(subdomain)
		if err != nil {
			return nil, err
		}
		endpoint += "/" + escSub
	}

	var resp DeleteDNSRecordByNameTypeResponse
	if err := c.do(ctx, endpoint, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RetrieveDNSRecordsResponse is the response from the RetrieveDNSRecords API call.
type RetrieveDNSRecordsResponse struct {
	Status  string      `json:"status"`
	Records []DNSRecord `json:"records"`
}

func (r *RetrieveDNSRecordsResponse) apiStatus() string { return r.Status }

// RetrieveDNSRecords retrieves all DNS records for a domain.
func (c *Client) RetrieveDNSRecords(ctx context.Context, domain string) (*RetrieveDNSRecordsResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	var resp RetrieveDNSRecordsResponse
	if err := c.do(ctx, "/dns/retrieve/"+escDomain, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RetrieveDNSRecordByID retrieves a single DNS record by domain and record ID.
func (c *Client) RetrieveDNSRecordByID(ctx context.Context, domain, recordID string) (*RetrieveDNSRecordsResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	escID, err := escapeRequiredSegment(recordID)
	if err != nil {
		return nil, err
	}
	var resp RetrieveDNSRecordsResponse
	if err := c.do(ctx, "/dns/retrieve/"+escDomain+"/"+escID, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RetrieveDNSRecordsByNameType retrieves DNS records by domain, subdomain and type.
func (c *Client) RetrieveDNSRecordsByNameType(ctx context.Context, domain string, recordType RecordType, subdomain string) (*RetrieveDNSRecordsResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	escType, err := escapeRequiredSegment(string(recordType))
	if err != nil {
		return nil, err
	}
	endpoint := "/dns/retrieveByNameType/" + escDomain + "/" + escType
	if subdomain != "" {
		escSub, err := escapeOptionalSegment(subdomain)
		if err != nil {
			return nil, err
		}
		endpoint += "/" + escSub
	}

	var resp RetrieveDNSRecordsResponse
	if err := c.do(ctx, endpoint, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
