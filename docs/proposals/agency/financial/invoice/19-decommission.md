# IF-11 — decommission: retire the shadow `rent_payments` writes

**Status:** Scope / design proposal. Phase 4 of the invoice-first close-out. Now that payment settlement is idempotent (proposal 18, slices 1–3, all shipped), the import's shadow `rent_payments` row is no longer load-bearing for re-import safety and can be retired for invoice-mode leases. Splits the work into what is **safe per-lease now** vs what is **gated on global cutover**, and keeps legacy backfill as a separate track.
**Relates to:** `17-cutover.md` (IF-10; §4 deferred the shadow cleanup here), `18-payment-idempotency.md` (the prerequisite — done), `03-if3-rent-payments-reader-census.md` (writers W1–W4; the read count → 0), [`reimport-invoice-first-behavior.md`](../../../implementation/agency/financial/invoice/reimport-invoice-first-behavior.md) (§7/§8 shadows).

## Revision History

| Date | Change |
|------|--------|
| 2026-08-22 | Initial scope. Writer inventory post-IF-10; Phase A (safe now: stop import shadow for invoice-mode + rehome the unlinked worklist + payment-row dedup) vs Phase B (global, cutover-gated); legacy backfill as a separate track; open decisions. |
| 2026-08-22 | Phase A step 1 (app check) shipped: `financial.payments` payment-row dedup by receipt reference in the go-forward invoice-settlement path (`external_reference`, provider-scoped). DB partial-unique backstop next. |
| 2026-08-23 | Phase A step 1 complete: added the DB partial-unique `uq_payments_manual_receipt` + race backstop in `RecordInvoicePayment`. Next: rehome the unlinked worklist (step 2), then stop the import shadow (step 3). |
| 2026-08-23 | **Step 3 shipped — verify + runbook.** Re-import runbook checklist retargeted to the invoice-native importer (rent_payments=0 strict; settled payment ⇒ financial.payments + allocation; unlinked worklist + stable-ref checks now read financial.payments); §4 payments step + §7 caveat updated to name the two importers and the rollback switch. Registration integration test added. Phase A complete; Phase B (drop feeder/table) stays global-cutover-gated. |
| 2026-08-23 | **Step 2 shipped — the invoice-native importer.** New `EntityTypeRenterPaymentsInvoice` processor (`RenterPaymentInvoiceImportProcessor`): upserts the invoice, records a `financial.payments` row + settles by reference (allocation → `financial.payments`), records un-attributable payments flagged needs-reconciliation on `financial.payments`, writes **no** `rent_payments`. Extended `InvoicePaymentService` with by-reference `InvoiceID` + `RecordUnlinkedPayment`; `Payment.MarkNeedsReconciliation`. Registered alongside the legacy importer (rollback = legacy entity type). Unit-tested; full build green. |
| 2026-08-23 | **Corrected a wrong premise + reframed steps 2/3.** The import path writes **no** `financial.payments` row (linked *or* unlinked) — it passes the shadow `rent_payments` row's ID as the correlation `PaymentID`, so `payment_allocations.payment_id` points at `rent_payments` for import (vs `financial.payments` for go-forward). §4's "flag on `financial.payments`" therefore presumed a join row that doesn't exist. New plan: a **new invoice-native importer** that writes `financial.payments` (the true join point) for every invoice-mode payment, points allocations at it, flags unlinked there, and writes **no** `rent_payments` — collapsing steps 2+3. The existing importer stays for rollback. Added the Before/After impact (§1a). |

## 1. Why now

The one thing that blocked removing the shadow `rent_payments` row was re-import safety: the importer deduped on it (`FindByLeaseAndDueDate`) and `CorrelatePayment` had no dedup of its own. Proposal 18 fixed that — settlement is now idempotent by receipt (app pre-check + DB partial-unique), and the importer flags un-keyed settlements. So for **invoice-mode** leases the shadow row is now pure redundancy: nothing reads it (reads are invoice-sourced, IF-7) and re-import no longer depends on it.

## 1a. Before / After — modules & tables impacted

**The corrected picture.** The existing renter-payment importer never writes `financial.payments`; it uses the shadow `rent_payments` row as the payment identity. So today's invoice-mode import produces a `rent_payments` row *plus* invoice + allocation, and the allocation's `payment_id` points at `rent_payments`. The new invoice-native importer makes `financial.payments` the payment identity (matching the go-forward path) and writes no `rent_payments`.

### Modules

| Module | Before (existing importer) | After (new invoice-native importer) |
|---|---|---|
| `import` (`renter_payment_import_processor` + `renter_payment_invoice_bridge`) | Writes the `rent_payments` shadow; correlates with `PaymentID = rent_payments.ID`; flags unlinked on `rent_payments.ledger_status` | **New processor** (`EntityTypeRenterPaymentsInvoice`) writes no `rent_payments`; delegates invoice upsert + payment creation to financial services; flags unlinked on `financial.payments`. Existing processor untouched (rollback). |
| `financial` (`InvoicePaymentService`, `PaymentRepository`, `PaymentCorrelationService`, `LegacyInvoiceImportService`) | `financial.payments` only via the go-forward endpoint; import bypasses it | Import now goes **through** `financial.payments` creation + correlation — one settlement identity across both paths (doc 16's intended join point) |
| `rental` (`RentPaymentRepository`) | `FindUnlinkedPayments` reads `rent_payments.ledger_status='unlinked'` | Unused by the new importer (worklist moves to `financial.payments`); kept for the existing importer/rollback |

### Tables (per invoice-mode payment)

| Table | Before | After |
|---|---|---|
| `rental.rent_payments` | 1 shadow row written (linked or unlinked) | **0 rows** (new importer writes none) |
| `financial.payments` | **none** | 1 row (the payment identity + join point; unlinked ones flagged there) |
| `financial.invoices` | upserted from the CSV `invoice_*` block | unchanged |
| `financial.payment_allocations` | `payment_id` → `rent_payments.ID` | `payment_id` → `financial.payments.ID` (consistent with go-forward) |
| `financial.renter_credit_entries` | overpayment → credit | unchanged |

No schema change is required for the happy path (all target tables exist); the only additions are the `financial.payments` needs-reconciliation status/reason for the unlinked worklist and the reuse of the slice-1b receipt index.

## 2. Writer inventory (post-IF-10)

| # | Writer | State now | IF-11 action |
|---|---|---|---|
| **W1** | `generatePaymentSchedule` (schedule feeder) | Gated OFF for invoice-mode (IF-10 slice 1); still writes for schedule-mode | Remove only at **global cutover** (Phase B) — schedule-mode leases still exist on non-re-imported tenants |
| **W2** | **Import shadow** `paymentRepo.Create` (`renter_payment_import_processor.go:1191`) | Still writes a `rent_payments` row per imported payment, **all modes** | **Phase A:** stop for invoice-mode leases |
| **W3** | Status `UPDATE rent_payments` (`rent_payment_repository.go:430`) | Schedule-feeder-only | Retire with W1 (Phase B) |
| **W4** | Payment link-back `UPDATE rent_payments SET payment_id` (`payment_received_event_handler.go`) | Schedule-mode only (invoice-mode already no-ops the 4-leg) | Retire with W1 (Phase B) |

Plus the **first-payment/deposit row** (`NewFirstPaymentRow`) — a `rent_payments` row written at lease creation; for invoice-mode the deposit is an invoice line, so this is also a shadow (Phase A candidate, see §6).

## 3. The blocker to removing W2 — three couplings

Stopping the import shadow write for invoice-mode is not just deleting a `Create`; the row currently serves three roles:

1. **Re-import dedup** — `FindByLeaseAndDueDate` (`:971`) skips already-imported rows. **Now redundant:** `CorrelatePayment` is idempotent by receipt, so a re-run of a settled invoice-mode payment is a no-op regardless of the shadow. (Requires a stable `transaction_reference` — slice 3 flags when absent.)
2. **The unlinked worklist** — `ledger_status='unlinked'` lives *on the rent_payments row* (IF-10 record+flag). Remove the row and the worklist loses its home. **Needs rehoming** (§4).
3. **`result.EntityID`** — the import result points at `payment.ID`. For invoice-mode it should point at the invoice/allocation instead. **Mechanical** (§6).

## 4. Open decision — where the "unlinked payment" worklist lives once the shadow is gone

Record+flag (IF-10 slice 2) marks payments that couldn't be tied to an invoice via `rent_payments.ledger_status='unlinked'`. With no shadow row, options:

- **(a) On `financial.payments`** — the shared join row is still written; add an `unlinked`/needs-reconciliation status there. Keeps a single per-payment record; natural home. *(Recommended.)*
- **(b) A dedicated reconciliation table** — explicit worklist; more surface.
- **(c) Derive it** — "payments with no allocation" via a query joining `financial.payments` left-anti `payment_allocations`. No new column, but the "why" (reason) is lost.

**Decided: (a), enabled by the new importer.** Because the existing importer writes no `financial.payments`, (a) was not directly available — the new invoice-native importer makes it so by writing `financial.payments` for every invoice-mode payment. The unlinked ones carry a needs-reconciliation status + reason there; the reconciliation query moves from `rent_payments.ledger_status='unlinked'` to the `financial.payments` status.

## 5. Companion — payment-row idempotency (`financial.payments`)

Doc 18 §6 flagged this: correlation is now exactly-once, but both callers still `payments.Create` a `financial.payments` row per run (import + go-forward `InvoicePaymentService`), with no receipt dedup. For full re-import/double-submit exactly-once, dedup `financial.payments` by `(tenant_id, receipt_ref)` too (same key + mechanism as slices 1/2). This pairs naturally with W2 removal (the shadow was masking it).

## 6. Phased plan

### Phase A — per-lease, safe now (the re-import path)
1. **Payment-row dedup** — `financial.payments` idempotent by `(tenant_id, receipt_ref)` (app check + partial-unique), mirroring proposal 18. Do this first so stopping the shadow doesn't expose a payment-row double-write.
   - **App check ✅ (shipped)** — `InvoicePaymentService.RecordInvoicePayment` stores the receipt on the payment (`external_reference`) and, when it's set, reuses an existing invoice-settlement payment (`PaymentRepository.FindManualPaymentByReceiptRef`, scoped to `provider='manual'` so it never collides with gateway external refs) instead of creating a duplicate row; the correlation is then a no-op (proposal 18). Unit-tested.
   - **DB partial-unique ✅ (shipped)** — `uq_payments_manual_receipt` on `(tenant_id, external_reference) WHERE provider='manual' AND external_reference<>''` (migration); `RecordInvoicePayment` catches the Create violation (`database.IsUniqueViolation`) and re-reads the winner → idempotent result (race backstop). Unit test (simulated lost race); migration validated by the testcontainer Goose stack.
2. **New invoice-native importer** (`EntityTypeRenterPaymentsInvoice`) — replaces steps 2+3 of the original plan with a clean-slate processor rather than incrementally mutating the shared one:
   - Upserts the invoice from the CSV `invoice_*` block (reuses `LegacyInvoiceImportService`).
   - Creates a `financial.payments` row (the payment identity + join point) and correlates through it, so `payment_allocations.payment_id` → `financial.payments` (consistent with go-forward) and receipt-idempotency (slices 1–3) applies.
   - Flags unlinked payments on `financial.payments` (§4a) — the worklist's new home.
   - Writes **no** `rent_payments` and no first-payment/deposit shadow (the deposit is an invoice line).
   - Registered **alongside** the existing `renter_payments` processor; operators select the entity type per job, so rollback is "use the old importer."
3. **Verify ✅ (shipped)** — the re-import runbook's verification checklist now targets the invoice-native importer: `rent_payments` for invoice-mode leases = **0** (strict, no shadow); every settled payment is a `financial.payments` row **with an allocation**; the unlinked worklist + stable-ref checks read `financial.payments` (`metadata->>'needs_reconciliation'`, `external_reference`); reconciliation delta-0. Registration integration test proves the new importer coexists with the legacy one (rollback). The live end-to-end verification is the runbook run against the populated dev DB.

### Phase B — global, cutover-gated (only once NO schedule-mode lease exists anywhere)
5. Remove `generatePaymentSchedule` (W1), the status/link-back updates (W3/W4), and the dual-run branches (the `billing_mode` forks become dead).
6. Drop / archive `rental.rent_payments`.

The global flag means schedule-mode leases persist on non-re-imported tenants, so Phase B waits until every tenant is cut over. **Phase A is not gated on that** — it is per-lease `billing_mode`-gated and safe to ship while schedule-mode tenants exist.

### Legacy backfill — separate track (not required for clear-and-reimport)
7. Profile-1 projection for pre-existing **schedule-mode** legacy leases (e.g. KCRA 368/636 `no_invoice`) that are *not* being cleared+reimported: synthesize invoices from their `rent_payments` history so those tenants can also flip. A clear-and-reimport tenant skips this entirely (it comes up invoice-native).

## 7. Risks & edge cases

- **Stable refs are a precondition** — Phase A step 3 assumes invoice-mode payments carry a stable `transaction_reference` (slice 3 flags when they don't). Removing the shadow for a lease whose payments lack refs would remove the last dedup guard → double-settle on re-run. Gate step 3 on the `no_stable_ref` count being 0, or keep the shadow for un-keyed rows.
- **First-payment/deposit row** — confirm nothing (activation gate, reads) still depends on the invoice-mode deposit `rent_payments` row before dropping it; the deposit should be fully represented as an invoice line.
- **RLS / ownership** — no schema change beyond the new `financial.payments` dedup index + status column; follow the RLS + migration conventions.
- **Reconciliation (IF-1)** — must stay delta-0 through the shadow removal; run it before/after on a re-imported tenant.

## 8. Non-goals

- Dropping `rental.rent_payments` (Phase B / global cutover).
- Removing the schedule feeder for schedule-mode tenants.
- The legacy-backfill projection (separate track).
