# Quick Test Guide: Financial Module + Documents Module Integration

## 🚀 Quick Start

### 1. Build and Run

```bash
# Navigate to project root
cd /Users/animr/work/ethos/maagi

# Build the application
go build -o bin/maagi cmd/api/main.go

# Run the server
./bin/maagi
```

**Expected Output**:
```
🔧 Initializing application modules...
[INFO] Starting Documents module...
[INFO] Initializing documents repositories...
[INFO] Documents repositories registered successfully (5 repositories)
[INFO] Initializing documents rendering engine...
[INFO] Documents rendering engine initialized (Handlebars + PDF converter)
[INFO] Initializing documents services...
[INFO] Documents services registered successfully (3 services)
[INFO] Documents module started successfully

[INFO] Starting Financial module...
[INFO] Initializing financial services...
[INFO] Financial services registered successfully (8 services + scheduler)
[INFO] Financial module started successfully
```

---

## 🧪 Test Scenarios

### Test 1: Create Invoice (Should Auto-Generate PDF)

```bash
# Get auth token first
TOKEN="your-jwt-token"

# Create an invoice
curl -X POST http://localhost:8080/api/v1/invoices \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": "550e8400-e29b-41d4-a716-446655440000",
    "client_name": "Test Client Corp",
    "client_email": "billing@testclient.com",
    "title": "Monthly Service Invoice",
    "description": "Services for November 2024",
    "currency": "XOF",
    "items": [
      {
        "description": "Consulting Services",
        "quantity": 10,
        "unit_price": 50000,
        "tax_rate": 18
      },
      {
        "description": "Platform Subscription",
        "quantity": 1,
        "unit_price": 100000,
        "tax_rate": 18
      }
    ],
    "notes": "Thank you for your business",
    "payment_terms": "Net 30"
  }'
```

**Expected Response** (201 Created):
```json
{
  "id": "invoice-uuid-here",
  "invoice_number": "INV-2024-001",
  "status": "draft",
  "total_amount": {
    "amount": 708000,
    "currency": "XOF"
  },
  "metadata": {},  // PDF info will be added async
  ...
}
```

---

### Test 2: Wait and Check PDF Generation

```bash
# Wait 2-3 seconds for async PDF generation
sleep 3

# Get invoice again to check metadata
curl -X GET http://localhost:8080/api/v1/invoices/{invoice_id} \
  -H "Authorization: Bearer $TOKEN"
```

**Expected Response** (with PDF metadata):
```json
{
  "id": "invoice-uuid-here",
  "invoice_number": "INV-2024-001",
  "metadata": {
    "pdf_path": "uploads/documents/2024/11/invoice-uuid-here.pdf",
    "pdf_generated_at": "2024-11-11T14:30:45Z",
    "pdf_generator": "documents_module"
  },
  ...
}
```

---

### Test 3: Verify PDF File Exists

```bash
# Check uploads directory
ls -lh ./uploads/documents/

# Should see PDF file
# Example: invoice-550e8400-e29b-41d4-a716-446655440000.pdf
```

---

### Test 4: Check Database Records

```sql
-- Check invoice record
SELECT id, invoice_number, metadata 
FROM invoices 
WHERE invoice_number = 'INV-2024-001';

-- Check document record (Documents Module)
SELECT id, document_type, title, pdf_path, related_entity
FROM documents_management.documents 
WHERE related_entity LIKE 'invoice:%'
ORDER BY created_at DESC 
LIMIT 1;

-- Should show:
-- document_type: 'invoice'
-- title: 'Invoice INV-2024-001'
-- related_entity: 'invoice:uuid-here'
-- pdf_path: 'uploads/documents/...'
```

---

### Test 5: Check Application Logs

```bash
# Tail the logs (if using file logging)
tail -f logs/application.log | grep -i "invoice\|pdf\|document"

# Look for these log lines:
# [INFO] Invoice created successfully invoice_id=xxx
# [INFO] Generating invoice PDF via Documents Module invoice_id=xxx
# [INFO] Invoice PDF generated successfully pdf_path=xxx
```

---

## 🔍 Troubleshooting

### Issue: "Documents module not found"

**Symptom**: Error on startup
```
panic: Module Documents not found in registry
```

**Solution**: Ensure Documents Module is registered BEFORE Financial Module in main.go
```go
// Order matters!
app.ModuleRegistry.Register(documentsModule, ...) // Priority 6
app.ModuleRegistry.Register(financialModule, ...) // Priority 9
```

---

### Issue: "PDF not generated"

**Symptom**: Invoice created but metadata has no PDF info

**Debug Steps**:
1. Check logs for PDF generation errors
```bash
grep "Failed to generate invoice PDF" logs/application.log
```

2. Check if rendering service initialized
```bash
grep "Documents rendering engine initialized" logs/application.log
```

3. Check if wkhtmltopdf/chromedp available
```bash
which wkhtmltopdf
# or check chromedp dependency
```

**Solutions**:
- Install wkhtmltopdf: `brew install wkhtmltopdf` (macOS)
- Check rendering service logs for specific error
- Verify uploads directory is writable: `mkdir -p ./uploads/documents`

---

### Issue: "Template not found"

**Symptom**: Error "no published version found for template"

**Solution**: Create default invoice template
```bash
# TODO: Implement default template loader
# For now, manually insert via API or SQL
```

---

### Issue: "Invoice creation fails"

**Symptom**: 500 error when creating invoice

**Debug Steps**:
1. Check if documentService is nil
```go
// In invoice_service.go, add null check:
if s.documentService != nil {
    go func() { ... }()
}
```

2. Check Financial Module bootstrap
```bash
grep "GetDocumentGenerationService" cmd/api/bootstrap/modules/financial.go
```

**Solution**: Ensure Documents Module is properly injected in both Startup() and RegisterRoutes()

---

## 📊 Success Indicators

✅ **Module Startup**
- [ ] Documents module starts without errors
- [ ] Financial module starts without errors  
- [ ] "Documents rendering engine initialized" in logs
- [ ] "Financial services registered successfully" in logs

✅ **Invoice Creation**
- [ ] POST /api/v1/invoices returns 201
- [ ] Invoice saved to database
- [ ] InvoiceCreatedEvent published

✅ **PDF Generation**
- [ ] "Generating invoice PDF" log appears
- [ ] "Invoice PDF generated successfully" log appears (within 3 seconds)
- [ ] PDF file created in uploads/documents/
- [ ] Document record created in documents_management.documents table
- [ ] Invoice metadata updated with pdf_path

✅ **Error Handling**
- [ ] If PDF fails, invoice still created successfully
- [ ] Error logged but not returned to API caller
- [ ] System remains stable

---

## 🎯 Performance Benchmarks

**Expected Timings**:
- Invoice creation: < 200ms
- PDF generation (async): 500ms - 2s
- Total API response: < 200ms (non-blocking)

**Resource Usage**:
- Memory: +20-50MB (rendering engine)
- CPU: Spike during PDF generation (1-2 cores)
- Disk: ~100-500KB per PDF

---

## 📝 Test Checklist

### Pre-Flight
- [ ] Database migrations applied
- [ ] wkhtmltopdf or chromedp installed
- [ ] uploads/documents directory exists and writable
- [ ] Server builds without errors
- [ ] No compilation errors in financial or documents modules

### Runtime Tests
- [ ] Server starts successfully
- [ ] Documents Module registered (check startup logs)
- [ ] Financial Module registered (check startup logs)
- [ ] Create invoice via API (returns 201)
- [ ] Check invoice metadata after 3 seconds (has pdf_path)
- [ ] Verify PDF file exists on disk
- [ ] Verify document record in database
- [ ] Check application logs (no errors)

### Edge Cases
- [ ] Create invoice with documentService = nil (should not crash)
- [ ] Create invoice with invalid template (should log error, not fail invoice)
- [ ] Create invoice with missing branding settings (should use defaults)
- [ ] High load test: Create 10 invoices rapidly (all should succeed)

---

## 🚨 Rollback Plan

If integration causes issues:

```bash
# 1. Revert financial module changes
git checkout HEAD~1 -- internal/modules/financial/application/services/invoice_service.go
git checkout HEAD~1 -- internal/modules/financial/application/services/invoice_service_audited.go
git checkout HEAD~1 -- cmd/api/bootstrap/modules/financial.go

# 2. Remove Documents Module registration
git checkout HEAD~1 -- cmd/api/main.go

# 3. Remove Documents Module bootstrap
rm cmd/api/bootstrap/modules/documents.go

# 4. Rebuild
go build -o bin/maagi cmd/api/main.go
```

---

## 📞 Support

**Documentation**:
- Architecture: `docs/FINANCIAL_DOCUMENTS_INTEGRATION.md`
- Completion Summary: `docs/STEP_12_COMPLETION_SUMMARY.md`
- Proposal: `docs/proposals/agency-portal/documents/documents-module-proposal.md`

**Key Files**:
- Documents Module: `internal/modules/documents/`
- Financial Module: `internal/modules/financial/`
- Bootstrap: `cmd/api/bootstrap/modules/`

---

**Last Updated**: 2025-11-11  
**Status**: Ready for Testing
