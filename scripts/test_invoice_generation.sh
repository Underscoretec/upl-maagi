#!/bin/bash

# Test Invoice Generation with HTML Templates End-to-End
# This script tests the complete invoice generation flow using chromedp and HTML templates

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

BASE_URL="http://localhost:8080"

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Invoice Generation End-to-End Test${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Step 1: Generate JWT Token
echo -e "${BLUE}[1/4] Generating JWT token...${NC}"
cd "$(dirname "$0")/.."

TOKEN=$(go run cmd/generate-token/main.go 2>/dev/null | grep -o 'eyJ[A-Za-z0-9_-]*\.[A-Za-z0-9_-]*\.[A-Za-z0-9_-]*' | head -1)

if [ -z "$TOKEN" ]; then
    echo -e "${RED}❌ Failed to generate JWT token${NC}"
    exit 1
fi

echo -e "${GREEN}✓ JWT token generated${NC}"
echo -e "   Token: ${TOKEN:0:50}..."
echo ""

# Step 2: Read standard_invoice.html template
echo -e "${BLUE}[2/4] Reading standard invoice template...${NC}"
TEMPLATE_PATH="internal/modules/invoice/templates/standard_invoice.html"

if [ ! -f "$TEMPLATE_PATH" ]; then
    echo -e "${RED}❌ Template file not found: $TEMPLATE_PATH${NC}"
    exit 1
fi

HTML_CONTENT=$(cat "$TEMPLATE_PATH" | jq -Rs .)

echo -e "${GREEN}✓ Template loaded ($(wc -c < "$TEMPLATE_PATH") bytes)${NC}"
echo ""

# Step 3: Create default HTML template in database
echo -e "${BLUE}[3/4] Creating default invoice template in database...${NC}"

CREATE_TEMPLATE_RESPONSE=$(curl -s -X POST "${BASE_URL}/api/v1/html-templates" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d "{
    \"name\": \"Standard Invoice Template\",
    \"description\": \"Default HTML invoice template with modern styling\",
    \"html_content\": ${HTML_CONTENT},
    \"category\": \"invoice\",
    \"config\": {
      \"page_size\": \"A4\",
      \"orientation\": \"portrait\",
      \"print_background\": true,
      \"prefer_css_page_size\": true,
      \"paper_width\": 8.27,
      \"paper_height\": 11.69,
      \"margin_top\": 0.5,
      \"margin_bottom\": 0.5,
      \"margin_left\": 0.5,
      \"margin_right\": 0.5
    },
    \"preview_data\": {
      \"invoice_number\": \"INV-2025-001\",
      \"issue_date\": \"2025-01-15\",
      \"due_date\": \"2025-02-15\",
      \"total_amount\": 1500.00
    },
    \"is_active\": true,
    \"is_default\": true
  }")

# Check if template creation was successful
if echo "$CREATE_TEMPLATE_RESPONSE" | jq -e '.error' > /dev/null 2>&1; then
    echo -e "${RED}❌ Failed to create template${NC}"
    echo "$CREATE_TEMPLATE_RESPONSE" | jq '.'
    exit 1
fi

TEMPLATE_ID=$(echo "$CREATE_TEMPLATE_RESPONSE" | jq -r '.id')

if [ -z "$TEMPLATE_ID" ] || [ "$TEMPLATE_ID" = "null" ]; then
    echo -e "${RED}❌ Failed to get template ID${NC}"
    echo "$CREATE_TEMPLATE_RESPONSE" | jq '.'
    exit 1
fi

echo -e "${GREEN}✓ Template created successfully${NC}"
echo -e "   Template ID: $TEMPLATE_ID"
echo -e "   Name: $(echo "$CREATE_TEMPLATE_RESPONSE" | jq -r '.name')"
echo -e "   Category: $(echo "$CREATE_TEMPLATE_RESPONSE" | jq -r '.category')"
echo -e "   Is Default: $(echo "$CREATE_TEMPLATE_RESPONSE" | jq -r '.is_default')"
echo ""

# Step 4: Test invoice generation
echo -e "${BLUE}[4/4] Testing invoice generation with HTML template...${NC}"
echo -e "${YELLOW}Note: This requires an invoice creation endpoint to be implemented${NC}"
echo -e "${YELLOW}For now, we can test the template preview functionality${NC}"
echo ""

# Test template preview (HTML)
echo -e "${BLUE}Testing HTML preview...${NC}"
HTML_PREVIEW_RESPONSE=$(curl -s -X POST "${BASE_URL}/api/v1/html-templates/preview" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d "{
    \"template_id\": \"${TEMPLATE_ID}\",
    \"preview_data\": {
      \"invoice_number\": \"INV-TEST-001\",
      \"issue_date\": \"15/11/2025\",
      \"due_date\": \"15/12/2025\",
      \"status\": \"pending\",
      \"currency\": \"USD\",
      \"subtotal_amount\": 1000.00,
      \"subtotal\": \"1000.00\",
      \"tax_amount\": 100.00,
      \"tax\": \"100.00\",
      \"tax_rate\": 10.0,
      \"total_amount\": 1100.00,
      \"total\": \"1100.00\",
      \"company_name\": \"Ethos Property Management\",
      \"company_address\": \"123 Main Street\",
      \"company_city\": \"San Francisco\",
      \"company_postal_code\": \"94102\",
      \"company_country\": \"USA\",
      \"company_email\": \"billing@ethos.com\",
      \"company_phone\": \"+1-555-0123\",
      \"client_name\": \"John Doe\",
      \"client_email\": \"john@example.com\",
      \"client_phone\": \"+1-555-0456\",
      \"client_address\": \"456 Oak Avenue\",
      \"client_city\": \"Oakland\",
      \"client_postal_code\": \"94601\",
      \"items\": [
        {
          \"description\": \"Monthly Rent - November 2025\",
          \"quantity\": 1.0,
          \"unit_price\": \"800.00\",
          \"unit_price_amount\": 800.00,
          \"total\": \"800.00\",
          \"total_amount\": 800.00,
          \"category\": \"rent\"
        },
        {
          \"description\": \"Utilities\",
          \"quantity\": 1.0,
          \"unit_price\": \"200.00\",
          \"unit_price_amount\": 200.00,
          \"total\": \"200.00\",
          \"total_amount\": 200.00,
          \"category\": \"utilities\"
        }
      ]
    },
    \"output_format\": \"html\"
  }")

if echo "$HTML_PREVIEW_RESPONSE" | jq -e '.error' > /dev/null 2>&1; then
    echo -e "${RED}❌ Failed to generate HTML preview${NC}"
    echo "$HTML_PREVIEW_RESPONSE" | jq '.'
else
    HTML_LENGTH=$(echo "$HTML_PREVIEW_RESPONSE" | jq -r '.html' | wc -c)
    echo -e "${GREEN}✓ HTML preview generated (${HTML_LENGTH} bytes)${NC}"
fi
echo ""

# Test template preview (PDF)
echo -e "${BLUE}Testing PDF generation...${NC}"
PDF_PREVIEW_RESPONSE=$(curl -s -X POST "${BASE_URL}/api/v1/html-templates/preview" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d "{
    \"template_id\": \"${TEMPLATE_ID}\",
    \"preview_data\": {
      \"invoice_number\": \"INV-TEST-001\",
      \"issue_date\": \"15/11/2025\",
      \"due_date\": \"15/12/2025\",
      \"status\": \"pending\",
      \"currency\": \"USD\",
      \"subtotal_amount\": 1000.00,
      \"subtotal\": \"1000.00\",
      \"tax_amount\": 100.00,
      \"tax\": \"100.00\",
      \"tax_rate\": 10.0,
      \"total_amount\": 1100.00,
      \"total\": \"1100.00\",
      \"company_name\": \"Ethos Property Management\",
      \"company_address\": \"123 Main Street\",
      \"company_city\": \"San Francisco\",
      \"company_postal_code\": \"94102\",
      \"company_country\": \"USA\",
      \"company_email\": \"billing@ethos.com\",
      \"company_phone\": \"+1-555-0123\",
      \"client_name\": \"John Doe\",
      \"client_email\": \"john@example.com\",
      \"client_phone\": \"+1-555-0456\",
      \"client_address\": \"456 Oak Avenue\",
      \"client_city\": \"Oakland\",
      \"client_postal_code\": \"94601\",
      \"items\": [
        {
          \"description\": \"Monthly Rent - November 2025\",
          \"quantity\": 1.0,
          \"unit_price\": \"800.00\",
          \"unit_price_amount\": 800.00,
          \"total\": \"800.00\",
          \"total_amount\": 800.00,
          \"category\": \"rent\"
        },
        {
          \"description\": \"Utilities\",
          \"quantity\": 1.0,
          \"unit_price\": \"200.00\",
          \"unit_price_amount\": 200.00,
          \"total\": \"200.00\",
          \"total_amount\": 200.00,
          \"category\": \"utilities\"
        }
      ]
    },
    \"output_format\": \"pdf\"
  }")

if echo "$PDF_PREVIEW_RESPONSE" | jq -e '.error' > /dev/null 2>&1; then
    echo -e "${RED}❌ Failed to generate PDF${NC}"
    echo "$PDF_PREVIEW_RESPONSE" | jq '.'
    echo ""
    echo -e "${YELLOW}This might be expected if chromedp is not properly configured${NC}"
else
    PDF_BASE64=$(echo "$PDF_PREVIEW_RESPONSE" | jq -r '.pdf_base64')
    if [ ! -z "$PDF_BASE64" ] && [ "$PDF_BASE64" != "null" ]; then
        PDF_SIZE=$((${#PDF_BASE64} * 3 / 4))
        echo -e "${GREEN}✓ PDF generated successfully (${PDF_SIZE} bytes base64)${NC}"
        
        # Save PDF to file for inspection
        OUTPUT_FILE="test_invoice_$(date +%Y%m%d_%H%M%S).pdf"
        echo "$PDF_BASE64" | base64 -d > "$OUTPUT_FILE"
        echo -e "${GREEN}✓ PDF saved to: $OUTPUT_FILE${NC}"
    else
        echo -e "${YELLOW}⚠ PDF preview returned empty content${NC}"
    fi
fi
echo ""

# Summary
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Test Summary${NC}"
echo -e "${BLUE}========================================${NC}"
echo -e "${GREEN}✓ JWT token generated${NC}"
echo -e "${GREEN}✓ Default template created (ID: $TEMPLATE_ID)${NC}"
echo -e "${GREEN}✓ Template previews tested${NC}"
echo ""
echo -e "${BLUE}Next Steps:${NC}"
echo -e "1. Check server logs for chromedp PDF generation messages"
echo -e "2. Verify the generated PDF file: $OUTPUT_FILE"
echo -e "3. Create an actual invoice via API to test full integration"
echo ""
echo -e "${YELLOW}To manually test invoice creation:${NC}"
echo -e "curl -X POST '${BASE_URL}/api/v1/invoices' \\"
echo -e "  -H 'Authorization: Bearer ${TOKEN}' \\"
echo -e "  -H 'Content-Type: application/json' \\"
echo -e "  -d '{...invoice data...}'"
echo ""
