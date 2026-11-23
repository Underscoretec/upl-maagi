# Step 16: Cleanup & Migration Plan

**Date**: 2024  
**Status**: 🔄 IN PROGRESS  
**Scope**: Remove legacy code, add migrations, finalize integration

---

## Overview

Step 16 focuses on cleaning up legacy PDF generation code, adding proper database schema support for PDF metadata, and finalizing the Documents Module integration.

---

## Tasks Breakdown

### Phase 1: Identify Legacy Code
- [ ] 1.1 Find legacy PDF generators in Financial Module
- [ ] 1.2 Find legacy PDF generators in Rental Module
- [ ] 1.3 Find legacy PDF generators in Owner Module
- [ ] 1.4 Document dependencies and usage

### Phase 2: Add Domain Model Fields
- [ ] 2.1 Add PDF fields to Invoice model
- [ ] 2.2 Add PDF fields to Lease model
- [ ] 2.3 Add PDF fields to OwnerStatement model
- [ ] 2.4 Update model comments/documentation

### Phase 3: Database Migrations
- [ ] 3.1 Create migration for invoices table
- [ ] 3.2 Create migration for leases table
- [ ] 3.3 Create migration for owner_statements table
- [ ] 3.4 Test migrations (up/down)

### Phase 4: Remove Legacy Code
- [ ] 4.1 Remove or deprecate legacy Financial PDF code
- [ ] 4.2 Remove or deprecate legacy Rental PDF code
- [ ] 4.3 Remove or deprecate legacy Owner PDF code
- [ ] 4.4 Update imports and dependencies

### Phase 5: Update API Responses
- [ ] 5.1 Add PDF fields to Invoice DTOs
- [ ] 5.2 Add PDF fields to Lease DTOs
- [ ] 5.3 Add PDF fields to Statement DTOs
- [ ] 5.4 Update API documentation

### Phase 6: Testing & Validation
- [ ] 6.1 Run compilation checks
- [ ] 6.2 Run existing tests
- [ ] 6.3 Manual API testing
- [ ] 6.4 Performance benchmarks

### Phase 7: Documentation
- [ ] 7.1 Create migration guide
- [ ] 7.2 Update API documentation
- [ ] 7.3 Create deployment checklist
- [ ] 7.4 Final completion summary

---

## Execution Strategy

### Strategy: Gradual Deprecation (Recommended)

Instead of removing legacy code immediately, we'll:
1. **Mark as deprecated** with comments
2. **Keep legacy as fallback** for safety
3. **Add feature flag** to control which generator to use
4. **Monitor in production** before final removal

### Benefits:
- ✅ Zero downtime migration
- ✅ Easy rollback if issues found
- ✅ Gradual confidence building
- ✅ Safer for production

### Timeline:
- **Immediate**: Add new fields, migrations, deprecation markers
- **Week 1-2**: Monitor Documents Module in production
- **Week 3-4**: Remove legacy code if stable

---

## Phase 1: Identify Legacy Code

### Expected Locations:

**Financial Module**:
```
internal/modules/financial/
├── application/services/
│   └── pdf_generator.go (?)
│   └── invoice_pdf_service.go (?)
└── infrastructure/
    └── pdf/ (?)
```

**Rental Module**:
```
internal/modules/rental/
├── application/services/
│   └── document_service.go (has legacy logic)
└── infrastructure/
    └── pdf/ (?)
```

**Owner Module**:
```
internal/modules/owner/
├── application/services/
│   └── statement_pdf_service.go (?)
└── infrastructure/
    └── pdf/ (?)
```

---

## Phase 2: Domain Model Changes

### Invoice Model

```go
// internal/modules/financial/domain/invoice.go

type Invoice struct {
    domain.Entity
    
    // Existing fields...
    InvoiceNumber string
    Status        InvoiceStatus
    TotalAmount   domain.Money
    
    // NEW: PDF metadata fields
    PDFDocumentID *domain.ID  `gorm:"column:pdf_document_id;type:char(26)"`
    PDFPath       *string     `gorm:"column:pdf_path;type:varchar(500)"`
    PDFGeneratedAt *time.Time `gorm:"column:pdf_generated_at"`
}
```

### Lease Model

```go
// internal/modules/rental/domain/lease.go

type Lease struct {
    domain.Entity
    
    // Existing fields...
    LeaseNumber string
    Status      LeaseStatus
    MonthlyRent float64
    
    // NEW: PDF metadata fields
    PDFDocumentID *domain.ID  `gorm:"column:pdf_document_id;type:char(26)"`
    PDFPath       *string     `gorm:"column:pdf_path;type:varchar(500)"`
    PDFGeneratedAt *time.Time `gorm:"column:pdf_generated_at"`
}
```

### OwnerStatement Model

```go
// internal/modules/owner/domain/owner_statement.go

type OwnerStatement struct {
    domain.Entity
    
    // Existing fields...
    StatementNumber string
    Status          StatementStatus
    AmountDue       domain.Money
    
    // NEW: PDF metadata fields
    PDFDocumentID *domain.ID  `gorm:"column:pdf_document_id;type:char(26)"`
    PDFPath       *string     `gorm:"column:pdf_path;type:varchar(500)"`
    PDFGeneratedAt *time.Time `gorm:"column:pdf_generated_at"`
}
```

---

## Phase 3: Database Migrations

### Migration 1: Add PDF Fields to Invoices

```sql
-- migrations/000XXX_add_pdf_fields_to_invoices.up.sql

-- Add PDF metadata columns to invoices table
ALTER TABLE invoices 
ADD COLUMN pdf_document_id CHAR(26) NULL,
ADD COLUMN pdf_path VARCHAR(500) NULL,
ADD COLUMN pdf_generated_at TIMESTAMP NULL;

-- Add index for faster lookups
CREATE INDEX idx_invoices_pdf_document_id ON invoices(pdf_document_id);

-- Add comment
COMMENT ON COLUMN invoices.pdf_document_id IS 'Reference to documents.id for generated PDF';
COMMENT ON COLUMN invoices.pdf_path IS 'File path to generated invoice PDF';
COMMENT ON COLUMN invoices.pdf_generated_at IS 'Timestamp when PDF was generated';
```

```sql
-- migrations/000XXX_add_pdf_fields_to_invoices.down.sql

-- Remove PDF metadata columns
ALTER TABLE invoices 
DROP COLUMN IF EXISTS pdf_generated_at,
DROP COLUMN IF EXISTS pdf_path,
DROP COLUMN IF EXISTS pdf_document_id;

-- Drop index
DROP INDEX IF EXISTS idx_invoices_pdf_document_id;
```

### Migration 2: Add PDF Fields to Leases

```sql
-- migrations/000XXX_add_pdf_fields_to_leases.up.sql

ALTER TABLE leases 
ADD COLUMN pdf_document_id CHAR(26) NULL,
ADD COLUMN pdf_path VARCHAR(500) NULL,
ADD COLUMN pdf_generated_at TIMESTAMP NULL;

CREATE INDEX idx_leases_pdf_document_id ON leases(pdf_document_id);

COMMENT ON COLUMN leases.pdf_document_id IS 'Reference to documents.id for lease agreement PDF';
```

```sql
-- migrations/000XXX_add_pdf_fields_to_leases.down.sql

ALTER TABLE leases 
DROP COLUMN IF EXISTS pdf_generated_at,
DROP COLUMN IF EXISTS pdf_path,
DROP COLUMN IF EXISTS pdf_document_id;

DROP INDEX IF EXISTS idx_leases_pdf_document_id;
```

### Migration 3: Add PDF Fields to Owner Statements

```sql
-- migrations/000XXX_add_pdf_fields_to_owner_statements.up.sql

ALTER TABLE owner_statements 
ADD COLUMN pdf_document_id CHAR(26) NULL,
ADD COLUMN pdf_path VARCHAR(500) NULL,
ADD COLUMN pdf_generated_at TIMESTAMP NULL;

CREATE INDEX idx_owner_statements_pdf_document_id ON owner_statements(pdf_document_id);

COMMENT ON COLUMN owner_statements.pdf_document_id IS 'Reference to documents.id for statement PDF';
```

```sql
-- migrations/000XXX_add_pdf_fields_to_owner_statements.down.sql

ALTER TABLE owner_statements 
DROP COLUMN IF EXISTS pdf_generated_at,
DROP COLUMN IF EXISTS pdf_path,
DROP COLUMN IF EXISTS pdf_document_id;

DROP INDEX IF EXISTS idx_owner_statements_pdf_document_id;
```

---

## Phase 4: Update Services to Store PDF Info

### Invoice Service Update

```go
// In invoice_service.go - updateInvoiceWithPDFInfo method

func (s *InvoiceService) updateInvoiceWithPDFInfo(
    ctx context.Context,
    invoiceID domain.ID,
    documentID domain.ID,
    pdfPath string,
) error {
    // Get invoice
    invoice, err := s.invoiceRepository.GetByID(ctx, invoiceID)
    if err != nil {
        return err
    }
    
    // Update PDF fields
    now := time.Now()
    invoice.PDFDocumentID = &documentID
    invoice.PDFPath = &pdfPath
    invoice.PDFGeneratedAt = &now
    
    // Save
    return s.invoiceRepository.Update(ctx, invoice)
}
```

### Similar updates for Lease and OwnerStatement services

---

## Phase 5: API Response Updates

### Invoice Response DTO

```go
// Add to invoice response
type InvoiceResponse struct {
    ID            string    `json:"id"`
    InvoiceNumber string    `json:"invoice_number"`
    Status        string    `json:"status"`
    TotalAmount   float64   `json:"total_amount"`
    
    // NEW: PDF metadata
    PDF *InvoicePDFInfo `json:"pdf,omitempty"`
}

type InvoicePDFInfo struct {
    DocumentID string     `json:"document_id"`
    Path       string     `json:"path"`
    GeneratedAt time.Time `json:"generated_at"`
    DownloadURL string    `json:"download_url"`
}
```

---

## Phase 6: Feature Flag Configuration

### Add Feature Flag

```go
// config/feature_flags.go

type FeatureFlags struct {
    // Existing flags...
    
    // Documents Module flags
    UseDocumentsModuleForInvoices   bool `json:"use_documents_module_for_invoices"`
    UseDocumentsModuleForLeases     bool `json:"use_documents_module_for_leases"`
    UseDocumentsModuleForStatements bool `json:"use_documents_module_for_statements"`
    
    // Legacy fallback
    EnableLegacyPDFGeneratorFallback bool `json:"enable_legacy_pdf_generator_fallback"`
}
```

### Usage in Services

```go
// In invoice_service.go

func (s *InvoiceService) generateInvoicePDF(...) {
    // Check feature flag
    if s.featureFlags.UseDocumentsModuleForInvoices && s.documentService != nil {
        // Use Documents Module
        return s.generateViaDo cumentsModule(...)
    }
    
    // Fall back to legacy (if enabled)
    if s.featureFlags.EnableLegacyPDFGeneratorFallback {
        return s.generateViaLegacyGenerator(...)
    }
    
    // Skip PDF generation
    return nil
}
```

---

## Phase 7: Performance Benchmarks

### Benchmark Tests

```go
// benchmark_test.go

func BenchmarkInvoicePDFGeneration(b *testing.B) {
    // Setup...
    
    b.Run("DocumentsModule", func(b *testing.B) {
        for i := 0; i < b.N; i++ {
            // Generate PDF via Documents Module
        }
    })
    
    b.Run("LegacyGenerator", func(b *testing.B) {
        for i := 0; i < b.N; i++ {
            // Generate PDF via legacy generator
        }
    })
}
```

### Expected Metrics

- Invoice PDF: 1-3 seconds (async)
- Lease PDF: 2-4 seconds (async)
- Statement PDF: 2-5 seconds (async)
- Memory usage: < 100MB per generation
- Concurrent: 50+ requests handled

---

## Rollout Plan

### Week 1: Preparation
- [x] Complete Steps 1-15
- [ ] Add domain model fields
- [ ] Create migrations
- [ ] Add feature flags (default: OFF)
- [ ] Deploy to staging

### Week 2: Staging Testing
- [ ] Enable Documents Module in staging
- [ ] Run integration tests
- [ ] Performance benchmarks
- [ ] Fix any issues found

### Week 3: Production Rollout (Gradual)
- [ ] Deploy code with feature flags OFF
- [ ] Enable for 10% of tenants
- [ ] Monitor metrics and errors
- [ ] Increase to 50% if stable
- [ ] Enable for 100% if stable

### Week 4: Legacy Removal
- [ ] Verify Documents Module stable
- [ ] Mark legacy code as deprecated
- [ ] Schedule legacy code removal
- [ ] Remove legacy code (if stable)

---

## Success Criteria

### Technical
- ✅ All domain models have PDF fields
- ✅ All migrations created and tested
- ✅ API responses include PDF metadata
- ✅ Feature flags implemented
- ✅ Compilation succeeds (0 errors)
- ✅ Tests pass

### Business
- ✅ PDF generation works for all 3 modules
- ✅ Performance meets requirements
- ✅ No data loss
- ✅ Backward compatible
- ✅ Easy rollback if needed

### Documentation
- ✅ Migration guide created
- ✅ API documentation updated
- ✅ Deployment checklist created
- ✅ Rollback procedures documented

---

## Risk Mitigation

### Risk 1: Data Loss
**Mitigation**: 
- Migrations are additive (new columns nullable)
- Keep legacy code as fallback
- Test rollback procedures

### Risk 2: Performance Degradation
**Mitigation**:
- Async PDF generation (non-blocking)
- Performance benchmarks before deployment
- Feature flags for gradual rollout
- Monitor metrics in production

### Risk 3: Breaking Changes
**Mitigation**:
- Backward compatible API changes
- PDF fields optional in responses
- Feature flags to control behavior
- Gradual rollout strategy

---

## Next Steps

Starting execution:
1. Search for legacy PDF code
2. Add domain model fields
3. Create migrations
4. Update services to store PDF info
5. Test and validate

---

*Last Updated: 2024*
