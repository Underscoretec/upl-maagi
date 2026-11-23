#!/bin/bash
# Garage S3 Initialization Script
# This script initializes Garage with default buckets and access keys for development

set -e

GARAGE_CONTAINER="${1:-maagi-garage-dev}"
GARAGE_ADMIN_TOKEN="${GARAGE_ADMIN_TOKEN:-admin_token_change_me_in_production}"
GARAGE_HOST="http://localhost:3900"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Determine container command (podman or docker)
if command -v podman &> /dev/null; then
    CONTAINER_CMD="podman"
else
    CONTAINER_CMD="docker"
fi


echo -e "${GREEN}=== Garage S3 Initialization Script ===${NC}"
echo ""

# Check if Garage container is running
if ! ${CONTAINER_CMD}  ps | grep -q $GARAGE_CONTAINER 2>/dev/null; then
    echo -e "${RED}Error: Garage container '$GARAGE_CONTAINER' is not running${NC}"
    echo "Please start the development environment first:"
    echo "  podman-compose -f docker-compose.dev.yml up -d"
    echo "  OR"
    echo "  docker-compose -f docker-compose.dev.yml up -d"
    exit 1
fi

echo -e "${GREEN}✓ Garage container is running${NC}"

# Helper function to run garage command
garage_cmd() {
    $CONTAINER_CMD exec $GARAGE_CONTAINER /garage "$@"
}

# Wait for Garage to be ready
# In v2.1.0+, health endpoint returns 503 until cluster is configured
# Instead, check if we can connect to the Garage CLI
echo -e "${YELLOW}Waiting for Garage to be ready...${NC}"
for i in {1..30}; do
    if garage_cmd status > /dev/null 2>&1; then
        echo -e "${GREEN}✓ Garage is ready${NC}"
        break
    fi
    if [ $i -eq 30 ]; then
        echo -e "${RED}Error: Garage failed to become ready${NC}"
        exit 1
    fi
    sleep 1
done

echo ""
echo -e "${GREEN}=== Step 1: Cluster Status ===${NC}"
garage_cmd status || true

echo ""
echo -e "${GREEN}=== Step 2: Creating Development Node ===${NC}"
# Get node ID from status output
NODE_ID=$(garage_cmd status | grep -o "[a-f0-9]\{16\}" | head -1)
echo "Node ID: $NODE_ID"

if [ -z "$NODE_ID" ]; then
    echo -e "${RED}Error: Could not determine node ID${NC}"
    exit 1
fi

# Create layout if not exists
echo "Setting up single-node cluster..."
if garage_cmd status | grep -q "NO ROLE ASSIGNED" || garage_cmd status | grep -q "pending..."; then
    echo "Assigning node to zone and capacity (5GB for development)..."
    # Clear any existing staged changes first
    garage_cmd layout revert --yes 2>/dev/null || true
    # Assign the node with correct capacity (5G = 5 GB)
    garage_cmd layout assign -z dc1 -c 5G $NODE_ID
    echo "Applying layout..."
    garage_cmd layout apply --version 1
else
    echo "Node already has a role assigned"
fi

echo ""
echo -e "${GREEN}=== Step 3: Creating Access Keys ===${NC}"

# Create access key for development
ACCESS_KEY="garage_dev_key"
echo "Creating access key: $ACCESS_KEY"

# Check if key exists, if not create it
if ! garage_cmd key list | grep -q "$ACCESS_KEY"; then
    garage_cmd key create $ACCESS_KEY
    echo -e "${GREEN}✓ Access key created${NC}"
else
    echo -e "${YELLOW}Access key already exists${NC}"
fi

# Get key info
echo ""
echo "Access key details:"
garage_cmd key info $ACCESS_KEY

# Extract credentials
ACCESS_KEY_ID=$(garage_cmd key info $ACCESS_KEY | grep "Key ID" | awk '{print $3}')
SECRET_ACCESS_KEY=$(garage_cmd key info --show-secret $ACCESS_KEY | grep "Secret key" | awk '{print $3}')

echo ""
echo -e "${GREEN}=== Step 4: Creating Buckets ===${NC}"

# Array of buckets to create
BUCKETS=(
    "maagi-storage"
    "maagi-documents"
    "maagi-properties"
    "maagi-templates"
)

for BUCKET in "${BUCKETS[@]}"; do
    echo "Creating bucket: $BUCKET"

    # Create bucket if not exists
    if ! garage_cmd bucket list | grep -q "$BUCKET"; then
        garage_cmd bucket create $BUCKET
        echo -e "${GREEN}✓ Bucket '$BUCKET' created${NC}"
    else
        echo -e "${YELLOW}Bucket '$BUCKET' already exists${NC}"
    fi

    # Allow access key to use this bucket
    garage_cmd bucket allow --read --write $BUCKET --key $ACCESS_KEY 2>/dev/null || true
    echo -e "${GREEN}✓ Access granted to '$ACCESS_KEY'${NC}"
done

echo ""
echo -e "${GREEN}=== Step 5: Configuration Summary ===${NC}"
echo ""
echo "Garage is ready for development!"
echo ""
echo "=== S3 Endpoint ==="
echo "  S3 API: http://localhost:3902"
echo "  Admin API: http://localhost:3900"
echo "  Web UI: http://localhost:3903"
echo ""
echo "=== Access Credentials ==="
echo "  Access Key ID: $ACCESS_KEY_ID"
echo "  Secret Access Key: $SECRET_ACCESS_KEY"
echo "  Region: garage"
echo ""
echo "=== Buckets Created ==="
for BUCKET in "${BUCKETS[@]}"; do
    echo "  - $BUCKET"
done
echo ""
echo -e "${YELLOW}=== Configuration for .env.local ===${NC}"
echo ""
cat <<EOF
# Garage S3 Configuration
S3_ENDPOINT=http://localhost:3902
S3_REGION=garage
S3_ACCESS_KEY_ID=$ACCESS_KEY_ID
S3_SECRET_ACCESS_KEY=$SECRET_ACCESS_KEY
S3_USE_SSL=false
S3_FORCE_PATH_STYLE=true
S3_BUCKET_DOCUMENTS=maagi-documents
S3_BUCKET_PROPERTIES=maagi-properties
S3_BUCKET_TEMPLATES=maagi-templates
S3_DEFAULT_BUCKET=maagi-storage
EOF
echo ""
echo -e "${GREEN}Copy the above configuration to your .env.local file${NC}"
echo ""
echo -e "${YELLOW}=== Test S3 with AWS CLI ===${NC}"
echo ""
echo "aws --endpoint-url http://localhost:3902 \\"
echo "    --region garage \\"
echo "    s3 ls s3://maagi-storage/"
echo ""
echo -e "${GREEN}=== Initialization Complete ===${NC}"
