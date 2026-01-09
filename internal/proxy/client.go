package proxy

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/evs91/lego-proxy/internal/config"
)

// Client wraps an HTTP client configured to use a proxy
type Client struct {
	httpClient *http.Client
	proxyURL   string
	config     *config.ProxyConfig
}

// NewClient creates a new HTTP client configured to use the specified proxy
func NewClient(proxyConfig *config.ProxyConfig) (*Client, error) {
	proxyURL := proxyConfig.GetProxyURL()

	// Parse proxy URL
	proxyURLParsed, err := url.Parse(proxyURL)
	if err != nil {
		return nil, fmt.Errorf("invalid proxy URL: %w", err)
	}

	// Add authentication if provided
	if proxyConfig.Username != "" || proxyConfig.Password != "" {
		proxyURLParsed.User = url.UserPassword(proxyConfig.Username, proxyConfig.Password)
	}

	// Create transport with proxy
	transport := &http.Transport{
		Proxy: http.ProxyURL(proxyURLParsed),
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: false,
		},
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
	}

	// Create HTTP client
	httpClient := &http.Client{
		Transport: transport,
		Timeout:   2 * time.Minute,
	}

	return &Client{
		httpClient: httpClient,
		proxyURL:   proxyURL,
		config:     proxyConfig,
	}, nil
}

// GetHTTPClient returns the underlying HTTP client
func (c *Client) GetHTTPClient() *http.Client {
	return c.httpClient
}

// GetProxyURL returns the proxy URL
func (c *Client) GetProxyURL() string {
	return c.proxyURL
}

// ShouldUseProxyForChallenges returns whether challenges should use the proxy
func (c *Client) ShouldUseProxyForChallenges() bool {
	return c.config.UseProxyForChallenges
}
