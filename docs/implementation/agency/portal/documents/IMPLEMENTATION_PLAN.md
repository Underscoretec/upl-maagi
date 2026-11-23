# Merge Files + Documents Modules & Implement Proposal C (Simplified PDF API)

**Project**: Unified Document Management with Simplified API
**Branch**: `fix/agency-bugs`
**Start Date**: February 2026
**Status**: Backend Complete, Frontend Pending

---

## Context

The Files and Documents modules were tightly coupled — Documents imported Files' `StorageService`, `FileService`, `FileCategory`, and bridged them via a `FileRegistrarAdapter` + `ServiceRegistry` lookup. This created adapter boilerplate, cross-module bootstrap complexity, and an artificial domain boundary (both modules manage tenant storage artifacts).

Additionally, the original template-to-PDF workflow required 8 API calls for first-time setup. Proposal C simplifies this to 2-3 calls while keeping the proven Handlebars + Chrome PDF engine.

**Goals:**
1. Merge `internal/modules/files/` into `internal/modules/documents/`
2. Implement Proposal C simplified API (multipart upload, auto-publish, download URL in response, entity-driven generation)
3. Add proper NATS event-driven integration with outbox/inbox patterns
4. Frontend UI for template management and Proposal C workflows
5. Comprehensive testing at every phase

---

## Legend

- `[x]` Complete
- `[~]` In Progress
- `[ ]` Not Started
- `[!]` Blocked
- `[s]` Skipped

---

## Phase 1: Module Merge (Files -> Documents) — `[x]` Complete

### 1.1 Move Files source code — `[x]`

Moved all files from `internal/modules/files/` into `internal/modules/documents/files/` preserving the DDD subdirectory structure:

```
internal/modules/documents/files/
  domain/          <- File, FileCategory, FileType, repos
  application/
    interfaces/    <- StorageService
    services/      <- FileService, SecureFileService, EncryptedFileService
  infrastructure/
    storage/       <- S3, Local, MinIO, ImageProcessor, FileValidator
    repositories/  <- FileRepository (GORM)
    migration/     <- Storage migration tool
    cdn/           <- CDN manager
  presentation/
    handlers/      <- FileHandler, FileServingHandler, SecureFileServingHandler
    routes/        <- Route registration
```

### 1.2 Backward-compatibility aliases — `[x]` Created then Removed

Initially created alias packages at old paths for zero-breakage transition. All 18 consuming files were then migrated to canonical import paths and the alias directory was deleted.

### 1.3 Delete FileRegistrar adapter layer — `[x]`

- Deleted `internal/modules/documents/application/interfaces/file_registration.go`
- Deleted `internal/modules/documents/infrastructure/adapters/file_registrar_adapter.go`
- Updated `document_generation_service.go` to use `fileService` directly

### 1.4 Merge bootstrap — `[x]`

- `cmd/api/bootstrap/modules/documents.go` absorbed FilesModule startup logic
- `cmd/api/bootstrap/modules/files.go` converted to thin wrapper delegating to DocumentsModule
- Both `/api/v1/files/*` and `/api/v1/documents/*` routes served by the merged module

### 1.5 Update dependent modules — `[x]`

| File | Change |
|------|--------|
| `cmd/api/bootstrap/modules/import.go` | Import paths updated to `documents/files/` |
| `cmd/api/bootstrap/modules/invoice.go` | Import paths updated |
| `cmd/api/bootstrap/modules/files.go` | Delegates to DocumentsModule |
| `internal/modules/property/presentation/handlers/property_file_handler.go` | Import paths |
| `internal/modules/property/presentation/routes/property_file_routes.go` | Import paths |
| `internal/modules/import/infrastructure/processors/document_import_processor.go` | Import paths |
| `cmd/encrypt-documents/main.go` | Import paths |
| `cmd/migrate/main.go` | Import paths |

### 1.6 Verification — `[x]`

- [x] `go build ./cmd/api/...` compiles clean
- [x] All documents, import, invoice module tests pass
- [x] `/api/v1/files/*` routes still served (via merged module)

---

## Phase 2: Proposal C — Simplified API — `[x]` Complete

### 2.1 `POST /api/v1/documents/setup` endpoint — `[x]`

**File:** `internal/modules/documents/interfaces/http/setup_handler.go`

Accepts `multipart/form-data`:
- `template` (file, required) — HTML/HBS template content
- `document_type` (string, required) — e.g., "invoice", "lease"
- `name` (string, required) — template name
- `description` (string, optional)
- `category` (string, optional) — e.g., "rental"
- `supported_languages` (string, optional) — comma-separated, e.g., "fr,en"
- `branding` (string, optional) — JSON branding settings
- `set_default` (string, optional) — "true" to set as default
- `css` (string, optional) — separate CSS content

Handler flow:
1. Parse multipart form (32MB max)
2. Read template file content
3. Validate required fields (document_type, name)
4. Create template + initial version via `SetupTemplateHandler`
5. Auto-publish the version
6. Optionally set as default for document type
7. Return `{template_id, version_id, version_number}` with HTTP 201

**Command:** `internal/modules/documents/application/commands/setup_template_command.go`

### 2.2 `POST /api/v1/documents/templates/:id/rollback` endpoint — `[x]`

**File:** `internal/modules/documents/interfaces/http/template_handler.go` (RollbackTemplate method)

**Command:** `internal/modules/documents/application/commands/rollback_template_command.go`

Accepts optional JSON body: `{"target_version_id": "uuid"}`

Logic: find target version (default: last published before current), create new version copying its content, auto-publish.

### 2.3 Download URL in generate response — `[x]`

`GenerateDocument` and `RegenerateDocument` responses now include:
- `download_url` — pre-signed S3 URL (1 hour expiry)
- `download_url_expires_at` — ISO 8601 timestamp

### 2.4 Deprecation headers — `[s]` Skipped

Deferred to after frontend adopts new endpoints. Old endpoints still functional.

### 2.5 Tests — `[x]`

- `setup_handler_test.go` — 13 tests (auth, validation, multipart parsing, response structure)
- Rollback handler tested via template_handler tests

---

## Phase 3: Entity-Driven Generation — `[x]` Complete

### 3.1 Data assembler interface — `[x]`

**File:** `internal/modules/documents/application/services/data_assembler.go`

```go
type EntityRef struct { EntityType string; EntityID sharedDomain.ID }
type DataAssembler interface {
    AssembleData(ctx, ref, tenantID, options) (map[string]interface{}, error)
    SupportedEntityType() string
    SupportedDocumentTypes() []domain.DocumentType
}
type AssemblerRegistry struct { assemblers map[string]DataAssembler }
```

### 3.2 Invoice data assembler — `[x]`

**File:** `internal/modules/documents/application/services/assemblers/invoice_assembler.go`

Fetches invoice data from Financial module's `InvoiceService` and transforms into template data map matching Handlebars variables in `rental_invoice.hbs`. Handles `sharedDomain.Money` formatting with currency exponent.

### 3.3 Wire into generate flow — `[x]`

`document_generation_service.go` checks for `EntityRef` in request:
1. Parses entity ref string (format: `"type:uuid"`)
2. Looks up assembler from registry
3. Calls `AssembleData()` to get template data
4. Explicit `Data` fields override assembled ones

### 3.4 Bootstrap wiring — `[x]`

`cmd/api/bootstrap/modules/documents.go` wires assembler registry in `RegisterRoutes`:
```go
assemblerRegistry := documentsServices.NewAssemblerRegistry()
if invSvc, ok := bootstrap.GetTyped[*financialServices.InvoiceService](...); ok {
    assemblerRegistry.Register(assemblers.NewInvoiceAssembler(invSvc, app.Logger))
}
m.documentGenerationService.SetAssemblerRegistry(assemblerRegistry)
```

### 3.5 Tests — `[x]`

- `data_assembler_test.go` — 16 tests (EntityRef parsing, registry operations, edge cases)

---

## Phase 4: Event-Driven Integration — `[x]` Complete

### 4.1 Document-events NATS stream — `[x]`

**File:** `configs/events/event_streams.json`

Added `document-events` stream with subjects: `document.generated`, `document.sent`, `document.archived`, `template.published`

### 4.2 Domain events — `[x]`

**File:** `internal/modules/documents/domain/events.go`

6 event types with dual constructors (entity-based for aggregates, params-based for services):
- `DocumentCreatedEvent` / `DocumentGeneratedEvent` / `DocumentSentEvent` / `DocumentArchivedEvent`
- `TemplateCreatedEvent` / `TemplatePublishedEvent`

### 4.3 Event handlers with inbox idempotency — `[x]`

**File:** `internal/modules/documents/infrastructure/events/document_event_handlers.go`

4 handlers with `InboxStore.ProcessIdempotent()`:
- `DocumentGeneratedHandler` — handles `document.generated`
- `DocumentSentHandler` — handles `document.sent`
- `DocumentArchivedHandler` — handles `document.archived`
- `InvoiceCreatedDocumentHandler` — handles `invoice.created` (cross-module, future auto-PDF)

### 4.4 Bootstrap wiring — `[x]`

Event bus wired in `documents.go RegisterRoutes`:
```go
if eventBus := app.GetEventBus(); eventBus != nil {
    m.documentGenerationService.SetEventBus(eventBus)
    documentsEvents.RegisterDocumentEventHandlers(eventBus, app.Logger, app.InboxStore)
}
```

### 4.5 Tests — `[x]`

- `events_test.go` — 23 tests (all event constructors, payload integrity, dual constructor compatibility)
- `document_event_handlers_test.go` — 28 tests (handler registration, event type matching, interface compliance)

---

## Phase 5: Testing & Cleanup — `[x]` Complete (Backend)

### 5.1 Comprehensive test coverage — `[x]`

| Test Suite | Count | Status |
|-----------|-------|--------|
| Setup + Rollback HTTP handlers | 13 | PASS |
| Domain events (constructors, payload) | 23 | PASS |
| Event handlers (registration, interface) | 28 | PASS |
| Data assembler + EntityRef parsing | 16 | PASS |
| File alias backward compatibility | 23 | PASS (aliases now removed) |

### 5.2 Remove backward-compatibility aliases — `[x]`

- All 18 consuming files updated to canonical `documents/files/` import paths
- `internal/modules/files/` directory deleted entirely
- All binaries compile, all tests pass

### 5.3 Remove deprecated endpoints — `[ ]` Deferred

Old endpoints remain active until frontend migrates to Proposal C:
- `POST /templates` (JSON body) — use `POST /documents/setup` instead
- `POST /templates/:id/versions/:versionId/publish` — auto-publish in `setup`
- `POST /templates/:id/set-default` — `set_default=true` in `setup`

---

## Phase 6: Frontend UI Implementation — `[ ]` Not Started

This phase adds frontend support for the Proposal C simplified API and improves the template management experience.

### Current Frontend State

**Existing Components:**

| Component | Location | Status |
|-----------|----------|--------|
| `EntityDocumentBrowser.vue` | `features/documents/components/` | Working — browse/preview/delete entity files |
| `FilePreviewModal.vue` | `features/documents/components/` | Working — PDF/image preview |
| `DocumentsHubView.vue` | `features/documents/views/` | Working — hub page for all documents |
| `useEntityDocuments.ts` | `features/documents/composables/` | Working — fetch/filter/sort/download |
| `entityFileApi.ts` | `services/` | Working — CRUD for entity files |
| `documentTemplatesApi.ts` | `services/` | Partial — missing Proposal C methods |
| `DocumentTemplatesCard.vue` | `components/configuration/` | Disabled — API calls commented out |
| `TenantTemplatesView.vue` | `features/tenants/views/` | Exists — category tabs + template grid |
| `CreateTemplateModal.vue` | `features/tenants/components/` | Exists — JSON-based template creation |
| `TemplatePreviewModal.vue` | `features/tenants/components/` | Exists — template preview |
| `documentService.ts` | `services/` | Legacy — property-specific document CRUD |

**Known Issues:**
- `DocumentTemplatesCard.vue` has API calls disabled (debugging logout issue)
- Route name mismatch: card navigates to `'templates'` but route is `'tenant-templates'`
- `CreateTemplateModal.vue` uses JSON body, not multipart upload (old API)
- No UI for template rollback
- No UI for entity-driven generation (`entity_ref` parameter)
- Two parallel document services (`documentService.ts` legacy vs `entityFileApi.ts` unified)

### 6.1 Update `documentTemplatesApi.ts` — `[ ]`

Add Proposal C API methods to the existing service:

```typescript
// New types
interface SetupTemplatePayload {
  template: File           // .hbs or .html file
  document_type: string    // "invoice" | "lease" | "receipt" | ...
  name: string
  description?: string
  category?: string
  supported_languages?: string  // "en,fr"
  branding?: string             // JSON string
  set_default?: boolean
  css?: string
}

interface SetupTemplateResponse {
  template_id: string
  version_id: string
  version_number: number
}

interface RollbackTemplatePayload {
  target_version_id?: string  // Optional: specific version to rollback to
}

interface RollbackTemplateResponse {
  version_id: string
  version_number: number
}

// New methods
async setupTemplate(payload: SetupTemplatePayload): Promise<SetupTemplateResponse>
async rollbackTemplate(templateId: string, payload?: RollbackTemplatePayload): Promise<RollbackTemplateResponse>
```

The `setupTemplate` method must send `multipart/form-data` (not JSON):
```typescript
async setupTemplate(payload: SetupTemplatePayload): Promise<SetupTemplateResponse> {
  const formData = new FormData()
  formData.append('template', payload.template)
  formData.append('document_type', payload.document_type)
  formData.append('name', payload.name)
  if (payload.description) formData.append('description', payload.description)
  if (payload.category) formData.append('category', payload.category)
  if (payload.supported_languages) formData.append('supported_languages', payload.supported_languages)
  if (payload.branding) formData.append('branding', payload.branding)
  if (payload.set_default) formData.append('set_default', 'true')
  if (payload.css) formData.append('css', payload.css)

  const { data } = await apiClient.post('/documents/setup', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  })
  return data.data
}
```

**File:** `frontend/maagi-ui/src/services/documentTemplatesApi.ts`

### 6.2 Add i18n translations — `[ ]`

Add template management keys to both language files:

**Files:**
- `frontend/maagi-ui/src/locales/enhanced/en/documents.json`
- `frontend/maagi-ui/src/locales/enhanced/fr/documents.json`

```json
{
  "templates": {
    "title": "Document Templates",
    "setup": {
      "title": "Upload Template",
      "description": "Upload an HTML/Handlebars template file to create or update a document template",
      "file_label": "Template File (.html, .hbs)",
      "document_type_label": "Document Type",
      "name_label": "Template Name",
      "description_label": "Description",
      "category_label": "Category",
      "languages_label": "Supported Languages",
      "set_default_label": "Set as default for this document type",
      "css_label": "Custom CSS (optional)",
      "submit": "Upload & Publish",
      "success": "Template uploaded and published successfully",
      "error": "Failed to upload template"
    },
    "rollback": {
      "title": "Rollback Template",
      "description": "Revert this template to a previous version",
      "confirm": "Are you sure you want to rollback to version {version}?",
      "success": "Template rolled back to version {version}",
      "error": "Failed to rollback template"
    },
    "list": {
      "empty": "No templates found",
      "create_first": "Upload your first template to get started",
      "search_placeholder": "Search templates...",
      "filter_type": "Filter by type",
      "all_types": "All types",
      "columns": {
        "name": "Name",
        "type": "Document Type",
        "version": "Version",
        "status": "Status",
        "updated": "Last Updated",
        "actions": "Actions"
      }
    },
    "actions": {
      "upload": "Upload Template",
      "rollback": "Rollback",
      "preview": "Preview",
      "clone": "Clone",
      "delete": "Delete",
      "set_default": "Set as Default",
      "view_versions": "View Versions"
    },
    "status": {
      "published": "Published",
      "draft": "Draft",
      "default": "Default"
    }
  }
}
```

### 6.3 `useTemplateManagement` composable — `[ ]`

Create a composable encapsulating template management state and operations.

**File:** `frontend/maagi-ui/src/features/documents/composables/useTemplateManagement.ts`

**Reactive state:**
- `templates: Ref<DocumentTemplate[]>` — list of templates
- `isLoading: Ref<boolean>` — loading state
- `error: Ref<string | null>` — error message
- `selectedTemplate: Ref<DocumentTemplate | null>` — currently selected
- `filterType: Ref<string>` — document type filter
- `searchQuery: Ref<string>` — search text

**Methods:**
- `fetchTemplates()` — load templates with current filters
- `setupTemplate(payload)` — upload via Proposal C endpoint
- `rollbackTemplate(templateId, targetVersionId?)` — rollback to previous version
- `deleteTemplate(templateId)` — delete with confirmation
- `cloneTemplate(templateId, newName)` — clone template
- `previewTemplate(templateId)` — fetch preview HTML

**Computed:**
- `filteredTemplates` — templates filtered by type and search query
- `documentTypes` — unique document types from loaded templates

### 6.4 `TemplateSetupModal.vue` component — `[ ]`

Multipart upload form for `POST /documents/setup`.

**File:** `frontend/maagi-ui/src/features/documents/components/TemplateSetupModal.vue`

**Props:**
- `open: boolean` — modal visibility
- `existingTemplate?: DocumentTemplate` — for re-uploading (pre-fills name/type)

**Emits:**
- `close` — modal dismissed
- `success(result: SetupTemplateResponse)` — template created/updated

**Form fields:**
1. **File upload** — drag-and-drop zone accepting `.html`, `.hbs` files (required)
2. **Document type** — select dropdown with options: `invoice`, `lease`, `receipt`, `contract`, `notice`, `report`, `letter`, `custom` (required)
3. **Template name** — text input (required)
4. **Description** — textarea (optional)
5. **Category** — text input (optional, e.g., "rental", "financial")
6. **Supported languages** — checkbox group: English, French (default: both)
7. **Set as default** — toggle switch (default: false)
8. **CSS content** — code editor or textarea with monospace font (optional, collapsible)

**Behavior:**
- Validates required fields before submit
- Shows file info (name, size) after selection
- Submit button shows loading spinner during upload
- Success toast + close modal on success
- Error toast with message on failure
- ARIA labels on all form controls (WCAG 2.1 AA)

**Design:** Follow existing modal patterns from `CreateTemplateModal.vue` — Tailwind card with backdrop, header/body/footer sections.

### 6.5 `TemplateRollbackDialog.vue` component — `[ ]`

Confirmation dialog for template rollback.

**File:** `frontend/maagi-ui/src/features/documents/components/TemplateRollbackDialog.vue`

**Props:**
- `open: boolean`
- `template: DocumentTemplate`
- `versions: TemplateVersion[]` — available versions to rollback to

**Emits:**
- `close`
- `confirm(targetVersionId?: string)`

**Layout:**
- Warning icon + "Rollback Template" heading
- Template name and current version displayed
- Optional version selector (dropdown of previous versions)
- "This will create a new version based on the selected version" info text
- Cancel + Confirm buttons

### 6.6 `TemplateVersionHistory.vue` component — `[ ]`

Display version history for a template with rollback actions.

**File:** `frontend/maagi-ui/src/features/documents/components/TemplateVersionHistory.vue`

**Props:**
- `templateId: string`
- `tenantId: string`

**Features:**
- Timeline view of template versions (version number, date, published status, author)
- "Rollback to this version" button on each non-current version
- Current version highlighted with badge
- Expandable to show version diff (HTML content preview)

### 6.7 `TemplateManagementView.vue` — `[ ]`

Full-page view for managing document templates.

**File:** `frontend/maagi-ui/src/features/documents/views/TemplateManagementView.vue`

**Layout:**
```
+----------------------------------------------------------+
| Document Templates                    [Upload Template]   |
+----------------------------------------------------------+
| [All Types v] [Search...                    ] [Refresh]   |
+----------------------------------------------------------+
| Name          | Type     | Version | Status  | Actions   |
|---------------|----------|---------|---------|-----------|
| Invoice v3    | invoice  | 3       | Default | [...] |
| Lease Std     | lease    | 1       | Pub     | [...] |
| Receipt       | receipt  | 2       | Pub     | [...] |
+----------------------------------------------------------+
| Showing 3 of 3 templates                                  |
+----------------------------------------------------------+
```

**Features:**
- Table view (desktop) / card view (mobile)
- Filter by document type dropdown
- Search by template name
- Actions dropdown per row: Preview, Clone, Upload New Version, Rollback, Set Default, Delete
- "Upload Template" button opens `TemplateSetupModal`
- Click template name to expand inline with version history
- Empty state with illustration + "Upload your first template" CTA
- Uses `useTemplateManagement` composable for all state

**Permissions:**
- Visible to: `AGENCY_DASHBOARD`, `ADMIN_DASHBOARD`, `PROPERTY_DASHBOARD`
- Upload/delete requires: `documents:write` permission
- View requires: `documents:read` permission

### 6.8 Register routes — `[ ]`

**File:** `frontend/maagi-ui/src/router/index.ts`

Add template management route:
```typescript
{
  path: '/documents/templates',
  name: 'document-templates',
  component: () => import('@/features/documents/views/TemplateManagementView.vue'),
  meta: {
    requiresAuth: true,
    permission: 'documents:read',
    title: 'Document Templates',
    breadcrumbs: [
      { label: 'Documents', to: '/documents-hub' },
      { label: 'Templates' }
    ]
  }
}
```

Fix `DocumentTemplatesCard.vue` navigation:
- Change `router.push({ name: 'templates' })` to `router.push({ name: 'document-templates' })`
- Re-enable the disabled API calls

### 6.9 Navigation updates — `[ ]`

Add "Templates" link to document-related navigation sections:

**Agency Dashboard sidebar:**
- Under "Documents" section: add "Templates" link → `/documents/templates`

**Configuration page:**
- Fix `DocumentTemplatesCard.vue` "Manage Templates" link
- Re-enable template count API calls

### 6.10 Entity-driven generation UI — `[ ]`

Update the document generation flow to support `entity_ref`:

**Where:** Invoice detail view, lease detail view, or any entity detail that can generate documents.

**Pattern:** Add "Generate Document" button that:
1. Opens a dialog to select template (filtered by document type)
2. Pre-fills `entity_ref` from the current entity context (e.g., `"invoice:uuid"`)
3. Calls `POST /documents/generate` with `entity_ref` field
4. Shows success with download URL link

This is a progressive enhancement — works alongside the existing manual data approach.

### 6.11 Unit tests — `[ ]`

**Test files to create:**

| Test File | Coverage |
|-----------|----------|
| `documentTemplatesApi.spec.ts` | `setupTemplate()` multipart, `rollbackTemplate()` |
| `useTemplateManagement.spec.ts` | Composable state, CRUD operations, filtering |
| `TemplateSetupModal.spec.ts` | Form validation, file upload, success/error states |
| `TemplateRollbackDialog.spec.ts` | Confirmation, version selection |
| `TemplateManagementView.spec.ts` | Table rendering, filtering, empty state |

**Pattern:** Vitest + Vue Test Utils, mock API calls, assert DOM structure.

### 6.12 Verification — `[ ]`

- [ ] `npm run type-check` — no new TypeScript errors
- [ ] `npm run build` — Vite build passes
- [ ] `npm run test:unit` — all new + existing tests pass
- [ ] Manual: upload template via UI → verify in template list
- [ ] Manual: generate document → verify download_url in response
- [ ] Manual: rollback template → verify new version created
- [ ] Manual: navigate from Documents Hub → Templates → Upload → Generate → Download
- [ ] Accessibility: keyboard navigation, screen reader labels

---

## API Reference (Proposal C Endpoints)

### Template Setup

```
POST /api/v1/documents/setup
Content-Type: multipart/form-data

Fields:
  template           (file, required)   HTML/Handlebars template file
  document_type      (string, required) "invoice" | "lease" | "receipt" | ...
  name               (string, required) Template name
  description        (string, optional) Description
  category           (string, optional) Category label
  supported_languages (string, optional) "en,fr" (default: "en,fr")
  branding           (string, optional) JSON branding settings
  set_default        (string, optional) "true" | "false"
  css                (string, optional) CSS content

Response: 201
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

### Template Rollback

```
POST /api/v1/documents/templates/:id/rollback
Content-Type: application/json (optional body)

Body (optional):
{
  "target_version_id": "uuid"  // Specific version; omit for "last published"
}

Response: 200
{
  "status": "success",
  "message": "Template rolled back successfully",
  "data": {
    "version_id": "uuid",
    "version_number": 4
  }
}
```

### Generate Document (with entity_ref)

```
POST /api/v1/documents/generate
Content-Type: application/json

{
  "document_type": "invoice",
  "title": "Invoice #2026-001",
  "language": "en",
  "entity_ref": "invoice:550e8400-e29b-41d4-a716-446655440099",
  "data": { "custom_note": "Thank you!" }
}

Response: 201
{
  "status": "success",
  "message": "Document generated successfully",
  "data": {
    "document_id": "uuid",
    "document_number": "INV-2026-001",
    "pdf_path": "s3://...",
    "download_url": "https://s3.../presigned?...",
    "download_url_expires_at": "2026-02-18T22:00:00Z"
  }
}
```

---

## Key Files Reference

### Backend (Complete)

| File | Phase | Status |
|------|-------|--------|
| `internal/modules/documents/files/` | 1 | Canonical file module location |
| `cmd/api/bootstrap/modules/documents.go` | 1-4 | Merged bootstrap with events + assemblers |
| `cmd/api/bootstrap/modules/files.go` | 1 | Thin wrapper delegating to Documents |
| `internal/modules/documents/application/services/document_generation_service.go` | 1-4 | Direct file service + events + assemblers |
| `internal/modules/documents/interfaces/http/setup_handler.go` | 2 | Multipart template upload |
| `internal/modules/documents/interfaces/http/document_handler.go` | 2-3 | download_url + entity_ref |
| `internal/modules/documents/interfaces/http/template_handler.go` | 2 | RollbackTemplate method |
| `internal/modules/documents/application/services/data_assembler.go` | 3 | Assembler interface + registry |
| `internal/modules/documents/application/services/assemblers/invoice_assembler.go` | 3 | Invoice data assembly |
| `internal/modules/documents/domain/events.go` | 4 | 6 event types, dual constructors |
| `internal/modules/documents/infrastructure/events/document_event_handlers.go` | 4 | 4 handlers with inbox idempotency |
| `configs/events/event_streams.json` | 4 | document-events NATS stream |

### Frontend (Pending)

| File | Phase | Status |
|------|-------|--------|
| `frontend/maagi-ui/src/services/documentTemplatesApi.ts` | 6.1 | Needs `setupTemplate`, `rollbackTemplate` |
| `frontend/maagi-ui/src/locales/enhanced/en/documents.json` | 6.2 | Needs template management keys |
| `frontend/maagi-ui/src/locales/enhanced/fr/documents.json` | 6.2 | Needs French translations |
| `frontend/maagi-ui/src/features/documents/composables/useTemplateManagement.ts` | 6.3 | New composable |
| `frontend/maagi-ui/src/features/documents/components/TemplateSetupModal.vue` | 6.4 | New — multipart upload form |
| `frontend/maagi-ui/src/features/documents/components/TemplateRollbackDialog.vue` | 6.5 | New — rollback confirmation |
| `frontend/maagi-ui/src/features/documents/components/TemplateVersionHistory.vue` | 6.6 | New — version timeline |
| `frontend/maagi-ui/src/features/documents/views/TemplateManagementView.vue` | 6.7 | New — full template management page |
| `frontend/maagi-ui/src/router/index.ts` | 6.8 | Add `/documents/templates` route |
| `frontend/maagi-ui/src/components/configuration/DocumentTemplatesCard.vue` | 6.9 | Fix route + re-enable API |

---

## Database Impact

**No migrations required.** The module merge is purely a Go code reorganization:
- `files.files` table stays in `files` PostgreSQL schema
- `documents_management.*` tables stay in `documents_management` schema
- No foreign key relationships between the two schemas
- RLS policies unchanged

---

## Risks & Mitigations

| Risk | Mitigation |
|------|------------|
| Import cycles after merge | Files sub-packages never import documents domain. `file_category_mapping.go` stays in documents. |
| Module startup order | Documents takes Priority 5 (was Files'). Import/Rental/Invoice all start later. |
| Frontend breakage | `/api/v1/files/*` routes stay active. Old template endpoints preserved alongside new ones. |
| DB schema | No migration needed. Each schema stays independent. |
| Template upload size | 32MB multipart limit. Large templates should be split into HTML + separate CSS. |
| Rollback to bad version | Rollback creates a NEW version (never overwrites). Original versions preserved. |
