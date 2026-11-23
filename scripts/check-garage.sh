#!/bin/bash
# scripts/check-garage.sh
# Garage S3 Initialization Script for VPS/Remote Deployments
# Uses HTTP Admin API for configuration (no container exec required)
#
# Usage:
#   GARAGE_ADMIN_TOKEN=your_token ./check-garage.sh
#   GARAGE_HOST=garage GARAGE_PORT=3900 ./check-garage.sh

set -e

# Configuration
GARAGE_HOST="${GARAGE_HOST:-localhost}"
GARAGE_PORT="${GARAGE_PORT:-3900}"
GARAGE_ADMIN_TOKEN="${GARAGE_ADMIN_TOKEN:-admin_token_change_me_in_production}"

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${GREEN}=== Garage S3 Initialization (VPS/Remote) ===${NC}"
echo "Target: http://${GARAGE_HOST}:${GARAGE_PORT}"
echo ""

echo -e "${YELLOW}Step 1: Waiting for Garage admin API...${NC}"
READY=false
for i in {1..60}; do
    # Try v2/GetClusterStatus endpoint (works before /health does)
    if curl -sf -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
        "http://${GARAGE_HOST}:${GARAGE_PORT}/v2/GetClusterStatus" >/dev/null 2>&1; then
        echo -e "${GREEN}✓ Garage admin API is responding${NC}"
        READY=true
        break
    fi
    echo "  Attempt $i/60 - waiting..."
    sleep 2
done

if [ "$READY" = false ]; then
    echo -e "${RED}✗ Timeout waiting for Garage admin API${NC}"
    exit 1
fi

echo ""
echo -e "${YELLOW}Step 2: Getting node information...${NC}"
NODE_ID=$(curl -sf -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
    "http://${GARAGE_HOST}:${GARAGE_PORT}/v2/GetClusterStatus" | jq -r '.nodes[0].id')

if [ -z "$NODE_ID" ] || [ "$NODE_ID" = "null" ]; then
    echo -e "${RED}✗ Failed to get node ID${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Node ID: ${NODE_ID}${NC}"

echo ""
echo -e "${YELLOW}Step 3: Checking cluster layout...${NC}"
LAYOUT=$(curl -sf -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
    "http://${GARAGE_HOST}:${GARAGE_PORT}/v1/layout" | jq '.roles')

if [ "$LAYOUT" = "[]" ] || [ "$LAYOUT" = "null" ]; then
    echo "  Layout not configured, setting up single-node cluster..."

    # Stage layout change
    curl -sf -X POST \
        -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
        -H "Content-Type: application/json" \
        -d "[{\"id\": \"${NODE_ID}\", \"zone\": \"dc1\", \"capacity\": 1073741824, \"tags\": [\"single-node\"]}]" \
        "http://${GARAGE_HOST}:${GARAGE_PORT}/v1/layout"

    # Apply layout
    curl -sf -X POST \
        -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
        -H "Content-Type: application/json" \
        -d '{"version": 1}' \
        "http://${GARAGE_HOST}:${GARAGE_PORT}/v1/layout/apply"

    echo -e "${GREEN}✓ Layout configured${NC}"

    # Wait for layout to propagate
    sleep 3
else
    echo -e "${GREEN}✓ Layout already configured${NC}"
fi

echo ""
echo -e "${YELLOW}Step 4: Creating buckets...${NC}"

BUCKETS=("maagi-storage" "maagi-documents" "maagi-properties" "maagi-templates")

for BUCKET in "${BUCKETS[@]}"; do
    echo -n "  Checking bucket '$BUCKET'... "

    BUCKET_EXISTS=$(curl -sf -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
        "http://${GARAGE_HOST}:${GARAGE_PORT}/v1/bucket?globalAlias=${BUCKET}" 2>/dev/null || echo "")

    if [ -z "$BUCKET_EXISTS" ]; then
        curl -sf -X POST \
            -H "Authorization: Bearer ${GARAGE_ADMIN_TOKEN}" \
            -H "Content-Type: application/json" \
            -d "{\"globalAlias\": \"${BUCKET}\"}" \
            "http://${GARAGE_HOST}:${GARAGE_PORT}/v1/bucket" >/dev/null 2>&1 || true
        echo -e "${GREEN}created${NC}"
    else
        echo -e "${GREEN}exists${NC}"
    fi
done

echo ""
echo -e "${GREEN}=== Garage Initialization Complete ===${NC}"
echo ""
echo "S3 Endpoint: http://${GARAGE_HOST}:3902"
echo "Admin API: http://${GARAGE_HOST}:${GARAGE_PORT}"
echo "Buckets: ${BUCKETS[*]}"
