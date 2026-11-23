# Arrears, Penalties & Legacy Migration — Implementation Plan

**Date:** 2026-05-04
**Status:** Shipped — code-verified 2026-08-08 (see docs/BACKLOG.md §B).

## Revision History

| Date | Change |
|------|--------|
| 2026-08-08 | Status corrected after code-verification — the header had drifted (was "Plan — awaiting approval"). Evidence: transform.py late_penalty + invoice_preview_service.go arrears/penalty lines; impl tracker all-done. Tracked in docs/BACKLOG.md §B. |

## Version History

| Rev | Date | Changes |
|-----|------|---------|
| 1.0 | 2026-05-04 | Initial plan: renter portal arrears/penalties display (6 phases) |
| 1.1 | 2026-05-04 | Added context: bug fix for `generatePaymentSchedule` using `MonthlyRent` instead of `CalculateTotalMonthlyCharges()` |
| 2.0 | 2026-05-04 | Clarified agency display was never broken (GORM `AfterFind` hook). Renter portal `MonthlyRent` SQL fix completed. |
| 3.0 | 2026-05-04 | Added two alternatives for agency-side arrears view. Added comprehensive legacy payment migration plan with partial history support and data mapping guide. |
| 4.0 | 2026-05-04 | Alternative A supports date range filtering. Payment import example with ZIP attachments. Opening balance is per-renter (in CSV). Added snapshot workflow. Added owner disbursement migration (Part E). |
| 5.0 | 2026-05-04 | Added Part F: Expense migration and full ledger explanation. Documented the complete financial flow (renter→agency→owner). Explained how expenses reduce owner payout, where they're stored, import order, and optional ledger reconciliation. |
| 6.0 | 2026-05-04 | Clarified all import types already exist (`renter_payments`, `owner_disbursements`, `expenses`). Added storage tables for payments and disbursements. Confirmed expense import auto-creates vendors. Removed completed backfill from dependencies. Clarified ZIP support already built into both processors. Added cut-off date handling details. |

---

## Part A: Context — Related Bug Fix (Completed)

The `generatePaymentSchedule` service method (`lease_service.go:965`) was using `lease.MonthlyRent` (base rent only) instead of `lease.CalculateTotalMonthlyCharges()` (base rent + recurring fees) when creating payment records.

| Component | Status | Notes |
|-----------|--------|-------|
| Agency lease detail page | Always correct | GORM `AfterFind` hook computes `TotalMonthlyCharges` |
| Payment record creation | **Fixed** | `generatePaymentSchedule` now uses `CalculateTotalMonthlyCharges()` |
| Renter portal `MonthlyRent` SQL | **Fixed** | Raw SQL now includes recurring fees subquery |
| Production data backfill | Pending deploy | 308 leases / 8,303 pending payments need `amount_due` update |

---

## Part B: Renter Portal — Arrears & Penalties Display (New Feature)

### Problem

The renter portal shows individual payment records but does not aggregate arrears, penalties, or total outstanding balance.

### Phase 1: Backend — Account Summary (2h)

Add `RenterAccountSummary` to the dashboard response:

```go
type RenterAccountSummary struct {
    CurrentMonthDue   float64      `json:"current_month_due"`
    CurrentMonthPaid  float64      `json:"current_month_paid"`
    TotalArrears      float64      `json:"total_arrears"`
    ArrearsCount      int          `json:"arrears_count"`
    OldestArrearsDate string       `json:"oldest_arrears_date,omitempty"`
    TotalPenalties    float64      `json:"total_penalties"`
    PenaltiesCount    int          `json:"penalties_count"`
    TotalOutstanding  float64      `json:"total_outstanding"`
    Currency          string       `json:"currency"`
    BaseRent          float64      `json:"base_rent"`
    RecurringCharges  float64      `json:"recurring_charges"`
    ChargesBreakdown  []ChargeItem `json:"charges_breakdown,omitempty"`
}
```

### Phase 2: Backend — Payment History with Fees (1.5h)

Add `late_fee_amount`, `late_fee_applied`, `total_with_fees`, and charge breakdown to `RenterPaymentDetail`.

### Phase 3: Backend — Enhanced Urgency Banner (1h)

Show total outstanding when arrears exist, not just the next single payment.

### Phase 4: Frontend — Account Summary Card (2h)

### Phase 5: Frontend — Payment History with Fees (1.5h)

### Phase 6: i18n (30min)

*(Phases 1-6 details unchanged from prior revision — see SQL queries and mockups above)*

---

## Part C: Agency-Side Arrears View — Two Alternatives

### Alternative A: Inline on Lease Detail (Recommended)

Add an **account balance card** to the existing lease detail → Payments tab, above the payment table:

```
┌──────────────────────────────────────────────────────────────────┐
│  Compte Locataire                                   Voir Détails│
│                                                                 │
│  Solde total dû        720 000 F CFA                    [ROUGE] │
│  ├─ Arriérés (1 mois)  360 000 F CFA                           │
│  ├─ Mois en cours      360 000 F CFA                           │
│  └─ Pénalités                0 F CFA                           │
│                                                                 │
│  Historique  ████████████████████░░░░  83% collecté (10/12 mois)│
└──────────────────────────────────────────────────────────────────┘
```

**Pros:**
- Zero navigation change — information is where agency staff already look
- Contextual — shown next to the payment table for the same lease
- Lightweight — single SQL aggregation query added to the lease payment listing
- Collection rate bar gives instant visual of payment health

**Cons:**
- Per-lease only — no cross-lease/cross-renter aggregation
- Doesn't surface renters with worst arrears across the portfolio

**Implementation:**
- Backend: New `GET /rental/leases/:id/payment-summary` endpoint with optional date range
- Frontend: Add card component above payment table in `LeaseDetailView.vue` with date range picker

**Date range support:**

```
GET /api/v1/rental/leases/:id/payment-summary?from=2025-01-01&to=2025-12-31
```

| Parameter | Default | Description |
|-----------|---------|-------------|
| `from` | Lease start date | Start of reporting period |
| `to` | Today | End of reporting period |

Response:

```json
{
  "period": { "from": "2025-01-01", "to": "2025-12-31" },
  "total_due": 4320000,
  "total_paid": 3600000,
  "total_arrears": 720000,
  "total_penalties": 15000,
  "total_outstanding": 735000,
  "collection_rate": 83.3,
  "payments_expected": 12,
  "payments_received": 10,
  "payments_overdue": 2,
  "currency": "XOF",
  "breakdown": {
    "base_rent": 350000,
    "recurring_charges": 10000,
    "total_monthly": 360000,
    "charges": [{"name": "Maintenance", "amount": 10000}]
  }
}
```

This allows the agency to view payment performance for any period — current year, last quarter, full lease term, or custom range.

- Effort: **3 hours**

### Alternative B: Dedicated Arrears Dashboard (For Scale)

New page: `/arrears` — a portfolio-wide view of all outstanding balances:

```
┌──────────────────────────────────────────────────────────────────┐
│  Arriérés & Impayés                         Exporter CSV  │ 
│                                                                 │
│  Total impayé portefeuille:  12 450 000 F CFA     42 locataires │
│  ├─ > 90 jours    3 200 000 F CFA (8 locataires)        [ROUGE]│
│  ├─ 60-90 jours   2 100 000 F CFA (6 locataires)      [ORANGE] │
│  ├─ 30-60 jours   4 350 000 F CFA (12 locataires)     [ORANGE] │
│  └─ < 30 jours    2 800 000 F CFA (16 locataires)      [JAUNE] │
│                                                                 │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ Locataire      │ Bien          │ Arriéré │ Mois │ Statut│   │
│  ├──────────────────────────────────────────────────────────┤   │
│  │ Diallo Amadou   │ Villa Cocody   │ 720 000 │  2   │ ⚠️   │   │
│  │ Koné Fatou      │ Apt Plateau    │ 540 000 │  3   │ 🔴   │   │
│  │ Traoré Moussa   │ Studio Riviera │ 180 000 │  1   │ ⚠️   │   │
│  └──────────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────────┘
```

**Pros:**
- Portfolio-wide visibility — see all delinquent renters in one view
- Aging buckets (< 30d, 30-60d, 60-90d, > 90d) for prioritization
- CSV export for reporting
- Filterable by property, owner, amount range
- Actionable — links to send reminders, view lease, record payment

**Cons:**
- New page/route — more frontend work
- New backend endpoint with complex aggregation query
- May duplicate information available in financial dashboards

**Implementation:**
- Backend: New `GET /api/v1/rental/arrears` endpoint with aging buckets
- Frontend: New `ArrearsView.vue` with table, filters, summary cards
- Effort: **6-8 hours**

### Recommendation

**Start with Alternative A** (inline on lease detail) — it's 3 hours of work, delivers immediate value, and covers the primary use case (agency staff looking at a specific lease's payment status). Alternative B can be built later when portfolio-level arrears tracking becomes a priority.

---

## Part D: Legacy Payment Migration Plan

### Overview

When migrating from a legacy system, an agency may choose to import only a **subset** of historical payments (e.g., current year only). This creates a gap between the lease's full payment schedule and the imported payment records. The system must handle this gracefully.

### Existing Import Types (Already Implemented)

All three import types already exist in the codebase with registered processors. They support both CSV and ZIP (CSV + attachments) modes. **No new entity types need to be created.**

| Entity type | Processor | ZIP support | Vendor auto-create | Status |
|-------------|-----------|:-----------:|:------------------:|--------|
| `renter_payments` | `RenterPaymentImportProcessor` | Yes (`attachment_files` + `ZipExtractor`) | N/A | Existing |
| `owner_disbursements` | `OwnerDisbursementImportProcessor` | Yes (`attachment_files`) | N/A | Existing |
| `expenses` | `ExpenseImportProcessor` | Yes (`attachment_files`) | **Yes** — auto-creates vendor by name | Existing |

**What's new in this plan:** Adding `opening_balance` column handling and cut-off date logic to the existing processors. The import flow, ZIP extraction, and attachment linking are already built.

### Where Payment and Disbursement Data Is Stored

#### Renter Payments

| Table | Purpose | Created by |
|-------|---------|-----------|
| `rental.rent_payments` | Individual payment records (amount_due, amount_paid, status, late_fee) | `generatePaymentSchedule` on lease activation, or `RenterPaymentImportProcessor` |
| `financial.renter_accounts` | Renter account with running balance | Created on first payment or import |
| `financial.ledger_entries` | Double-entry entries for each payment (when `skip_ledger=false`) | `PostRentPaymentDoubleEntry` or batch `post-ledger` |

Key fields on `rental.rent_payments`:
- `amount_due` (JSONB Money) — total due including recurring charges
- `amount_paid` (JSONB Money) — actual amount collected
- `late_fee_amount` (JSONB Money) — penalty charged
- `late_fee_applied` (bool) — whether late fee was applied
- `status` — pending, paid, partial, overdue, cancelled
- `payment_method` — cash, bank_transfer, orange_money, wave, mtn_momo, check, card, other
- `payment_type` — rent (default), opening_balance (for migration carry-forward)

#### Owner Disbursements

| Table | Purpose | Created by |
|-------|---------|-----------|
| `financial.transactions` | Disbursement records (amount, commission, net, status) | `OwnerDisbursementImportProcessor` or manual creation |
| `financial.commissions` | Commission records linked to transactions | Created alongside transaction |
| `financial.owner_accounts` | Owner account with running balance | Created on first transaction or import |
| `financial.ledger_entries` | Double-entry entries for each disbursement (when `skip_ledger=false`) | `PostOwnerPayout` or batch `post-ledger` |
| `owner.owner_statements` | Periodic summary (gross income, expenses, commission, net payout) | Generated by `OwnerStatementService` |

Key fields on `financial.transactions`:
- `amount` (JSONB Money) — gross disbursement amount
- `net_amount` (JSONB Money) — amount after commission
- `commission_amount` / `commission_rate` — agency fee
- `status` — completed, pending, cancelled
- `payment_method` — how owner was paid
- `period_start` / `period_end` — rental period covered
- `type` — disbursement (default), opening_balance (for migration)

### Cut-Off Date Handling

The cut-off date is **implicit from the CSV data** — the earliest `due_date` in the renter payments (or `disbursement_date` in owner disbursements) is the effective cut-off. The `opening_balance` on each renter/owner's first row carries forward any balance from before that date.

The processors handle this as follows:

1. **During import:** If a row has `opening_balance > 0`, create a synthetic record dated at the first row's `due_date` with `payment_type = 'opening_balance'`
2. **Payment schedule suppression:** When `skip_schedule_generation` is set (or when imported payments overlap with auto-generated ones), the processor deduplicates by `lease_id + due_date`
3. **Arrears calculation:** The renter portal's account summary query counts `opening_balance` records in the overdue total, so pre-import arrears are visible to the renter

No separate "cut-off date" field is needed on the import job — the data itself defines the boundary.

### Migration Scenarios

| Scenario | Lease period | Imported payments | Gap handling |
|----------|-------------|-------------------|-------------|
| **Full history** | Jan 2020 – Dec 2025 | All 72 months | No gap — complete record |
| **Current year only** | Jan 2020 – Dec 2025 | Jan 2025 – Dec 2025 (12 months) | Suppress arrears for pre-import period |
| **Last 2 years** | Jan 2020 – Dec 2025 | Jan 2024 – Dec 2025 (24 months) | Opening balance carries forward |
| **No payment history** | Jan 2020 – Dec 2025 | None (lease record only) | Opening balance = accumulated rent |

### Data Mapping: Legacy System → MAAGI

#### CSV Columns (Legacy Combo Import)

| Legacy field | MAAGI column | Required | Notes |
|-------------|-------------|:--------:|-------|
| `lease_monthly_rent` | `rent_payments.amount_due` | Yes | In minor units (e.g., 350000 for 350,000 XOF). Should include recurring charges. |
| `lease_recurring_fees` | `leases.metadata.fees.recurring_fees` | No | Format: `"Maintenance:10000,Gardening:5000"` (name:amount pairs) |
| `lease_one_time_fees` | `leases.metadata.fees.one_time_fees` | No | Same format as recurring |
| `lease_start_date` | `leases.start_date` | Yes | Formats: YYYY-MM-DD, DD/MM/YYYY, DD-MM-YYYY |
| `lease_end_date` | `leases.end_date` | Yes | Same formats |
| `lease_payment_day` | `leases.payment_day` | No | Day of month rent is due (default: 1) |
| `lease_currency` | Currency on all money fields | No | Default: XOF |
| `lease_status` | `leases.status` | No | active, expired, terminated (default: active) |

#### Renter Payment Import CSV

| Legacy field | MAAGI column | Required | Notes |
|-------------|-------------|:--------:|-------|
| `lease_id` or `renter_code` | Links to `rent_payments.lease_id` | One required | UUID, lease number, or renter code |
| `amount_due` | `rent_payments.amount_due` | Yes | Total due including charges |
| `amount_paid` | `rent_payments.amount_paid` | Yes | Actual amount collected |
| `due_date` | `rent_payments.due_date` | Yes | Payment due date |
| `paid_date` | `rent_payments.paid_date` | If paid | Date payment was received |
| `status` | `rent_payments.status` | Yes | paid, partial, overdue, pending, cancelled |
| `payment_method` | `rent_payments.payment_method` | No | cash, bank_transfer, orange_money, wave, mtn_momo, check, card, other |
| `transaction_reference` | `rent_payments.transaction_reference` | No | External reference number |
| `late_fee_amount` | `rent_payments.late_fee_amount` | No | Penalty charged (default: 0) |
| `notes` | `rent_payments.notes` | No | Free text |
| `attachment_files` | Links to receipt PDFs in ZIP | No | Comma-separated filenames |
| `skip_ledger` | Controls ledger posting | No | Default: true for historical imports |

### Handling Partial History Import

#### Migration Workflow: Snapshot → Export → Import

```
1. SNAPSHOT (in legacy system)
   ├─ Agency decides cutoff date: "Jan 1, 2025"
   ├─ Export payment records from cutoff onwards
   ├─ For each renter, calculate opening balance at cutoff:
   │     opening_balance = total_due_before_cutoff - total_paid_before_cutoff
   └─ Export as CSV with opening_balance column per renter

2. PREPARE CSV
   ├─ One row per payment period per renter
   ├─ Include opening_balance on the FIRST row for each renter
   ├─ Attach receipt PDFs in ZIP if available
   └─ Set skip_ledger=true (historical data)

3. UPLOAD to MAAGI
   POST /api/v1/imports/jobs
   entity_type: renter_payments
   file: payments-2025.zip (CSV + documents/)

4. SYSTEM PROCESSES
   ├─ For each renter's first row: if opening_balance > 0,
   │   create a synthetic "opening_balance" payment record
   ├─ For each row: create rent_payment record
   ├─ Link attachment PDFs from ZIP
   └─ Does NOT auto-generate schedule for imported periods

5. VERIFY
   ├─ Agency reviews import report
   ├─ Spot-checks a few renters' payment history
   └─ Compares total outstanding with legacy system
```

#### Opening Balance: Per-Renter (In CSV)

The opening balance is a **per-renter column in the CSV**, not a global import option. This allows different renters to have different starting balances:

```csv
renter_code,amount_due,amount_paid,currency,due_date,paid_date,status,payment_method,notes,opening_balance,skip_ledger
R-ABCDE,360000,360000,XOF,2025-01-01,2025-01-03,paid,bank_transfer,Loyer janvier,720000,true
R-ABCDE,360000,360000,XOF,2025-02-01,2025-02-05,paid,orange_money,Loyer février,,true
R-FGHIJ,250000,250000,XOF,2025-01-01,2025-01-02,paid,cash,Loyer janvier,0,true
R-FGHIJ,250000,0,XOF,2025-02-01,,pending,,,0,true
R-KLMNO,400000,400000,XOF,2025-01-01,2025-01-05,paid,bank_transfer,Loyer janvier,1200000,true
```

- `R-ABCDE`: 720,000 XOF arrears from before 2025 (2 months unpaid in old system)
- `R-FGHIJ`: Clean slate — no prior arrears
- `R-KLMNO`: 1,200,000 XOF arrears (3 months unpaid in old system)

The `opening_balance` column is only read on the **first row** for each renter. If set on subsequent rows, it's ignored.

#### Opening Balance Record

When `opening_balance > 0` on a renter's first row, the processor creates a synthetic payment record:

```go
payment := RentPayment{
    LeaseID:     leaseID,
    AmountDue:   Money{Amount: openingBalance, Currency: currency},
    AmountPaid:  Money{Amount: 0, Currency: currency},
    DueDate:     firstRowDueDate,  // Cutoff date (from the first imported row)
    Status:      "overdue",
    PaymentType: "opening_balance",
    Notes:       "Solde reporté du système précédent / Opening balance from legacy system",
    Metadata:    {"source": "legacy_import", "import_job_id": jobID},
}
```

The renter portal shows this as a single overdue line item with a clear label, separate from regular monthly payments.

#### Import Options on the Job

```go
type PaymentImportOptions struct {
    // SkipScheduleGeneration prevents auto-generating pending payments
    // for the lease period. Use when importing payment records directly.
    SkipScheduleGeneration bool `json:"skip_schedule_generation,omitempty"`
}
```

Note: `import_start_date` and `opening_balance` are removed from the job-level options — they are **per-renter in the CSV** since each renter may have a different cutoff and balance.

#### Handling Duplicate Prevention

When re-importing (e.g., after a correction), the processor should:

1. Match by `lease_id + due_date` (unique per month per lease)
2. If a payment record already exists for that period:
   - **Skip** if `skip_duplicates: true` (default)
   - **Update** if `update_existing: true`
   - **Error** if neither flag is set

### Data Validation During Import

| Check | Action |
|-------|--------|
| `amount_paid > amount_due` | Warning (overpayment — valid but unusual) |
| `status = paid` but `amount_paid = 0` | Error — contradictory |
| `status = paid` but `paid_date` empty | Warning — set paid_date = due_date |
| `due_date` before lease start | Error — payment before lease |
| `due_date` after lease end | Warning — payment after lease expiry |
| `amount_due` doesn't match lease monthly rent + charges | Warning — amount mismatch (may be intentional for prorated months) |
| Duplicate `lease_id + due_date` | Skip or error based on options |

### Example: Partial Migration with ZIP Attachments

Agency migrating Butler Homes with payments from Jan 2025 only, for leases that started years ago. Each paid month has a scanned receipt PDF.

**ZIP structure:**

```
butler-homes-payments-2025.zip
├── data.csv
└── documents/
    ├── R-ABCDE/
    │   ├── receipt_jan_2025.pdf
    │   ├── receipt_feb_2025.pdf
    │   ├── receipt_mar_2025_partial.pdf
    │   └── receipt_apr_2025.pdf
    ├── R-FGHIJ/
    │   ├── receipt_jan_2025.pdf
    │   └── receipt_feb_2025.pdf
    └── R-KLMNO/
        └── receipt_jan_2025.pdf
```

**data.csv:**

```csv
renter_code,amount_due,amount_paid,currency,due_date,paid_date,status,payment_method,transaction_reference,late_fee_amount,notes,attachment_files,opening_balance,skip_ledger
R-ABCDE,360000,360000,XOF,2025-01-01,2025-01-03,paid,bank_transfer,TXN-001,0,Loyer janvier,R-ABCDE/receipt_jan_2025.pdf,720000,true
R-ABCDE,360000,360000,XOF,2025-02-01,2025-02-05,paid,orange_money,OM-002,0,Loyer février,R-ABCDE/receipt_feb_2025.pdf,,true
R-ABCDE,360000,200000,XOF,2025-03-01,2025-03-10,partial,cash,,0,Paiement partiel mars,R-ABCDE/receipt_mar_2025_partial.pdf,,true
R-ABCDE,360000,360000,XOF,2025-04-01,2025-04-02,paid,wave,WAVE-004,0,Loyer avril,R-ABCDE/receipt_apr_2025.pdf,,true
R-ABCDE,360000,0,XOF,2025-05-01,,pending,,,0,Loyer mai en attente,,,true
R-FGHIJ,250000,250000,XOF,2025-01-01,2025-01-02,paid,cash,,0,Loyer janvier,R-FGHIJ/receipt_jan_2025.pdf,0,true
R-FGHIJ,250000,265000,XOF,2025-02-01,2025-02-15,paid,bank_transfer,TXN-F02,15000,Loyer février avec pénalité,R-FGHIJ/receipt_feb_2025.pdf,,true
R-KLMNO,400000,400000,XOF,2025-01-01,2025-01-05,paid,bank_transfer,TXN-K01,0,Loyer janvier,R-KLMNO/receipt_jan_2025.pdf,1200000,true
R-KLMNO,400000,0,XOF,2025-02-01,,overdue,,,0,Loyer impayé février,,,true
```

**Import command:**

```bash
POST /api/v1/imports/jobs
Content-Type: multipart/form-data

entity_type: renter_payments
file: butler-homes-payments-2025.zip
```

**Result in MAAGI:**

| Renter | Opening balance | Imported payments | Attachments | Total outstanding |
|--------|:-:|:-:|:-:|:-:|
| R-ABCDE | 720,000 (2 months from 2024) | 5 records | 4 receipts | 720,000 + 160,000 (partial) + 360,000 (pending) = **1,240,000** |
| R-FGHIJ | 0 (clean slate) | 2 records | 2 receipts | **0** (all paid, late fee collected) |
| R-KLMNO | 1,200,000 (3 months from 2024) | 2 records | 1 receipt | 1,200,000 + 400,000 (overdue) = **1,600,000** |

---

## Part E: Owner Disbursement Migration (Same Pattern)

The owner disbursement import follows the same pattern as renter payments — per-owner opening balance, partial history, and ZIP attachments.

### Data Mapping: Legacy → MAAGI Owner Disbursements

| Legacy field | MAAGI column | Required | Notes |
|-------------|-------------|:--------:|-------|
| `property_id` | Links to property | Yes | Property UUID or code |
| `owner_email` | Resolves to owner | Yes | Owner email for lookup |
| `amount` | Gross disbursement | Yes | Total before commission |
| `commission_amount` | Agency commission | No | Deducted from gross |
| `commission_rate` | Commission % | No | e.g., 10 for 10% |
| `net_amount` | Amount paid to owner | No | Computed if not provided |
| `disbursement_date` | Date of payout | Yes | YYYY-MM-DD |
| `period_start` | Rental period start | No | YYYY-MM-DD |
| `period_end` | Rental period end | No | YYYY-MM-DD |
| `payment_method` | How owner was paid | No | bank_transfer, check, orange_money, wave, cash, other |
| `transaction_reference` | External ref | No | Bank transfer reference |
| `status` | Disbursement status | Yes | completed, pending, cancelled |
| `notes` | Free text | No | |
| `attachment_files` | Statement PDFs in ZIP | No | Comma-separated paths |
| `opening_balance` | Per-owner balance at cutoff | No | Positive = agency owes owner; only first row per owner |
| `skip_ledger` | Skip ledger posting | No | Default: true for historical |

### Opening Balance for Owners

The `opening_balance` for an owner represents **what the agency owes the owner** at the cutoff date:

- **Positive** → agency collected rent but hasn't paid the owner yet (owner is owed money)
- **Zero** → clean slate
- **Negative** → owner was overpaid or has advances outstanding

```csv
property_id,owner_email,amount,commission_amount,commission_rate,net_amount,disbursement_date,period_start,period_end,payment_method,transaction_reference,status,notes,attachment_files,opening_balance,skip_ledger
P-VILLA1,amadou@example.com,350000,35000,10,315000,2025-01-15,2025-01-01,2025-01-31,bank_transfer,DISB-001,completed,Versement janvier,statements/amadou_jan.pdf,630000,true
P-VILLA1,amadou@example.com,350000,35000,10,315000,2025-02-15,2025-02-01,2025-02-28,bank_transfer,DISB-002,completed,Versement février,statements/amadou_feb.pdf,,true
P-VILLA1,amadou@example.com,0,0,10,0,2025-03-15,2025-03-01,2025-03-31,,,pending,Loyer impayé — pas de versement,,,true
P-APT01,fatou@example.com,250000,25000,10,225000,2025-01-15,2025-01-01,2025-01-31,orange_money,OM-DISB-001,completed,Versement janvier,statements/fatou_jan.pdf,0,true
```

- `amadou@example.com`: Agency owed 630,000 XOF from 2024 (2 months of net rent not yet paid)
- `fatou@example.com`: Clean slate — all prior disbursements settled

### Example ZIP Structure

```
butler-homes-disbursements-2025.zip
├── data.csv
└── documents/
    └── statements/
        ├── amadou_jan.pdf
        ├── amadou_feb.pdf
        └── fatou_jan.pdf
```

### Snapshot Workflow for Owners

```
1. SNAPSHOT (in legacy system)
   ├─ Agency decides cutoff: "Jan 1, 2025"
   ├─ For each owner, calculate:
   │     opening_balance = total_rent_collected_before_cutoff
   │                     - total_commission_before_cutoff  
   │                     - total_disbursed_before_cutoff
   │   (positive = agency owes owner)
   ├─ Export disbursement records from cutoff onwards
   └─ Gather statement PDFs

2. PREPARE ZIP
   ├─ data.csv with opening_balance on first row per owner
   ├─ documents/statements/ with PDF attachments
   └─ Verify owner emails match MAAGI owner records

3. UPLOAD
   POST /api/v1/imports/jobs
   entity_type: owner_disbursements
   file: butler-homes-disbursements-2025.zip

4. VERIFY
   ├─ Check each owner's balance in MAAGI matches legacy snapshot
   ├─ Verify statement PDFs appear in owner documents
   └─ Compare total outstanding with legacy system
```

---

## Summary

| Part | Phase | What | Effort |
|:----:|:-----:|------|:------:|
| B | 1 | Renter account summary API | 2 h |
| B | 2 | Payment history with fee breakdown | 1.5 h |
| B | 3 | Enhanced urgency banner | 1 h |
| B | 4 | Frontend summary card | 2 h |
| B | 5 | Frontend payment table with fees | 1.5 h |
| B | 6 | i18n (EN + FR) | 30 min |
| B | Fix | Renter portal MonthlyRent SQL | 15 min (done) |
| C | A | Agency inline balance card with date range (recommended) | 3 h |
| C | B | Agency arrears dashboard (optional, future) | 6-8 h |
| D | 1 | Per-renter `opening_balance` CSV column + processor logic | 2 h |
| D | 2 | Opening balance record creation | 1.5 h |
| D | 3 | Duplicate prevention logic | 1 h |
| D | 4 | Data validation rules | 1 h |
| D | 5 | ZIP attachment linking during import | 1 h |
| E | 1 | Owner disbursement `opening_balance` (same pattern as D) | 1.5 h |
| E | 2 | Owner opening balance record creation | 1 h |
| E | 3 | Owner disbursement ZIP attachment linking | 1 h |
| F | 1 | Expense import processor with owner-bearer linking | 2 h |
| F | 2 | Expense opening balance (per-owner pre-import deductions) | 1 h |
| F | 3 | Ledger reconciliation on import (optional) | 2 h |
| **Total (B + C-A + D + E + F)** | | | **~26.5 h** |

---

## Part F: Expense Migration & How It Ties to the Ledger

### The Financial Flow

Understanding where expenses fit requires seeing the complete money flow from rent collection to owner payout:

```
RENTER PAYS RENT
    │
    ▼
┌─────────────────────────────────────────────────────────────┐
│  Renter Account (financial.ledger_entries)                   │
│  Entry: credit, category="rent_payment", +360,000 XOF       │
│  → Renter's debt decreases                                   │
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────┐
│  Agency Account (financial.ledger_entries)                    │
│  Entry: credit, category="rent_received", +360,000 XOF      │
│  → Agency holds the funds                                    │
└──────────┬──────────────┬──────────────┬────────────────────┘
           │              │              │
           ▼              ▼              ▼
    ┌──────────┐   ┌──────────┐   ┌──────────────┐
    │ Commission│   │ Expenses │   │ Owner Payout │
    │ -36,000   │   │ -10,000  │   │ -314,000     │
    │ (10%)     │   │ (maint.) │   │ (net)        │
    └──────────┘   └──────────┘   └──────────────┘
                         │              │
                         ▼              ▼
              ┌───────────────────────────────────┐
              │  Owner Account (financial.ledger)   │
              │  Debit:  -10,000 (expense)          │
              │  Credit: +314,000 (payout)          │
              │  Balance = what agency owes owner   │
              └───────────────────────────────────┘
```

### Three Accounts in the Ledger

| Account | Table | What it tracks | Balance meaning |
|---------|-------|---------------|-----------------|
| **Renter Account** | `financial.renter_accounts` + `ledger_entries` | Rent owed and paid by each renter | Positive = renter owes money |
| **Owner Account** | `financial.owner_accounts` + `ledger_entries` | Rent collected, expenses deducted, payouts made for each owner | Positive = agency owes owner money |
| **Agency Account** | `financial.agency_accounts` + `ledger_entries` | Commission income, agency expenses | Agency's own P&L |

### How Expenses Affect the Owner Statement

The owner statement (`owner.owner_statements`) is a periodic summary:

```
Owner Statement — January 2025
──────────────────────────────────────
Gross Rental Income:     +360,000 XOF   ← rent collected from renter
Expenses:
  Maintenance (plumbing):  -15,000 XOF  ← owner-bearer expense
  Security (monthly):      -10,000 XOF  ← owner-bearer expense
Agency Commission (10%):   -36,000 XOF  ← percentage of gross
Tax Withheld:                    0 XOF
──────────────────────────────────────
Net Amount Due:           +299,000 XOF  ← disbursed to owner
```

Each line corresponds to ledger entries in `financial.ledger_entries`:

| Entry | Account | Type | Amount | Category |
|-------|---------|------|--------|----------|
| Rent received | Owner | Credit | +360,000 | rent_income |
| Plumbing repair | Owner | Debit | -15,000 | expense_accrual |
| Security fee | Owner | Debit | -10,000 | expense_accrual |
| Commission | Agency | Credit | +36,000 | commission |
| Payout to owner | Owner | Debit | -299,000 | owner_payout |

### Where Expenses Are Stored

| Table | Purpose | Created by |
|-------|---------|-----------|
| `financial.expenses` | Expense records (amount, category, bearer_type, status) | Agency staff or maintenance completion event |
| `financial.ledger_entries` | Double-entry accounting entries | `PostExpenseAccrual` on expense approval |
| `owner.owner_expenses` | Legacy per-owner expense table (deprecated) | Old system, being phased out |
| `financial.owner_accounts` | Owner account balance (running total) | Updated on each ledger entry |

### Expense Migration During Import

When migrating from a legacy system, expenses need to be imported alongside payments and disbursements to maintain correct balances.

#### Expense Import CSV

```csv
property_id,owner_email,category,description,amount,currency,bearer_type,incurred_date,status,vendor_name,notes,attachment_files,skip_ledger
P-VILLA1,amadou@example.com,maintenance,Plumbing repair — kitchen,15000,XOF,owner,2025-01-15,paid,Plomberie Express,Emergency repair,expenses/plumbing_jan.pdf,true
P-VILLA1,amadou@example.com,security,Monthly security fee,10000,XOF,owner,2025-01-31,paid,,Recurring monthly charge,,true
P-VILLA1,amadou@example.com,insurance,Annual property insurance,120000,XOF,owner,2025-01-01,paid,NSIA Assurances,Annual premium,expenses/insurance_2025.pdf,true
P-APT01,fatou@example.com,cleaning,End-of-lease deep clean,25000,XOF,owner,2025-02-10,paid,Clean Pro,Tenant moved out,,true
```

#### How Expenses Affect Opening Balances

The owner's `opening_balance` in the disbursement CSV should already account for expenses:

```
opening_balance = (total_rent_collected - total_expenses - total_commission - total_disbursed)
                   ─────────────────────────────────────────────────────────────────────────
                   before the cutoff date
```

Example for owner Amadou at cutoff Jan 1, 2025:
- Rent collected 2024: 4,200,000 XOF
- Expenses 2024: -180,000 XOF (maintenance, insurance)
- Commission 2024: -420,000 XOF (10%)
- Disbursed 2024: -3,200,000 XOF
- **Opening balance: 400,000 XOF** (agency still owes Amadou)

#### Import Order Matters

When importing all three types, the order should be:

```
1. Import leases (via legacy_combo)     → creates lease + renter + property records
2. Import renter payments               → creates payment records with opening balances
3. Import expenses                      → creates expense records
4. Import owner disbursements           → creates payout records with opening balances
5. (Optional) Post to ledger            → creates ledger entries for double-entry accounting
```

Step 5 is optional because historical imports use `skip_ledger=true`. The ledger can be reconstructed later from the imported records if needed.

### Ledger Reconciliation (Optional Post-Import Step)

After importing historical data with `skip_ledger=true`, the agency may want to create ledger entries to have proper double-entry accounting for the imported period. This is a batch operation:

**`POST /api/v1/imports/jobs/:id/post-ledger`** (already exists)

This endpoint iterates through imported payment/expense/disbursement records and creates the corresponding ledger entries:

| Imported record | Ledger entries created |
|----------------|----------------------|
| Renter payment (paid) | Renter account credit + Owner account credit |
| Owner-bearer expense (paid) | Owner account debit + Vendor/Agency credit |
| Owner disbursement (completed) | Owner account debit (payout) |
| Opening balance (renter) | Renter account charge (arrears) |
| Opening balance (owner) | Owner account credit (agency debt) |

**When to use:**
- **Skip ledger** (default): Import is for display/reporting only. Balances are shown from the payment/expense/disbursement records directly. Faster, simpler.
- **Post to ledger**: Import creates proper accounting trail. Required if the agency uses MAAGI's financial reports for tax/audit purposes. Slower, but gives complete double-entry history.

The system already supports both modes — the `skip_ledger` flag on each CSV row and the `post-ledger` endpoint for batch posting after import.

---

## Dependencies

- **Bug fix (completed):** `lease_service.go:965` — `generatePaymentSchedule` now uses `CalculateTotalMonthlyCharges()`
- **Renter portal MonthlyRent (completed):** Raw SQL now includes recurring fees
- **Production data re-imported:** Data was re-imported with the fix deployed. No backfill needed.
- **Agency-side display:** Already correct — GORM `AfterFind` hook computes `TotalMonthlyCharges`
- **All three import processors exist:** `RenterPaymentImportProcessor`, `OwnerDisbursementImportProcessor`, and `ExpenseImportProcessor` — need `opening_balance` column handling added
- **ZIP attachment support:** Already implemented in all processors via `attachment_files` column + `ZipExtractor`
- **Vendor auto-creation:** `ExpenseImportProcessor` already looks up vendors by name and auto-creates if not found (`kind=other`)
- **No schema migration needed** — `opening_balance` creates records in existing tables using a new `payment_type` / `type` value (free-form string, not an enum)
