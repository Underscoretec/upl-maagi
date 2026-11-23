#!/bin/bash

# Script to create French Invoice HTML Template
# Usage: ./scripts/create_french_invoice_template.sh YOUR_AUTH_TOKEN

# Check if token is provided


AUTH_TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiNTUwZTg0MDAtZTI5Yi00MWQ0LWE3MTYtNDQ2NjU1NDQwMzAwIiwidGVuYW50X2lkIjoiNTUwZTg0MDAtZTI5Yi00MWQ0LWE3MTYtNDQ2NjU1NDQwMDAxIiwiZW1haWwiOiJ0ZXN0QGV4YW1wbGUuY29tIiwicm9sZSI6ImFnZW5jeV9hZG1pbiIsImlzcyI6Im1hZ2dpLXRlc3QiLCJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAzMDAiLCJleHAiOjE3NjI0NjI1NzgsIm5iZiI6MTc2MjM3NjE3OCwiaWF0IjoxNzYyMzc2MTc4fQ.k3ynBxTZ0Smo_x9cvoWVlicUY7KRD_6XRyWZzZ9uomc"
API_URL="http://localhost:8080/api/v1/html-templates"

# Read the HTML template file
TEMPLATE_FILE="internal/modules/invoice/infrastructure/templates/french_invoice.html"

if [ ! -f "$TEMPLATE_FILE" ]; then
    echo "Error: Template file not found at $TEMPLATE_FILE"
    exit 1
fi

# Read the HTML content and escape it for JSON
HTML_CONTENT=$(cat "$TEMPLATE_FILE" | jq -Rs .)

# Create the JSON payload
JSON_PAYLOAD=$(cat <<EOF
{
  "name": "French Invoice Template - AGIRE Style",
  "category": "invoice",
  "description": "Professional French invoice template with AGIRE Group styling, property details table, payment breakdown, and SOLDÉE watermark for paid invoices",
  "html_content": $HTML_CONTENT,
  "is_default": true,
  "is_active": true,
  "pdf_config": {
    "page_size": "A4",
    "orientation": "portrait",
    "margin_top": "0.5in",
    "margin_bottom": "0.5in",
    "margin_left": "0.5in",
    "margin_right": "0.5in"
  }
}
EOF
)

echo "Creating French Invoice Template..."
echo "=========================================="

# Make the API request
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$API_URL" \
  -H "Authorization: Bearer $AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d "$JSON_PAYLOAD")

# Extract response body and status code
HTTP_BODY=$(echo "$RESPONSE" | head -n -1)
HTTP_STATUS=$(echo "$RESPONSE" | tail -n 1)

echo "HTTP Status: $HTTP_STATUS"
echo ""

if [ "$HTTP_STATUS" -eq 200 ] || [ "$HTTP_STATUS" -eq 201 ]; then
    echo "✅ Template created successfully!"
    echo ""
    echo "Response:"
    echo "$HTTP_BODY" | jq '.'
else
    echo "❌ Failed to create template"
    echo ""
    echo "Response:"
    echo "$HTTP_BODY" | jq '.' 2>/dev/null || echo "$HTTP_BODY"
fi
