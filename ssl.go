package porkbun

import "context"

// SSLBundleResponse is the response from the RetrieveSSLBundle API call.
type SSLBundleResponse struct {
	Status           string `json:"status"`
	CertificateChain string `json:"certificatechain"`
	PrivateKey       string `json:"privatekey"`
	PublicKey        string `json:"publickey"`
}

func (r *SSLBundleResponse) apiStatus() string { return r.Status }

// RetrieveSSLBundle retrieves the SSL certificate bundle for a domain.
func (c *Client) RetrieveSSLBundle(ctx context.Context, domain string) (*SSLBundleResponse, error) {
	escDomain, err := escapeDomain(domain)
	if err != nil {
		return nil, err
	}
	var resp SSLBundleResponse
	if err := c.do(ctx, "/ssl/retrieve/"+escDomain, c.authOnly(), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
