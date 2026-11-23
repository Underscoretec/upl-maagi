# Dry-Run Preview for Legacy Combo Import — Implementation Plan

**Status**: Draft — awaiting approval
**Date created**: 2026-05-16
**Live progress**: [`PROGRESS_TRACKER.md`](./PROGRESS_TRACKER.md)
**Proposal**: [`../../../../proposals/agency/bulk-import/legacy-migration/payment-schedule-generation/README.md`](../../../../proposals/agency/bulk-import/legacy-migration/payment-schedule-generation/README.md) §4.7
**Trigger**: Operator needs to know "what would actually get created" before committing a Butler-shape import. Today's options (`POST /api/v1/import/validate` and `validate_only=true`) only check schema/required-field validity; neither produces a per-entity impact summary or simulates payment-schedule generation.

---

## 1. Overview

Promote proposal §4.7 (preview/dry-run mode) from deferred to implemented, **MVP scope only**: legacy_combo import + the preview-report UI. Uses Option A from the scoping discussion — "plan-only mode": each processor short-circuits before Create calls, emits a "would-create" record, and a job-level aggregator builds a preview report.

**Scope (this plan):**
- Honor `ProcessOptions.DryRun` (currently defined but unused) in the legacy_combo processor.
- Add a per-row `WouldCreate` payload on `ProcessResult`.
- Build a job-level preview report from per-row results.
- Extend the existing `GET /api/v1/imports/jobs/:id/report` endpoint with a `preview` section.
- Frontend: add a "Run as preview (no changes saved)" toggle on the legacy_combo wizard panel + a preview report view on the import history detail.
- EN + FR i18n for all new strings.

**Out of scope (deferred):**
- Other processors (renter_payments, owner_disbursements, expenses, prospect). The infrastructure (ProcessOptions/ProcessResult/orchestrator) is built generically so adding them later is incremental work.
- True transactional dry-run (Option C). MVP catches application-level issues (validation, lookups, fee parsing, schedule planning); it does NOT catch DB constraint violations.
- "Sample real-create with rollback" hybrid (Option B). Defer until plan-only mode proves insufficient in practice.

**Effort target:** ~2 days end-to-end (~16h).

---

## 2. Engineering Principles (non-negotiable)

### 2.1 Test-backed code
Every change ships with passing unit tests. Backend changes also run `make test-unit` + `make test-integration` clean per phase. Frontend ships with Vitest unit tests.

### 2.2 API compliance ([`CLAUDE-API-GUIDELINES.md`](../../../../../CLAUDE-API-GUIDELINES.md))
- New response fields use explicit `json:"snake_case"` tags.
- `presentation.SendSuccessResponse` / `SendErrorResponse` for all handler responses.
- Tenant + user context extraction from JWT.
- New `preview` section on the existing report endpoint is additive (non-breaking — old clients ignore unknown keys).

### 2.3 Follow existing patterns
- `DryRun` field already exists in `ProcessOptions` (`import_processor.go:41`) — already unused. We start honoring it.
- New `ProcessResult.WouldCreate` field follows the same map-of-interface pattern as `Metadata`.
- Frontend toggle extends the existing `LegacyComboOptionsPanel.vue` (created by the previous phase).
- Preview report view mirrors the existing import-detail layout in `ImportHistoryView.vue`.

### 2.4 No schema changes
All new state is runtime (in-memory aggregation + a preview field on the report response). Goose migrations are NOT needed.

### 2.5 i18n parity
Every new user-facing string ships with English + French. French is non-negotiable per operator instruction. Suggested translations included in §6.4.

### 2.6 Backwards compatibility
- `DryRun` defaults to false → existing imports unchanged.
- The new `preview` field on the report endpoint is `omitempty` and only populated when the job was run with `DryRun=true`.

---

## 3. Phase decomposition

```
Phase 1 — Backend foundation (sequential; blocks 2 and 3)
   ├─ ProcessResult gets WouldCreate field
   ├─ LeaseService gets PreviewPaymentSchedule helper
   └─ Legacy combo processor: dry-run branches at every find-or-create
              │
              ├──► Phase 2 — Aggregator + API (depends on 1; independent of 3)
              │       ├─ Orchestrator builds preview report from per-row WouldCreate
              │       └─ Report endpoint surfaces preview section
              │
              └──► Phase 3 — Frontend (depends on 1's option name finalization; independent of 2)
                      ├─ Wizard toggle: "Run as preview" on legacy_combo panel
                      ├─ Import-detail preview report view
                      └─ EN + FR i18n
                              │
                              ▼
                      Phase 4 — End-to-end verification (depends on 2 and 3)
```

---

## 4. Phase 1 — Backend foundation

### 4.1 Files
- `internal/modules/import/domain/import_processor.go` — extend `ProcessResult` with `WouldCreate map[string]interface{}`.
- `internal/modules/rental/application/services/lease_service.go` — add `PreviewPaymentSchedule` helper (no DB writes).
- `internal/modules/import/infrastructure/processors/legacy_combo_import_processor.go` — add dry-run branches.
- Test files for each.

### 4.2 Changes

**`ProcessResult` extension:**
```go
type ProcessResult struct {
    Success          bool
    Action           ImportAction
    EntityID         *domain.ID
    ValidationErrors []ValidationError
    ProcessingErrors []ProcessingError
    Metadata         map[string]interface{}

    // Populated only when options.DryRun is true. Carries per-row impact
    // facts (entity type, would-use-existing vs would-create, payment
    // schedule projection). The orchestrator aggregates these into a
    // job-level preview report.
    WouldCreate map[string]interface{}
}
```

**`LeaseService.PreviewPaymentSchedule` helper:**
```go
// PreviewPaymentSchedule returns what generatePaymentSchedule WOULD create
// without persisting anything. Honors the same fromDate + SuppressPaymentGeneration
// semantics as the live schedule generator.
type PaymentSchedulePreview struct {
    Count           int             `json:"count"`
    EarliestDueDate time.Time       `json:"earliest_due_date"`
    LatestDueDate   time.Time       `json:"latest_due_date"`
    TotalAmountDue  domain.Money    `json:"total_amount_due"`
    Suppressed      bool            `json:"suppressed"`     // true when caller set SuppressPaymentGeneration
}

func (s *LeaseService) PreviewPaymentSchedule(
    lease *rentalDomain.Lease, fromDate *time.Time, suppressed bool,
) PaymentSchedulePreview
```

Implementation mirrors `generatePaymentSchedule`'s loop EXACTLY (same first-month adjustment, same end-date guard, same currentDate += 1 month, same charge calculation) but counts + sums instead of creating. Pure function — no `ctx`, no DB, no errors. Trivial to test.

**Legacy combo processor dry-run branches:**

The processor today has find-or-create helpers (`ensureOwnerExists`, `ensurePropertyExists`, `ensureUnitExists`, `ensureRenterExists`, plus `createLease` and friends). For each, add an early-exit when `options.DryRun=true`:

```go
if options.DryRun {
    // Run the FIND part as normal (catches existing entities)
    if existingID, found := p.findExistingOwner(ctx, record); found {
        markWouldUseExisting(result, "owner", existingID)
        return existingID, nil
    }
    // Otherwise mint a synthetic UUID and track as "would create"
    syntheticID := domain.NewID()
    markWouldCreate(result, "owner", syntheticID, ownerSummaryFromRecord(record))
    p.ownerCache[legacyOwnerID] = syntheticID  // so downstream rows reuse it
    return syntheticID, nil
}
// ... existing create path
```

This pattern repeats for each entity type. The synthetic UUIDs ensure downstream code that references the entity (e.g., creating a property under an owner) doesn't break.

For the lease-creation block, instead of calling `LeaseService.CreateLease`:
```go
if options.DryRun {
    syntheticLeaseID := domain.NewID()
    preview := s.leaseService.PreviewPaymentSchedule(
        constructedLeaseForPreview, options.GenerateScheduleFromDate, options.SkipPaymentSchedule,
    )
    result.WouldCreate["lease"] = map[string]interface{}{
        "lease_id":           syntheticLeaseID.String(),
        "payment_schedule":   preview,
        "monthly_rent":       monthlyRent,
        "start_date":         startDate,
        "end_date":           endDate,
    }
    return syntheticLeaseID, nil
}
```

### 4.3 Tests

In the domain test file:
- `TestProcessResult_WouldCreate_NilByDefault` — zero-value behavior unchanged.

In `lease_service_test.go`:
- `TestPreviewPaymentSchedule_MatchesGenerateForSimpleCase` — set up a lease, call `PreviewPaymentSchedule`, assert count + dates match what `generatePaymentSchedule` would produce. (Run them side-by-side against a mock paymentRepo to cross-validate.)
- `TestPreviewPaymentSchedule_HonorsSuppress` — when `suppressed=true`, returns `Count=0, Suppressed=true`.
- `TestPreviewPaymentSchedule_HonorsFromDate` — when `fromDate` is between start and end, count matches the truncated range.

In `legacy_combo_import_processor_test.go`:
- `TestProcessRecord_DryRun_NoEntitiesCreated` — set `options.DryRun=true`, assert no `Create*` methods on any service mock are called.
- `TestProcessRecord_DryRun_WouldCreateMetadataPopulated` — assert `result.WouldCreate` contains entries for owner/property/unit/renter/lease.
- `TestProcessRecord_DryRun_ExistingOwnerReused` — set up cache with an existing owner, assert `WouldCreate["owner"]` reflects "would_use_existing".
- `TestProcessRecord_DryRun_PaymentSchedulePreviewIncluded` — assert the lease's `WouldCreate` includes a `payment_schedule` summary with count + dates.
- `TestProcessRecord_NonDryRun_WouldCreateNil` — regression: default options leave `WouldCreate` nil.

### 4.4 Acceptance
- `go build ./...` clean.
- `make test-unit` green.
- `make test-integration` green.
- All 5 dry-run unit tests pass.

### 4.5 Estimated effort
**~6 hours** (largest chunk of the MVP). Most of the work is the per-entity dry-run branches in the legacy combo processor.

---

## 5. Phase 2 — Aggregator + API endpoint

### 5.1 Files
- `internal/modules/import/application/services/import_orchestrator.go` — aggregate per-row `WouldCreate` into a job-level preview report.
- `internal/modules/import/interfaces/http/handlers/import_handler_v2.go` — extend `GetJobReport` to surface the preview.
- Tests for both.

### 5.2 Changes

**Aggregator** — after the processor loop runs in `import_orchestrator.go`:
```go
type PreviewReport struct {
    DryRun           bool                       `json:"dry_run"`
    TotalRows        int                        `json:"total_rows"`
    ValidRows        int                        `json:"valid_rows"`
    RejectedRows     int                        `json:"rejected_rows"`
    RejectionReasons map[string]int             `json:"rejection_reasons,omitempty"`
    WouldCreate      map[string]int             `json:"would_create"`        // entity_type → count
    WouldUseExisting map[string]int             `json:"would_use_existing"`  // entity_type → count
    PaymentSchedule  *PaymentScheduleAggregate  `json:"payment_schedule,omitempty"`
    Warnings         []PreviewWarning           `json:"warnings,omitempty"`
}

type PaymentScheduleAggregate struct {
    TotalPayments    int          `json:"total_payments"`
    TotalAmount      domain.Money `json:"total_amount"`
    EarliestDueDate  *time.Time   `json:"earliest_due_date,omitempty"`
    LatestDueDate    *time.Time   `json:"latest_due_date,omitempty"`
    SuppressedLeases int          `json:"suppressed_leases"`
}
```

The aggregator iterates `[]ProcessResult`, sums counts per entity type, accumulates payment schedule, collects warnings (already in result.Metadata from the Phase 3 work). Stored on the `ImportJob` (in-memory result) or returned alongside the existing report — TBD by the implementing agent based on what's cleanest given the orchestrator's existing structure.

**Report endpoint** — `GetJobReport` at `import_handler_v2.go:376`:
- Add a `preview` field to the response, populated only when the job's `processing_options.dry_run` was true.
- Existing report fields stay unchanged.

### 5.3 Tests
- `TestOrchestrator_DryRunJob_AggregatesPreview` — feed mock processor results, assert the aggregate counts + payment schedule are correct.
- `TestOrchestrator_NonDryRunJob_NoPreviewSection` — regression guard.
- `TestGetJobReport_DryRun_IncludesPreview` — handler test verifying the JSON response carries the preview block.
- `TestGetJobReport_NonDryRun_NoPreviewKey` — regression.

### 5.4 Acceptance
- `make test-unit` green.
- `make test-integration` green.
- Handler test confirms snake_case JSON keys + presentation helpers used (per CLAUDE-API-GUIDELINES).

### 5.5 Estimated effort
**~4 hours**.

---

## 6. Phase 3 — Frontend: toggle + preview report view

### 6.1 Files
- `frontend/maagi-ui/src/features/import/components/LegacyComboOptionsPanel.vue` — add the dry-run toggle.
- `frontend/maagi-ui/src/features/import/components/BulkImportWizard.vue` — wire the toggle into `options`.
- New: `frontend/maagi-ui/src/features/import/components/ImportPreviewReport.vue` — renders the preview report.
- `frontend/maagi-ui/src/features/import/views/ImportHistoryView.vue` — show the preview report when the job's report payload contains a `preview` section.
- `frontend/maagi-ui/src/locales/enhanced/en/import.json` — new keys.
- `frontend/maagi-ui/src/locales/enhanced/fr/import.json` — French translations of every new key (mandatory).
- Vitest tests for the new component + the toggle wire-up.

### 6.2 UI design

**Toggle on the wizard's legacy_combo panel** (extends Phase 5 work):
```
┌──────────────────────────────────────────────────────────┐
│ Legacy Combo Import — Options                            │
│                                                          │
│ Payment schedule generation                              │
│   (•) Generate full schedule (default)                   │
│   ( ) Skip — I will provide payments separately          │
│   ( ) Generate from a specific date  [ 2024-01-01 ▾ ]    │
│                                                          │
│ ──────────────────────────────────────────────────────── │
│                                                          │
│ ☐ Run as preview (no changes saved)                      │
│   ℹ Reports what would be created without persisting     │
│     anything. Catches validation issues, missing data,   │
│     and payment-schedule impact before you commit.       │
└──────────────────────────────────────────────────────────┘
```

**Preview report view** — shown on the import-detail page when the job's report payload has a `preview` section:
```
┌──────────────────────────────────────────────────────────┐
│ ⚠ This was a preview run. No data was saved.             │
│                                                          │
│ Summary                                                  │
│   Total rows:          719                               │
│   Valid rows:          715                               │
│   Rejected rows:       4    (see breakdown below)        │
│                                                          │
│ Would create                                             │
│   Owners:              115                               │
│   Properties:          280                               │
│   Units:               472                               │
│   Renters:             628                               │
│   Leases:              622                               │
│                                                          │
│ Payment schedule                                         │
│   Total payments:      12,504                            │
│   Total amount due:    1,850,000,000 XOF                 │
│   Earliest due date:   2017-01-15                        │
│   Latest due date:     2026-12-15                        │
│                                                          │
│ Rejection reasons                                        │
│   • owner_email is required          × 4                 │
│                                                          │
│ Warnings (3)                                             │
│   • Row 165 — recurring_fees parse failure: ...          │
│   • Row 187 — recurring_fees parse failure: ...          │
│   • ...                                                  │
└──────────────────────────────────────────────────────────┘
```

### 6.3 Wire-up
In `BulkImportWizard.vue`'s `doStartImport`:
```ts
if (selectedType.value === 'legacy_combo') {
  // ... existing payment schedule mode wiring
  if (dryRun.value) {
    options.dryRun = true
  }
}
```

### 6.4 i18n keys (mandatory parity)

`en/import.json`:
```json
{
  "wizard": {
    "legacyCombo": {
      "dryRunLabel": "Run as preview (no changes saved)",
      "dryRunHelp": "Reports what would be created without persisting anything. Catches validation issues, missing data, and payment-schedule impact before you commit."
    }
  },
  "preview": {
    "banner": "This was a preview run. No data was saved.",
    "summary": "Summary",
    "totalRows": "Total rows",
    "validRows": "Valid rows",
    "rejectedRows": "Rejected rows",
    "wouldCreate": "Would create",
    "wouldUseExisting": "Would use existing",
    "owners": "Owners",
    "properties": "Properties",
    "units": "Units",
    "renters": "Renters",
    "leases": "Leases",
    "paymentSchedule": "Payment schedule",
    "totalPayments": "Total payments",
    "totalAmount": "Total amount due",
    "earliestDueDate": "Earliest due date",
    "latestDueDate": "Latest due date",
    "suppressedLeases": "Leases with schedule suppressed",
    "rejectionReasons": "Rejection reasons",
    "warnings": "Warnings"
  }
}
```

`fr/import.json` (suggested idiomatic French):
```json
{
  "wizard": {
    "legacyCombo": {
      "dryRunLabel": "Exécuter en mode aperçu (aucune modification enregistrée)",
      "dryRunHelp": "Indique ce qui serait créé sans rien enregistrer. Détecte les problèmes de validation, les données manquantes et l'impact sur le calendrier de paiement avant de confirmer."
    }
  },
  "preview": {
    "banner": "Cette exécution était un aperçu. Aucune donnée n'a été enregistrée.",
    "summary": "Résumé",
    "totalRows": "Lignes totales",
    "validRows": "Lignes valides",
    "rejectedRows": "Lignes rejetées",
    "wouldCreate": "Serait créé",
    "wouldUseExisting": "Réutiliserait l'existant",
    "owners": "Propriétaires",
    "properties": "Biens",
    "units": "Unités",
    "renters": "Locataires",
    "leases": "Baux",
    "paymentSchedule": "Calendrier de paiement",
    "totalPayments": "Total des paiements",
    "totalAmount": "Montant total dû",
    "earliestDueDate": "Première échéance",
    "latestDueDate": "Dernière échéance",
    "suppressedLeases": "Baux avec calendrier supprimé",
    "rejectionReasons": "Motifs de rejet",
    "warnings": "Avertissements"
  }
}
```

### 6.5 Tests
- Vitest: toggle off → `options.dryRun` not in payload.
- Vitest: toggle on → `options.dryRun=true` in payload.
- Vitest: `ImportPreviewReport.vue` renders all sections from a mock preview payload.
- Vitest: `ImportPreviewReport.vue` does not render `paymentSchedule` block when the field is absent.
- Vitest: language switch EN ↔ FR confirms both translations are present.

### 6.6 Acceptance
- `npm run test:unit` green.
- `npx vite build` succeeds.
- Manual dev-server smoke: toggle the dry-run option, run a small import, confirm the preview view appears on the import detail page in both EN and FR.

### 6.7 Estimated effort
**~5 hours**.

---

## 7. Phase 4 — End-to-end verification

### 7.1 Verification matrix
| Scenario | Expected | Verified by |
|---|---|---|
| Legacy combo dry-run on a clean 10-row CSV | Preview shows 10 valid, 0 rejected, correct counts per entity, schedule preview matches handwritten expectation | Integration test |
| Legacy combo dry-run on a CSV with 4 invalid rows | Preview shows 6 valid, 4 rejected, rejection reasons populated | Integration test |
| Legacy combo dry-run with `SkipPaymentSchedule=true` | Preview shows `payment_schedule.total_payments=0` and `suppressed_leases > 0` | Integration test |
| Legacy combo dry-run with `GenerateScheduleFromDate=2024-01-01` | Preview shows truncated payment count vs full-schedule run | Integration test |
| Legacy combo dry-run with malformed `lease_recurring_fees` | Preview shows warnings | Integration test |
| Default (non-dry-run) import | Existing behavior unchanged, no `preview` section in report | Existing regression tests |

### 7.2 Commands
- `make test-unit` — green.
- `make test-integration` — green.
- `cd frontend/maagi-ui && npm run test:unit && npx vite build` — green.
- Manual dev-server smoke (if dev env available): wizard → enable dry-run → run small CSV → preview report displays in EN; switch to FR → French copy.

### 7.3 Tracker + handoff
- Mark all phases complete.
- Update proposal §4.7 revision history with "implemented YYYY-MM-DD".
- Update the project memory if any new convention emerged.

### 7.4 Estimated effort
**~1 hour** (consolidating + tracker close).

---

## 8. Fan-out plan (post-approval)

| Phase | Agent type | Can run in parallel with |
|---|---|---|
| 1 | backend-api-architect | (none — foundation) |
| 2 | backend-api-architect | 3 |
| 3 | vue-frontend-architect | 2 |
| 4 | (orchestrator) | (gates everything) |

**Coordination protocol** matches the payment-schedule-generation plan: each agent receives the relevant phase section + project conventions + a clear scope boundary. Each agent updates `PROGRESS_TRACKER.md` on completion. Orchestrator verifies by reading actual diffs and running test commands, then dispatches the next wave.

---

## 9. Risks

### 9.1 Synthetic UUID confusion
Dry-run mints synthetic UUIDs for entities that "would be created." If any downstream code tries to fetch one of these from the DB, it will fail. Mitigation: the dry-run branches short-circuit BEFORE any DB lookup that uses the new ID. The orchestrator must NOT attempt to enrich the result with a DB fetch of those IDs.

### 9.2 Cache pollution
The processor uses caches (e.g., `ownerCache`) to dedupe within a single import. In dry-run mode, synthetic IDs are added to the cache so subsequent rows in the same job can reference them. The cache is per-job and not persisted, so no pollution across jobs. **If the cache IS persisted across jobs (e.g., process-wide), dry-run could leak synthetic IDs.** Implementing agent must verify the cache lifecycle is per-job.

### 9.3 PreviewPaymentSchedule drift
If `generatePaymentSchedule`'s loop changes after we ship, `PreviewPaymentSchedule` must change in lockstep. Mitigation: place them adjacent in `lease_service.go` with a comment cross-reference, and add a unit test that runs both side-by-side against the same lease and asserts identical counts/dates/totals.

### 9.4 French translation quality
Suggested French in §6.4 is drafted to be idiomatic but should be reviewed by a native speaker before production launch. Implementing agent ships the translations as-is (matches the payment-schedule-generation plan's policy) and flags for human review in the tracker.

### 9.5 Frontend coupling to backend report shape
The `ImportPreviewReport.vue` component renders the JSON returned by `GET /api/v1/imports/jobs/:id/report`. If Phase 2 ships a different field structure than the frontend expects, both must reconcile. Mitigation: implementing agents share a TypeScript interface for the preview payload (define in `frontend/maagi-ui/src/types/import.ts`).

---

## 10. Out of scope (parked)

- Other processors (renter_payments, owner_disbursements, expenses, prospect). Adding them is incremental once the infrastructure ships.
- Transactional dry-run (Option C from scoping). Defer until plan-only mode proves insufficient.
- Sampled real-create with rollback (Option B). Same deferral logic.
- Dry-run for ZIP-based document imports. Plan-only mode doesn't validate document attachments cleanly; defer.
- Preview-to-execute "promote" button (one-click "looks good, run it for real"). Operators just re-upload today; the friction is minor.
- Saved preview reports / preview history. The job record already persists; the report endpoint already serves historical jobs.
