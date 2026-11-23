# ZIP Document Import - Proposal

**Created**: 2026-02-16
**Status**: Proposal - Awaiting Review
**Priority**: High
**Estimated Effort**: 10-14 days
**Dependencies**: Existing import module (registry-based), file storage module, encrypted file service

---

## Executive Summary

Agencies accumulate years of documents - tax notices, payment receipts, lease agreements, inspection reports, insurance certificates - often stored as loose files in folders or as ZIP archives exported from legacy systems. MAAGI currently supports structured CSV imports for entity data but has no mechanism for importing document archives.

This proposal introduces **ZIP document import** as a first-class feature that:

1. **Imports ZIP archives** containing PDFs and other documents, automatically categorising and linking them to existing entities (owners, properties, renters, leases)
2. **Closes the identity document gap** from the Identity Document Management plan (Phase 3, Task 3.5) by supporting identity documents within ZIP uploads
3. **Provides a unified document browser** for agencies to search, filter, and securely view all imported documents across entities
4. **Encrypts sensitive documents** automatically based on category and security classification

---

## Problem Statement

### Current Gaps

1. **No archive import**: The import module only accepts CSV files. There is no `archive/zip` handling anywhere in the codebase.
2. **Identity document gap**: The Identity Document Management plan (Phase 3, Task 3.5) defined a `zip_document_handler.go` that was never implemented. CSV templates reference an `id_document_file` column that points to nothing.
3. **Manual document upload only**: Documents can only be uploaded one-at-a-time through the file upload API. An agency migrating from another system with hundreds of scanned documents has no efficient path.
4. **No batch entity linking**: There is no way to associate a batch of documents to their respective entities in a single operation.

### User Stories

| As a... | I want to... | So that... |
|---------|-------------|-----------|
| Agency admin | Upload a ZIP of all prior tax notices | I can migrate document history from my old system |
| Property manager | Import scanned lease agreements linked to properties | Tenants and owners can view their documents online |
| Finance manager | Bulk-import payment receipts and invoices | I have a complete digital audit trail |
| Agency admin | Import identity documents alongside owner/renter CSV data | I complete onboarding in a single step |
| Any user | Browse all documents for an entity in one view | I don't have to hunt through folders |

---

## Current Architecture

### Import Module

The existing import module (`internal/modules/import/`) uses a **registry-based processor pattern**:

```
ImportHandlerV2 → ImportOrchestrator → ImportProcessorRegistry → EntityProcessor
                                                                  ├── OwnerImportProcessor
                                                                  ├── PropertyImportProcessor
                                                                  ├── RenterImportProcessor
                                                                  ├── LeaseImportProcessor
                                                                  ├── ProspectImportProcessor
                                                                  ├── TaxRecordImportProcessor
                                                                  └── LegacyComboImportProcessor
```

- **Input**: Single CSV file uploaded via `POST /api/v1/imports/jobs`
- **Processing**: Async via NATS JetStream events (Outbox pattern)
- **Tracking**: `import_management.import_jobs` table with progress polling
- **Entity types**: `owners`, `properties`, `renters`, `leases`, `prospects`, `tax_records`, `properties_with_units`, `lease_onboarding`, `legacy_combo`

### File Storage Module

The file module (`internal/modules/files/`) provides:

- **Storage backends**: S3, MinIO, Garage, local filesystem
- **Encryption**: AES-256 via `EncryptedFileService` for sensitive/highly_sensitive files
- **Security classification**: `auto`, `standard`, `sensitive`, `highly_sensitive`
- **Categories**: `property_document`, `owner_document`, `tenant_document`, `lease_document`, `financial_document`, `legal_document`, `contract_document`, etc.
- **Entity linking**: `entity_type` + `entity_id` fields on every file record

### What Already Works

- Owner import processor encrypts identity fields (passport, national ID, tax ID)
- Renter import templates include identity columns
- File security classification and auto-encryption are fully implemented
- Event-driven async processing with progress tracking

---

## Proposed Solution

### Overview

Introduce a **two-mode ZIP import** system:

1. **Standalone document import** - Upload a ZIP containing documents + a manifest CSV that maps each file to an entity
2. **Combined CSV+documents import** - Upload a ZIP containing a CSV data file + a `documents/` folder, extending the existing CSV import with automatic document attachment

Both modes reuse the existing processor registry, event-driven pipeline, and encrypted file service.

### ZIP Archive Structure

#### Mode 1: Standalone Document Import

Documents inside the ZIP can be organised in **sub-folders** under `documents/`. The `file_name` column in the manifest uses the path relative to `documents/`, preserving the folder structure. This lets agencies mirror the way they already organise files on disk.

```
agency-documents.zip
├── manifest.csv                          # Required: maps files to entities
└── documents/                            # Required: root folder for all documents
    ├── properties/
    │   ├── APT-001/
    │   │   ├── tax-notice-2024.pdf
    │   │   └── insurance-cert.pdf
    │   └── APT-002/
    │       └── tax-notice-2024.pdf
    ├── owners/
    │   └── dupont/
    │       └── payment-receipt-jan-2025.pdf
    ├── leases/
    │   └── lease-signed-smith.pdf
    ├── tenants/
    │   └── smith/
    │       └── id-card.pdf
    ├── maintenance/
    │   └── WO-2024-042/
    │       ├── before-photo.jpg
    │       └── completion-report.pdf
    ├── tax/
    │   └── 2024/
    │       └── assessment-apt001.pdf
    └── engagement-contract.pdf           # Files at any depth are fine
```

**manifest.csv** format (the `file_name` column is the relative path from `documents/`):

```csv
file_name,entity_type,entity_identifier,category,description,date,security_classification
properties/APT-001/tax-notice-2024.pdf,property,APT-001,financial_document,Tax notice 2024,2024-03-15,standard
properties/APT-001/insurance-cert.pdf,property,APT-001,legal_document,Annual insurance certificate,2024-01-01,sensitive
properties/APT-002/tax-notice-2024.pdf,property,APT-002,financial_document,Tax notice 2024,2024-03-15,standard
leases/lease-signed-smith.pdf,lease,LEASE-2024-001,lease_document,Signed lease agreement,2024-06-01,sensitive
owners/dupont/payment-receipt-jan-2025.pdf,owner,dupont@example.com,financial_document,January 2025 payment receipt,2025-01-31,standard
tenants/smith/id-card.pdf,renter,john.smith@email.com,tenant_document,National ID card,2024-01-15,highly_sensitive
maintenance/WO-2024-042/before-photo.jpg,maintenance_request,WO-2024-042,maintenance_photo,Before photo,2024-08-20,standard
maintenance/WO-2024-042/completion-report.pdf,maintenance_request,WO-2024-042,maintenance_photo,Completion report,2024-08-22,standard
tax/2024/assessment-apt001.pdf,tax_account,TAX-APT001-2024,financial_document,Property tax assessment,2024-02-15,standard
engagement-contract.pdf,engagement,ENG-2024-010,contract_document,Agency engagement contract,2024-04-01,sensitive
```

> **Note**: Sub-folder names are for human organisation only - they have no semantic meaning to the system. The entity linking is driven entirely by the `entity_type` and `entity_identifier` columns in the manifest. An agency can use any folder structure they find convenient (by year, by property, by document type, flat, etc.).

**Entity identifier resolution** (the `entity_type` field is free-form to support all current and future entity types):

| Entity Type | Identifier Lookup Order | Module |
|-------------|------------------------|--------|
| `property` | `property_code` → UUID | property |
| `unit` | `unit_number` (within property context) → UUID | property |
| `owner` | `email` → `owner_code` → UUID | owner |
| `renter` | `email` → `renter_code` → UUID | rental |
| `prospect` | `email` → UUID | rental |
| `lease` | `lease_number` → UUID | rental |
| `engagement` | `reference` → UUID | engagement |
| `maintenance_request` | `request_number` → UUID | maintenance |
| `work_order` | `work_order_number` → UUID | maintenance |
| `contractor` | `email` → `company_name` → UUID | maintenance |
| `invoice` | `invoice_number` → UUID | financial |
| `tax_account` | `tax_identifier` → UUID | tax |
| `tax_assessment` | `assessment_number` → UUID | tax |
| `sales_offer` | `reference` → UUID | sales |
| `sales_transaction` | `reference` → UUID | sales |
| `user` | `email` → UUID | user |

For any entity type not listed above (or added in the future), the identifier is treated as a UUID lookup. This keeps the system extensible without code changes when new modules are introduced.

#### Mode 2: Combined CSV+Documents Import

Sub-folders are also supported here. The `id_document_file` column references the path relative to `documents/`:

```
owners-with-docs.zip
├── data.csv                  # Required: standard entity CSV (owners, renters, etc.)
└── documents/                # Optional: identity/supporting documents
    ├── dupont/
    │   ├── passport.pdf
    │   └── proof-of-address.pdf
    └── martin/
        └── id-card.pdf
```

The `data.csv` follows the existing template with the `id_document_file` column referencing files in `documents/`. Multiple documents per entity can be separated with a semicolon:

```csv
email,first_name,last_name,owner_type,...,id_document_file
dupont@example.com,Jean,Dupont,individual,...,dupont/passport.pdf;dupont/proof-of-address.pdf
martin@example.com,Marie,Martin,individual,...,martin/id-card.pdf
```

### Architecture

#### New Components

```
internal/modules/import/
├── application/services/
│   ├── zip_extractor.go           # ZIP extraction and validation
│   ├── zip_manifest_parser.go     # Manifest CSV parsing and validation
│   ├── document_import_service.go # Document upload orchestration
│   └── entity_resolver.go         # Registry-based entity identifier resolution
├── domain/
│   ├── document_import.go         # Domain model for document import jobs
│   ├── manifest.go                # Manifest entry value object
│   └── entity_resolver.go         # EntityResolver interface
└── infrastructure/
    ├── processors/
    │   └── document_import_processor.go  # ImportProcessor for standalone doc imports
    └── resolvers/                 # Per-module entity resolution implementations
        ├── property_resolver.go   # property, unit
        ├── owner_resolver.go      # owner
        ├── rental_resolver.go     # renter, prospect, lease
        ├── engagement_resolver.go # engagement
        ├── maintenance_resolver.go # maintenance_request, work_order, contractor
        ├── financial_resolver.go  # invoice
        ├── tax_resolver.go        # tax_account, tax_assessment
        ├── sales_resolver.go      # sales_offer, sales_transaction
        └── user_resolver.go       # user
```

The **EntityResolver** interface allows each module to register its own identifier resolution logic:

```go
// EntityResolver resolves a human-readable identifier to an entity UUID
type EntityResolver interface {
    // SupportedEntityTypes returns the entity types this resolver handles
    SupportedEntityTypes() []string
    // Resolve looks up an entity by identifier within a tenant boundary
    Resolve(ctx context.Context, entityType, identifier string, tenantID domain.ID) (*domain.ID, error)
}
```

Resolvers are registered at startup alongside import processors. For unknown entity types, the system falls back to treating the identifier as a UUID.

#### Modified Components

```
internal/modules/import/
├── application/services/
│   └── import_orchestrator.go     # Detect ZIP vs CSV, route accordingly
├── domain/
│   └── value_objects.go           # Add EntityTypeDocuments
└── interfaces/http/handlers/
    └── import_handler_v2.go       # Accept ZIP MIME type alongside CSV
```

### Processing Flow

#### Standalone Document Import

```
1. User uploads ZIP via POST /api/v1/imports/jobs (entity_type=documents)
2. Handler detects ZIP MIME type → saves to file storage
3. ImportJob created → event published to NATS
4. Worker picks up event:
   a. ZipExtractor validates archive (size, bomb detection, file count)
   b. ZipExtractor extracts manifest.csv
   c. ManifestParser validates manifest and resolves entity identifiers
   d. For each manifest row:
      - Extract document from ZIP
      - Resolve entity (property/owner/renter/lease) by identifier
      - Upload via EncryptedFileService with category + classification
      - Link to entity via entity_type + entity_id
      - Track progress on ImportJob
   e. PostProcess: update job status, publish completion event
5. Frontend polls job status for progress
```

#### Combined CSV+Documents Import

```
1. User uploads ZIP via POST /api/v1/imports/jobs (entity_type=owners)
2. Handler detects ZIP MIME type → saves to file storage
3. ImportJob created → event published to NATS
4. Worker picks up event:
   a. ZipExtractor detects combined mode (data.csv + documents/)
   b. Orchestrator runs standard CSV import via existing processor
   c. For each row with id_document_file:
      - Track document→entity mapping
   d. After CSV processing completes:
      - DocumentImportService processes pending documents
      - Each document uploaded + linked to the newly created entity
   e. PostProcess: update job status with combined results
5. Frontend polls job status for progress
```

### Domain Model

```go
// DocumentImportJob extends ImportJob for document-specific tracking
type DocumentImportJob struct {
    ImportJobID    domain.ID  // Parent import job
    TotalFiles     int        // Total files in archive
    ProcessedFiles int        // Files processed so far
    UploadedFiles  int        // Successfully uploaded
    FailedFiles    int        // Failed uploads
    TotalBytes     int64      // Total uncompressed size
    ProcessedBytes int64      // Bytes processed
}

// ManifestEntry represents one row in the manifest CSV
type ManifestEntry struct {
    FileName               string
    EntityType             string    // free-form: property, unit, owner, renter, lease, engagement, etc.
    EntityIdentifier       string    // email, reference code, or UUID (resolved via EntityResolver)
    Category               FileCategory
    Description            string
    Date                   *time.Time
    SecurityClassification string    // auto, standard, sensitive, highly_sensitive

    // Resolved after entity lookup
    ResolvedEntityID       *domain.ID
    Status                 string    // pending, uploaded, failed, skipped
    ErrorMessage           string
}
```

### API Changes

#### Endpoint: `POST /api/v1/imports/jobs`

**Extended to accept ZIP files** in addition to CSV:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `file` | multipart | Yes | CSV or ZIP file |
| `entity_type` | string | Yes | Entity type or `documents` for standalone doc import |
| `skip_duplicates` | bool | No | Skip files that match existing checksums (default: true) |
| `continue_on_error` | bool | No | Continue on individual file failures (default: true) |
| `default_category` | string | No | Default file category when not in manifest |
| `default_classification` | string | No | Default security classification |

**Detection logic**:
- MIME type `application/zip` or `.zip` extension → ZIP mode
- MIME type `text/csv` or `.csv` extension → existing CSV mode

#### Endpoint: `GET /api/v1/imports/jobs/:id`

**Extended response** for document import jobs:

```json
{
  "job": {
    "id": "...",
    "type": "documents",
    "status": "processing",
    "total_records": 15,
    "processed_records": 8,
    "successful_records": 7,
    "failed_records": 1,
    "document_stats": {
      "total_files": 15,
      "uploaded_files": 7,
      "failed_files": 1,
      "total_bytes": 52428800,
      "processed_bytes": 28311552
    }
  }
}
```

#### Endpoint: `GET /api/v1/imports/templates/documents`

**New**: Returns the manifest CSV template for standalone document import.

#### Endpoint: `GET /api/v1/files`

**Enhanced filtering** for the document browser (leverages existing file listing):

| Param | Description |
|-------|-------------|
| `entity_type` | Filter by entity type (property, unit, owner, renter, lease, engagement, maintenance_request, contractor, invoice, tax_account, etc.) |
| `entity_id` | Filter by specific entity |
| `category` | Filter by file category |
| `date_from` / `date_to` | Filter by document date |
| `import_job_id` | Filter by import batch |
| `search` | Full-text search on file name and description |

### Security Considerations

1. **ZIP bomb protection**: Enforce max decompressed size (500MB default), max file count (1000 default), max compression ratio (100:1). Reject archives that exceed limits before extraction.
2. **Path traversal prevention**: Sanitise all file paths extracted from ZIP. Sub-folders under `documents/` are allowed, but reject entries containing `..`, absolute paths, symlinks, or paths that escape the `documents/` root. All paths are normalised with `filepath.Clean` before use.
3. **File type validation**: Only allow known safe MIME types (PDF, images, common document formats). Reject executables, scripts, and unknown types.
4. **Encryption**: Documents marked as `sensitive` or `highly_sensitive` are encrypted at rest via existing `EncryptedFileService`.
5. **Tenant isolation**: All files are scoped to the importing tenant via RLS. Entity resolution only searches within the tenant boundary.
6. **Size limits**: Configurable via environment variables (`IMPORT_MAX_ZIP_SIZE_BYTES`, `IMPORT_MAX_FILE_COUNT`, `IMPORT_MAX_DECOMPRESSED_SIZE_BYTES`).

### Frontend Changes

#### Import Wizard Enhancement

Extend `BulkImportWizard.vue` and `FileUploader.vue`:

- Accept `.zip` files alongside `.csv`
- When ZIP is selected, show two sub-options:
  - "Import documents with manifest" (standalone mode)
  - "Import data with attached documents" (combined mode, only when entity type is owners/renters)
- Show manifest template download link for standalone mode
- Progress bar shows file-level progress (not just row count)

#### Document Browser View

New view: `DocumentBrowserView.vue` (under `features/files/`)

- **Table view** with columns: Document name, Entity, Category, Date, Classification, Imported on
- **Filters**: Entity type, category, date range, import batch, search
- **Inline preview**: PDF viewer for documents (using browser's native PDF rendering or a lightweight library)
- **Batch actions**: Download selected, re-classify, delete
- **Access control**: Respects existing role-based permissions from the file module

#### Entity Detail Integration

On existing entity detail views, add a "Documents" tab that:

- Lists all files linked to that entity via `entity_type` + `entity_id`
- Shows import batch origin when applicable
- Allows uploading additional documents directly

Applicable views: property detail, unit detail, owner detail, renter detail, lease detail, engagement detail, maintenance request detail, contractor detail, tax account detail, and any future entity detail view.

---

## Implementation Plan

### Phase 1: ZIP Extraction & Validation (2-3 days)

| Task | File | Description |
|------|------|-------------|
| 1.1 | `import/application/services/zip_extractor.go` | ZIP validation (bomb detection, path traversal, size limits), streaming extraction, file type filtering |
| 1.2 | `import/interfaces/http/handlers/import_handler_v2.go` | Accept ZIP MIME type, detect mode (standalone vs combined) |
| 1.3 | `import/application/services/import_orchestrator.go` | Route ZIP files to extraction pipeline before processing |
| 1.4 | Unit tests for ZIP validation edge cases | Bomb detection, path traversal, oversized archives |

### Phase 2: Entity Resolution & Standalone Document Import (4-5 days)

| Task | File | Description |
|------|------|-------------|
| 2.1 | `import/domain/manifest.go` | ManifestEntry value object with validation |
| 2.2 | `import/domain/document_import.go` | DocumentImportJob model for file-level tracking |
| 2.3 | `import/domain/entity_resolver.go` | EntityResolver interface definition |
| 2.4 | `import/infrastructure/resolvers/*.go` | Per-module resolver implementations for all 16 entity types (property, unit, owner, renter, prospect, lease, engagement, maintenance_request, work_order, contractor, invoice, tax_account, tax_assessment, sales_offer, sales_transaction, user) |
| 2.5 | `import/application/services/entity_resolver.go` | EntityResolverRegistry: registers all module resolvers, routes lookups, UUID fallback |
| 2.6 | `import/application/services/zip_manifest_parser.go` | Parse manifest CSV, validate entity types, delegate resolution to registry |
| 2.7 | `import/application/services/document_import_service.go` | Orchestrate document upload: extract → validate → resolve → encrypt → store → link |
| 2.8 | `import/infrastructure/processors/document_import_processor.go` | Implement `ImportProcessor` interface for `documents` entity type |
| 2.9 | `import/domain/value_objects.go` | Add `EntityTypeDocuments` |
| 2.10 | Database migration | Add `document_stats` JSONB column to `import_management.import_jobs` |

### Phase 3: Combined CSV+Documents Import (2 days)

| Task | File | Description |
|------|------|-------------|
| 3.1 | `import/application/services/import_orchestrator.go` | After CSV processing, trigger document attachment for rows with `id_document_file` |
| 3.2 | `import/infrastructure/processors/owner_import_processor.go` | Track pending documents during row processing |
| 3.3 | `import/infrastructure/processors/renter_import_processor.go` | Wire identity encryption + track pending documents |
| 3.4 | Integration tests for combined mode |

### Phase 4: Frontend (2-3 days)

| Task | File | Description |
|------|------|-------------|
| 4.1 | `features/import/components/FileUploader.vue` | Accept ZIP, show mode selection |
| 4.2 | `features/import/components/BulkImportWizard.vue` | Document import flow, manifest template download |
| 4.3 | `features/files/views/DocumentBrowserView.vue` | Unified document browser with filters and preview |
| 4.4 | Entity detail views | Add "Documents" tab to property, owner, renter, lease detail views |
| 4.5 | i18n | English and French translations for all new UI strings |

---

## Configuration

```yaml
# Environment variables
IMPORT_MAX_ZIP_SIZE_BYTES: 209715200        # 200MB compressed (default)
IMPORT_MAX_DECOMPRESSED_SIZE_BYTES: 524288000  # 500MB decompressed (default)
IMPORT_MAX_FILE_COUNT: 1000                 # Max files per archive (default)
IMPORT_MAX_COMPRESSION_RATIO: 100           # Max compression ratio (default)
IMPORT_ALLOWED_DOCUMENT_TYPES: "pdf,png,jpg,jpeg,tiff,doc,docx,xls,xlsx"
IMPORT_DEFAULT_SECURITY_CLASSIFICATION: "standard"
```

---

## Manifest CSV Reference

### Required Columns

| Column | Type | Description |
|--------|------|-------------|
| `file_name` | string | Filename as it appears in the `documents/` folder |
| `entity_type` | string | Any valid entity type: `property`, `unit`, `owner`, `renter`, `prospect`, `lease`, `engagement`, `maintenance_request`, `work_order`, `contractor`, `invoice`, `tax_account`, `tax_assessment`, `sales_offer`, `sales_transaction`, `user` |
| `entity_identifier` | string | Email, reference code, or UUID for entity lookup (see resolution table below) |

### Optional Columns

| Column | Type | Default | Description |
|--------|------|---------|-------------|
| `category` | string | `other` | File category (see FileCategory constants) |
| `description` | string | File name | Human-readable description |
| `date` | date (YYYY-MM-DD) | Import date | Document date |
| `security_classification` | string | `auto` | `auto`, `standard`, `sensitive`, `highly_sensitive` |
| `tags` | string | (none) | Comma-separated tags for filtering |

### Entity Identifier Resolution

The resolver tries human-readable identifiers first, falling back to UUID. This lets agencies use their existing reference codes rather than internal IDs.

| Entity Type | Identifier Lookup Order | Module |
|-------------|------------------------|--------|
| `property` | `property_code` → UUID | property |
| `unit` | `unit_number` (within property context) → UUID | property |
| `owner` | `email` → `owner_code` → UUID | owner |
| `renter` | `email` → `renter_code` → UUID | rental |
| `prospect` | `email` → UUID | rental |
| `lease` | `lease_number` → UUID | rental |
| `engagement` | `reference` → UUID | engagement |
| `maintenance_request` | `request_number` → UUID | maintenance |
| `work_order` | `work_order_number` → UUID | maintenance |
| `contractor` | `email` → `company_name` → UUID | maintenance |
| `invoice` | `invoice_number` → UUID | financial |
| `tax_account` | `tax_identifier` → UUID | tax |
| `tax_assessment` | `assessment_number` → UUID | tax |
| `sales_offer` | `reference` → UUID | sales |
| `sales_transaction` | `reference` → UUID | sales |
| `user` | `email` → UUID | user |
| *(any other)* | UUID only | *(future modules)* |

If an identifier cannot be resolved, the manifest row is marked as failed with a descriptive error. Processing continues for remaining rows (when `continue_on_error=true`).

**Extensibility**: The `entity_type` field in the file module is a free-form string, not an enum. When new modules are added to the system, the entity resolver can be extended by registering a new `EntityResolver` implementation for the new type. Unrecognised types fall back to UUID-only lookup against the entity's primary table.

---

## Risks and Mitigations

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| ZIP bomb / malicious archives | High | Low | Strict size limits, compression ratio checks, streaming extraction |
| Memory pressure from large archives | Medium | Medium | Stream files from ZIP without full extraction to disk; process one file at a time |
| Entity resolution ambiguity | Low | Medium | Require unique identifiers; report ambiguous matches as errors |
| Slow processing for large archives | Medium | Medium | Async processing already built-in; add file-level progress reporting |
| Partial failures | Medium | High | Per-file error tracking; don't roll back successful uploads on later failures |

---

## Success Criteria

1. Agency can upload a ZIP of 500 PDFs with a manifest and have them correctly linked to entities in under 5 minutes
2. Combined owner/renter CSV+document import works end-to-end with identity document encryption
3. Document browser view allows filtering by entity, category, date, and import batch
4. Sensitive documents are encrypted at rest automatically
5. ZIP bomb and path traversal attacks are blocked before extraction
6. All UI strings available in both English and French

---

## Related Documents

- [Bulk Import Refactoring Proposal](./bulk-import-refactoring-proposal.md) - Original registry-based architecture
- [Implementation Completed](./IMPLEMENTATION_COMPLETED.md) - Event-driven processing status
- [Identity Document Management Plan](../../agency/security/identity-document-management-implementation-plan.md) - Phase 3 gap this addresses
- [File Module](../../../../internal/modules/files/README.md) - File storage architecture
