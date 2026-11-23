# Step 15: Testing & Validation Guide

**Date**: 2024  
**Status**: 🔄 IN PROGRESS  
**Scope**: Unit Tests, Integration Tests, Manual Testing

---

## Overview

This guide provides comprehensive testing strategies for the Documents Module integration with Financial, Rental, and Owner modules. The testing approach covers unit tests, integration tests, and manual validation procedures.

---

## Testing Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Testing Layers                            │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  1. Unit Tests (Isolated)                                   │
│     - Mock Documents Module service                         │
│     - Test template data building                           │
│     - Test PDF generation logic                             │
│                                                              │
│  2. Integration Tests (With Dependencies)                   │
│     - Real Documents Module                                 │
│     - Real database                                         │
│     - End-to-end document generation                        │
│                                                              │
│  3. Manual Tests (UI/API)                                   │
│     - Test via REST API                                     │
│     - Verify PDF output                                     │
│     - Check async behavior                                  │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

---

## Part 1: Unit Tests

### Test Structure

All unit tests follow this pattern:

```go
package services_test

import (
    "context"
    "testing"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    
    // Module under test
    "maggi/internal/modules/[module]/application/services"
    "[module]Domain" "maggi/internal/modules/[module]/domain"
    
    // Documents Module (for mocking)
    documentsServices "maggi/internal/modules/documents/application/services"
    documentsDomain "maggi/internal/modules/documents/domain"
    
    "maggi/internal/shared/domain"
)

// Mock DocumentGenerationService
type MockDocumentGenerationService struct {
    mock.Mock
}

func (m *MockDocumentGenerationService) GenerateDocument(
    ctx context.Context,
    req documentsServices.GenerateDocumentRequest,
) (*documentsServices.GenerateDocumentResponse, error) {
    args := m.Called(ctx, req)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*documentsServices.GenerateDocumentResponse), args.Error(1)
}

// Test cases...
```

---

## Part 2: Financial Module Tests

### Test File Location
`internal/modules/financial/application/services/invoice_service_integration_test.go`

### Test Cases

#### 1. Test Invoice PDF Generation Called
```go
func TestInvoiceService_CreateInvoice_CallsPDFGeneration(t *testing.T) {
    // Arrange
    mockDocService := new(MockDocumentGenerationService)
    mockInvoiceRepo := new(MockInvoiceRepository)
    mockEventBus := new(MockEventBus)
    
    service := services.NewInvoiceService(
        mockInvoiceRepo,
        mockEventBus,
        mockLogger,
        mockDocService,  // Documents Module
    )
    
    // Setup mock expectations
    mockInvoiceRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
    mockEventBus.On("Publish", mock.Anything, mock.Anything).Return(nil)
    
    // We expect GenerateDocument to be called
    mockDocService.On("GenerateDocument", 
        mock.Anything, 
        mock.MatchedBy(func(req documentsServices.GenerateDocumentRequest) bool {
            return req.DocumentType == documentsDomain.TypeInvoice
        }),
    ).Return(&documentsServices.GenerateDocumentResponse{
        Document: &documentsDomain.Document{
            Entity: domain.Entity{ID: domain.NewID()},
        },
        PDFPath: "/documents/invoices/invoice-123.pdf",
    }, nil)
    
    request := services.CreateInvoiceRequest{
        TenantID:     domain.NewID(),
        CustomerID:   domain.NewID(),
        InvoiceItems: []services.InvoiceItemRequest{
            {Description: "Item 1", Amount: 100.0},
        },
    }
    
    // Act
    response, err := service.CreateInvoice(context.Background(), request)
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, response)
    
    // Note: PDF generation is async, so we can't directly assert it was called
    // In a real scenario, you might use channels or sync mechanisms
    
    mockInvoiceRepo.AssertExpectations(t)
}
```

#### 2. Test Build Invoice Template Data
```go
func TestInvoiceService_BuildInvoiceTemplateData(t *testing.T) {
    // Arrange
    service := services.NewInvoiceService(
        mockInvoiceRepo,
        mockEventBus,
        mockLogger,
        nil,  // No Documents Module needed for this test
    )
    
    invoice := &financialDomain.Invoice{
        Entity:        domain.Entity{ID: domain.NewID()},
        InvoiceNumber: "INV-2024-001",
        InvoiceDate:   time.Now(),
        DueDate:       time.Now().AddDate(0, 0, 30),
        TotalAmount:   domain.Money{Amount: 1500.00, Currency: "USD"},
    }
    
    customer := &financialDomain.Customer{
        Name:  "John Doe",
        Email: "john@example.com",
    }
    
    // Act
    templateData := service.BuildInvoiceTemplateData(invoice, customer)
    
    // Assert
    assert.Equal(t, "INV-2024-001", templateData["invoiceNumber"])
    assert.Equal(t, 1500.00, templateData["totalAmount"])
    assert.Equal(t, "USD", templateData["currency"])
    
    customerData := templateData["customer"].(map[string]interface{})
    assert.Equal(t, "John Doe", customerData["name"])
    assert.Equal(t, "john@example.com", customerData["email"])
}
```

#### 3. Test Invoice Creation Without Documents Module
```go
func TestInvoiceService_CreateInvoice_WithoutDocumentsModule(t *testing.T) {
    // Arrange - No Documents Module (nil)
    service := services.NewInvoiceService(
        mockInvoiceRepo,
        mockEventBus,
        mockLogger,
        nil,  // No Documents Module
    )
    
    mockInvoiceRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
    
    request := services.CreateInvoiceRequest{
        TenantID:   domain.NewID(),
        CustomerID: domain.NewID(),
    }
    
    // Act
    response, err := service.CreateInvoice(context.Background(), request)
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, response)
    // PDF generation should be skipped gracefully
}
```

---

## Part 3: Rental Module Tests

### Test File Location
`internal/modules/rental/application/services/document_service_integration_test.go`

### Test Cases

#### 1. Test Lease Agreement Generation Routes to Documents Module
```go
func TestDocumentService_GenerateLeaseAgreement_UsesDocumentsModule(t *testing.T) {
    // Arrange
    mockDocService := new(MockDocumentGenerationService)
    mockLeaseRepo := new(MockLeaseRepository)
    mockRenterRepo := new(MockRenterProfileRepository)
    
    service := services.NewDocumentService(
        mockLeaseRepo,
        mockRenterRepo,
        mockFileStorage,
        mockDocService,  // Documents Module
        mockLogger,
    )
    
    lease := &rentalDomain.Lease{
        Entity:      domain.Entity{ID: domain.NewID()},
        LeaseNumber: "LSE-2024-001",
        RenterID:    domain.NewID(),
    }
    
    renter := &rentalDomain.RenterProfile{
        Entity: domain.Entity{ID: lease.RenterID},
        Name:   "Jane Smith",
    }
    
    mockLeaseRepo.On("FindByID", mock.Anything, mock.Anything).Return(lease, nil)
    mockRenterRepo.On("FindByID", mock.Anything, mock.Anything).Return(renter, nil)
    
    mockDocService.On("GenerateDocument",
        mock.Anything,
        mock.MatchedBy(func(req documentsServices.GenerateDocumentRequest) bool {
            return req.DocumentType == documentsDomain.TypeLease
        }),
    ).Return(&documentsServices.GenerateDocumentResponse{
        Document: &documentsDomain.Document{
            Entity: domain.Entity{ID: domain.NewID()},
        },
        PDFPath: "/documents/leases/lease-LSE-2024-001.pdf",
    }, nil)
    
    // Act
    response, err := service.GenerateLeaseAgreement(
        context.Background(),
        lease.ID,
        lease.RenterID,
    )
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, response)
    assert.Contains(t, response.PDFPath, "lease")
    
    mockDocService.AssertExpectations(t)
}
```

#### 2. Test Lease Agreement Falls Back to Legacy
```go
func TestDocumentService_GenerateLeaseAgreement_FallsBackToLegacy(t *testing.T) {
    // Arrange - No Documents Module (nil)
    service := services.NewDocumentService(
        mockLeaseRepo,
        mockRenterRepo,
        mockFileStorage,
        nil,  // No Documents Module - should use legacy
        mockLogger,
    )
    
    lease := &rentalDomain.Lease{
        Entity:      domain.Entity{ID: domain.NewID()},
        LeaseNumber: "LSE-2024-001",
        RenterID:    domain.NewID(),
    }
    
    renter := &rentalDomain.RenterProfile{
        Entity: domain.Entity{ID: lease.RenterID},
        Name:   "Jane Smith",
    }
    
    mockLeaseRepo.On("FindByID", mock.Anything, mock.Anything).Return(lease, nil)
    mockRenterRepo.On("FindByID", mock.Anything, mock.Anything).Return(renter, nil)
    mockFileStorage.On("Upload", mock.Anything, mock.Anything, mock.Anything).Return("/legacy/lease.pdf", nil)
    
    // Act
    response, err := service.GenerateLeaseAgreement(
        context.Background(),
        lease.ID,
        lease.RenterID,
    )
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, response)
    assert.Contains(t, response.PDFPath, "legacy")
}
```

#### 3. Test Build Lease Template Data
```go
func TestDocumentService_BuildLeaseTemplateData(t *testing.T) {
    // Arrange
    service := services.NewDocumentService(
        mockLeaseRepo,
        mockRenterRepo,
        mockFileStorage,
        nil,
        mockLogger,
    )
    
    lease := &rentalDomain.Lease{
        Entity:       domain.Entity{ID: domain.NewID()},
        LeaseNumber:  "LSE-2024-001",
        StartDate:    time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
        EndDate:      time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
        MonthlyRent:  1500.00,
        LeaseTerms: rentalDomain.LeaseTerms{
            PaymentDay:         1,
            LateFeePercentage:  5,
            GracePeriodDays:    5,
        },
    }
    
    renterProfile := &rentalDomain.RenterProfile{
        Name:  "Jane Smith",
        Email: "jane@example.com",
        Phone: "+1234567890",
    }
    
    // Act
    templateData := service.BuildLeaseTemplateData(lease, renterProfile)
    
    // Assert
    assert.Equal(t, "LSE-2024-001", templateData["leaseNumber"])
    assert.Equal(t, 1500.00, templateData["monthlyRent"])
    
    tenant := templateData["tenant"].(map[string]interface{})
    assert.Equal(t, "Jane Smith", tenant["name"])
    
    terms := templateData["terms"].(map[string]interface{})
    assert.Equal(t, 1, terms["paymentDay"])
    assert.Equal(t, 5, terms["lateFeePercentage"])
}
```

---

## Part 4: Owner Module Tests

### Test File Location
`internal/modules/owner/application/services/owner_statement_service_integration_test.go`

### Test Cases

#### 1. Test Statement PDF Generation (Async)
```go
func TestOwnerStatementService_GenerateStatement_GeneratesPDF(t *testing.T) {
    // Arrange
    mockDocService := new(MockDocumentGenerationService)
    mockFinancialRepo := new(MockFinancialRepository)
    mockOwnerRepo := new(MockOwnerRepository)
    
    service := services.NewOwnerStatementService(
        mockFinancialRepo,
        mockOwnerRepo,
        mockEventBus,
        mockLogger,
        mockDB,
        mockOutboxStore,
        mockDocService,  // Documents Module
    )
    
    owner := &ownerDomain.Owner{
        Entity:    domain.Entity{ID: domain.NewID()},
        FirstName: "John",
        LastName:  "Doe",
        Email:     "john@example.com",
        Phone:     "+1234567890",
    }
    
    mockOwnerRepo.On("GetByID", mock.Anything, mock.Anything, mock.Anything).Return(owner, nil)
    mockFinancialRepo.On("CreateStatement", mock.Anything, mock.Anything).Return(nil)
    mockFinancialRepo.On("UpdateStatement", mock.Anything, mock.Anything).Return(nil)
    
    // Expect async PDF generation
    mockDocService.On("GenerateDocument",
        mock.Anything,
        mock.MatchedBy(func(req documentsServices.GenerateDocumentRequest) bool {
            return req.DocumentType == documentsDomain.TypeStatement
        }),
    ).Return(&documentsServices.GenerateDocumentResponse{
        Document: &documentsDomain.Document{
            Entity: domain.Entity{ID: domain.NewID()},
        },
        PDFPath: "/documents/statements/statement-STMT-2024-001.pdf",
    }, nil)
    
    request := services.GenerateStatementRequest{
        OwnerID:       owner.ID,
        TenantID:      domain.NewID(),
        StatementType: ownerDomain.StatementTypeMonthly,
        Period: ownerDomain.StatementPeriod{
            StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
            EndDate:   time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
        },
    }
    
    // Act
    response, err := service.GenerateStatement(context.Background(), request)
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, response)
    assert.NotNil(t, response.Statement)
    
    // Note: PDF generation is async, so we may need to wait or use sync mechanisms
    // In production tests, you might use channels or time.Sleep with a timeout
}
```

#### 2. Test Build Statement Template Data
```go
func TestOwnerStatementService_BuildStatementTemplateData(t *testing.T) {
    // Arrange
    service := services.NewOwnerStatementService(
        mockFinancialRepo,
        mockOwnerRepo,
        mockEventBus,
        mockLogger,
        mockDB,
        mockOutboxStore,
        nil,
    )
    
    statement := &ownerDomain.OwnerStatement{
        StatementNumber:   "STMT-2024-001",
        StatementType:     ownerDomain.StatementTypeMonthly,
        Status:            ownerDomain.StatementStatusIssued,
        IssuedDate:        time.Now(),
        DueDate:           time.Now().AddDate(0, 0, 7),
        GrossRentalIncome: domain.Money{Amount: 5000.00, Currency: "XOF"},
        TotalExpenses:     domain.Money{Amount: 500.00, Currency: "XOF"},
        AgencyCommission:  domain.Money{Amount: 500.00, Currency: "XOF"},
        NetAmount:         domain.Money{Amount: 4000.00, Currency: "XOF"},
        AmountDue:         domain.Money{Amount: 4000.00, Currency: "XOF"},
    }
    
    owner := &ownerDomain.Owner{
        Entity: domain.Entity{ID: domain.NewID()},
        Phone:  "+1234567890",
    }
    
    // Act
    templateData := service.BuildStatementTemplateData(statement, owner)
    
    // Assert
    assert.Equal(t, "STMT-2024-001", templateData["statementNumber"])
    assert.Equal(t, "monthly", templateData["statementType"])
    assert.Equal(t, "issued", templateData["status"])
    
    financials := templateData["financials"].(map[string]interface{})
    assert.Equal(t, 5000.00, financials["grossRentalIncome"])
    assert.Equal(t, 4000.00, financials["amountDue"])
    assert.Equal(t, "XOF", financials["currency"])
}
```

---

## Part 5: Integration Tests

### Setup

Integration tests require:
- Real database (use test database)
- Documents Module running
- All repositories initialized

### Test Structure

```go
// +build integration

package integration_test

import (
    "context"
    "testing"
    "time"
    
    "github.com/stretchr/testify/suite"
    "gorm.io/gorm"
    
    // All required modules
)

type DocumentsIntegrationTestSuite struct {
    suite.Suite
    db               *gorm.DB
    documentsModule  *modules.DocumentsModule
    financialModule  *modules.FinancialModule
    rentalModule     *modules.RentalModule
    ownerModule      *modules.OwnerModule
}

func (suite *DocumentsIntegrationTestSuite) SetupSuite() {
    // Setup test database
    // Initialize all modules
    // Setup test data
}

func (suite *DocumentsIntegrationTestSuite) TearDownSuite() {
    // Cleanup database
    // Close connections
}

func TestDocumentsIntegrationSuite(t *testing.T) {
    suite.Run(t, new(DocumentsIntegrationTestSuite))
}
```

### Integration Test Cases

#### 1. End-to-End Invoice + PDF Generation
```go
func (suite *DocumentsIntegrationTestSuite) TestCreateInvoiceWithPDFGeneration() {
    // Arrange
    ctx := context.Background()
    
    // Create test customer
    customer := createTestCustomer(suite.db)
    
    request := services.CreateInvoiceRequest{
        TenantID:   domain.NewID(),
        CustomerID: customer.ID,
        InvoiceItems: []services.InvoiceItemRequest{
            {Description: "Service 1", Quantity: 1, UnitPrice: 100.00},
            {Description: "Service 2", Quantity: 2, UnitPrice: 50.00},
        },
    }
    
    // Act
    invoiceService := suite.financialModule.GetInvoiceService()
    response, err := invoiceService.CreateInvoice(ctx, request)
    
    // Assert
    suite.NoError(err)
    suite.NotNil(response)
    suite.NotNil(response.Invoice)
    
    // Wait for async PDF generation (with timeout)
    time.Sleep(2 * time.Second)
    
    // Verify document was created
    documentsRepo := suite.documentsModule.GetDocumentRepository()
    documents, err := documentsRepo.FindByRelatedEntity(
        ctx,
        request.TenantID,
        fmt.Sprintf("invoice:%s", response.Invoice.ID),
    )
    
    suite.NoError(err)
    suite.NotEmpty(documents)
    suite.Equal(documentsDomain.TypeInvoice, documents[0].DocumentType)
    suite.NotEmpty(documents[0].FilePath)
}
```

#### 2. End-to-End Lease Agreement Generation
```go
func (suite *DocumentsIntegrationTestSuite) TestGenerateLeaseAgreementWithPDF() {
    // Arrange
    ctx := context.Background()
    
    // Create test lease and renter
    lease := createTestLease(suite.db)
    renter := createTestRenter(suite.db, lease.RenterID)
    
    // Act
    documentService := suite.rentalModule.GetDocumentService()
    response, err := documentService.GenerateLeaseAgreement(
        ctx,
        lease.ID,
        renter.ID,
    )
    
    // Assert
    suite.NoError(err)
    suite.NotNil(response)
    suite.NotEmpty(response.PDFPath)
    suite.Contains(response.PDFPath, "lease")
}
```

#### 3. End-to-End Owner Statement Generation
```go
func (suite *DocumentsIntegrationTestSuite) TestGenerateOwnerStatementWithPDF() {
    // Arrange
    ctx := context.Background()
    
    // Create test owner
    owner := createTestOwner(suite.db)
    
    request := services.GenerateStatementRequest{
        OwnerID:       owner.ID,
        TenantID:      domain.NewID(),
        StatementType: ownerDomain.StatementTypeMonthly,
        Period: ownerDomain.StatementPeriod{
            StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
            EndDate:   time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
        },
        GeneratedBy: domain.NewID(),
    }
    
    // Act
    statementService := suite.ownerModule.GetStatementService()
    response, err := statementService.GenerateStatement(ctx, request)
    
    // Assert
    suite.NoError(err)
    suite.NotNil(response)
    suite.NotNil(response.Statement)
    
    // Wait for async PDF generation
    time.Sleep(2 * time.Second)
    
    // Verify document was created
    documentsRepo := suite.documentsModule.GetDocumentRepository()
    documents, err := documentsRepo.FindByRelatedEntity(
        ctx,
        request.TenantID,
        fmt.Sprintf("owner_statement:%s", response.Statement.ID),
    )
    
    suite.NoError(err)
    suite.NotEmpty(documents)
}
```

---

## Part 6: Manual Testing

### Prerequisites
- Running application
- Test database populated
- API authentication configured

### Test Scenarios

#### Scenario 1: Create Invoice and Verify PDF

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/invoices \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "customer_id": "customer-uuid",
    "invoice_items": [
      {
        "description": "Web Development Services",
        "quantity": 10,
        "unit_price": 100.00
      }
    ]
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "id": "invoice-uuid",
    "invoice_number": "INV-2024-001",
    "total_amount": 1000.00,
    "status": "draft"
  }
}
```

**Verification Steps:**
1. Check API response (should be immediate)
2. Wait 2-3 seconds for PDF generation
3. Check logs for "Invoice PDF generated successfully"
4. Query documents API: `GET /api/v1/documents?related_entity=invoice:invoice-uuid`
5. Download PDF and verify content

#### Scenario 2: Generate Lease Agreement

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/rental/leases/{leaseID}/documents/agreement \
  -H "Authorization: Bearer <token>"
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "document_id": "doc-uuid",
    "pdf_path": "/documents/leases/lease-LSE-2024-001.pdf",
    "generated_at": "2024-01-15T10:30:00Z"
  }
}
```

**Verification Steps:**
1. Verify PDF path is returned
2. Download PDF via: `GET /api/v1/documents/{document_id}/download`
3. Verify PDF contains lease details

#### Scenario 3: Generate Owner Statement

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/owners/{ownerID}/statements \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "statement_type": "monthly",
    "period": {
      "start_date": "2024-01-01",
      "end_date": "2024-01-31"
    }
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "id": "statement-uuid",
    "statement_number": "STMT-2024-001",
    "amount_due": 4000.00,
    "status": "issued"
  }
}
```

**Verification Steps:**
1. Check API response (immediate)
2. Wait 2-3 seconds for async PDF generation
3. Check logs for "Statement PDF generated successfully"
4. Verify PDF was created

---

## Part 7: Performance Testing

### Load Test Scenarios

#### Test 1: Concurrent Invoice Creation
```bash
# Using Apache Bench
ab -n 100 -c 10 -H "Authorization: Bearer <token>" \
   -p invoice_payload.json \
   -T application/json \
   http://localhost:8080/api/v1/invoices
```

**Expected:**
- All requests complete successfully
- API response time < 500ms (PDF generation is async)
- PDF generation completes within 5 seconds
- No memory leaks

#### Test 2: Bulk Statement Generation
```bash
# Generate 50 statements concurrently
for i in {1..50}; do
  curl -X POST http://localhost:8080/api/v1/owners/owner-$i/statements \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer <token>" \
    -d '{ "statement_type": "monthly", "period": {...} }' &
done
wait
```

**Expected:**
- All statements created successfully
- API responses < 500ms
- All PDFs generated within 10 seconds
- CPU/Memory usage remains stable

---

## Part 8: Error Scenario Testing

### Test Cases

#### 1. Documents Module Unavailable
**Setup:** Stop Documents Module service  
**Expected:** Invoices/statements still created, PDF generation skipped gracefully  
**Verification:** Check logs for "Documents Module unavailable" warnings

#### 2. Invalid Template Data
**Setup:** Create entity with missing required fields  
**Expected:** Entity creation may fail validation, OR PDF generation logs error  
**Verification:** Entity creation completes, error logged for PDF

#### 3. File Storage Failure
**Setup:** Simulate file storage failure  
**Expected:** PDF generation logs error, entity creation succeeds  
**Verification:** Check error logs, entity exists without PDF

---

## Part 9: Test Execution Plan

### Phase 1: Unit Tests (Day 1-2)
- [ ] Create mock objects for Documents Module
- [ ] Write unit tests for Financial Module (5 tests)
- [ ] Write unit tests for Rental Module (5 tests)
- [ ] Write unit tests for Owner Module (5 tests)
- [ ] Achieve 80%+ code coverage for new methods
- [ ] Run: `go test ./internal/modules/.../services/...`

### Phase 2: Integration Tests (Day 3-4)
- [ ] Setup test database
- [ ] Create integration test suite
- [ ] Write end-to-end tests (3 scenarios)
- [ ] Test with real Documents Module
- [ ] Run: `go test -tags=integration ./internal/...`

### Phase 3: Manual Testing (Day 5)
- [ ] Test via REST API
- [ ] Verify PDF content
- [ ] Test async behavior
- [ ] Test error scenarios

### Phase 4: Performance Testing (Day 6)
- [ ] Load test invoice creation
- [ ] Load test statement generation
- [ ] Monitor resource usage
- [ ] Document results

### Phase 5: Documentation (Day 7)
- [ ] Update test documentation
- [ ] Create troubleshooting guide
- [ ] Document known issues
- [ ] Create testing checklist

---

## Part 10: Success Criteria

### Unit Tests
- ✅ All unit tests pass
- ✅ Code coverage > 80% for new methods
- ✅ Mock objects work correctly
- ✅ Template data building tested

### Integration Tests
- ✅ End-to-end tests pass
- ✅ PDFs are generated correctly
- ✅ Async behavior works
- ✅ Error handling works

### Manual Tests
- ✅ API endpoints respond correctly
- ✅ PDFs contain correct data
- ✅ Async generation completes
- ✅ Error scenarios handled

### Performance Tests
- ✅ API response time < 500ms
- ✅ PDF generation < 5 seconds
- ✅ Concurrent requests handled
- ✅ No memory leaks

---

## Part 11: Tools & Commands

### Running Tests

```bash
# Run all unit tests
go test ./internal/modules/financial/application/services/...
go test ./internal/modules/rental/application/services/...
go test ./internal/modules/owner/application/services/...

# Run with coverage
go test -cover ./internal/modules/.../services/...

# Run integration tests
go test -tags=integration ./internal/...

# Run specific test
go test -run TestInvoiceService_CreateInvoice_CallsPDFGeneration

# Verbose output
go test -v ./internal/modules/.../services/...

# Generate coverage report
go test -coverprofile=coverage.out ./internal/modules/.../services/...
go tool cover -html=coverage.out -o coverage.html
```

### Debugging Tests

```bash
# Run with race detector
go test -race ./internal/modules/.../services/...

# Run with memory profiling
go test -memprofile=mem.prof ./internal/modules/.../services/...

# Run with CPU profiling
go test -cpuprofile=cpu.prof ./internal/modules/.../services/...
```

---

## Part 12: Known Issues & Workarounds

### Issue 1: Async Testing
**Problem:** Hard to test async goroutines in unit tests  
**Workaround:** Use channels or sync.WaitGroup for testing, or test integration layer

### Issue 2: PDF Content Verification
**Problem:** Difficult to parse and verify PDF content in tests  
**Workaround:** Test template data building separately, verify PDF exists

### Issue 3: Mock Complexity
**Problem:** Complex mock setup for multiple dependencies  
**Workaround:** Use test helpers and builder patterns

---

## Next Steps

After completing Step 15:
1. ✅ All tests passing
2. ✅ Documentation updated
3. ✅ Known issues documented
4. → Move to Step 16: Cleanup & Migration

---

## Summary

Step 15 provides a comprehensive testing strategy covering:
- Unit tests for all three module integrations
- Integration tests for end-to-end scenarios
- Manual testing procedures
- Performance testing approach
- Error scenario testing

The testing ensures that the Documents Module integration is robust, performant, and production-ready.

---

*Last Updated: 2024*
