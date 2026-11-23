# Unified Import UX Proposal

**Date**: 2026-02-16
**Status**: Draft - Awaiting Review
**Author**: Claude (AI-assisted)

## Problem Statement

The current import UI has grown organically to support 10 entity types (owners, properties, properties_with_units, prospects, renters, leases, lease_onboarding, tax_records, legacy_combo, and now documents). Several pain points have emerged:

1. **Format fragmentation**: 9 CSV-based imports share one flow, but the new ZIP document import requires a fundamentally different workflow (no CSV template, no column mapping, manifest-based).
2. **Crowded type selection**: 10 cards in a 2-column grid is overwhelming. Users must scan all options to find what they need.
3. **Conditional complexity**: The wizard already has special-case logic for tax_records (column mapping step) and would need more for documents (different file types, different validation, different preview).
4. **Inconsistent entry points**: The wizard is opened from various places (onboarding, sidebar, dashboard) with different `allowedTypes` filters, but there's no central "import hub."
5. **No progressive disclosure**: A first-time user importing 3 owners sees the same UI as a power user migrating an entire legacy system.

## Current Architecture

```
BulkImportWizard.vue (HeadlessUI Dialog, 5-step wizard)
  Step 1: Select Type (10 cards in a grid)
  Step 2: Download Template (CSV template download)
  Step 3: Upload File (CSV only - FileUploader.vue)
  Step 4: Map Columns (tax_records only - FieldMapper.vue)
  Step 5: Review & Import (summary + start)

FileUploader.vue: accepts only .csv files
importApi.ts: EntityType union does not include 'documents'
import.ts types: ImportType does not include 'documents'
```

All 10 types share the same linear wizard. ZIP import has no frontend support today.

### Processing Model

All imports through the BulkImportWizard use the **async V2 API** exclusively:

- `POST /api/v1/imports/jobs` returns **HTTP 202 Accepted** immediately
- Processing happens asynchronously via NATS event queue
- The wizard closes immediately after submission
- Real-time updates arrive via WebSocket (`useBulkImportRealtime.ts`)
- Toast notifications inform the user on completion or failure

This applies to **all** import types including ZIP documents. The backend synchronous endpoints (`/api/v1/imports/owners`, `/api/v1/imports/owners-properties`, etc.) exist but are **not used** by the wizard or Pinia store.

### Current Entry Points

The wizard is opened as a **contextual modal** from 6+ views, each pre-filtering to relevant types:

| View | `allowedTypes` prop | Context |
|------|---------------------|---------|
| `OwnerListView.vue` | `['owners']` | Owners list page |
| `PropertyList.vue` | `['properties', 'properties_with_units']` | Properties page |
| `RenterListView.vue` | `['renters']` | Renters page |
| `TaxNoticesView.vue` | `['tax_records']` | Tax notices page |
| `TaxDeclarationsView.vue` | `['tax_records']` | Tax declarations page |
| `PropertyTaxDashboardView.vue` | `['tax_records']` | Tax dashboard |

When `allowedTypes` has only one entry, the type selection step is automatically skipped. This contextual pattern is important: a user on the Owners page clicking "Import" already knows what they want. Any proposal must preserve this.

---

## Proposal A: Adaptive Wizard (Incremental Enhancement)

### Concept

Keep the existing modal wizard but make it format-aware. The wizard detects whether the selected import type is CSV-based or ZIP-based and adapts its steps, file validation, and preview accordingly.

### How It Works

```
Step 1: Select Type
  ├── CSV types (owners, properties, ...) → existing flow
  │     Step 2: Download Template
  │     Step 3: Upload CSV
  │     Step 4: Map Columns (tax only)
  │     Step 5: Review & Import
  │
  └── ZIP types (documents) → adapted flow
        Step 2: Download Sample ZIP  (manifest.csv template + folder structure)
        Step 3: Upload ZIP
        Step 4: Manifest Preview (show parsed manifest rows + file count)
        Step 5: Review & Import
```

### Key Changes

| Area | Change |
|------|--------|
| **BulkImportWizard.vue** | Add `isZipImport` computed based on `selectedType`. Conditionally render ZIP-specific steps. |
| **FileUploader.vue** | Accept new `acceptedFormats` prop (`.csv` or `.zip,.csv`). Show format-specific instructions. |
| **importApi.ts** | Add `'documents'` to `EntityType`. Handle ZIP upload (larger `maxFileSize`, different content type). |
| **import.ts types** | Add `'documents'` to `ImportType` union and `IMPORT_TYPES` array. |
| **Type selection grid** | Add "Documents (ZIP)" card with archive icon. Optionally group cards into "Data" and "Documents" sections with subtle headers. |
| **i18n** | Add `import.types.documents.*` keys in EN and FR. |

### Visual Layout (Type Selection)

```
┌─────────────────────────────────────────────────────┐
│  Bulk Import Wizard                             [X] │
│                                                     │
│  ① Select Type  ② Template  ③ Upload  ④ Review     │
│                                                     │
│  What would you like to import?                     │
│                                                     │
│  ── Data Import (CSV) ──────────────────────────    │
│  ┌──────────────┐  ┌──────────────┐                 │
│  │ 🏠 Owners    │  │ 🏢 Properties│                 │
│  └──────────────┘  └──────────────┘                 │
│  ┌──────────────┐  ┌──────────────┐                 │
│  │ 👥 Renters   │  │ 📄 Leases    │                 │
│  └──────────────┘  └──────────────┘                 │
│  ...more...                                         │
│                                                     │
│  ── Document Import (ZIP) ──────────────────────    │
│  ┌──────────────────────────────┐                   │
│  │ 📦 Bulk Documents            │                   │
│  │ Upload a ZIP with manifest   │                   │
│  └──────────────────────────────┘                   │
└─────────────────────────────────────────────────────┘
```

### Pros

- **Minimal effort**: ~2-3 days of work. Modifies existing components rather than replacing them.
- **Familiar UX**: Users who already know the wizard aren't disrupted.
- **Low risk**: Incremental change with no architectural rewrites.

### Cons

- **Growing complexity**: The wizard accumulates more conditional branches (CSV vs ZIP, tax mapping, etc.). Future import types (e.g., images, API sync) will add more.
- **Modal fatigue**: A 4-step wizard in a modal dialog isn't ideal for large file uploads (200MB ZIP). Users can't see other parts of the app.
- **10+ cards**: The type selection grid is still crowded even with section headers.
- **No reusable patterns**: Each new format requires more special-case code in the wizard.

### Effort Estimate

- Frontend: ~15-20 modified/new files
- Complexity: Low-Medium

---

## Proposal B: Import Hub with Categorized Workflows

### Concept

Replace the modal wizard with a **full-page Import Center** (`/imports`). Group import types into logical categories, each with a tailored workflow. The page serves as the single entry point for all imports, with the history view integrated alongside.

### How It Works

```
/imports (Import Center - full page)
  ├── Left sidebar: Category navigation
  │     • Data Import (CSV)
  │     • Document Import (ZIP)
  │     • System Migration
  │     • Import History
  │
  └── Main content: Selected category
        • Category description + available types
        • Inline workflow (no modal)
        • Progress and results shown in-page
```

### Categories

| Category | Types | Workflow |
|----------|-------|---------|
| **Data Import** | owners, properties, properties_with_units, prospects, renters, leases | Standard CSV: Template → Upload → Review → Import |
| **Document Import** | documents | ZIP: Instructions → Upload ZIP → Manifest Preview → Import |
| **System Migration** | legacy_combo, lease_onboarding, tax_records | Guided CSV: Template → Upload → Map/Configure → Review → Import |
| **Import History** | (all) | Searchable, filterable job list with detail panels |

### Key Changes

| Area | Change |
|------|--------|
| **New view** | `ImportCenterView.vue` - full-page layout with sidebar navigation and content area |
| **New components** | `DataImportFlow.vue`, `DocumentImportFlow.vue`, `MigrationImportFlow.vue` - each encapsulates a complete workflow |
| **FileUploader.vue** | Generalize to accept configurable file types. Add ZIP-specific preview (file count, manifest summary). |
| **Router** | Add `/imports` route (replaces `/import-history`). Keep `/onboarding/import` as redirect. |
| **importApi.ts** | Add `'documents'` support. Add manifest preview endpoint call. |
| **BulkImportWizard.vue** | Kept for backward compatibility (opens from other pages), delegates to Import Center. |

### Visual Layout

```
┌─────────────────────────────────────────────────────────────────┐
│  MAAGI  │  Dashboard  Imports  Properties  ...                  │
├─────────┼───────────────────────────────────────────────────────┤
│         │                                                       │
│  Import │  📊 Data Import                                       │
│  Center │                                                       │
│         │  Import your business data from CSV files.            │
│ ┌─────┐ │                                                       │
│ │ 📊  │ │  Select what to import:                               │
│ │Data │ │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐    │
│ │     │ │  │ Owners  │ │Properties│ │ Renters │ │ Leases  │    │
│ ├─────┤ │  └─────────┘ └─────────┘ └─────────┘ └─────────┘    │
│ │ 📦  │ │  ┌─────────┐ ┌─────────┐                             │
│ │Docs │ │  │Props+   │ │Prospects│                              │
│ │     │ │  │ Units   │ │         │                              │
│ ├─────┤ │  └─────────┘ └─────────┘                             │
│ │ 🔄  │ │                                                       │
│ │Migr.│ │  ─────────────────────────────────────                │
│ │     │ │                                                       │
│ ├─────┤ │  Upload Area (appears after type selection):          │
│ │ 📋  │ │  ┌─────────────────────────────────────┐              │
│ │Hist.│ │  │  Drop your CSV file here             │              │
│ └─────┘ │  │  or click to browse                  │              │
│         │  └─────────────────────────────────────┘              │
│         │                                                       │
└─────────┴───────────────────────────────────────────────────────┘
```

### Document Import Flow (when "Documents" category selected)

```
┌─────────────────────────────────────────────────────────────────┐
│         │  📦 Document Import                                   │
│         │                                                       │
│  ...    │  Upload a ZIP archive containing documents and a      │
│         │  manifest.csv that maps files to entities.            │
│         │                                                       │
│         │  ┌─ How it works ──────────────────────────────────┐  │
│         │  │ 1. Create a manifest.csv with columns:          │  │
│         │  │    file_name, entity_type, entity_id             │  │
│         │  │ 2. Place documents in a folder                   │  │
│         │  │ 3. ZIP everything together                       │  │
│         │  │ 4. Upload here                                   │  │
│         │  └─────────────────────────────────────────────────┘  │
│         │                                                       │
│         │  [Download Sample ZIP]  [Download Manifest Template]  │
│         │                                                       │
│         │  ┌─────────────────────────────────────────────────┐  │
│         │  │  Drop your ZIP file here (max 200MB)            │  │
│         │  │  .zip files only                                │  │
│         │  └─────────────────────────────────────────────────┘  │
│         │                                                       │
│         │  After upload:                                        │
│         │  ┌─ Manifest Preview ──────────────────────────────┐  │
│         │  │ 15 files found │ 3 entity types │ 14.2 MB       │  │
│         │  │                                                 │  │
│         │  │ file_name          entity_type  entity_id       │  │
│         │  │ docs/invoice1.pdf  property     PROP-001        │  │
│         │  │ docs/contract.pdf  lease        550e8400-...    │  │
│         │  │ docs/tax.pdf       owner        owner@mail.com  │  │
│         │  │ ... 12 more rows                                │  │
│         │  └─────────────────────────────────────────────────┘  │
│         │                                                       │
│         │                            [Cancel]  [Start Import]   │
└─────────┴───────────────────────────────────────────────────────┘
```

### Pros

- **Scalable**: New import types or formats slot into the right category without cluttering a single grid.
- **Better UX for documents**: Full-page layout gives room for ZIP instructions, manifest preview, and progress - not crammed into a modal.
- **Unified entry point**: `/imports` is discoverable from the main nav. History is co-located with the import action.
- **Separation of concerns**: Each workflow component (Data, Document, Migration) is self-contained with its own logic.
- **Room to grow**: Future imports (API sync, image galleries, Excel) get their own category.

### Cons

- **More effort**: ~5-7 days. New page, new components, route changes.
- **Navigation change**: Users familiar with the modal wizard need to adjust.
- **Backward compatibility**: Must keep the `BulkImportWizard` working for places that open it inline (or migrate those call sites).

### Effort Estimate

- Frontend: ~25-35 new/modified files
- Complexity: Medium

---

## Proposal C: Upload-First Smart Detection

### Concept

Invert the wizard flow. Instead of "pick a type, then upload," the user **uploads first** and the system **auto-detects** the import type. This creates a streamlined 3-step flow that works for both CSV and ZIP files.

### Entry Points (Dual Mode)

The wizard operates in two modes depending on how it's opened:

**1. Contextual mode** (opened from entity list pages):
When the user clicks "Import" on the Owners page, the type is already known. The wizard pre-sets `entityType='owners'` and the upload step shows "Drop your owners CSV here." Auto-detection is skipped entirely - Step 1 (Upload) flows directly to Step 3 (Review & Import). This preserves the current contextual behavior where `allowedTypes` has a single entry.

**2. Open mode** (opened from main nav, dashboard, or `/imports` route):
When the user opens the import wizard without context (e.g., sidebar "Import Data" button, or navigating to `/imports`), no type is pre-set. The upload step accepts any file (CSV or ZIP) and auto-detection kicks in at Step 2.

```
Entry: Contextual (from Owners page)         Entry: Open (from nav/dashboard)
  │                                             │
  │ type=owners (pre-set)                       │ type=null
  │                                             │
  Step 1: Upload CSV                            Step 1: Upload File (CSV or ZIP)
  │ (skip detection)                            │
  │                                             ├── CSV → auto-detect type
  Step 2: Review & Import                       │     Step 2: Confirm Type + Configure
                                                │     Step 3: Review & Import
                                                │
                                                └── ZIP → parse manifest
                                                      Step 2: Manifest Preview
                                                      Step 3: Review & Import
```

### How It Works (Open Mode)

```
Step 1: Upload File (CSV or ZIP - any format)
  │
  ├── CSV detected → parse headers → suggest entity type
  │     Step 2: Confirm Type + Configure
  │     Step 3: Review & Import
  │
  └── ZIP detected → validate archive → parse manifest
        Step 2: Manifest Preview + Confirm
        Step 3: Review & Import
```

### Detection Logic

```typescript
// File type detection
if (file.name.endsWith('.zip') || file.type === 'application/zip') {
  // ZIP path: validate structure, parse manifest
  const preview = await importApi.previewZip(file)
  // Show manifest summary, file count, entity types
} else if (file.name.endsWith('.csv') || file.type === 'text/csv') {
  // CSV path: parse headers, match against known templates
  const headers = await parseCSVHeaders(file)
  const suggestedType = await importApi.detectEntityType(headers)
  // Show suggested type with confidence, let user override
}
```

### Header-Based Type Detection

The backend already has template definitions for each entity type. A new endpoint compares uploaded CSV headers against all templates and returns ranked suggestions:

```json
POST /api/v1/imports/detect
Content-Type: multipart/form-data

Response:
{
  "suggestions": [
    { "entity_type": "owners", "confidence": 0.95, "matched_fields": 8, "total_fields": 10 },
    { "entity_type": "legacy_combo", "confidence": 0.72, "matched_fields": 15, "total_fields": 25 }
  ],
  "headers_found": ["email", "first_name", "last_name", "owner_type", "phone", ...],
  "total_rows": 150
}
```

### Visual Layout

```
┌─────────────────────────────────────────────────────┐
│  Import Data                                    [X] │
│                                                     │
│  ① Upload  ② Configure  ③ Import                   │
│                                                     │
│  ┌───────────────────────────────────────────────┐  │
│  │                                               │  │
│  │   Drop your file here                         │  │
│  │   CSV or ZIP supported                        │  │
│  │                                               │  │
│  │   [Browse Files]                              │  │
│  │                                               │  │
│  │   Supported:                                  │  │
│  │   • CSV - data imports (owners, properties,   │  │
│  │     renters, leases, tax records, etc.)       │  │
│  │   • ZIP - bulk document uploads with manifest │  │
│  │                                               │  │
│  └───────────────────────────────────────────────┘  │
│                                                     │
│  Need a template? [Download Templates]              │
│                                                     │
└─────────────────────────────────────────────────────┘
```

After CSV upload with auto-detection:

```
┌─────────────────────────────────────────────────────┐
│  Import Data                                    [X] │
│                                                     │
│  ① Upload ✓  ② Configure  ③ Import                 │
│                                                     │
│  📄 owners_export.csv (245 KB, 150 rows)           │
│                                                     │
│  We detected this as: Property Owners (95% match)   │
│                                                     │
│  ┌─ Detected Type ───────────────────────────────┐  │
│  │ ○ Property Owners        (95% - recommended)  │  │
│  │ ○ Legacy System Import   (72%)                │  │
│  │ ○ Other... (manually select)                  │  │
│  └───────────────────────────────────────────────┘  │
│                                                     │
│  Preview:                                           │
│  ┌───────────────────────────────────────────────┐  │
│  │ email          │ first_name │ last_name │ ... │  │
│  │ john@mail.com  │ John       │ Doe       │ ... │  │
│  │ jane@mail.com  │ Jane       │ Smith     │ ... │  │
│  └───────────────────────────────────────────────┘  │
│                                                     │
│                        [Back]  [Continue to Import]  │
└─────────────────────────────────────────────────────┘
```

### Key Changes

| Area | Change |
|------|--------|
| **BulkImportWizard.vue** | Rewrite to upload-first flow with 3 steps. Remove type selection as first step. |
| **FileUploader.vue** | Accept both `.csv` and `.zip`. Show format-specific feedback. |
| **New: importApi.detectEntityType()** | Backend endpoint to match CSV headers against templates. |
| **New: importApi.previewZip()** | Client-side or backend ZIP manifest preview. |
| **importApi.ts** | Add `'documents'` to EntityType. Add detection endpoint. |
| **Backend handler** | New `POST /api/v1/imports/detect` endpoint for header matching. |

### Pros

- **Simplest UX**: Users don't need to know what "entity type" means. Upload and go.
- **Format-agnostic**: CSV and ZIP are handled seamlessly. Adding Excel, JSON, or XML later is natural.
- **Fewer steps**: 3 steps instead of 4-5. Faster for power users.
- **Smart defaults**: Auto-detection reduces cognitive load and errors (no more uploading owners CSV with "properties" selected).

### Cons

- **Detection accuracy**: Auto-detection can fail for ambiguous files (e.g., legacy_combo vs lease_onboarding). Requires a fallback "manually select" option.
- **Backend work**: Requires a new `/detect` endpoint for header matching.
- **Template download**: Users must find the template download separately (moved to a link/button rather than a dedicated step).
- **Discoverability**: In open mode, new users may not know what formats are supported without the type selection grid showing them.
- **Dual-mode complexity**: The wizard must handle both contextual (type pre-set) and open (auto-detect) modes, adding branching logic.
- **Larger refactor**: Rewrites the wizard flow rather than extending it.

### Effort Estimate

- Frontend: ~20-30 modified/new files
- Backend: ~1 new endpoint
- Complexity: Medium-High

---

## Comparison Matrix

| Criteria | A: Adaptive Wizard | B: Import Hub | C: Upload-First |
|----------|-------------------|---------------|-----------------|
| **Dev effort** | Low (2-3 days) | Medium (5-7 days) | Medium-High (4-6 days) |
| **UX simplicity** | Fair | Good | Best |
| **Scalability** | Poor (more conditionals) | Best (categories) | Good (format-based) |
| **ZIP support quality** | Adequate (modal) | Best (full page) | Good (auto-detect) |
| **Backward compat** | Best (minimal change) | Fair (new page) | Fair (new flow) |
| **Future formats** | Hard (more branches) | Easy (new category) | Easy (new detector) |
| **Discoverability** | Good (explicit list) | Best (categories + nav) | Fair (implicit) |
| **Power users** | Neutral | Good | Best |
| **New users** | Good (guided) | Best (guided + space) | Fair (less guidance) |

## Recommendation

**For immediate ZIP support**: Start with **Proposal A** to unblock the documents feature quickly.

**For long-term**: Migrate to **Proposal B** as the number of import types and formats continues to grow. The full-page Import Center provides the best balance of discoverability, scalability, and UX quality.

A phased approach could look like:
1. **Phase 1** (now): Implement Proposal A to ship ZIP document imports
2. **Phase 2** (next sprint): Build the Import Center (Proposal B) and migrate all imports into it
3. **Phase 3** (future): Add smart detection from Proposal C as an enhancement within the Import Center
