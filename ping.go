package porkbun

import "context"

// PingResponse is the response from the Ping API call.
type PingResponse struct {
	Status string `json:"status"`
	YourIP string `json:"yourIp"`
}

func (r *PingResponse) apiStatus() string { return r.Status }

// Ping tests connectivity to the API and returns your IP address.
// This is useful for verifying API credentials and for dynamic DNS clients.
func (c *Client) Ping(ctx context.Context) (*PingResponse, error) {
	var resp PingResponse
	if err := c.do(ctx, "/ping", c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
