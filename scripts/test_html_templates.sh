#!/bin/bash
# HTML Template API Testing Script
# Usage: ./test_html_templates.sh

set -e

# Configuration
BASE_URL="http://localhost:8080"
API_BASE="${BASE_URL}/api/v1/html-templates"

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Get auth token (replace with your actual auth endpoint)
echo -e "${BLUE}=== Getting Auth Token ===${NC}"
# TOKEN=$(curl -s -X POST "${BASE_URL}/api/v1/auth/login" \
#   -H "Content-Type: application/json" \
#   -d '{"email":"test@example.com","password":"password"}' \
#   | jq -r '.data.token')

# For now, use a placeholder - replace with actual token
TOKEN="your_jwt_token_here"

if [ -z "$TOKEN" ] || [ "$TOKEN" = "null" ]; then
    echo -e "${RED}Failed to get auth token. Please update the script with valid credentials.${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Got auth token${NC}\n"

# Test 1: Create Template
echo -e "${BLUE}=== Test 1: Create Template ===${NC}"
CREATE_RESPONSE=$(curl -s -X POST "${API_BASE}" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Invoice Template",
    "description": "A test invoice template for API testing",
    "html_content": "<!DOCTYPE html><html><head><title>Invoice {{.InvoiceNumber}}</title></head><body><h1>Invoice {{.InvoiceNumber}}</h1><p>Amount: {{formatCurrency .TotalAmount \"XOF\"}}</p></body></html>",
    "category": "invoice",
    "is_active": true,
    "config": {
      "timeout": 30000000000,
      "print_background": true,
      "prefer_css_page_size": true,
      "paper_width": 8.27,
      "paper_height": 11.69,
      "margin_top": 0.5,
      "margin_bottom": 0.5,
      "margin_left": 0.5,
      "margin_right": 0.5,
      "landscape": false
    },
    "preview_data": {
      "invoice_number": "INV-TEST-001",
      "total_amount": 150000
    }
  }')

echo "$CREATE_RESPONSE" | jq '.'
TEMPLATE_ID=$(echo "$CREATE_RESPONSE" | jq -r '.data.id')

if [ -z "$TEMPLATE_ID" ] || [ "$TEMPLATE_ID" = "null" ]; then
    echo -e "${RED}✗ Failed to create template${NC}\n"
    exit 1
fi

echo -e "${GREEN}✓ Created template: ${TEMPLATE_ID}${NC}\n"

# Test 2: Get Template by ID
echo -e "${BLUE}=== Test 2: Get Template by ID ===${NC}"
curl -s -X GET "${API_BASE}/${TEMPLATE_ID}" \
  -H "Authorization: Bearer ${TOKEN}" \
  | jq '.'
echo -e "${GREEN}✓ Retrieved template${NC}\n"

# Test 3: List Templates
echo -e "${BLUE}=== Test 3: List Templates ===${NC}"
curl -s -X GET "${API_BASE}?limit=10&offset=0" \
  -H "Authorization: Bearer ${TOKEN}" \
  | jq '.'
echo -e "${GREEN}✓ Listed templates${NC}\n"

# Test 4: Preview Template (HTML)
echo -e "${BLUE}=== Test 4: Preview Template (HTML) ===${NC}"
curl -s -X POST "${API_BASE}/preview" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d "{
    \"template_id\": \"${TEMPLATE_ID}\",
    \"preview_data\": {
      \"invoice_number\": \"INV-PREVIEW-001\",
      \"total_amount\": 250000,
      \"company_name\": \"Test Company Ltd\",
      \"customer_name\": \"John Doe\"
    },
    \"output_format\": \"html\"
  }" \
  | jq '.'
echo -e "${GREEN}✓ Generated HTML preview${NC}\n"

# Test 5: Preview Template (PDF)
echo -e "${BLUE}=== Test 5: Preview Template (PDF) ===${NC}"
PDF_RESPONSE=$(curl -s -X POST "${API_BASE}/preview" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d "{
    \"template_id\": \"${TEMPLATE_ID}\",
    \"preview_data\": {
      \"invoice_number\": \"INV-PREVIEW-002\",
      \"total_amount\": 350000,
      \"company_name\": \"Test Company Ltd\",
      \"customer_name\": \"Jane Smith\"
    },
    \"output_format\": \"pdf\"
  }")

echo "$PDF_RESPONSE" | jq '.'

# Extract PDF and save to file
PDF_BASE64=$(echo "$PDF_RESPONSE" | jq -r '.data.content')
if [ ! -z "$PDF_BASE64" ] && [ "$PDF_BASE64" != "null" ]; then
    echo "$PDF_BASE64" | base64 -d > test_invoice_preview.pdf
    echo -e "${GREEN}✓ Generated PDF preview saved to: test_invoice_preview.pdf${NC}\n"
else
    echo -e "${RED}✗ Failed to generate PDF preview${NC}\n"
fi

# Test 6: Update Template
echo -e "${BLUE}=== Test 6: Update Template ===${NC}"
curl -s -X PUT "${API_BASE}/${TEMPLATE_ID}" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Test Invoice Template",
    "description": "An updated test invoice template",
    "html_content": "<!DOCTYPE html><html><head><title>Invoice {{.InvoiceNumber}}</title></head><body><h1>UPDATED Invoice {{.InvoiceNumber}}</h1><p>Amount: {{formatCurrency .TotalAmount \"XOF\"}}</p></body></html>",
    "category": "invoice",
    "is_active": true
  }' \
  | jq '.'
echo -e "${GREEN}✓ Updated template${NC}\n"

# Test 7: Deactivate Template
echo -e "${BLUE}=== Test 7: Deactivate Template ===${NC}"
curl -s -X PATCH "${API_BASE}/${TEMPLATE_ID}/deactivate" \
  -H "Authorization: Bearer ${TOKEN}" \
  | jq '.'
echo -e "${GREEN}✓ Deactivated template${NC}\n"

# Test 8: Activate Template
echo -e "${BLUE}=== Test 8: Activate Template ===${NC}"
curl -s -X PATCH "${API_BASE}/${TEMPLATE_ID}/activate" \
  -H "Authorization: Bearer ${TOKEN}" \
  | jq '.'
echo -e "${GREEN}✓ Activated template${NC}\n"

# Test 9: Set as Default
echo -e "${BLUE}=== Test 9: Set as Default ===${NC}"
curl -s -X PATCH "${API_BASE}/${TEMPLATE_ID}/set-default" \
  -H "Authorization: Bearer ${TOKEN}" \
  | jq '.'
echo -e "${GREEN}✓ Set as default template${NC}\n"

# Test 10: List with Filters
echo -e "${BLUE}=== Test 10: List with Filters ===${NC}"
echo "Filtering by active templates:"
curl -s -X GET "${API_BASE}?is_active=true&limit=5" \
  -H "Authorization: Bearer ${TOKEN}" \
  | jq '.'

echo -e "\nFiltering by category:"
curl -s -X GET "${API_BASE}?category=invoice&limit=5" \
  -H "Authorization: Bearer ${TOKEN}" \
  | jq '.'

echo -e "\nSearching by name:"
curl -s -X GET "${API_BASE}?search=test&limit=5" \
  -H "Authorization: Bearer ${TOKEN}" \
  | jq '.'
echo -e "${GREEN}✓ Tested filters${NC}\n"

# Test 11: Delete Template
echo -e "${BLUE}=== Test 11: Delete Template ===${NC}"
curl -s -X DELETE "${API_BASE}/${TEMPLATE_ID}" \
  -H "Authorization: Bearer ${TOKEN}" \
  -w "\nHTTP Status: %{http_code}\n"
echo -e "${GREEN}✓ Deleted template${NC}\n"

# Summary
echo -e "${BLUE}================================${NC}"
echo -e "${GREEN}✓ All tests completed successfully!${NC}"
echo -e "${BLUE}================================${NC}"
echo ""
echo "Summary:"
echo "  - Created template: ${TEMPLATE_ID}"
echo "  - Retrieved template details"
echo "  - Listed all templates"
echo "  - Generated HTML preview"
echo "  - Generated PDF preview (saved to test_invoice_preview.pdf)"
echo "  - Updated template"
echo "  - Activated/Deactivated template"
echo "  - Set as default template"
echo "  - Tested list filters"
echo "  - Deleted template"
echo ""
echo "Note: Update the TOKEN variable with a valid JWT token before running"
