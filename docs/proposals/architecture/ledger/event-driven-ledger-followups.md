# Event-Driven Ledger — Post-Launch Follow-Ups

## Revision History

| Date       | Version | Change |
|------------|---------|--------|
| 2026-05-19 | 1.0     | Initial bundle of four follow-ups surfaced while end-to-end testing the Transactions↔Ledger redesign against KCRA disbursement + renter-payment imports. |
| 2026-05-19 | 1.1     | Scope reduction after re-investigation: #3 becomes #3-lite (existing endpoint + JSONB column already in place; orchestrator just isn't persisting per-row errors). #1 becomes #1-lite (admin endpoint, no scheduled cron — atomic fusion in #4 makes the cron redundant). Implementation order changed: #3-lite → #1-lite → #2 → #4. Total effort: ~5 d (down from ~6). |
| 2026-05-19 | 1.2     | **#4 dropped, replaced with #1-full (scheduled cron).** Reasoning: the original #4 (atomic phase fusion) implicitly assumed every rent_payment must have a matching transaction at all times — which conflates two different SoTs. Correct framing: `financial.transactions` is SoT for money movements, `rental.rent_payments` is SoT for lease schedule state. The orphan "problem" is really an agency-UX problem: how long can the agency see an inconsistency between the two views? A scheduled cron (~every 15 min) on top of #1-lite closes that window for ~0.3 d, vs ~3 d for #4. A Prometheus alert was also considered (#5) but rejected — it surfaces drift to ops, not to the agency who actually experiences the inconsistency. Final remaining work: ~1.8 d. |
| 2026-08-05 | 1.3     | **Added Follow-Up #5 — Alt-B expense projection never resolves real account IDs.** Surfaced when the financial `integration_tests` suite was migrated off the shared dev DB onto an isolated testcontainer: `TestWave6_ExpenseLifecycle_AltB_FullFlow` (now a documented skip) fails at the void step because alt-b expense accrual persists placeholder `account_id = transaction_id` and never updates owner/vendor balances. The flag `event_driven_ledger_for_expense_accrual` is ON in prod, so this is a live gap. |

---

## 1. Context

The Transactions↔Ledger redesign (P0–P6, see `docs/architecture/transactions-ledger-event-driven-architecture.md`) shipped the event-driven ledger pipeline in May 2026. End-to-end validation against the KCRA tenant in dev surfaced four gaps that are not blocking the launch but will bite in production. This proposal bundles them so they can be sequenced and staffed together.

| # | Follow-up | Severity | Symptom that surfaced it |
|---|-----------|----------|---------------------------|
| 1 | Tenant-wide pending-payment sweep | High | After clearing data and re-running an idempotent import, 14,005 `rent_payments` rows stayed at `ledger_status='pending'` indefinitely — no automated process re-tries them |
| 2 | `import_row_results` table | High | A 2,281-row disbursement import failed every single row; the per-row error message was only available in a download CSV and transient API logs, not queryable |
| 3 | Atomic phase fusion for imports | Medium | The import is two-phase: write rent_payments → auto-post to transactions. Failures or no-op idempotent re-runs leave the two stores out of sync |
| 4 | Reflection-based startup schema check | Medium | Two migration-vs-model drifts hit in one session (`tax_rate` missing column, `amount` numeric vs jsonb type). The current schema check only validates a hand-curated list of columns |

None of these were caused by the redesign — they're pre-existing soft spots that the new code path is the first to fully exercise. Order is recommended priority (1 and 2 should land first; 3 is the bigger architectural lift; 4 is preventative).

---

## 2. Follow-Up #1 — Tenant-wide Pending-Payment Drain (`#1-lite`)

### Problem

`LedgerPostingService.PostToLedger` only sweeps payments whose `import_job_id` equals the current job. The orchestrator calls it at job completion, so newly-imported rows get processed. But:

- **Failed posts within a job become orphans.** If 100 of 10,000 rows fail to post their transaction, those 100 stay at `ledger_status='pending'` with the old job ID. No automation will retry them.
- **Idempotent re-imports skip the sweep.** Re-running an import with overlapping data is a no-op for `rental.rent_payments` (the row already exists). PostToLedger then fires for the NEW job, looks up payments by NEW job ID, finds zero, exits silently.

In production this would silently accumulate ledger gaps every time anything went sideways during posting. **Already happened in dev** — KCRA has 14,005 orphaned pending rent_payment rows from before the redesign was fully wired.

### Recommendation (`#1-lite` — admin endpoint only, no scheduled cron)

Add a method `PostPendingForTenant(ctx, tenantID)` on `LedgerPostingService` that ignores `import_job_id` and sweeps every payment at `ledger_status='pending'` for the tenant. The existing `idempotency_key` (`import:<job_id>:<payment_id>`) on `financial.transactions` prevents double-posting if the same row somehow gets processed twice.

Expose it as a platform-admin HTTP endpoint:
```
POST /api/v1/imports/post-pending-payments?tenant_id=<uuid>
```

**Deliberately NO scheduled cron.** Once #4 (atomic phase fusion) lands, new orphans cannot be created by imports, so a scheduled sweep becomes redundant. The admin endpoint stays as an emergency drain tool for existing orphans and for any orphans introduced by code paths that #4 doesn't cover.

### Trade-offs

- **+** Drains existing orphans (immediate use: 14,005 KCRA rows)
- **+** Permanent emergency tool — callable on demand by operators
- **+** No scheduled job to maintain; no race-with-import concerns
- **−** Operator must remember to invoke it. Mitigated by Prometheus alert on `count(rent_payments WHERE ledger_status='pending')` over time

### Effort

**~0.2 d** (down from 0.5 d). Wraps the existing `PostToLedger` query, drops the `import_job_id` filter, adds one admin route.

---

## 3. Follow-Up #2 — Surface Per-Row Validation Errors via Existing Endpoint (`#3-lite`)

### Problem

Per-row import failures are not visible in the `GET /api/v1/imports/jobs/:id/report` API today, even though both the endpoint and the persistence column exist. When the 2,281-row disbursement import failed every row with the same `tax_rate` schema error, the operator had to download the error CSV manually because the API returned an empty `errors` array.

### What's already in place

1. **`GET /api/v1/imports/jobs/:id/report`** reads from `job.ValidationErrors` and shapes a response with `{row, column, message, value}` entries — exactly the API surface we want.
2. **`import_jobs.validation_errors`** is a JSONB column on the table; the `Job` GORM model maps it as `[]ValidationError`.
3. **Every processor** populates `result.ValidationErrors` on the result struct passed back to the orchestrator.

### Why it doesn't work today

The orchestrator (`import_orchestrator.go:653`) only reads `result.ValidationErrors[0]` to build a *sample* log line, then drops the rest. It never copies the full slice into `job.ValidationErrors` before the final `Update(job)`. The JSONB column stays empty; the endpoint returns no errors.

### Recommendation

Update the orchestrator to accumulate every row's `result.ValidationErrors` into `job.ValidationErrors` before persisting the job. ~10 line change in one file, plus a regression test.

Post-ledger errors already land in `job.Options["ledger_posting_result"]["errors"]` and the endpoint surfaces them (lines 475-477) — no change needed there.

### Trade-offs

- **+** No schema change, no new endpoint, no new table
- **+** Existing UI download path can be deprecated once the API serves the same data
- **+** Operator can curl `/jobs/:id/report` and immediately see what failed
- **−** JSONB on the job row gets heavy for very-high-failure jobs (~10 MB at 50k failures) — fine for the typical case, revisit if we ever see jobs that big
- **−** Doesn't enable SQL analytics across jobs ("top 10 errors this week"). If we ever need that, add the `import_row_results` table as a follow-up — it's purely additive to this fix.

### Effort

**~0.3 d** (down from 1 d when we thought a new table was needed).

---

## 4. Follow-Up #3 — Scheduled Pending-Payment Drain (`#1-full`)

### Background — why this replaces the original "atomic phase fusion" #4

The v1.0 proposal called for atomic per-row fusion of `rent_payment + transaction + outbox event` into a single DB transaction (then called #4, ~3 d). On further review that was over-engineered. The implicit assumption was *"every rent_payment must always have a matching transaction"* — which conflates two SoTs:

- `financial.transactions` is SoT for **money movements**
- `rental.rent_payments` is SoT for **lease schedule state** (what was billed against the lease)

A rent_payment row at `ledger_status='pending'` isn't broken — it just means "the lease side recorded the payment; the money-movement side hasn't been written yet." That's a perfectly fine eventually-consistent design.

The *real* problem orphans cause is **agency UX**: a property manager opens the renter page (showing rent_payments) and opens the owner balance (computed from ledger entries), and the two don't agree. A Prometheus alert doesn't fix that — alerts go to ops, not to the agency. **What actually fixes it is making the inconsistency window bounded and short.**

### Recommendation

Build on `#1-lite`'s `PostPendingForTenant` admin endpoint with a scheduled per-tenant tick that runs every ~15 minutes. Same code, just wire into the existing scheduler. The agency-visible inconsistency window becomes "at most 15 minutes" instead of "forever".

The admin endpoint stays as the emergency escape valve when an operator needs an immediate drain.

### Trade-offs

- **+** Closes the agency-UX window without any data-model refactor
- **+** Zero new architectural concepts — same code path as the manual drain
- **+** Idempotent: re-running the drain on the same tenant is safe (existing `idempotency_key` guard)
- **−** Window is bounded but non-zero (~15 min worst-case before any orphan gets cleaned)
- **−** Cron load: 1 query per tenant per tick. For ~50 tenants at 15 min cadence = 200 queries/hour. Negligible.

### Effort

**~0.3 d** for the scheduler hook + a metric counting drained rows per run.

### Why not atomic per-row fusion?

It would close the window to zero, but at ~3 d of processor refactor work that:
- Tightens coupling between rental and financial modules (processor reaches into `financial.TransactionService`)
- Introduces per-row DB transactions (slower throughput unless batched, and batching reintroduces partial-failure complexity)
- Has confusing partial-failure semantics inside the atomic block

The scheduled cron gets us 95% of the UX benefit for 10% of the effort. If "≤ 15 min stale" ever becomes intolerable, atomic fusion remains available as a future option.

---

## 5. Follow-Up #4 — Reflection-Based Startup Schema Check

### Problem

`cmd/api/bootstrap/schema_check.go` validates a hand-curated list of columns at startup (Phase 1, shipped in this redesign):

```go
{schema: "financial", table: "transactions", column: "contract_id"},
{schema: "financial", table: "transactions", column: "invoice_id"},
// ... ~12 columns total
```

It only catches what someone remembered to add. It missed:

- `tax_rate` (added to model, never migrated — bit us in this session)
- `amount` type mismatch (model says `jsonb`, DB has `numeric` — bit us in this session)

Both bugs were silently latent for months because the legacy code path didn't fully exercise GORM `Create()` on `financial.transactions`. The new event-driven path is the first caller to send the full model — and broke immediately.

### Recommendation

Replace the curated list with reflection over GORM model types:

```go
// Pseudocode
modelsToCheck := []schema.Tabler{
    &financialDomain.Transaction{},
    &financialDomain.LedgerEntry{},
    // ... (or auto-discover via a registry)
}

for _, model := range modelsToCheck {
    expected := reflectGORMColumns(model)            // walk struct, honor gorm tags
    actual   := queryInformationSchema(model.TableName())
    diff     := compare(expected, actual)
    if len(diff.MissingInDB) > 0 || len(diff.TypeMismatches) > 0 {
        logger.Warn("schema drift detected", ...)
    }
}
```

The check runs at boot, logs warnings (never fatal), and Prometheus-counters drift findings so operators can alert on it.

### Trade-offs

- **+** Catches both bug classes that bit us, at boot, before the first user request
- **+** Auto-extends to new model fields without curation work
- **+** Compatible with our Goose-first migration philosophy (still report-only; never auto-migrates)
- **−** Reflection is fragile when models use embedded types or custom serializers; needs careful handling of edge cases
- **−** May produce false positives in early development (e.g. work-in-progress fields). Mitigated by warn-only behavior

### Effort

~1.5 days. Most of the work is GORM tag introspection (handling `gorm:"type:..."`, `gorm:"-"`, `json:` tags, embedded fields). Existing `cmd/api/bootstrap/schema_check.go` provides the scaffolding.

---

## 5b. Follow-Up #5 — Alt-B Expense Projection Never Resolves Real Account IDs

### Problem

The alt-b expense path (`LedgerService.postExpenseAccrualAltB`, gated by
`event_driven_ledger_for_expense_accrual` — **ON in prod**) creates a
`financial.transactions` row and hands it to `LedgerProjector.ProjectInline`.
The projector's `newEntry()` stamps a **placeholder** `account_id = TransactionID`
("P4 sub-phases will override"), and `LedgerProjector.resolveAccountIDs()` has a
case only for `rent_collection` and `owner_period_payout` — every other category,
including expense accrual (`CategoryVendorPayment` / `source_type=expense_accrual`),
hits `default: return false`.

Consequences for expense accrual/payment/void in alt-b mode:

1. **Both legs are persisted with `account_id = transaction_id`** — not the real
   owner/vendor/agency account IDs. (Confirmed: an owner-bearer accrual writes
   an `owner` leg and a `vendor` leg that share the transaction's own UUID.)
2. **Owner/vendor balances are never updated** — `resolveAccountIDs` returning
   false also skips the balance mutation, so the ledger and account balances
   diverge.
3. **`PostExpenseVoid` fails** with `OwnerAccount not found: <transaction_id>`
   because it loads the account by the placeholder `account_id`.

The alt-b accrual also does not propagate `BearerID` / `VendorID` to the
projector (only `BearerType` + `HasVendor` transient hints are stamped), so even
if `resolveAccountIDs` grew an expense case, it currently has no owner/vendor id
to resolve against.

The **legacy** path (`postExpenseAccrualLegacy`) is correct — it resolves
`ownerAccountRepo.GetByOwnerID` / `vendorAccountRepo.GetByVendorID` and writes
real account IDs directly. Only the event-driven (alt-b) path is affected.

### How it surfaced

Migrating the financial `integration_tests` package off the shared dev DB onto
an isolated, freshly-migrated testcontainer (see
`internal/modules/financial/integration_tests/main_test.go`) made the full
expense lifecycle run for the first time.
`TestWave6_ExpenseLifecycle_AltB_FullFlow` now runs steps 1–2 (accrual + payment
leg shapes) but is **skipped at the void step** with a documented reason. The
skip must be removed as the acceptance test for this follow-up.

### Recommendation

1. Propagate `BearerID` and `VendorID` from `postExpenseAccrualAltB` to the
   projector (transient fields on the transaction, mirroring `BearerType` /
   `HasVendor`, or via `Transaction.Metadata`).
2. Add expense cases to `LedgerProjector.resolveAccountIDs` (keyed on
   `source_type` = `expense_accrual` / `expense_payment` / `expense_void`,
   respecting `BearerType`) that resolve real owner/vendor/agency account IDs and
   apply the balance mutations — matching the legacy shape matrix already
   documented in `inferExpenseAccrualLegs`.
3. Un-skip `TestWave6_ExpenseLifecycle_AltB_FullFlow` and assert the void loads
   the real owner account and reverses balances.

### Severity / risk

**High.** The flag is ON in production, so imported/created expenses on the
event-driven path likely already carry placeholder `account_id`s and un-updated
balances. Assess prod data impact (a backfill/repair may be needed for expenses
already written via alt-b) as part of this follow-up — do not just fix forward.

### Effort

~1.5–2.5 d (projector resolution + id propagation + balance mutation, validated
across all bearer×vendor combinations), plus a data-impact assessment.

---

## 6. Implementation Plan

Recommended order — by ROI per day of work:

| Order | Follow-up | Effort | Status | Justification for ordering |
|:-:|---|:-:|:-:|---|
| 1 | **#3-lite — Surface per-row errors** | 0.3 d | ✅ Done | Tiniest fix; immediate unblock for operators investigating failed imports |
| 2 | **#1-lite — Pending-payment drain endpoint** | 0.2 d | ✅ Done | Drains existing 14,005 KCRA orphans; permanent emergency tool |
| 3 | **#1-full — Scheduled drain cron** | 0.3 d | ✅ Done | Closes the agency-visible inconsistency window to ~15 min |
| 4 | **#2 — Reflection schema check** | 1.5 d | ✅ Done | Cheap insurance; the next migration-vs-model drift WILL happen |
| ~~5~~ | ~~#4 — Atomic phase fusion~~ | ~~3 d~~ | **Dropped** | Replaced by #1-full (see Follow-Up #3 above for reasoning). Remains available as a future option if 15-min staleness becomes intolerable. |
| 6 | **#5 — Alt-B expense projection account-ID resolution** | 1.5–2.5 d | ⛔ Open | High severity; flag ON in prod. Acceptance test exists but skipped: `TestWave6_ExpenseLifecycle_AltB_FullFlow`. |

**Follow-ups #1–#4 complete.** #5 (added 2026-08-05) is open — see §5b.

### Definition of Done (whole bundle)

1. Orphan `ledger_status='pending'` rows in any tenant drop to zero on first sweep run
2. Querying `/api/v1/imports/jobs/{id}/row-results?status=failed` returns the actual per-row error for any historical job
3. Atomic-fused imports produce identical end-state to the two-phase version (validated by snapshot comparison)
4. Restarting the API on a fresh checkout with a deliberately-broken migration logs the drift warning at boot

---

## 7. Cross-References

- `docs/architecture/transactions-ledger-event-driven-architecture.md` — the architecture this builds on
- `docs/proposals/agency/bulk-import/legacy-migration/transactions-and-payment-center/README.md` — the original Alt-B proposal
- `docs/implementation/agency/bulk-import/legacy-migration/transactions-and-payment-center/PROGRESS_TRACKER.md` — what we shipped
- `docs/proposals/operations/disk-pressure-prevention.md` — sibling proposal from the same debug session
- `internal/modules/import/application/services/ledger_posting_service.go` — primary file affected by #1 and #3
- `cmd/api/bootstrap/schema_check.go` — primary file affected by #4
- `internal/infrastructure/database/migrations/20260519170000_add_tax_rate_to_transactions.sql` — example of a drift caught by reflection
- `internal/infrastructure/database/migrations/20260519180000_change_transaction_amount_to_jsonb.sql` — example of a type-mismatch caught by reflection
