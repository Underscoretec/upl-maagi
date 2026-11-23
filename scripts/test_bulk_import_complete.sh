#!/bin/bash

# MAAGI Bulk Import Test Script
# Make sure to set your JWT token before running

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Configuration
API_BASE="${API_BASE:-http://localhost:8080/api/v1}"
JWT_TOKEN="${JWT_TOKEN:-}"

echo -e "${BLUE}🚀 MAAGI Bulk Import Test${NC}"
echo -e "API Base: $API_BASE"

if [[ -z "$JWT_TOKEN" ]]; then
    echo -e "${RED}❌ Please set JWT_TOKEN environment variable${NC}"
    echo -e "Example: export JWT_TOKEN='your-jwt-token'"
    exit 1
fi

echo -e "${GREEN}✅ JWT Token set${NC}"
echo ""

# Test health
echo -e "${BLUE}🏥 Testing API health...${NC}"
if curl -s "$API_BASE/../health" > /dev/null; then
    echo -e "${GREEN}✅ API is healthy${NC}"
else
    echo -e "${RED}❌ API is not responding${NC}"
    exit 1
fi
echo ""

# Test owners import
echo -e "${BLUE}👥 Testing Owners Import...${NC}"
OWNERS_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
    -H "Authorization: Bearer $JWT_TOKEN" \
    -F "file=@test_owners.csv" \
    -F "job_type=owners" \
    -F "skip_duplicates=true" \
    -F "validate_only=false" \
    -F "batch_size=10")

if command -v jq &> /dev/null; then
    OWNERS_JOB_ID=$(echo "$OWNERS_RESPONSE" | jq -r '.job.id // .id // empty')
    if [[ -n "$OWNERS_JOB_ID" && "$OWNERS_JOB_ID" != "null" ]]; then
        echo -e "${GREEN}✅ Owners job created: $OWNERS_JOB_ID${NC}"
        
        # Process the job
        echo -e "${BLUE}⚙️ Processing owners job...${NC}"
        curl -s -X POST "$API_BASE/imports/jobs/$OWNERS_JOB_ID/process" \
            -H "Authorization: Bearer $JWT_TOKEN" > /dev/null
        
        # Wait and check status
        sleep 3
        STATUS_RESPONSE=$(curl -s "$API_BASE/imports/jobs/$OWNERS_JOB_ID" \
            -H "Authorization: Bearer $JWT_TOKEN")
        
        STATUS=$(echo "$STATUS_RESPONSE" | jq -r '.job.status // .status // "unknown"')
        PROCESSED=$(echo "$STATUS_RESPONSE" | jq -r '.job.processed_count // .processed_count // 0')
        SUCCESS=$(echo "$STATUS_RESPONSE" | jq -r '.job.success_count // .success_count // 0')
        
        echo -e "${GREEN}✅ Owners Status: $STATUS, Processed: $PROCESSED, Success: $SUCCESS${NC}"
    else
        echo -e "${RED}❌ Failed to create owners job${NC}"
        echo "$OWNERS_RESPONSE"
    fi
else
    echo -e "${YELLOW}⚠️ jq not available, showing raw response${NC}"
    echo "$OWNERS_RESPONSE"
fi

echo ""

# Test properties import
echo -e "${BLUE}🏠 Testing Properties Import...${NC}"
PROPERTIES_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
    -H "Authorization: Bearer $JWT_TOKEN" \
    -F "file=@test_properties.csv" \
    -F "job_type=properties" \
    -F "skip_duplicates=true" \
    -F "validate_only=false")

if command -v jq &> /dev/null; then
    PROPERTIES_JOB_ID=$(echo "$PROPERTIES_RESPONSE" | jq -r '.job.id // .id // empty')
    if [[ -n "$PROPERTIES_JOB_ID" && "$PROPERTIES_JOB_ID" != "null" ]]; then
        echo -e "${GREEN}✅ Properties job created: $PROPERTIES_JOB_ID${NC}"
        
        # Process the job
        curl -s -X POST "$API_BASE/imports/jobs/$PROPERTIES_JOB_ID/process" \
            -H "Authorization: Bearer $JWT_TOKEN" > /dev/null
        
        sleep 3
        STATUS_RESPONSE=$(curl -s "$API_BASE/imports/jobs/$PROPERTIES_JOB_ID" \
            -H "Authorization: Bearer $JWT_TOKEN")
        
        STATUS=$(echo "$STATUS_RESPONSE" | jq -r '.job.status // .status // "unknown"')
        echo -e "${GREEN}✅ Properties Status: $STATUS${NC}"
    else
        echo -e "${RED}❌ Failed to create properties job${NC}"
    fi
fi

echo ""

# Test renters import
echo -e "${BLUE}🏘️ Testing Renters Import...${NC}"
RENTERS_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
    -H "Authorization: Bearer $JWT_TOKEN" \
    -F "file=@test_renters.csv" \
    -F "job_type=renters" \
    -F "skip_duplicates=true" \
    -F "validate_only=false")

if command -v jq &> /dev/null; then
    RENTERS_JOB_ID=$(echo "$RENTERS_RESPONSE" | jq -r '.job.id // .id // empty')
    if [[ -n "$RENTERS_JOB_ID" && "$RENTERS_JOB_ID" != "null" ]]; then
        echo -e "${GREEN}✅ Renters job created: $RENTERS_JOB_ID${NC}"
        
        # Process the job
        curl -s -X POST "$API_BASE/imports/jobs/$RENTERS_JOB_ID/process" \
            -H "Authorization: Bearer $JWT_TOKEN" > /dev/null
        
        sleep 3
        STATUS_RESPONSE=$(curl -s "$API_BASE/imports/jobs/$RENTERS_JOB_ID" \
            -H "Authorization: Bearer $JWT_TOKEN")
        
        STATUS=$(echo "$STATUS_RESPONSE" | jq -r '.job.status // .status // "unknown"')
        echo -e "${GREEN}✅ Renters Status: $STATUS${NC}"
    else
        echo -e "${RED}❌ Failed to create renters job${NC}"
    fi
fi

echo ""

# List all jobs
echo -e "${BLUE}📋 Listing all jobs...${NC}"
curl -s "$API_BASE/imports/jobs?limit=10" \
    -H "Authorization: Bearer $JWT_TOKEN" | jq '.' || echo "Raw response without jq"

echo ""
echo -e "${GREEN}🎉 Test completed!${NC}"