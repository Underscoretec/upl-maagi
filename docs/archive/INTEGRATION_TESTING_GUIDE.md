# Integration Testing Guide for Documents Module

**Last Updated**: 2024  
**Purpose**: Practical guide for end-to-end testing of Documents Module integrations

---

## Quick Start

### Prerequisites

1. **Running Application**:
   ```bash
   docker-compose up -d postgres redis nats
   make run
   ```

2. **Test Database**:
   ```bash
   # Create test database
   psql -U postgres -c "CREATE DATABASE maagi_test;"
   
   # Run migrations
   make migrate-test
   ```

3. **Generate Test Token**:
   ```bash
   go run cmd/generate-token/main.go --tenant-id <tenant-uuid> --user-id <user-uuid>
   ```

---

## Test Scenario 1: Invoice PDF Generation

### Step 1: Create an Invoice

**Request**:
```bash
curl -X POST http://localhost:8080/api/v1/financial/invoices \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -H "X-Tenant-ID: <tenant-uuid>" \
  -d '{
    "customer_id": "<customer-uuid>",
    "invoice_date": "2024-01-15",
    "due_date": "2024-02-15",
    "invoice_items": [
      {
        "description": "Web Development Services",
        "quantity": 10,
        "unit_price": 100.00
      },
      {
        "description": "Design Services",
        "quantity": 5,
        "unit_price": 80.00
      }
    ],
    "notes": "Thank you for your business"
  }'
```

**Expected Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "id": "01HN1234567890ABCDEFGHIJK",
    "invoice_number": "INV-2024-001",
    "status": "draft",
    "invoice_date": "2024-01-15T00:00:00Z",
    "due_date": "2024-02-15T00:00:00Z",
    "total_amount": 1400.00,
    "currency": "USD",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

### Step 2: Wait for Async PDF Generation

PDF generation happens asynchronously in a goroutine. Wait 2-5 seconds.

### Step 3: Check Application Logs

```bash
# Look for success log
grep "Invoice PDF generated successfully" logs/app.log

# Or check for errors
grep "Error generating invoice PDF" logs/app.log
```

**Expected Log**:
```
2024-01-15 10:30:02 INFO Invoice PDF generated successfully invoice_id=01HN1234567890ABCDEFGHIJK document_id=01HN9876543210ZYXWVUTSRQP
```

### Step 4: Query Documents API

```bash
curl -X GET "http://localhost:8080/api/v1/documents?related_entity=invoice:01HN1234567890ABCDEFGHIJK" \
  -H "Authorization: Bearer <your-token>" \
  -H "X-Tenant-ID: <tenant-uuid>"
```

**Expected Response**:
```json
{
  "success": true,
  "data": {
    "documents": [
      {
        "id": "01HN9876543210ZYXWVUTSRQP",
        "document_type": "invoice",
        "related_entity_type": "invoice",
        "related_entity_id": "01HN1234567890ABCDEFGHIJK",
        "file_path": "/documents/invoices/INV-2024-001_01HN9876543210ZYXWVUTSRQP.pdf",
        "file_name": "invoice-INV-2024-001.pdf",
        "file_size": 245678,
        "mime_type": "application/pdf",
        "status": "generated",
        "generated_at": "2024-01-15T10:30:02Z"
      }
    ],
    "total": 1
  }
}
```

### Step 5: Download and Verify PDF

```bash
curl -X GET "http://localhost:8080/api/v1/documents/01HN9876543210ZYXWVUTSRQP/download" \
  -H "Authorization: Bearer <your-token>" \
  -H "X-Tenant-ID: <tenant-uuid>" \
  --output invoice-test.pdf
```

**Verify PDF Content**:
- Open `invoice-test.pdf`
- Check for:
  - Invoice number: `INV-2024-001`
  - Invoice date: `2024-01-15`
  - Due date: `2024-02-15`
  - Line items (2 items)
  - Total amount: `$1,400.00`
  - Customer information
  - Branding (if configured)

---

## Test Scenario 2: Lease Agreement Generation

### Step 1: Create Test Data

**Create Renter**:
```bash
curl -X POST http://localhost:8080/api/v1/rental/renters \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -H "X-Tenant-ID: <tenant-uuid>" \
  -d '{
    "name": "Jane Smith",
    "email": "jane.smith@example.com",
    "phone": "+1234567890",
    "date_of_birth": "1990-05-15",
    "id_number": "ID123456"
  }'
```

**Create Lease**:
```bash
curl -X POST http://localhost:8080/api/v1/rental/leases \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -H "X-Tenant-ID: <tenant-uuid>" \
  -d '{
    "property_id": "<property-uuid>",
    "renter_id": "<renter-uuid>",
    "start_date": "2024-02-01",
    "end_date": "2025-01-31",
    "monthly_rent": 1500.00,
    "currency": "USD",
    "lease_terms": {
      "payment_day": 1,
      "late_fee_percentage": 5,
      "grace_period_days": 5,
      "security_deposit": 3000.00
    }
  }'
```

### Step 2: Generate Lease Agreement

```bash
curl -X POST http://localhost:8080/api/v1/rental/leases/<lease-uuid>/documents/agreement \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -H "X-Tenant-ID: <tenant-uuid>"
```

**Expected Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "document_id": "01HN1111111111ABCDEFGHIJK",
    "lease_number": "LSE-2024-001",
    "pdf_path": "/documents/leases/LSE-2024-001_01HN1111111111ABCDEFGHIJK.pdf",
    "generated_at": "2024-01-15T10:35:00Z"
  }
}
```

### Step 3: Download and Verify PDF

```bash
curl -X GET "http://localhost:8080/api/v1/documents/01HN1111111111ABCDEFGHIJK/download" \
  -H "Authorization: Bearer <your-token>" \
  -H "X-Tenant-ID: <tenant-uuid>" \
  --output lease-test.pdf
```

**Verify PDF Content**:
- Lease number: `LSE-2024-001`
- Tenant name: `Jane Smith`
- Property address
- Start date: `2024-02-01`
- End date: `2025-01-31`
- Monthly rent: `$1,500.00`
- Lease terms:
  - Payment day: `1st of month`
  - Late fee: `5%`
  - Grace period: `5 days`
  - Security deposit: `$3,000.00`

---

## Test Scenario 3: Owner Statement Generation

### Step 1: Create Owner

```bash
curl -X POST http://localhost:8080/api/v1/owners \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -H "X-Tenant-ID: <tenant-uuid>" \
  -d '{
    "first_name": "John",
    "last_name": "Doe",
    "email": "john.doe@example.com",
    "phone": "+1234567890",
    "properties": ["<property-uuid-1>", "<property-uuid-2>"]
  }'
```

### Step 2: Generate Monthly Statement

```bash
curl -X POST http://localhost:8080/api/v1/owners/<owner-uuid>/statements \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -H "X-Tenant-ID: <tenant-uuid>" \
  -d '{
    "statement_type": "monthly",
    "period": {
      "start_date": "2024-01-01",
      "end_date": "2024-01-31"
    },
    "include_rental_incomes": true,
    "include_expenses": true,
    "include_adjustments": true
  }'
```

**Expected Response** (200 OK):
```json
{
  "success": true,
  "data": {
    "id": "01HN2222222222ABCDEFGHIJK",
    "statement_number": "STMT-2024-001",
    "statement_type": "monthly",
    "status": "issued",
    "issued_date": "2024-02-01T00:00:00Z",
    "due_date": "2024-02-08T00:00:00Z",
    "period": {
      "start_date": "2024-01-01",
      "end_date": "2024-01-31"
    },
    "financials": {
      "gross_rental_income": 5000.00,
      "total_expenses": 500.00,
      "agency_commission": 500.00,
      "net_amount": 4000.00,
      "amount_due": 4000.00,
      "currency": "XOF"
    },
    "created_at": "2024-02-01T10:00:00Z"
  }
}
```

### Step 3: Wait and Check Logs

```bash
# Wait 2-5 seconds, then check logs
grep "Statement PDF generated successfully" logs/app.log
```

**Expected Log**:
```
2024-02-01 10:00:02 INFO Statement PDF generated successfully statement_id=01HN2222222222ABCDEFGHIJK document_id=01HN3333333333ZYXWVUTSRQP
```

### Step 4: Query Documents

```bash
curl -X GET "http://localhost:8080/api/v1/documents?related_entity=owner_statement:01HN2222222222ABCDEFGHIJK" \
  -H "Authorization: Bearer <your-token>" \
  -H "X-Tenant-ID: <tenant-uuid>"
```

### Step 5: Download and Verify PDF

```bash
curl -X GET "http://localhost:8080/api/v1/documents/01HN3333333333ZYXWVUTSRQP/download" \
  -H "Authorization: Bearer <your-token>" \
  -H "X-Tenant-ID: <tenant-uuid>" \
  --output statement-test.pdf
```

**Verify PDF Content**:
- Statement number: `STMT-2024-001`
- Statement type: `Monthly`
- Period: `January 1, 2024 - January 31, 2024`
- Owner: `John Doe`
- Financials:
  - Gross Rental Income: `5,000.00 XOF`
  - Total Expenses: `500.00 XOF`
  - Agency Commission: `500.00 XOF`
  - Net Amount: `4,000.00 XOF`
- Rental income details (property by property)
- Expense details (itemized)
- Adjustments (if any)

---

## Error Scenario Testing

### Scenario 1: Documents Module Unavailable

**Setup**:
```bash
# Stop Documents Module (if running separately)
# Or simulate by breaking the dependency
```

**Test**: Create invoice or statement

**Expected Behavior**:
- Entity creation succeeds (200 OK)
- Logs show: `Documents Module unavailable, skipping PDF generation`
- No document record created
- Business operations continue normally

### Scenario 2: Invalid Template

**Setup**:
```bash
# Delete or corrupt a template
rm /path/to/templates/invoice-default.hbs
```

**Test**: Create invoice

**Expected Behavior**:
- Invoice creation succeeds
- Logs show: `Error generating invoice PDF: template not found`
- Invoice exists without PDF
- Can manually regenerate PDF later

### Scenario 3: File Storage Failure

**Setup**:
```bash
# Simulate file storage failure (full disk, permissions, etc.)
```

**Test**: Generate document

**Expected Behavior**:
- Entity creation succeeds
- PDF generation fails gracefully
- Error logged: `Error saving PDF to storage`
- Document record may exist with `failed` status

---

## Performance Testing

### Test 1: Concurrent Invoice Creation

```bash
#!/bin/bash
# concurrent-invoices.sh

TOKEN="<your-token>"
TENANT_ID="<tenant-uuid>"
CUSTOMER_ID="<customer-uuid>"

for i in {1..50}; do
  (
    curl -X POST http://localhost:8080/api/v1/financial/invoices \
      -H "Content-Type: application/json" \
      -H "Authorization: Bearer $TOKEN" \
      -H "X-Tenant-ID: $TENANT_ID" \
      -d "{
        \"customer_id\": \"$CUSTOMER_ID\",
        \"invoice_items\": [
          {\"description\": \"Service $i\", \"quantity\": 1, \"unit_price\": 100.00}
        ]
      }" &
  )
done

wait
echo "All 50 invoices created"
```

**Expected Results**:
- All 50 requests complete successfully
- API response time < 500ms per request
- All PDFs generated within 10 seconds
- Check logs: `grep "Invoice PDF generated" logs/app.log | wc -l` should show 50

### Test 2: Load Test with Apache Bench

```bash
# Create payload file
cat > invoice-payload.json <<EOF
{
  "customer_id": "<customer-uuid>",
  "invoice_items": [
    {"description": "Test Service", "quantity": 1, "unit_price": 100.00}
  ]
}
EOF

# Run load test
ab -n 100 -c 10 \
  -H "Authorization: Bearer <token>" \
  -H "X-Tenant-ID: <tenant-uuid>" \
  -H "Content-Type: application/json" \
  -p invoice-payload.json \
  http://localhost:8080/api/v1/financial/invoices
```

**Expected Metrics**:
- Requests per second: > 50
- Mean response time: < 500ms
- Failed requests: 0
- Memory usage: Stable (no leaks)

---

## Monitoring During Tests

### 1. Application Logs

```bash
# Tail logs in real-time
tail -f logs/app.log

# Filter for Documents Module events
tail -f logs/app.log | grep "documents"

# Filter for errors
tail -f logs/app.log | grep "ERROR"
```

### 2. Database Queries

```sql
-- Check document records
SELECT 
  document_type,
  status,
  COUNT(*) as count,
  AVG(EXTRACT(EPOCH FROM (generated_at - created_at))) as avg_generation_time_seconds
FROM documents
WHERE created_at > NOW() - INTERVAL '1 hour'
GROUP BY document_type, status;

-- Check recent invoices with PDFs
SELECT 
  i.invoice_number,
  i.created_at as invoice_created,
  d.generated_at as pdf_generated,
  EXTRACT(EPOCH FROM (d.generated_at - i.created_at)) as generation_time_seconds
FROM invoices i
LEFT JOIN documents d ON d.related_entity_id = i.id::text
WHERE i.created_at > NOW() - INTERVAL '1 hour'
ORDER BY i.created_at DESC
LIMIT 20;

-- Check for failed PDF generations
SELECT 
  id,
  document_type,
  related_entity_id,
  status,
  error_message,
  created_at
FROM documents
WHERE status = 'failed'
  AND created_at > NOW() - INTERVAL '1 hour';
```

### 3. Resource Monitoring

```bash
# CPU and memory usage
docker stats maagi_backend

# Goroutine count (add to your health endpoint)
curl http://localhost:8080/health | jq '.goroutines'

# File storage usage
du -sh /path/to/documents/storage
```

---

## Troubleshooting

### Issue 1: PDF Not Generated

**Symptoms**:
- Invoice created but no document record
- No log entry for PDF generation

**Checks**:
1. Is Documents Module initialized?
   ```bash
   grep "Documents Module initialized" logs/app.log
   ```

2. Check if documentService is nil:
   ```bash
   grep "Documents Module unavailable" logs/app.log
   ```

3. Check bootstrap configuration:
   - `cmd/api/bootstrap/modules/documents.go` registered?
   - `cmd/api/main.go` includes Documents Module?

### Issue 2: PDF Generation Error

**Symptoms**:
- Document record with `failed` status
- Error logs

**Checks**:
1. Template exists?
   ```bash
   ls -la /path/to/templates/
   ```

2. Template syntax valid?
   ```bash
   # Test template manually
   ```

3. Brand settings configured?
   ```sql
   SELECT * FROM brand_settings WHERE tenant_id = '<tenant-uuid>';
   ```

### Issue 3: Slow PDF Generation

**Symptoms**:
- PDFs taking > 10 seconds to generate
- High CPU usage

**Checks**:
1. Too many concurrent requests?
   ```bash
   ps aux | grep wkhtmltopdf | wc -l
   ```

2. Large documents?
   ```sql
   SELECT AVG(file_size) FROM documents WHERE document_type = 'invoice';
   ```

3. Template complexity?
   - Simplify template
   - Reduce images/styling

---

## Test Checklist

### Before Testing
- [ ] Database running and migrated
- [ ] Redis running
- [ ] NATS running (if using events)
- [ ] Application running
- [ ] Test token generated
- [ ] Test customer/owner/property data created

### Financial Module Tests
- [ ] Create invoice → PDF generated
- [ ] PDF contains correct data
- [ ] Async generation completes < 5 seconds
- [ ] Error handling works (template missing, etc.)
- [ ] Concurrent invoice creation works

### Rental Module Tests
- [ ] Generate lease agreement → PDF generated
- [ ] PDF contains lease terms (PaymentDay, LateFeePercentage, etc.)
- [ ] Routing to Documents Module works
- [ ] Fallback to legacy works (when Documents Module nil)
- [ ] Multiple concurrent leases work

### Owner Module Tests
- [ ] Generate statement → PDF generated
- [ ] PDF contains financial breakdown
- [ ] Rental incomes formatted correctly
- [ ] Expenses formatted correctly
- [ ] Adjustments formatted correctly
- [ ] Async generation completes < 5 seconds

### Error Scenarios
- [ ] Documents Module unavailable → Graceful degradation
- [ ] Invalid template → Error logged, entity succeeds
- [ ] File storage failure → Error logged
- [ ] Database error → Proper rollback

### Performance Tests
- [ ] 50 concurrent requests succeed
- [ ] API response time < 500ms
- [ ] All PDFs generated within 10 seconds
- [ ] No memory leaks
- [ ] Goroutines cleaned up

---

## Next Steps

After completing integration tests:
1. Document any issues found
2. Fix critical bugs
3. Update test scenarios based on findings
4. Create automated integration test suite
5. Move to Step 16: Cleanup & Migration

---

*Last Updated: 2024*
