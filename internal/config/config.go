package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	ACME        ACMEConfig        `yaml:"acme"`
	Proxy       ProxyConfig       `yaml:"proxy"`
	EAB         EABConfig         `yaml:"eab"`
	Certificates []CertificateConfig `yaml:"certificates"`
	Challenges  ChallengesConfig  `yaml:"challenges"`
}

// ACMEConfig holds ACME server configuration
type ACMEConfig struct {
	CAServer string `yaml:"caServer"`
	Email    string `yaml:"email"`
	Storage  string `yaml:"storage"`
}

// ProxyConfig holds HTTP proxy configuration
type ProxyConfig struct {
	URL                string `yaml:"url"`
	Port               int    `yaml:"port"`
	UseProxyForChallenges bool `yaml:"useProxyForChallenges"`
	Username           string `yaml:"username,omitempty"`
	Password           string `yaml:"password,omitempty"`
}

// EABConfig holds External Account Binding configuration
type EABConfig struct {
	KID  string `yaml:"kid"`
	HMAC string `yaml:"hmac"`
}

// CertificateConfig holds certificate request configuration
type CertificateConfig struct {
	Domains []string `yaml:"domains"`
	KeyType string   `yaml:"keyType"`
}

// ChallengesConfig holds challenge type configuration
type ChallengesConfig struct {
	HTTP01    HTTP01Config    `yaml:"http01"`
	TLSALPN01 TLSALPN01Config `yaml:"tlsalpn01"`
}

// HTTP01Config holds HTTP-01 challenge configuration
type HTTP01Config struct {
	Enabled    bool   `yaml:"enabled"`
	EntryPoint string `yaml:"entryPoint"`
}

// TLSALPN01Config holds TLS-ALPN-01 challenge configuration
type TLSALPN01Config struct {
	Enabled    bool   `yaml:"enabled"`
	EntryPoint string `yaml:"entryPoint"`
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Resolve environment variables
	if err := config.resolveEnvVars(); err != nil {
		return nil, fmt.Errorf("failed to resolve environment variables: %w", err)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// resolveEnvVars replaces ${VAR} patterns with environment variable values
func (c *Config) resolveEnvVars() error {
	// Resolve EAB KID
	if strings.HasPrefix(c.EAB.KID, "${") && strings.HasSuffix(c.EAB.KID, "}") {
		varName := strings.TrimPrefix(strings.TrimSuffix(c.EAB.KID, "}"), "${")
		c.EAB.KID = os.Getenv(varName)
	}

	// Resolve EAB HMAC
	if strings.HasPrefix(c.EAB.HMAC, "${") && strings.HasSuffix(c.EAB.HMAC, "}") {
		varName := strings.TrimPrefix(strings.TrimSuffix(c.EAB.HMAC, "}"), "${")
		c.EAB.HMAC = os.Getenv(varName)
	}

	return nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.ACME.Email == "" {
		return fmt.Errorf("acme.email is required")
	}

	if c.ACME.Storage == "" {
		return fmt.Errorf("acme.storage is required")
	}

	if c.Proxy.URL == "" {
		return fmt.Errorf("proxy.url is required")
	}

	if c.Proxy.Port <= 0 || c.Proxy.Port > 65535 {
		return fmt.Errorf("proxy.port must be between 1 and 65535")
	}

	if len(c.Certificates) == 0 {
		return fmt.Errorf("at least one certificate configuration is required")
	}

	// Validate challenge configuration
	if !c.Challenges.HTTP01.Enabled && !c.Challenges.TLSALPN01.Enabled {
		return fmt.Errorf("at least one challenge type must be enabled")
	}

	if c.Challenges.HTTP01.Enabled && c.Challenges.HTTP01.EntryPoint == "" {
		return fmt.Errorf("http01.entryPoint is required when http01 is enabled")
	}

	if c.Challenges.TLSALPN01.Enabled && c.Challenges.TLSALPN01.EntryPoint == "" {
		return fmt.Errorf("tlsalpn01.entryPoint is required when tlsalpn01 is enabled")
	}

	return nil
}

// GetProxyURL returns the full proxy URL
func (p *ProxyConfig) GetProxyURL() string {
	return fmt.Sprintf("http://%s:%d", p.URL, p.Port)
}

// HasEAB returns true if EAB is configured
func (e *EABConfig) HasEAB() bool {
	return e.KID != "" && e.HMAC != ""
}

// GetKeyType returns the key type, defaulting to RSA4096 if not specified
func (c *CertificateConfig) GetKeyType() string {
	if c.KeyType == "" {
		return "RSA4096"
	}
	return c.KeyType
}

// ParseKeyType parses the key type string and returns the corresponding constant
func ParseKeyType(keyType string) (string, error) {
	switch strings.ToUpper(keyType) {
	case "RSA2048", "RSA4096", "RSA8192":
		return keyType, nil
	case "EC256", "P256":
		return "EC256", nil
	case "EC384", "P384":
		return "EC384", nil
	default:
		return "", fmt.Errorf("unsupported key type: %s", keyType)
	}
}

// GetIntEnv returns an integer environment variable or default value
func GetIntEnv(key string, defaultValue int) int {
	if val := os.Getenv(key); val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			return intVal
		}
	}
	return defaultValue
}
