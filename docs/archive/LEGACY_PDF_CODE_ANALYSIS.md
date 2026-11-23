# Legacy PDF Code Analysis

**Date**: 2024  
**Purpose**: Document legacy PDF generation code before removal/deprecation

---

## Summary

**Legacy PDF Code Found**:
1. ✅ Rental Module: `internal/modules/rental/infrastructure/pdf/pdf_generator.go`
2. ✅ Invoice Module (old): `internal/modules/invoice/infrastructure/pdf_generator.go`
3. ❌ Financial Module: No legacy PDF generator (already using Documents Module)
4. ❌ Owner Module: No legacy PDF generator (already using Documents Module)

---

## Financial Module

### Current State: ✅ Clean (No Legacy Code)

**Location**: `internal/modules/financial/application/services/invoice_service.go`

**Analysis**:
- Already integrated with Documents Module (Step 12)
- Uses `generateInvoicePDF()` method calling Documents Module
- Has `updateInvoiceWithPDFInfo()` placeholder method
- No legacy PDF generation code found

**Action Required**: 
- ✅ Add PDF fields to Invoice domain model
- ✅ Implement `updateInvoiceWithPDFInfo()` to actually update invoice
- ✅ Create database migration

---

## Rental Module

### Current State: ⚠️ Has Legacy Code

**Legacy PDF Generator**: `internal/modules/rental/infrastructure/pdf/pdf_generator.go`

**Usage in**: `internal/modules/rental/application/services/document_service.go`

**Current Implementation**:
```go
type DocumentService struct {
    // ...
    pdfGenerator    *pdf.PDFGenerator  // Legacy - to be removed
    documentService documentsServices.DocumentGenerationServiceInterface
}

func (s *DocumentService) GenerateLeaseAgreement(ctx context.Context, leaseID, renterID domain.ID) (*GenerateLeaseResponse, error) {
    // Use Documents Module if available, otherwise fall back to legacy PDF generator
    if s.documentService != nil {
        return s.generateLeaseAgreementViaDocumentsModule(ctx, leaseID, renterID)
    }
    
    // Legacy path (uses pdf.PDFGenerator)
    s.logger.Warn("Using legacy PDF generator for lease agreement")
    // ... legacy code ...
}
```

**Files to Deprecate/Remove**:
1. `internal/modules/rental/infrastructure/pdf/pdf_generator.go` - Legacy generator
2. `internal/modules/rental/infrastructure/pdf/pdf_generator_test.go` - Tests

**Action Required**:
- ✅ Mark legacy code as **DEPRECATED** (add comments)
- ✅ Keep legacy as fallback for safety
- ✅ Add PDF fields to Lease domain model
- ✅ Update lease record after PDF generation
- ✅ Create database migration
- 🔮 Future: Remove legacy code after monitoring period

---

## Owner Module

### Current State: ✅ Clean (No Legacy Code)

**Location**: `internal/modules/owner/application/services/owner_statement_service.go`

**Analysis**:
- Already integrated with Documents Module (Step 14)
- Uses `generateStatementPDF()` method calling Documents Module
- Has `updateStatementWithPDFInfo()` placeholder method with TODO comment
- No legacy PDF generation code found

**Action Required**:
- ✅ Add PDF fields to OwnerStatement domain model
- ✅ Implement `updateStatementWithPDFInfo()` to actually update statement
- ✅ Create database migration

---

## Invoice Module (Legacy - Separate from Financial)

### Current State: ⚠️ Legacy Module Exists

**Legacy Files**:
- `internal/modules/invoice/infrastructure/pdf_generator.go`
- `internal/modules/invoice/application/services/pdf_generator.go`

**Note**: This appears to be an OLD invoice module, separate from the current Financial Module.

**Action Required**:
- ✅ Mark as **DEPRECATED** (entire module)
- 🔮 Consider removing entire module if no longer used
- ⚠️ Verify nothing references this module

---

## Domain Model Changes Needed

### 1. Invoice Model

**File**: `internal/modules/financial/domain/invoice.go`

**Current State**: No PDF fields

**Changes Needed**:
```go
type Invoice struct {
    sharedDomain.AggregateRoot
    
    // ... existing fields ...
    
    // PDF Document metadata (NEW)
    PDFDocumentID   *sharedDomain.ID `json:"pdf_document_id,omitempty" gorm:"type:uuid;index"`
    PDFPath         *string          `json:"pdf_path,omitempty"`
    PDFGeneratedAt  *time.Time       `json:"pdf_generated_at,omitempty"`
}
```

### 2. Lease Model

**File**: `internal/modules/rental/domain/lease.go`

**Current State**: Has `ContractURL` and `SignedContractURL` but no PDF fields

**Changes Needed**:
```go
type Lease struct {
    domain.AggregateRoot
    
    // ... existing fields ...
    
    // Document Management (existing)
    ContractURL        *string `json:"contract_url,omitempty"`
    SignedContractURL  *string `json:"signed_contract_url,omitempty"`
    
    // PDF Document metadata (NEW)
    PDFDocumentID   *domain.ID  `json:"pdf_document_id,omitempty" gorm:"type:uuid;index"`
    PDFPath         *string     `json:"pdf_path,omitempty"`
    PDFGeneratedAt  *time.Time  `json:"pdf_generated_at,omitempty"`
}
```

### 3. OwnerStatement Model

**File**: `internal/modules/owner/domain/financial.go`

**Current State**: Has `DocumentPath` and `DocumentHash` but not linked to Documents Module

**Changes Needed**:
```go
type OwnerStatement struct {
    domain.AggregateRoot
    
    // ... existing fields ...
    
    // Document references (existing - may need to update)
    DocumentPath       string                    `json:"document_path"`
    DocumentHash       string                    `json:"document_hash"`
    
    // PDF Document metadata (NEW - links to Documents Module)
    PDFDocumentID   *domain.ID  `json:"pdf_document_id,omitempty" gorm:"type:uuid;index"`
    PDFPath         *string     `json:"pdf_path,omitempty"`
    PDFGeneratedAt  *time.Time  `json:"pdf_generated_at,omitempty"`
}
```

---

## Database Migrations Needed

### Migration 1: Add PDF fields to invoices table

```sql
ALTER TABLE invoices 
ADD COLUMN pdf_document_id UUID NULL,
ADD COLUMN pdf_path VARCHAR(500) NULL,
ADD COLUMN pdf_generated_at TIMESTAMP NULL;

CREATE INDEX idx_invoices_pdf_document_id ON invoices(pdf_document_id);
```

### Migration 2: Add PDF fields to leases table

```sql
ALTER TABLE leases 
ADD COLUMN pdf_document_id UUID NULL,
ADD COLUMN pdf_path VARCHAR(500) NULL,
ADD COLUMN pdf_generated_at TIMESTAMP NULL;

CREATE INDEX idx_leases_pdf_document_id ON leases(pdf_document_id);
```

### Migration 3: Add PDF fields to owner_statements table

```sql
ALTER TABLE owner_statements 
ADD COLUMN pdf_document_id UUID NULL,
ADD COLUMN pdf_path VARCHAR(500) NULL,
ADD COLUMN pdf_generated_at TIMESTAMP NULL;

CREATE INDEX idx_owner_statements_pdf_document_id ON owner_statements(pdf_document_id);
```

---

## Service Method Updates Needed

### 1. Financial Module - InvoiceService

**File**: `internal/modules/financial/application/services/invoice_service.go`

**Current Code** (line 359):
```go
func (s *InvoiceService) updateInvoiceWithPDFInfo(ctx context.Context, invoice *domain.Invoice, pdfPath string) error {
    // TODO: Add PDFPath field to Invoice domain model and update here
    // For now, this is a no-op placeholder
    
    s.logger.Debug("Skipping invoice PDF metadata update (field not yet added to domain model)",
        sharedDomain.Field{Key: "invoice_id", Value: invoice.ID},
        sharedDomain.Field{Key: "pdf_path", Value: pdfPath})
    
    return nil
}
```

**Needs to become**:
```go
func (s *InvoiceService) updateInvoiceWithPDFInfo(ctx context.Context, invoice *domain.Invoice, documentID domain.ID, pdfPath string) error {
    now := time.Now()
    invoice.PDFDocumentID = &documentID
    invoice.PDFPath = &pdfPath
    invoice.PDFGeneratedAt = &now
    
    // Save to database
    return s.invoiceRepository.Update(ctx, invoice)
}
```

### 2. Rental Module - DocumentService

**File**: `internal/modules/rental/application/services/document_service.go`

**Current Code** (line 153):
```go
lease.SignedContractURL = &doc.PDFPath
if err := s.leaseRepository.Update(ctx, lease); err != nil {
    return nil, fmt.Errorf("failed to update lease with contract URL: %w", err)
}
```

**Needs to also set**:
```go
now := time.Now()
lease.SignedContractURL = &doc.PDFPath
lease.PDFDocumentID = &doc.Document.ID
lease.PDFPath = &doc.PDFPath
lease.PDFGeneratedAt = &now

if err := s.leaseRepository.Update(ctx, lease); err != nil {
    return nil, fmt.Errorf("failed to update lease with PDF info: %w", err)
}
```

### 3. Owner Module - OwnerStatementService

**File**: `internal/modules/owner/application/services/owner_statement_service.go`

**Current Code** (line 838):
```go
func (s *OwnerStatementService) updateStatementWithPDFInfo(ctx context.Context, statementID domain.ID, pdfPath string) {
    // TODO: Add PDFPath field to OwnerStatement domain model
    // For now, this is a placeholder
    s.logger.Debug("Statement PDF info recorded",
        domain.Field{Key: "statement_id", Value: statementID},
        domain.Field{Key: "pdf_path", Value: pdfPath})
}
```

**Needs to become**:
```go
func (s *OwnerStatementService) updateStatementWithPDFInfo(ctx context.Context, statementID domain.ID, documentID domain.ID, pdfPath string) error {
    // Get statement
    statement, err := s.financialRepository.GetStatementByID(ctx, statementID)
    if err != nil {
        return fmt.Errorf("failed to get statement: %w", err)
    }
    
    // Update PDF fields
    now := time.Now()
    statement.PDFDocumentID = &documentID
    statement.PDFPath = &pdfPath
    statement.PDFGeneratedAt = &now
    
    // Save
    return s.financialRepository.UpdateStatement(ctx, statement)
}
```

---

## Deprecation Strategy

### Immediate Actions (This Step)

1. **Add deprecation comments** to legacy code:
```go
// DEPRECATED: This legacy PDF generator is deprecated in favor of the Documents Module.
// Use documentsServices.DocumentGenerationService instead.
// This code is kept temporarily for backward compatibility and will be removed in v2.0.
// See: internal/modules/documents for the new implementation.
type PDFGenerator struct {
    // ...
}
```

2. **Add feature flags** to control behavior:
```go
// In config/feature_flags.json
{
  "use_documents_module_for_leases": true,
  "enable_legacy_pdf_fallback": true  // Keep for safety
}
```

3. **Keep legacy as fallback** for safety

### Monitoring Period (Week 1-2)

1. Deploy to staging with Documents Module enabled
2. Monitor metrics:
   - PDF generation success rate
   - Generation time
   - Error rates
   - Fallback usage (should be 0%)

### Gradual Rollout (Week 3-4)

1. Enable for 10% of tenants
2. Monitor closely
3. Increase to 50%, then 100%

### Legacy Removal (Week 4+)

1. After stable period, remove legacy code:
   - Delete `internal/modules/rental/infrastructure/pdf/`
   - Delete `internal/modules/invoice/` (if unused)
   - Remove `pdfGenerator` field from DocumentService
   - Remove feature flags

---

## Summary

### Clean Modules (No Legacy)
- ✅ Financial Module (InvoiceService)
- ✅ Owner Module (OwnerStatementService)

### Modules with Legacy
- ⚠️ Rental Module (DocumentService) - has legacy pdf.PDFGenerator
- ⚠️ Old Invoice Module - entire module is legacy

### Actions Required
1. Add PDF fields to 3 domain models
2. Create 3 database migrations
3. Update 3 service methods to store PDF info
4. Mark legacy code as deprecated
5. Test migrations
6. Monitor in production

---

*Last Updated: 2024*
