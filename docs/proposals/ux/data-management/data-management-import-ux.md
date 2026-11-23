# Owners & Data Management — UX Modernization & Implementation Proposal

**Status:** Recommended implementation baseline
**Audience:** Product, Design, Frontend, Backend, QA
**Companion to:** [`../general/entity-list-page-ux-modernization.md`](../general/entity-list-page-ux-modernization.md) (the entity-list page shell this plugs into)
**Related shipped backend:** [`../../agency/bulk-import/legacy-migration/renter-payments-import.md`](../../agency/bulk-import/legacy-migration/renter-payments-import.md), [`../../agency/financial/invoice/08-legacy-invoice-import.md`](../../agency/financial/invoice/08-legacy-invoice-import.md)
**Scope:** Owners UI + shared data-management patterns
**Date:** 2026-08-06

---

## Revision History

| Date | Change |
|---|---|
| 2026-08-06 | Initial version, converted from the design handoff PDF (`MAAGI_Data_Management_UX_Implementation_Proposal.pdf`, 16 pp). Specifies centralizing all imports/migration under **Settings → Data Management**, removing import commands from entity pages, keeping export contextual, and making true bulk actions **selection-driven**. Grounded against the shipped import framework (the `BulkImportWizard`, the 12 import processors, tenant-from-JWT + PostgreSQL RLS, Temporal for long jobs). |

---

> **Core decision.** Entity pages manage entities; **Data Management** owns imports and migration; **selected rows** reveal bulk actions.

---

## Executive summary

The current Owners experience combines unrelated concepts under a permanent **"Bulk Operations"** control. That menu contains import/export commands, while **"Import Owners"** opens a *system-wide* wizard covering portfolio, leasing, financial history, legacy migration, and document ingestion. This creates a misleading information architecture and makes the import experience hard to discover, explain, secure, and scale.

> **Recommendation.** Centralize all imports under **Settings → Data Management**. Remove import commands from Owners, Properties, Renters, and other entity pages. Keep **export contextual** (on the table). Make **true bulk actions selection-driven**.

### Decisions to implement

| Decision | Implementation |
|---|---|
| Entity-page actions | Keep the primary create action and contextual export. Remove the permanent *Bulk Operations* control and all import commands. |
| Bulk changes | Reveal a contextual toolbar **only when one or more table rows are selected**. |
| Imports | Use **one Data Management destination** for all import types, templates, validation, history, and permissions. |
| Import type selection | The user chooses the dataset from the Data Management page; the wizard **starts at Upload**. |
| Templates | Make template download **optional** on Upload and maintain a separate **Templates** tab. |
| Legacy migration | Treat whole-system migration as a **guided workflow**, not another flat import type. |
| Historical finance | Apply dependency checks, validation, duplicate protection, preview, and **elevated permissions**. |

### Success measures

A successful implementation reduces menu ambiguity, shortens the common owner workflow, gives administrators **one auditable import surface**, prevents accidental financial/history ingestion, and establishes reusable interaction patterns for Owners, Properties, Renters, Leases, Prospects, and future list pages.

---

## Current-state findings

The issues are **structural rather than purely visual**. Today the Owners page exposes page-level import/export commands labeled *Bulk Operations*, and "Import Owners" launches an application-wide type-selection modal.

| Finding | Impact | Recommendation |
|---|---|---|
| "Bulk Operations" is misnamed | Users can't predict whether the command acts on selected rows or the whole dataset | Reserve "bulk" for **selected records only** |
| "Import Owners" is not owner-scoped | It opens choices spanning the entire PMS | Move the capability to global **Data Management** |
| Export formats are separate commands | The menu grows as formats/capabilities expand | Use **one Export action** with a downstream format choice |
| Page controls compete for attention | Create, bulk, import/export, filters, and page size share one horizontal band | Separate primary action, filters, table actions, and pagination (see the companion page-shell proposal) |

### Why the current import wizard does not scale

The `BulkImportWizard` opens on a **Select Type** step whose card grid covers Owners, Properties, Properties-with-Units, Prospects, Leases-with-Renters, Legacy System Import, Invoices, Renter Payments, Owner Disbursements, Tax Records, Expenses, and Bulk Documents — and requires scrolling. That step is doing the job of an **application-level navigation page**: it gives every import equal weight and mixes low-risk master data with higher-risk historical financial records. "Download Template" is also presented as a **mandatory** wizard step even when the user already has a conforming file, and the current stepper does not expose an explicit **validation/mapping** stage, which is essential for migration-quality imports.

---

## Target information architecture

> **Rule of context.** Looking at Owners means *managing Owners*. Selecting Owners means *changing those selected Owners*. Migrating agency data means going to *Data Management*.

| User intent | Surface | Action pattern |
|---|---|---|
| Create or inspect an owner | Owners | `+ Add Owner`; row click or row menu |
| Change several existing owners | Owners table selection | Contextual selection toolbar |
| Export owners | Owners table toolbar | `Export →` choose current view / selection / format |
| Import owners | Settings → Data Management | Portfolio → Owners → Import |
| Import other entities / history | Settings → Data Management | Choose the correct grouped import type |
| Migrate an existing PMS | Data Management → Migration | Dedicated guided migration workflow |

### Recommended navigation

Place **Data Management under Settings**, because the capability is administrative, cross-domain, audit-sensitive, and used mainly during onboarding, migration, reconciliation, or exceptional maintenance. If field research later shows it is a frequent operational task, the navigation can expose a **shortcut** without creating a second implementation path.

### Shared entity-page action model

| Action type | Where it lives | Example |
|---|---|---|
| Primary create | Page header | `+ Add Owner`, `+ Add Property` |
| Dataset export | Table toolbar | Export the current filtered view or explicit selection |
| Bulk mutation | Selection toolbar | Activate, deactivate, assign group |
| Import / migration | Settings → Data Management | Choose Owners, Properties & Units, financial history, etc. |

This model should become a **shared convention** for all MAAGI entity-list screens so users don't relearn where create, export, bulk-change, and import actions live.

---

## Owners page — target experience

A modern, **table-first** layout: compact header, compact KPIs, filters separated from pagination, row-click details, and a single row `⋮` menu. The full visual/interaction spec for the page shell is in the companion [`entity-list-page-ux-modernization.md`](../general/entity-list-page-ux-modernization.md); the requirements that specifically concern this proposal:

| Area | Requirement |
|---|---|
| Header | Show the Owners title/subtitle and `+ Add Owner` as the only dominant action. No page-level import/bulk button. |
| Export | Expose **Export in the table toolbar**. Default scope follows the filtered dataset; **explicitly label** selection scope when rows are selected. |
| Row actions | Prefer row click for details and a single kebab menu for secondary actions; do not rely on tiny eye/edit icons. |
| Bulk | No permanent *Bulk Operations* button — bulk actions are selection-driven (below). |

### Selection-driven bulk behavior

No permanent *Bulk Operations* button is shown. Selecting **at least one row** replaces the normal result toolbar with a **selection toolbar**. The toolbar preserves selection while the user changes a compatible action and clearly distinguishes **"selected rows"** from **"all filtered rows."**

| State | Toolbar example |
|---|---|
| No selection | `95 owners · Export · Sort · View` |
| 1 selected | `1 owner selected · Activate/Deactivate · Assign group · More` |
| Multiple selected | `5 owners selected · Activate/Deactivate · Assign group · More` |
| All page selected | `50 selected · Offer "Select all 95 matching owners"` — only if the backend supports that scope safely |

### Bulk-action safety and feedback

| Case | Required behavior |
|---|---|
| Destructive or status-changing action | Show the affected count and **require confirmation** when the action is difficult to reverse. |
| Mixed eligibility | Disable impossible actions, or explain that only eligible selected records will be affected, before confirmation. |
| Partial failure | Return a summary of succeeded/failed records and preserve a downloadable error-detail path. |
| Selection scope | Always state whether the action targets selected rows, the current page, or all filtered matches. |
| Completion | Clear selection only after success is acknowledged; refresh affected rows **without losing the current filters**. |

---

## Data Management — target experience

The Data Management page **replaces the type-selection modal** with a persistent, searchable, **grouped** surface. Import history and templates become **first-class destinations** (tabs) rather than steps hidden inside an import.

```
Settings ▸ Data Management            Imports | Import history | Templates
──────────────────────────────────────────────────────────────────────────
ⓘ Import data safely — files are validated before anything is added to MAAGI.   ✕
[🔍 Find an import type…]
PORTFOLIO
  ▸ Owners  (Import →)     ▸ Properties & Units (Import →)   ▸ Prospects (Import →)
LEASING
  ▸ Leases & Renters (Import →)
FINANCIAL HISTORY   (Historical data — dependencies will be checked ⓘ)
  ▸ Invoices  ▸ Renter Payments  ▸ Owner Disbursements  ▸ Expenses  ▸ Tax Records
MIGRATION & DOCUMENTS
  ▸ Migrate from another system (Start migration →)   ▸ Bulk Documents (Import →)
RECENT IMPORTS
  owners_aug.csv   Owners            117   Completed      …
  payments_2025.csv Renter Payments  842   Completed      …
  properties.csv    Properties&Units 124   Needs review   …
```

### Import catalog

| Group | Import types | Notes |
|---|---|---|
| Portfolio | Owners; Properties & Units; Prospects | Combine *Properties* and *Properties-with-Units* into one business concept; resolve unit structure after selection. |
| Leasing | Leases & Renters | Keep combined when the renter/lease dependency is intentional. |
| Financial history | Invoices; Renter Payments; Owner Disbursements; Expenses; Tax Records | Mark as **historical**; dependency checks and elevated safeguards apply. |
| Migration & documents | Migrate from another system; Bulk Documents | Migration is a separate guided flow; documents require entity-link validation. |

> **One refinement to the visual.** The mockup shows a `+ New import` header button. The recommended implementation should **omit it** unless MAAGI later supports a smart file-first workflow. Each import type already has a clear **Import** affordance; a generic *New import* button would recreate the type-selection problem.

---

## Standard import workflow

After the user chooses an import type in Data Management, the wizard **starts at Upload** (the dataset is already known):

```
Upload  →  Validate & Map  →  Review  →  Import
(file +      (columns,        (changes    (async job +
 optional    duplicates,       before      result report)
 template)   errors)           commit)
```

### Upload
Show drag-and-drop and Browse. Display accepted formats and size limits. Provide **"Download template" as an optional secondary link** (not a mandatory step). The selected dataset is already known — do **not** ask the user to select it again.

### Validate & Map
Parse the file **before committing**. Auto-map recognized headers, let users correct unmapped columns, validate required fields and formats, and identify duplicate or conflicting records. Show counts for **Ready / Warning / Error**. Allow an **error-report download** for offline correction.

### Review
Show exactly what will happen: records to **create / update / skip / reject**; warnings; the chosen **duplicate policy**; and dependency impacts. Financial/history imports require **stronger confirmation** and must **never silently overwrite** existing ledger data.

### Import & results
Commit **asynchronously** when the job may exceed a normal request window. Keep the user free to leave the page. Surface **progress** and a durable **result record** in Import history. **Completed-with-errors must remain distinguishable** from fully completed.

### Result status vocabulary

| Result status | Meaning |
|---|---|
| Draft | Import type chosen but no usable file committed. |
| Validating | Server is parsing, mapping, and validating. |
| Needs attention | User action required for mapping / errors / duplicates. |
| Ready | Validation passed and review is available. |
| Importing | Commit is in progress. |
| Completed | All accepted rows committed successfully. |
| Completed with errors | Some rows were intentionally rejected or could not commit. |
| Failed | The job could not complete; no ambiguous success state. |
| Cancelled | User/system cancelled before completion. |

---

## Validation and duplicate-handling requirements

| Requirement | Expected behavior |
|---|---|
| Preflight validation | No domain records are committed until validation/review has completed. |
| Column mapping | Auto-map exact/known headers; require confirmation for ambiguous fields. |
| Required fields | Identify missing required fields at row and column level. |
| Duplicates | Detect within-file duplicates **and** probable matches against existing tenant records. |
| Conflict policy | Explicitly choose **Skip**, **Update allowed fields**, or **Review individually**. Never silently overwrite. |
| Error export | Download a row-level error report containing source row, field, reason, and corrective hint. |
| Idempotency | Retrying a committed job must not create duplicate financial or domain records. |
| Tenant isolation | Tenant/agency comes from the **authenticated context**; never accept `tenant_id` from an import file or URL. |

> **Suggested validation summary.** `114 rows ready | 3 warnings | 2 errors`. Errors block those rows; warnings require review but may be importable depending on type and policy.

---

## Legacy system migration

"Legacy System Import" is **not a normal import type.** It creates or correlates multiple aggregate roots with ordering dependencies. Treat it as a **resumable guided migration** with a migration workspace and persistent progress.

| Stage | Purpose | Gate |
|---|---|---|
| Assess | Identify source system/files and available entities. | Required datasets recognized. |
| Map | Map source identifiers and fields to MAAGI entities. | No unresolved required mappings. |
| Validate | Cross-check relationships and prerequisites. | Referential and tenant validation passes. |
| Dry run | Produce counts, duplicates, warnings, and financial impacts. | Explicit administrator approval. |
| Migrate | Commit in dependency order with checkpoints. | Resumable, idempotent execution. |
| Reconcile | Compare source/target counts and financial totals. | Signed-off migration report. |

### Recommended dependency order

A practical default is **Owners → Properties & Units → Renters/Leases → Invoices → Renter Payments → Expenses/Tax Records → Owner Disbursements → Documents.** The backend may refine this order based on the domain model, but the UI should make dependencies **visible** rather than exposing every import as if it were independent.

---

## Historical financial import safeguards

Invoices, payments, expenses, taxes, and disbursements can affect balances, statements, owner payouts, and audit history. They require **stronger controls** than Owners or Prospects imports.

| Control | Recommendation |
|---|---|
| Permission | Require a dedicated financial-history import permission; migration can require an administrator role. |
| Preview | Show create/update/reject counts and financial totals before commit. |
| Sequencing | Block or warn when required upstream records are absent. |
| Ledger integrity | Use domain services/commands; **never** bypass accounting invariants with raw inserts. |
| Reconciliation | Persist source totals, imported totals, rejected totals, and discrepancies. |
| Audit | Record actor, tenant, source filename/hash, mapping, policies, timestamps, and result summary. |
| Rollback strategy | Prefer compensating/reversal workflows for committed financial records; avoid opaque destructive rollbacks. |

> These safeguards align with the already-shipped inline-invoice + renter-payment correlation work (see the *Related shipped backend* links): invoices upsert on `(tenant, external_id)`, allocations dedupe on `(payment_id, invoice_id)`, and paid state is derived from allocations — the UI's Review/Reconcile stages should surface exactly those invariants.

---

## Permissions, security and auditability

| Capability | Suggested permission |
|---|---|
| View Data Management | `data_management.view` |
| Import portfolio/leasing data | `data_import.execute` |
| Import financial history | `data_import.financial.execute` |
| Run full migration | `data_migration.execute` |
| View all import jobs | `data_import.history.view` |
| Download templates | `data_import.templates.download` |
| Export entity data | `<entity>.export` |

Permission names are illustrative — **align them to MAAGI's existing authorization vocabulary** and enforce **server-side**. PostgreSQL **RLS remains mandatory**, and the agency/tenant must continue to be derived from the JWT/authenticated session rather than request paths or uploaded content.

**Audit record minimum.** Each import job should retain: actor, tenant, import type, source filename and checksum, template/schema version, mappings, duplicate/conflict policy, timestamps, validation summary, committed/rejected counts, status transitions, and a link to the error/result report when applicable.

---

## Frontend implementation notes

Use **shared Vue components** so the patterns stay consistent across the PMS. Suggested primitives: `EntityPageHeader`, `FilterToolbar`, `DataTableToolbar`, `SelectionToolbar`, `ImportCatalog`, `ImportUpload`, `FieldMapping`, `ValidationSummary`, `ImportReview`, and `ImportJobStatus`. Keep entity-specific business rules **out** of generic table components.

| Component / state | Behavior |
|---|---|
| `SelectionToolbar` | Mounted only when `selectedCount > 0`; destructive actions require confirmation where appropriate. |
| `ImportCatalog` | Driven from backend-supported import-type metadata/permissions rather than hard-coded visibility. |
| Import wizard | A route or modal may be used for simple imports; use a full-page/resumable workspace for migration. |
| Navigation guard | Warn before abandoning unsaved mapping/review changes; active server jobs continue independently. |
| Progress | Poll job state or consume the existing event/update mechanism; do **not** lock the page during long jobs. |
| Accessibility | Keyboard navigable; visible focus; labeled icon controls; status includes text, not color alone. |

---

## Backend and API implementation notes

Keep the API **resource-oriented** and compatible with the existing tenant-from-JWT design. A minimal resource model is **`ImportJob` + `ImportType`/`Template`** rather than a separate endpoint for every CSV/XLSX variant.

| Resource operation | Purpose |
|---|---|
| List import types | Return allowed types, descriptions, accepted formats, template/schema version, dependencies, and permission visibility. |
| Create import job | Create a draft job for a chosen type. |
| Attach/upload source | Associate the uploaded source with the job; large files may use object storage. |
| Validate job | Parse, map, validate, and produce row/field issues **without committing** business records. |
| Update mapping/policy | Persist confirmed mappings and duplicate/conflict choices. |
| Commit job | Start the import after review. Make repeated requests **idempotent**. |
| Get/list jobs | Power history, progress, status, and result summaries. |
| Get template | Return the current template/schema for an allowed import type. |

Long-running imports and migrations are good candidates for the platform's existing **Temporal** workflow capability, with **NATS JetStream** events used for domain/event integration where appropriate. Import processing should invoke **domain/application services** so DDD invariants, audit behavior, financial rules, and RLS protections remain intact. This maps directly onto the existing `ImportProcessor` framework (registry + orchestrator, `ValidateRecord`/`ProcessRecord`, `ProcessOptions{ValidateOnly, DryRun}`, `ProcessorTemplate`) — the Validate/Review stages are the UI over `ValidateOnly`/`DryRun`, and the catalog is the UI over the processor registry's `GetTemplate`/entity-type metadata.

---

## Accessibility, responsive behavior and UX details

| Area | Acceptance guidance |
|---|---|
| Keyboard | All menus, filters, table selection, wizard fields, and actions are reachable and operable without a mouse. |
| Focus | Visible focus rings; opening dialogs places focus correctly and closing returns focus to the trigger. |
| Status | Use icon/text plus color. "Needs review" and error states cannot be color-only. |
| Tables | Headers are semantically associated; selection has an accessible label; the row menu has owner context. |
| Errors | Validation errors identify row + field + reason and provide a correction path. |
| Responsive | Desktop is primary. On narrower layouts, filters collapse into *More filters* and table columns progressively hide before horizontal scrolling is introduced. |
| Localization | All labels and validation messages must remain compatible with English/French i18n; avoid baked-in text in icons. |

---

## Implementation plan

| Phase | Scope | Done when |
|---|---|---|
| 1 — Owners/table pattern | Modern page hierarchy; remove *Bulk Operations*; selection toolbar; table export; pagination/filter split | Owners establishes the reusable entity-list pattern |
| 2 — Data Management shell | Settings navigation, Imports catalog, Import history, Templates, permissions | All import entry points are centralized |
| 3 — Standard importer | Upload, optional template, mapping, validation, review, async commit, result report | Owners/Properties/Prospects imports use the same engine |
| 4 — Complex imports | Leases/Renters, financial-history guardrails, dependency checks, reconciliation | Historical imports are safe and auditable |
| 5 — Migration workspace | Guided legacy migration, dry run, checkpoints, resume, and reconciliation | Whole-system migration no longer uses the generic importer UX |

---

## Definition of done / acceptance criteria

- **AC-01** No permanent *Bulk Operations* control exists on Owners or other migrated entity-list pages.
- **AC-02** Selecting rows reveals a contextual bulk toolbar; clearing selection restores the normal table toolbar.
- **AC-03** Import commands are removed from entity pages; **Data Management is the single import entry point**.
- **AC-04** Owners export remains available from the Owners table and honors the intended filtered/selected scope.
- **AC-05** Data Management groups import types by Portfolio, Leasing, Financial history, and Migration & Documents.
- **AC-06** Choosing an import type starts at **Upload**; template download is optional, not a mandatory wizard step.
- **AC-07** Validation occurs before commit and reports row/field errors, warnings, duplicates, and mapping issues.
- **AC-08** Users can download an error report and resume/correct an import without losing job history.
- **AC-09** Import commits are idempotent and durable status remains visible in Import history.
- **AC-10** Financial-history imports expose prerequisites, totals/reconciliation, and elevated authorization.
- **AC-11** Legacy migration uses its own guided, resumable workflow with dry-run and reconciliation stages.
- **AC-12** All server-side operations preserve tenant-from-auth context and PostgreSQL RLS expectations.
- **AC-13** All user-facing labels/messages are localization-ready for English and French.
- **AC-14** Keyboard navigation, focus management, labeled controls, and non-color-only status cues pass accessibility review.

---

## Handoff notes

> **Product principle.** Do not reintroduce duplicate import entry points merely for convenience. Start with **one Data Management path**; add a deep-link shortcut only if research demonstrates a real discoverability problem.

The visual mockups define **direction, hierarchy, and interaction intent** rather than pixel-perfect component tokens. Engineering should implement them using MAAGI's existing Vue component system and design tokens, standardizing the new patterns so future entity pages inherit the same behavior. The import engine should sit on the **already-shipped `ImportProcessor` framework and financial-history safeguards** rather than a parallel path.
