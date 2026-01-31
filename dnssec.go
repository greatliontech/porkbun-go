package porkbun

import "context"

// DNSSECRecord represents a DNSSEC record.
type DNSSECRecord struct {
	KeyTag     string `json:"keyTag"`
	Alg        string `json:"alg"`
	DigestType string `json:"digestType"`
	Digest     string `json:"digest"`
}

// CreateDNSSECRecordRequest contains the parameters for creating a DNSSEC record.
type CreateDNSSECRecordRequest struct {
	// KeyTag is the key tag.
	KeyTag string
	// Alg is the DS Data Algorithm.
	Alg string
	// DigestType is the digest type.
	DigestType string
	// Digest is the digest value.
	Digest string
	// MaxSigLife is the max sig life (often not required).
	MaxSigLife string
	// KeyDataFlags is the key data flags (often not required).
	KeyDataFlags string
	// KeyDataProtocol is the key data protocol (often not required).
	KeyDataProtocol string
	// KeyDataAlgo is the key data algorithm (often not required).
	KeyDataAlgo string
	// KeyDataPubKey is the key data public key (often not required).
	KeyDataPubKey string
}

// CreateDNSSECRecordResponse is the response from the CreateDNSSECRecord API call.
type CreateDNSSECRecordResponse struct {
	Status string `json:"status"`
}

// CreateDNSSECRecord creates a DNSSEC record at the registry.
// Note: DNSSEC creation differs at various registries and some elements may not be required.
func (c *Client) CreateDNSSECRecord(ctx context.Context, domain string, record *CreateDNSSECRecordRequest) (*CreateDNSSECRecordResponse, error) {
	req := c.withAuth(map[string]any{
		"keyTag":          record.KeyTag,
		"alg":             record.Alg,
		"digestType":      record.DigestType,
		"digest":          record.Digest,
		"maxSigLife":      record.MaxSigLife,
		"keyDataFlags":    record.KeyDataFlags,
		"keyDataProtocol": record.KeyDataProtocol,
		"keyDataAlgo":     record.KeyDataAlgo,
		"keyDataPubKey":   record.KeyDataPubKey,
	})

	var resp CreateDNSSECRecordResponse
	if err := c.do(ctx, "/dns/createDnssecRecord/"+domain, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetDNSSECRecordsResponse is the response from the GetDNSSECRecords API call.
type GetDNSSECRecordsResponse struct {
	Status  string                  `json:"status"`
	Records map[string]DNSSECRecord `json:"records"`
}

// GetDNSSECRecords retrieves DNSSEC records for a domain from the registry.
func (c *Client) GetDNSSECRecords(ctx context.Context, domain string) (*GetDNSSECRecordsResponse, error) {
	var resp GetDNSSECRecordsResponse
	if err := c.do(ctx, "/dns/getDnssecRecords/"+domain, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteDNSSECRecordResponse is the response from the DeleteDNSSECRecord API call.
type DeleteDNSSECRecordResponse struct {
	Status string `json:"status"`
}

// DeleteDNSSECRecord deletes a DNSSEC record from the registry.
// Note: Most registries will delete all records with matching data, not just the matching key tag.
func (c *Client) DeleteDNSSECRecord(ctx context.Context, domain, keyTag string) (*DeleteDNSSECRecordResponse, error) {
	var resp DeleteDNSSECRecordResponse
	if err := c.do(ctx, "/dns/deleteDnssecRecord/"+domain+"/"+keyTag, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
