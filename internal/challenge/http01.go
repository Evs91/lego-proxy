package challenge

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-acme/lego/v4/challenge"

	"github.com/evs91/lego-proxy/internal/proxy"
)

// HTTP01Provider implements the HTTP-01 challenge provider with proxy support
type HTTP01Provider struct {
	proxyClient *proxy.Client
	server      *http.Server
	challenges  map[string]string
}

// NewHTTP01Provider creates a new HTTP-01 challenge provider
func NewHTTP01Provider(proxyClient *proxy.Client) *HTTP01Provider {
	return &HTTP01Provider{
		proxyClient: proxyClient,
		challenges:  make(map[string]string),
	}
}

// Present presents the HTTP-01 challenge
func (p *HTTP01Provider) Present(domain, token, keyAuth string) error {
	// Store the challenge
	p.challenges[token] = keyAuth

	// If proxy should be used for challenges, we need to make the challenge
	// available through the proxy
	if p.proxyClient.ShouldUseProxyForChallenges() {
		// In a real implementation, you would make an HTTP request through
		// the proxy to set up the challenge response on a remote server
		// For now, we'll use the standard HTTP-01 provider approach
		// but route requests through the proxy
		return p.presentViaProxy(domain, token, keyAuth)
	}

	// Standard HTTP-01 challenge presentation
	// The challenge will be served locally at /.well-known/acme-challenge/{token}
	return nil
}

// CleanUp cleans up the HTTP-01 challenge
func (p *HTTP01Provider) CleanUp(domain, token, keyAuth string) error {
	// Remove the challenge
	delete(p.challenges, token)

	// If proxy was used, clean up via proxy
	if p.proxyClient.ShouldUseProxyForChallenges() {
		return p.cleanupViaProxy(domain, token, keyAuth)
	}

	return nil
}

// presentViaProxy presents the challenge through the proxy
func (p *HTTP01Provider) presentViaProxy(domain, token, keyAuth string) error {
	// Create HTTP request to proxy server to set up challenge
	// This assumes the proxy server has an API endpoint to handle challenge setup
	_ = p.proxyClient.GetProxyURL() // proxy URL available if needed
	client := p.proxyClient.GetHTTPClient()

	// Construct the challenge URL
	challengeURL := fmt.Sprintf("http://%s/.well-known/acme-challenge/%s", domain, token)

	// Make a request through the proxy to set up the challenge
	// Note: This is a simplified implementation. In practice, you might need
	// a specific API endpoint on your proxy server to handle challenge setup
	req, err := http.NewRequest("PUT", challengeURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set the challenge response as a header or body
	req.Header.Set("X-ACME-Challenge", keyAuth)
	req.Header.Set("X-ACME-Token", token)
	req.Header.Set("X-ACME-Domain", domain)

	resp, err := client.Do(req)
	if err != nil {
		// If the proxy doesn't support this API, fall back to standard behavior
		// The challenge will be served locally and accessed through the proxy
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("proxy returned error: %d %s", resp.StatusCode, string(body))
	}

	return nil
}

// cleanupViaProxy cleans up the challenge through the proxy
func (p *HTTP01Provider) cleanupViaProxy(domain, token, keyAuth string) error {
	_ = p.proxyClient.GetProxyURL() // unused for now
	client := p.proxyClient.GetHTTPClient()

	challengeURL := fmt.Sprintf("http://%s/.well-known/acme-challenge/%s", domain, token)

	req, err := http.NewRequest("DELETE", challengeURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create cleanup request: %w", err)
	}

	req.Header.Set("X-ACME-Token", token)
	req.Header.Set("X-ACME-Domain", domain)

	resp, err := client.Do(req)
	if err != nil {
		// Cleanup failures are often non-critical
		return nil
	}
	defer resp.Body.Close()

	return nil
}

// ServeHTTP handles HTTP requests for the challenge
func (p *HTTP01Provider) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Extract token from path
	// Path should be /.well-known/acme-challenge/{token}
	token := r.URL.Path[len("/.well-known/acme-challenge/"):]
	if token == "" {
		http.NotFound(w, r)
		return
	}

	// Look up the challenge
	keyAuth, ok := p.challenges[token]
	if !ok {
		http.NotFound(w, r)
		return
	}

	// Return the keyAuth
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(keyAuth))
}

// StartServer starts an HTTP server to serve challenges
func (p *HTTP01Provider) StartServer(address string) error {
	if p.server != nil {
		return fmt.Errorf("server already started")
	}

	p.server = &http.Server{
		Addr:         address,
		Handler:      p,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		if err := p.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			// Log error
			fmt.Printf("HTTP challenge server error: %v\n", err)
		}
	}()

	return nil
}

// StopServer stops the HTTP server
func (p *HTTP01Provider) StopServer() error {
	if p.server == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := p.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown server: %w", err)
	}

	p.server = nil
	return nil
}

// GetProvider returns a challenge.Provider interface
func (p *HTTP01Provider) GetProvider() challenge.Provider {
	return p
}
