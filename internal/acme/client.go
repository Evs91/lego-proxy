package acme

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-acme/lego/v4/certificate"
	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/challenge"
	"github.com/go-acme/lego/v4/lego"
	"github.com/go-acme/lego/v4/registration"

	"github.com/evs91/lego-proxy/internal/config"
	"github.com/evs91/lego-proxy/internal/proxy"
)

// Client wraps the Lego ACME client with proxy and EAB support
type Client struct {
	legoClient *lego.Client
	config     *config.Config
	proxy      *proxy.Client
	user       *User
}

// User represents an ACME user account
type User struct {
	Email        string
	Registration *registration.Resource
	key          crypto.PrivateKey
}

// GetEmail returns the user's email
func (u *User) GetEmail() string {
	return u.Email
}

// GetRegistration returns the user's registration
func (u *User) GetRegistration() *registration.Resource {
	return u.Registration
}

// GetPrivateKey returns the user's private key
func (u *User) GetPrivateKey() crypto.PrivateKey {
	return u.key
}

// NewClient creates a new ACME client with proxy and EAB support
func NewClient(cfg *config.Config, proxyClient *proxy.Client) (*Client, error) {
	// Create or load user
	user, err := loadOrCreateUser(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to load or create user: %w", err)
	}

	// Create Lego configuration
	legoConfig := lego.NewConfig(user)
	legoConfig.CADirURL = cfg.ACME.CAServer
	keyType, err := parseKeyType(cfg.Certificates[0].GetKeyType())
	if err != nil {
		return nil, fmt.Errorf("failed to parse key type: %w", err)
	}
	legoConfig.Certificate.KeyType = keyType

	// Create HTTP client with proxy
	httpClient := proxyClient.GetHTTPClient()
	legoConfig.HTTPClient = httpClient

	// Create Lego client
	legoClient, err := lego.NewClient(legoConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create lego client: %w", err)
	}

	// Register user if needed
	if user.Registration == nil {
		var reg *registration.Resource
		if cfg.EAB.HasEAB() {
			// Register with EAB
			// HMAC key should be in Base64 URL Encoding without padding
			reg, err = legoClient.Registration.RegisterWithExternalAccountBinding(registration.RegisterEABOptions{
				TermsOfServiceAgreed: true,
				Kid:                  cfg.EAB.KID,
				HmacEncoded:          cfg.EAB.HMAC, // Should be Base64 URL encoded without padding
			})
		} else {
			// Register without EAB
			reg, err = legoClient.Registration.Register(registration.RegisterOptions{TermsOfServiceAgreed: true})
		}
		if err != nil {
			return nil, fmt.Errorf("failed to register user: %w", err)
		}
		user.Registration = reg
		if err := saveUser(cfg, user); err != nil {
			return nil, fmt.Errorf("failed to save user: %w", err)
		}
	}

	return &Client{
		legoClient: legoClient,
		config:     cfg,
		proxy:      proxyClient,
		user:       user,
	}, nil
}

// ObtainCertificate obtains a certificate for the specified domains
func (c *Client) ObtainCertificate(domains []string, keyType string) (*certificate.Resource, error) {
	request := certificate.ObtainRequest{
		Domains: domains,
		Bundle:  true,
	}

	// Parse key type
	keyTypeParsed, err := parseKeyType(keyType)
	if err != nil {
		return nil, fmt.Errorf("invalid key type: %w", err)
	}

	// Generate private key
	privateKey, err := generatePrivateKey(keyTypeParsed)
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	request.PrivateKey = privateKey

	// Obtain certificate
	cert, err := c.legoClient.Certificate.Obtain(request)
	if err != nil {
		return nil, fmt.Errorf("failed to obtain certificate: %w", err)
	}

	return cert, nil
}

// SetChallengeProvider sets the challenge provider for the specified challenge type
func (c *Client) SetChallengeProvider(challengeType challenge.Type, provider challenge.Provider) {
	switch challengeType {
	case challenge.HTTP01:
		c.legoClient.Challenge.SetHTTP01Provider(provider)
	case challenge.TLSALPN01:
		c.legoClient.Challenge.SetTLSALPN01Provider(provider)
	}
}

// GetLegoClient returns the underlying Lego client
func (c *Client) GetLegoClient() *lego.Client {
	return c.legoClient
}

// loadOrCreateUser loads an existing user or creates a new one
func loadOrCreateUser(cfg *config.Config) (*User, error) {
	storageDir := filepath.Dir(cfg.ACME.Storage)
	if err := os.MkdirAll(storageDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	userFile := filepath.Join(storageDir, "user.json")

	// Try to load existing user
	if data, err := os.ReadFile(userFile); err == nil {
		var userData struct {
			Email        string
			KeyType      string
			PrivateKey   string
			Registration *registration.Resource
		}
		if err := json.Unmarshal(data, &userData); err == nil {
			// Decode private key
			keyBytes, err := base64.StdEncoding.DecodeString(userData.PrivateKey)
			if err == nil {
				privateKey, err := parsePrivateKey(keyBytes, userData.KeyType)
				if err == nil {
					return &User{
						Email:        userData.Email,
						Registration: userData.Registration,
						key:          privateKey,
					}, nil
				}
			}
		}
	}

	// Create new user
	privateKey, err := generatePrivateKey(certcrypto.RSA4096)
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	user := &User{
		Email: cfg.ACME.Email,
		key:   privateKey,
	}

	// Save user
	if err := saveUser(cfg, user); err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	return user, nil
}

// saveUser saves the user to disk
func saveUser(cfg *config.Config, user *User) error {
	storageDir := filepath.Dir(cfg.ACME.Storage)
	if err := os.MkdirAll(storageDir, 0700); err != nil {
		return fmt.Errorf("failed to create storage directory: %w", err)
	}

	userFile := filepath.Join(storageDir, "user.json")

	// Encode private key
	keyBytes, err := x509.MarshalPKCS8PrivateKey(user.key)
	if err != nil {
		return fmt.Errorf("failed to marshal private key: %w", err)
	}
	keyBase64 := base64.StdEncoding.EncodeToString(keyBytes)

	// Determine key type
	keyType := "RSA4096"
	if _, ok := user.key.(*ecdsa.PrivateKey); ok {
		keyType = "EC256"
	}

	userData := struct {
		Email        string
		KeyType      string
		PrivateKey   string
		Registration *registration.Resource
	}{
		Email:        user.Email,
		KeyType:      keyType,
		PrivateKey:   keyBase64,
		Registration: user.Registration,
	}

	data, err := json.MarshalIndent(userData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal user data: %w", err)
	}

	if err := os.WriteFile(userFile, data, 0600); err != nil {
		return fmt.Errorf("failed to write user file: %w", err)
	}

	return nil
}

// generatePrivateKey generates a private key of the specified type
func generatePrivateKey(keyType certcrypto.KeyType) (crypto.PrivateKey, error) {
	switch keyType {
	case certcrypto.RSA2048:
		return rsa.GenerateKey(rand.Reader, 2048)
	case certcrypto.RSA4096:
		return rsa.GenerateKey(rand.Reader, 4096)
	case certcrypto.RSA8192:
		return rsa.GenerateKey(rand.Reader, 8192)
	case certcrypto.EC256:
		return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	case certcrypto.EC384:
		return ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	default:
		return nil, fmt.Errorf("unsupported key type: %v", keyType)
	}
}

// parsePrivateKey parses a private key from bytes
func parsePrivateKey(keyBytes []byte, keyType string) (crypto.PrivateKey, error) {
	key, err := x509.ParsePKCS8PrivateKey(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	return key, nil
}

// parseKeyType parses a key type string to a certcrypto.KeyType
func parseKeyType(keyType string) (certcrypto.KeyType, error) {
	switch strings.ToUpper(keyType) {
	case "RSA2048":
		return certcrypto.RSA2048, nil
	case "RSA4096":
		return certcrypto.RSA4096, nil
	case "RSA8192":
		return certcrypto.RSA8192, nil
	case "EC256", "P256":
		return certcrypto.EC256, nil
	case "EC384", "P384":
		return certcrypto.EC384, nil
	default:
		return certcrypto.RSA4096, fmt.Errorf("unsupported key type: %s", keyType)
	}
}
