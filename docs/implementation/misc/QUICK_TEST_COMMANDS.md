# SIMPLE CURL COMMANDS FOR HTML TEMPLATE API TESTING
# =================================================

## 1. Export your token first:
export TOKEN="your_jwt_token_here"

## 2. CREATE A TEMPLATE (Simple)
curl -X POST http://localhost:8080/api/v1/html-templates \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Invoice Template",
    "description": "A simple test template",
    "html_content": "<!DOCTYPE html><html><head><title>Invoice</title></head><body><h1>Invoice {{.InvoiceNumber}}</h1><p>Amount: {{formatCurrency .TotalAmount \"XOF\"}}</p></body></html>",
    "category": "invoice",
    "is_active": true
  }'

## 3. LIST TEMPLATES
curl -X GET "http://localhost:8080/api/v1/html-templates" \
  -H "Authorization: Bearer $TOKEN" | jq

## 4. PREVIEW HTML (No template ID needed - inline HTML)
curl -X POST http://localhost:8080/api/v1/html-templates/preview \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "html_content": "<!DOCTYPE html><html><body><h1>Invoice {{.InvoiceNumber}}</h1><p>Amount: {{formatCurrency .TotalAmount \"XOF\"}}</p></body></html>",
    "preview_data": {"invoice_number": "INV-001", "total_amount": 250000},
    "output_format": "html"
  }' | jq

## 5. GENERATE PDF (Inline - saves to file)
curl -X POST http://localhost:8080/api/v1/html-templates/preview \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "html_content": "<!DOCTYPE html><html><head><style>body{font-family:Arial;padding:40px;}</style></head><body><h1>Invoice {{.InvoiceNumber}}</h1><p>Amount: {{formatCurrency .TotalAmount \"XOF\"}}</p></body></html>",
    "preview_data": {"invoice_number": "INV-TEST-001", "total_amount": 350000},
    "output_format": "pdf"
  }' | jq -r '.data.content' | base64 -d > test_invoice.pdf

## Then open the PDF:
open test_invoice.pdf
