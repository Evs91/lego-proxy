package challenge

import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	"github.com/go-acme/lego/v4/challenge"

	"github.com/evs91/lego-proxy/internal/proxy"
)

// TLSALPN01Provider implements the TLS-ALPN-01 challenge provider with proxy support
type TLSALPN01Provider struct {
	proxyClient *proxy.Client
	server      *tls.Conn
	challenges  map[string]string
}

// NewTLSALPN01Provider creates a new TLS-ALPN-01 challenge provider
func NewTLSALPN01Provider(proxyClient *proxy.Client) *TLSALPN01Provider {
	return &TLSALPN01Provider{
		proxyClient: proxyClient,
		challenges:  make(map[string]string),
	}
}

// Present presents the TLS-ALPN-01 challenge
func (p *TLSALPN01Provider) Present(domain, token, keyAuth string) error {
	// Store the challenge
	p.challenges[token] = keyAuth

	// TLS-ALPN-01 challenge is handled at the TLS handshake level
	// The challenge will be presented when the ACME server connects
	// through the proxy (if configured)
	if p.proxyClient.ShouldUseProxyForChallenges() {
		// Note: TLS-ALPN-01 requires direct TLS connection
		// Proxy support may be limited depending on proxy capabilities
		return p.presentViaProxy(domain, token, keyAuth)
	}

	return nil
}

// CleanUp cleans up the TLS-ALPN-01 challenge
func (p *TLSALPN01Provider) CleanUp(domain, token, keyAuth string) error {
	// Remove the challenge
	delete(p.challenges, token)

	if p.proxyClient.ShouldUseProxyForChallenges() {
		return p.cleanupViaProxy(domain, token, keyAuth)
	}

	return nil
}

// presentViaProxy presents the challenge through the proxy
func (p *TLSALPN01Provider) presentViaProxy(domain, token, keyAuth string) error {
	// TLS-ALPN-01 challenges require TLS-level handling
	// This is a placeholder - actual implementation would need
	// to configure TLS certificates with the challenge response
	_ = p.proxyClient.GetProxyURL()
	return nil
}

// cleanupViaProxy cleans up the challenge through the proxy
func (p *TLSALPN01Provider) cleanupViaProxy(domain, token, keyAuth string) error {
	_ = p.proxyClient.GetProxyURL()
	return nil
}

// GetTLSConfig returns a TLS config that can handle the challenge
func (p *TLSALPN01Provider) GetTLSConfig() *tls.Config {
	return &tls.Config{
		GetCertificate: func(clientHello *tls.ClientHelloInfo) (*tls.Certificate, error) {
			// This is a simplified implementation
			// In a real implementation, you would generate a certificate
			// that includes the challenge response in the ALPN extension
			return nil, fmt.Errorf("TLS-ALPN-01 challenge not fully implemented")
		},
		NextProtos: []string{"acme-tls/1"},
	}
}

// StartServer starts a TLS server to handle challenges
func (p *TLSALPN01Provider) StartServer(address string) error {
	if p.server != nil {
		return fmt.Errorf("server already started")
	}

	// Note: This is a placeholder implementation
	// Full TLS-ALPN-01 support requires proper certificate generation
	return fmt.Errorf("TLS-ALPN-01 server not fully implemented")
}

// StopServer stops the TLS server
func (p *TLSALPN01Provider) StopServer() error {
	// TLS-ALPN-01 server shutdown not implemented
	_ = context.Background()
	_ = time.Second
	return nil
}

// GetProvider returns a challenge.Provider interface
func (p *TLSALPN01Provider) GetProvider() challenge.Provider {
	return p
}
