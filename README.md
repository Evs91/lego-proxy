# ACME Proxy Provider for Traefik

A custom ACME (Automatic Certificate Management Environment) provider for Traefik that utilizes an HTTP proxy for all ACME communications and supports External Account Binding (EAB).

## Features

- **HTTP Proxy Support**: All ACME requests are routed through a configurable HTTP proxy
- **External Account Binding (EAB)**: Full support for EAB required by some ACME CAs
- **Multiple Challenge Types**: Supports HTTP-01 and TLS-ALPN-01 challenges
- **Traefik Compatible**: Generates certificates in Traefik's `acme.json` format
- **Traefik Plugin**: Optional Traefik plugin for dynamic certificate management
- **Flexible Configuration**: YAML-based configuration with environment variable support

## Requirements

- Go 1.21 or later
- Access to an HTTP proxy server
- ACME CA server (e.g., Let's Encrypt)
- EAB credentials (if required by your CA)

## Installation

```bash
git clone https://github.com/corpform0/lego-proxy.git
cd lego-proxy
go build -o lego-proxy ./cmd/lego-proxy
```

## Configuration

Create a configuration file (see `config/config.yaml.example` for a template):

```yaml
acme:
  caServer: "https://acme-staging-v02.api.letsencrypt.org/directory"
  email: "your-email@example.com"
  storage: "/var/lib/traefik/acme.json"

proxy:
  url: "proxy.example.com"
  port: 48999
  useProxyForChallenges: true
  # Optional: username and password for proxy authentication
  # username: "proxyuser"
  # password: "proxypass"

eab:
  kid: "${ACME_EAB_KID}"
  hmac: "${ACME_EAB_HMAC}"

certificates:
  - domains:
      - "example.com"
      - "www.example.com"
    keyType: "RSA4096"

challenges:
  http01:
    enabled: true
    entryPoint: "web"
  tlsalpn01:
    enabled: true
    entryPoint: "websecure"
```

### Configuration Options

#### ACME Configuration
- `acme.caServer`: ACME CA server directory URL
- `acme.email`: Email address for account registration
- `acme.storage`: Path to store certificates (Traefik-compatible format)

#### Proxy Configuration
- `proxy.url`: Proxy server hostname or IP address
- `proxy.port`: Proxy server port
- `proxy.useProxyForChallenges`: Whether to route challenge responses through proxy
- `proxy.username`: (Optional) Proxy authentication username
- `proxy.password`: (Optional) Proxy authentication password

#### EAB Configuration
- `eab.kid`: Key Identifier from your CA (supports environment variables)
- `eab.hmac`: HMAC key from your CA in Base64 URL Encoding (supports environment variables)

#### Certificate Configuration
- `certificates[].domains`: List of domains for the certificate
- `certificates[].keyType`: Key type (RSA2048, RSA4096, RSA8192, EC256, EC384)

#### Challenge Configuration
- `challenges.http01.enabled`: Enable HTTP-01 challenge
- `challenges.http01.entryPoint`: Traefik entry point for HTTP-01
- `challenges.tlsalpn01.enabled`: Enable TLS-ALPN-01 challenge
- `challenges.tlsalpn01.entryPoint`: Traefik entry point for TLS-ALPN-01

## Usage

### Basic Usage

```bash
./lego-proxy -config config/config.yaml
```

### With Environment Variables

Set the EAB credentials as environment variables:

```bash
export ACME_EAB_KID="your-key-identifier"
export ACME_EAB_HMAC="your-hmac-key"
./lego-proxy -config config/config.yaml
```

## How It Works

1. **Proxy Configuration**: The provider creates an HTTP client configured to use the specified proxy for all outbound requests.

2. **ACME Client Setup**: A Lego ACME client is initialized with:
   - Proxy-enabled HTTP client
   - EAB credentials (if configured)
   - Challenge providers for HTTP-01 and/or TLS-ALPN-01

3. **Account Registration**: If the account doesn't exist, it registers with the ACME CA:
   - With EAB if credentials are provided
   - Standard registration otherwise

4. **Certificate Request**: For each certificate configuration:
   - Obtains the certificate using the configured challenge type
   - Saves the certificate and key to disk
   - Updates Traefik's `acme.json` format

5. **Challenge Handling**: 
   - HTTP-01: Serves challenge responses locally or through proxy (if configured)
   - TLS-ALPN-01: Handles TLS-level challenges (requires proxy support for TLS)

## Integration with Traefik

### Option 1: Traefik Plugin (Recommended)

This project includes a Traefik plugin that can be loaded directly by Traefik to provide certificates dynamically. See [plugin/README.md](plugin/README.md) for details.

**Benefits:**
- Automatic certificate management within Traefik
- Dynamic certificate updates without restart
- Integrated with Traefik's plugin system

**Build the plugin:**
```bash
make build-plugin
# or
cd plugin && go build -buildmode=plugin -o acme-proxy-provider.so .
```

### Option 2: Standalone Tool

The generated certificates are saved in Traefik's `acme.json` format, making them compatible with Traefik's certificate resolver. You can:

1. Use this tool to obtain certificates through your proxy
2. Copy the `acme.json` file to Traefik's data directory
3. Configure Traefik to use the certificate resolver pointing to the same `acme.json`

Alternatively, you can use this as a standalone certificate management tool and reference the generated certificate files directly in Traefik.

## Development

### Project Structure

```
.
├── cmd/
│   └── lego-proxy/    # Standalone application
├── plugin/                    # Traefik plugin implementation
│   ├── acme_proxy_provider.go # Main plugin code
│   ├── main.go               # Plugin entry point
│   └── README.md             # Plugin documentation
├── internal/
│   ├── acme/                  # ACME client wrapper
│   ├── challenge/             # Challenge providers
│   ├── config/                # Configuration loading
│   └── proxy/                 # HTTP proxy client
├── config/                    # Configuration files
└── go.mod                     # Go module definition
```

### Building

```bash
go build -o lego-proxy ./cmd/lego-proxy
```

### Testing

```bash
go test ./...
```

## Limitations

- TLS-ALPN-01 challenge support is limited when using proxies, as it requires direct TLS connections
- The proxy must support CONNECT method for HTTPS connections
- Challenge responses through proxy require the proxy server to support the specific challenge type

## License

[Add your license here]

## Contributing

[Add contribution guidelines here]

## References

- [Lego Documentation](https://go-acme.github.io/lego/)
- [Traefik ACME Documentation](https://doc.traefik.io/traefik/reference/install-configuration/tls/certificate-resolvers/acme/)
- [ACME Protocol Specification](https://datatracker.ietf.org/doc/html/rfc8555)
- [External Account Binding](https://datatracker.ietf.org/doc/html/rfc8555#section-7.3.4)
