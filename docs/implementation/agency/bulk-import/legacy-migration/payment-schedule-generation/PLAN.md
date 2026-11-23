# Payment Schedule Generation Controls — Implementation Plan

**Status**: Draft — awaiting approval
**Date created**: 2026-05-16
**Live progress**: [`PROGRESS_TRACKER.md`](./PROGRESS_TRACKER.md)
**Proposal**: [`../../../../proposals/agency/bulk-import/legacy-migration/payment-schedule-generation/README.md`](../../../../proposals/agency/bulk-import/legacy-migration/payment-schedule-generation/README.md)
**Trigger**: Butler V5 migration produces phantom arrears (terminated leases auto-generate full historical pending payments) and customer needs to provide authoritative payment history via the renter-payments flow afterwards — but today there is no way to suppress the automatic schedule.

---

## 1. Overview

Adds two job-level options to the legacy combo import that let the operator control payment schedule generation, plus surfaces previously-swallowed errors so the import report is honest. Includes the renter-payments processor adjustment so opening balances continue to work when the schedule is suppressed.

**Scope (this plan):** Phase A items from the proposal (§4.1 + §4.5) + the HIGH-priority Phase B item (§4.2), per the §6 recommendation, since they all live in the same code paths and ship together. Per-row CSV control (§4.3), status-aware default (§4.4), configurable backdated status (§4.6), and dry-run (§4.7) are explicitly out of scope and tracked in the proposal for later.

**Out of scope:** Cleanup runbook for in-flight leases — customer will re-import after this fix lands (per §7.4 of the proposal).

---

## 2. Engineering Principles (non-negotiable)

### 2.1 Test-backed code
Every change ships with passing unit tests. Backend changes also run `make test-unit` + `make test-integration` clean before phase completion. Frontend changes ship with Vitest unit tests; Playwright update only if existing E2E tests fail.

### 2.2 API compliance
Backend changes touching API surface follow [`CLAUDE-API-GUIDELINES.md`](../../../../../CLAUDE-API-GUIDELINES.md):
- `presentation.SendSuccessResponse` / `SendErrorResponse` (no direct `c.JSON`, no `gin.H`).
- Explicit `json:"snake_case"` tags on every struct field that reaches a response wrapper.
- Tenant + user context extraction from JWT, queries scoped by tenant.
- New options on `ProcessOptions` use snake_case JSON names if exposed in any request body.

### 2.3 Follow existing patterns
- New `ProcessOptions` fields slot alongside `SkipDuplicates`, `ContinueOnError`, `ValidateOnly`, `DryRun`, `TaxYear` in `internal/modules/import/domain/import_processor.go:35`.
- New `CreateLeaseRequest` internal flags use `json:"-"` matching the existing `SkipVerification` pattern at `internal/modules/rental/application/services/lease_service.go:126`.
- Frontend wizard option panel mirrors the existing `tax_records` per-type options block in `BulkImportWizard.vue:937`.

### 2.4 Goose for any DB changes
This plan does NOT introduce schema changes — all new state is runtime (job options, lease-request flags, response metadata). If a phase discovers a schema need, it ships as a Goose migration under `internal/infrastructure/database/migrations/`.

### 2.5 i18n parity
Any new user-facing string in the frontend ships with both English and French translations in `src/locales/enhanced/{en,fr}/import.json`. No exceptions.

### 2.6 Backwards compatibility
- Default values for both new options preserve current behavior. Existing customers + import jobs see no change.
- Renter-payments processor change is additive: when no opening balance is set or when a generated payment exists, the existing path is unchanged.

---

## 3. Phase decomposition

```
Phase 1 — Domain + service contract (foundation; blocks everything else)
   ├─ ProcessOptions gets SkipPaymentSchedule + GenerateScheduleFromDate
   └─ CreateLeaseRequest gets SuppressPaymentGeneration + GenerateScheduleFromDate
              │
              ▼
Phase 2 — Lease service honors the flags (uses the contract from Phase 1)
   ├─ CreateLease skips generation when SuppressPaymentGeneration=true
   └─ generatePaymentSchedule respects GenerateScheduleFromDate
              │
              ├──► Phase 3 — Legacy combo importer wires options + surfaces errors (4.5)
              │       (independent of Phase 4 + 5; can ship in parallel)
              │
              ├──► Phase 4 — Renter-payments processor: opening_balance without anchor
              │       (independent of Phase 3 + 5; can ship in parallel)
              │
              └──► Phase 5 — Frontend wizard panel + i18n
                      (depends only on final option names from Phase 1)
                              │
                              ▼
                      Phase 6 — End-to-end verification
```

---

## 4. Phase 1 — Domain + service contract

### 4.1 Files
- `internal/modules/import/domain/import_processor.go` (extend `ProcessOptions`)
- `internal/modules/rental/application/services/lease_service.go` (extend `CreateLeaseRequest`)

### 4.2 Changes

**ProcessOptions** — add at the end of the existing struct:
```go
type ProcessOptions struct {
    SkipDuplicates  bool
    ContinueOnError bool
    ValidateOnly    bool
    DryRun          bool
    TaxYear         *int

    // Payment schedule controls (legacy combo import; safely ignored by other processors)
    SkipPaymentSchedule        bool       // true = lease created without auto-generated payments
    GenerateScheduleFromDate   *time.Time // nil = use lease.StartDate; non-nil bounds the lower edge
}
```

**CreateLeaseRequest** — add at the end:
```go
type CreateLeaseRequest struct {
    // ... existing fields
    SkipVerification          bool       `json:"-"`
    SuppressPaymentGeneration bool       `json:"-"`           // internal: import-time flag
    GenerateScheduleFromDate  *time.Time `json:"-"`           // internal: import-time flag
}
```

Both new request fields use `json:"-"` matching `SkipVerification` — they're set internally by the importer, never accepted from public API callers.

### 4.3 Tests
- `internal/modules/import/domain/import_processor_test.go` (or co-located test file): a small test confirming zero-value defaults match prior behavior. Likely just a struct-literal compile-time check + zero-value assertion.
- `internal/modules/rental/application/services/lease_service_test.go`: confirm CreateLeaseRequest with both new fields at zero values continues to behave identically to today.

### 4.4 Acceptance
- `go build ./...` clean.
- `make test-unit` green.
- No behavior change yet (Phase 2 wires the flags).

---

## 5. Phase 2 — Lease service honors the flags

### 5.1 Files
- `internal/modules/rental/application/services/lease_service.go` (modify `CreateLease` + `generatePaymentSchedule`)

### 5.2 Changes

**`CreateLease`** — at the existing call site (`lease_service.go:527-531`), gate the schedule call:
```go
if !req.SuppressPaymentGeneration {
    if err := s.generatePaymentSchedule(ctx, lease, tenantID, createdBy, req.GenerateScheduleFromDate); err != nil {
        fmt.Printf("Failed to generate payment schedule: %v\n", err)
    }
}
```

**`generatePaymentSchedule`** — extend signature to accept `fromDate *time.Time`. At the top of the function:
```go
func (s *LeaseService) generatePaymentSchedule(
    ctx context.Context, lease *rentalDomain.Lease,
    tenantID, createdBy domain.ID, fromDate *time.Time,
) error {
    currentDate := lease.StartDate
    if fromDate != nil && fromDate.After(currentDate) {
        currentDate = *fromDate
    }
    // ... existing loop
}
```

`RenewLease` (`lease_service.go:880`) keeps calling with `fromDate=nil` — renewals are unaffected, per proposal §7.3.

### 5.3 Tests
Add to `lease_service_test.go`:
- `TestCreateLease_SuppressPaymentGeneration_NoPaymentsCreated` — assert `paymentRepo.Create` is never called.
- `TestCreateLease_GenerateScheduleFromDate_PastMonthsSkipped` — start=2017, fromDate=2024, assert only payments dated >= 2024 are created.
- `TestCreateLease_GenerateScheduleFromDate_BeforeStart_FallbackToStart` — fromDate before lease.StartDate, assert loop starts at lease.StartDate (no past-of-lease payments).
- `TestRenewLease_AlwaysGeneratesSchedule` — renewal flow ignores the import flag (regression guard).

### 5.4 Acceptance
- `make test-unit` green.
- `make test-integration` green (includes the rental module's integration tests).

---

## 6. Phase 3 — Legacy combo importer: wire options + surface errors

### 6.1 Files
- `internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go` (modify lease-creation block + fee parsing)
- `internal/modules/import/infrastructure/processors/legacy_combo_import_processor_test.go`

### 6.2 Changes

**Option wire-up** — at the lease-creation block (`legacy_combo_import_processor.go:3104-3147`), propagate from `options`:
```go
createReq := rentalServices.CreateLeaseRequest{
    // ... existing fields
    SkipVerification:          true,
    SuppressPaymentGeneration: options.SkipPaymentSchedule,
    GenerateScheduleFromDate:  options.GenerateScheduleFromDate,
}
```

The `options` parameter is already threaded through `ProcessRecord` — no signature changes needed.

**Surface recurring-fee parse failures** (proposal §4.5) — at lines 3134-3142:
```go
if recurringFeeStr := strings.TrimSpace(record["lease_recurring_fees"]); recurringFeeStr != "" {
    if createReq.RentalConditions == nil {
        createReq.RentalConditions = &rentalDomain.RentalConditions{}
    }
    recurringFees, err := ParseRecurringFees(recurringFeeStr, currency)
    if err != nil {
        result.Metadata["warning_recurring_fees"] = fmt.Sprintf(
            "failed to parse lease_recurring_fees=%q: %v (lease created without recurring fees)", recurringFeeStr, err)
    } else if len(recurringFees) > 0 {
        createReq.RentalConditions.Fees.RecurringFees = recurringFees
    }
}
```

Same pattern for `lease_one_time_fees` at lines 3125-3133.

**Surface schedule failures** — `LeaseService.CreateLease` currently swallows schedule errors. Smallest change: extend `LeaseResponse` (or whatever `CreateLease` returns) with a `PaymentScheduleStatus string` field ("ok" | "skipped" | "failed: <reason>"), and have the importer add a warning to `result.Metadata` when status != "ok" and SuppressPaymentGeneration was false.

### 6.3 Tests
- `TestProcessRecord_SkipPaymentSchedule_PropagatesFlag` — set `options.SkipPaymentSchedule=true`, assert the lease service is called with `SuppressPaymentGeneration=true`.
- `TestProcessRecord_GenerateScheduleFromDate_Propagates` — same for the date option.
- `TestProcessRecord_RecurringFeeParseFails_WarningInMetadata` — feed malformed `lease_recurring_fees`, assert result.Metadata contains the warning.
- `TestProcessRecord_OneTimeFeeParseFails_WarningInMetadata` — same for one-time fees.
- `TestProcessRecord_NoSuppress_NoFlagPropagated` — default options leave new flags at zero values (regression guard).

Uses the existing mock lease service in the processor test file.

### 6.4 Acceptance
- `make test-unit` green.
- `make test-integration` green.

---

## 7. Phase 4 — Renter-payments processor: opening_balance without anchor

### 7.1 Files
- `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` (modify opening_balance handling)
- `internal/modules/import/infrastructure/processors/renter_payment_import_processor_test.go`

### 7.2 Changes

**Background**: Today the processor's opening-balance logic attaches the balance to a generated payment row. Under `SuppressPaymentGeneration=true`, no generated payment row exists for the lease, so the balance has nowhere to attach.

**Approach** (per proposal §7.1): when an opening_balance row is being processed and no generated payment matches, post the balance as a direct ledger entry against the lease, dated at the CSV row's `due_date` (or `opening_balance_date` field if added).

Concrete change shape (subject to refinement during implementation):
```go
// After resolving the lease and computing the opening_balance amount:
existing, _ := s.paymentRepo.FindByLeaseAndDueDate(ctx, leaseID, dueDate, tenantID)
if existing != nil {
    // Current path: attach balance via update on the existing payment
} else {
    // New path: post directly as a ledger entry, no payment row required
    if err := s.ledgerService.PostOpeningBalance(ctx, leaseID, balanceAmount, dueDate, tenantID, userID); err != nil {
        // ... handle
    }
}
```

The exact ledger service method to call is determined during implementation (check existing patterns in financial module).

### 7.3 Tests
- `TestProcessRecord_OpeningBalance_NoGeneratedPayment_PostsToLedger` — lease has no payments (skip mode upstream), opening_balance row creates a ledger entry.
- `TestProcessRecord_OpeningBalance_GeneratedPaymentExists_AttachesToPayment` — regression guard for the current path.
- Integration test that exercises both paths end-to-end.

### 7.4 Acceptance
- `make test-unit` green.
- `make test-integration` green.
- Manual: import a legacy combo with `skip_payment_schedule=true`, then a renter-payments CSV with opening balances, verify the ledger shows the balances.

---

## 8. Phase 5 — Frontend wizard + i18n

### 8.1 Files
- `frontend/maagi-ui/src/features/import/components/BulkImportWizard.vue`
- `frontend/maagi-ui/src/locales/enhanced/en/import.json`
- `frontend/maagi-ui/src/locales/enhanced/fr/import.json`
- New: `frontend/maagi-ui/src/features/import/components/LegacyComboOptionsPanel.vue` (optional — extract if logic exceeds ~30 lines)
- Test: `frontend/maagi-ui/tests/unit/features/import/BulkImportWizard.spec.ts` (or co-located)

### 8.2 Changes

**Wizard review step** — in `BulkImportWizard.vue` at the review-import step, render a conditional panel when `selectedType.value === 'legacy_combo'`:
- Radio group with 3 mutually exclusive options: `generateAll` (default) | `skip` | `fromDate`.
- Inline date picker visible only when `fromDate` is selected.
- Inline help text explaining when to use each option.

**Local state** — add reactive refs:
```ts
const paymentScheduleMode = ref<'generateAll' | 'skip' | 'fromDate'>('generateAll')
const paymentScheduleFromDate = ref<string>('') // ISO date
```

**Wire-up in `handleStartImport`** (currently at `BulkImportWizard.vue:937`):
```ts
if (selectedType.value === 'legacy_combo') {
  if (paymentScheduleMode.value === 'skip') {
    options.skipPaymentSchedule = true
  } else if (paymentScheduleMode.value === 'fromDate' && paymentScheduleFromDate.value) {
    options.generateScheduleFromDate = paymentScheduleFromDate.value
  }
}
```

The wizard's existing `importStore.startImportJob` forwards `options` as the request body's `processing_options` — backend reads from `ProcessOptions` (Phase 1 contract).

**i18n keys** — add to both `en/import.json` and `fr/import.json`:
```json
{
  "wizard": {
    "legacyCombo": {
      "paymentScheduleHeading": "Payment schedule generation",
      "paymentScheduleGenerateAll": "Generate full schedule (default)",
      "paymentScheduleSkip": "Skip — I will provide payments separately",
      "paymentScheduleFromDate": "Generate from a specific date",
      "paymentScheduleFromDateLabel": "Generate payments starting from",
      "paymentScheduleHelpSkip": "Use this when you will import payment history via the Renter Payments flow afterwards.",
      "paymentScheduleHelpFromDate": "Use this for a hybrid migration: legacy payments before the date, MAAGI-managed after."
    }
  }
}
```

French translations are operator-facing — needs translation review (not auto-translation).

### 8.3 Tests
- Vitest unit test: render the wizard, select `legacy_combo`, advance to review step, assert the options panel renders.
- Vitest unit test: select `skip`, verify `options.skipPaymentSchedule=true` is passed to `startImportJob`.
- Vitest unit test: select `fromDate`, set a date, verify `options.generateScheduleFromDate` is passed.
- Vitest unit test: select default, verify neither option key appears in payload (preserves backward compatibility).
- Existing Playwright import wizard tests must continue to pass (no regression).

### 8.4 Visibility / RBAC
The legacy combo import is already gated by the existing wizard's role checks. New controls inherit that gate — no new permission logic needed.

### 8.5 Acceptance
- `npm run test:unit` green in `frontend/maagi-ui`.
- `npm run type-check` clean.
- `npm run lint` clean.
- `npm run build` succeeds.
- Manual: dev server smoke — open wizard, select legacy_combo, see all three options, switch languages, confirm French copy displays.

---

## 9. Phase 6 — End-to-end verification

### 9.1 Verification matrix
| Scenario | Expected | Verification |
|---|---|---|
| Legacy combo import with default options | Full schedule generated (current behavior) | Existing integration test |
| Legacy combo import with `skipPaymentSchedule=true` | Lease created, zero payments | New integration test |
| Legacy combo import with `generateScheduleFromDate=2024-01-01`, lease start=2017 | Payments only for 2024+ | New integration test |
| Legacy combo import with malformed `lease_recurring_fees` | Lease created without fees, warning in result.Metadata | New integration test |
| Renter-payments import with opening_balance on lease that has NO generated payments | Ledger entry created | New integration test (Phase 4) |
| Renter-payments import with opening_balance on lease that HAS generated payments | Existing behavior preserved | Existing test (regression guard) |

### 9.2 Final commands
- `make test-unit` — green.
- `make test-integration` — green.
- `cd frontend/maagi-ui && npm run test:unit && npm run type-check && npm run build` — all green.
- Frontend smoke: dev server, walk through wizard, test each radio option.
- Backend smoke (if dev env available): run a Butler-shape import with `skipPaymentSchedule=true`, verify zero payments via direct DB query.

### 9.3 Tracker update + handoff
After Phase 6 closes:
- Mark all phases complete in `PROGRESS_TRACKER.md`.
- Update the proposal doc's revision history with "implemented in YYYY-MM-DD".
- Update the project memory if any new convention emerged.

---

## 10. Fan-out plan (post-approval)

Once this plan is approved, work fans out as follows:

| Phase | Agent type | Can run in parallel with |
|---|---|---|
| 1 | backend-api-architect | (none — foundation) |
| 2 | backend-api-architect | (depends on 1) |
| 3 | backend-api-architect | 4, 5 |
| 4 | backend-api-architect | 3, 5 |
| 5 | vue-frontend-architect | 3, 4 |
| 6 | (orchestrator) | (gates everything) |

**Coordination protocol:**
- Each agent gets the relevant phase section from this PLAN, the matching `PROGRESS_TRACKER` entry, the project conventions (CLAUDE.md, CLAUDE-API-GUIDELINES.md, memory), and a clear "stop here" boundary.
- Each agent must update `PROGRESS_TRACKER.md` on completion with: files changed, test commands run, output snippets, and any deviations from the plan.
- Orchestrator (me) verifies each agent's claimed work by reading the actual diff, running the test commands, and updating the tracker with verification results.
- No agent advances to a downstream phase. Orchestrator decides dispatch order based on completion + dependency.

---

## 11. Risks

### 11.1 Renter-payments ledger integration
Phase 4 is the highest-uncertainty item. The exact ledger service signature for "post opening balance without a payment anchor" needs investigation during implementation — there may not be a clean existing method, in which case Phase 4 needs to add one. If the work expands significantly, split into 4a (investigation + design) and 4b (implementation).

### 11.2 Frontend wizard state already complex
`BulkImportWizard.vue` is already a multi-step wizard with per-type options. Adding a third pattern (after standard + tax_records) is fine but worth watching: if logic exceeds ~30 lines, extract to `LegacyComboOptionsPanel.vue` for testability.

### 11.3 French translations
French translations are a MUST per operator instruction — Phase 5 cannot close until every new key has a complete French translation in `fr/import.json`. No English-only fallback. If a French speaker isn't immediately available, dispatch the frontend agent with explicit instructions to draft idiomatic French and flag the strings for human review in the tracker, but the keys must ship populated.

### 11.4 Schedule-failure surfacing requires LeaseResponse change
Phase 3's "surface schedule failures" item requires extending the `LeaseResponse` returned by `CreateLease`. If that response is widely consumed (it likely is), the addition is non-breaking (new field, omitempty) but worth a quick scan during implementation.

---

## 12. Out of scope (parked)

- Per-row `lease_skip_payment_schedule` CSV column (proposal §4.3) — defer to next quarter.
- Status-aware default (terminated/expired skip) (§4.4) — defer pending customer feedback on Phase A behavior.
- Configurable backdated payment status (§4.6) — niche; revisit when asked.
- Dry-run / preview mode (§4.7) — defer.
- In-flight cleanup runbook — not needed (customer will re-import).
