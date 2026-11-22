package porkbun

import (
	"context"
	"encoding/json"
)

// TLDPricing contains pricing information for a single TLD.
type TLDPricing struct {
	Registration string `json:"registration"`
	Renewal      string `json:"renewal"`
	Transfer     string `json:"transfer"`
}

// PricingResponse is the response from the GetPricing API call.
type PricingResponse struct {
	Status  string                `json:"status"`
	Pricing map[string]TLDPricing `json:"pricing"`
}

func (r *PricingResponse) apiStatus() string { return r.Status }

// UnmarshalJSON accepts both JSON object maps and empty PHP arrays for Pricing.
func (r *PricingResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		Status  string          `json:"status"`
		Pricing json.RawMessage `json:"pricing"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	pricing, err := unmarshalMapOrEmptyArray[TLDPricing](raw.Pricing)
	if err != nil {
		return err
	}
	r.Status = raw.Status
	r.Pricing = pricing
	return nil
}

// GetPricing retrieves default domain pricing for all supported TLDs.
// This endpoint does not require authentication.
func (c *Client) GetPricing(ctx context.Context) (*PricingResponse, error) {
	var resp PricingResponse
	if err := c.do(ctx, "/pricing/get", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
