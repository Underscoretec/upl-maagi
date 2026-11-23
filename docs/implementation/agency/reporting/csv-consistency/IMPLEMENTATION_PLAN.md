# CSV Export Consistency — Implementation Plan

**Reference Proposal:** [`docs/proposals/agency/reporting/csv-export-consistency.md`](../../../../proposals/agency/reporting/csv-export-consistency.md)
**Companion Doc:** [`PROGRESS.md`](./PROGRESS.md) — live status tracker; updated at the end of each phase.
**Created:** 2026-05-09
**Status:** APPROVED — implementation in progress

---

## Revision History

| Date | Change |
|------|--------|
| 2026-05-09 | Initial plan covering 6 phases (Spec/Writer → Locale lookup → Rollup wiring → Detail wiring → Frontend → Verification). |

---

## Goals

Deliver the unified CSV export per the proposal:

- One per-(report_type, granularity) column spec consumed by both producers; backend is canonical, the frontend "Export CSV" button submits a backend job.
- UTF-8 BOM, comment-line metadata preamble, two-row header (stable column keys + translated labels), subtotal rows (`lease_total` / `renter_total` / `owner_total` / `bearer_total`) discriminated by `scope`.
- Locale resolved server-side from `tenant.organizations.preferred_language`; `Accept-Language` is ignored.
- bearer_type and category enum values translated in expenses_by_bearer.
- Detail mode harmonized in the same release.

---

## Non-Goals

- New report types beyond renter_balances / owner_disbursements / expenses_by_bearer.
- Multi-currency handling.
- `.xlsx` export (CSV only).
- `.zip` packaging for multi-report exports (future).
- Per-user locale override (a follow-up `language` body field is reserved if a use case appears).

---

## Phases

### Phase 1 — CSV spec + writer infrastructure

New package `internal/modules/reporting/api/csv/`:

- `spec.go` — `Column` struct (`Key`, `LabelKey`, `Align`, optional value-formatter), `Spec` struct (`ReportKind`, `Columns []Column`), per-(report_type, granularity) spec builders. Six specs total: 3 rollup + 3 detail.
- `i18n.go` — server-side label catalog (mirror of frontend `reports.*` keys for EN + FR). Single `Lookup(locale, key)` function; falls back to the key itself if missing.
- `writer.go` — generic spec-driven writer:
  - Prepends UTF-8 BOM.
  - Emits comment preamble lines (`# report_type=…; granularity=…; currency=…; period=…\n# generated_at=…; tenant=…; submitted_by=…\n# rows=…; <filters>`).
  - Emits row 1 = stable column keys, row 2 = translated labels.
  - Iterates rendered rows; each row is a `map[string]string` keyed by column key.
- Unit tests in `writer_test.go` covering: BOM presence, preamble shape, two-row header, subtotal discriminator, locale resolution, missing-label fallback.

**Acceptance:** package builds, unit tests pass, no callers yet.

### Phase 2 — Tenant locale lookup

- Add `TenantLocaleProvider` interface in the reporting application layer (`func GetPreferredLanguage(ctx, tenantID) (string, error)`).
- Backing implementation reads `tenant.organizations.preferred_language` (fallback: `"en"`). Lives in the tenant module or the reporting infrastructure layer (whichever doesn't introduce a cycle).
- Wire it into `AgencyRollupService.Submit` so the resolved locale is captured at submission time and threaded through to the writer (via the command, the execution row, or a new field on the writer call site — TBD during impl).

**Acceptance:** unit-tested helper, wiring in place, locale visible to the writer.

### Phase 3 — Wire spec writer into rollup result_writer

- Replace `writeRollupCSV` body. Pull spec via `ReportType + GranularityRollup`. Build rendered rows per type:
  - `renter_balances`: walk `Renters[].Leases[].ByYear` → year rows; emit `lease_total` per (renter, lease); emit `renter_total` per renter.
  - `owner_disbursements`: walk `Owners[].ByYear` → year rows; emit `owner_total` per owner.
  - `expenses_by_bearer`: walk `Bearers[].ByYearAndCategory` → year-category rows; emit `bearer_total` per bearer.
- Build preamble metadata from the `ReportExecution` + `cmd`.
- Resolve locale via the Phase 2 provider.
- Call `csv.Writer.Write(spec, locale, preamble, rows)`.
- Delete `rollupCSVHeader` constant and the per-type switch.
- Update existing rollup CSV tests + add subtotal/scope assertions.

**Acceptance:** all three rollup CSV smoke tests pass against live dev data; Excel-friendly output verified manually.

### Phase 4 — Wire spec writer into detail mode

- Same approach for `writeDetailCSV`. Pull spec via `ReportType + GranularityDetail`. Render one row per source record (no subtotals).
- Delete the per-type detail header arrays.
- Update existing detail tests.

**Acceptance:** all three detail CSV smoke tests pass; same BOM + preamble + two-row-header as rollup.

### Phase 5 — Frontend Export CSV button

- In each result view (`RenterBalancesResultView.vue`, `OwnerDisbursementsResultView.vue`, `ExpensesBearerResultView.vue`): replace `exportCsv()` with a function that:
  1. Builds the same `SubmitReportRequest` that produced the JSON the user is viewing, but with `format: 'csv'`.
  2. Calls `store.submitJob(req)`.
  3. Shows a toast (`reports.action.export_csv_submit_toast`) and navigates to the new job's detail view.
- Delete the client-side CSV builder and `csvCell` helper from each component.
- Add `reports.action.export_csv_submit_toast` in EN + FR.
- Update component tests if they assert on the client-side CSV shape.

**Acceptance:** clicking "Export CSV" on any JSON result view lands the user on the new CSV job's detail page; the inline fast path means the Download button is ready in <100ms.

### Phase 6 — End-to-end verification + docs

- Manual: submit a CSV in dev for each of the 6 (report_type × granularity) combinations.
- Open each in LibreOffice/Excel; verify:
  - Accented characters render correctly (BOM working).
  - Preamble lines visible but not interpreted as data.
  - Header row 1 = column keys, row 2 = translated labels in tenant language.
  - Subtotal rows visible and filterable via `scope`.
- Update `PROGRESS.md` with phase completion entries.
- Add a "CSV format" section to the public API docs if a customer-facing reference exists.

**Acceptance:** all 6 combinations verified; PROGRESS.md updated; no regressions in existing reporting tests.

---

## Test strategy

- Unit tests for `spec.go` (each spec) and `writer.go` (BOM, preamble, two-row header, subtotal discriminator, locale fallback).
- Service-level tests for the rollup + detail CSV paths using sqlmock fixtures (already in place — extend rather than replace).
- Manual E2E in dev for each report_type × granularity to confirm Excel compatibility.
- No new Playwright tests required for the frontend change — the existing detail-view tests cover the navigation flow.

---

## Rollback strategy

The spec-driven writer is feature-flagged behind `reporting.csv_v2_enabled`:

- `false` (default during phases 1-4) — old `writeRollupCSV` and `writeDetailCSV` paths used.
- `true` (flipped at the end of phase 4) — new spec-driven writer used.

If a regression surfaces post-phase-4, flip the flag off; the old code stays in place until phase 6 confirms parity for one full release cycle, then it's removed.
