package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-acme/lego/v4/certificate"
	legochallenge "github.com/go-acme/lego/v4/challenge"
	"github.com/traefik/genconf/dynamic"
	
	"github.com/evs91/lego-proxy/internal/acme"
	"github.com/evs91/lego-proxy/internal/challenge"
	"github.com/evs91/lego-proxy/internal/config"
	"github.com/evs91/lego-proxy/internal/proxy"
)

// ACMEProxyProvider is a Traefik plugin that provides TLS certificates via ACME with HTTP proxy support
type ACMEProxyProvider struct {
	config      *Config
	certStore   map[string]*tls.Certificate
	certMutex   sync.RWMutex
	stopCh      chan struct{}
	acmeClient  *acme.Client
	proxyClient *proxy.Client
	cfg         *config.Config
}

// CreateConfig creates the default plugin configuration
func CreateConfig() *Config {
	return &Config{
		ACME: ACMEPluginConfig{
			CAServer: "https://acme-staging-v02.api.letsencrypt.org/directory",
			Storage:  "/var/lib/traefik/acme.json",
		},
		Proxy: ProxyPluginConfig{
			Port: 8080,
		},
		Certificates: []CertificatePluginConfig{},
		Challenges: ChallengesPluginConfig{},
	}
}

// New creates a new ACMEProxyProvider plugin
func New(ctx context.Context, pluginConfig *Config, name string) (plugin.Provider, error) {
	// Convert plugin config to internal config format
	cfg := convertPluginConfigToConfig(pluginConfig)
	
	// Create proxy client
	proxyClient, err := proxy.NewClient(&cfg.Proxy)
	if err != nil {
		return nil, fmt.Errorf("failed to create proxy client: %w", err)
	}

	// Create ACME client
	acmeClient, err := acme.NewClient(cfg, proxyClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create ACME client: %w", err)
	}

	// Set up challenge providers
	if cfg.Challenges.HTTP01.Enabled {
		http01Provider := challenge.NewHTTP01Provider(proxyClient)
		acmeClient.SetChallengeProvider(legochallenge.HTTP01, http01Provider.GetProvider())
	}

	if cfg.Challenges.TLSALPN01.Enabled {
		tlsalpn01Provider := challenge.NewTLSALPN01Provider(proxyClient)
		acmeClient.SetChallengeProvider(legochallenge.TLSALPN01, tlsalpn01Provider.GetProvider())
	}

	p := &ACMEProxyProvider{
		config:      pluginConfig,
		certStore:   make(map[string]*tls.Certificate),
		stopCh:      make(chan struct{}),
		acmeClient:  acmeClient,
		proxyClient: proxyClient,
		cfg:         cfg,
	}

	// Load existing certificates
	if err := p.loadCertificates(); err != nil {
		return nil, fmt.Errorf("failed to load certificates: %w", err)
	}

	return p, nil
}

// Init initializes the provider
func (p *ACMEProxyProvider) Init() error {
	// Start certificate management goroutines
	go p.renewCertificates()
	go p.obtainInitialCertificates()
	return nil
}

// Provide provides the dynamic configuration with certificates
func (p *ACMEProxyProvider) Provide(cfgChan chan<- json.Marshaler) error {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Send initial configuration
	cfg := p.buildDynamicConfig()
	if cfg != nil {
		cfgChan <- cfg
	}

	for {
		select {
		case <-p.stopCh:
			return nil
		case <-ticker.C:
			// Reload certificates and send updated configuration
			if err := p.loadCertificates(); err != nil {
				continue
			}
			cfg := p.buildDynamicConfig()
			if cfg != nil {
				cfgChan <- cfg
			}
		}
	}
}

// Stop stops the provider
func (p *ACMEProxyProvider) Stop() error {
	close(p.stopCh)
	return nil
}

// convertPluginConfigToConfig converts plugin config to internal config format
func convertPluginConfigToConfig(pluginConfig *Config) *config.Config {
	certConfigs := make([]config.CertificateConfig, len(pluginConfig.Certificates))
	for i, pc := range pluginConfig.Certificates {
		certConfigs[i] = config.CertificateConfig{
			Domains: pc.Domains,
			KeyType: pc.KeyType,
		}
	}

	return &config.Config{
		ACME: config.ACMEConfig{
			CAServer: pluginConfig.ACME.CAServer,
			Email:    pluginConfig.ACME.Email,
			Storage:  pluginConfig.ACME.Storage,
		},
		Proxy: config.ProxyConfig{
			URL:                pluginConfig.Proxy.URL,
			Port:               pluginConfig.Proxy.Port,
			UseProxyForChallenges: pluginConfig.Proxy.UseProxyForChallenges,
			Username:           pluginConfig.Proxy.Username,
			Password:           pluginConfig.Proxy.Password,
		},
		EAB: config.EABConfig{
			KID:  pluginConfig.EAB.KID,
			HMAC: pluginConfig.EAB.HMAC,
		},
		Certificates: certConfigs,
		Challenges: config.ChallengesConfig{
			HTTP01: config.HTTP01Config{
				Enabled:    pluginConfig.Challenges.HTTP01.Enabled,
				EntryPoint: pluginConfig.Challenges.HTTP01.EntryPoint,
			},
			TLSALPN01: config.TLSALPN01Config{
				Enabled:    pluginConfig.Challenges.TLSALPN01.Enabled,
				EntryPoint: pluginConfig.Challenges.TLSALPN01.EntryPoint,
			},
		},
	}
}

// loadCertificates loads certificates from storage
func (p *ACMEProxyProvider) loadCertificates() error {
	storagePath := p.cfg.ACME.Storage
	if storagePath == "" {
		return nil
	}

	data, err := os.ReadFile(storagePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to read storage file: %w", err)
	}

	var acmeData struct {
		Certificates []struct {
			Domain struct {
				Main string   `json:"Main"`
				SANs []string `json:"SANs"`
			} `json:"Domain"`
			Certificate string `json:"Certificate"`
			Key         string `json:"Key"`
		} `json:"Certificates"`
	}

	if err := json.Unmarshal(data, &acmeData); err != nil {
		return fmt.Errorf("failed to parse acme.json: %w", err)
	}

	p.certMutex.Lock()
	defer p.certMutex.Unlock()

	// Clear existing certificates
	p.certStore = make(map[string]*tls.Certificate)

	for _, cert := range acmeData.Certificates {
		domains := append([]string{cert.Domain.Main}, cert.Domain.SANs...)
		tlsCert, err := p.parseCertificate(cert.Certificate, cert.Key)
		if err != nil {
			continue
		}

		for _, domain := range domains {
			p.certStore[domain] = tlsCert
		}
	}

	return nil
}

// parseCertificate parses PEM-encoded certificate and key
func (p *ACMEProxyProvider) parseCertificate(certPEM, keyPEM string) (*tls.Certificate, error) {
	certBlock, _ := pem.Decode([]byte(certPEM))
	if certBlock == nil {
		return nil, fmt.Errorf("failed to decode certificate PEM")
	}

	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse certificate: %w", err)
	}

	keyBlock, _ := pem.Decode([]byte(keyPEM))
	if keyBlock == nil {
		return nil, fmt.Errorf("failed to decode key PEM")
	}

	var key interface{}
	switch keyBlock.Type {
	case "RSA PRIVATE KEY":
		key, err = x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	case "PRIVATE KEY":
		key, err = x509.ParsePKCS8PrivateKey(keyBlock.Bytes)
	case "EC PRIVATE KEY":
		key, err = x509.ParseECPrivateKey(keyBlock.Bytes)
	default:
		return nil, fmt.Errorf("unsupported key type: %s", keyBlock.Type)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	return &tls.Certificate{
		Certificate: [][]byte{cert.Raw},
		PrivateKey:  key,
		Leaf:        cert,
	}, nil
}

// buildDynamicConfig builds the dynamic configuration with certificates
func (p *ACMEProxyProvider) buildDynamicConfig() *dynamic.Configuration {
	p.certMutex.RLock()
	defer p.certMutex.RUnlock()

	if len(p.certStore) == 0 {
		return &dynamic.Configuration{
			TLS: &dynamic.TLSConfiguration{},
		}
	}

	// Build certificate stores for Traefik
	stores := make(map[string]*dynamic.TLSStore)
	storeName := "acme-proxy-store"
	
	certs := make([]*tls.Certificate, 0, len(p.certStore))
	seenCerts := make(map[string]bool)
	
	for domain, cert := range p.certStore {
		certKey := fmt.Sprintf("%x", cert.Leaf.SerialNumber)
		if !seenCerts[certKey] {
			certs = append(certs, cert)
			seenCerts[certKey] = true
		}
	}

	stores[storeName] = &dynamic.TLSStore{
		DefaultCertificate: &dynamic.Certificate{
			// Traefik will use certificates from the store
		},
	}

	return &dynamic.Configuration{
		TLS: &dynamic.TLSConfiguration{
			Stores: stores,
		},
	}
}

// obtainInitialCertificates obtains certificates for configured domains
func (p *ACMEProxyProvider) obtainInitialCertificates() {
	// Wait a bit for Traefik to be ready
	time.Sleep(5 * time.Second)

	for _, certConfig := range p.cfg.Certificates {
		// Check if we already have a certificate for these domains
		hasCert := false
		p.certMutex.RLock()
		for _, domain := range certConfig.Domains {
			if _, exists := p.certStore[domain]; exists {
				hasCert = true
				break
			}
		}
		p.certMutex.RUnlock()

		if hasCert {
			continue
		}

		// Obtain certificate
		certResource, err := p.acmeClient.ObtainCertificate(certConfig.Domains, certConfig.GetKeyType())
		if err != nil {
			fmt.Printf("Failed to obtain certificate for %v: %v\n", certConfig.Domains, err)
			continue
		}

		// Save certificate (this will trigger a reload)
		if err := p.saveCertificate(certConfig.Domains, certResource); err != nil {
			fmt.Printf("Failed to save certificate for %v: %v\n", certConfig.Domains, err)
			continue
		}

		// Reload certificates
		p.loadCertificates()
	}
}

// saveCertificate saves a certificate to storage
func (p *ACMEProxyProvider) saveCertificate(domains []string, certResource *certificate.Resource) error {
	storagePath := p.cfg.ACME.Storage
	storageDir := filepath.Dir(storagePath)
	if err := os.MkdirAll(storageDir, 0700); err != nil {
		return fmt.Errorf("failed to create storage directory: %w", err)
	}

	// Load existing acme.json
	var acmeData map[string]interface{}
	if data, err := os.ReadFile(storagePath); err == nil {
		if err := json.Unmarshal(data, &acmeData); err != nil {
			acmeData = make(map[string]interface{})
		}
	} else {
		acmeData = make(map[string]interface{})
	}

	// Initialize Certificates array
	if acmeData["Certificates"] == nil {
		acmeData["Certificates"] = []interface{}{}
	}

	certificates, ok := acmeData["Certificates"].([]interface{})
	if !ok {
		certificates = []interface{}{}
	}

	// Create certificate entry
	certEntry := map[string]interface{}{
		"Domain": map[string]interface{}{
			"Main": domains[0],
			"SANs": domains[1:],
		},
		"Certificate": string(certResource.Certificate),
		"Key":         string(certResource.PrivateKey),
	}

	// Add to certificates list
	certificates = append(certificates, certEntry)
	acmeData["Certificates"] = certificates

	// Write back to file
	data, err := json.MarshalIndent(acmeData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal acme.json: %w", err)
	}

	if err := os.WriteFile(storagePath, data, 0600); err != nil {
		return fmt.Errorf("failed to write acme.json: %w", err)
	}

	return nil
}

// renewCertificates periodically checks and renews certificates
func (p *ACMEProxyProvider) renewCertificates() {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopCh:
			return
		case <-ticker.C:
			p.checkAndRenew()
		}
	}
}

// checkAndRenew checks certificates and renews if needed
func (p *ACMEProxyProvider) checkAndRenew() {
	p.certMutex.RLock()
	certsToCheck := make(map[string]*tls.Certificate)
	for domain, cert := range p.certStore {
		certsToCheck[domain] = cert
	}
	p.certMutex.RUnlock()

	now := time.Now()
	for domain, cert := range certsToCheck {
		if cert.Leaf == nil {
			continue
		}

		// Renew if certificate expires in less than 30 days
		if cert.Leaf.NotAfter.Sub(now) < 30*24*time.Hour {
			fmt.Printf("Certificate for %s expires soon, renewal needed\n", domain)
			// Find the certificate config for this domain
			for _, certConfig := range p.cfg.Certificates {
				for _, d := range certConfig.Domains {
					if strings.EqualFold(d, domain) {
						// Renew certificate
						certResource, err := p.acmeClient.ObtainCertificate(certConfig.Domains, certConfig.GetKeyType())
						if err != nil {
							fmt.Printf("Failed to renew certificate for %v: %v\n", certConfig.Domains, err)
							continue
						}
						if err := p.saveCertificate(certConfig.Domains, certResource); err != nil {
							fmt.Printf("Failed to save renewed certificate: %v\n", err)
							continue
						}
						p.loadCertificates()
						break
					}
				}
			}
		}
	}
}
