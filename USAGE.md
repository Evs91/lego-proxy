# Usage Guide

## Quick Start

1. **Set up environment variables** (if using EAB):
   ```bash
   export ACME_EAB_KID="your-key-identifier"
   export ACME_EAB_HMAC="your-hmac-key-base64-url-encoded"
   ```

2. **Create configuration file**:
   Copy `config/config.yaml.example` to `config/config.yaml` and update with your settings.

3. **Build the application**:
   ```bash
   make build
   # or
   go build -o lego-proxy ./cmd/lego-proxy
   ```

4. **Run the application**:
   ```bash
   ./lego-proxy -config config/config.yaml
   ```

## Configuration Examples

### Basic Configuration (No EAB)

```yaml
acme:
  caServer: "https://acme-staging-v02.api.letsencrypt.org/directory"
  email: "your-email@example.com"
  storage: "/var/lib/traefik/acme.json"

proxy:
  url: "proxy.example.com"
  port: 8080
  useProxyForChallenges: false

certificates:
  - domains:
      - "example.com"
    keyType: "RSA4096"

challenges:
  http01:
    enabled: true
    entryPoint: "web"
```

### With EAB and Proxy Authentication

```yaml
acme:
  caServer: "https://acme.example.com/directory"
  email: "your-email@example.com"
  storage: "/var/lib/traefik/acme.json"

proxy:
  url: "proxy.example.com"
  port: 48999
  useProxyForChallenges: true
  username: "proxyuser"
  password: "proxypass"

eab:
  kid: "${ACME_EAB_KID}"
  hmac: "${ACME_EAB_HMAC}"

certificates:
  - domains:
      - "example.com"
      - "*.example.com"
    keyType: "EC256"

challenges:
  http01:
    enabled: true
    entryPoint: "web"
  tlsalpn01:
    enabled: true
    entryPoint: "websecure"
```

### Wildcard Certificate

```yaml
acme:
  caServer: "https://acme-v02.api.letsencrypt.org/directory"
  email: "your-email@example.com"
  storage: "/var/lib/traefik/acme.json"

proxy:
  url: "proxy.example.com"
  port: 48999
  useProxyForChallenges: true

eab:
  kid: "${ACME_EAB_KID}"
  hmac: "${ACME_EAB_HMAC}"

certificates:
  - domains:
      - "*.example.com"
      - "example.com"  # Include root domain
    keyType: "RSA4096"

challenges:
  http01:
    enabled: true
    entryPoint: "web"
```

## Integration with Traefik

### Option 1: Use Generated acme.json

1. Run the tool to generate certificates:
   ```bash
   ./lego-proxy -config config/config.yaml
   ```

2. Copy the generated `acme.json` to Traefik's data directory:
   ```bash
   cp /var/lib/traefik/acme.json /path/to/traefik/data/acme.json
   ```

3. Configure Traefik to use the certificate resolver:
   ```yaml
   certificatesResolvers:
     myresolver:
       acme:
         email: your-email@example.com
         storage: /path/to/traefik/data/acme.json
         httpChallenge:
           entryPoint: web
   ```

### Option 2: Use Certificate Files Directly

The tool also generates individual certificate files:
- `{domain}.crt` - Certificate file
- `{domain}.key` - Private key file

You can reference these directly in Traefik's TLS configuration.

## Troubleshooting

### Proxy Connection Issues

If you encounter proxy connection errors:

1. Verify proxy URL and port are correct
2. Check if proxy requires authentication
3. Ensure proxy supports HTTP CONNECT method for HTTPS
4. Test proxy connectivity:
   ```bash
   curl -x http://proxy.example.com:48999 https://www.google.com
   ```

### EAB Registration Failures

If EAB registration fails:

1. Verify KID and HMAC are correct
2. Ensure HMAC is in Base64 URL Encoding without padding
3. Check that your CA requires EAB (some CAs don't)
4. Verify environment variables are set correctly:
   ```bash
   echo $ACME_EAB_KID
   echo $ACME_EAB_HMAC
   ```

### Challenge Failures

If challenges fail:

1. For HTTP-01: Ensure port 80 is accessible through the proxy
2. For TLS-ALPN-01: Ensure port 443 is accessible through the proxy
3. Check DNS records point to the correct IP
4. Verify `useProxyForChallenges` setting matches your network setup

### Certificate Generation Issues

If certificate generation fails:

1. Check domain ownership (DNS records)
2. Verify challenge type is appropriate for your setup
3. Check ACME CA rate limits
4. Review logs for specific error messages

## Advanced Usage

### Custom Key Types

Supported key types:
- `RSA2048` - RSA 2048-bit
- `RSA4096` - RSA 4096-bit (default)
- `RSA8192` - RSA 8192-bit
- `EC256` - ECDSA P-256
- `EC384` - ECDSA P-384

### Multiple Certificates

You can request multiple certificates in a single run:

```yaml
certificates:
  - domains:
      - "example.com"
    keyType: "RSA4096"
  - domains:
      - "another.com"
      - "www.another.com"
    keyType: "EC256"
```

### Environment Variable Substitution

The configuration supports environment variable substitution using `${VAR_NAME}` syntax:

```yaml
eab:
  kid: "${ACME_EAB_KID}"
  hmac: "${ACME_EAB_HMAC}"
```

## Security Considerations

1. **Never commit sensitive data**: Use environment variables for EAB credentials
2. **File permissions**: Ensure `acme.json` and certificate files have appropriate permissions (0600)
3. **Proxy credentials**: Store proxy credentials securely, use environment variables when possible
4. **Storage location**: Store certificates in a secure, backed-up location

## See Also

- [README.md](README.md) - Project overview and features
- [config/config.yaml.example](config/config.yaml.example) - Configuration template
