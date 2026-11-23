# Unified Documents Module Architecture

> **Module**: `internal/modules/documents/`
> **Status**: Production
> **Last Updated**: 2026-02-18
> **Replaces**: Separate `files` and `documents` modules

## Overview

The unified Documents module merges the previously separate Files and Documents modules into a single DDD module. It handles the full document lifecycle: template management, PDF generation via Handlebars + Chrome, file storage, branding, entity-driven data assembly, and event-driven integration.

### Key Capabilities

- **Template Management**: CRUD, versioning, rollback, cloning, system/tenant templates
- **PDF Generation**: Handlebars template rendering → Chrome PDF conversion → S3 storage
- **Simplified Setup API** (Proposal C): Single multipart upload creates/updates template, auto-publishes, optionally sets branding and default
- **Entity-Driven Generation**: Pass `entity_ref` (e.g., `invoice:<uuid>`) to auto-assemble template data from other modules
- **Brand Settings**: Per-tenant company branding (colors, logo, fonts, margins, watermark)
- **File Management**: Upload, download, pre-signed URLs, encryption, image processing
- **Event-Driven**: Publishes domain events via NATS JetStream outbox pattern

---

## Module Structure

```
internal/modules/documents/
├── domain/                          # Entities, value objects, repository interfaces
│   ├── document.go                  # Document entity
│   ├── template.go                  # Template entity
│   ├── template_version.go          # TemplateVersion entity
│   ├── brand_settings.go            # BrandSettings entity
│   ├── template_variable.go         # TemplateVariable entity
│   ├── events.go                    # Domain events
│   ├── repositories.go             # Repository interfaces
│   └── file_category_mapping.go    # DocumentType → FileCategory mapping
├── application/
│   ├── commands/                    # Write operations
│   │   ├── document_commands.go     # Generate, Regenerate, Send, Archive
│   │   ├── template_commands.go     # CRUD, Publish, Clone, Rollback, Setup
│   │   └── brand_settings_commands.go
│   ├── queries/                     # Read operations
│   │   ├── document_queries.go
│   │   ├── template_queries.go
│   │   └── brand_settings_queries.go
│   ├── services/
│   │   ├── document_generation_service.go  # Core PDF generation orchestrator
│   │   ├── template_service.go             # Template lifecycle
│   │   ├── brand_management_service.go     # Branding CRUD
│   │   ├── data_assembler.go               # AssemblerRegistry interface
│   │   └── assemblers/
│   │       └── invoice_assembler.go        # Invoice entity → template data
│   └── interfaces/
│       └── storage_service.go              # Storage abstraction
├── infrastructure/
│   ├── repositories/                # GORM implementations
│   ├── rendering/                   # Handlebars + Chrome PDF engine
│   ├── events/                      # NATS event handlers
│   └── adapters/                    # Cross-module adapters
├── interfaces/http/
│   ├── routes.go                    # All route definitions
│   ├── document_handler.go          # Document endpoints
│   ├── template_handler.go          # Template endpoints
│   ├── setup_handler.go             # POST /documents/setup (Proposal C)
│   └── brand_settings_handler.go    # Branding endpoints
├── files/                           # Merged files sub-module
│   ├── domain/                      # File entity, FileCategory, FileType
│   ├── application/
│   │   ├── interfaces/              # StorageService interface
│   │   └── services/                # FileService, SecureFileService
│   ├── infrastructure/
│   │   ├── storage/                 # S3, Local, MinIO, ImageProcessor
│   │   ├── repositories/            # FileRepository (GORM)
│   │   └── cdn/                     # CDN manager
│   └── presentation/
│       ├── handlers/                # FileHandler, SecureFileServingHandler
│       └── routes/                  # File route registration
└── integration/
    └── scheduler_action_handler.go  # Scheduled document tasks
```

---

## API Reference

All endpoints require authentication via JWT (`Authorization: Bearer <token>`).
Base path: `/api/v1`

Standard response wrapper:
```json
{
  "status": "success",
  "message": "Human-readable message",
  "data": { ... }
}
```

Error response:
```json
{
  "status": "error",
  "message": "Error description",
  "error": "detailed_error_code"
}
```

---

### Document Endpoints

#### POST /documents/generate

Generate a PDF document from a template.

**Request Body:**
```json
{
  "document_type": "invoice",
  "title": "Invoice #2026-001",
  "template_id": "uuid-optional",
  "description": "Monthly rent invoice",
  "language": "en",
  "data": {
    "company_name": "ACME Corp",
    "invoice_number": "INV-2026-001",
    "items": [
      { "description": "Rent - March 2026", "quantity": 1, "unit_price": 1500 }
    ],
    "subtotal": 1500,
    "tax_rate": 14.975,
    "total": 1724.63
  },
  "entity_ref": "invoice:550e8400-e29b-41d4-a716-446655440001",
  "related_entity": "lease:abc-123",
  "custom_branding": null
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `document_type` | string | Yes | One of: `invoice`, `lease`, `receipt`, `notice`, `report`, `contract`, `letter`, `statement`, `work_order`, `inspection`, `proposal_invoice` |
| `title` | string | Yes | Document title (e.g., "Invoice #2026-001") |
| `template_id` | string (UUID) | No | Specific template. If omitted, uses the default template for `document_type` |
| `description` | string | No | Optional description |
| `language` | string | Yes | `en` or `fr` |
| `data` | object | Yes | Key-value pairs matching Handlebars `{{variables}}` in the template |
| `entity_ref` | string | No | Format `type:uuid`. Triggers server-side data assembly (e.g., `invoice:<uuid>`) |
| `related_entity` | string | No | Cross-reference to another entity |
| `custom_branding` | object | No | Override tenant branding for this document only |

**Response** `201 Created`:
```json
{
  "status": "success",
  "message": "Document generated successfully",
  "data": {
    "document_id": "d3b07384-d9a0-4e9a-8b3e-1f2a3b4c5d6e",
    "document_number": "INV-2026-00001",
    "pdf_path": "/documents/tenant-uuid/invoice/INV-2026-00001.pdf",
    "html_preview": "<html>...</html>",
    "download_url": "https://storage.example.com/signed-url?...",
    "download_url_expires_at": "2026-02-18T23:00:00Z"
  }
}
```

**Entity-Driven Generation Flow:**
1. Parse `entity_ref` → extract type (`invoice`) and UUID
2. Look up assembler in `AssemblerRegistry`
3. Assembler fetches data from the source module (e.g., Financial → InvoiceService)
4. Assembled data merged with explicit `data` (explicit fields override assembled ones)
5. Render Handlebars template → HTML → Chrome PDF → S3 upload
6. Return download URL

---

#### GET /documents

List documents with filtering and pagination.

**Query Parameters:**

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `document_type` | string | - | Filter by type |
| `status` | string | - | `draft`, `generated`, `sent`, `archived` |
| `date_from` | string (ISO) | - | Created after this date |
| `date_to` | string (ISO) | - | Created before this date |
| `related_entity` | string | - | Filter by related entity |
| `search` | string | - | Search in title, number, description |
| `limit` | int | 20 | Page size (max 100) |
| `offset` | int | 0 | Pagination offset |
| `sort_by` | string | `created_at` | Sort field |
| `sort_order` | string | `DESC` | `ASC` or `DESC` |

**Response** `200 OK`:
```json
{
  "status": "success",
  "data": {
    "documents": [
      {
        "id": "uuid",
        "tenant_id": "uuid",
        "document_number": "INV-2026-00001",
        "document_type": "invoice",
        "template_id": "uuid",
        "template_version": 2,
        "title": "Invoice #2026-001",
        "description": "",
        "language": "en",
        "pdf_path": "/documents/...",
        "file_size": 45230,
        "status": "generated",
        "generated_at": "2026-02-18T10:00:00Z",
        "sent_at": null,
        "archived_at": null,
        "related_entity": "lease:abc-123",
        "generated_by": "uuid",
        "created_at": "2026-02-18T10:00:00Z",
        "updated_at": "2026-02-18T10:00:00Z"
      }
    ],
    "total": 42,
    "page": 1,
    "limit": 20,
    "total_pages": 3,
    "has_next": true,
    "has_previous": false
  }
}
```

---

#### GET /documents/:id

Get a single document by ID.

**Response** `200 OK`:
```json
{
  "status": "success",
  "data": { "...Document object..." }
}
```

---

#### GET /documents/by-number/:number

Get a document by its document number (e.g., `INV-2026-00001`).

**Response** `200 OK`: Same as GET /documents/:id

---

#### GET /documents/:id/download

Redirect to a pre-signed download URL for the PDF.

**Response** `302 Found`: Redirects to S3 pre-signed URL

---

#### GET /documents/:id/presigned

Get a pre-signed URL without redirect.

**Query Parameters:**

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `expires` | int | 3600 | URL expiry in seconds |

**Response** `200 OK`:
```json
{
  "status": "success",
  "data": {
    "url": "https://storage.example.com/signed-url?..."
  }
}
```

---

#### POST /documents/:id/regenerate

Re-generate a document's PDF using the same template and data.

**Response** `200 OK`: Same as POST /documents/generate

---

#### POST /documents/:id/send

Send a document to a recipient via email.

**Request Body:**
```json
{
  "recipient": "tenant@example.com"
}
```

**Response** `200 OK`:
```json
{
  "status": "success",
  "message": "Document sent successfully"
}
```

---

#### POST /documents/:id/archive

Archive a document (sets status to `archived`).

**Response** `200 OK`:
```json
{
  "status": "success",
  "message": "Document archived successfully"
}
```

---

#### POST /documents/:id/pay

Initiate payment for a document (invoices).

**Request Body:**
```json
{
  "provider": "stripe",
  "payment_method": "card",
  "return_url": "https://app.maagi.com/payments/return",
  "amount": 172463,
  "currency": "CAD",
  "payer_email": "tenant@example.com",
  "payer_phone": "+1-514-555-0100"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `provider` | string | Yes | Payment provider (e.g., `stripe`) |
| `payment_method` | string | Yes | Method (e.g., `card`, `bank_transfer`) |
| `return_url` | string | No | Redirect URL after payment |
| `amount` | int64 | Yes | Amount in smallest currency unit (cents) |
| `currency` | string | No | ISO 4217 code. Default: `USD` |
| `payer_email` | string | Yes | Payer's email |
| `payer_phone` | string | No | Payer's phone |

**Response** `200 OK`:
```json
{
  "status": "success",
  "data": {
    "payment_url": "https://checkout.stripe.com/...",
    "payment_id": "pi_...",
    "status": "pending"
  }
}
```

---

### Template Endpoints

#### POST /documents/setup ⭐ (Proposal C - Simplified API)

Single multipart upload to create or update a template. Auto-publishes the version.

**Content-Type**: `multipart/form-data`

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `template` | file | Yes | `.hbs` Handlebars template file |
| `document_type` | string | Yes | e.g., `invoice`, `lease` |
| `name` | string | Yes | Template name |
| `description` | string | No | Template description |
| `category` | string | No | `rental`, `financial`, `legal`, `maintenance`, `general` |
| `supported_languages` | string | No | Comma-separated: `en,fr` |
| `branding` | string | No | JSON string with branding overrides |
| `set_default` | string | No | `true` to set as default for `document_type` |
| `css` | string | No | CSS content for the template |

**Example curl:**
```bash
curl -X POST http://localhost:8080/api/v1/documents/setup \
  -H "Authorization: Bearer <token>" \
  -F "template=@rental_invoice.hbs" \
  -F "document_type=invoice" \
  -F "name=Rental Invoice" \
  -F "category=rental" \
  -F "supported_languages=en,fr" \
  -F "set_default=true"
```

**Response** `201 Created`:
```json
{
  "status": "success",
  "message": "Template setup complete",
  "data": {
    "template_id": "uuid",
    "version_id": "uuid",
    "version_number": 1
  }
}
```

**Behavior:**
- If a template with the same `name` + `document_type` exists for the tenant → creates a new version
- If not → creates a new template with version 1
- Version is auto-published
- If `set_default=true` → unsets previous default for that `document_type`, sets this one
- If `branding` JSON provided → applies via `BrandManagementService`

---

#### GET /templates

List templates with filtering and pagination.

**Query Parameters:**

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `document_type` | string | - | Filter by document type |
| `category` | string | - | Filter by category |
| `active_only` | bool | false | Only active templates |
| `default_only` | bool | false | Only default templates |
| `search` | string | - | Search in name, description |
| `limit` | int | 20 | Page size |
| `offset` | int | 0 | Pagination offset |
| `sort_by` | string | `name` | Sort field |
| `sort_order` | string | `ASC` | `ASC` or `DESC` |

**Response** `200 OK`:
```json
{
  "status": "success",
  "data": {
    "templates": [
      {
        "id": "uuid",
        "tenant_id": "uuid",
        "document_type": "invoice",
        "name": "Rental Invoice",
        "description": "Standard rental invoice template",
        "category": "rental",
        "is_system_template": false,
        "is_active": true,
        "is_default": true,
        "version_number": 2,
        "supported_languages": ["en", "fr"],
        "created_at": "2026-02-15T10:00:00Z",
        "updated_at": "2026-02-18T10:00:00Z",
        "created_by": "uuid"
      }
    ],
    "total": 15,
    "page": 1,
    "limit": 20,
    "total_pages": 1,
    "has_next": false,
    "has_previous": false
  }
}
```

---

#### GET /templates/:id

Get a single template with its field metadata.

**Response** `200 OK`:
```json
{
  "status": "success",
  "data": {
    "template": { "...Template object..." },
    "fields": [
      {
        "name": "company_name",
        "type": "string",
        "group": "data",
        "label": "Company Name"
      },
      {
        "name": "items",
        "type": "array",
        "group": "data",
        "label": "Line Items",
        "itemProps": ["description", "quantity", "unit_price"]
      }
    ]
  }
}
```

---

#### POST /templates

Create a new template (JSON body).

> **Deprecated**: Use `POST /documents/setup` instead.

**Request Body:**
```json
{
  "name": "Custom Invoice",
  "document_type": "invoice",
  "description": "Custom invoice layout",
  "category": "financial",
  "html_template": "<div>{{company_name}}</div>",
  "css_content": "body { font-family: Arial; }",
  "supported_languages": ["en", "fr"],
  "based_on_template_id": "uuid-optional"
}
```

**Response** `201 Created`:
```json
{
  "status": "success",
  "data": {
    "template_id": "uuid",
    "version_id": "uuid",
    "version_number": 1
  }
}
```

---

#### PUT /templates/:id

Update template metadata (name, description, category, active status).

> **Deprecated** for content updates: Use `POST /documents/setup` to upload a new version.

**Request Body:**
```json
{
  "name": "Updated Name",
  "description": "Updated description",
  "category": "legal",
  "is_active": false
}
```

All fields are optional. Only provided fields are updated.

**Response** `200 OK`:
```json
{
  "status": "success",
  "message": "Template updated successfully"
}
```

---

#### DELETE /templates/:id

Soft-delete a template. Cannot delete system templates.

**Response** `200 OK`:
```json
{
  "status": "success",
  "message": "Template deleted successfully"
}
```

---

#### POST /templates/:id/versions

Create a new template version.

> **Deprecated**: Use `POST /documents/setup` (auto-creates version).

**Request Body:**
```json
{
  "html_template": "<div>{{updated_content}}</div>",
  "css_content": "body { font-family: Roboto; }",
  "change_notes": "Updated header layout"
}
```

**Response** `201 Created`:
```json
{
  "status": "success",
  "data": {
    "version_id": "uuid",
    "version_number": 3
  }
}
```

---

#### GET /templates/:id/versions

List all versions of a template.

**Response** `200 OK`:
```json
{
  "status": "success",
  "data": {
    "versions": [
      {
        "id": "uuid",
        "template_id": "uuid",
        "version_number": 2,
        "html_template": "...",
        "css_content": "...",
        "status": "published",
        "published_at": "2026-02-18T10:00:00Z",
        "published_by": "uuid",
        "created_at": "2026-02-18T09:00:00Z",
        "created_by": "uuid"
      }
    ],
    "total": 2
  }
}
```

---

#### GET /templates/:id/versions/:versionId

Get a specific template version with field metadata.

**Response** `200 OK`:
```json
{
  "status": "success",
  "data": {
    "version": { "...TemplateVersion object..." },
    "fields": [ "...FieldMetadata array..." ]
  }
}
```

---

#### POST /templates/:id/versions/:versionId/publish

Publish a template version (makes it the active version).

> **Deprecated**: `POST /documents/setup` auto-publishes.

**Response** `200 OK`:
```json
{
  "status": "success",
  "message": "Version published successfully"
}
```

---

#### POST /templates/:id/set-default

Set a template as the default for its document type.

> **Deprecated**: Use `set_default=true` in `POST /documents/setup`.

**Response** `200 OK`:
```json
{
  "status": "success",
  "message": "Template set as default"
}
```

---

#### POST /templates/:id/clone

Clone a template (creates a copy with a new name).

**Request Body:**
```json
{
  "new_name": "Copy of Invoice Template"
}
```

`new_name` is optional. Defaults to `"{original_name} (Copy)"`.

**Response** `201 Created`:
```json
{
  "status": "success",
  "data": {
    "template_id": "uuid",
    "version_id": "uuid",
    "version_number": 1
  }
}
```

---

#### POST /templates/:id/rollback

Rollback to a previous template version. Creates a new version with the content of the target version.

**Request Body:**
```json
{
  "target_version_id": "uuid-optional"
}
```

If `target_version_id` is omitted, rolls back to the previous published version.

**Response** `200 OK`:
```json
{
  "status": "success",
  "data": {
    "version_id": "uuid-new",
    "version_number": 4
  }
}
```

---

#### POST /templates/:id/preview

Preview a template with sample data (returns rendered HTML, no PDF).

**Query Parameters:**

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `language` | string | `en` | Preview language |

**Request Body:**
```json
{
  "data": {
    "company_name": "Preview Corp",
    "items": [{ "description": "Sample", "quantity": 1, "unit_price": 100 }]
  }
}
```

**Response** `200 OK`:
```json
{
  "status": "success",
  "data": {
    "html": "<html>...rendered preview...</html>"
  }
}
```

---

#### GET /templates/default/:documentType

Get the default template for a document type. Falls back to system template if no tenant default exists.

**Response** `200 OK`: Same as GET /templates/:id

---

### Brand Settings Endpoints

#### GET /brand-settings

Get the current tenant's brand settings.

**Response** `200 OK`:
```json
{
  "status": "success",
  "data": {
    "tenant_id": "uuid",
    "company_name": "MAAGI Demo Company",
    "company_tagline": "Property Management Made Easy",
    "company_email": "info@maagi-demo.com",
    "company_phone": "+1-514-555-0100",
    "company_website": "https://maagi-demo.com",
    "company_address": "123 Main St, Montreal, QC",
    "tax_id": "QST-123456789",
    "logo_url": "https://storage.example.com/logos/maagi.png",
    "logo_width": 200,
    "logo_height": 60,
    "primary_color": "#1A73E8",
    "secondary_color": "#F5F5F5",
    "accent_color": "#FF6B35",
    "text_color": "#212121",
    "background_color": "#FFFFFF",
    "primary_font": "Roboto",
    "secondary_font": "Open Sans",
    "font_size": 12,
    "page_size": "A4",
    "page_orientation": "portrait",
    "margin_top": 20,
    "margin_bottom": 20,
    "margin_left": 15,
    "margin_right": 15,
    "watermark_enabled": false,
    "watermark_text": "",
    "watermark_opacity": 0.1,
    "footer_text": "Generated by MAAGI",
    "footer_font_size": 8,
    "updated_at": "2026-02-18T10:00:00Z",
    "updated_by": "uuid"
  }
}
```

---

#### PUT /brand-settings

Update brand settings. All fields are optional; only provided fields are updated.

**Request Body:**
```json
{
  "company_name": "ACME Properties Inc.",
  "primary_color": "#0066CC",
  "logo_base64": "data:image/png;base64,...",
  "logo_width": 180,
  "logo_height": 50,
  "footer_text": "ACME Properties - All Rights Reserved",
  "show_page_numbers": true,
  "watermark_text": "CONFIDENTIAL",
  "watermark_opacity": 0.05
}
```

| Field | Type | Description |
|-------|------|-------------|
| `company_name` | string | Company name in header |
| `company_tagline` | string | Tagline below company name |
| `company_email` | string | Contact email |
| `company_phone` | string | Contact phone |
| `company_website` | string | Website URL |
| `company_address` | string | Full address |
| `tax_id` | string | Tax identification number |
| `primary_color` | string | Hex color for headers/accents |
| `secondary_color` | string | Hex color for backgrounds |
| `accent_color` | string | Hex color for highlights |
| `text_color` | string | Hex color for body text |
| `background_color` | string | Hex color for page background |
| `logo_url` | string | URL to logo image |
| `logo_base64` | string | Base64-encoded logo (uploaded to S3) |
| `logo_width` | int | Logo display width (px) |
| `logo_height` | int | Logo display height (px) |
| `font_family` | string | Primary font family |
| `heading_font` | string | Heading font family |
| `body_font` | string | Body text font family |
| `page_margin` | string | Page margin (CSS format) |
| `header_height` | string | Header height (CSS format) |
| `footer_height` | string | Footer height (CSS format) |
| `content_padding` | string | Content padding (CSS format) |
| `watermark_text` | string | Watermark text (empty = disabled) |
| `watermark_opacity` | float | Watermark opacity (0.0 - 1.0) |
| `footer_text` | string | Footer text content |
| `show_page_numbers` | bool | Show page numbers in footer |

**Response** `200 OK`:
```json
{
  "status": "success",
  "message": "Brand settings updated successfully"
}
```

---

#### POST /brand-settings/reset

Reset brand settings to system defaults.

**Response** `200 OK`:
```json
{
  "status": "success",
  "message": "Brand settings reset to defaults"
}
```

---

### File Endpoints (Merged from Files Module)

These endpoints are served by the merged files sub-module under `/api/v1/files`.

#### POST /files/upload

Upload a file.

**Content-Type**: `multipart/form-data`

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `file` | file | Yes | File to upload |
| `category` | string | No | File category |
| `entity_type` | string | No | Related entity type |
| `entity_id` | string | No | Related entity UUID |

**Response** `201 Created`:
```json
{
  "status": "success",
  "data": {
    "id": "uuid",
    "original_name": "document.pdf",
    "file_name": "unique-generated-name.pdf",
    "file_size": 125000,
    "mime_type": "application/pdf",
    "storage_url": "https://storage.example.com/...",
    "file_category": "financial_document",
    "file_status": "active"
  }
}
```

#### GET /files/:id

Get file metadata.

#### GET /files/:id/download

Download a file (redirect to pre-signed URL).

#### DELETE /files/:id

Delete a file (soft-delete, sets status to `deleted`).

---

## Domain Entities

### Document

```go
type Document struct {
    ID              ID             `json:"id"`
    TenantID        ID             `json:"tenant_id"`
    DocumentNumber  string         `json:"document_number"`     // Auto-generated: INV-2026-00001
    DocumentType    DocumentType   `json:"document_type"`
    TemplateID      ID             `json:"template_id"`
    TemplateVersion int            `json:"template_version"`
    Title           string         `json:"title"`
    Description     string         `json:"description,omitempty"`
    Language        string         `json:"language"`             // "en" or "fr"
    HTMLContent     string         `json:"html_content,omitempty"`
    PDFPath         string         `json:"pdf_path,omitempty"`
    FileSize        int64          `json:"file_size,omitempty"`
    Status          DocumentStatus `json:"status"`               // draft|generated|sent|archived
    GeneratedAt     time.Time      `json:"generated_at"`
    SentAt          *time.Time     `json:"sent_at,omitempty"`
    ArchivedAt      *time.Time     `json:"archived_at,omitempty"`
    RelatedEntity   string         `json:"related_entity,omitempty"`
    GeneratedBy     ID             `json:"generated_by"`
    CreatedAt       time.Time      `json:"created_at"`
    UpdatedAt       time.Time      `json:"updated_at"`
}
```

**Document Types**: `invoice`, `statement`, `lease`, `contract`, `receipt`, `letter`, `notice`, `report`, `work_order`, `inspection`, `proposal_invoice`

**Document Statuses**: `draft`, `generated`, `sent`, `archived`

**Document Number Format**: `{PREFIX}-{YEAR}-{SEQUENCE}` (e.g., `INV-2026-00001`)

| Type | Prefix |
|------|--------|
| invoice | INV |
| statement | STM |
| lease | LSE |
| contract | CTR |
| receipt | RCT |
| letter | LTR |
| notice | NTC |
| report | RPT |
| work_order | WRK |

---

### Template

```go
type Template struct {
    ID                 ID           `json:"id"`
    TenantID           ID           `json:"tenant_id,omitempty"`  // NULL for system templates
    DocumentType       DocumentType `json:"document_type"`
    Name               string       `json:"name"`
    Description        string       `json:"description,omitempty"`
    Category           string       `json:"category"`
    IsDefault          bool         `json:"is_default"`
    IsActive           bool         `json:"is_active"`
    HTMLTemplate       string       `json:"html_template"`        // Handlebars content
    CSSContent         string       `json:"css_content,omitempty"`
    CurrentVersionID   *ID          `json:"current_version_id,omitempty"`
    VersionNumber      int          `json:"version_number"`
    IsSystemTemplate   bool         `json:"is_system_template"`
    BasedOnTemplateID  *ID          `json:"based_on_template_id,omitempty"`
    SupportedLanguages []string     `json:"supported_languages"`
    CreatedAt          time.Time    `json:"created_at"`
    UpdatedAt          time.Time    `json:"updated_at"`
    CreatedBy          ID           `json:"created_by"`
    UpdatedBy          ID           `json:"updated_by"`
}
```

**Categories**: `rental`, `financial`, `legal`, `maintenance`, `general`, `default`, `luxury`, `budget`

---

### TemplateVersion

```go
type TemplateVersion struct {
    ID             ID            `json:"id"`
    TemplateID     ID            `json:"template_id"`
    VersionNumber  int           `json:"version_number"`
    HTMLTemplate   string        `json:"html_template"`
    CSSContent     string        `json:"css_content,omitempty"`
    HeaderTemplate string        `json:"header_template,omitempty"`
    FooterTemplate string        `json:"footer_template,omitempty"`
    ChangeLog      string        `json:"change_log,omitempty"`
    Status         VersionStatus `json:"status"`                  // draft|published|archived
    PublishedAt    *time.Time    `json:"published_at,omitempty"`
    PublishedBy    ID            `json:"published_by,omitempty"`
    CreatedAt      time.Time     `json:"created_at"`
    CreatedBy      ID            `json:"created_by"`
}
```

---

### File (Merged Sub-Module)

```go
type File struct {
    ID                     ID                     `json:"id"`
    TenantID               ID                     `json:"tenant_id"`
    OriginalName           string                 `json:"original_name"`
    FileName               string                 `json:"file_name"`
    FileSize               int64                  `json:"file_size"`
    MimeType               string                 `json:"mime_type"`
    ContentType            string                 `json:"content_type"`
    StorageProvider        StorageProvider         `json:"storage_provider"`   // minio|s3|local
    StoragePath            string                 `json:"storage_path"`
    StorageURL             string                 `json:"storage_url"`
    BucketName             string                 `json:"bucket_name,omitempty"`
    ObjectKey              string                 `json:"object_key,omitempty"`
    FileType               FileType               `json:"file_type"`          // image|document|video|audio|other
    FileCategory           FileCategory            `json:"file_category"`
    FileStatus             FileStatus              `json:"file_status"`        // active|deleted|processing|archived
    Width                  *int                   `json:"width,omitempty"`
    Height                 *int                   `json:"height,omitempty"`
    ThumbnailURL           *string                `json:"thumbnail_url,omitempty"`
    IsPublic               bool                   `json:"is_public"`
    UploadedBy             ID                     `json:"uploaded_by"`
    EntityType             *string                `json:"entity_type,omitempty"`
    EntityID               *ID                    `json:"entity_id,omitempty"`
    IsEncrypted            bool                   `json:"is_encrypted"`
    SecurityClassification SecurityClassification  `json:"security_classification"`
    UploadedAt             time.Time              `json:"uploaded_at"`
}
```

**Document Type → File Category Mapping:**

| Document Type | File Category |
|---------------|---------------|
| `invoice` | `financial_document` |
| `statement` | `financial_document` |
| `receipt` | `financial_document` |
| `proposal_invoice` | `financial_document` |
| `lease` | `lease_document` |
| `contract` | `contract_document` |
| `letter` | `legal_document` |
| `notice` | `legal_document` |
| `work_order` | `maintenance_photo` |
| `inspection` | `property_inspection` |
| `report` | `property_document` |

---

## Domain Events

Published via NATS JetStream using the outbox pattern.

| Event | Subject | Payload |
|-------|---------|---------|
| Document Created | `document.created` | `{document_id, tenant_id, document_type}` |
| Document Generated | `document.generated` | `{document_id, tenant_id, document_number, document_type, pdf_path}` |
| Document Sent | `document.sent` | `{document_id, tenant_id, document_number, recipient}` |
| Document Archived | `document.archived` | `{document_id, tenant_id, document_number}` |
| Template Created | `template.created` | `{template_id, tenant_id, template_name, document_type}` |
| Template Published | `template.published` | `{template_id, tenant_id, version_number}` |

---

## Database Schema

**PostgreSQL Schema**: `documents_management`

### documents_management.documents

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | UUID | PK | Document ID |
| `tenant_id` | UUID | NOT NULL, INDEX | Tenant isolation |
| `document_number` | VARCHAR | UNIQUE(tenant_id, document_number) | Auto-generated number |
| `document_type` | VARCHAR | NOT NULL, INDEX | Document type |
| `template_id` | UUID | INDEX | Template used |
| `template_version` | INT | | Version used |
| `title` | VARCHAR | NOT NULL | Document title |
| `description` | TEXT | | Optional description |
| `language` | VARCHAR(5) | DEFAULT 'en' | Language code |
| `html_content` | TEXT | | Rendered HTML |
| `pdf_path` | VARCHAR | | S3 path to PDF |
| `file_size_bytes` | BIGINT | | PDF file size |
| `status` | VARCHAR | NOT NULL, INDEX | draft/generated/sent/archived |
| `generated_at` | TIMESTAMP | | When PDF was generated |
| `sent_at` | TIMESTAMP | | When sent to recipient |
| `archived_at` | TIMESTAMP | | When archived |
| `related_entity` | VARCHAR | INDEX | Related entity ref |
| `generated_by` | UUID | NOT NULL | User who generated |
| `created_at` | TIMESTAMP | NOT NULL | |
| `updated_at` | TIMESTAMP | NOT NULL | |

### documents_management.templates

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | UUID | PK | Template ID |
| `tenant_id` | UUID | INDEX, nullable | NULL for system templates |
| `name` | VARCHAR | NOT NULL | Template name |
| `document_type` | VARCHAR | NOT NULL | Document type |
| `description` | TEXT | | Description |
| `handlebars_template` | TEXT | NOT NULL | Handlebars HTML content |
| `css_styles` | TEXT | | CSS styling |
| `current_version` | INT | DEFAULT 1 | Current version number |
| `is_default` | BOOLEAN | DEFAULT false, INDEX | Default for doc type |
| `is_active` | BOOLEAN | DEFAULT true, INDEX | Active/disabled |
| `is_system_template` | BOOLEAN | DEFAULT false | System-provided |
| `category` | VARCHAR | | Template category |
| `supported_languages` | TEXT[] | | Language codes |
| `created_by` | UUID | | Creator |
| `updated_by` | UUID | | Last updater |
| `created_at` | TIMESTAMP | NOT NULL | |
| `updated_at` | TIMESTAMP | NOT NULL | |
| | | UNIQUE(tenant_id, name) | |

### documents_management.template_versions

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | UUID | PK | Version ID |
| `template_id` | UUID | NOT NULL, FK, INDEX | Parent template |
| `version_number` | INT | NOT NULL | Sequential version |
| `handlebars_template` | TEXT | NOT NULL | Handlebars content |
| `css_styles` | TEXT | | CSS content |
| `changelog` | TEXT | | Change notes |
| `status` | VARCHAR | NOT NULL | draft/published/archived |
| `published_at` | TIMESTAMP | | When published |
| `published_by` | UUID | | Who published |
| `created_at` | TIMESTAMP | NOT NULL | |
| `created_by` | UUID | NOT NULL | |

### documents_management.brand_settings

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `tenant_id` | UUID | PK | One per tenant |
| `company_name` | VARCHAR | | Company name |
| `company_tagline` | VARCHAR | | Tagline |
| `company_email` | VARCHAR | | Contact email |
| `company_phone` | VARCHAR | | Phone |
| `company_website` | VARCHAR | | Website |
| `company_address` | TEXT | | Full address |
| `tax_id` | VARCHAR | | Tax ID |
| `logo_url` | VARCHAR | | Logo image URL |
| `logo_width` | INT | DEFAULT 200 | Logo width (px) |
| `logo_height` | INT | DEFAULT 60 | Logo height (px) |
| `primary_color` | VARCHAR | DEFAULT '#1A73E8' | |
| `secondary_color` | VARCHAR | DEFAULT '#F5F5F5' | |
| `accent_color` | VARCHAR | DEFAULT '#FF6B35' | |
| `text_color` | VARCHAR | DEFAULT '#212121' | |
| `background_color` | VARCHAR | DEFAULT '#FFFFFF' | |
| `primary_font` | VARCHAR | DEFAULT 'Roboto' | |
| `secondary_font` | VARCHAR | DEFAULT 'Open Sans' | |
| `font_size` | INT | DEFAULT 12 | |
| `page_size` | VARCHAR | DEFAULT 'A4' | A4 or Letter |
| `page_orientation` | VARCHAR | DEFAULT 'portrait' | |
| `margin_top` | INT | DEFAULT 20 | mm |
| `margin_bottom` | INT | DEFAULT 20 | mm |
| `margin_left` | INT | DEFAULT 15 | mm |
| `margin_right` | INT | DEFAULT 15 | mm |
| `watermark_enabled` | BOOLEAN | DEFAULT false | |
| `watermark_text` | VARCHAR | | |
| `watermark_opacity` | DECIMAL | DEFAULT 0.1 | 0.0-1.0 |
| `footer_text` | VARCHAR | | |
| `footer_font_size` | INT | DEFAULT 8 | |
| `updated_at` | TIMESTAMP | NOT NULL | |
| `updated_by` | UUID | | |

### files.files (Merged Sub-Module)

Remains in its own `files` PostgreSQL schema. See File entity above for columns.

---

## Service Architecture

### DocumentGenerationService

The core orchestrator for PDF generation:

```
Request → Resolve Template → Assemble Data → Render Handlebars → Apply Branding
    → Chrome PDF → Upload to S3 → Register as File → Publish Event → Return URL
```

**Dependencies:**
- `DocumentRepository` — persist document records
- `TemplateRepository` — resolve template by ID or default
- `TemplateVersionRepository` — get published version content
- `BrandSettingsRepository` — load tenant branding
- `RenderingService` — Handlebars + Chrome PDF engine
- `StorageService` — S3/Local file upload
- `FileService` — register generated PDF as a tracked file
- `AssemblerRegistry` — entity-driven data assembly
- `EmailService` — send documents via email
- `EventBus` — publish domain events

### AssemblerRegistry

Maps entity types to data assemblers for entity-driven generation:

```
entity_ref="invoice:uuid"
    → InvoiceAssembler.AssembleData(ctx, "uuid")
    → Fetches invoice from Financial module
    → Returns map[string]interface{} with all template variables
```

Currently registered assemblers:
- `invoice` → `InvoiceAssembler` (fetches from Financial module's InvoiceService)

### TemplateService

Manages the template lifecycle: create, update, version, publish, clone, rollback, delete.

### BrandManagementService

Per-tenant branding CRUD with logo upload to S3 and default reset.

---

## Cross-Module Integration

| Module | Integration | Direction |
|--------|-------------|-----------|
| **Financial** | `InvoiceService` for entity-driven invoice generation; `DocumentPaymentIntegrator` for payment links | Documents ← Financial |
| **Notifications** | `EmailService` for sending documents to recipients | Documents → Notifications |
| **Files** | `FileService` for registering generated PDFs as tracked files | Internal (merged) |
| **Import** | `FileService` + `StorageService` for bulk document import | Import → Documents |
| **Property** | File uploads for property documents | Property → Documents/Files |
| **Rental** | Lease document generation | Rental → Documents |

---

## Configuration

### Environment Variables

```bash
# S3 Storage (Garage/MinIO/AWS)
S3_ACCESS_KEY_ID=<key>
S3_SECRET_ACCESS_KEY=<secret>
S3_ENDPOINT=http://localhost:3902
S3_REGION=garage
S3_USE_SSL=false
S3_FORCE_PATH_STYLE=true
S3_BUCKET_DOCUMENTS=maagi-documents

# Local Storage (fallback)
LOCAL_STORAGE_PATH=./uploads/documents
LOCAL_STORAGE_URL=http://localhost:8080/uploads/documents
```

### Default Brand Settings

| Setting | Default |
|---------|---------|
| Primary Color | `#1A73E8` |
| Secondary Color | `#F5F5F5` |
| Accent Color | `#FF6B35` |
| Text Color | `#212121` |
| Background Color | `#FFFFFF` |
| Primary Font | Roboto |
| Secondary Font | Open Sans |
| Font Size | 12pt |
| Page Size | A4 |
| Page Orientation | Portrait |
| Margins | 20mm top/bottom, 15mm left/right |
| Watermark | Disabled |

---

## Deprecated Endpoints

The following endpoints have `Deprecation: true` response headers and will be removed after sunset (2026-12-31):

| Deprecated Endpoint | Replacement |
|---------------------|-------------|
| `POST /templates` (JSON body) | `POST /documents/setup` (multipart) |
| `POST /templates/:id/versions` | `POST /documents/setup` (auto-creates version) |
| `POST /templates/:id/versions/:versionId/publish` | `POST /documents/setup` (auto-publishes) |
| `POST /templates/:id/set-default` | `POST /documents/setup` with `set_default=true` |
| `PUT /templates/:id` (for content) | `POST /documents/setup` (re-upload) |

`PUT /templates/:id` remains active for metadata-only updates (name, description, category, is_active).

---

## Frontend Integration

### API Service

`frontend/maagi-ui/src/services/documentTemplatesApi.ts`

### Template Management View

`frontend/maagi-ui/src/features/documents/views/TemplateManagementView.vue`

Card-based list with actions: Generate, Edit (upload new version), Version History, Rollback, Clone, Toggle Active, Delete. Template UUID displayed with click-to-copy.

### Key Components

| Component | Purpose |
|-----------|---------|
| `TemplateSetupModal.vue` | Multipart file upload for `.hbs` templates |
| `TemplateRollbackDialog.vue` | Rollback confirmation with optional target version |
| `TemplateVersionHistory.vue` | Slide-over panel showing version timeline |
| `GenerateDocumentModal.vue` | Generate PDF: title, language, entity_ref, custom data JSON |
| `EntityDocumentBrowser.vue` | Browse documents attached to an entity |

### Composable

`useTemplateManagement()` — reactive state management for templates, versions, filters, pagination, CRUD operations.

### Route

```
/documents/templates → TemplateManagementView
```
