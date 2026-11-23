# Documents Module Implementation Progress

## ✅ Completed (Steps 1-3)

### 1. Domain Layer (Complete)
**Location**: `internal/modules/documents/domain/`

**Created Files**:
- `types.go` - Document types, statuses, and enums
- `document.go` - Document aggregate root with business logic
- `template.go` - Template entity with versioning
- `template_version.go` - Template version entity
- `brand_settings.go` - Branding configuration value object
- `template_variable.go` - Template variable definitions
- `events.go` - Domain events for all entities
- `repositories.go` - Repository interfaces

**Key Features**:
- ✅ Multi-tenant support built into all entities
- ✅ Domain events for audit trail
- ✅ Business rule validation in domain layer
- ✅ Support for 11 document types (invoice, lease, contract, etc.)
- ✅ Template versioning system
- ✅ Comprehensive branding settings

### 2. Database Schema (Complete)
**Location**: `internal/infrastructure/database/migrations/20251111000001_create_documents_management.sql`

**Created Tables**:
- `documents_management.documents` - Generated documents
- `documents_management.templates` - Document templates
- `documents_management.template_versions` - Version history
- `documents_management.brand_settings` - Per-tenant branding
- `documents_management.template_variables` - Variable definitions
- `documents_management.document_sequences` - Auto-numbering

**Key Features**:
- ✅ Multi-tenant isolation via `tenant_id`
- ✅ System templates (tenant_id = NULL)
- ✅ Foreign key relationships
- ✅ Comprehensive indexes for performance
- ✅ Auto-update triggers for `updated_at`
- ✅ Unique constraints for data integrity

### 3. Analysis (Complete)
**Existing Implementations Identified**:
- `internal/modules/invoice/application/services/template_renderer.go` - Basic HTML rendering
- `internal/modules/rental/application/services/document_service.go` - Lease generation
- `internal/modules/rental/infrastructure/pdf/` - PDF generation
- `internal/modules/owner/infrastructure/repositories/document_repository.go` - Owner docs

---

## 🚧 Next Steps (Steps 4-16)

### 4. Repository Layer (In Progress)
**Location**: `internal/modules/documents/infrastructure/repositories/`

**Files to Create**:
```
document_repository.go          # Document CRUD with multi-tenant filtering
template_repository.go          # Template CRUD + system template access
template_version_repository.go  # Version management
brand_settings_repository.go    # Branding configuration
template_variable_repository.go # Variable definitions
```

**Implementation Notes**:
- Use GORM for database operations
- Implement strict tenant_id filtering in all queries
- System templates (tenant_id IS NULL) should be readable by all tenants
- Implement optimistic locking for concurrent updates
- Add sequence generation for document numbering

### 5. Template Engine (Handlebars)
**Location**: `internal/modules/documents/infrastructure/rendering/`

**Files to Create**:
```
handlebars_engine.go   # Core Handlebars rendering
helper_functions.go    # Custom helpers (formatDate, formatCurrency, etc.)
sanitizer.go          # HTML/template sanitization
validators.go         # Template syntax + security validation
```

**Dependencies Needed**:
```go
go get github.com/aymerick/raymond  // Handlebars for Go
go get github.com/microcosm-cc/bluemonday // HTML sanitization
```

**Custom Helpers to Implement**:
- `formatDate` - Date formatting (DD/MM/YYYY, etc.)
- `formatCurrency` - Currency formatting (XOF, EUR, USD)
- `formatNumber` - Number formatting with locale
- `t` - Translation/i18n helper
- `eq`, `gt`, `lt` - Comparison helpers
- `uppercase`, `lowercase` - String manipulation

### 6. PDF Generation Service
**Location**: `internal/modules/documents/infrastructure/rendering/pdf_converter.go`

**Options**:
1. **wkhtmltopdf** (recommended for this project)
   ```bash
   # Install on macOS
   brew install wkhtmltopdf
   
   # Go wrapper
   go get github.com/SebastiaanKlippert/go-wkhtmltopdf
   ```

2. **Chromium/Puppeteer** (alternative, more features but heavier)
   ```bash
   go get github.com/chromedp/chromedp
   ```

**Implementation**:
- Accept rendered HTML input
- Apply branding CSS
- Generate PDF with proper margins, headers, footers
- Return PDF bytes or S3 path
- Error handling for rendering failures

### 7. Application Services
**Location**: `internal/modules/documents/application/services/`

**Files to Create**:
```
document_generation_service.go   # Orchestrates document generation
template_service.go              # Template CRUD operations
template_validation_service.go   # Security + syntax validation
template_rendering_service.go    # Renders templates with data
brand_management_service.go      # Branding configuration
document_history_service.go      # Audit trail queries
```

**Key Service Methods**:

**DocumentGenerationService**:
```go
GenerateDocument(ctx, command) (*Document, error)
GenerateDocumentAsync(ctx, command) (jobID, error)
RegenerateDocument(ctx, documentID) error
```

**TemplateService**:
```go
CreateTemplate(ctx, command) (*Template, error)
UpdateTemplate(ctx, command) error
CloneTemplate(ctx, templateID) (*Template, error)
PublishVersion(ctx, templateID) error
GetDefaultTemplate(ctx, tenantID, docType) (*Template, error)
```

**TemplateRenderingService**:
```go
RenderTemplate(ctx, templateID, data, language) (html string, error)
PreviewTemplate(ctx, templateID, sampleData) (html string, error)
ValidateTemplateData(ctx, templateID, data) error
```

### 8. Commands and Queries (CQRS)
**Location**: `internal/modules/documents/application/`

**Commands** (`commands/`):
```go
CreateTemplateCommand
UpdateTemplateCommand
DeleteTemplateCommand
PublishTemplateCommand
GenerateDocumentCommand
SendDocumentCommand
ArchiveDocumentCommand
UpdateBrandingCommand
```

**Queries** (`queries/`):
```go
GetTemplateQuery
ListTemplatesQuery
GetDocumentQuery
ListDocumentsQuery
GetBrandSettingsQuery
GetTemplateHistoryQuery
SearchDocumentsQuery
```

### 9. HTTP API Handlers
**Location**: `internal/modules/documents/presentation/http/`

**Files to Create**:
```
template_handler.go  # Template CRUD endpoints
document_handler.go  # Document generation + management
brand_handler.go     # Branding configuration
preview_handler.go   # Template preview
router.go           # Route registration
```

**API Endpoints**:
```
# Templates
GET    /api/v1/documents/templates
POST   /api/v1/documents/templates
GET    /api/v1/documents/templates/:id
PUT    /api/v1/documents/templates/:id
DELETE /api/v1/documents/templates/:id
POST   /api/v1/documents/templates/:id/clone
POST   /api/v1/documents/templates/:id/publish
GET    /api/v1/documents/templates/:id/preview

# Documents
GET    /api/v1/documents
POST   /api/v1/documents/generate
GET    /api/v1/documents/:id
DELETE /api/v1/documents/:id
GET    /api/v1/documents/:id/download
POST   /api/v1/documents/:id/send
POST   /api/v1/documents/:id/archive

# Branding (actual routes under /api/v1/documents/)
GET    /api/v1/documents/brand-settings           # Get brand settings
PUT    /api/v1/documents/brand-settings           # Update (accepts logo_base64 for inline logo upload)
POST   /api/v1/documents/brand-settings/reset     # Reset to defaults
```

### 10. Default System Templates
**Location**: `internal/modules/documents/infrastructure/templates/`

**Templates to Create** (as embedded `.hbs` files):
```
invoice_default.hbs
invoice_modern.hbs
lease_standard.hbs
lease_furnished.hbs
contract_service.hbs
receipt_payment.hbs
letter_notice.hbs
statement_account.hbs
report_monthly.hbs
work_order.hbs
inspection_report.hbs
```

**Template Structure**:
- Use Handlebars syntax
- Include sample CSS
- Define required variables
- Support en/fr languages
- Professional, clean design

### 11. Multi-Tenant Security
**Security Measures to Implement**:

1. **Repository Layer**:
   - Add `WHERE tenant_id = ?` to ALL queries
   - Validate tenant_id in context matches resource
   - System templates accessible to all (tenant_id IS NULL)

2. **Template Validation**:
   - Blacklist dangerous HTML tags (`<script>`, `<iframe>`)
   - Blacklist dangerous Handlebars helpers
   - Limit template size (500KB max)
   - Limit nesting depth (10 levels max)
   - Validate Handlebars syntax

3. **Access Control**:
   - Check user permissions before operations
   - Validate user belongs to tenant
   - Audit all template changes
   - Log all document generations

4. **Data Injection Prevention**:
   - Sanitize HTML output
   - Escape user input in templates
   - Validate data types against variable definitions

### 12. Invoice Module Integration
**Location**: `internal/modules/invoice/` and `internal/modules/financial/`

**Steps**:
1. Add `DocumentsService` dependency to invoice service
2. Replace `template_renderer.go` calls with:
   ```go
   doc, err := documentsService.GenerateDocument(ctx, GenerateDocumentCommand{
       TenantID:     invoice.TenantID,
       DocumentType: documents.TypeInvoice,
       Data:         invoiceData,
       RelatedEntity: fmt.Sprintf("invoice:%s", invoice.ID),
   })
   ```
3. Update invoice domain to store document_id reference
4. Remove old template_renderer.go

### 13. Rental Module Integration
**Location**: `internal/modules/rental/`

**Steps**:
1. Add `DocumentsService` dependency to rental service
2. Replace `document_service.go` calls with Documents module
3. Replace PDF generator calls
4. Update lease domain to store document_id reference
5. Remove old `infrastructure/pdf/` package

### 14. Clean Up Deprecated Code
**Files to Remove**:
```
internal/modules/invoice/application/services/template_renderer.go
internal/modules/rental/application/services/document_service.go
internal/modules/rental/infrastructure/pdf/
internal/modules/owner/infrastructure/repositories/document_repository.go (if not needed)
```

### 15. Testing
**Test Files to Create**:
```
domain/document_test.go
domain/template_test.go
infrastructure/repositories/document_repository_test.go
infrastructure/rendering/handlebars_engine_test.go
infrastructure/rendering/pdf_converter_test.go
application/services/document_generation_service_test.go
presentation/http/document_handler_test.go
```

**Test Coverage Goals**:
- Domain logic: 95%+
- Services: 85%+
- Repositories: 80%+
- Handlers: 80%+

### 16. Module Registration
**Location**: `cmd/api/main.go`

**Steps**:
1. Add documents module initialization
2. Register HTTP routes
3. Set up event handlers
4. Configure dependencies

**Example**:
```go
// Initialize documents module
documentsRepo := repositories.NewDocumentRepository(db)
templatesRepo := repositories.NewTemplateRepository(db)
brandSettingsRepo := repositories.NewBrandSettingsRepository(db)

renderingService := rendering.NewHandlebarsEngine()
pdfService := rendering.NewPDFConverter()

documentService := services.NewDocumentGenerationService(
    documentsRepo,
    templatesRepo,
    brandSettingsRepo,
    renderingService,
    pdfService,
    fileStorage,
    logger,
)

// Register routes
documentsRouter := http.NewDocumentsRouter(documentService, templateService, brandService)
api.Mount("/documents", documentsRouter)
```

---

## 📋 Implementation Order Recommendation

1. **Repository Layer** (4-6 hours)
2. **Template Engine** (6-8 hours)
3. **PDF Generation** (3-4 hours)
4. **Application Services** (8-10 hours)
5. **Default Templates** (4-6 hours)
6. **HTTP Handlers** (6-8 hours)
7. **Module Integration** (4-6 hours)
8. **Testing** (8-12 hours)
9. **Clean Up** (2-3 hours)
10. **Module Registration** (2-3 hours)

**Total Estimated Time**: 47-66 hours

---

## 🔧 Dependencies to Add to go.mod

```bash
go get github.com/aymerick/raymond              # Handlebars
go get github.com/microcosm-cc/bluemonday       # HTML sanitization
go get github.com/SebastiaanKlippert/go-wkhtmltopdf  # PDF generation
```

---

## 📝 Notes

- All code should follow the existing MAAGI architecture patterns
- Use DDD principles (domain-driven design)
- Implement CQRS where appropriate
- Add comprehensive error handling
- Log all operations for audit trail
- Follow Go best practices and idioms
- Write tests as you go, not after

---

## 🎯 Success Criteria

- ✅ All 16 steps completed
- ✅ Database migration runs successfully
- ✅ All tests pass with >85% coverage
- ✅ Invoice and Rental modules integrated
- ✅ Default templates render correctly
- ✅ PDF generation works for all document types
- ✅ Multi-tenant security validated
- ✅ API endpoints documented
- ✅ Old code removed/archived
- ✅ Module registered in main.go

---

**Last Updated**: 2025-11-11
**Status**: Steps 1-3 Complete, Ready for Step 4
