# Data Management UX — Implementation Plan

**Status:** In progress
**Owner:** Frontend
**Proposal:** [`../../../proposals/ux/data-management/data-management-import-ux.md`](../../../proposals/ux/data-management/data-management-import-ux.md)
**Companion proposal:** [`../../../proposals/ux/general/entity-list-page-ux-modernization.md`](../../../proposals/ux/general/entity-list-page-ux-modernization.md)
**Constraint:** **Frontend-only.** The core Go backend does not change. We build strictly on the import HTTP API that already exists.
**Target screen:** the approved Data Management mockup (Imports tab — grouped catalog + recent imports).
**Date:** 2026-08-06

---

## Revision History

| Date | Change |
|---|---|
| 2026-08-06 | Initial plan + progress tracker. Scopes a frontend-only build of the centralized **Settings → Data Management** screen matching the approved mockup, reusing the existing `importApi`/`stores/import` + `BulkImportWizard`. Documents the backend gaps that force scope-downs (column mapping, resumable migration, granular permissions). |

---

## 1. Objective

Deliver a centralized **Data Management** screen under Settings that matches the approved mockup: a header with `+ New import`, three tabs (**Imports · Import history · Templates**), a dismissible "import data safely" banner, an import-type search, a **grouped import catalog** (Portfolio · Leasing · Financial history · Migration & Documents), and a **Recent imports** table with a paginated footer. Each catalog card launches the existing import wizard pre-scoped to its type; migration launches the guided (`legacy_combo`) flow.

## 2. Hard constraint: backend does not change

Everything is built on the **already-wired** `/api/v1/imports/*` API (plural). We ignore the dead legacy `/api/v1/import/*` (singular) handler.

| Need | Existing endpoint (no change) |
|---|---|
| Catalog metadata | `GET /imports/templates` |
| Create/upload job (async, 202) | `POST /imports/jobs` (multipart; `validate_only`/`dry_run` are form fields) |
| Job status | `GET /imports/jobs/:id` |
| Job report (row errors + dry-run preview) | `GET /imports/jobs/:id/report` |
| History list (filter status/type, paginated) | `GET /imports/jobs` |
| Cancel | `DELETE /imports/jobs/:id` |
| Templates list / meta / download | `GET /imports/templates[/:type[/download]]` |

Frontend adapters reused as-is: `src/services/importApi.ts`, `src/stores/import.ts`, `src/features/import/components/BulkImportWizard.vue`, `useBulkImportRealtime`.

## 3. Explicit scope-downs (backend gaps — do NOT fake these)

These proposal features exceed the current API and are **deferred** (would need backend):

1. **Server-side column mapping** ("Validate & **Map**"). The `FieldMapping` path is unwired dead code; processors assume template-exact headers. → v1 relies on template-conforming files; the existing `tax_records` `FieldMapper` is the only mapping surface. Optional later: client-side header rewrite before upload.
2. **Resumable / checkpointed migration workspace.** Migration is single-shot (`legacy_combo` async job / `POST /imports/migration` sync). → v1 ships a **guided wizard with dry-run** over the existing endpoints; no checkpoint/resume/reconcile stages.
3. **New granular permissions** (`data_management.*`) and **richer conflict policy** (update-allowed-fields / review-individually). → v1 gates visibility on existing roles; backend supports only `skip_duplicates` + `continue_on_error`.
4. **Distinct job statuses** (`completed_with_errors`, `ready`). → derived on the frontend from counts (`completed` + `failed_records > 0` → "Needs review").
5. **Downloadable server error file.** → generated client-side (already implemented in `importApi.downloadErrors`).

## 4. Deliverables

| # | Deliverable | Files |
|---|---|---|
| D1 | Data Management screen (Imports tab matching mockup) | `src/features/settings/views/DataManagementView.vue` (new) |
| D2 | Import history tab | reuse `stores/import.fetchJobs` inside D1 (or embed logic) |
| D3 | Templates tab | reuse `stores/import.fetchTemplates` + `downloadTemplate` inside D1 |
| D4 | Route | `/settings/data-management` in `src/router/index.ts` (before bare `/settings`) |
| D5 | Sidebar entry | `settings-data-management` link in `src/components/navigation/StableEnhancedNavigation.vue` (agency/PM Settings group) |
| D6 | i18n | `dataManagement.*` block in `src/locales/enhanced/{en,fr}/import.json` |
| D7 | Import-type catalog config | grouping map (Portfolio/Leasing/Financial/Migration) inside D1, sourced from a single unified type list |

## 5. Catalog → import-type mapping

| Group | Card | Import type (backend) | Card action |
|---|---|---|---|
| Portfolio | Owners | `owners` | Import → wizard |
| Portfolio | Properties & Units | `properties_with_units` | Import → wizard |
| Portfolio | Prospects | `prospects` | Import → wizard |
| Leasing | Leases & Renters | `lease_onboarding` | Import → wizard |
| Financial history | Invoices | `invoices` | Import → wizard |
| Financial history | Renter Payments | `renter_payments` | Import → wizard |
| Financial history | Owner Disbursements | `owner_disbursements` | Import → wizard |
| Financial history | Expenses | `expenses` | Import → wizard |
| Financial history | Tax Records | `tax_records` | Import → wizard |
| Migration & Documents | Migrate from another system | `legacy_combo` | Start migration → wizard (guided/dry-run) |
| Migration & Documents | Bulk Documents | `documents` | Import → wizard (ZIP) |

Cards launch `BulkImportWizard` with `:initial-type` + `:allowed-types="[type]"` (single type → wizard skips the Select-Type step). `+ New import` opens the wizard with **no** initial type (full Select-Type) to match the mockup's header button.

## 6. Status derivation (frontend)

| Backend job | Displayed status | Color |
|---|---|---|
| `completed`, `failed_records === 0` | Completed | green |
| `completed`, `failed_records > 0` | Needs review | amber |
| `failed` | Failed | red |
| `processing` / `validating` / `pending` | Processing / Validating / Pending | blue/gray |
| `cancelled` | Cancelled | gray |

## 7. Phasing

| Phase | Scope | Status |
|---|---|---|
| P1 | Data Management screen — **Imports tab** (banner, search, grouped catalog, recent imports + footer), route, nav, i18n, wire wizard | see tracker |
| P2 | **Import history** tab (all jobs, status/type filter, detail modal) | see tracker |
| P3 | **Templates** tab (list + download per type) | see tracker |
| P4 | Entity-page cleanup (remove permanent Bulk Operations / import commands from Owners/Renters; keep Export contextual) — belongs with the companion entity-list proposal | see tracker |
| P5 | Guided migration polish over `legacy_combo` (dry-run preview surfaced in the wizard) | see tracker |

## 8. Acceptance criteria (mapped from the proposal)

- **AC-03/AC-05** Data Management is the single import entry point; import types grouped Portfolio/Leasing/Financial history/Migration & Documents. → P1
- **AC-06** Choosing a type starts the wizard (single-type skips Select-Type); template download optional. → P1
- **AC-07/AC-08** Validation/preview available (dry-run) and errors downloadable (client-side). → P2/P5
- **AC-09** Import commits idempotent; durable status visible in history. → P2 (uses existing API)
- **AC-11** Migration uses the guided flow. → P5
- **AC-12** Tenant-from-JWT + RLS preserved (backend unchanged). → inherent
- **AC-13** All new strings EN/FR. → P1–P3
- **AC-14** Keyboard/focus/labelled controls/non-color-only status. → each phase

## 9. Risks / notes

- **Dry-run uploads the file twice** (preview then commit) unless the wizard holds the File in memory. Acceptable for target file sizes.
- **Three divergent import-type lists** (`IMPORT_TYPES`, `importApi.EntityType`, wizard `allImportTypes`) disagree on `prospects`/`invoices`. The catalog uses its own explicit config; unifying the three is a cleanup task (tracker).
- The nav's debug string `Navigation optimized (98/100)` (in `StableEnhancedNavigation.vue`) is flagged by the companion proposal for removal — out of scope here, tracked as a follow-up.
