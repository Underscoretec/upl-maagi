#!/bin/bash
# Quick Test - HTML Template API
# This script provides simple curl commands to test the API

BASE_URL="http://localhost:8080"
API_BASE="${BASE_URL}/api/v1/html-templates"

echo "============================================"
echo "HTML Template API - Quick Test Guide"
echo "============================================"
echo ""
echo "⚠️  FIRST: Get your authentication token"
echo ""
echo "Option 1: Login via API"
echo "curl -X POST ${BASE_URL}/api/v1/auth/login \\"
echo "  -H 'Content-Type: application/json' \\"
echo "  -d '{\"email\":\"your-email@example.com\",\"password\":\"your-password\"}'"
echo ""
echo "Option 2: Set token manually"
echo "export TOKEN='your_jwt_token_here'"
echo ""
echo "============================================"
echo ""

# Check if TOKEN is set
if [ -z "$TOKEN" ]; then
    echo "❌ TOKEN not set. Please export your JWT token first:"
    echo "   export TOKEN='your_jwt_token_here'"
    echo ""
    echo "Then run the commands below:"
    echo ""
fi

echo "============================================"
echo "1️⃣  CREATE TEMPLATE"
echo "============================================"
cat << 'EOF'
curl -X POST http://localhost:8080/api/v1/html-templates \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Custom Invoice",
    "description": "Custom invoice template for testing",
    "html_content": "<!DOCTYPE html><html><head><title>Invoice {{.InvoiceNumber}}</title><style>body{font-family:Arial,sans-serif;padding:20px;}</style></head><body><h1>Invoice {{.InvoiceNumber}}</h1><p>Amount: {{formatCurrency .TotalAmount \"XOF\"}}</p></body></html>",
    "category": "invoice",
    "is_active": true,
    "is_default": false
  }'
EOF
echo ""
echo ""

echo "============================================"
echo "2️⃣  LIST ALL TEMPLATES"
echo "============================================"
cat << 'EOF'
curl -X GET "http://localhost:8080/api/v1/html-templates?limit=10&offset=0" \
  -H "Authorization: Bearer $TOKEN"
EOF
echo ""
echo ""

echo "============================================"
echo "3️⃣  GET TEMPLATE BY ID"
echo "============================================"
cat << 'EOF'
# Replace {TEMPLATE_ID} with actual template ID
curl -X GET "http://localhost:8080/api/v1/html-templates/{TEMPLATE_ID}" \
  -H "Authorization: Bearer $TOKEN"
EOF
echo ""
echo ""

echo "============================================"
echo "4️⃣  PREVIEW TEMPLATE (HTML)"
echo "============================================"
cat << 'EOF'
curl -X POST http://localhost:8080/api/v1/html-templates/preview \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "html_content": "<!DOCTYPE html><html><body><h1>Test Invoice {{.InvoiceNumber}}</h1><p>Total: {{formatCurrency .TotalAmount \"XOF\"}}</p></body></html>",
    "preview_data": {
      "invoice_number": "INV-001",
      "total_amount": 500000
    },
    "output_format": "html"
  }'
EOF
echo ""
echo ""

echo "============================================"
echo "5️⃣  PREVIEW TEMPLATE (PDF)"
echo "============================================"
cat << 'EOF'
curl -X POST http://localhost:8080/api/v1/html-templates/preview \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "html_content": "<!DOCTYPE html><html><body><h1>Test Invoice {{.InvoiceNumber}}</h1><p>Total: {{formatCurrency .TotalAmount \"XOF\"}}</p></body></html>",
    "preview_data": {
      "invoice_number": "INV-001",
      "total_amount": 500000
    },
    "output_format": "pdf"
  }' | jq -r '.data.content' | base64 -d > test_invoice.pdf && open test_invoice.pdf
EOF
echo ""
echo ""

echo "============================================"
echo "6️⃣  UPDATE TEMPLATE"
echo "============================================"
cat << 'EOF'
# Replace {TEMPLATE_ID} with actual template ID
curl -X PUT "http://localhost:8080/api/v1/html-templates/{TEMPLATE_ID}" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Template Name",
    "description": "Updated description",
    "html_content": "<!DOCTYPE html><html><body><h1>UPDATED</h1></body></html>",
    "category": "invoice",
    "is_active": true
  }'
EOF
echo ""
echo ""

echo "============================================"
echo "7️⃣  ACTIVATE/DEACTIVATE TEMPLATE"
echo "============================================"
cat << 'EOF'
# Activate
curl -X PATCH "http://localhost:8080/api/v1/html-templates/{TEMPLATE_ID}/activate" \
  -H "Authorization: Bearer $TOKEN"

# Deactivate
curl -X PATCH "http://localhost:8080/api/v1/html-templates/{TEMPLATE_ID}/deactivate" \
  -H "Authorization: Bearer $TOKEN"
EOF
echo ""
echo ""

echo "============================================"
echo "8️⃣  SET AS DEFAULT"
echo "============================================"
cat << 'EOF'
curl -X PATCH "http://localhost:8080/api/v1/html-templates/{TEMPLATE_ID}/set-default" \
  -H "Authorization: Bearer $TOKEN"
EOF
echo ""
echo ""

echo "============================================"
echo "9️⃣  DELETE TEMPLATE"
echo "============================================"
cat << 'EOF'
curl -X DELETE "http://localhost:8080/api/v1/html-templates/{TEMPLATE_ID}" \
  -H "Authorization: Bearer $TOKEN"
EOF
echo ""
echo ""

echo "============================================"
echo "🔟  FILTER TEMPLATES"
echo "============================================"
cat << 'EOF'
# Filter by active
curl -X GET "http://localhost:8080/api/v1/html-templates?is_active=true&limit=5" \
  -H "Authorization: Bearer $TOKEN"

# Filter by category
curl -X GET "http://localhost:8080/api/v1/html-templates?category=invoice" \
  -H "Authorization: Bearer $TOKEN"

# Search by name
curl -X GET "http://localhost:8080/api/v1/html-templates?search=custom" \
  -H "Authorization: Bearer $TOKEN"
EOF
echo ""
echo ""

echo "============================================"
echo "📝 Notes:"
echo "============================================"
echo "- Replace {TEMPLATE_ID} with actual UUID from response"
echo "- All endpoints require Bearer token authentication"
echo "- Response format: JSON with 'success' and 'data' fields"
echo "- PDF preview returns base64-encoded PDF in 'data.content'"
echo ""
