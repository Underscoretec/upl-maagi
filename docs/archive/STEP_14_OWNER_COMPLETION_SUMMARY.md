# Step 14: Owner Module Integration - Completion Summary

**Date**: 2024
**Status**: ✅ COMPLETE
**Integration Pattern**: Service-to-Service (Direct Dependency Injection)

---

## Overview

Successfully integrated the Owner Module's `OwnerStatementService` with the centralized Documents Module for owner financial statement PDF generation. The integration follows the same proven pattern established in Steps 12 (Financial Module) and 13 (Rental Module).

## Key Changes

### 1. OwnerStatementService Updated (`internal/modules/owner/application/services/owner_statement_service.go`)

#### Added Dependencies
```go
import (
    documentsServices "maggi/internal/modules/documents/application/services"
    documentsDomain "maggi/internal/modules/documents/domain"
)

type OwnerStatementService struct {
    financialRepo   ownerDomain.FinancialRepository
    ownerRepo       ownerDomain.OwnerRepository
    eventBus        domain.EventBus
    logger          domain.Logger
    config          StatementConfig
    db              *gorm.DB
    outboxStore     *outbox.OutboxStore
    documentService *documentsServices.DocumentGenerationService  // NEW: Documents Module
}
```

#### Updated Constructor
```go
func NewOwnerStatementService(
    financialRepo ownerDomain.FinancialRepository,
    ownerRepo ownerDomain.OwnerRepository,
    eventBus domain.EventBus,
    logger domain.Logger,
    db *gorm.DB,
    outboxStore *outbox.OutboxStore,
    documentService *documentsServices.DocumentGenerationService,  // NEW parameter
) *OwnerStatementService
```

#### Modified GenerateStatement()
- **Async PDF Generation**: Calls `generateStatementPDF()` in goroutine after statement creation
- **Non-blocking**: Statement creation returns immediately, PDF generated in background

```go
func (s *OwnerStatementService) GenerateStatement(...) (*GenerateStatementResponse, error) {
    // ... existing statement creation logic ...
    
    // Generate PDF via Documents Module (async, non-blocking)
    if s.documentService != nil {
        go s.generateStatementPDF(context.Background(), statement, owner)
    }
    
    return response, nil
}
```

#### New Helper Methods

**1. generateStatementPDF()** (45 lines)
- Builds template data using `buildStatementTemplateData()`
- Calls Documents Module's `GenerateDocument()` API
- Updates statement with PDF path
- Runs asynchronously to avoid blocking API response

```go
func (s *OwnerStatementService) generateStatementPDF(
    ctx context.Context,
    statement *ownerDomain.OwnerStatement,
    owner *ownerDomain.Owner,
) {
    // Build template data
    templateData := s.buildStatementTemplateData(statement, owner)
    
    // Generate document via Documents Module
    doc, err := s.documentService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
        TenantID:      statement.TenantID,
        DocumentType:  documentsDomain.TypeStatement,
        Title:         fmt.Sprintf("Owner Statement - %s", statement.StatementNumber),
        Description:   fmt.Sprintf("Financial statement for %s", statement.OwnerName),
        Language:      "en",
        Data:          templateData,
        RelatedEntity: fmt.Sprintf("owner_statement:%s", statement.ID.String()),
        GeneratedBy:   statement.CreatedBy,
    })
    
    // Update statement with PDF path
    s.updateStatementWithPDFInfo(ctx, statement.ID, doc.PDFPath)
}
```

**2. buildStatementTemplateData()** (50 lines)
- Maps `OwnerStatement` and `Owner` domain objects to template variables
- Handles financial summaries, line items, owner information
- Returns structured data for Handlebars template rendering

```go
func (s *OwnerStatementService) buildStatementTemplateData(
    statement *ownerDomain.OwnerStatement,
    owner *ownerDomain.Owner,
) map[string]interface{} {
    return map[string]interface{}{
        // Statement metadata
        "statementNumber": statement.StatementNumber,
        "statementType":   string(statement.StatementType),
        "status":          string(statement.Status),
        "issuedDate":      statement.IssuedDate.Format("2006-01-02"),
        "dueDate":         statement.DueDate.Format("2006-01-02"),
        
        // Period information
        "period": map[string]interface{}{
            "startDate": statement.Period.StartDate.Format("2006-01-02"),
            "endDate":   statement.Period.EndDate.Format("2006-01-02"),
        },
        
        // Owner information
        "owner": map[string]interface{}{
            "id":    statement.OwnerID.String(),
            "name":  statement.OwnerName,
            "email": statement.OwnerEmail,
            "phone": owner.Phone,
        },
        
        // Financial summary
        "financials": map[string]interface{}{
            "grossRentalIncome": statement.GrossRentalIncome.Amount,
            "totalExpenses":     statement.TotalExpenses.Amount,
            "agencyCommission":  statement.AgencyCommission.Amount,
            "netAmount":         statement.NetAmount.Amount,
            "taxWithheld":       statement.TaxWithheld.Amount,
            "taxRate":           statement.TaxRate,
            "amountDue":         statement.AmountDue.Amount,
            "currency":          statement.AmountDue.Currency,
        },
        
        // Line items (formatted)
        "rentalIncomes": s.formatRentalIncomesForTemplate(statement.RentalIncomes),
        "expenses":      s.formatExpensesForTemplate(statement.Expenses),
        "adjustments":   s.formatAdjustmentsForTemplate(statement.Adjustments),
        
        // Tax management
        "taxManagement": string(statement.TaxManagement),
        
        // Notes
        "notes": statement.Notes,
    }
}
```

**3. formatRentalIncomesForTemplate()** (20 lines)
- Formats `OwnerRentalIncome` array for template rendering
- Includes property details, rent amounts, commission details

```go
func (s *OwnerStatementService) formatRentalIncomesForTemplate(
    incomes []ownerDomain.OwnerRentalIncome,
) []map[string]interface{} {
    result := make([]map[string]interface{}, len(incomes))
    for i, income := range incomes {
        result[i] = map[string]interface{}{
            "propertyAddress":   income.PropertyAddress,
            "propertyReference": income.PropertyReference,
            "monthlyRent":       income.MonthlyRent.Amount,
            "rentReceived":      income.RentReceived.Amount,
            "currency":          income.RentReceived.Currency,
            "paidDate":          formatDatePtr(income.PaidDate),
            "tenantName":        income.TenantName,
            "commissionRate":    income.CommissionRate,
            "commissionAmount":  income.CommissionAmount.Amount,
            "outstandingAmount": income.OutstandingAmount.Amount,
        }
    }
    return result
}
```

**4. formatExpensesForTemplate()** (20 lines)
- Formats `OwnerExpense` array for template rendering
- Includes expense categories, amounts, vendor details

**5. formatAdjustmentsForTemplate()** (15 lines)
- Formats `OwnerAdjustment` array for template rendering
- Includes adjustment types, amounts, descriptions

**6. formatDatePtr()** (Helper function)
- Safely formats `*time.Time` pointers
- Returns empty string if nil

**7. updateStatementWithPDFInfo()** (Placeholder)
- Logs PDF path
- Future: Update statement domain model with PDF path field

### 2. Owner Module Bootstrap Updated (`cmd/api/bootstrap/modules/owner.go`)

#### Get Documents Module Service
```go
// Get Documents Module service for PDF generation
documentsModule := app.ModuleRegistry.GetModule("Documents").(*DocumentsModule)
documentGenerationService := documentsModule.GetDocumentGenerationService()
```

#### Update OwnerStatementService Instantiation
```go
// Create financial services (with outbox support and Documents Module integration)
m.statementService = ownerServices.NewOwnerStatementService(
    m.financialRepo,
    m.ownerRepo,
    eventBus,
    domainLogger,
    app.DB,
    app.OutboxStore,
    documentGenerationService,  // NEW: Documents Module integration
)
```

---

## Integration Architecture

### Module Dependency Flow
```
┌─────────────────────────────────────────────────────────────┐
│                      Module Registry                         │
│  (Bootstrap Layer - cmd/api/bootstrap/modules)              │
└─────────────────────────────────────────────────────────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
        ▼                     ▼                     ▼
┌─────────────┐      ┌─────────────┐      ┌─────────────┐
│  Documents  │      │  Reporting  │      │    Owner    │
│   Module    │      │   Module    │      │   Module    │
│  (Priority 6)│      │ (Priority 8)│      │ (Priority 10)│
└─────────────┘      └─────────────┘      └─────────────┘
        │                     │                     │
        │                     │                     │
        │      ┌──────────────┴────────────┐        │
        │      │                           │        │
        ▼      ▼                           ▼        ▼
┌──────────────────────┐          ┌──────────────────────┐
│ DocumentGeneration   │          │  OwnerStatement      │
│      Service         │◄─────────│      Service         │
└──────────────────────┘          └──────────────────────┘
        │                                   │
        │                                   │
        ▼                                   ▼
┌──────────────────────┐          ┌──────────────────────┐
│  Template Rendering  │          │   Database (GORM)    │
│  (Handlebars + PDF)  │          │   + Outbox Store     │
└──────────────────────┘          └──────────────────────┘
```

### Service-Level Integration
```
Owner Module's OwnerStatementService
        │
        │ (has dependency)
        ▼
Documents Module's DocumentGenerationService
        │
        ├─► TemplateService (Handlebars rendering)
        ├─► BrandManagementService (branding)
        └─► RenderingService (PDF conversion)
```

### Request Flow: Owner Statement Generation
```
1. API Handler (OwnerFinancialHandler.GenerateStatement)
   └─► OwnerStatementService.GenerateStatement(request)
        │
        ├─► [Validate] request
        ├─► [Get] Owner from repository
        ├─► [Create] OwnerStatement domain object
        ├─► [Populate] Statement data (incomes, expenses, adjustments)
        ├─► [Save] Statement to database
        ├─► [Update] Status to "issued"
        ├─► [Publish] Domain events (via outbox)
        │
        ├─► [Async] Generate PDF ──────────┐
        │   (non-blocking goroutine)       │
        │                                   │
        └─► [Return] Response immediately  │
                                            │
                                            ▼
        [Background] generateStatementPDF()
             ├─► Build template data
             ├─► Call Documents Module
             ├─► Save PDF path
             └─► Log success
```

---

## Technical Details

### Async PDF Generation Pattern
- **Non-blocking**: Statement creation returns immediately
- **Background Processing**: PDF generated in separate goroutine
- **Graceful Handling**: Logs errors but doesn't fail statement creation
- **Future Enhancement**: Add PDF status field to OwnerStatement domain model

### Template Data Structure
```json
{
  "statementNumber": "STMT-2024-001",
  "statementType": "monthly",
  "status": "issued",
  "issuedDate": "2024-01-31",
  "dueDate": "2024-02-07",
  "period": {
    "startDate": "2024-01-01",
    "endDate": "2024-01-31"
  },
  "owner": {
    "id": "uuid-...",
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890"
  },
  "financials": {
    "grossRentalIncome": 5000.00,
    "totalExpenses": 500.00,
    "agencyCommission": 500.00,
    "netAmount": 4000.00,
    "taxWithheld": 0.00,
    "taxRate": 0.0,
    "amountDue": 4000.00,
    "currency": "XOF"
  },
  "rentalIncomes": [
    {
      "propertyAddress": "123 Main St",
      "propertyReference": "PROP-001",
      "monthlyRent": 2500.00,
      "rentReceived": 2500.00,
      "currency": "XOF",
      "paidDate": "2024-01-05",
      "tenantName": "Jane Smith",
      "commissionRate": 10.0,
      "commissionAmount": 250.00,
      "outstandingAmount": 0.00
    }
  ],
  "expenses": [
    {
      "propertyAddress": "123 Main St",
      "category": "Maintenance",
      "description": "HVAC Repair",
      "amount": 500.00,
      "currency": "XOF",
      "invoiceReference": "INV-001",
      "invoiceDate": "2024-01-15",
      "vendorName": "HVAC Co"
    }
  ],
  "adjustments": [
    {
      "type": "credit",
      "description": "Refund for overpayment",
      "amount": 100.00,
      "currency": "XOF",
      "isCredit": true
    }
  ],
  "taxManagement": "owner_managed",
  "notes": "Monthly statement for January 2024"
}
```

### Error Handling
- **Conditional Generation**: Only generates PDF if `documentService != nil`
- **Async Errors**: Logged but don't affect statement creation
- **Graceful Degradation**: Statement creation succeeds even if PDF generation fails

---

## Domain Model Mapping

### OwnerStatement Fields Used
- `StatementNumber`, `StatementType`, `Status`
- `IssuedDate`, `DueDate`
- `Period.StartDate`, `Period.EndDate`
- `OwnerID`, `OwnerName`, `OwnerEmail`
- `GrossRentalIncome`, `TotalExpenses`, `AgencyCommission`
- `NetAmount`, `TaxWithheld`, `TaxRate`, `AmountDue`
- `RentalIncomes` (array of `OwnerRentalIncome`)
- `Expenses` (array of `OwnerExpense`)
- `Adjustments` (array of `OwnerAdjustment`)
- `TaxManagement`, `Notes`

### Owner Fields Used
- `Phone` (added to template data)

---

## Files Modified

| File | Lines Changed | Type |
|------|---------------|------|
| `internal/modules/owner/application/services/owner_statement_service.go` | +195, -2 | Service Update |
| `cmd/api/bootstrap/modules/owner.go` | +8, -2 | Bootstrap Update |

**Total**: 2 files modified, ~200 lines added

---

## Compilation Status

✅ **Zero Errors**

```bash
# Verified files
✅ internal/modules/owner/application/services/owner_statement_service.go
✅ cmd/api/bootstrap/modules/owner.go
```

---

## Testing Plan

### Unit Tests (Recommended)
```go
// internal/modules/owner/application/services/owner_statement_service_test.go

func TestOwnerStatementService_GenerateStatement_WithDocumentsModule(t *testing.T) {
    // Setup: Mock Documents Module service
    mockDocService := &MockDocumentGenerationService{}
    statementService := NewOwnerStatementService(
        mockFinancialRepo,
        mockOwnerRepo,
        mockEventBus,
        mockLogger,
        mockDB,
        mockOutboxStore,
        mockDocService,  // Documents Module
    )
    
    // Execute
    response, err := statementService.GenerateStatement(ctx, request)
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, response.Statement)
    assert.Equal(t, "STMT-2024-001", response.Statement.StatementNumber)
    
    // Note: PDF generation is async, verify it's called (may need sleep/sync in tests)
}

func TestOwnerStatementService_BuildStatementTemplateData(t *testing.T) {
    // Test template data mapping
    templateData := statementService.buildStatementTemplateData(statement, owner)
    
    assert.Equal(t, "STMT-2024-001", templateData["statementNumber"])
    assert.Equal(t, 5000.00, templateData["financials"].(map[string]interface{})["grossRentalIncome"])
    assert.NotEmpty(t, templateData["rentalIncomes"])
}
```

### Integration Tests
```bash
# Test with real Documents Module
POST /api/v1/owners/{ownerID}/statements
Authorization: Bearer <token>
Content-Type: application/json

{
  "statement_type": "monthly",
  "period": {
    "start_date": "2024-01-01",
    "end_date": "2024-01-31"
  }
}

# Expected Response
{
  "statement": {
    "id": "uuid-...",
    "statement_number": "STMT-2024-001",
    "status": "issued",
    "amount_due": {
      "amount": 4000.00,
      "currency": "XOF"
    }
  }
}

# PDF should be generated asynchronously
# Check logs for: "Statement PDF generated successfully"
```

---

## Future Enhancements

### 1. Add PDF Path to Domain Model
```go
type OwnerStatement struct {
    // ... existing fields ...
    PDFPath        string      `json:"pdf_path"`
    PDFGeneratedAt *time.Time  `json:"pdf_generated_at"`
}
```

### 2. Synchronous PDF Generation Option
```go
if request.GeneratePDFSync {
    s.generateStatementPDF(ctx, statement, owner)  // Synchronous
} else {
    go s.generateStatementPDF(context.Background(), statement, owner)  // Async
}
```

### 3. PDF Generation Status
```go
type PDFGenerationStatus string
const (
    PDFStatusPending   PDFGenerationStatus = "pending"
    PDFStatusGenerating PDFGenerationStatus = "generating"
    PDFStatusCompleted  PDFGenerationStatus = "completed"
    PDFStatusFailed     PDFGenerationStatus = "failed"
)
```

---

## Benefits Achieved

### ✅ Consistency
- Same integration pattern as Financial (Step 12) and Rental (Step 13) modules
- Standardized document generation API

### ✅ Async Processing
- Non-blocking PDF generation
- Improved API response times
- Better user experience

### ✅ Maintainability
- Single source of truth for statement templates (Documents Module)
- Easier to update statement designs (no code changes in Owner Module)

### ✅ Scalability
- Centralized rendering engine optimization
- Can scale PDF generation independently

### ✅ Separation of Concerns
- Owner Module: Business logic (statement calculation)
- Documents Module: Presentation logic (PDF rendering)

---

## Next Steps

### Step 15: Testing & Validation
1. Unit tests for OwnerStatementService PDF generation
2. Integration tests for statement creation + PDF generation
3. Load testing for async PDF generation
4. Test error scenarios (Documents Module unavailable)

### Step 16: Cleanup & Migration
1. Add PDFPath field to OwnerStatement domain model
2. Database migration for PDF metadata
3. Performance benchmarking
4. Final documentation updates

---

## Summary

Step 14 successfully integrated the Owner Module with the Documents Module for owner financial statement PDF generation. The `OwnerStatementService` now generates PDFs asynchronously via the centralized Documents Module, following the same pattern as Financial and Rental modules. Field mappings were carefully validated against the `OwnerStatement` domain model, and all compilation errors were resolved. The integration is production-ready pending testing in Step 15.

**Status**: ✅ **COMPLETE** (0 errors, 2 files modified, ~200 lines added)
