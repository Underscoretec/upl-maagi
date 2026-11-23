# Renter payment screen — invoice-first revamp

**Status:** Design proposal (implementation to follow). Reworks the lease **Payments** tab (agency-side lease detail → Payments) so it presents the invoice-first model instead of the schedule-era "payment schedule" table it inherited. Two alternatives, a capability comparison, and a recommended phasing.
**Relates to:** [`20-remaining-read-surfaces-resourcing.md`](./20-remaining-read-surfaces-resourcing.md) (the read-surface re-sourcing this extends), [`10-target-accounting-model.md`](./10-target-accounting-model.md) (invoice ↔ allocation ↔ payment model), [`16-payment-convergence.md`](./16-payment-convergence.md), and the implementation runbook [`../../../implementation/agency/financial/invoice/invoice-first-reimport-runbook.md`](../../../implementation/agency/financial/invoice/invoice-first-reimport-runbook.md).

## Revision History

| Date | Change |
|------|--------|
| 2026-08-26 | Initial proposal. Gap inventory grounded in live KCRA data (the gaps are presentation, not missing data); two alternatives (A — invoice-centric statement with expandable allocations; B — two-panel obligations + payments); capability comparison and phasing recommendation. Corrected the A trade-off: A **does** handle partial payments + overpayment/credit; its only real limit is representing a single payment split across invoices as one object. |

---

## 1. The screen and the problem

The lease **Payments** tab shows, today, a schedule-era table: a `Payment Summary` card (total outstanding, collection rate, collected) over a flat list with columns `PERIOD · STATUS · AMOUNT DUE · AMOUNT PAID · PAID ON · METHOD · RECORDED BY`. On an invoice-first (invoice-mode) lease this table is fed by invoice data but still shaped like a `rent_payments` schedule, so it renders the invoice-first model through the wrong lens.

## 2. Gap inventory — and why it matters that these are *presentation* gaps

Grounded in a live invoice-mode lease (KCRA, 8 invoices: 5 paid Nov 2025 → Apr 2026 totalling 1 320 500, and 3 unpaid `sent` for Jun–Aug 2026 totalling 825 000; 5 payment allocations, each carrying `applied_at` + `method` + a distinct settling payment):

| The screen shows | The data actually holds | Gap type |
|---|---|---|
| `PERIOD` = "—" on every row | `period_start` populated on **all 8** invoices | Pure render gap |
| `PAID ON` / `METHOD` / `RECORDED BY` = "—" on paid rows | 5 allocations, **all** carry `applied_at` + `method` + a settling payment | Table not joined to `payment_allocations` |
| No invoice identity or link | `invoice_number` populated on all 8 | Not surfaced (no link to the invoice / its PDF) |
| "Payments Received 0 / 0" | 5 real settlements (5 distinct payments) | Aggregation ignores settlements |
| "Collection Rate 61.5%" (alarming red) | 1 320 500 ÷ (1 320 500 + **825 000 not-yet-due**) — future obligations sit in the denominator, though arrears/overdue = 0 | Rate counts future obligations |
| Status `upcoming` / `Paid` (schedule vocabulary) | invoice lifecycle is `sent` / `paid` (and should compute `overdue` / `partial`) | Vocabulary + classification |

**Conclusion:** the invoice-native fields (period, number, settlement date, method, paying record, partial-vs-full) all **exist** — the table just doesn't read or model them. Both alternatives below are therefore primarily *wiring + re-modeling*, not new data capture. Two summary numbers (collection-rate basis, payments-received count) are small aggregation fixes.

## 3. Alternative A — invoice-centric statement, expandable to payments

Keep a single table, but each row is an **invoice** with invoice-native columns; expanding a row reveals the payment allocations that settled it. Because an invoice owns a *one-to-many* set of allocations, the expansion nests cleanly.

```
  Payment Summary            Billed to date: 1 320 500   ·   Scheduled ahead: 825 000
  ┌───────────────────────────────────────────────────────────────────────────┐
  │  COLLECTED 1 320 500   OUTSTANDING (due) 0   ARREARS 0   NEXT DUE 05 Jun 26 │
  │  Collection rate (of billed-to-date) ████████████████████ 100%             │
  └───────────────────────────────────────────────────────────────────────────┘
  [ All statuses ▾ ]                                          [ + Record Payment ]

  PERIOD      INVOICE #        DUE       BILLED     PAID       OUTSTAND.  STATUS
  ▸ Aug 2026  INV-A24-0008 ↗   05 Aug    275 000        –      275 000    ● Overdue
  ▸ Jul 2026  INV-A24-0007 ↗   05 Jul    275 000        –      275 000    ● Overdue
  ▸ Jun 2026  INV-A24-0006 ↗   05 Jun    275 000        –      275 000    ○ Sent
  ▾ Apr 2026  INV-A24-0005 ↗   05 Apr    275 000  275 000            0    ✓ Paid
       └ 275 000 · 03 Apr 2026 · Mobile Money · recorded by K. Ouattara · receipt ↗
  ▸ Mar 2026  INV-A24-0004 ↗   05 Mar    275 000  275 000            0    ✓ Paid
```

### 3.1 Partial payments and overpayment are handled

The expandable row owns *all* of an invoice's allocations, so partial settlement and overpayment/credit both render inside it:

**Partial** — one invoice, several payments, still owing:
```
▾ Jun 2026  INV-A24-0006 ↗   05 Jun   BILLED 275 000   PAID 175 000   OUTSTAND. 100 000   ◐ Partial
     └ 100 000 · 10 Jun 2026 · Cash          · K. Ouattara · receipt ↗
     └  75 000 · 20 Jun 2026 · Mobile Money  · K. Ouattara · receipt ↗
     └ 100 000 remaining
```

**Overpayment** — payment exceeds the invoice, excess becomes renter credit:
```
▾ Apr 2026  INV-A24-0005 ↗   05 Apr   BILLED 275 000   PAID 275 000   OUTSTAND. 0   ✓ Paid
     └ 275 000  (of a 300 000 payment · 05 Apr · Mobile Money · K. Ouattara) · receipt ↗
     └  25 000 → applied to renter credit ↗

  summary chip:   RENTER CREDIT AVAILABLE  25 000
```

So A covers full, partial, overpayment/credit, and multiple payments per invoice — the day-to-day renter/agency cases.

### 3.2 The one thing A cannot make first-class

The **reverse** relationship: a *single payment split across multiple invoices*. A 550 000 payment settling Mar + Apr appears as an allocation fragment under **both** rows; there is no single place that shows "Payment #P123 = 550 000 → Mar 275k + Apr 275k" as one object. It can be mitigated with a `(1 of 2) ↗` marker linking the sibling fragment, but the **payment's own perspective** — and a flat "all payments received" list — is not native to A.

**Effort:** low. Mostly rendering data that already exists (period, invoice number/link, allocations on expand) plus two summary-math fixes (collection-rate basis; payments-received count).

## 4. Alternative B — two panels: obligations + payments

Split the tab into the two things the model actually has — **what is owed** (invoices) and **what came in** (payments) — joined by allocations.

```
  ┌─ INVOICES · Avis d'Échéance (what's owed) ───┐  ┌─ PAYMENTS · Paiements reçus (what came in) ─┐
  │ PERIOD    #      DUE     BILLED   OUTST. STAT│  │ DATE       AMOUNT    METHOD        → APPLIED │
  │ Aug 26  0008   05 Aug   275 000  275 000  ●OD│  │ 03 Apr 26  275 000   Mobile Money  → Apr 26  │
  │ Jul 26  0007   05 Jul   275 000  275 000  ●OD│  │ 05 Mar 26  275 000   Cash          → Mar 26  │
  │ Jun 26  0006   05 Jun   275 000  275 000  ○S │  │ 04 Feb 26  220 500   Bank          → Feb 26  │
  │ Apr 26  0005   05 Apr   275 000        0  ✓P │  │ 06 Jan 26  275 000   Mobile Money  → Jan 26  │
  │ Mar 26  0004   05 Mar   275 000        0  ✓P │  │ 05 Dec 25  275 000   Cash          → Dec 25  │
  │ …                                            │  │ Total received: 1 320 500 · 5 payments       │
  │ Owed: 825 000 · 3 open                       │  │ [ + Record Payment → allocates to open ]     │
  └──────────────────────────────────────────────┘  └──────────────────────────────────────────────┘
     selecting an invoice highlights the payment(s) that settled it, and vice-versa
```

The allocation bridge is explicit: a payment lists the invoice(s) it was applied to; an invoice lists the payment(s) that settled it. `Record Payment` becomes an allocation action against open invoices (FIFO or manual pick), which is the real settlement operation.

**Effort:** medium. Beyond A it needs the payments-list + allocation-link reads surfaced (a payments-by-lease reader with its allocations), and it is a busier layout — heavier on mobile.

## 5. Capability comparison

| Capability | A — invoice-centric, expandable | B — two panels |
|---|---|---|
| Period, invoice #/link, settlement date/method/recorded-by | ✅ | ✅ |
| Collection-rate on billed-to-date (future not penalised) | ✅ | ✅ |
| Full / partial / overpayment / renter credit | ✅ in the expanded row | ✅ |
| Multiple payments → one invoice | ✅ | ✅ |
| **One payment → multiple invoices, as one object** | ⚠ fragmented across rows | ✅ first-class |
| Flat "all payments received" reconciliation list | ✗ (payments only appear nested) | ✅ |
| Record-payment as an allocation across open invoices | possible (modal) | native |
| Build effort | Low | Medium |
| Mobile friendliness | High (one list) | Lower (two lists) |

## 6. Recommendation

- **Fix-fast → A.** It removes every visible "—" and the misleading 61.5% within a small change, and it fully covers the renter/agency day-to-day (partials and overpayments included). Its only real limit — a lump-sum payment spread across periods shown as one object — is a rarer reconciliation need.
- **Model-right → B.** Choose B when payment-first reconciliation matters: auditing a single payment spread across periods, scanning every payment received regardless of which invoice it hit, or aligning with owner-statement reconciliation.
- **Phasing.** Ship **A** now (low risk, largely wiring data that already exists), and let A's expandable allocation row be the stepping stone to **B**'s payments panel if/when split-payment reconciliation becomes a priority. A is not throwaway work under B — the invoice list and the allocation rendering are shared.

## 7. What's data-present vs needs backend

- **Data-present (render/aggregation only):** period label, invoice number + link, per-invoice allocations (date/method/recorded-by/receipt), partial/overpayment display, collection-rate basis split, payments-received count. This is the whole of **A**.
- **Needs a read surface:** a payments-by-lease list with each payment's allocations (the right panel of **B**) and the invoice↔payment cross-highlight. Follows the established port+adapter pattern (rental/documents define narrow ports; bootstrap wires the financial reader — see `cmd/api/bootstrap/modules/financial_invoice_adapters.go`).

## 8. Open item to verify (both designs)

The 3 unpaid Jun–Aug 2026 invoices render as `upcoming` with "0 payments overdue", though (as of the review date) their due dates are past. Both designs should compute and surface `Overdue` from `due_date` + grace rather than showing a schedule-era `upcoming`. Confirm whether this is a status-derivation bug in the read or only a stale label, and fix at the source so the summary's arrears/overdue counts and the row status agree.
