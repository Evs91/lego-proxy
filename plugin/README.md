# Traefik ACME Proxy Plugin

This is a Traefik plugin that provides TLS certificates via ACME with HTTP proxy support and External Account Binding (EAB).

## Building the Plugin

To build the plugin as a shared library that Traefik can load:

```bash
cd plugin
go build -buildmode=plugin -o acme-proxy-provider.so .
```

## Using with Traefik

### Static Configuration

Add the plugin to Traefik's static configuration:

```yaml
experimental:
  plugins:
    acmeProxy:
      moduleName: github.com/evs91/lego-proxy/plugin
      version: v0.1.0
```

### Dynamic Configuration

Configure the plugin in Traefik's dynamic configuration:

```yaml
providers:
  plugin:
    acmeProxy:
      acme:
        caServer: "https://acme-staging-v02.api.letsencrypt.org/directory"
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

### Docker Compose Example

```yaml
services:
  traefik:
    image: traefik:v3.0
    volumes:
      - ./plugins:/plugins
      - ./data:/data
    command:
      - --experimental.plugins.acmeProxy.moduleName=github.com/evs91/lego-proxy/plugin
      - --experimental.plugins.acmeProxy.version=v0.1.0
      - --providers.plugin.acmeProxy.acme.caServer=https://acme-staging-v02.api.letsencrypt.org/directory
      - --providers.plugin.acmeProxy.acme.email=your-email@example.com
      - --providers.plugin.acmeProxy.acme.storage=/data/acme.json
      - --providers.plugin.acmeProxy.proxy.url=proxy.example.com
      - --providers.plugin.acmeProxy.proxy.port=48999
```

## Features

- **HTTP Proxy Support**: All ACME requests route through a configurable HTTP proxy
- **EAB Support**: Full External Account Binding support
- **Automatic Certificate Management**: Automatically obtains and renews certificates
- **Dynamic Updates**: Certificates are provided to Traefik dynamically
- **Multiple Challenge Types**: Supports HTTP-01 and TLS-ALPN-01 challenges

## How It Works

1. The plugin initializes an ACME client with proxy support
2. It loads existing certificates from storage
3. It automatically obtains certificates for configured domains
4. It periodically checks and renews certificates before expiration
5. It provides certificates to Traefik via the dynamic configuration API

## Limitations

- Traefik plugins must be built with the same Go version as Traefik
- Plugin must be compiled as a shared library (.so file)
- TLS-ALPN-01 challenge support may be limited with proxies

## Important Notes

**Traefik Plugin System Compatibility:**

Traefik's plugin system primarily supports HTTP middleware and providers. For certificate management, Traefik typically uses built-in certificate resolvers (ACME, file, etc.). 

This plugin implements a **provider** that can dynamically provide certificates to Traefik. However, you may need to:

1. **Use as a File Provider**: The plugin can write certificates to a file location that Traefik's file certificate resolver can read
2. **Use as a Dynamic Provider**: The plugin provides certificates via Traefik's dynamic configuration API
3. **Hybrid Approach**: Use the standalone tool to generate certificates, then have Traefik read them via the file certificate resolver

For production use, consider:
- Using the standalone tool (`cmd/lego-proxy`) to generate certificates
- Configuring Traefik to use the file certificate resolver pointing to the generated `acme.json`
- Setting up a cron job or scheduler to run certificate renewal

This provides the most reliable and compatible solution with Traefik's architecture.
