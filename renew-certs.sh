#!/bin/bash
# Certificate renewal script for lego-proxy
# This script can be run manually or via cron for automated renewal

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Determine environment (dev or prod)
ENV=${1:-dev}
COMPOSE_FILE="docker-compose.${ENV}.yml"

if [ ! -f "$COMPOSE_FILE" ]; then
    echo -e "${RED}Error: $COMPOSE_FILE not found${NC}"
    exit 1
fi

echo -e "${YELLOW}Renewing certificates using $COMPOSE_FILE...${NC}"

# Run certificate generator
docker-compose -f "$COMPOSE_FILE" --profile cert-gen run --rm cert-generator

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Certificates renewed successfully${NC}"
    
    # Restart Traefik to pick up new certificates
    echo -e "${YELLOW}Restarting Traefik to load new certificates...${NC}"
    docker-compose -f "$COMPOSE_FILE" restart traefik
    
    echo -e "${GREEN}✓ Traefik restarted${NC}"
else
    echo -e "${RED}✗ Certificate renewal failed${NC}"
    exit 1
fi
