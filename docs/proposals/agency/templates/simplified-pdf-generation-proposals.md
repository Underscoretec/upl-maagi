# Simplified PDF Generation — Alternate Proposals

## Problem Statement

The current template-to-PDF workflow requires **8 steps** for first-time setup:

1. Configure branding (PUT brand-settings)
2. Upload template with JSON-escaped HBS content (POST templates)
3. Publish the template version (POST publish)
4. Set as default (POST set-default)
5. Preview (POST preview)
6. Generate PDF with full data payload (POST generate)
7. Download (GET presigned)
8. Send by email (POST send)

The main pain points:
- Uploading HBS templates requires JSON-escaping the entire HTML (`jq --rawfile`)
- Template versioning (draft → publish) adds friction for simple use cases
- The `data` payload is entirely client-driven — the caller must assemble all business data manually
- Branding setup is a separate step

This document proposes 3 simpler alternatives. All proposals cover the full range of document types: **invoice, receipt, statement, lease, contract, letter, notice, report, work_order, inspection**.

---

## Proposal A — Built-in Templates with Entity-Driven Generation

**Philosophy:** The server ships with built-in templates for each document type. The caller just says _"generate an invoice for this lease"_ and the server assembles all the data automatically from existing entities.

### How It Works

```
POST /api/v1/documents/generate
{
  "document_type": "invoice",
  "entity_type": "lease",
  "entity_id": "9f8e7d6c-...",
  "language": "fr",
  "options": {
    "period": "2025-10",
    "include_arrears": true
  }
}
```

The server:
1. Loads the built-in template for `invoice` (or tenant's custom override if one exists)
2. Loads branding from the tenant's saved settings
3. Fetches the lease, tenant, property, and payment history from the database
4. Assembles the full `data` context automatically
5. Renders HTML → PDF → uploads to S3
6. Returns the document with a presigned download URL in the response

### API Surface (3 endpoints for generation)

| Endpoint | Purpose |
|----------|---------|
| `PUT /api/v1/documents/brand-settings` | One-time branding setup (same as today) |
| `POST /api/v1/documents/generate` | Generate any document — server assembles data |
| `GET /api/v1/documents/:id` | Get document details + presigned download URL |

### Entity-to-Document Type Mapping

| Document Type | Source Entity | Server Auto-Fetches |
|---------------|---------------|---------------------|
| `invoice` | lease | Tenant, property, owner, rent amount, arrears, payment schedule |
| `receipt` | payment | Payment details, lease, tenant, property, amount paid |
| `statement` | lease or owner | All transactions for period, running balance |
| `lease` | lease | Full lease terms, tenant info, property details, clauses |
| `contract` | lease | Similar to lease with additional legal clauses |
| `notice` | lease | Tenant info, property, notice period, reason |
| `work_order` | maintenance_request | Request details, property, vendor, scope of work |
| `inspection` | property | Property details, checklist, condition notes |
| `report` | tenant or property | Aggregated data for specified period |

### Template Override (Optional)

Agencies that want custom layouts can still override the built-in template:

```
PUT /api/v1/documents/templates/override
Content-Type: multipart/form-data

document_type=invoice
template_file=@rental_invoice.hbs
```

Note: `multipart/form-data` — no JSON escaping needed. The server reads the `.hbs` file directly and auto-publishes it as the tenant's override.

### Generate + Download in One Call

The response includes the presigned URL directly, eliminating a separate download step:

```json
{
  "success": true,
  "data": {
    "document_id": "f1e2d3c4-...",
    "document_number": "INV-02026-00042",
    "download_url": "https://storage.../INV-02026-00042.pdf?X-Amz-...",
    "download_url_expires_at": "2026-02-19T04:00:00Z"
  }
}
```

### Pros
- **Minimal client complexity** — one API call generates a complete document
- **No manual data assembly** — server owns the business logic for what goes into each document
- **No template upload ceremony** — built-in templates work out of the box
- **Still customizable** — agencies can override templates via file upload
- **Consistent output** — data is always correct because the server fetches it from the source of truth

### Cons
- Requires building data assemblers for each document type × entity type
- Less flexible for completely custom document formats
- Built-in templates need to support multiple locales

### Effort Estimate
- Data assemblers per document type: moderate (reuses existing domain services)
- Built-in HBS templates: ~10 templates
- Multipart upload endpoint: small

---

## Proposal B — Markdown/HTML Templates with Simplified API

**Philosophy:** Replace Handlebars with a simpler templating approach. Agencies author templates in Markdown (with variable placeholders) or upload plain HTML. The API is streamlined to 2 steps: upload template file, generate document.

### How It Works

Templates use simple `${variable}` placeholders instead of Handlebars:

```markdown
# Invoice ${invoice_number}

**${company_name}** | ${company_phone} | ${company_email}

---

**Tenant:** ${tenant_name} (${tenant_code})
**Property:** ${property_type} — ${property_location}
**Period:** ${period}
**Due Date:** ${due_date}

| Description | Amount |
|-------------|--------|
${line_items}
| **Total** | **${total} ${currency}** |

${footer_text}
```

Or raw HTML with the same `${variable}` syntax.

### API Surface (4 endpoints)

```
# 1. Upload template (file upload, no JSON escaping)
POST /api/v1/documents/templates
Content-Type: multipart/form-data

name=Rental Invoice
document_type=invoice
file=@invoice-template.md       (or .html)

# 2. Configure branding (one-time, same as today)
PUT /api/v1/documents/brand-settings
{ "logo_base64": "...", "company_name": "...", ... }

# 3. Generate document
POST /api/v1/documents/generate
{
  "document_type": "invoice",
  "data": { ... }
}

# 4. Get document (includes download URL)
GET /api/v1/documents/:id
```

### Key Simplifications

| Current | Proposal B |
|---------|-----------|
| JSON-escaped HBS in request body | File upload (multipart) |
| Draft → Publish workflow | Auto-published on upload (new version auto-created) |
| Set-default as separate step | First template for a type = default; new upload replaces it |
| Separate download endpoint | Download URL included in generate response |
| Handlebars syntax (`{{formatCurrency ...}}`) | Built-in formatters applied by convention: any field ending in `_amount` or `_total` auto-formats as currency |
| 8 steps | 4 steps (2 one-time setup + 2 per document) |

### Auto-Formatting Rules

Instead of explicit Handlebars helpers, the engine applies formatting by convention:

| Field name pattern | Auto-format |
|-------------------|-------------|
| `*_date`, `*Date` | Locale-aware date formatting |
| `*_amount`, `*_total`, `*rent`, `*charges` | Currency formatting using `data.currency` |
| `*_phone` | Phone number formatting |
| `*_percent`, `*Rate` | Percentage formatting |

### Pros
- **No JSON escaping** — templates uploaded as files
- **Simpler syntax** — `${var}` is universally understood
- **Markdown support** — non-technical users can author templates
- **Auto-formatting** — less boilerplate in templates
- **Fewer steps** — auto-publish eliminates the version ceremony

### Cons
- Less powerful than Handlebars (no conditionals, no loops in Markdown mode)
- HTML mode still needed for complex layouts (line item tables)
- Auto-formatting by convention can be surprising
- Migration from existing HBS templates needed
- Loses template version history (last upload wins)

### Effort Estimate
- New template parser (Markdown + `${var}`): moderate
- Auto-formatter engine: moderate
- Multipart upload endpoint: small
- Markdown-to-HTML converter integration: small (use goldmark)

---

## Proposal C — Hybrid: Keep Current Engine, Simplify the API

**Philosophy:** The Handlebars engine and template versioning work well. The problem is the API ergonomics. Fix the friction points without changing the rendering pipeline.

### Key Changes

1. **File upload for templates** — accept `.hbs` files via multipart instead of JSON-escaped strings
2. **Auto-publish on upload** — skip the draft → publish ceremony (still store versions internally for rollback)
3. **Include download URL in generate response** — eliminate the separate presigned endpoint call
4. **Branding merged into template upload** — optionally set branding in the same call
5. **Server-side data assembly** — optionally resolve entity data server-side (like Proposal A)

### API Flow — Simple Path (2 API calls to generate)

Assuming branding and template are already set up (one-time):

```
# Generate (server assembles data from entity)
POST /api/v1/documents/generate
{
  "document_type": "invoice",
  "entity_ref": "lease:9f8e7d6c-...",
  "language": "fr",
  "period": "2025-10"
}

# Response includes download URL
{
  "success": true,
  "data": {
    "document_id": "...",
    "document_number": "INV-02026-00042",
    "download_url": "https://...",
    "expires_at": "..."
  }
}
```

### API Flow — Full Setup (one-time, then 1 call per document)

```
# 1. Setup branding + upload template in one call
POST /api/v1/documents/setup
Content-Type: multipart/form-data

document_type=invoice
template_file=@rental_invoice.hbs
branding_file=@branding.json          (optional, applies logo + colors)
set_default=true

# 2. Generate documents (repeat as needed)
POST /api/v1/documents/generate
{
  "document_type": "invoice",
  "entity_ref": "lease:9f8e7d6c-...",
  "language": "fr"
}
```

### API Surface

| Endpoint | Purpose |
|----------|---------|
| `POST /api/v1/documents/setup` | Upload template + branding in one multipart call (auto-publishes) |
| `PUT /api/v1/documents/brand-settings` | Update branding only (kept for backward compat) |
| `POST /api/v1/documents/generate` | Generate document — accepts either `entity_ref` (server-assembled) or `data` (client-provided) |
| `GET /api/v1/documents/:id` | Get document metadata + download URL |
| `GET /api/v1/documents/templates` | List templates (for management UI) |
| `POST /api/v1/documents/templates/:id/rollback` | Rollback to previous version (replaces publish ceremony) |

### Generate Modes

The generate endpoint supports two modes:

**Mode 1 — Entity-driven** (simple, server assembles data):
```json
{
  "document_type": "invoice",
  "entity_ref": "lease:9f8e7d6c-...",
  "language": "fr",
  "period": "2025-10"
}
```

**Mode 2 — Data-driven** (full control, client provides data):
```json
{
  "document_type": "invoice",
  "template_id": "a1b2c3d4-...",
  "language": "fr",
  "data": {
    "invoiceNumber": "AE0205.18/0061",
    "period": "Octobre 2025",
    ...
  }
}
```

### What Changes vs Current

| Aspect | Current | Proposal C |
|--------|---------|-----------|
| Template upload | JSON body with escaped HTML | Multipart file upload |
| Template activation | Create → Publish → Set Default (3 calls) | Upload auto-publishes + sets default (1 call) |
| Data for generation | Client must assemble full payload | `entity_ref` mode lets server assemble it |
| Download PDF | Separate GET /presigned call | URL included in generate response |
| Rollback | Publish an older version | `POST /rollback` with version number |
| Branding setup | Separate endpoint | Can be combined with template upload via `setup` |
| Handlebars engine | Handlebars | Handlebars (unchanged) |
| Version history | Preserved | Preserved (auto-managed) |

### Deprecated Endpoints

The following existing endpoints become **redundant** under Proposal C and should be deprecated (kept functional with a `Deprecation` response header, removed in a future version):

| Deprecated Endpoint | Reason | Replaced By |
|---------------------|--------|-------------|
| `POST /api/v1/documents/templates` (JSON body) | Template content required JSON-escaping | `POST /api/v1/documents/setup` (multipart file upload) |
| `POST /api/v1/documents/templates/:id/versions/:versionId/publish` | Manual publish ceremony | Auto-publish on upload via `setup` |
| `POST /api/v1/documents/templates/:id/set-default` | Separate default-setting step | `set_default=true` param in `setup` |
| `POST /api/v1/documents/templates/:id/versions` | Manual version creation | Auto-versioned on each `setup` upload |
| `GET /api/v1/documents/:id/download` | Separate presigned URL call | `download_url` included in generate response |
| `PUT /api/v1/documents/templates/:id` (JSON body) | Template update via JSON-escaped body | Re-upload via `setup` (creates new auto-published version) |

**Endpoints that remain as-is (not deprecated):**

| Endpoint | Why Kept |
|----------|----------|
| `GET /api/v1/documents/templates` | Template listing for management UI |
| `GET /api/v1/documents/templates/:id` | Template detail view |
| `DELETE /api/v1/documents/templates/:id` | Template deletion |
| `GET /api/v1/documents/templates/:id/versions` | Version history browsing |
| `GET /api/v1/documents/templates/:id/versions/:versionId` | Version detail view |
| `POST /api/v1/documents/templates/:id/clone` | Clone template |
| `POST /api/v1/documents/templates/:id/preview` | Preview with sample data |
| `GET /api/v1/documents/templates/default/:documentType` | Get default template for a type |
| `PUT /api/v1/documents/brand-settings` | Standalone branding update (still useful) |
| `GET /api/v1/documents/brand-settings` | Read branding |
| `POST /api/v1/documents/brand-settings/reset` | Reset branding to defaults |
| `POST /api/v1/documents/generate` | Document generation (enhanced with `entity_ref`) |
| `GET /api/v1/documents/:id` | Document detail (enhanced with `download_url`) |
| `GET /api/v1/documents` | Document listing |
| `POST /api/v1/documents/:id/regenerate` | Regenerate existing document |
| `POST /api/v1/documents/:id/send` | Send document by email |
| `POST /api/v1/documents/:id/archive` | Archive document |

### Backward Compatibility

All existing endpoints remain functional during the deprecation period. The new endpoints are additive:
- `POST /api/v1/documents/setup` is new
- `POST /api/v1/documents/templates/:id/rollback` is new
- `POST /api/v1/documents/generate` gains optional `entity_ref` field
- `GET /api/v1/documents/:id` response gains `download_url` field
- Deprecated endpoints return a `Deprecation: true` header but continue working

### Pros
- **Minimal engine changes** — keeps battle-tested Handlebars + Chrome PDF pipeline
- **Backward compatible** — existing integrations keep working
- **Best of both worlds** — simple path for common cases, full control when needed
- **File upload** — no more JSON escaping
- **Preserved versioning** — auto-managed but still accessible for rollback

### Cons
- Two ways to do the same thing (entity-ref vs data) could confuse new users
- Entity-driven assemblers still need to be built (same as Proposal A)
- `setup` endpoint mixes concerns (template + branding)

### Effort Estimate
- Multipart template upload: small
- Auto-publish logic: small (exists, just wire it)
- `setup` combined endpoint: small
- Entity data assemblers: moderate
- Download URL in response: trivial
- Rollback endpoint: small

---

## Comparison Matrix

| Criteria | Current | A: Entity-Driven | B: Markdown/Simple | C: Hybrid |
|----------|---------|-------------------|--------------------|-----------|
| Steps to first PDF | 8 | 2 (branding + generate) | 4 | 2-3 |
| Template upload friction | High (JSON escape) | None (built-in) or file upload | File upload | File upload |
| Client data assembly | Full manual | None (server) | Full manual | Optional |
| Template power | Full Handlebars | Full Handlebars | Limited (`${var}`) | Full Handlebars |
| Customizability | High | Medium-High | Medium | High |
| Version management | Manual (draft/publish) | Automatic | Last-upload-wins | Automatic with rollback |
| Backward compatible | N/A | No | No | Yes |
| Engine changes | N/A | Moderate | Major | Small |
| Implementation effort | N/A | Medium | Medium-Large | Small-Medium |

## Recommendation

**Proposal C** (Hybrid) is the recommended approach because:

1. **Lowest risk** — keeps the proven rendering pipeline, adds convenience on top
2. **Backward compatible** — nothing breaks for existing integrations
3. **Incremental** — can ship the file-upload and auto-publish improvements first, then add entity-driven generation later
4. **Best ROI** — the multipart upload + auto-publish + download-URL-in-response changes are small but eliminate most of the friction

Proposal A's entity-driven generation can be added as a Phase 2 enhancement to Proposal C (they're not mutually exclusive).

---

## Appendix: Merging Files + Documents into a Single Module

### Current State — Two Separate Modules with Tight Coupling

Today, **Files** and **Documents** are separate Go modules with a cross-module adapter bridging them:

```
internal/modules/files/          internal/modules/documents/
├── domain/                      ├── domain/
│   ├── file.go                  │   ├── document.go
│   └── repositories.go         │   ├── template.go
├── application/                 │   ├── brand_settings.go
│   ├── interfaces/              │   └── repositories.go
│   │   └── storage_service.go   ├── application/
│   └── services/                │   ├── interfaces/
│       ├── file_service.go      │   │   └── file_registration.go  ← adapter to Files
│       ├── secure_file_svc.go   │   ├── services/
│       └── encrypted_file_svc   │   │   ├── document_generation_service.go
├── infrastructure/              │   │   └── brand_management_service.go
│   ├── storage/                 │   ├── commands/
│   │   ├── s3_storage.go        │   └── queries/
│   │   ├── local_storage.go     ├── infrastructure/
│   │   ├── minio_storage.go     │   ├── rendering/  (Handlebars + Chrome PDF)
│   │   ├── file_storage_adapter │   ├── repositories/
│   │   ├── image_processor.go   │   └── adapters/
│   │   └── file_validator.go    │       └── file_registrar_adapter.go
│   ├── repositories/            └── interfaces/http/
│   │   └── file_repository.go       └── routes.go
│   ├── migration/
│   │   ├── migrator.go
│   │   └── state.go
│   └── cdn/
├── presentation/
│   └── handlers/
│       ├── file_handler.go
│       ├── file_serving_handler.go
│       └── secure_file_serving_handler.go
└── routes/
    ├── file_routes.go
    └── file_serving_routes.go
```

---

### Impacted Modules — Complete Inventory

#### 1. Documents Module (SELF — merge target)

| File | Dependency on Files | What it uses |
|------|---------------------|-------------|
| `application/interfaces/file_registration.go` | Imports `files/domain.FileCategory` | `FileRegistrar` interface definition |
| `application/services/document_generation_service.go` | Uses `files/application/interfaces.StorageService` | `UploadFile`, `DownloadFile` for PDFs and logos |
| `application/services/brand_management_service.go` | Uses `files/application/interfaces.StorageService` | `UploadFile` for logo base64 upload |
| `application/services/file_category_mapping.go` | Imports `files/domain.FileCategory` | Maps document types to file categories |
| `infrastructure/adapters/file_registrar_adapter.go` | Imports `files/application/services.FileService` | Bridges generated PDFs into Files module |
| `cmd/api/bootstrap/modules/documents.go` | Imports `files/application/interfaces`, `files/infrastructure/storage`, `files/application/services` | Creates `LocalStorage`/S3, wires `FileRegistrarAdapter` via ServiceRegistry |

**Action:** All these become internal references after merge. Delete the adapter layer entirely.

#### 2. Import Module

| File | Dependency on Files | What it uses |
|------|---------------------|-------------|
| `cmd/api/bootstrap/modules/import.go` | `app.ModuleRegistry.GetModule("Files").(*FilesModule)` | Gets `FileService` for ZIP import processing |
| `cmd/api/bootstrap/modules/import.go` | Contains `fileServiceAdapter` struct (~100 lines) | Wraps `FileService.UploadFile`, `FileService.DownloadFile` for import processors |
| Import processors (document, lease, renter) | Via `fileServiceAdapter` | `SaveUploadedFile`, `SaveUploadedFileWithEntity`, `GetFileReader` |

**Action:** Change `GetModule("Files")` → `GetModule("Documents")`. Expose `GetFileService()` on DocumentsModule. The `fileServiceAdapter` in `import.go` stays but references change.

#### 3. Invoice Module

| File | Dependency on Files | What it uses |
|------|---------------------|-------------|
| `cmd/api/bootstrap/modules/invoice.go` | `app.ModuleRegistry.GetModule("Files")` | Gets `StorageService` for invoice PDF storage |
| `cmd/api/bootstrap/modules/invoice.go` | Imports `files/application/interfaces`, `files/infrastructure/storage` | Creates `LocalStorage`, `FileStorageAdapter` |

**Action:** Change `GetModule("Files")` → `GetModule("Documents")`. Import paths change from `files/...` to `documents/...`.

#### 4. Property Module

| File | Dependency on Files | What it uses |
|------|---------------------|-------------|
| `presentation/handlers/property_file_handler.go` | Imports `files/application/services.FileService`, `files/domain` | `UploadFile`, `GetFilesByEntity`, `DeleteFile` + `FileCategory` constants |
| `presentation/routes/property_file_routes.go` | Imports `files/application/interfaces`, `files/application/services`, `files/infrastructure/storage`, `files/infrastructure/repositories` | Creates its own `FileService` instance with `LocalStorage`/`MinIO`, `ImageProcessor`, `FileValidator` |

**Action:** The property module creates its **own** FileService instance (not from the registry). All import paths change. The `FileRouteConfig` and `SetupPropertyFileRoutes` function remain but reference the new package location.

#### 5. Rental Module

| File | Dependency on Files | What it uses |
|------|---------------------|-------------|
| `cmd/api/bootstrap/modules/rental.go` | `app.ModuleRegistry.GetModule("Files")` | Gets `StorageService` via `GetStorageService()` |
| `application/services/document_service.go` | Uses `sharedDomain.FileStorageService` | `Upload` for lease documents |
| `application/services/renter_service.go` | Uses `sharedDomain.FileStorageService` | File operations for renter documents |

**Action:** Change `GetModule("Files")` → `GetModule("Documents")`. The `sharedDomain.FileStorageService` interface stays in shared domain (no change needed for services that use only this interface).

#### 6. CLI Tools

| File | Dependency on Files | What it uses |
|------|---------------------|-------------|
| `cmd/encrypt-documents/main.go` | Imports `files/domain.FileCategory` | `FileStatus`, `FileCategory` constants for DB queries |
| `cmd/migrate/main.go` | Imports `files/infrastructure/migration` | `MigrationState`, storage migration tool |

**Action:** Import paths change from `files/domain` → `documents/domain` and `files/infrastructure/migration` → `documents/infrastructure/migration`.

#### 7. Shared Domain (NO CHANGE)

| File | What it provides |
|------|-----------------|
| `internal/shared/domain/interfaces.go` | `FileStorageService` interface (Upload, Download, Delete, GeneratePresignedURL) |

**Action:** This interface stays in shared domain. It's consumed by rental and other modules that don't need the full `StorageService`. The `FileStorageAdapter` that implements it moves into documents.

#### 8. Frontend

| File | Dependency | What it uses |
|------|-----------|-------------|
| `frontend/maagi-ui/src/services/entityFileApi.ts` | `GET/POST/DELETE /api/v1/files/*` | File upload, download, list, delete, entity association |
| `frontend/maagi-ui/src/services/__tests__/entityFileApi.spec.ts` | Same endpoints | Test coverage |

**Action:** Update API base path from `/api/v1/files` to `/api/v1/documents/files`. During transition, backend serves both paths.

#### 9. Examples (LOW PRIORITY)

| File | Dependency |
|------|-----------|
| `examples/real_flow_test_demo.go` | `modules.NewFilesModule()` |
| `examples/real_scheduler_integration_demo.go` | `modules.NewFilesModule()` |

**Action:** Update to `NewDocumentsModule()` or delete (these are demos, not production).

---

### Impact Summary

| Module | Severity | Files Changed | Type of Change |
|--------|----------|---------------|----------------|
| **Documents** | High (merge target) | ~15 files | Move + delete adapters |
| **Import** | Medium | 1 bootstrap file | Module reference + import paths |
| **Invoice** | Medium | 1 bootstrap file | Module reference + import paths |
| **Property** | Medium | 2 files (handler + routes) | Import paths |
| **Rental** | Low | 1 bootstrap file | Module reference only |
| **CLI tools** | Low | 2 files | Import paths |
| **Shared domain** | None | 0 files | No change |
| **Frontend** | Medium | 2 files | API base path |
| **Examples** | Low | 2 files | Module reference |

---

### Migration Plan

#### Phase 0 — Preparation (no code changes)

1. Create a feature branch `refactor/merge-files-documents`
2. Run full test suite, record baseline: `make test`
3. Document all current Files module registry keys:
   - ServiceRegistry: `files.fileService`
   - RepositoryRegistry: `files.file`
   - ModuleRegistry: `"Files"`

#### Phase 1 — Move packages into Documents module (internal, no API changes)

**Step 1.1 — Move domain types**
```
files/domain/file.go          → documents/domain/file.go
files/domain/file_test.go     → documents/domain/file_test.go
files/domain/repositories.go  → documents/domain/file_repositories.go
```
- Merge `FileCategory`, `FileType`, `FileStatus` constants into `documents/domain/types.go` (or keep as separate file)
- Update all imports across the codebase: `files/domain` → `documents/domain`

**Step 1.2 — Move application interfaces**
```
files/application/interfaces/storage_service.go → documents/application/interfaces/storage_service.go
```
- Documents already has an `application/interfaces/` package
- Update all imports: `files/application/interfaces` → `documents/application/interfaces`

**Step 1.3 — Move application services**
```
files/application/services/file_service.go           → documents/application/services/file_service.go
files/application/services/secure_file_service.go     → documents/application/services/secure_file_service.go
files/application/services/encrypted_file_service.go  → documents/application/services/encrypted_file_service.go
```
- Update internal imports within moved files
- Update all external imports: `files/application/services` → `documents/application/services`

**Step 1.4 — Move infrastructure**
```
files/infrastructure/storage/*       → documents/infrastructure/storage/
files/infrastructure/repositories/*  → documents/infrastructure/repositories/file_repository.go
files/infrastructure/migration/*     → documents/infrastructure/migration/
files/infrastructure/cdn/*           → documents/infrastructure/cdn/
```
- `documents/infrastructure/repositories/` already exists (for brand_settings, document, template repos)
- Add `file_repository.go` alongside them

**Step 1.5 — Move presentation handlers**
```
files/presentation/handlers/file_handler.go                → documents/interfaces/http/file_handler.go
files/presentation/handlers/file_serving_handler.go        → documents/interfaces/http/file_serving_handler.go
files/presentation/handlers/secure_file_serving_handler.go → documents/interfaces/http/secure_file_serving_handler.go
```
- Align package name: `package http` (documents uses `http`, files uses `handlers`)
- Resolve any name conflicts

**Step 1.6 — Delete the adapter layer**
```
DELETE: documents/application/interfaces/file_registration.go
DELETE: documents/infrastructure/adapters/file_registrar_adapter.go
```
- `DocumentGenerationService` now calls `FileService` directly (same module)
- Replace `s.fileRegistrar.RegisterGeneratedPDF(...)` with direct `s.fileService.UploadFile(...)`

**Step 1.7 — Merge bootstrap**
```
DELETE: cmd/api/bootstrap/modules/files.go
UPDATE: cmd/api/bootstrap/modules/documents.go
```
- Move all `FilesModule` initialization logic into `DocumentsModule`
- `DocumentsModule.Name()` stays `"Documents"`
- Add backward-compatible alias: register in ModuleRegistry as both `"Documents"` and `"Files"`
- Expose `GetFileService()`, `GetFileRepository()`, `GetStorageService()` on `DocumentsModule`
- Register `files.fileService` key in ServiceRegistry (backward compat for any missed references)

**Step 1.8 — Route registration: serve both old and new paths**
- In `documents/interfaces/http/routes.go`, register file endpoints under both:
  - `/api/v1/files/*` (legacy, for backward compat)
  - `/api/v1/documents/files/*` (new canonical path)
- Both point to the same handlers

**Step 1.9 — Update all dependent modules**

| Module | File | Change |
|--------|------|--------|
| Import | `cmd/api/bootstrap/modules/import.go` | `GetModule("Files")` → `GetModule("Documents")`; import paths `files/...` → `documents/...` |
| Invoice | `cmd/api/bootstrap/modules/invoice.go` | Same pattern as Import |
| Property | `presentation/handlers/property_file_handler.go` | Import paths only |
| Property | `presentation/routes/property_file_routes.go` | Import paths only |
| Rental | `cmd/api/bootstrap/modules/rental.go` | `GetModule("Files")` → `GetModule("Documents")` |
| CLI | `cmd/encrypt-documents/main.go` | `files/domain` → `documents/domain` |
| CLI | `cmd/migrate/main.go` | `files/infrastructure/migration` → `documents/infrastructure/migration` |
| Examples | `examples/*.go` | `NewFilesModule()` → `NewDocumentsModule()` |

**Step 1.10 — Verify**
- `make build` — must compile
- `make test` — must match baseline pass rate
- `make lint` — no new warnings

**Step 1.11 — Delete old package**
```
DELETE: internal/modules/files/  (entire directory)
```
- Only after all imports are updated and tests pass

#### Phase 2 — Frontend migration (API path change)

**Step 2.1 — Update frontend API base path**
```typescript
// entityFileApi.ts
// OLD:  const BASE = '/api/v1/files'
// NEW:  const BASE = '/api/v1/documents/files'
```

**Step 2.2 — Update frontend tests**
- `entityFileApi.spec.ts` — update mocked paths

**Step 2.3 — Add deprecation headers to legacy routes**
```go
// In routes.go — legacy file routes
legacyFiles := v1.Group("/files")
legacyFiles.Use(func(c *gin.Context) {
    c.Header("Deprecation", "true")
    c.Header("Sunset", "2026-06-01")
    c.Header("Link", "</api/v1/documents/files>; rel=\"successor-version\"")
    c.Next()
})
// ... register same handlers
```

#### Phase 3 — Cleanup (after frontend is deployed)

1. Remove legacy `/api/v1/files/*` routes
2. Remove backward-compatible `"Files"` module alias from ModuleRegistry
3. Remove `files.fileService` ServiceRegistry alias
4. Remove `/api/v1/secure/files/*` legacy routes (move to `/api/v1/documents/secure/files/*`)
5. Final `make test` + `make build`

---

### Proposed Merged Structure (Final State)

```
internal/modules/documents/
├── domain/
│   ├── document.go              # Generated documents
│   ├── template.go              # HBS templates + versions
│   ├── template_version.go      # Template version entity
│   ├── brand_settings.go        # Tenant branding
│   ├── file.go                  # Managed files (from files module)
│   ├── types.go                 # All enums: DocumentType, FileType, FileCategory, etc.
│   ├── repositories.go          # Document/template/brand repo interfaces
│   ├── file_repositories.go     # File repo interfaces (from files module)
│   └── events.go                # Domain events
├── application/
│   ├── interfaces/
│   │   └── storage_service.go   # StorageService interface (from files module)
│   ├── services/
│   │   ├── document_generation_service.go
│   │   ├── brand_management_service.go
│   │   ├── file_service.go          # (from files module)
│   │   ├── secure_file_service.go   # (from files module)
│   │   ├── encrypted_file_service.go # (from files module)
│   │   └── file_category_mapping.go
│   ├── commands/
│   └── queries/
├── infrastructure/
│   ├── storage/                     # (from files module)
│   │   ├── s3_storage.go
│   │   ├── local_storage.go
│   │   ├── minio_storage.go
│   │   ├── image_processor.go
│   │   ├── file_validator.go
│   │   └── file_storage_adapter.go  # sharedDomain.FileStorageService adapter
│   ├── rendering/                   # Handlebars + Chrome PDF
│   ├── repositories/
│   │   ├── document_repository.go
│   │   ├── template_repository.go
│   │   ├── brand_settings_repository.go
│   │   └── file_repository.go      # (from files module)
│   ├── migration/                   # Storage migration tool (from files module)
│   └── cdn/                         # CDN integration (from files module)
└── interfaces/http/
    ├── document_handler.go
    ├── template_handler.go
    ├── brand_settings_handler.go
    ├── file_handler.go              # (from files module)
    ├── file_serving_handler.go      # (from files module)
    ├── secure_file_serving_handler.go
    ├── helpers.go
    └── routes.go                    # All routes unified
```

### What Gets Eliminated

| Component | Status | Reason |
|-----------|--------|--------|
| `internal/modules/files/` (entire package) | **Deleted** | Merged into documents |
| `cmd/api/bootstrap/modules/files.go` | **Deleted** | Merged into documents.go |
| `documents/application/interfaces/file_registration.go` | **Deleted** | No adapter needed |
| `documents/infrastructure/adapters/file_registrar_adapter.go` | **Deleted** | Direct service call |
| `documents/infrastructure/adapters/` directory | **Deleted** | No adapters remain |
| Cross-module ServiceRegistry lookup for `files.fileService` | **Deleted** | Single module |
| `FileRegistrarAdapter` pattern | **Deleted** | Direct dependency |

### Benefits of Merging

- **No adapter layer** — `DocumentGenerationService` directly calls `FileService` (same package)
- **Single bootstrap** — one module init, no cross-module `ServiceRegistry` lookups
- **Unified storage** — one `StorageService` interface, one set of S3/local implementations
- **Simpler testing** — no mock adapters needed for cross-module calls
- **Coherent domain** — "files" and "documents" are the same bounded context (files are uploaded, documents are generated — both are stored artifacts belonging to a tenant)
- **Single DB schema** — can unify under `documents_management` schema

### Risks and Mitigations

| Risk | Severity | Mitigation |
|------|----------|------------|
| Other modules depend on `FilesModule` getters | Medium | Phase 1.7 registers backward-compatible aliases in both ModuleRegistry and ServiceRegistry |
| Property module creates its own FileService | Medium | Import paths change but the pattern remains identical |
| Large diff touches many files | Medium | Phase 1 is a single atomic PR; use `gopls` rename for mechanical import changes |
| Frontend `/api/v1/files` calls break | Medium | Phase 1.8 serves both old and new paths; Phase 2 migrates frontend; Phase 3 removes old paths |
| `sharedDomain.FileStorageService` users break | Low | Interface stays in shared domain unchanged; only the adapter moves |
| CLI tools (`cmd/migrate`, `cmd/encrypt-documents`) break | Low | Mechanical import path change only |
