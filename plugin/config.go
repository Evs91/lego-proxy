package main

import "encoding/json"

// Provider is the interface that Traefik plugins must implement
type Provider interface {
	Init() error
	Provide(cfgChan chan<- json.Marshaler) error
	Stop() error
}

// Config represents the plugin configuration
type Config struct {
	ACME        ACMEPluginConfig        `json:"acme"`
	Proxy       ProxyPluginConfig       `json:"proxy"`
	EAB         EABPluginConfig         `json:"eab"`
	Certificates []CertificatePluginConfig `json:"certificates"`
	Challenges  ChallengesPluginConfig  `json:"challenges"`
}

// ACMEPluginConfig holds ACME server configuration
type ACMEPluginConfig struct {
	CAServer string `json:"caServer"`
	Email    string `json:"email"`
	Storage  string `json:"storage"`
}

// ProxyPluginConfig holds HTTP proxy configuration
type ProxyPluginConfig struct {
	URL                string `json:"url"`
	Port               int    `json:"port"`
	UseProxyForChallenges bool `json:"useProxyForChallenges"`
	Username           string `json:"username,omitempty"`
	Password           string `json:"password,omitempty"`
}

// EABPluginConfig holds External Account Binding configuration
type EABPluginConfig struct {
	KID  string `json:"kid"`
	HMAC string `json:"hmac"`
}

// CertificatePluginConfig holds certificate request configuration
type CertificatePluginConfig struct {
	Domains []string `json:"domains"`
	KeyType string   `json:"keyType"`
}

// ChallengesPluginConfig holds challenge type configuration
type ChallengesPluginConfig struct {
	HTTP01    HTTP01PluginConfig    `json:"http01"`
	TLSALPN01 TLSALPN01PluginConfig `json:"tlsalpn01"`
}

// HTTP01PluginConfig holds HTTP-01 challenge configuration
type HTTP01PluginConfig struct {
	Enabled    bool   `json:"enabled"`
	EntryPoint string `json:"entryPoint"`
}

// TLSALPN01PluginConfig holds TLS-ALPN-01 challenge configuration
type TLSALPN01PluginConfig struct {
	Enabled    bool   `json:"enabled"`
	EntryPoint string `json:"entryPoint"`
}
