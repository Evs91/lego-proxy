# Traefik Plugin Integration Guide

This document explains how to integrate the ACME Proxy Provider with Traefik as a native plugin.

## Understanding Traefik's Certificate System

Traefik manages TLS certificates through **Certificate Resolvers**. The built-in resolvers are:
- `acme` - Automatic Certificate Management Environment (Let's Encrypt, etc.)
- `file` - File-based certificate storage

Traefik's plugin system is designed for:
- HTTP Middleware plugins
- Provider plugins (for dynamic configuration)

## Integration Approaches

### Approach 1: File-Based Certificate Resolver (Recommended)

This is the most reliable and compatible approach:

1. **Use the standalone tool** to generate certificates:
   ```bash
   ./lego-proxy -config config/config.yaml
   ```

2. **Configure Traefik** to use the file certificate resolver:
   ```yaml
   certificatesResolvers:
     file:
       acme:
         storage: /data/certificates/acme.json
         email: your-email@example.com
   ```

3. **Set up automatic renewal**:
   - Use a cron job or scheduler
   - Run the tool periodically to renew certificates
   - Traefik will automatically reload certificates from the file

**Advantages:**
- ✅ Fully compatible with Traefik
- ✅ No plugin compilation needed
- ✅ Works with all Traefik versions
- ✅ Simple and reliable

### Approach 2: Traefik Plugin (Experimental)

The plugin approach provides dynamic certificate management:

1. **Build the plugin**:
   ```bash
   make build-plugin
   ```

2. **Configure Traefik** to load the plugin:
   ```yaml
   experimental:
     plugins:
       acmeProxy:
         moduleName: github.com/corpform0/lego-proxy/plugin
         version: v0.1.0
   ```

3. **Configure the plugin**:
   ```yaml
   providers:
     plugin:
       acmeProxy:
         acme:
           caServer: "https://acme-staging-v02.api.letsencrypt.org/directory"
           email: "your-email@example.com"
           storage: "/data/acme.json"
         proxy:
           url: "proxy.example.com"
           port: 48999
         eab:
           kid: "${ACME_EAB_KID}"
           hmac: "${ACME_EAB_HMAC}"
   ```

**Limitations:**
- ⚠️ Requires plugin compilation
- ⚠️ Must match Traefik's Go version
- ⚠️ Plugin system may have limitations for certificate providers
- ⚠️ Less tested than file-based approach

### Approach 3: Hybrid Approach

Combine both approaches:

1. Use the standalone tool for initial certificate generation
2. Use the plugin for automatic renewal and updates
3. Fall back to file-based resolver if plugin fails

## Docker Compose Example

### File-Based Approach

```yaml
services:
  cert-generator:
    build: .
    volumes:
      - ./data/certificates:/data/certificates
    environment:
      - ACME_EAB_KID=${ACME_EAB_KID}
      - ACME_EAB_HMAC=${ACME_EAB_HMAC}
    command: ["-config", "/app/config/config.yaml"]
    profiles:
      - cert-gen

  traefik:
    image: traefik:v3.0
    volumes:
      - ./data/certificates:/data/certificates:ro
      - ./traefik.yml:/etc/traefik/traefik.yml:ro
    command:
      - --configfile=/etc/traefik/traefik.yml
```

### Plugin-Based Approach

```yaml
services:
  traefik:
    image: traefik:v3.0
    volumes:
      - ./plugins:/plugins
      - ./data:/data
    command:
      - --experimental.plugins.acmeProxy.moduleName=github.com/corpform0/lego-proxy/plugin
      - --providers.plugin.acmeProxy.acme.email=your-email@example.com
      - --providers.plugin.acmeProxy.proxy.url=proxy.example.com
      - --providers.plugin.acmeProxy.proxy.port=48999
```

## Recommendation

For production use, we recommend **Approach 1 (File-Based)** because:

1. It's the most compatible with Traefik's architecture
2. It's simpler and more reliable
3. It doesn't require plugin compilation
4. It works with all Traefik versions
5. Certificate renewal can be handled by external schedulers (cron, systemd timers, etc.)

The plugin approach (Approach 2) is available for experimentation and may be useful if you need dynamic certificate management within Traefik, but it requires more setup and testing.

## Certificate Renewal

### With Standalone Tool

Set up a cron job or systemd timer:

```bash
# Cron example (runs daily at 2 AM)
0 2 * * * /path/to/lego-proxy -config /path/to/config.yaml
```

### With Plugin

The plugin automatically handles renewal, checking certificates daily and renewing when they expire within 30 days.

## Troubleshooting

### Plugin Not Loading

- Ensure plugin is built with the same Go version as Traefik
- Check plugin file permissions
- Verify plugin path in Traefik configuration
- Check Traefik logs for plugin errors

### Certificates Not Updating

- Verify storage path is writable
- Check ACME account registration
- Verify proxy connectivity
- Review challenge provider configuration

### File-Based Approach Issues

- Ensure `acme.json` file permissions (0600)
- Verify Traefik has read access
- Check file path in certificate resolver configuration
- Restart Traefik after certificate updates (or use file watcher)
