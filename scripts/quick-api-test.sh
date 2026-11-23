#!/bin/bash

# MAAGI Bulk Import Quick API Test
# Just tests that the endpoints are responding correctly

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
API_BASE="${API_BASE:-http://localhost:8080/api/v1}"
JWT_TOKEN="${JWT_TOKEN:-your-jwt-token-here}"

echo -e "${BLUE}🚀 MAAGI Bulk Import Quick API Test${NC}"
echo "API Base: $API_BASE"
echo ""

# Quick health check
echo -e "${BLUE}🏥 Health Check${NC}"
if curl -s "${API_BASE%/api/v1}/health" > /dev/null 2>&1; then
    echo -e "${GREEN}✅ API is responding${NC}"
else
    echo -e "${RED}❌ API not responding${NC}"
    exit 1
fi
echo ""

# Test template downloads (these should work without auth in most cases)
echo -e "${BLUE}📥 Testing Template Downloads${NC}"
for template in owners properties renters; do
    echo -n "Testing $template template... "
    
    if [[ "$JWT_TOKEN" == "your-jwt-token-here" ]]; then
        # Try without auth first
        response=$(curl -s -w "%{http_code}" -o /dev/null "$API_BASE/imports/templates/$template")
    else
        response=$(curl -s -w "%{http_code}" -o /dev/null \
            -H "Authorization: Bearer $JWT_TOKEN" \
            "$API_BASE/imports/templates/$template")
    fi
    
    if [[ "$response" -eq 200 ]]; then
        echo -e "${GREEN}✅${NC}"
    elif [[ "$response" -eq 401 ]]; then
        echo -e "${YELLOW}🔐 (requires auth)${NC}"
    else
        echo -e "${RED}❌ HTTP $response${NC}"
    fi
done
echo ""

# Test job list endpoint (requires auth)
if [[ "$JWT_TOKEN" != "your-jwt-token-here" ]]; then
    echo -e "${BLUE}📊 Testing Job List Endpoint${NC}"
    response=$(curl -s -w "%{http_code}" -o /dev/null \
        -H "Authorization: Bearer $JWT_TOKEN" \
        "$API_BASE/imports/jobs")
    
    if [[ "$response" -eq 200 ]]; then
        echo -e "${GREEN}✅ Jobs endpoint accessible${NC}"
    elif [[ "$response" -eq 401 ]]; then
        echo -e "${RED}❌ Authentication failed${NC}"
        echo "Please check your JWT_TOKEN"
    else
        echo -e "${YELLOW}⚠️ HTTP $response${NC}"
    fi
else
    echo -e "${YELLOW}⚠️ Skipping authenticated endpoints (no JWT_TOKEN set)${NC}"
    echo "Set JWT_TOKEN environment variable to test authenticated endpoints"
fi

echo ""
echo -e "${GREEN}🎉 Quick test completed!${NC}"
echo ""
echo "Next steps:"
echo "1. Set JWT_TOKEN environment variable"
echo "2. Run full test: ./scripts/test-bulk-import.sh"
echo "3. Or use the test data files with your own tools"