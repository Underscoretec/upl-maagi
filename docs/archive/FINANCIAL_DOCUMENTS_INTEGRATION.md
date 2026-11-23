# Financial Module Integration with Documents Module - Implementation Plan

**Date**: 2025-11-11
**Status**: ✅ PHASE 1 COMPLETED
**Architecture Reference**: `/docs/proposals/agency-portal/documents/documents-module-proposal.md`

---

## 📋 Executive Summary

This document outlines the integration between the **Financial Module** and the **Documents Module** for automated invoice PDF generation. 

**Key Architecture Principle**: 
> The Financial Module calls the Documents Module **directly via service-to-service integration** to generate invoice PDFs. There is NO invoice module dependency - the invoice module was legacy code for PDF generation only, which is now replaced by the centralized Documents Module.

**✅ PHASE 1 COMPLETE**: Financial Module now successfully integrated with Documents Module!

---

## ✅ What Was Implemented (Phase 1)

### 1. Documents Module Bootstrap (`cmd/api/bootstrap/modules/documents.go`)
- ✅ Created `DocumentsModule` struct with repositories and services
- ✅ Initialization of 5 repositories (document, template, version, brand settings, variable)
- ✅ Rendering service setup (Handlebars + PDF converter)
- ✅ Three core services: DocumentGenerationService, TemplateService, BrandManagementService
- ✅ `GetDocumentGenerationService()` method for cross-module access
- ✅ Registered in service registry for dependency injection

### 2. Main Application Integration (`cmd/api/main.go`)
- ✅ Documents Module instantiation: `documentsModule := modules.NewDocumentsModule()`
- ✅ Registered with priority 6 (after Files, before Property)
- ✅ Module metadata: "Document Generation & Templates", Version 1.0.0

### 3. Financial Module Integration (`internal/modules/financial/application/services/invoice_service.go`)
- ✅ Added `documentService *documentsServices.DocumentGenerationService` field to InvoiceService
- ✅ Updated `NewInvoiceService()` constructor to accept documentService parameter
- ✅ Created `generateInvoicePDF()` method that:
  - Calls `documentService.GenerateDocument()` with invoice data
  - Maps invoice fields to template variables
  - Handles errors gracefully (logs but doesn't fail invoice creation)
  - Runs asynchronously in goroutine to avoid blocking
- ✅ Created `buildInvoiceTemplateData()` method that transforms invoice entity to template context
- ✅ Created `updateInvoiceWithPDFInfo()` method that stores PDF path in invoice metadata JSON
- ✅ Integrated PDF generation into `CreateInvoice()` workflow

### 4. Audited Invoice Service (`internal/modules/financial/application/services/invoice_service_audited.go`)
- ✅ Updated `NewAuditedInvoiceService()` to accept and pass documentService
- ✅ Ensures audited wrapper also generates PDFs via Documents Module

### 5. Financial Module Bootstrap (`cmd/api/bootstrap/modules/financial.go`)
- ✅ Retrieves Documents Module: `app.ModuleRegistry.GetModule("Documents")`
- ✅ Gets DocumentGenerationService: `documentsModule.GetDocumentGenerationService()`
- ✅ Passes to base invoice service in `Startup()`
- ✅ Passes to audited invoice service in `RegisterRoutes()`

---

## 🏗️ Architecture Overview

### Current Flow (To Be Deprecated)

```
Financial Module → NATS Event → Invoice Module → ChromedpPDFGenerator → PDF
                    (invoice.created)    ↓
                                   InvoiceHTMLTemplate
```

### New Flow (Target Architecture per Proposal)

```
Financial Module → DocumentGenerationService → HandlebarsEngine → PDFConverter → PDF
     ↓                      ↓                        ↓
  Creates Invoice    Fetches Template         Renders HTML
     ↓                      ↓                        ↓
  Publishes Event    Uses Branding Settings   Generates PDF
     ↓                      ↓                        ↓
  Stores Metadata    Multi-tenant Isolation    Stores in S3/MinIO
```

**From the proposal (Section 6.1)**:
```go
// Financial module calls Documents module to generate invoice PDF
func (s *BaseInvoiceService) CreateInvoice(ctx, cmd) (*domain.Invoice, error) {
    // 1. Create invoice (existing logic)
    invoice := domain.NewInvoice(cmd)
    s.invoiceRepo.Save(ctx, invoice)

    // 2. Generate PDF via Documents module
    doc, err := s.documentService.GenerateDocument(ctx, services.GenerateDocumentCommand{
        TenantID:     invoice.TenantID,
        DocumentType: documents.TypeInvoice,
        Data: map[string]interface{}{
            "invoice_id": invoice.ID.String(),
        },
        Metadata: documents.Metadata{
            GeneratedBy:   auth.GetUserIDFromContext(ctx),
            RelatedEntity: fmt.Sprintf("invoice:%s", invoice.ID),
            Language:      cmd.Language,
        },
    })

    if err != nil {
        s.logger.Error("Failed to generate invoice PDF", "error", err)
    } else {
        invoice.SetPDFPath(doc.PDFPath)
        s.invoiceRepo.Update(ctx, invoice)
    }

    return invoice, nil
}
```

---

## 📦 Module Responsibilities

### Financial Module
- ✅ Creates and manages invoice domain entities
- ✅ Handles recurring invoice schedules
- ✅ Manages invoice business logic (amounts, taxes, due dates)
- ✅ Publishes `invoice.created` domain events
- ✅ **NEW**: Calls Documents Module for PDF generation
- ✅ **NEW**: Stores PDF path reference in invoice entity

### Documents Module
- ✅ Manages document templates (Handlebars)
- ✅ Handles template versioning
- ✅ Renders HTML from templates + data
- ✅ Converts HTML to PDF (wkhtmltopdf/Chrome)
- ✅ Manages branding settings per tenant
- ✅ Stores generated PDFs in S3/MinIO
- ✅ Provides multi-tenant template isolation

### Invoice Module (LEGACY - TO BE REMOVED)
- ❌ InvoicePDFEventHandler → **DELETE**
- ❌ ChromedpInvoiceGeneratorService → **DELETE**
- ❌ InvoiceHTMLTemplate domain → **DELETE**
- ❌ TemplateRenderer → **DELETE**
- ❌ ChromedpPDFGenerator → **DELETE**

---

## 🎯 Implementation Steps

### Phase 1: Financial Module Integration (Current Focus)

#### Step 1.1: Add DocumentGenerationService Dependency
**File**: `internal/modules/financial/application/services/base_invoice_service.go`

```go
type BaseInvoiceService struct {
    invoiceRepo         domain.InvoiceRepository
    documentService     *documentsServices.DocumentGenerationService  // NEW
    eventPublisher      domain.EventPublisher
    logger              sharedDomain.Logger
    // ... other existing dependencies
}

func NewBaseInvoiceService(
    invoiceRepo domain.InvoiceRepository,
    documentService *documentsServices.DocumentGenerationService,  // NEW
    eventPublisher domain.EventPublisher,
    logger sharedDomain.Logger,
) *BaseInvoiceService {
    return &BaseInvoiceService{
        invoiceRepo:     invoiceRepo,
        documentService: documentService,
        eventPublisher:  eventPublisher,
        logger:          logger,
    }
}
```

#### Step 1.2: Update Invoice Creation to Generate PDF
**File**: `internal/modules/financial/application/services/base_invoice_service.go`

Add method to generate PDF after invoice creation:

```go
func (s *BaseInvoiceService) generateInvoicePDF(
    ctx context.Context,
    invoice *domain.Invoice,
) error {
    // Build data context for template rendering
    data := s.buildInvoiceTemplateData(invoice)

    // Call Documents Module to generate PDF
    doc, err := s.documentService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
        TenantID:     invoice.TenantID,
        DocumentType: documentsDomain.TypeInvoice,
        TemplateID:   nil, // Use default invoice template
        Title:        fmt.Sprintf("Invoice %s", invoice.InvoiceNumber),
        Description:  fmt.Sprintf("Invoice for %s", invoice.Description),
        Language:     "fr", // TODO: Get from tenant settings
        Data:         data,
        RelatedEntity: fmt.Sprintf("invoice:%s", invoice.ID.String()),
        GeneratedBy:  invoice.CreatedBy,
    })

    if err != nil {
        s.logger.Error("Failed to generate invoice PDF",
            sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
            sharedDomain.Field{Key: "error", Value: err.Error()})
        return err
    }

    // Update invoice with PDF path
    invoice.PDFPath = &doc.PDFPath
    invoice.PDFGeneratedAt = &doc.GeneratedAt

    return s.invoiceRepo.Update(ctx, invoice)
}

func (s *BaseInvoiceService) buildInvoiceTemplateData(
    invoice *domain.Invoice,
) map[string]interface{} {
    return map[string]interface{}{
        "data": map[string]interface{}{
            "invoiceNumber": invoice.InvoiceNumber,
            "invoiceDate":   invoice.IssueDate.Format("2006-01-02"),
            "dueDate":       invoice.DueDate.Format("2006-01-02"),
            "currency":      invoice.Currency,
            "subtotal":      invoice.SubtotalAmount.Amount,
            "taxAmount":     invoice.TaxAmount.Amount,
            "total":         invoice.TotalAmount.Amount,
            "customer": map[string]interface{}{
                "name":    invoice.CustomerName,
                "email":   invoice.CustomerEmail,
                "address": invoice.CustomerAddress,
            },
            "items": s.buildLineItems(invoice.LineItems),
        },
        "metadata": map[string]interface{}{
            "generatedAt": time.Now().Format(time.RFC3339),
            "language":    "fr",
            "source":      "financial_module",
        },
    }
}
```

#### Step 1.3: Integrate PDF Generation in Create/Update Flows

Update existing invoice service methods:

```go
func (s *BaseInvoiceService) CreateInvoice(
    ctx context.Context,
    cmd CreateInvoiceCommand,
) (*domain.Invoice, error) {
    // 1. Create invoice (existing logic)
    invoice := domain.NewInvoice(cmd)
    if err := s.invoiceRepo.Save(ctx, invoice); err != nil {
        return nil, err
    }

    // 2. Publish domain event (existing)
    invoice.AddEvent(domain.NewInvoiceCreatedEvent(invoice))
    s.eventPublisher.Publish(ctx, invoice.Events())

    // 3. Generate PDF via Documents Module (NEW)
    if err := s.generateInvoicePDF(ctx, invoice); err != nil {
        // Log error but don't fail invoice creation
        s.logger.Warn("Invoice created but PDF generation failed",
            sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
            sharedDomain.Field{Key: "error", Value: err.Error()})
    }

    return invoice, nil
}
```

#### Step 1.4: Update Bootstrap/DI Configuration
**File**: `cmd/api/bootstrap/modules/financial.go`

```go
func (m *FinancialModule) Startup(ctx context.Context, app *bootstrap.Application) error {
    // ... existing repository initialization

    // Initialize Documents Module service
    documentsModule := app.GetModule("documents").(*DocumentsModule)
    documentGenerationService := documentsModule.GetDocumentGenerationService()

    // Initialize invoice service with Documents Module dependency
    m.baseInvoiceService = services.NewBaseInvoiceService(
        m.invoiceRepo,
        documentGenerationService,  // NEW
        app.EventPublisher,
        app.Logger,
    )

    // ... rest of initialization
}
```

---

### Phase 2: Event-Based PDF Generation (Optional Async)

For asynchronous PDF generation (non-blocking invoice creation):

#### Step 2.1: Create Document Generation Event Handler
**File**: `internal/modules/financial/infrastructure/handlers/invoice_document_handler.go`

```go
package handlers

import (
    "context"
    documentsServices "maggi/internal/modules/documents/application/services"
    financialEvents "maggi/internal/modules/financial/domain/events"
    sharedDomain "maggi/internal/shared/domain"
)

type InvoiceDocumentHandler struct {
    documentService *documentsServices.DocumentGenerationService
    invoiceRepo     domain.InvoiceRepository
    logger          sharedDomain.Logger
}

func NewInvoiceDocumentHandler(
    documentService *documentsServices.DocumentGenerationService,
    invoiceRepo domain.InvoiceRepository,
    logger sharedDomain.Logger,
) *InvoiceDocumentHandler {
    return &InvoiceDocumentHandler{
        documentService: documentService,
        invoiceRepo:     invoiceRepo,
        logger:          logger,
    }
}

func (h *InvoiceDocumentHandler) HandleInvoiceCreated(
    ctx context.Context,
    event *financialEvents.InvoiceCreatedEvent,
) error {
    h.logger.Info("Generating PDF for invoice via Documents Module",
        sharedDomain.Field{Key: "invoice_id", Value: event.InvoiceID.String()})

    // Fetch full invoice
    invoice, err := h.invoiceRepo.GetByID(ctx, event.InvoiceID, event.TenantID)
    if err != nil {
        return err
    }

    // Build template data
    data := buildInvoiceTemplateData(invoice)

    // Generate document
    doc, err := h.documentService.GenerateDocument(ctx, documentsServices.GenerateDocumentRequest{
        TenantID:     event.TenantID,
        DocumentType: documentsDomain.TypeInvoice,
        Data:         data,
        // ... other params
    })

    if err != nil {
        h.logger.Error("Failed to generate invoice PDF",
            sharedDomain.Field{Key: "invoice_id", Value: event.InvoiceID.String()},
            sharedDomain.Field{Key: "error", Value: err.Error()})
        return err
    }

    // Update invoice with PDF path
    invoice.PDFPath = &doc.PDFPath
    return h.invoiceRepo.Update(ctx, invoice)
}
```

#### Step 2.2: Subscribe to Invoice Events
**File**: `cmd/api/bootstrap/modules/financial.go`

```go
// Subscribe to invoice.created events for PDF generation
natsSubscriber.Subscribe(
    "financial.invoice.created",
    m.invoiceDocumentHandler.HandleInvoiceCreated,
)
```

---

### Phase 3: Remove Legacy Invoice Module Code

Once Financial → Documents integration is verified:

#### Step 3.1: Delete Invoice Module Files
```bash
# Delete entire invoice module PDF generation infrastructure
rm -rf internal/modules/invoice/application/services/chromedp_invoice_generator_service.go
rm -rf internal/modules/invoice/application/services/html_template_service.go
rm -rf internal/modules/invoice/application/services/template_renderer.go
rm -rf internal/modules/invoice/infrastructure/chromedp_pdf_generator.go
rm -rf internal/modules/invoice/infrastructure/postgres_html_template_repository.go
rm -rf internal/modules/invoice/infrastructure/handlers/pdf_event_handler.go
rm -rf internal/modules/invoice/presentation/handlers/html_template_handler.go
rm -rf internal/modules/invoice/interfaces/http/routes/html_template_routes.go
rm -rf internal/modules/invoice/domain/invoice_html_template.go
rm -rf internal/modules/invoice/templates/
```

#### Step 3.2: Database Migration
```sql
-- Archive old invoice HTML templates table
ALTER TABLE invoice_html_templates 
RENAME TO invoice_html_templates_archived_20251111;

COMMENT ON TABLE invoice_html_templates_archived_20251111 IS 
'Legacy invoice HTML templates. Replaced by documents_management.templates. 
Safe to delete after 2026-02-11 (90 days retention).';
```

#### Step 3.3: Remove Bootstrap Registration
**File**: `cmd/api/bootstrap/modules/invoice.go`

Remove:
- ChromedpPDFGenerator initialization
- TemplateRenderer initialization
- HTMLTemplateService initialization
- InvoicePDFEventHandler initialization
- PDF event subscriptions

---

## 🔄 Data Mapping

### Invoice Data → Document Template Variables

| Financial Module Field | Documents Template Variable | Format |
|------------------------|----------------------------|--------|
| `invoice.InvoiceNumber` | `{{data.invoiceNumber}}` | String |
| `invoice.IssueDate` | `{{data.invoiceDate}}` | YYYY-MM-DD |
| `invoice.DueDate` | `{{data.dueDate}}` | YYYY-MM-DD |
| `invoice.Currency` | `{{data.currency}}` | ISO 4217 |
| `invoice.SubtotalAmount` | `{{data.subtotal}}` | Number |
| `invoice.TaxAmount` | `{{data.taxAmount}}` | Number |
| `invoice.TotalAmount` | `{{data.total}}` | Number |
| `invoice.CustomerName` | `{{data.customer.name}}` | String |
| `invoice.CustomerEmail` | `{{data.customer.email}}` | String |
| `invoice.LineItems[]` | `{{#each data.items}}` | Array |

---

## ✅ Success Criteria

- [ ] Financial Module can generate invoice PDFs via Documents Module
- [ ] Invoice PDFs use Handlebars templates from Documents Module
- [ ] Multi-tenant branding is applied correctly
- [ ] PDF storage works with S3/MinIO
- [ ] Legacy Invoice Module code is removed
- [ ] Database migration completed
- [ ] No breaking changes to API contracts
- [ ] Performance: PDF generation < 2 seconds (p95)
- [ ] All tests passing

---

## 🚀 Next Steps

1. ✅ **Step 12 (Current)**: Integrate Financial Module with Documents Module
   - Add DocumentGenerationService dependency
   - Update invoice creation flow
   - Test PDF generation
   - Verify multi-tenant isolation

2. **Step 13**: Integrate Rental Module with Documents Module
   - Lease agreement generation
   - Contract generation
   - Use same service-to-service pattern

3. **Step 14**: Integrate Property/Owner Modules
   - Statement generation
   - Report generation

4. **Step 15**: Comprehensive testing
5. **Step 16**: Remove legacy code and finalize migration

---

## 📝 References

- **Architecture Proposal**: `/docs/proposals/agency-portal/documents/documents-module-proposal.md`
- **Financial Module**: `internal/modules/financial/`
- **Documents Module**: `internal/modules/documents/`
- **Invoice Templates**: `internal/modules/documents/templates/defaults/invoice.hbs`

---

**Last Updated**: 2025-11-11
**Status**: ✅ Plan Approved - Ready for Implementation
