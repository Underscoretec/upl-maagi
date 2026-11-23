# Agency Roll-Up Reports — CSV Export Consistency

**Date:** 2026-05-09
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).
**Companion:** [Agency-Wide Financial Roll-Up Reports](./agency-financial-rollup-reports.md) — establishes the report types, granularity, and async submission flow that this proposal refines.

## Revision History

| Date | Change |
|------|--------|
| 2026-05-09 | Initial draft. Identified that the two CSV producers (server-side `format=csv` submission vs. client-side **Export CSV** button on the JSON result view) emit inconsistent shapes. Proposed unifying on a per-report-type schema sourced from a single specification, with the backend as the canonical producer. |
| 2026-05-09 | Reviewer feedback applied. Dropped `report_kind` from the column set (already in the preamble). Reordered renter_name before renter_code to match the current client-side export. Resolved all 9 open questions and replaced the "Decisions needed" section with a "Decisions" section. Extended scope to cover **all three report types** (renter_balances, owner_disbursements, expenses_by_bearer) and **both granularities** (rollup + detail) per decisions 7 and 8. Added per-type column specs for owner_disbursements and expenses_by_bearer plus a detail-mode column section. |
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Draft — decisions resolved, ready for implementation phasing"). Evidence: reporting/api/csv/{spec,writer,i18n}.go wired into result_writer.go (note: shipped WITHOUT the proposed csv_v2_enabled flag). Tracked in docs/BACKLOG.md §B. |

---

## Problem

There are **two paths that produce a CSV** from the same renter-balance roll-up data, and they disagree on schema, grain, labels, and value coverage. The same is true for owner_disbursements and expenses_by_bearer. Today, asking the same report two different ways yields two different spreadsheets — making the CSV unsuitable for accounting or finance workflows that depend on reproducible inputs.

### Current shapes (renter_balances, illustrative)

**Path A — Server-side `format=csv` submission**
File: `internal/modules/reporting/application/services/result_writer.go` (`writeRollupCSV`).
A single shared header for **all three report types**, with most columns blank for any given report:

```csv
report_kind,entity_type,entity_id,entity_code,entity_name,year,due,paid,outstanding,disbursed,expense_amount,category,bearer_type,currency,start_date,end_date
renter_balances,renter,7a3c…,R-9GVM9,Akpa Akpes Niagne Corentin,2026,1025000,0,1025000,,,,,XOF,2026-01-01,2026-05-09
```

Columns 10-13 (`disbursed, expense_amount, category, bearer_type`) are always empty for renter rows. `currency`, `start_date`, `end_date` repeat on every row. Headers are snake_case English identifiers regardless of the user's locale. Lease grain is **not represented** at all — a multi-lease renter shows up as one renter_id with summed totals.

**Path B — Client-side "Export CSV" button on the JSON result view**
File: `frontend/maagi-ui/src/features/reports/components/RenterBalancesResultView.vue` (`exportCsv`).
Per-report shape, locale-translated headers, multi-grain output:

```csv
Locataire,Code,N° bail,Portée,Année,Dû,Payé,Impayé
Akpa Akpes Niagne Corentin,R-9GVM9,L-001,year,2024,500000,0,500000
Akpa Akpes Niagne Corentin,R-9GVM9,L-001,lease_total,,500000,0,500000
Akpa Akpes Niagne Corentin,R-9GVM9,L-002,year,2024,525000,0,525000
Akpa Akpes Niagne Corentin,R-9GVM9,L-002,lease_total,,525000,0,525000
Akpa Akpes Niagne Corentin,R-9GVM9,,renter_total,,1025000,0,1025000
```

Adds the lease grain (one row per renter+lease+year), adds explicit subtotal/total rows via a `Portée` (scope) discriminator, drops empty cross-report columns, uses translated headers and currency labels, but emits raw integer money values without a currency code.

### Why this matters

- A user who chose `format=csv` at submission time gets a different file than the same user who chose `format=json` and then clicked "Export CSV" — even though they asked for the same report.
- The server-side CSV is missing the per-lease breakdown the user just approved (the **expand-within-expand** UX for multi-lease renters lives only in JSON + client CSV).
- The server-side CSV's "one shared header for all report types" was an early simplification. In practice it pads every renter row with 4 owner/expense columns, every owner row with 4 renter/expense columns, etc. — making the file twice as wide as it needs to be and harder to import into Excel or pivot.
- Headers, scope labels (`year`, `lease_total`, `renter_total`), and category names are not translated server-side, so a francophone user submitting `format=csv` gets English column names.
- There is no documented schema for either output — both shapes drift independently as code evolves.

---

## Goals

1. **One CSV schema per report type**, defined in a single place, used by both producers.
2. **Server-side CSV is canonical**. The client-side "Export CSV" button is a convenience for users who chose `format=json` at submission; it must produce a byte-for-byte equivalent file (modulo locale).
3. **Per-report column sets** that contain only the columns relevant to that report — no padding for cross-report unification.
4. **Lease grain preserved** for renter_balances; per-source grain preserved for owner_disbursements; per-category grain preserved for expenses_by_bearer.
5. **Locale-aware labels** sourced from the same i18n catalog as the JSON view, driven by `Accept-Language` on the submission (or a `language` field on the submit body).
6. **Stable identifiers alongside translated labels** so spreadsheets can pivot reliably even when the same report is re-run in a different language.

---

## Non-goals

- We are not changing the JSON result shape — only the CSV output.
- We are not changing the async submission flow, the result-fetch endpoint, or the storage backend.
- We are not adding new report types or new filter parameters.
- Excel-native (.xlsx) export is out of scope for this proposal — CSV first; .xlsx is a follow-up.

---

## Proposal

### A) Per-report-type CSV specification

Move the schema definition to `internal/modules/reporting/api/csv/spec.go` (new file) — one struct per (report_type, granularity) tuple listing column key, i18n label key, value source, and serializer. Both the backend writer and the frontend client-side exporter consume the same spec. Per-report column sets list ONLY the columns relevant to that report — no cross-report padding. UUIDs (`*_id`) are excluded from every default spec per decision 1; report_kind is in the preamble (decision: drop the column).

#### renter_balances (rollup) — column set

| Column key | i18n label key | Value source | Notes |
|---|---|---|---|
| `renter_name` | `reports.renter_balances.col_renter` | renter row | Already resolved server-side (company_name vs first+last). |
| `renter_code` | `reports.renter_balances.col_renter_code` | renter row | |
| `lease_number` | `reports.renter_balances.csv_lease_number` | lease row | Empty for `renter_total` rows. |
| `scope` | `reports.renter_balances.csv_scope` | derived | `year` / `lease_total` / `renter_total` (decision 2). |
| `year` | `reports.renter_balances.col_year` | year row | Empty for `lease_total` / `renter_total` rows. |
| `due` | `reports.renter_balances.col_due` | year/lease/renter | Whole units; currency in preamble. |
| `paid` | `reports.renter_balances.col_paid` | year/lease/renter | |
| `outstanding` | `reports.renter_balances.col_outstanding` | year/lease/renter | |

#### owner_disbursements (rollup) — column set

| Column key | i18n label key | Value source | Notes |
|---|---|---|---|
| `owner_name` | `reports.owner_disbursements.col_owner` | owner row | Resolved server-side (company_name vs first+last). |
| `owner_code` | `reports.owner_disbursements.csv_owner_code` | owner row | |
| `properties` | `reports.owner_disbursements.col_properties` | owner row | Active under-management count (excludes terminated/sold/inactive). |
| `scope` | `reports.owner_disbursements.csv_scope` (new key) | derived | `year` / `owner_total`. |
| `year` | `reports.owner_disbursements.col_year` | year row | Empty for `owner_total`. |
| `disbursed` | `reports.owner_disbursements.col_disbursed` | year/owner | |
| `advances` | `reports.owner_disbursements.col_advances` | year/owner | Count of advance disbursements that fed `disbursed`. |
| `ledger_debits` | `reports.owner_disbursements.col_ledger_debits` | year/owner | Count of ledger debit entries that fed `disbursed`. |

#### expenses_by_bearer (rollup) — column set

| Column key | i18n label key | Value source | Notes |
|---|---|---|---|
| `bearer_name` | `reports.expenses_by_bearer.col_bearer` | bearer row | Empty when `bearer_id` is null (e.g. agency-level). |
| `bearer_type` | `reports.expenses_by_bearer.col_type` | bearer row | Translated label (decision 7) — owner/renter/agency/passthrough. |
| `category` | `reports.expenses_by_bearer.col_category` | year-cat row | Translated label (decision 7). Empty for `bearer_total`. |
| `scope` | `reports.expenses_by_bearer.csv_scope` (new key) | derived | `year_category` / `bearer_total`. |
| `year` | `reports.expenses_by_bearer.col_year` | year-cat row | Empty for `bearer_total`. |
| `amount` | `reports.expenses_by_bearer.col_amount` | year-cat / bearer | |

#### Detail-mode column sets (decision 8 — harmonize now)

The current `writeDetailCSV` already emits per-type detail columns; this proposal locks in the same spec-driven approach so detail and rollup share the writer infrastructure and BOM/preamble/two-row-header treatment.

- **renter_balances detail** — one row per `rental.rent_payments` row. Columns: `renter_name, renter_code, lease_number, payment_id, period_start, period_end, due_date, total_amount, paid_amount, balance, late_fee, status, source` (UUIDs hidden per decision 1; the existing detail SQL already exposes these fields via `BuildRentPaymentSelectSQL`).
- **owner_disbursements detail** — one row per `financial.owner_advances` or `financial.ledger_entries` row. Columns: `owner_name, owner_code, source_table, occurred_at, amount, status, entry_type, source_type` (`source_table` distinguishes advance vs ledger_debit lines).
- **expenses_by_bearer detail** — one row per `financial.expenses` row. Columns: `bearer_name, bearer_type, bearer_label, vendor_name, category, description, amount, tax_amount, total_amount, incurred_date, paid_date, status, source_type`.

Detail mode does NOT use the `scope` column — every row is grain-final.

### B) Backend renderer driven by the spec

Both `writeRollupCSV` and `writeDetailCSV` become a generic loop over `spec.Columns` for the active (report_type, granularity) tuple. The current `rollupCSVHeader` constant + per-type switch in `writeRollupCSV` and the per-type detail header arrays in `writeDetailCSV` are deleted.

Row generation is moved to a per-type renderer that walks the payload at the same grain the JSON view shows. Subtotals are kept per decision 2:

- `renter_balances` rollup: one row per (renter, lease, year), then one `lease_total` row per (renter, lease), then one `renter_total` row per renter.
- `owner_disbursements` rollup: one row per (owner, year), then one `owner_total` row per owner. (Per-lease grain is not meaningful here — owner advances and ledger debits aren't lease-scoped.)
- `expenses_by_bearer` rollup: one row per (bearer, year, category), then one `bearer_total` row per bearer. Total-by-bearer-type rows live in the preamble (see C).
- All three detail modes: one row per source record, no subtotals (the user explicitly asked for raw lines).

### C) File-level metadata as a header preamble (decision 5)

Currency, period start/end, report_kind, and submission metadata move out of every-row repetition and into a `#`-prefixed preamble. Decision 5 picks the comment-line preamble over the .zip+sidecar option to preserve the "presigned URL → direct download" flow:

```csv
# report_type=renter_balances; granularity=rollup; currency=XOF; period=2026-01-01..2026-05-09
# generated_at=2026-05-09T11:14:05Z; tenant=Butler Homes; submitted_by=ceo@butlerhomes.com
# rows=1086; bearer_types_filter=; status_filter=
renter_name,renter_code,lease_number,scope,year,due,paid,outstanding
Locataire,Code,N° bail,Portée,Année,Dû,Payé,Impayé
…
```

Excel ignores `#`-prefixed lines. The preamble carries every cross-row constant (currency, period, filters) so the data rows stay narrow.

### D) Locale-aware labels with stable column keys (decisions 4, 6, 7)

Two-row header always (decision 6):

- **Row 1** — stable column keys (e.g. `renter_name, renter_code, lease_number, scope, year, due, paid, outstanding`). These are stable across locales and safe for joins / pivots / `pandas` consumers that read the first header row.
- **Row 2** — translated labels in the requested locale (e.g. `Locataire, Code, N° bail, Portée, Année, Dû, Payé, Impayé`).

Locale resolution (decision 4): the request's `Accept-Language` header is **ignored**; the writer always uses `tenant.organizations.preferred_language` as the source of truth. The CSV is a tenant artefact, not a per-request artefact — every user from the same agency gets the same file no matter what their browser language is set to. (If a use case appears where an individual user needs a different language for their CSV, we add an explicit `language` field to the submit body in a follow-up; not part of this proposal.)

Translated values (decision 7): bearer_type and category enums in `expenses_by_bearer` are translated to their human label using the same `reports.submit.bearer_type.*` and `reports.submit.category.*` i18n keys the JSON view uses. The stable column key in row 1 lets reconciliation scripts pivot on a fixed schema even when the values differ across locales — the pattern is "code in column 1, label in column 2" applied consistently.

### E) Client-side "Export CSV" button calls the backend

Today's client-side exporter is removed. The "Export CSV" button on the JSON result view becomes a new submission with `format=csv` AND `granularity=rollup` (matching the JSON the user is currently viewing) — the user is dropped onto the new job's detail page where the download button waits.

The "instant" feel of today's client-side download is preserved by the existing **inline-completion fast path** (proposal Decisions §1) — typical CSV jobs already complete in <100 ms inline, so there's no perceptible lag.

Trade-off: the client-side exporter could no longer build a CSV from a result that's already been fetched. Since the user already has the JSON in memory, they would re-submit the same parameters server-side. This is acceptable because:

- It avoids the dual-source-of-truth problem entirely.
- It guarantees the CSV reflects the same RLS context as the JSON the user is viewing.
- The 5-job concurrency cap protects the system from misuse.

### F) Migration & rollback

- Phase 1 — ship the spec + new server-side writer behind a feature flag `reporting.csv_v2_enabled` (default off in prod, on in dev).
- Phase 2 — flip on for one tenant, validate against accounting team's reconciliation script.
- Phase 3 — flip on globally; remove the client-side exporter; delete the legacy header constant.
- Rollback — flip the feature flag off; the legacy writer remains in place until phase 3.

---

## Decisions

1. **UUID identifier columns (`renter_id`, `lease_id`, `owner_id`, `bearer_id`, `payment_id`, etc.)** — **hidden** in every default spec. Codes (`renter_code`, `owner_code`) and translated names are sufficient for accountants; the JSON result remains the source for joinable identifiers.
2. **Subtotal rows** — **kept**. `lease_total` + `renter_total` for renter_balances; `owner_total` for owner_disbursements; `bearer_total` for expenses_by_bearer. Discriminated via the `scope` column so Excel users can filter to "one row per entity" with a single click.
3. **UTF-8 BOM** — **yes**, prepended by the writer for every CSV. Required for Microsoft Excel to decode accented characters correctly in francophone West Africa.
4. **Locale source** — **`tenant.organizations.preferred_language`** (the tenant default). `Accept-Language` is ignored. Per-user override is a follow-up if a real use case appears.
5. **Metadata location** — **comment-line preamble** at the top of the CSV (`#` prefix). Preserves the presigned-URL direct-download flow; no .zip packaging.
6. **Header rows** — **two rows always**. Row 1 = stable column keys; row 2 = translated labels in the tenant's preferred language. No URL parameter — the schema is fixed.
7. **Translated enum values** — **yes** for bearer_type and category in expenses_by_bearer (and any future enum-typed value column). Reconciliation safety is provided by the stable column keys in row 1 + value codes preserved alongside (e.g. a `bearer_type_code` column would carry the enum value if a use case demands it; not added in v1 to keep the file narrow).
8. **Granularity coverage** — **harmonize rollup AND detail in the same release.** Both modes go through the spec-driven writer; both get the BOM, preamble, two-row header, and tenant-locale labels.
9. **Multi-report packaging** — **agreed**: each report type stays in its own CSV. No attempt to flatten different schemas into one file. Future "export multiple at once" feature would emit a `.zip` with one CSV per report type.

Reviewer also asked for two structural changes applied throughout this revision:
- **Drop `report_kind` from the column set.** It moves entirely into the preamble (`# report_type=…`) since it's a constant for the whole file.
- **Reorder `renter_name` before `renter_code`** to match the current client-side export — and apply the same name-before-code ordering to owner and bearer columns.

---

## Affected code

| File | Change |
|---|---|
| `internal/modules/reporting/api/csv/spec.go` | NEW — per-(report_type, granularity) column specs (rollup + detail for all three types). |
| `internal/modules/reporting/api/csv/writer.go` | NEW — generic spec-driven writer with BOM, preamble, two-row header, tenant-locale label resolution. |
| `internal/modules/reporting/api/csv/i18n.go` | NEW — server-side label catalog (mirrors the frontend `reports.*` keys for EN + FR). |
| `internal/modules/reporting/application/services/result_writer.go` | Replace `writeRollupCSV` and `writeDetailCSV` bodies; delete `rollupCSVHeader` and the per-type detail header arrays. |
| `internal/modules/reporting/application/services/agency_rollup_service.go` | Resolve `tenant.organizations.preferred_language` once at submission, attach to `cmd` (or to the writer call site). |
| `internal/modules/reporting/api/handlers/agency_rollup_handler_test.go` | Update CSV writer tests to assert per-type columns, preamble, BOM, two-row header, translated labels. |
| `frontend/maagi-ui/src/features/reports/components/RenterBalancesResultView.vue` | Replace `exportCsv()` with a `format=csv` submission that navigates to the new job's detail page. |
| `frontend/maagi-ui/src/features/reports/components/OwnerDisbursementsResultView.vue` | Same. |
| `frontend/maagi-ui/src/features/reports/components/ExpensesBearerResultView.vue` | Same. |
| `frontend/maagi-ui/src/locales/{en,fr}.json` | Add `reports.action.export_csv_submit_toast` (replaces "instant download" copy); add any missing column-key translations for owner / bearer / detail-mode columns. |
