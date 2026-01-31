package porkbun

import "context"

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

// GetPricing retrieves default domain pricing for all supported TLDs.
// This endpoint does not require authentication.
func (c *Client) GetPricing(ctx context.Context) (*PricingResponse, error) {
	var resp PricingResponse
	// Pricing endpoint doesn't require auth
	if err := c.do(ctx, "/pricing/get", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
