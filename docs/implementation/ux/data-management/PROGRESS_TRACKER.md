# Data Management UX — Progress Tracker

**Plan:** [`IMPLEMENTATION_PLAN.md`](./IMPLEMENTATION_PLAN.md)
**Constraint:** frontend-only (no backend change).
**Legend:** ☐ todo · ◐ in progress · ☑ done · ⤴ deferred (needs backend)

_Last updated: 2026-08-06_

---

## Phase 1 — Data Management screen (Imports tab)

| # | Task | Status | Notes |
|---|---|---|---|
| 1.1 | `dataManagement.*` i18n block (EN) | ☑ | `locales/enhanced/en/import.json` |
| 1.2 | `dataManagement.*` i18n block (FR) | ☑ | `locales/enhanced/fr/import.json` |
| 1.3 | `DataManagementView.vue` scaffold + header + `+ New import` | ☑ | matches mockup header |
| 1.4 | Tabs: Imports · Import history · Templates | ☑ | tab state + `?tab=` query sync |
| 1.5 | Dismissible "Import data safely" banner | ☑ | dismiss persists in-session |
| 1.6 | Import-type search box | ☑ | filters catalog client-side |
| 1.7 | Grouped catalog (Portfolio / Leasing / Financial history / Migration & Documents) | ☑ | cards match mockup; Financial history compact row + "Historical data" badge + "Dependencies will be checked" note |
| 1.8 | Card → launch `BulkImportWizard` pre-scoped to type | ☑ | `:initial-type` + `:allowed-types=[type]` |
| 1.9 | `+ New import` → wizard (full Select-Type) | ☑ | per mockup header button |
| 1.10 | Migrate card → `legacy_combo`; Bulk Documents → `documents` | ☑ | |
| 1.11 | Recent imports table (file/type/records/status/date/⋮) | ☑ | `fetchJobs`, status derivation incl. "Needs review" |
| 1.12 | Recent imports footer (rows-per-page + range + prev/next) | ☑ | |
| 1.13 | Route `/settings/data-management` (before bare `/settings`) | ☑ | `router/index.ts` |
| 1.14 | Sidebar nav entry (agency/PM Settings group) | ☑ | `StableEnhancedNavigation.vue` |
| 1.15 | `type-check` + `build` clean | ☑ | `vite build` passes (DataManagementView chunk emitted); `vue-tsc` has **pre-existing** project type-debt in untouched files (navigationStore, ownerFinancial, tax, router, etc.) — proven via stash that my files add 0 new errors |

## Phase 2 — Import history tab

| # | Task | Status | Notes |
|---|---|---|---|
| 2.1 | Full jobs table in History tab (status/type filter) | ☑ | reuses `fetchJobs` |
| 2.2 | Row detail modal (progress + dry-run preview) | ☑ | reuses `ImportProgress`/`ImportPreviewReport` |
| 2.3 | Client-side error-report CSV download | ☑ | `importApi.downloadErrors` (existing) |

## Phase 3 — Templates tab

| # | Task | Status | Notes |
|---|---|---|---|
| 3.1 | Templates list (per import type) | ☑ | `fetchTemplates` |
| 3.2 | Download template per type | ☑ | `downloadTemplate` |

## Phase 3b — New import flow (`DataImportFlow.vue`) — matches Image #16

| # | Task | Status | Notes |
|---|---|---|---|
| 3b.0 | Landing UI legibility fix (dark-mode bug) | ☑ | Tailwind defaults to `darkMode:'media'`; stripped 72 `dark:` variants from `DataManagementView` so it renders light like the mockup |
| 3b.1 | Full-panel modal: breadcrumb + title + type badge + 4-step stepper | ☑ | Upload · Validate & map · Review · Import |
| 3b.2 | Step 1 Upload — 2-column (dropzone + template/included-fields sidebar) | ☑ | reuses `FileUploader`; fields pulled live from `getTemplate` |
| 3b.3 | Step 2 Validate & map — `validate_only` (or `dry_run` for legacy) job + poll + results | ☑ | added `validateOnly` to `importApi`; legacy shows `ImportPreviewReport` |
| 3b.4 | Step 3 Review — summary + options + financial note | ☑ | skipDuplicates / continueOnError toggles |
| 3b.5 | Step 4 Import — real job + poll + `ImportProgress` | ☑ | emits `import-completed` → refreshes recent |
| 3b.6 | **Preserve legacy-combo options** (schedule mode + dry-run + fromDate) | ☑ | `LegacyComboOptionsPanel` shown in Review for `legacy_combo` (issue #2) |
| 3b.7 | **Preserve lease numbering confirm** | ☑ | `ImportConfirmNumbering` gated before import for lease types |
| 3b.8 | Type picker for `+ New import` (no preset type) | ☑ | catalog grid inside the modal |
| 3b.9 | Wire cards → `DataImportFlow` (replaces `BulkImportWizard` in DM) | ☑ | old wizard still used by Owners/Renters pages |
| 3b.10 | `type-check` (my files) + `vite build` | ☑ | clean; DataManagementView chunk emitted |

## Phase 4 — Entity-page cleanup (companion proposal)

| # | Task | Status | Notes |
|---|---|---|---|
| 4.1 | Remove permanent "Bulk Operations" + import commands from Owners | ☐ | route imports to Data Management |
| 4.2 | Same for Renters / other entity pages | ☐ | |
| 4.3 | Keep Export contextual on the table toolbar | ☐ | |

## Phase 5 — Guided migration polish

| # | Task | Status | Notes |
|---|---|---|---|
| 5.1 | Migration launches `legacy_combo` with dry-run preview + schedule options | ☑ | via `DataImportFlow` (isLegacy path) — dry-run preview in Validate step, `LegacyComboOptionsPanel` in Review |

## Polish round (post-review feedback)

| # | Item | Status | Notes |
|---|---|---|---|
| P.1 | Remove redundant `+ New import` (cards already are the entry points) | ☑ | button + `openNewImport` + `PlusIcon` removed; aligns with the original proposal's recommendation |
| P.2 | Financial-history cards un-crammed (full text, no truncation) | ☑ | 5-across → `sm:grid-cols-2 lg:grid-cols-3`, dropped `truncate` |
| P.3 | Modal preview overflow fixed | ☑ | added `min-w-0` to the upload grid item so `FileUploader`'s `overflow-x-auto` preview scrolls instead of stretching the modal; kept the preview (useful now that Validate is a no-op) |
| P.4 | "Validate & map" made a **no-op** (non-blocking) | ☑ | removed the `validate_only`/`dry_run` job + polling; step is now an informational panel; validation still happens during import. Revisit once backend validation latency is known. Also removes the double-upload. |
| P.5 | Templates tab polished | ☑ | only lists types with a real CSV template (drops legacy_combo + documents empty cards); no name truncation |
| P.6 | Remove repeated "Import →" text on cards | ☑ | whole card is already a button; replaced text with a subtle arrow (gray → primary on hover) + `aria-label="Import <type>"` for a11y |
| P.7 | Import history tab → Recent-Imports format (kebab + pagination) | ☑ | added `⋮` view-details column + rows-per-page/range/prev-next footer; filters reset to page 1 |
| P.8 | Remove "Recent imports" section from the Imports tab | ☑ | Import history tab is now the single job list; removed the section + its script (jobs/paging/loadRecent) |
| P.9 | Financial history: drop "Historical data" badge; add per-card descriptions | ☑ | switched to wide cards with descriptions aligned to the actual processors (invoices↔payment correlation, expenses↔auto-vendor, ZIP receipts, etc.); kept the "Dependencies will be checked" note |

## Recommendations on the import modal content (from #3)

| # | Recommendation | Status |
|---|---|---|
| R.1 | Mockup says "CSV or XLSX"; backend accepts **CSV only** (+ ZIP for documents). UI shows the true accepted format. Add XLSX (client-side parse → CSV, or backend) to match the mockup copy. | ☐ (backend/FE follow-up) |
| R.2 | "Validate & map": server has no column mapping. Fold the existing `FieldMapper` (tax_records) into this step, and add client-side header remap, when mapping is needed. | ☐ |
| R.3 | Validate + Import currently create **two** jobs (file uploaded twice). A backend "validate-then-commit same job" would remove the double upload. | ⤴ (backend) |
| R.4 | "Included fields" is pulled live from template metadata (first ~12 fields) rather than hard-coded. | ☑ |

## Deferred (need backend — do not fake)

| # | Item | Status |
|---|---|---|
| D.1 | Server-side column mapping ("Validate & Map") | ⤴ |
| D.2 | Resumable/checkpointed migration workspace | ⤴ |
| D.3 | Granular `data_management.*` permissions + richer conflict policy | ⤴ |
| D.4 | Distinct `completed_with_errors` / `ready` job statuses | ⤴ (derived on FE) |

## Cleanups / follow-ups

| # | Item | Status |
|---|---|---|
| C.1 | Unify the three import-type lists (`IMPORT_TYPES` / `importApi.EntityType` / wizard `allImportTypes`) | ☐ |
| C.2 | Remove `Navigation optimized (98/100)` debug string (companion proposal) | ☐ |
