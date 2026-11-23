# Financial Control Center + Collections clearance — build-ready design & viability

**Status:** Design proposal (build-ready). Specs the two real builds of the §11 Finance remap — the
payment **clearance gate** (#3: "only compensated funds disbursable") and the **Financial Control Center**
cockpit (mockup p31) — grounded in a 2026-10-17 finance-domain survey, with a **viability assessment** of
the mockup's ideas against MAAGI's actual model (what's viable as-is, what needs tweaking, what to defer).

**Relates to:** [`dashboard-positioning-and-financial-operations-review.md`](./dashboard-positioning-and-financial-operations-review.md) §11; [`dashboard-positioning-implementation-plan.md`](./dashboard-positioning-implementation-plan.md) (Finance remap); the shipped per-receipt clearance [`leases/payment-async-clearance/README.md`](./leases/payment-async-clearance/README.md); mockup `PMS_Dashboard_Positioning_Detailed_Companion` p31–32.

## Revision History

| Date | Change |
|------|--------|
| 2026-10-17 (rev 3) | **Implementation reality + sequencing correction (what actually shipped).** Build order was **reversed vs §6 rev 2**: the clearance gate ships **after** the Collections read, not before. Reason (grounded): on invoice-first the owner-collection credit legs are posted by the invoice-ledger feeder, which is **flag-OFF in prod** — an eager/ungated gate would read a ~0 cleared balance and **block every owner payout**. So **F2a = Collections read-only workspace first**, then **F2b-B = the gate behind a global flag, default OFF** (owner payees only), with the money-moving **owner wave-batch activation (F2b-A) deferred** to its own approved step. The per-owner cleared-funds balance is **DERIVED on read** over the existing append-only `financial.ledger_entries` — **no new table** (resolves the rev-2 open "materialized vs derived" question). Ledger facts corrected: the owner credit leg has **category `rent_collection`** (`owner_rent_collection` is its *source_type*, not a category); the owner payout leg is **category `owner_period_payout`, entry_type `payment`, amount stored NEGATIVE** — so cleared = Σ`rent_collection` − Σ`owner_period_payout` is a **signed** sum, not a naive `SUM`. Disbursement-create permission is **`financial:create`** (not `disbursements:prepare`); the cleared-funds read endpoint reuses **`agency_financials:view`**. Flags are **process-global**, not per-tenant. |
| 2026-10-17 (rev 2) | **Decisions + `rent_payments`-deprecation correction.** DB-confirmed `rental.rent_payments` is **already dead on invoice-first** (0 rows DB-wide incl. KCRA; money lives in `financial.payments`/`payment_allocations`) — so the clearance signal is NOT `rent_payments.clearance_status` but **`financial.payments.status`** (invoice-first already runs a clearance gate: `InvoicePaymentService.WithClearanceGate` — `pending`=staged/uncleared, `completed`=cleared+correlated+disbursable). Deprecation = guard the one ungated writer (manual `/api/v1/rent-payments`). User decisions applied: bank-feed **not** needed (manual per-receipt sufficient → "Reconciled" is a relabel); month-end close = a **checklist** (not pure-derived, not a period-lock); account-statement status = **derived**; disbursable funds = a **per-owner cleared-funds ledger**. |
| 2026-10-17 | Initial build-ready design: clearance gate reuses the existing `rent_payments.clearance_status`; the mockup's 6-state Collections pipeline is modeled as a **derived view** over MAAGI's orthogonal status axes (not a new linear state machine); bank↔receipt "Reconciled" and the formal month-end **close** are flagged as rethink/defer; Control Center modeled on the existing `GetAgencyOverview` aggregator + KPI snapshot store. Viability verdicts per idea. |

---

## 1. Current state (grounded)

- **Two payment entities — do not conflate.** `financial.payments` (gateway/provider txn; `PaymentStatus` pending/processing/completed/… `payment.go:104`) and **`rental.rent_payments`** (the rent receipt; bridged 1:1 via `PaymentID`). The receipt is where money-lifecycle lives.
- **A per-receipt async-clearance model ALREADY EXISTS and is shipped** on `rental.rent_payments`: `ClearanceStatus` ∈ **`pending`/`cleared`/`reversed`** (`rent_payment.go:17,156`), with `ClearedAt/By`, `ReversedAt/By`, `UnappliedAmount`, pending-intent fields, a per-event audit log (`rental.rent_payment_events`), selective per-cheque clearance, and a full spec (`payment-async-clearance/README.md`). Imports force `cleared`. Default on new rows = `cleared` (back-compat).
- **Allocation/matching exists** — `payment_allocations` + `AllocatePayment`→`Invoice.ApplySettlement` (`payment_allocation.go:65`).
- **"Reconciliation" today is import↔schedule, NOT bank↔receipt** (`reconciliation_run.go`, `reconcile_worker.go` = backfill invoices + drain prepaid credit). **No bank-statement↔receipt reconciliation exists anywhere.**
- **Disbursement has no funds-availability check.** `DisbursementService.Create` (`disbursement_service.go:197`) validates payee/method only; readiness = its own lifecycle (draft→pending_signature→…). Owner payout is computed from **aggregate balances** (`payment_batch_summary_reader.go:89` sums `rent_payments.paid_amount` with **no `clearance_status` filter**) — and that payout-batch path is **dormant/unrouted**.
- **Reporting aggregator to extend:** `KPITrackerService.GetAgencyOverview` (`agency_overview_service.go:171`) — narrow consumer-owned ports + a **daily KPI snapshot store** (`kpi_snapshot_store.go`). Plus `/disbursements/kpis`, `/payments/center-kpi`, `CollectionRateReader`.
- **No month-end close / accounting-period / period-lock concept exists anywhere.**
- **Deadlines** can source from the existing tenant schedules (`messaging.tenant_schedules`, `GenerationSchedule`: renter day-25, owner day-28).

---

## 2. Viability assessment (the mockup vs MAAGI)

| Mockup idea | Verdict | Tweak / why |
|---|---|---|
| **6-state Collections pipeline** (Flagged→Received→Reconciled→Allocated→Matched→Compensated) | **Viable with a tweak** | MAAGI's reality is **orthogonal axes** (`financial.payments.status` × allocation presence), not one linear machine. Model the 6 states as a **derived display label** over existing fields — do **not** add a new 6-value enum. "**Reconciled**" = the existing manual confirm step; **bank-feed matching is NOT needed** (user: a manual process confirms transfers with the bank). |
| **"Compensated → disbursable" gate (#3)** | **Viable, valuable — SHIPPED (F2b-B, flag OFF)** | Reuse **`financial.payments.status='completed'`** (invoice-first already stages async methods as `pending` and clears to `completed` via `InvoicePaymentService.WithClearanceGate`) — **NOT** `rent_payments.clearance_status` (dead on invoice-first). The per-owner cleared-funds balance is **DERIVED on read** over the existing `financial.ledger_entries` owner legs (Σ`rent_collection` − Σ`owner_period_payout`) — **no new table**. Gate lives at disbursement creation behind a **global flag, default OFF** (see §3). Optional `cleared_at`/`clearance_reference` on `financial.payments` only if a distinct cleared-vs-completed marker is later needed. |
| **"Reconciled" = bank↔receipt matching** | **Rethink / likely defer** | No bank-feed/statement matching exists, and OHADA agencies often confirm receipts manually (the shipped per-cheque clearance already covers "funds confirmed"). A true bank-reconciliation layer (`bank_statement_lines` + matching) is a large net-new build of debatable near-term value — **present "Reconciled" as the existing manual-confirm step, defer bank-feed matching** to its own proposal. |
| **Control Center cockpit** | **Viable** | Strong scaffolding (`GetAgencyOverview` + snapshot store + `/disbursements/kpis` + `CollectionRateReader`). New aggregation, established pattern. |
| **Month-end close** | **Build as a CHECKLIST (user decision)** | Not a ledger period-lock, and more than pure-derived: a **configurable end-of-month checklist** (close tasks + completion tracking) to assess overall progress, with "blocking exceptions" surfaced as checklist items. New lightweight `period_close`/checklist entity + state; **no ledger period-lock** (defer that to a dedicated accounting proposal). |
| **Priority exceptions (cross-type)** | **Viable** | Aggregate existing signals — `needs_reconciliation` payments, blocked/stuck disbursements, statement sending errors, overdue SLA items — into one list. New read, moderate. |
| **Upcoming deadlines calendar** | **Viable** | Source from `messaging.tenant_schedules`/`GenerationSchedule`; add a couple of schedule types (deposit close, batch approval). Low risk. |

**Headline:** the cockpit and the clearance gate are viable on MAAGI's existing model; the two things to **not** copy literally are the **linear 6-state pipeline** (make it a derived view) and the **formal month-end close** (make it derived progress, defer the period-lock).

---

## 3. Build 1 — Clearance gate (#3) · Med  (on `financial.*`, NOT `rent_payments`) — **SHIPPED as F2b-B (flag OFF)**

**Reuse, don't reinvent.** On invoice-first the clearance signal is **`financial.payments.status`** — `InvoicePaymentService.WithClearanceGate`/`shouldStageForClearance` already stage async methods (cheque/transfer) as `pending` (recorded, not correlated → invoice stays unpaid) and `ClearInvoiceSettlement` transitions `pending → completed` (correlated + settled). So `completed` = cleared + disbursable. `rental.rent_payments.clearance_status` is the *schedule-mode* legacy equivalent and is dead on invoice-first — **do not build on it.**

1. **Per-owner cleared-funds balance — DERIVED on read, no new table (user decision, refined).** The owner's cleared, disbursable balance is computed on demand over the existing append-only `financial.ledger_entries` owner legs: **`Available = Σ(category='rent_collection') − Σ(category='owner_period_payout')`**, scoped `account_type='owner'` + `account_id ∈ owner_accounts(owner_id=…)`. These legs are **already posted** by the invoice-ledger feeder (`InvoiceLedgerPoster.postOwnerAgencyLegsForAllocation` credits `rent_collection` when an allocation clears; the payout debit posts on disbursement `deposited`), so **no new table and no new write-path** is needed — this is a pure read model (`OwnerClearedFundsReader` + a `SumOwnerClearedFunds` ledger query). It replaces the dormant `payment_batch_summary_reader.go:89` sum (which sums all `rent_payments.paid_amount` with no clearance filter and hard-errors for invoice tenants anyway). **Sign note:** the `owner_period_payout` leg stores a **negative** amount (`entry_type='payment'`), and `rent_collection` stores positive, so the balance is a **signed** category sum, verified against the live ledger — not a naive `SUM(amount)`.
2. **The gate.** In `DisbursementService.Create` (`disbursement_service.go:197`), **owner payees only**: reject when `amount > owner's cleared-funds balance` with `409 INSUFFICIENT_CLEARED_FUNDS`. Behind the **process-global flag `DisbursementClearanceGateEnabled` (default OFF)** — when off, `Create` behaves exactly as before. Disbursement-create permission is `financial:create`; the gate does not change it. (`disbursements:prepare` from the Phase-1 plan is **not** an actual slug.)
3. **⚠ Why OFF, and why Collections-first:** the feeder in (1) only posts `rent_collection` owner legs when the invoice-first flag is ON for the tenant — **OFF by default in prod**. Enabling the gate while the feeder is off would read a ~0 balance and **block every owner payout**. So the gate must stay flag-OFF until the feeder is confirmed ON **per tenant**; because the flag is **process-global** (not per-tenant), turning it on safely in a mixed fleet needs a per-tenant refinement first. This is also why the read-only **Collections workspace (F2a) shipped before** the gate.
4. **Observability.** `GET /api/v1/disbursements/cleared-funds?owner_id=…` (permission `agency_financials:view`) surfaces `{available, collected, paid_out}` so the derived balance is inspectable before the gate is ever enabled.
5. **Funding link (future).** Tie the disbursement to the funding (today `SourceType/SourceID` is free-text, `disbursement.go:156`) so "cleared → disbursable → disbursed" is auditable — not built in F2b-B.
6. **Collections labels (derived, no new enum):** "Compensated" = `payments.status='completed'`; "Funds in transit" = `status='pending'`; "Flagged" = `needs_reconciliation` meta / `unlinked`; "Reconciled" = the manual confirm step (no bank-feed).

**Net-new (F2b-B):** the derived `OwnerClearedFundsReader` + `SumOwnerClearedFunds` query + the flag-gated gate + the observability endpoint. **Reused:** the invoice-first clearance gate (`InvoicePaymentService`), `financial.payments.status`, the already-posted owner `ledger_entries` legs, allocation, the disbursement lifecycle. **Deferred to F2b-A (separate, approved step):** re-sourcing the dormant owner wave-batch off `rent_payments` onto this balance (the money-moving activation), plus the funding link.

### 3b. `rental.rent_payments` deprecation (user directive)
DB-confirmed **dead on invoice-first** (0 rows DB-wide incl. KCRA; all structural writers are `billing_mode != invoice`-gated; invoice-first writes only `financial.*`). **No active invoice-first reader depends on it.** Deprecation = close the one **ungated** door + document:
- Add a **billing-mode guard** to the manual rental payment path — `PaymentService.CreatePayment`/`ProcessPayment` (`payment_lifecycle.go:15,43`) behind `POST /api/v1/rent-payments` (`rental_routes.go:187,200`) — reject/redirect to `invoice-settlement` for invoice-mode tenants/leases. (It won't fire today, but nothing structurally blocks a direct API call.)
- Keep the legacy importer (`renter_payments`) for schedule-mode/rollback only; invoice-first tenants use `renter_payments_invoice` (already writes no `rent_payments` shadow).
- Schedule-mode writers stay as-is for legacy leases (gated, dormant, out of scope).

---

## 4. Build 2 — Financial Control Center aggregation · Med–Large

Model on `KPITrackerService.GetAgencyOverview` (narrow ports + adapters wired in `cmd/api/bootstrap`, no cross-module `/domain` imports). New endpoint `GET /api/v1/reporting/control-center` (or sibling), gated `financial:view`/manager; optionally feed the daily snapshot store for trends.

**Per-KPI data source:**
| Cockpit element | Source | New? |
|---|---|---|
| Amount to pay (owners+suppliers) | `/disbursements/kpis` (`disbursement_handler.go:276`) | reuse |
| Reconciled receipts % | `CollectionRateReader` + reconciled numerator | partial |
| Expected rental income | new query: `SUM(invoices.total_amount)` issued for the period (sibling of `SumPaidRevenueForMonth`, `kpi_reader.go:86`) | **new (small)** |
| Funds in transit | `SUM/COUNT financial.payments WHERE status='pending'` (invoice-first; `rent_payments` is dead) | **new (trivial)** |
| Reconciled receipts (amount) | `SUM financial.payments WHERE status='completed'` in period | **new (trivial)** |
| Receivables to finalize (to-process/to-match/awaiting-recon) | `financial.payments.status='pending'` + `needs_reconciliation`/`unlinked` + `TransactionsToReconcile` (`kpi_reader.go:215`) | counts (new) |
| Payables to prepare (ready/batches/blocked) | `/disbursements/kpis` buckets + owner `PaymentBatch` (dormant) | partial |
| Tenant statements (verified/to-correct/errors) | owner statements have review+delivery status; **renter statements have NO status field** | **new (renter statement status, or derive from delivery)** |
| Priority exceptions (cross-type) | aggregate flagged payments + blocked disbursements + statement errors + overdue | **new (aggregation)** |
| Upcoming deadlines | `messaging.tenant_schedules`/`GenerationSchedule` (+2 new types) | mostly reuse |
| **Cycle stepper** (6 steps) | **derived** from the counts above (statements sent → receivables cleared → payables paid) — no period-lock | derived view |
| **Month-end "close" %** | a **checklist** of configurable close tasks + completion (user decision); blocking exceptions surface as checklist items | **new (checklist entity + state)** |

---

## 5. Build 3/F1 — Collections workspace + Payment Center sub-tabs (lighter)

- **Collections workspace** (p32): tabs All / Follow-up & reminders / Reconciliation / Partial / Exceptions / Import history, over the `rent_payments` + `payment_allocations` + flagged-payments data; the lifecycle is the **derived 6-label view** from §2. Reconciliation tab = the existing import↔schedule run UI (backend exists) — *not* bank matching (deferred).
- **Payment Center sub-tabs** = filter chips over the polymorphic `Disbursement` list (F1, cheap).
- **General Ledger** = relabel Account Ledger (F1, cheap).

---

## 6. Build sequence

Reordered from rev 2 (clearance-gate-first) once grounding showed the gate would block all owner payouts while the invoice-ledger feeder is flag-OFF (see §3.3). Actual order:

1. **F1** (General Ledger relabel + Payment Center sub-tabs + nav gating) — cheap, visible. **✅ shipped.**
2. **F2a — Collections workspace (read-only)** — `GET /api/v1/collections` + the workspace view; surfaces the derived lifecycle labels. Safe to ship first (no money movement). **✅ shipped.**
3. **F2b-B — clearance gate, flag OFF** — derived per-owner cleared-funds read over `ledger_entries` + the owner-payee gate behind `DisbursementClearanceGateEnabled` (default OFF) + the observability endpoint. **✅ shipped.** Inert until the flag is flipped per tenant.
4. **F2b-A — owner wave-batch activation (money-moving, separate approval)** — re-source the dormant owner wave-batch (`payment_batch_service.go` / `payment_batch_summary_reader.go:89`) off `rent_payments` onto the derived balance, and make the gate load-bearing. Needs the invoice-ledger feeder ON per tenant and a per-tenant flag path (the current flag is process-global). **⏳ deferred — do not enable without explicit sign-off.**
5. **Control Center (Build 2)** — the capstone cockpit aggregating 1–4 + statements.
6. **(Deferred, separate proposals):** bank↔receipt reconciliation; formal month-end close / period-lock.

---

## 7. Decisions (2026-10-17) & remaining open items

**Decided (user):**
- **Bank reconciliation:** manual per-receipt clearance is sufficient — a manual process confirms transfers with the bank. ⇒ "Reconciled" is a **relabel** of the existing confirm step; **bank-feed matching not built**.
- **Month-end close:** formalize as a **checklist** (end-of-month task list + completion to assess overall progress) — **not** a ledger period-lock.
- **Account-statement status:** **derived** (the statement is computed; no status column on `financial.renter_statements`).
- **Disbursable-funds granularity:** a **per-owner cleared-funds** balance (not a point-in-time computed check).
- **Materialized vs derived (RESOLVED, rev 3):** **derived-on-read**, no new table — the owner legs are already in `financial.ledger_entries`, so `SumOwnerClearedFunds` reads them directly. Revisit materialization only if the read becomes a hot path.

**Still open:**
- **Per-tenant gate activation:** the clearance flag is **process-global**; enabling it safely in a mixed fleet (some tenants invoice-first, some not) needs a per-tenant flag path, since the gate only makes sense where the invoice-ledger feeder is ON (else it blocks all owner payouts). Blocker for F2b-A.
- Close-checklist: which tasks are standard vs tenant-configurable.
- Whether a distinct `cleared_at`/`clearance_reference` on `financial.payments` is needed beyond `status='completed'`.
