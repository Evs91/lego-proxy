# Quick Start Guide

This guide will help you quickly set up the lego-proxy with Traefik using Docker Compose.

## Prerequisites

- Docker and Docker Compose installed
- Access to an HTTP proxy server
- ACME CA credentials (EAB KID and HMAC if required)
- Domain names configured to point to your server

## Step 1: Configure Environment Variables

Create a `.env` file in the project root:

```bash
cp .env.example .env
```

Edit `.env` and set your EAB credentials:

```bash
ACME_EAB_KID=your-key-identifier-here
ACME_EAB_HMAC=your-hmac-key-here
```

Or export them in your shell:

```bash
export ACME_EAB_KID="your-key-identifier"
export ACME_EAB_HMAC="your-hmac-key"
```

## Step 2: Update Configuration

Edit `config/config.yaml`:

1. Set your ACME CA server URL
2. Set your email address
3. Configure proxy settings (URL and port)
4. Add domains you want certificates for
5. Configure challenge types (HTTP-01 and/or TLS-ALPN-01)

## Step 3: Generate Certificates (Development)

```bash
# Generate certificates
docker-compose -f docker-compose.dev.yml --profile cert-gen run --rm cert-generator

# Start Traefik and services
docker-compose -f docker-compose.dev.yml up -d
```

## Step 4: Verify Setup

1. **Check certificates were generated**:
   ```bash
   ls -la data/certificates/
   ```

2. **Access Traefik Dashboard**:
   - URL: http://traefik.localhost
   - Username: `admin`
   - Password: `admin`

3. **Test your service**:
   - Access: https://testcert.sharonview.org (or your configured domain)

## Step 5: Production Setup

For production, use the production compose file:

```bash
# Generate certificates
docker-compose -f docker-compose.prod.yml --profile cert-gen run --rm cert-generator

# Start services
docker-compose -f docker-compose.prod.yml up -d
```

**Important Production Notes**:
- Change default dashboard credentials
- Set `TRAEFIK_DASHBOARD_IPS` environment variable for IP whitelisting
- Use proper secret management for EAB credentials
- Set up automated certificate renewal (see below)

## Certificate Renewal

### Manual Renewal

Use the provided script:

```bash
# Development
./renew-certs.sh dev

# Production
./renew-certs.sh prod
```

Or manually:

```bash
docker-compose -f docker-compose.dev.yml --profile cert-gen run --rm cert-generator
docker-compose -f docker-compose.dev.yml restart traefik
```

### Automated Renewal

Set up a cron job to run renewal weekly:

```bash
# Edit crontab
crontab -e

# Add this line (runs every Sunday at 2 AM)
0 2 * * 0 cd /path/to/corpform0 && ./renew-certs.sh prod
```

## Troubleshooting

### Certificates not generating

1. Check proxy connectivity:
   ```bash
   docker-compose -f docker-compose.dev.yml run --rm cert-generator ping -c 3 10.20.20.146
   ```

2. Verify EAB credentials:
   ```bash
   echo $ACME_EAB_KID
   echo $ACME_EAB_HMAC
   ```

3. Check logs:
   ```bash
   docker-compose -f docker-compose.dev.yml --profile cert-gen run cert-generator
   ```

### Traefik can't find certificates

1. Verify certificates exist:
   ```bash
   ls -la data/certificates/acme.json
   ```

2. Check Traefik logs:
   ```bash
   docker-compose -f docker-compose.dev.yml logs traefik
   ```

3. Verify volume mounts in docker-compose.yml

### Service not accessible

1. Check service is running:
   ```bash
   docker-compose -f docker-compose.dev.yml ps
   ```

2. Verify Traefik labels on your service
3. Check Traefik dashboard for router/service status
4. Verify DNS points to your server

## Next Steps

- [ ] Configure your domains in `config/config.yaml`
- [ ] Set up automated certificate renewal
- [ ] Add your services to docker-compose files
- [ ] Configure monitoring and alerting
- [ ] Review security settings for production
- [ ] Set up backup for certificate data

## Additional Resources

- See `docker/README.md` for detailed Docker setup information
- See `README.md` for application documentation
- See `USAGE.md` for usage examples
