# Docker Compose Setup for Traefik Integration

This directory contains Docker Compose configurations for integrating the lego-proxy with Traefik in both development and production environments.

## Architecture

The setup consists of:

1. **cert-generator** service: Runs the lego-proxy to generate ACME certificates through a proxy
2. **traefik** service: Reverse proxy that uses the generated certificates
3. **whoami** service (dev only): Example service for testing certificate functionality

## Quick Start

### Development

1. **Set environment variables** (create a `.env` file or export them):
   ```bash
   export ACME_EAB_KID="your-key-identifier"
   export ACME_EAB_HMAC="your-hmac-key"
   ```

2. **Generate certificates** (run once):
   ```bash
   docker-compose -f docker-compose.dev.yml --profile cert-gen run --rm cert-generator
   ```

3. **Start Traefik and services**:
   ```bash
   docker-compose -f docker-compose.dev.yml up -d
   ```

4. **Access services**:
   - Traefik Dashboard: http://traefik.localhost (user: `admin`, pass: `admin`)
   - Test service: https://testcert.sharonview.org

### Production

1. **Set environment variables**:
   ```bash
   export ACME_EAB_KID="your-key-identifier"
   export ACME_EAB_HMAC="your-hmac-key"
   export TRAEFIK_DASHBOARD_IPS="10.0.0.0/8,192.168.1.0/24"  # Optional: IP whitelist for dashboard
   ```

2. **Generate certificates**:
   ```bash
   docker-compose -f docker-compose.prod.yml --profile cert-gen run --rm cert-generator
   ```

3. **Start Traefik**:
   ```bash
   docker-compose -f docker-compose.prod.yml up -d
   ```

## Certificate Renewal

Certificates need to be renewed before expiration. You can:

1. **Manual renewal**: Re-run the cert-generator service
   ```bash
   docker-compose -f docker-compose.dev.yml --profile cert-gen run --rm cert-generator
   ```

2. **Automated renewal**: Set up a cron job or scheduled task to run the cert-generator periodically (e.g., weekly)

3. **Restart Traefik** after renewal to pick up new certificates:
   ```bash
   docker-compose -f docker-compose.dev.yml restart traefik
   ```

## Configuration Files

### Traefik Configuration

- **Development**: `docker/traefik-dev.yml`
  - Debug logging enabled
  - Insecure dashboard access
  - Detailed access logs

- **Production**: `docker/traefik-prod.yml`
  - Info-level logging
  - Secure dashboard with IP whitelist
  - JSON-formatted logs
  - Enhanced TLS security

### Application Configuration

The certificate generator uses `config/config.yaml`. Make sure to:
- Set the correct proxy URL and port
- Configure your ACME CA server
- Set up EAB credentials (if required)
- Define the certificates you want to obtain

## Volume Structure

```
data/
└── certificates/
    ├── acme.json          # Traefik-compatible certificate storage
    ├── *.crt              # Individual certificate files
    └── *.key              # Private key files
```

## Networking

All services are connected via the `traefik-network` bridge network, allowing:
- Traefik to discover services via Docker labels
- Services to communicate with each other
- Certificate generator to access the proxy

## Troubleshooting

### Certificates not found

1. Check that certificates were generated:
   ```bash
   ls -la data/certificates/
   ```

2. Verify the acme.json file exists and contains certificates

3. Check Traefik logs:
   ```bash
   docker-compose -f docker-compose.dev.yml logs traefik
   ```

### Certificate generation fails

1. Check proxy connectivity:
   ```bash
   docker-compose -f docker-compose.dev.yml run --rm cert-generator ping -c 3 10.20.20.146
   ```

2. Verify EAB credentials are set correctly

3. Check certificate generator logs:
   ```bash
   docker-compose -f docker-compose.dev.yml --profile cert-gen run cert-generator
   ```

### Traefik can't read certificates

1. Verify volume mount in docker-compose.yml
2. Check file permissions on certificates
3. Ensure Traefik has read access to `/data/certificates`

## Security Considerations

### Development
- Basic auth credentials are hardcoded (admin/admin)
- Dashboard is accessible without encryption
- Debug logging may expose sensitive information

### Production
- Change default dashboard credentials
- Use IP whitelisting for dashboard access
- Enable secure dashboard access (HTTPS)
- Use secrets management for EAB credentials
- Consider using Docker secrets or external secret managers

## Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `ACME_EAB_KID` | External Account Binding Key Identifier | Yes (if EAB required) |
| `ACME_EAB_HMAC` | External Account Binding HMAC key | Yes (if EAB required) |
| `TRAEFIK_DASHBOARD_IPS` | IP ranges allowed to access dashboard (prod) | No |

## Next Steps

1. Update `config/config.yaml` with your domains and settings
2. Set up automated certificate renewal (cron job or scheduled task)
3. Configure additional services in docker-compose files
4. Set up monitoring and alerting for certificate expiration
5. Implement proper secret management for production
