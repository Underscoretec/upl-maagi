# Renter Payments Import — Specification

**Entity type:** `renter_payments`
**Processor:** `RenterPaymentImportProcessor`
**Formats:** CSV, ZIP (CSV + receipt PDFs)

---

## Revision History

| Date | Change |
|------|--------|
| 2026-05-06 | Initial specification. |
| 2026-08-05 | **Aligned with current implementation** — added the Phase-3 matcher columns now shipped in the processor template (`payment_kind`, `line_items`, `coverage_periods`, `bundle_id`); corrected `payment_method` to be **catalog-backed** (regional methods gated by the tenant regulatory profile) rather than a fixed list. **Added §1.1 — inline invoice creation & correlation** (PLANNED, per [`08-legacy-invoice-import.md`](../../../agency/financial/invoice/08-legacy-invoice-import.md)): optional `invoice_*` columns let a payment row create/settle its legacy invoice. |
| 2026-08-06 | **§1.1 inline invoice block SHIPPED** (Phase D): the `invoice_*` columns are in the processor template; a wired `InvoicePaymentBridge` upserts the legacy invoice and correlates the payment (by reference). Non-fatal + dual-run (rent_payments stays authoritative). |
| 2026-08-06 | **Transform tooling emits the `invoice_*` columns** (§1.2): `scripts/legacy-migrate/transform.py` gained the `invoice_*` output header + an opt-in `line_items_assembly.also_emit_invoice_line_items` mirror; the KCRA `payments-mapping-v2.json` (v3) maps `numero_appel`/`date_appel`/`montant_total_du` → the invoice block. Added §1.3 with the agency-side data prerequisites surfaced by the KCRA v3 dataset. |
| 2026-08-06 | **KCRA V4 export + per-appel aggregation** (§1.3 rewritten): new `transform.py` `row_aggregation` primitive collapses the per-(appel,month) rows into **one invoice per rent-call** following the lease billing cycle. `payments-mapping-v4.json`: `invoice_total`=MAX(`montant_total_du`) (balance called, incl. real arrears), `amount_paid`=SUM(`montant_total_loyer_paye`), period=MIN→MAX(`periode_mois`). Period is derived from `periode_mois` (actual billed month), not the unreliable `date_fin_appel`. |
| 2026-10-10 | **Per-payment grain + mntdu correction + renter-credit lifecycle** (§1.4, SUPERSEDES the 2026-08-06 aggregation). `row_aggregation` is **dropped** for the KCRA Jan–Aug export: one output row **per source payment** (keyed by the per-payment id `idr` → `transaction_reference`), so every allocation is recorded. **`mntdu` is a running balance, NOT the invoice amount** — the billed amount is `mntloyer × periode (+ mntcharge × periode)` via the new `multiply_by` line-item directive; `mntdu`/`mntchargedu` are no longer used for invoicing (so the `mntdu ≤ 0` rejections disappear). Legacy correlation ids (`legacy_renter_id`/`legacy_unit_id`/`legacy_owner_id`/`legacy_payment_id`) now emitted. Each allocation is dated by its own `paid_date` (not the invoice issue date). Overpayments/credits are handled by the **renter-credit lifecycle** (on-ledger `renter_credit` bucket; see `docs/proposals/agency/ledger/renter-credit-lifecycle.md`). Pre-window balances → the new `renter_opening_balances` import (§1.5). |

> **Status legend for columns:** everything here reflects the **shipped** `RenterPaymentImportProcessor` template, including the §1.1 `invoice_*` block (Phase D).

---

## 1.4 Per-payment grain, `mntdu` semantics & the renter-credit lifecycle (2026-10)

This supersedes the §1.3 "one invoice per rent-call" aggregation for the KCRA Jan–Aug export.

- **One row per payment (no aggregation).** The legacy export has multiple partial payments per appel; `row_aggregation` collapsed them into one row and lost the individual dates/methods/amounts. The v6 mapping removes it: each source payment is its own row and settles the (shared) invoice as a distinct **allocation**. The per-payment id `idr` → `transaction_reference` is the idempotency key (`numero_appel`/`id_appel` is the *invoice* id, shared across an appel's payments). The invoice upserts once (idempotent on `legacy_invoice_id`); each payment correlates against it. The invoice detail "Payments applied" view then shows every payment.
- **`mntdu` is a running balance, not the invoice amount.** It carries arrears/credit and goes negative when overpaid, so it must **not** drive `invoice_total`/`amount_due`. The billed amount is the clean period charge: `mntloyer × periode` (rent, commissionable) `+ mntcharge × periode` (charges, non-commissionable), composed with the new `line_items` **`multiply_by`** directive. Because `amount_due` no longer comes from `mntdu`, the former "`amount_due` must be positive" rejections of `mntdu ≤ 0` rows vanish.
- **`mntdu` is derived, not imported.** The renter statement recomputes it as `Σ open invoices − renter credits + opening balance`; the legacy `mntdu` is kept only as a validation reference. Invoices never carry arrears — arrears = the set of still-open per-period invoices (a statement/ledger concept).
- **Overpayments → renter credit (on-ledger).** When a payment exceeds its invoice, the excess becomes a standing `renter_credit` on the trust ledger (cash + renter_credit), spendable at the next invoice issue / settlement. See `renter-credit-lifecycle.md`.
- **Allocation dating.** Each allocation is dated by its own `paid_date` (bridge fix), so multiple payments on one invoice keep their distinct dates in the ledger and UI.

**Transform engine additions** (`scripts/legacy-migrate/transform.py`): `multiply_by` line-item directive; `set_total_from_items`; `prefix`; logical-row `--skip-rows`; `legacy_*` output columns.

## 1.5 Pre-window opening balances

Balances that predate the import window (e.g. a Dec-2025 snapshot) are **not** in the payment file — they are seeded by the dedicated **`renter_opening_balances`** import, run **after** invoices and **before** payments. See `opening-balance-semantics.md`.

---

## 1. CSV Column Specification

| Column | Required | Type | Description | Example |
|--------|:--------:|------|-------------|---------|
| `lease_id` | Conditional | string | Lease UUID or lease number. **Preferred** — unambiguous. | `LSE-20260404-d83468dc` |
| `renter_code` | Conditional | string | Renter code (e.g., `R-ABCDE`). Used when `lease_id` is not available. | `R-ABCDE` |
| `property_id` | No | string | Property UUID or code. Helps narrow lease resolution when using `renter_code`. | `P-VILLA1` |
| `unit_id` | No | string | Unit UUID or unit number. **Required** when a renter has multiple leases on the same property (e.g., apartment + parking in the same building). | `U-APT-301` |
| `amount_due` | Yes | number | Total amount due for the period (base rent + recurring fees). Whole units. | `360000` |
| `amount_paid` | Yes | number | Amount actually collected from renter. | `360000` |
| `currency` | No | string | ISO 4217 code. Default: `XOF`. | `XOF` |
| `due_date` | Yes | date | Payment due date. Formats: `YYYY-MM-DD`, `DD/MM/YYYY`, `DD-MM-YYYY`. | `2025-01-01` |
| `paid_date` | Conditional | date | Date payment was received. Required if `status` is `paid` or `partial`. | `2025-01-03` |
| `status` | Yes | enum | Payment status. | `paid` |
| `payment_method` | No | enum | How payment was received. Default: `other`. | `bank_transfer` |
| `transaction_reference` | No | string | External transaction/receipt number. | `TXN-001` |
| `late_fee_amount` | No | number | Late penalty charged. Default: `0`. | `15000` |
| `notes` | No | string | Free text notes. | `Loyer janvier` |
| `attachment_files` | No | string | Comma-separated paths to receipt PDFs in the ZIP archive. | `R-ABCDE/receipt_jan.pdf` |
| `opening_balance` | No | number | Per-renter carry-forward balance. Only read on the **first row** per lease. | `720000` |
| `skip_ledger` | No | boolean | Skip double-entry ledger posting. Default: `true`. | `true` |
| `payment_kind` | No | enum | `first_payment` (onboarding receipt: deposit + prepaid + fees) or `recurring` (regular rent). Blank → heuristic classifier (§9.1). | `recurring` |
| `line_items` | Conditional | json | JSON array of `{code,label,quantity,unit_price,amount,kind}` decomposing a first-payment breakdown. Required when `payment_kind=first_payment` **and** strict validation is enabled. | `[{"code":"deposit","amount":720000,"kind":"deposit"}]` |
| `coverage_periods` | No | number | Number of consecutive periods this receipt covers. Default `1`; `>1` spreads the application across N periods via apply-to-next. | `2` |
| `bundle_id` | No | string | Audit grouping for one physical receipt covering multiple leases (e.g. one cheque settling 3 properties). Grouped in the report; each lease processed independently. | `BND-0007` |

### Status values

| Status | Meaning |
|--------|---------|
| `paid` | Full payment received |
| `partial` | Partial payment received (`amount_paid < amount_due`) |
| `overdue` | Payment past due, not received |
| `pending` | Payment not yet due or awaiting processing |
| `cancelled` | Payment voided (e.g., lease terminated) |

### Payment method values

`payment_method` is validated against the **payment-method catalog** (`PaymentMethodCatalog`), not a hardcoded list. Universal methods (e.g. `cash`, `bank_transfer`, `check`, `card`, `bank_deposit`, `other`) are always accepted; **regional methods** (e.g. `moov_money`, `orange_money`, `wave`, `mtn_momo`) are accepted only when the tenant's **regulatory profile** enables them (e.g. `west_africa`). When no catalog is wired the processor accepts any non-empty value (legacy-compatible). Default: `other`.

---

## 1.1 Inline invoice creation & correlation

> **Status: SHIPPED** (Phase D, see [`08-legacy-invoice-import.md`](../../../agency/financial/invoice/08-legacy-invoice-import.md)). The columns below are additive and **optional**; existing payment-only files are unaffected. Invoice-settlement failures are non-fatal (logged) — during dual-run, `rent_payments` remains authoritative.

Agencies that have **legacy invoices** can supply the invoice details on the payment row. When any `invoice_*` column is populated, the importer **upserts the legacy invoice first**, then records the payment and **allocates** it to that invoice (overpayment → renter credit). This makes the imported data invoice-native (invoice + allocation), matching the go-forward model, without a separate file.

### Additional (optional) columns

| Column | Required | Type | Description | Example |
|--------|:--------:|------|-------------|---------|
| `invoice_legacy_id` | Conditional | string | Legacy invoice this payment settles; the correlation key. **Required when the invoice block is used.** | `FAC-2025-0002` |
| `invoice_total` | Conditional | number | Invoice total (whole units). **Required when the block is used** unless `invoice_line_items` is provided. | `200000` |
| `invoice_line_items` | No | json | Structured lines; alternative to `invoice_total`. A single summary line is acceptable when only a total is known. | `[{"kind":"rent","label":"Loyer","amount":200000}]` |
| `invoice_issue_date` | No | date | Original issue date; defaults to `paid_date`. | `2025-02-15` |
| `invoice_due_date` | No | date | Due date (arrears/ordering). | `2025-03-01` |
| `invoice_period_start` | No | date | Billed period start. | `2025-03-01` |
| `invoice_period_end` | No | date | Billed period end. | `2025-03-31` |
| `invoice_billing_role` | No | enum | `first` \| `recurring` \| `renewal` \| `penalty` \| `adjustment` \| `ad_hoc`. Default `recurring`. | `recurring` |

### Behavior (per resolved decisions)

- **Legacy invoice id mode** (import-job option `legacy_invoice_id_mode`, default **`regenerate`**): `preserve` keeps the legacy number verbatim as the invoice number; `regenerate` assigns a number from the **tenant invoice numbering scheme** and stores the legacy id as the invoice's `external_id`. Either way the legacy id is the correlation key.
- **Correlation:** a row that carries the invoice block upserts + allocates to that invoice. A row that only *names* an invoice (`invoice_legacy_id` with no details) and can't resolve it → **hard per-row error** (surfaced in dry-run) — no silent FIFO fallback. Payment-only rows (no `invoice_*`) still use the existing FIFO matcher (§2).
- **Paid state:** an invoice's paid/partial status comes **only** from the allocated payment(s); the importer never sets it directly.
- **Idempotency:** invoices upsert on `(tenant, external_id)`; allocations dedupe on `(payment_id, invoice_id)`. Re-import ⇒ no duplicates. Safe to run alongside a standalone Invoices import of the same invoices.
- **Dual-run:** while read surfaces still consume `rent_payments`, imported rows continue to write `rent_payments` **and** the invoice + allocation (import-job option `write_rent_payments`, default `true`) until cutover.

A **standalone** Invoices import activity (run *before* payments) is the alternative ingestion path for agencies whose invoices and payments are separate files — same target model. See `08-legacy-invoice-import.md` §4.1 and §8.1.

### 1.2 Generating the `invoice_*` columns from a legacy export

The transform tool (`scripts/legacy-migrate/transform.py`) produces these columns from a per-customer mapping — no manual CSV editing. Two directives cover the common shapes:

- **Multi-target (array) mapping** — one legacy column feeds several outputs. e.g. the appel total feeds both `amount_due` and `invoice_total`; the appel date feeds `due_date`, `invoice_issue_date`, and the derived period.
- **`derive: month_start` / `month_end`** — turns one appel date into a valid monthly `invoice_period_start`/`invoice_period_end`. Prefer this over a raw legacy "period end" column when that column is unreliable.
- **`line_items_assembly.also_emit_invoice_line_items`** — mirrors the composed first-payment items onto `invoice_line_items` so first invoices are itemised.

The KCRA mapping is the reference implementation: `scripts/legacy-migrate/examples/kcra/payments-mapping-v2.json` (v3) and the full column contract is in `scripts/legacy-migrate/README.md` → *Inline legacy-invoice columns*.

### 1.3 KCRA V4 export — invoice grain & agency data prerequisites

The KCRA V4 export (`V4_Paiement_locataire_*.csv`) carries **one row per (rent-call, month)**: a rent-call (`numero_appel`) spans several `periode_mois` rows when the renter's cycle is quarterly or the renter is in arrears. The re-import creates **one invoice per rent-call** (matching the lease billing cycle — a quarterly renter yields one invoice, not three), via the transform's `row_aggregation` primitive (`scripts/legacy-migrate/examples/kcra/payments-mapping-v4.json`):

- **Invoice total / amount due** = `MAX(montant_total_du)` across the appel's rows — the balance actually called. This intentionally captures real arrears carried forward (a renter behind a prior month shows the full balance and a residual due after payment).
- **Amount paid** = `SUM(montant_total_loyer_paye)` — the authoritative total paid (it diverges from `Σ montant_recu_periode` on 124 appels, so this is the confirmed source).
- **Invoice period** = `MIN(periode_mois)` → month-end of `MAX(periode_mois)`. Derived from `periode_mois` (the *actual billed month*), **not** `date_fin_appel`, which encodes the agency's convoluted arrears/advance logic and is unreliable (pre-dates `date_appel` on many rows). `date_appel` remains the invoice **issue** date.
- Partial/paid status is derived by the backend from the allocated payment — never set directly.

Data-quality items the agency should address (surfaced running the transform over the real V4 file — 1 437 rows → 1 005 rent-calls, 1 010 resolved):

1. **Overpaid rent-calls** — 125 appels have `SUM(montant_total_loyer_paye) > MAX(montant_total_du)` (e.g. `AE0526.23/0028`: 1 000 000 paid on a 500 000 call). These import as **overpayment → renter credit**; confirm they're genuine prepayments and not double-counted rows.
2. **Zero-balance rent-calls** — ~57 appels have `MAX(montant_total_du)=0` (no billable total) and are **rejected** ("amount_due must be positive"). Confirm these are informational/settled rows with nothing to invoice.
3. **Missing rent-call number** — 95 rows have a blank `numero_appel`; they import **payment-only** (no invoice). Supply a `numero_appel` to invoice them, or accept as payment-only.
4. **Lease export lacks billing metadata** — the lease bundle carries no `payment_frequency` or arrears/advance flag (only `monthly_rent`). The period works today because `periode_mois` gives the real months, but **adding `payment_frequency` + `payment_timing` to the lease export** would let the period/cadence be validated against the lease rather than inferred, and is recommended before the go-live cut-over.

---

## 2. Lease Resolution

The processor resolves each row to a lease using this priority:

### Priority 1: `lease_id` (UUID or lease number) — always unambiguous

```csv
lease_id,amount_due,amount_paid,...
LSE-20260404-d83468dc,360000,360000,...
550e8400-e29b-41d4-a716-446655440002,250000,250000,...
```

Direct lookup. Works for all cases, including multi-lease renters and multi-unit properties.

### Priority 2: `renter_code` + `property_id` + `unit_id` — for multi-unit properties

```csv
renter_code,property_id,unit_id,amount_due,amount_paid,...
R-ABCDE,P-IMMEUBLE-A,U-APT-301,400000,400000,...
R-ABCDE,P-IMMEUBLE-A,U-PRK-B12,50000,50000,...
```

Resolves: find renter → find property → find lease on that specific unit. Required when a renter has multiple leases on units within the same building/concession.

### Priority 3: `renter_code` + `property_id` — for single-unit properties

```csv
renter_code,property_id,amount_due,amount_paid,...
R-ABCDE,P-VILLA1,360000,360000,...
R-ABCDE,P-APT02,250000,250000,...
```

Resolves: find renter → find active lease on that property. Works when each property has only one unit (standalone houses, single-unit apartments).

**Error** if the renter has 2+ leases on the same property (different units):
```
Row 5: renter R-ABCDE has 2 active leases on property P-IMMEUBLE-A; provide unit_id to disambiguate
```

### Priority 4: `renter_code` alone — simplest case

```csv
renter_code,amount_due,amount_paid,...
R-ABCDE,360000,360000,...
```

Resolves: find renter → find all active leases → use if exactly 1.

**Error** if 0 or 2+ active leases:
```
Row 5: renter R-ABCDE has 3 active leases; provide lease_id, property_id, or unit_id to disambiguate
```

### Resolution flowchart

```
Has lease_id?
  ├─ YES → lookup by UUID or lease number → DONE
  └─ NO → has renter_code?
       ├─ NO → ERROR: "lease_id or renter_code required"
       └─ YES → find renter by code → find active leases
            ├─ 0 leases → ERROR: "no active lease for renter"
            ├─ 1 lease → DONE
            └─ 2+ leases → has property_id?
                 ├─ NO → ERROR: "multiple leases, provide property_id"
                 └─ YES → filter by property
                      ├─ 0 matches → ERROR: "no lease on this property"
                      ├─ 1 match → DONE
                      └─ 2+ matches → has unit_id?
                           ├─ NO → ERROR: "multiple leases on property, provide unit_id"
                           └─ YES → filter by unit
                                ├─ 0 matches → ERROR: "no lease on this unit"
                                └─ 1 match → DONE
```

### Which columns to use?

| Scenario | Recommended columns |
|----------|-------------------|
| Legacy system tracks lease/contract IDs | `lease_id` (map legacy contract ID → MAAGI lease number) |
| Standalone properties (houses, villas) | `renter_code` + `property_id` |
| Multi-unit buildings (apartments, parking) | `renter_code` + `property_id` + `unit_id` |
| Simple system, 1 lease per renter | `renter_code` alone |
| Mixed portfolio | `lease_id` everywhere (safest) |

---

## 3. Opening Balance

### What it represents

The `opening_balance` is the **net amount owed by the renter** at the cutoff date:
```
opening_balance = total_due_before_cutoff - total_paid_before_cutoff
```

- **Positive** → renter owes money (arrears)
- **Zero** → clean slate
- **Negative** → not allowed (use 0 if renter has a credit)

### How it works

1. Only read on the **first row** for each lease (identified by resolved lease ID)
2. If `opening_balance > 0`, a synthetic `payment_type = 'opening_balance'` record is created
3. Subsequent rows for the same lease ignore the `opening_balance` column
4. The opening balance record has `status = 'overdue'` and `amount_paid = 0`
5. It appears in the renter portal as "Solde reporté du système précédent"

### Duplicate prevention

If an `opening_balance` record already exists for a lease (from a previous import), the processor skips creating another one.

---

## 4. Validation Rules

| Check | Severity | Action |
|-------|:--------:|--------|
| Neither `lease_id` nor `renter_code` provided | Error | Row rejected |
| `amount_due` missing or negative | Error | Row rejected |
| `amount_paid` negative | Error | Row rejected |
| `due_date` missing or invalid | Error | Row rejected |
| `status` not a valid value | Error | Row rejected |
| `status = paid` but `amount_paid = 0` | Error | Row rejected |
| `status = paid/partial` but `paid_date` empty | Warning | `paid_date` defaults to `due_date` |
| `amount_paid > amount_due` | Warning | Overpayment — valid but unusual |
| `due_date` before lease start | Error | Row rejected |
| `due_date` after lease end | Warning | Payment after lease expiry |
| Duplicate `lease_id + due_date` | Skip | Existing record preserved (when `skip_duplicates = true`) |
| `opening_balance < 0` | Error | Row rejected |

---

## 5. ZIP Structure

```
agency-payments-2025.zip
├── data.csv
└── documents/
    ├── R-ABCDE/
    │   ├── receipt_jan_2025.pdf
    │   ├── receipt_feb_2025.pdf
    │   └── receipt_mar_2025.pdf
    ├── R-KONE0/
    │   ├── receipt_jan_2025.pdf
    │   └── receipt_feb_2025.pdf
    └── shared/
        └── batch_receipt_q1.pdf
```

The `attachment_files` column references paths relative to the `documents/` folder:
```csv
...,attachment_files,...
...,R-ABCDE/receipt_jan_2025.pdf,...
...,shared/batch_receipt_q1.pdf,...
```

---

## 6. Examples

### Example A: Simple — one lease per renter, using renter_code

Agency with 3 renters, each with 1 active lease. Importing Jan-May 2025.

```csv
renter_code,amount_due,amount_paid,currency,due_date,paid_date,status,payment_method,transaction_reference,late_fee_amount,notes,opening_balance,skip_ledger
R-DIALL,360000,360000,XOF,2025-01-01,2025-01-03,paid,bank_transfer,TXN-D001,0,Loyer janvier,720000,true
R-DIALL,360000,360000,XOF,2025-02-01,2025-02-05,paid,orange_money,OM-D002,0,Loyer février,,true
R-DIALL,360000,0,XOF,2025-03-01,,overdue,,,15000,Impayé mars,,true
R-KONE0,250000,250000,XOF,2025-01-01,2025-01-02,paid,cash,,0,Loyer janvier,0,true
R-KONE0,250000,250000,XOF,2025-02-01,2025-02-03,paid,wave,WAVE-K002,0,Loyer février,,true
R-SYLLA,175000,175000,XOF,2025-01-01,2025-01-01,paid,orange_money,OM-S001,0,Loyer janvier,0,true
```

### Example B: Multi-lease renter — using lease_id (safest)

Renter R-ABCDE has 2 active leases (apartment + parking in the same building). Must use `lease_id`.

```csv
lease_id,renter_code,amount_due,amount_paid,currency,due_date,paid_date,status,payment_method,notes,opening_balance,skip_ledger
LSE-20250101-APT01,R-ABCDE,400000,400000,XOF,2025-06-01,2025-06-03,paid,bank_transfer,Loyer appartement juin,0,true
LSE-20250101-APT01,R-ABCDE,400000,400000,XOF,2025-07-01,2025-07-02,paid,bank_transfer,Loyer appartement juillet,,true
LSE-20250301-PRK01,R-ABCDE,50000,50000,XOF,2025-06-01,2025-06-03,paid,bank_transfer,Parking juin,0,true
LSE-20250301-PRK01,R-ABCDE,50000,50000,XOF,2025-07-01,2025-07-02,paid,bank_transfer,Parking juillet,,true
```

### Example C: Multi-unit building — using renter_code + property_id + unit_id

Renter R-ABCDE leases apartment 301 AND parking spot B12 in the same building (Immeuble A). Since both leases are on the same property, `property_id` alone is ambiguous — `unit_id` is required.

```csv
renter_code,property_id,unit_id,amount_due,amount_paid,currency,due_date,paid_date,status,payment_method,notes,opening_balance,skip_ledger
R-ABCDE,P-IMMEUBLE-A,U-APT-301,400000,400000,XOF,2025-06-01,2025-06-03,paid,bank_transfer,Loyer apt 301 juin,0,true
R-ABCDE,P-IMMEUBLE-A,U-APT-301,400000,400000,XOF,2025-07-01,2025-07-02,paid,bank_transfer,Loyer apt 301 juillet,,true
R-ABCDE,P-IMMEUBLE-A,U-PRK-B12,50000,50000,XOF,2025-06-01,2025-06-03,paid,bank_transfer,Parking B12 juin,0,true
R-ABCDE,P-IMMEUBLE-A,U-PRK-B12,50000,50000,XOF,2025-07-01,2025-07-02,paid,bank_transfer,Parking B12 juillet,,true
```

### Example C2: Different properties — renter_code + property_id is enough

Renter R-TRAOR leases a villa AND a separate studio (different properties). No unit_id needed since each property has one lease.

```csv
renter_code,property_id,amount_due,amount_paid,currency,due_date,paid_date,status,payment_method,notes,opening_balance,skip_ledger
R-TRAOR,P-VILLA1,400000,400000,XOF,2025-06-01,2025-06-03,paid,bank_transfer,Loyer villa juin,0,true
R-TRAOR,P-VILLA1,400000,400000,XOF,2025-07-01,2025-07-02,paid,bank_transfer,Loyer villa juillet,,true
R-TRAOR,P-STUDIO3,150000,150000,XOF,2025-06-01,2025-06-03,paid,wave,Loyer studio juin,0,true
R-TRAOR,P-STUDIO3,150000,150000,XOF,2025-07-01,2025-07-02,paid,wave,Loyer studio juillet,,true
```

### Example D: Mixed payment statuses with late fees

```csv
lease_id,amount_due,amount_paid,currency,due_date,paid_date,status,payment_method,late_fee_amount,notes,skip_ledger
LSE-2025-0042,360000,360000,XOF,2025-01-01,2025-01-03,paid,bank_transfer,0,On time,true
LSE-2025-0042,360000,360000,XOF,2025-02-01,2025-02-15,paid,bank_transfer,15000,Late — 15k penalty applied,true
LSE-2025-0042,360000,200000,XOF,2025-03-01,2025-03-10,partial,cash,0,Partial — 200k of 360k,true
LSE-2025-0042,360000,0,XOF,2025-04-01,,overdue,,,Unpaid,true
LSE-2025-0042,360000,0,XOF,2025-05-01,,pending,,,Not yet due,true
LSE-2025-0042,360000,0,XOF,2025-06-01,,cancelled,,,Lease terminated,true
```

---

## 7. API

### Create import job

```
POST /api/v1/imports/jobs
Content-Type: multipart/form-data

entity_type: renter_payments
file: agency-payments-2025.zip
options: {"skip_duplicates": true}
```

### Monitor progress

```
GET /api/v1/imports/jobs/{id}
```

### Get error report

```
GET /api/v1/imports/jobs/{id}/report
```

### Post to ledger (optional)

```
POST /api/v1/imports/jobs/{id}/post-ledger
```

---

## 8. Storage

Imported payments are stored in `rental.rent_payments` with:
- `source = 'import'`
- `import_job_id = <job UUID>`
- `ledger_status = 'pending'` (when `skip_ledger = true`)
- `payment_type = 'opening_balance'` for synthetic carry-forward records
- `payment_type = 'rent'` for regular imported payments
