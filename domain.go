package porkbun

import (
	"context"
	"encoding/json"
	"fmt"
)

// Domain represents a domain in the Porkbun account.
type Domain struct {
	Domain       string  `json:"domain"`
	Status       string  `json:"status"`
	TLD          string  `json:"tld"`
	CreateDate   string  `json:"createDate"`
	ExpireDate   string  `json:"expireDate"`
	SecurityLock string  `json:"securityLock"`
	WhoisPrivacy string  `json:"whoisPrivacy"`
	AutoRenew    int     `json:"autoRenew"`
	NotLocal     int     `json:"notLocal"`
	Labels       []Label `json:"labels,omitempty"`
}

// UnmarshalJSON accepts both string ("0"/"1") and integer (0/1) representations
// for Porkbun's securityLock, whoisPrivacy, autoRenew, and notLocal flag fields.
func (d *Domain) UnmarshalJSON(data []byte) error {
	var raw struct {
		Domain       string          `json:"domain"`
		Status       string          `json:"status"`
		TLD          string          `json:"tld"`
		CreateDate   string          `json:"createDate"`
		ExpireDate   string          `json:"expireDate"`
		SecurityLock json.RawMessage `json:"securityLock"`
		WhoisPrivacy json.RawMessage `json:"whoisPrivacy"`
		AutoRenew    json.RawMessage `json:"autoRenew"`
		NotLocal     json.RawMessage `json:"notLocal"`
		Labels       []Label         `json:"labels"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	secLock, err := unmarshalStringOrInt(raw.SecurityLock)
	if err != nil {
		return err
	}
	whois, err := unmarshalStringOrInt(raw.WhoisPrivacy)
	if err != nil {
		return err
	}
	autoRenew, err := unmarshalIntOrString(raw.AutoRenew)
	if err != nil {
		return err
	}
	notLocal, err := unmarshalIntOrString(raw.NotLocal)
	if err != nil {
		return err
	}
	*d = Domain{
		Domain:       raw.Domain,
		Status:       raw.Status,
		TLD:          raw.TLD,
		CreateDate:   raw.CreateDate,
		ExpireDate:   raw.ExpireDate,
		SecurityLock: secLock,
		WhoisPrivacy: whois,
		AutoRenew:    autoRenew,
		NotLocal:     notLocal,
		Labels:       raw.Labels,
	}
	return nil
}

// Label represents a domain label.
type Label struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Color string `json:"color"`
}

// ListDomainsOptions contains options for listing domains.
type ListDomainsOptions struct {
	// Start is the index to start at when retrieving domains (defaults to 0).
	// Increment by 1000 to paginate through all domains.
	Start int
	// IncludeLabels includes label information for domains if set to true.
	IncludeLabels bool
}

// ListDomainsResponse is the response from the ListDomains API call.
type ListDomainsResponse struct {
	Status  string   `json:"status"`
	Domains []Domain `json:"domains"`
}

func (r *ListDomainsResponse) apiStatus() string { return r.Status }

// ListDomains retrieves all domain names in the account.
// Domains are returned in chunks of 1000.
func (c *Client) ListDomains(ctx context.Context, opts *ListDomainsOptions) (*ListDomainsResponse, error) {
	req := c.authOnly()
	if opts != nil {
		if opts.Start > 0 {
			req["start"] = fmt.Sprintf("%d", opts.Start)
		}
		if opts.IncludeLabels {
			req["includeLabels"] = "yes"
		}
	}

	var resp ListDomainsResponse
	if err := c.do(ctx, "/domain/listAll", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetNameServersResponse is the response from the GetNameServers API call.
type GetNameServersResponse struct {
	Status      string   `json:"status"`
	NameServers []string `json:"ns"`
}

func (r *GetNameServersResponse) apiStatus() string { return r.Status }

// GetNameServers retrieves the authoritative name servers for a domain.
func (c *Client) GetNameServers(ctx context.Context, domain string) (*GetNameServersResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	var resp GetNameServersResponse
	if err := c.do(ctx, "/domain/getNs/"+escDomain, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateNameServersResponse is the response from the UpdateNameServers API call.
type UpdateNameServersResponse struct {
	Status string `json:"status"`
}

func (r *UpdateNameServersResponse) apiStatus() string { return r.Status }

// UpdateNameServers updates the name servers for a domain.
func (c *Client) UpdateNameServers(ctx context.Context, domain string, nameServers []string) (*UpdateNameServersResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	ns := nameServers
	if ns == nil {
		ns = []string{}
	}
	req := c.withAuth(map[string]any{
		"ns": ns,
	})

	var resp UpdateNameServersResponse
	if err := c.do(ctx, "/domain/updateNs/"+escDomain, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AutoRenewStatus represents the auto-renew status.
type AutoRenewStatus string

const (
	AutoRenewOn  AutoRenewStatus = "on"
	AutoRenewOff AutoRenewStatus = "off"
)

// UpdateAutoRenewResult is the result for a single domain in UpdateAutoRenew.
type UpdateAutoRenewResult struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// UpdateAutoRenewResponse is the response from the UpdateAutoRenew API call.
type UpdateAutoRenewResponse struct {
	Status  string                           `json:"status"`
	Results map[string]UpdateAutoRenewResult `json:"results,omitempty"`
}

func (r *UpdateAutoRenewResponse) apiStatus() string { return r.Status }

// UnmarshalJSON accepts both JSON object maps and empty PHP arrays for Results.
func (r *UpdateAutoRenewResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Status  string          `json:"status"`
		Results json.RawMessage `json:"results"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	res, err := unmarshalMapOrEmptyArray[UpdateAutoRenewResult](raw.Results)
	if err != nil {
		return err
	}
	r.Status = raw.Status
	r.Results = res
	return nil
}

// UpdateAutoRenew updates the auto-renew setting for one or more domains.
// If domain is provided, it updates that single domain.
// If domains slice is provided, it updates multiple domains.
func (c *Client) UpdateAutoRenew(ctx context.Context, status AutoRenewStatus, domain string, domains []string) (*UpdateAutoRenewResponse, error) {
	req := c.withAuth(map[string]any{
		"status": string(status),
	})
	if len(domains) > 0 {
		req["domains"] = domains
	}

	endpoint := "/domain/updateAutoRenew"
	if domain != "" {
		escDomain, err := escapeDomain(domain)
		if err != nil {
			return nil, err
		}
		endpoint = "/domain/updateAutoRenew/" + escDomain
	}

	var resp UpdateAutoRenewResponse
	if err := c.do(ctx, endpoint, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// URLForward represents a URL forwarding record.
type URLForward struct {
	ID          string `json:"id"`
	Subdomain   string `json:"subdomain"`
	Location    string `json:"location"`
	Type        string `json:"type"`
	IncludePath string `json:"includePath"`
	Wildcard    string `json:"wildcard"`
}

// ForwardType represents the type of URL forward.
type ForwardType string

const (
	ForwardTemporary ForwardType = "temporary"
	ForwardPermanent ForwardType = "permanent"
)

// AddURLForwardRequest contains the parameters for adding a URL forward.
type AddURLForwardRequest struct {
	// Subdomain to forward. Leave empty for root domain.
	Subdomain string
	// Location is where to forward the domain to.
	Location string
	// Type is the forward type (temporary or permanent).
	Type ForwardType
	// IncludePath includes the URI path in the redirection.
	IncludePath bool
	// Wildcard forwards all subdomains of the domain.
	Wildcard bool
}

// AddURLForwardResponse is the response from the AddURLForward API call.
type AddURLForwardResponse struct {
	Status string `json:"status"`
}

func (r *AddURLForwardResponse) apiStatus() string { return r.Status }

// AddURLForward adds URL forwarding for a domain.
func (c *Client) AddURLForward(ctx context.Context, domain string, fwd *AddURLForwardRequest) (*AddURLForwardResponse, error) {
	if fwd == nil {
		return nil, ErrNilRequest
	}
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}

	includePath := "no"
	if fwd.IncludePath {
		includePath = "yes"
	}
	wildcard := "no"
	if fwd.Wildcard {
		wildcard = "yes"
	}

	req := c.withAuth(map[string]any{
		"subdomain":   fwd.Subdomain,
		"location":    fwd.Location,
		"type":        string(fwd.Type),
		"includePath": includePath,
		"wildcard":    wildcard,
	})

	var resp AddURLForwardResponse
	if err := c.do(ctx, "/domain/addUrlForward/"+escDomain, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetURLForwardingResponse is the response from the GetURLForwarding API call.
type GetURLForwardingResponse struct {
	Status   string       `json:"status"`
	Forwards []URLForward `json:"forwards"`
}

func (r *GetURLForwardingResponse) apiStatus() string { return r.Status }

// GetURLForwarding retrieves URL forwarding records for a domain.
func (c *Client) GetURLForwarding(ctx context.Context, domain string) (*GetURLForwardingResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	var resp GetURLForwardingResponse
	if err := c.do(ctx, "/domain/getUrlForwarding/"+escDomain, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteURLForwardResponse is the response from the DeleteURLForward API call.
type DeleteURLForwardResponse struct {
	Status string `json:"status"`
}

func (r *DeleteURLForwardResponse) apiStatus() string { return r.Status }

// DeleteURLForward deletes a URL forward for a domain.
func (c *Client) DeleteURLForward(ctx context.Context, domain, recordID string) (*DeleteURLForwardResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	escID, err := escapeRequiredSegment(recordID)
	if err != nil {
		return nil, err
	}
	var resp DeleteURLForwardResponse
	if err := c.do(ctx, "/domain/deleteUrlForward/"+escDomain+"/"+escID, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DomainCheckAdditional contains additional pricing info.
type DomainCheckAdditional struct {
	Type         string `json:"type"`
	Price        string `json:"price"`
	RegularPrice string `json:"regularPrice"`
}

// DomainCheckResponse is the response from the CheckDomain API call.
type DomainCheckResponse struct {
	Status   string `json:"status"`
	Response struct {
		Available      string `json:"avail"`
		Type           string `json:"type"`
		Price          string `json:"price"`
		FirstYearPromo string `json:"firstYearPromo"`
		RegularPrice   string `json:"regularPrice"`
		Premium        string `json:"premium"`
		Additional     struct {
			Renewal  DomainCheckAdditional `json:"renewal"`
			Transfer DomainCheckAdditional `json:"transfer"`
		} `json:"additional"`
		MinDuration int `json:"minDuration"`
	} `json:"response"`
	Limits struct {
		TTL             string `json:"TTL"`
		Limit           string `json:"limit"`
		Used            int    `json:"used"`
		NaturalLanguage string `json:"naturalLanguage"`
	} `json:"limits"`
}

func (r *DomainCheckResponse) apiStatus() string { return r.Status }

// CheckDomain checks a domain's availability.
// Domain checks are rate limited.
func (c *Client) CheckDomain(ctx context.Context, domain string) (*DomainCheckResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	var resp DomainCheckResponse
	if err := c.do(ctx, "/domain/checkDomain/"+escDomain, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateDomainRequest contains the parameters for creating a domain.
type CreateDomainRequest struct {
	// Cost is the cost of the domain in pennies.
	Cost int
	// AgreeToTerms must be true to acknowledge agreement to terms.
	AgreeToTerms bool
}

// CreateDomainResponse is the response from the CreateDomain API call.
type CreateDomainResponse struct {
	Status  string `json:"status"`
	Domain  string `json:"domain"`
	Cost    int    `json:"cost"`
	OrderID int    `json:"orderId"`
	Limits  struct {
		Attempts struct {
			TTL             int    `json:"TTL"`
			Limit           int    `json:"limit"`
			Used            int    `json:"used"`
			NaturalLanguage string `json:"naturalLanguage"`
		} `json:"attempts"`
		Success struct {
			TTL             int    `json:"TTL"`
			Limit           int    `json:"limit"`
			Used            int    `json:"used"`
			NaturalLanguage string `json:"naturalLanguage"`
		} `json:"success"`
	} `json:"limits"`
	Balance int `json:"balance"`
}

func (r *CreateDomainResponse) apiStatus() string { return r.Status }

// CreateDomain registers a domain.
func (c *Client) CreateDomain(ctx context.Context, domain string, req *CreateDomainRequest) (*CreateDomainResponse, error) {
	if req == nil {
		return nil, ErrNilRequest
	}
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}

	agreeToTerms := "no"
	if req.AgreeToTerms {
		agreeToTerms = "yes"
	}

	apiReq := c.withAuth(map[string]any{
		"cost":         req.Cost,
		"agreeToTerms": agreeToTerms,
	})

	var resp CreateDomainResponse
	if err := c.do(ctx, "/domain/create/"+escDomain, apiReq, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GlueRecordIPs contains the IP addresses for a glue record.
type GlueRecordIPs struct {
	V4 []string `json:"v4"`
	V6 []string `json:"v6"`
}

// GlueRecord represents a glue record entry.
// The API returns glue records as an array of [hostname, IPs] pairs.
type GlueRecord struct {
	Hostname string
	IPs      GlueRecordIPs
}

// CreateGlueRecordResponse is the response from the CreateGlueRecord API call.
type CreateGlueRecordResponse struct {
	Status string `json:"status"`
}

func (r *CreateGlueRecordResponse) apiStatus() string { return r.Status }

// CreateGlueRecord creates a glue record for a domain.
func (c *Client) CreateGlueRecord(ctx context.Context, domain, subdomain string, ips []string) (*CreateGlueRecordResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	escSub, err := escapeRequiredSegment(subdomain)
	if err != nil {
		return nil, err
	}
	if ips == nil {
		ips = []string{}
	}
	req := c.withAuth(map[string]any{
		"ips": ips,
	})

	var resp CreateGlueRecordResponse
	if err := c.do(ctx, "/domain/createGlue/"+escDomain+"/"+escSub, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateGlueRecordResponse is the response from the UpdateGlueRecord API call.
type UpdateGlueRecordResponse struct {
	Status string `json:"status"`
}

func (r *UpdateGlueRecordResponse) apiStatus() string { return r.Status }

// UpdateGlueRecord updates a glue record for a domain.
// Current IP addresses will be removed and replaced with the new ones.
func (c *Client) UpdateGlueRecord(ctx context.Context, domain, subdomain string, ips []string) (*UpdateGlueRecordResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	escSub, err := escapeRequiredSegment(subdomain)
	if err != nil {
		return nil, err
	}
	if ips == nil {
		ips = []string{}
	}
	req := c.withAuth(map[string]any{
		"ips": ips,
	})

	var resp UpdateGlueRecordResponse
	if err := c.do(ctx, "/domain/updateGlue/"+escDomain+"/"+escSub, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteGlueRecordResponse is the response from the DeleteGlueRecord API call.
type DeleteGlueRecordResponse struct {
	Status string `json:"status"`
}

func (r *DeleteGlueRecordResponse) apiStatus() string { return r.Status }

// DeleteGlueRecord deletes a glue record for a domain.
func (c *Client) DeleteGlueRecord(ctx context.Context, domain, subdomain string) (*DeleteGlueRecordResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	escSub, err := escapeRequiredSegment(subdomain)
	if err != nil {
		return nil, err
	}
	var resp DeleteGlueRecordResponse
	if err := c.do(ctx, "/domain/deleteGlue/"+escDomain+"/"+escSub, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetGlueRecordsResponse is the response from the GetGlueRecords API call.
type GetGlueRecordsResponse struct {
	Status string          `json:"status"`
	Hosts  [][]interface{} `json:"hosts"`
}

func (r *GetGlueRecordsResponse) apiStatus() string { return r.Status }

// ParsedGlueRecords returns the glue records in a more usable format.
func (r *GetGlueRecordsResponse) ParsedGlueRecords() []GlueRecord {
	if r == nil {
		return nil
	}
	var records []GlueRecord
	for _, host := range r.Hosts {
		if len(host) < 2 {
			continue
		}
		hostname, ok := host[0].(string)
		if !ok {
			continue
		}

		record := GlueRecord{Hostname: hostname}

		if ipsMap, ok := host[1].(map[string]interface{}); ok {
			if v4, ok := ipsMap["v4"].([]interface{}); ok {
				for _, ip := range v4 {
					if ipStr, ok := ip.(string); ok {
						record.IPs.V4 = append(record.IPs.V4, ipStr)
					}
				}
			}
			if v6, ok := ipsMap["v6"].([]interface{}); ok {
				for _, ip := range v6 {
					if ipStr, ok := ip.(string); ok {
						record.IPs.V6 = append(record.IPs.V6, ipStr)
					}
				}
			}
		}

		records = append(records, record)
	}
	return records
}

// GetGlueRecords retrieves glue records for a domain.
func (c *Client) GetGlueRecords(ctx context.Context, domain string) (*GetGlueRecordsResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	var resp GetGlueRecordsResponse
	if err := c.do(ctx, "/domain/getGlue/"+escDomain, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
