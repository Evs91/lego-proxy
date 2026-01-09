package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-acme/lego/v4/certificate"
	legochallenge "github.com/go-acme/lego/v4/challenge"
	"github.com/joho/godotenv"
	"github.com/evs91/lego-proxy/internal/acme"
	"github.com/evs91/lego-proxy/internal/challenge"
	"github.com/evs91/lego-proxy/internal/config"
	"github.com/evs91/lego-proxy/internal/proxy"
)

func main() {
    // Load environment variables from .env file
    err := godotenv.Load()
    if err != nil {
        fmt.Println("Error loading .env file:", err)
    }

	var configPath string
	flag.StringVar(&configPath, "config", "config/config.yaml", "Path to configuration file")
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(1)
	}

	// Create proxy client
	proxyClient, err := proxy.NewClient(&cfg.Proxy)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating proxy client: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Using HTTP proxy: %s\n", proxyClient.GetProxyURL())

	// Create ACME client
	acmeClient, err := acme.NewClient(cfg, proxyClient)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating ACME client: %v\n", err)
		os.Exit(1)
	}

	// Set up challenge providers
	if cfg.Challenges.HTTP01.Enabled {
		http01Provider := challenge.NewHTTP01Provider(proxyClient)
		acmeClient.SetChallengeProvider(legochallenge.HTTP01, http01Provider.GetProvider())
		fmt.Println("HTTP-01 challenge provider configured")
	}

	if cfg.Challenges.TLSALPN01.Enabled {
		tlsalpn01Provider := challenge.NewTLSALPN01Provider(proxyClient)
		acmeClient.SetChallengeProvider(legochallenge.TLSALPN01, tlsalpn01Provider.GetProvider())
		fmt.Println("TLS-ALPN-01 challenge provider configured")
	}

	// Process each certificate request
	for i, certConfig := range cfg.Certificates {
		fmt.Printf("\nProcessing certificate %d/%d for domains: %v\n", i+1, len(cfg.Certificates), certConfig.Domains)

		// Obtain certificate
		certResource, err := acmeClient.ObtainCertificate(certConfig.Domains, certConfig.GetKeyType())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error obtaining certificate: %v\n", err)
			continue
		}

		// Save certificate
		if err := saveCertificate(cfg, certConfig.Domains, certResource); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving certificate: %v\n", err)
			continue
		}

		fmt.Printf("✓ Certificate obtained successfully for: %v\n", certConfig.Domains)
	}

	fmt.Println("\nAll certificates processed successfully!")
}

// saveCertificate saves the certificate to the storage location
func saveCertificate(cfg *config.Config, domains []string, certResource *certificate.Resource) error {
	storageDir := filepath.Dir(cfg.ACME.Storage)
	if err := os.MkdirAll(storageDir, 0700); err != nil {
		return fmt.Errorf("failed to create storage directory: %w", err)
	}

	// Save certificate files
	domain := domains[0]
	certFile := filepath.Join(storageDir, fmt.Sprintf("%s.crt", domain))
	keyFile := filepath.Join(storageDir, fmt.Sprintf("%s.key", domain))

	if err := os.WriteFile(certFile, certResource.Certificate, 0644); err != nil {
		return fmt.Errorf("failed to write certificate: %w", err)
	}

	if err := os.WriteFile(keyFile, certResource.PrivateKey, 0600); err != nil {
		return fmt.Errorf("failed to write private key: %w", err)
	}

	// Save certificate info in Traefik-compatible format
	acmeJSONPath := cfg.ACME.Storage
	if err := saveToACMEJSON(acmeJSONPath, domains, certResource); err != nil {
		return fmt.Errorf("failed to save to acme.json: %w", err)
	}

	return nil
}

// saveToACMEJSON saves certificate to Traefik-compatible acme.json format
func saveToACMEJSON(path string, domains []string, certResource *certificate.Resource) error {
	// Load existing acme.json if it exists
	var acmeData map[string]interface{}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &acmeData); err != nil {
			acmeData = make(map[string]interface{})
		}
	} else {
		acmeData = make(map[string]interface{})
	}

	// Initialize Certificates map if needed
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

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write acme.json: %w", err)
	}

	return nil
}
