package porkbun

import (
	"context"
	"encoding/json"
)

// DNSSECRecord represents a DNSSEC DS record at the registry.
type DNSSECRecord struct {
	KeyTag          string `json:"keyTag"`
	Alg             string `json:"alg"`
	DigestType      string `json:"digestType"`
	Digest          string `json:"digest"`
	MaxSigLife      string `json:"maxSigLife,omitempty"`
	KeyDataFlags    string `json:"keyDataFlags,omitempty"`
	KeyDataProtocol string `json:"keyDataProtocol,omitempty"`
	KeyDataAlgo     string `json:"keyDataAlgo,omitempty"`
	KeyDataPubKey   string `json:"keyDataPubKey,omitempty"`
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
	// MaxSigLife is the max sig life (optional; omitted when empty).
	MaxSigLife string
	// KeyDataFlags is the key data flags (optional; omitted when empty).
	KeyDataFlags string
	// KeyDataProtocol is the key data protocol (optional; omitted when empty).
	KeyDataProtocol string
	// KeyDataAlgo is the key data algorithm (optional; omitted when empty).
	KeyDataAlgo string
	// KeyDataPubKey is the key data public key (optional; omitted when empty).
	KeyDataPubKey string
}

type createDNSSECRecordWire struct {
	APIKey          string `json:"apikey"`
	SecretAPIKey    string `json:"secretapikey"`
	KeyTag          string `json:"keyTag,omitempty"`
	Alg             string `json:"alg,omitempty"`
	DigestType      string `json:"digestType,omitempty"`
	Digest          string `json:"digest,omitempty"`
	MaxSigLife      string `json:"maxSigLife,omitempty"`
	KeyDataFlags    string `json:"keyDataFlags,omitempty"`
	KeyDataProtocol string `json:"keyDataProtocol,omitempty"`
	KeyDataAlgo     string `json:"keyDataAlgo,omitempty"`
	KeyDataPubKey   string `json:"keyDataPubKey,omitempty"`
}

// CreateDNSSECRecordResponse is the response from the CreateDNSSECRecord API call.
type CreateDNSSECRecordResponse struct {
	Status string `json:"status"`
}

func (r *CreateDNSSECRecordResponse) apiStatus() string { return r.Status }

// CreateDNSSECRecord creates a DNSSEC record at the registry.
// Empty optional MaxSigLife and KeyData* fields are omitted from the JSON payload.
func (c *Client) CreateDNSSECRecord(ctx context.Context, domain string, record *CreateDNSSECRecordRequest) (*CreateDNSSECRecordResponse, error) {
	if record == nil {
		return nil, ErrNilRequest
	}
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}

	req := createDNSSECRecordWire{
		APIKey:          c.APIKey,
		SecretAPIKey:    c.SecretAPIKey,
		KeyTag:          record.KeyTag,
		Alg:             record.Alg,
		DigestType:      record.DigestType,
		Digest:          record.Digest,
		MaxSigLife:      record.MaxSigLife,
		KeyDataFlags:    record.KeyDataFlags,
		KeyDataProtocol: record.KeyDataProtocol,
		KeyDataAlgo:     record.KeyDataAlgo,
		KeyDataPubKey:   record.KeyDataPubKey,
	}

	var resp CreateDNSSECRecordResponse
	if err := c.do(ctx, "/dns/createDnssecRecord/"+escDomain, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetDNSSECRecordsResponse is the response from the GetDNSSECRecords API call.
type GetDNSSECRecordsResponse struct {
	Status  string                  `json:"status"`
	Records map[string]DNSSECRecord `json:"records"`
}

func (r *GetDNSSECRecordsResponse) apiStatus() string { return r.Status }

// UnmarshalJSON accepts both a JSON object map (`"records": {...}`) and Porkbun's
// empty PHP array (`"records": []`) when a domain has zero DS records.
func (r *GetDNSSECRecordsResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Status  string          `json:"status"`
		Records json.RawMessage `json:"records"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	recs, err := unmarshalMapOrEmptyArray[DNSSECRecord](raw.Records)
	if err != nil {
		return err
	}
	r.Status = raw.Status
	r.Records = recs
	return nil
}

// GetDNSSECRecords retrieves DNSSEC records for a domain from the registry.
func (c *Client) GetDNSSECRecords(ctx context.Context, domain string) (*GetDNSSECRecordsResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	var resp GetDNSSECRecordsResponse
	if err := c.do(ctx, "/dns/getDnssecRecords/"+escDomain, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteDNSSECRecordResponse is the response from the DeleteDNSSECRecord API call.
type DeleteDNSSECRecordResponse struct {
	Status string `json:"status"`
}

func (r *DeleteDNSSECRecordResponse) apiStatus() string { return r.Status }

// DeleteDNSSECRecord deletes a DNSSEC record from the registry.
// Note: Most registries will delete all records with matching data, not just the matching key tag.
func (c *Client) DeleteDNSSECRecord(ctx context.Context, domain, keyTag string) (*DeleteDNSSECRecordResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	escKeyTag, err := escapeRequiredSegment(keyTag)
	if err != nil {
		return nil, err
	}
	var resp DeleteDNSSECRecordResponse
	if err := c.do(ctx, "/dns/deleteDnssecRecord/"+escDomain+"/"+escKeyTag, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
