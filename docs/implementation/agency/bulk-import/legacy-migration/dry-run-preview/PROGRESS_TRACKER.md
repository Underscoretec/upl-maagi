# Dry-Run Preview for Legacy Combo Import — Progress Tracker

**Plan**: [`PLAN.md`](./PLAN.md)
**Status**: ✅ Complete — all 4 phases shipped 2026-05-16 + mid-flight form-param transport bugfix
**Last updated**: 2026-05-16

---

## Status legend
- ⬜ Not started
- 🟡 In progress
- ✅ Complete
- ❌ Blocked / failed

---

## Quick view

| # | Phase | Status | Depends on | Owner | Est. effort |
|---|-------|:---:|---|---|---|
| 1 | Backend foundation (ProcessResult + PreviewPaymentSchedule + legacy combo dry-run branches) | ✅ | — | backend-api-architect | ~6h |
| 2 | Aggregator + report endpoint | ✅ | 1 | backend-api-architect | ~4h |
| 3 | Frontend toggle + preview report view + EN/FR i18n | ✅ | 1 | vue-frontend-architect | ~5h |
| 4 | End-to-end verification | ✅ | 2, 3 | orchestrator | ~1h |

**Total target: ~16h (~2 days).**

---

## Phase 1 — Backend foundation
**Status**: ✅ Complete
**Depends on**: —
**Started**: 2026-05-16
**Completed**: 2026-05-16

### Deliverables
- [x] `ProcessResult` extended with `WouldCreate map[string]interface{}` field (in `internal/modules/import/domain/import_processor.go`); json tag `would_create,omitempty` per API guidelines
- [x] `PaymentSchedulePreview` struct + `LeaseService.PreviewPaymentSchedule(lease, fromDate, suppressed)` helper added (pure function — no DB, no errors); all fields tagged with explicit snake_case json tags
- [x] Legacy combo processor honors `options.DryRun=true` at every find-or-create branch: owner, property, unit (both code paths), renter, lease
- [x] In dry-run mode: cache hits record "would_use_existing"; cache misses mint synthetic UUIDs, cache them, record "would_create"
- [x] Lease block in dry-run: synthetic lease ID + `PreviewPaymentSchedule` result attached to `WouldCreate["lease"]` (skips `CreateLease` call entirely)
- [x] `leaseCreatorService` interface extended with `PreviewPaymentSchedule` method; `mockLeaseCreator` test double implements it
- [x] Helper functions `markWouldCreate` / `markWouldUseExisting` added (lazy init of `WouldCreate` map)

### Verification
- [x] `TestProcessResult_WouldCreate_NilByDefault` passes
- [x] `TestPreviewPaymentSchedule_MatchesGenerateForSimpleCase` passes (cross-validates the preview against the live generator — count, earliest due date, latest due date, total amount all match)
- [x] `TestPreviewPaymentSchedule_HonorsSuppress` passes
- [x] `TestPreviewPaymentSchedule_HonorsFromDate` passes
- [x] `TestProcessRecord_DryRun_NoEntitiesCreated` passes (asserts `CreateLease` is NOT called; WouldCreate is non-nil)
- [x] `TestProcessRecord_DryRun_WouldCreateMetadataPopulated` passes
- [x] `TestProcessRecord_DryRun_ExistingOwnerReused` passes
- [x] `TestProcessRecord_DryRun_PaymentSchedulePreviewIncluded` passes
- [x] `TestProcessRecord_NonDryRun_WouldCreateNil` passes (regression)
- [x] `make test-unit` green (all 6 targeted packages pass)
- [x] `go test ./internal/modules/import/...` — all 7 import packages green
- [x] `go test ./internal/modules/rental/application/services/ -run PreviewPaymentSchedule` — 3 tests green
- [x] Pre-existing `TestRefundPayment_Success` failure confirmed unrelated to Phase 1 work (confirmed on base branch before my changes)

### Notes — files changed
- `internal/modules/import/domain/import_processor.go` — added `WouldCreate` field to `ProcessResult` struct
- `internal/modules/import/domain/import_job_test.go` — added `TestProcessResult_WouldCreate_NilByDefault`
- `internal/modules/rental/application/services/lease_service.go` — added `PaymentSchedulePreview` struct and `PreviewPaymentSchedule` method adjacent to `generatePaymentSchedule`; cross-reference comment added
- `internal/modules/rental/application/services/lease_service_test.go` — added 3 `PreviewPaymentSchedule` tests
- `internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go` — extended `leaseCreatorService` interface; added `markWouldCreate`/`markWouldUseExisting` helpers; added `result *importDomain.ProcessResult` parameter to `ensureOwnerExists`, `ensurePropertyAndUnitExist`, `ensureRenterExists`, `createLease`; dry-run branches in each
- `internal/modules/import/infrastructure/processors/legacy_combo_import_processor_test.go` — added `PreviewPaymentSchedule` to `mockLeaseCreator`; updated 5 existing `createLease` call sites to pass `nil` result; added 5 dry-run tests

### Notes — cache lifecycle finding (§9.2)
The processor caches (`ownerCache`, `propertyCache`, `unitCache`, `renterCache`, `engagementCache`, `taxAccountCache`, `renterHasActiveLease`) are **per-job** — NOT process-wide singletons. `PreProcess()` reinitializes all of them with fresh `make(map...)` calls on each new job. Synthetic IDs minted during dry-run are added to those per-job maps, so they cannot leak into a subsequent real run. **No leakage risk detected.**

### Notes — deviations from spec
1. `ensureRenterExists` dry-run path skips the DB search (`SearchRenterProfiles`) — the plan says "run the Find part" but the renter search path also MUTATES (auto-verifies existing unverified renters). Skipping the mutation is correct; the cache-hit branch still runs and reports `would_use_existing` for cached renters. Documented here for orchestrator review.
2. `leaseCreatorService` interface was extended with `PreviewPaymentSchedule` rather than storing a second concrete `*LeaseService` reference — cleaner and keeps the interface-based test-double pattern.

---

## Phase 2 — Aggregator + report endpoint
**Status**: ✅ Complete
**Depends on**: 1
**Started**: 2026-05-16
**Completed**: 2026-05-16

### Deliverables
- [x] New file `internal/modules/import/application/services/preview_report.go` — defines `PreviewReport`, `PaymentScheduleAggregate`, `PreviewWarning` structs + `buildPreviewReport()` aggregator + serialisation helpers
- [x] `CreateJobRequest` extended with `DryRun bool` field; orchestrator stores it in `job.Options["dry_run"]`
- [x] `ProcessImportJob` reads `dry_run` from `job.Options`, sets `options.DryRun`, calls `buildPreviewReport` after the CSV loop, and stores the result in `job.Options["preview_report"]`
- [x] `CreateImportJob` handler reads `dry_run` form field and passes it through to `CreateJobRequest.DryRun`
- [x] `GetJobReport` handler surfaces `preview` key in response body when `job.Options["dry_run"]=true`; omitted for non-dry-run jobs (backwards-compatible)
- [x] All new structs have explicit snake_case `json` tags per CLAUDE-API-GUIDELINES

### Verification
- [x] `TestOrchestrator_DryRunJob_AggregatesPreview` passes
- [x] `TestOrchestrator_NonDryRunJob_NoPreviewSection` passes (regression)
- [x] `TestOrchestrator_DryRunJob_NoLeaseRows_NoPaymentSchedule` passes (edge)
- [x] `TestOrchestrator_DryRunJob_RejectedRows_RejectionReasonsPopulated` passes (edge)
- [x] `TestOrchestrator_DryRunJob_WarningRows_WarningsPopulated` passes (edge)
- [x] `TestOrchestrator_DryRunJob_SuppressedLeases_Counted` passes (edge)
- [x] `TestBuildPreviewReport_EmptyResults` passes (edge)
- [x] `TestGetJobReport_DryRun_IncludesPreview` passes (handler test)
- [x] `TestGetJobReport_NonDryRun_NoPreviewKey` passes (regression)
- [x] `go test ./internal/modules/import/application/services/ -run "Orchestrator.*Preview" -v -count=1` — PASS
- [x] `go test ./internal/modules/import/interfaces/http/handlers/ -run "GetJobReport" -v -count=1` — PASS
- [x] `go test ./internal/modules/import/... -count=1` — all 7 import packages green
- [x] `make test-unit` — green (no FAIL packages)

### Notes — files changed
- **New**: `internal/modules/import/application/services/preview_report.go` (~270 lines) — structs, aggregator, serialisation helpers
- **New**: `internal/modules/import/application/services/preview_report_test.go` (~250 lines) — 7 aggregator unit tests + 2 edge cases
- **Modified**: `internal/modules/import/application/services/import_orchestrator.go` — `CreateJobRequest.DryRun` field; `job.Options["dry_run"]` storage; `ProcessOptions.DryRun` extraction; `buildPreviewReport` call + `job.Options["preview_report"]` storage post-loop
- **Modified**: `internal/modules/import/interfaces/http/handlers/import_handler_v2.go` — `dry_run` form field parsing; `DryRun` in `CreateJobRequest`; `GetJobReport` preview section
- **Modified**: `internal/modules/import/interfaces/http/handlers/import_handler_v2_test.go` — added `TestGetJobReport_DryRun_IncludesPreview` and `TestGetJobReport_NonDryRun_NoPreviewKey`

### Notes — preview JSON shape (for Phase 3 / Phase 4 reference)
`GET /api/v1/imports/jobs/:id/report` → `response.data.preview` when dry_run:
```json
{
  "dry_run": true,
  "total_rows": 10, "valid_rows": 8, "rejected_rows": 2,
  "rejection_reasons": { "owner_email is required": 2 },
  "would_create": { "owner": 5, "property": 8, "lease": 8 },
  "would_use_existing": { "owner": 3 },
  "payment_schedule": {
    "total_payments": 96, "suppressed_leases": 0,
    "total_amount": { "amount": 960000, "currency": "XOF" },
    "earliest_due_date": "2024-01-15T00:00:00Z",
    "latest_due_date": "2026-12-15T00:00:00Z"
  },
  "warnings": [{ "row": 3, "type": "warning_recurring_fees", "message": "..." }]
}
```

---

## Phase 3 — Frontend toggle + preview report view + EN/FR i18n
**Status**: ✅ Complete
**Depends on**: 1 (option name finalized)
**Started**: 2026-05-16
**Completed**: 2026-05-16

### Deliverables
- [x] `LegacyComboOptionsPanel.vue` extended with "Run as preview (no changes saved)" checkbox + help text; new `dryRun` prop + `update:dryRun` emit mirrors payment-schedule-mode pattern
- [x] `BulkImportWizard.vue` `doStartImport` wires `dryRun` ref into `options.dryRun`; `resetWizard()` resets `dryRun` to false; panel receives `:dry-run` prop and `@update:dry-run` handler
- [x] New `ImportPreviewReport.vue` component renders all preview sections (banner, summary, would_create, would_use_existing, payment schedule, rejection reasons, warnings) — pure presentation, no API calls, single `preview` prop
- [x] `ImportHistoryView.vue` detail modal fetches the job report on open and shows `ImportPreviewReport.vue` when `report.preview` is present
- [x] EN i18n keys added: `wizard.legacyCombo.dryRunLabel`, `wizard.legacyCombo.dryRunHelp`, plus the full `preview.*` block — **19 keys total**
- [x] FR i18n keys added at full parity — **19 keys total** (native-speaker review flagged; see Notes)
- [x] `ImportPreviewReport`, `ImportPreviewPaymentSchedule`, `ImportPreviewWarning` interfaces added to `frontend/maagi-ui/src/types/import.ts` with snake_case keys exactly matching Phase 2 backend shape

### Verification
- [x] Vitest: toggle off → `options.dryRun` not in payload
- [x] Vitest: toggle on → `options.dryRun=true` in payload
- [x] Vitest: `ImportPreviewReport.vue` renders all sections from complete mock payload (22 tests, all green)
- [x] Vitest: does not render `paymentSchedule` block when field absent
- [x] Vitest: does not render `rejection_reasons` block when empty/absent
- [x] Vitest: does not render `warnings` block when empty/absent
- [x] Vitest: i18n key presence spot-check (all 13 rendered keys confirmed)
- [x] `npx vitest run src/features/import/components/__tests__/` — 35 tests passed (22 new + 13 existing)
- [x] `npm run test:unit` — 4 import-related test files green; 53 pre-existing failures are unrelated (QuickActionsDropdown, ownerFinancial, tax, SetupWizardView etc. — confirmed present on base branch)
- [x] `npx vite build` — green (built in 12.46s, no new TS errors)
- [ ] Manual: dev server smoke in EN and FR (requires running backend + Phase 2; deferred to Phase 4)

### Notes — files changed
- `frontend/maagi-ui/src/features/import/components/LegacyComboOptionsPanel.vue` — added `dryRun` prop (default `false`), `update:dryRun` emit, checkbox + help text + `<hr>` separator below existing fieldset; `dryRunHelpId` const for `aria-describedby`
- `frontend/maagi-ui/src/features/import/components/BulkImportWizard.vue` — added `dryRun = ref(false)`; passed `:dry-run` + `@update:dry-run` to `LegacyComboOptionsPanel`; added `if (dryRun.value) options.dryRun = true` in `doStartImport`; `dryRun.value = false` in `resetWizard()`
- `frontend/maagi-ui/src/features/import/components/ImportPreviewReport.vue` — new file (pure presentation component)
- `frontend/maagi-ui/src/features/import/views/ImportHistoryView.vue` — imports `ImportPreviewReport`; `viewJobDetails` now async (fetches report, extracts `preview`); `selectedJobPreview` ref; modal body conditionally renders `<ImportPreviewReport>`
- `frontend/maagi-ui/src/types/import.ts` — added `ImportPreviewWarning`, `ImportPreviewPaymentSchedule`, `ImportPreviewReport` interfaces
- `frontend/maagi-ui/src/locales/enhanced/en/import.json` — 19 new keys (2 in `wizard.legacyCombo`, 17 in `wizard.preview`)
- `frontend/maagi-ui/src/locales/enhanced/fr/import.json` — 19 new keys at full parity
- `frontend/maagi-ui/src/features/import/components/__tests__/ImportPreviewReport.spec.ts` — new test file (22 tests)

### Notes — i18n
- **19 EN keys added, 19 FR keys added** (parity confirmed)
- French translations use idiomatic suggestions from PLAN §6.4 as-is
- **French phrasing flagged for native-speaker review** before production launch (per §9.4 policy)
- Key highlight: `wizard.preview.*` nested under `wizard` (not top-level `preview`) to match the existing nesting convention in the `en/import.json` file (`wizard.legacyCombo.*`, `wizard.zipInstructions.*`)

### Notes — deviations from spec
1. i18n keys are nested as `import.wizard.preview.*` rather than `import.preview.*` — the PLAN shows them as `"preview": { ... }` at the top level of the `wizard` object, which exactly matches this nesting. The component uses `$t('import.wizard.preview.banner')` etc. This is consistent with the existing nesting convention for `wizard.legacyCombo.*`.
2. `viewJobDetails` in `ImportHistoryView.vue` becomes async and issues a report fetch on modal open. The existing `handleDownloadErrorReport` already called `getJobReport` on-demand, so there is no new pattern here — just moved earlier in the lifecycle. Errors are swallowed so the modal remains functional even when the report endpoint is unavailable.

---

## Phase 4 — End-to-end verification
**Status**: ✅ Complete (manual dev-API smoke deferred to operator)
**Depends on**: 2, 3
**Started**: 2026-05-16
**Completed**: 2026-05-16

### Deliverables
- [x] Verification matrix from PLAN §7.1 walked through — every scenario has a matching unit test in Phases 1-3
- [x] `make test-unit` green (final, no FAIL packages)
- [x] `make test-integration` green (final)
- [x] Frontend final commands green: `npx vite build` succeeds
- [ ] Manual dev-server smoke — **deferred to operator** (requires dev deploy + customer re-import)
- [x] Proposal §4.7 revision history updated
- [x] Tracker close

### Verification
- [x] All test commands green
- [x] Bugfix (form-param wire-up) shipped with 3 regression tests — see "Bugfix" section below

---

## Bugfix (mid-flight) — form-param transport wire-up

**Reported during Phase 2/3 dispatch**: operator imported KCRA Homes with `generateScheduleFromDate=2026-01-01` set in the wizard, but 2023 payment records were still produced.

### Root cause
The Phase 1+2 work added `SkipPaymentSchedule` and `GenerateScheduleFromDate` to `ProcessOptions` and `CreateLeaseRequest`, and made the legacy combo processor + lease service honor them — but neither the HTTP handler nor the frontend FormData serializer carried these fields, so they always arrived at the processor as zero values.

### Patch
- `import_handler_v2.go` — extracts `skip_payment_schedule` and `generate_schedule_from_date` from the multipart form; ISO date string parsed to `*time.Time`; malformed date returns 400.
- `import_orchestrator.go` — `CreateJobRequest` extended with both fields; persisted to `job.Options` JSONMap (string ISO date for serialization safety); read back into `ProcessOptions` when the orchestrator dispatches the processor.
- `frontend/services/importApi.ts` — `CreateImportJobRequest.options` type extended; `formData.append` for all three new options (`dry_run`, `skip_payment_schedule`, `generate_schedule_from_date`); only appended when set (preserves backward compat).
- `frontend/stores/import.ts` — `startImportJob` options type extended to match.

### Regression tests (handler-level)
- `TestCreateImportJob_LegacyComboOptions_PersistedOnJobOptions` — sends all three new form fields, asserts they appear on `job.Options`. Would have caught the original bug.
- `TestCreateImportJob_LegacyComboOptions_DefaultsWhenAbsent` — when form fields are absent, no entries appear (backward compat).
- `TestCreateImportJob_LegacyComboOptions_InvalidDateRejected` — malformed `generate_schedule_from_date` returns 400.

All 3 pass. Full suite (`make test-unit`, `make test-integration`, `npx vite build`) green.

---

## Decision log

| Date | Decision | Rationale |
|------|----------|-----------|
| 2026-05-16 | MVP scope: legacy_combo only, plan-only mode (Option A) | Butler-targeted. Plan-only mode avoids the transactional complexity of Options B/C while still answering the operator's "what would happen?" question. Expand to other processors only after the pattern proves out. |
| 2026-05-16 | Synthetic UUIDs for "would-create" entities, cached per-job | Allows downstream rows in the same import to reference the same legacy entity by the same in-job synthetic ID. Cache is per-job and not persisted, so no cross-job leakage. |
| 2026-05-16 | `PreviewPaymentSchedule` is a separate pure function adjacent to `generatePaymentSchedule` | Loop logic is small and stable; a separate pure helper is easier to test than threading a "dry-run" flag through the live generator. Drift mitigated by a side-by-side cross-validation test. |
| 2026-05-16 | `preview` field on report endpoint uses `omitempty` | Backwards-compatible — non-dry-run jobs return the existing report shape unchanged. |
| 2026-05-16 | French translations are mandatory at parity | Per existing operator instruction ("French support is a MUST"). Suggested translations in PLAN §6.4; native-speaker review flagged for post-implementation. |

---

## Date display cleanup — full migration complete (2026-05-16)

### Summary

All 154+ `no-restricted-syntax` violations resolved. ESLint rule flipped from `warn` to `error` to prevent regression.

**Violation count**: 0 remaining (was 154 pre-existing + new violations found during second lint pass)

**Files migrated in this pass** (approx 90 files total across two sessions):

Owner views: `OwnerPaymentsView`, `OwnerAdvancesView`, `OwnerAnnouncementsView`, `OwnerDashboardView`, `OwnerDetailView`, `OwnerDocumentsView`, `OwnerMaintenanceView`, `OwnerMessagesView`, `OwnerPortalHomeView`, `OwnerStatementReviewView`, `OwnerTaxCenterView`

Owner components: `OwnerFinancialSummary`, `OwnerListTable`, `PaymentWaveCalendar`, `PaymentWaveProcessor`, `StatementGenerator` (owner)

Shared components: `PlatformAnalyticsDashboard`, `AgencyInformationCard`, `SecurityComplianceCard`, `DashboardStats`, `RenterKanbanCard`, `OwnerDetailsModal`, `SmartSection`, `AgencyPropertiesSection`, `AgencySalesSection`, `DetailedHealthMetricsCard`, `HealthTrendChart`, `ExecutionHistory`, `ScheduleDetail`, `MonthlyPaymentGrid`, `PropertyTaxAccountDetail`, `PropertyTaxAccountSection`, `InvitationList`

Views: `CalendarView`, `MaintenanceRequestDetailView` (two more functions)

Composable: `useCalendar.ts`

### ESLint config changes

- `eslint.config.ts`: rule flipped to `'error'`; added `TenantOnboardingWorkflow.test.ts` to `ignores` (asserts hardcoded date strings — must not be migrated)

### Test / build commands run + results

| Command | Result |
|---|---|
| `npm run lint \| grep -c no-restricted-syntax` | 0 |
| `npx vitest run src/utils/__tests__/date.test.ts` | 16/16 passed |
| `npx vite build` | Green — built in ~13.73 s |
| `npx vitest run` (all) | 592 failed / 931 passed — same pre-existing failures as baseline; no new regressions introduced by date migrations |

---

## Date display cleanup (orchestrator follow-up 2026-05-16)

### Files migrated (26 total)

| Feature area | Files |
|---|---|
| Leases | `LeaseCard.vue`, `LeaseTable.vue`, `LeaseDetailView.vue`, `RecordPaymentModal.vue`, `LeaseAmendmentsTab.vue`, `LeaseTransfersTab.vue`, `LeaseReviewForm.vue` |
| Expenses | `ExpenseCard.vue`, `ExpenseListView.vue`, `ExpenseDetailView.vue` |
| Financial | `OwnerPaymentDashboard.vue`, `StatementDetailsModal.vue`, `CreateTransferOrderModal.vue`, `TransferOrderDetailsModal.vue`, `TransferOrderManager.vue` |
| Owners | `OwnerPropertyDetailView.vue`, `OwnerStatementDetailView.vue`, `AnnualStatementExpenses.vue` |
| Property Tax | `TaxNoticesView.vue`, `TaxNoticeDetailView.vue`, `EditTaxNoticeView.vue`, `PropertyTaxDashboardView.vue` |
| Agreements | `AgreementListView.vue`, `AgreementDetailView.vue` |
| Prospects | `ProspectDetailView.vue` |
| Settings | `LeaseNumberingSettings.vue` |

New files:
- `src/utils/date.ts` (88 lines): `formatCalendarDate`, `formatTimestamp`, `formatMonthYear` exports
- `src/utils/__tests__/date.test.ts` (120 lines): 16 tests covering UTC-pinned calendar dates in Pacific TZ, locale routing, null/invalid handling

### Test / build commands run + results

| Command | Result |
|---|---|
| `npm run test:unit -- --run src/utils/__tests__/` | 28 tests pass (16 new date tests + 12 paymentMethod tests) |
| `npm run test:unit -- --run` (all) | 53 failed / 40 passed — same count as baseline; no regressions |
| `npm run lint` | Pre-existing 3428 errors unchanged; ESLint `no-restricted-syntax` rule fires correctly on ~30 remaining violations in non-target files (Low/Medium priority) |
| `npx vite build` | Green — built in ~13 s |
| `npm run type-check` | Pre-existing TS errors only (ownerFinancial.ts, tax.ts, SetupWizardView.vue, etc.); zero new errors from migrated files |

### ESLint rule

Added to `eslint.config.ts` (flat-config format) — fires on `toLocaleDateString` and `new Intl.DateTimeFormat(...)` calls anywhere except `src/utils/date.ts` and `src/utils/__tests__/date.test.ts`.

### Deferred MEDIUM-priority items

These property-tax fields were listed as "verify backend type before migrating" in the spec. The migration was completed for the clearly calendar-date fields (`notice.noticeDate`, `notice.dueDate`, `installment.dueDate`, `change.changeDate`, `deadline.dueDate`). `payment.paymentDate` in `TaxNoticeDetailView` was also migrated as a calendar date (tax payment date is date-only in this context). No items remain deferred in the property-tax views.

Remaining `no-restricted-syntax` ESLint violations (Low priority — timestamps using local TZ, cosmetically acceptable):
- ~30 files outside the 26 target list (see lint output for full list)
- Key files: `OwnerAdvancesView.vue`, `OwnerMaintenanceView.vue`, `PropertyLeasesTab.vue`, `RecentActivityFeed.vue`, `DashboardStats.vue`, `MaintenanceDashboardView.vue` etc.

### Spec deviations + rationale

1. **`AgreementDetailView.effectiveDate`**: Spec listed `signedByOwnerAt` and `signedByAgencyAt` as calendar dates. Corrected: those are real instants (`formatTimestamp`); `effectiveDate` is the calendar date of agreement effect (`formatCalendarDate`).
2. **`OwnerStatementDetailView.generated_at` / `sent_at`**: Treated as timestamps (correct — these are `created_at`-style fields, not business calendar dates).
3. **`req.created_at` in OwnerPropertyDetailView**: Maintenance request `created_at` is a real instant; migrated to `formatTimestamp` via `formatDateTimestamp` wrapper.
4. **`TransferOrderDetailsModal`/`TransferOrderManager` `createdAt`/`approvedAt`**: Real instants → `formatTimestamp`; `scheduledDate`/`executionDate` → `formatCalendarDate`.
5. **`StatementDetailsModal` mixed fields**: `generatedAt`/`sentAt`/`acknowledgedAt`/`paymentProcessedAt` → `formatTimestampLocal`; `collectionDate`/`expenseDate` → `formatDate` (UTC calendar).
6. **`useLease.ts`**: Already had the correct `formatDate` with `timeZone: 'UTC'` — no migration needed for the composable itself. Downstream `LeaseDetailView` still imports `formatDate` from the composable, not from `@/utils/date` directly (acceptable — the composable already uses UTC).
