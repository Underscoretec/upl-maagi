# Owner Disbursements Import — Specification

**Date:** 2026-05-06
**Entity type:** `owner_disbursements`
**Processor:** `OwnerDisbursementImportProcessor`
**Formats:** CSV, ZIP (CSV + statement PDFs)

> **Note (2026-10) — owner opening balances (planned):** disbursements import the *flow* (period payouts). An owner's pre-window *balance* (what the agency owes the owner, or vice-versa, at the cutoff) will be seeded by an `owner_opening_balances` import built on the generic opening-balance core (`OpeningBalanceImportProcessor` + a `PartyOpeningBalanceStrategy`), mirroring `renter_opening_balances`. Owners **invert** the sign vs renters — a positive owner balance is the agency's *payable*. See [opening-balance-semantics.md](./opening-balance-semantics.md) §0.

---

## 1. CSV Column Specification

| Column | Required | Type | Description | Example |
|--------|:--------:|------|-------------|---------|
| `property_id` | Yes | string | Property UUID or property code. | `P-VILLA1` |
| `owner_email` | Yes | string | Owner's email address for lookup. | `amadou.diop@example.com` |
| `amount` | Yes | number | Gross disbursement amount (before commission). Whole units. | `350000` |
| `currency` | No | string | ISO 4217 code. Default: `XOF`. | `XOF` |
| `commission_amount` | No | number | Agency commission deducted. | `35000` |
| `commission_rate` | No | number | Commission percentage (e.g., `10` for 10%). | `10` |
| `net_amount` | No | number | Amount paid to owner. Computed as `amount - commission_amount` if not provided. | `315000` |
| `disbursement_date` | Yes | date | Date of payout to owner. `YYYY-MM-DD`. | `2025-01-15` |
| `period_start` | No | date | Start of rental period covered. | `2025-01-01` |
| `period_end` | No | date | End of rental period covered. | `2025-01-31` |
| `payment_method` | No | enum | How the owner was paid. | `bank_transfer` |
| `transaction_reference` | No | string | Bank transfer reference number. | `DISB-001` |
| `status` | Yes | enum | Disbursement status. | `completed` |
| `notes` | No | string | Free text. | `Versement janvier` |
| `attachment_files` | No | string | Paths to statement PDFs in the ZIP. | `statements/amadou_jan.pdf` |
| `opening_balance` | No | number | Per-owner balance at cutoff. Only first row per owner. | `630000` |
| `skip_ledger` | No | boolean | Skip ledger posting. Default: `true`. | `true` |

### Status values

| Status | Meaning |
|--------|---------|
| `completed` | Payout sent to owner |
| `pending` | Awaiting payout (e.g., renter defaulted) |
| `cancelled` | Payout voided |

### Payment method values

`bank_transfer`, `check`, `orange_money`, `wave`, `cash`, `other`

---

## 2. Entity Resolution

Each row requires both a property and an owner:

1. **Property:** `property_id` is resolved as UUID first, then as property code
2. **Owner:** `owner_email` is looked up in the owner registry for the tenant

Both must match — the owner must be the registered owner of the property.

---

## 3. Opening Balance

### What it represents

The `opening_balance` for an owner is **what the agency owes the owner** at the cutoff date:

```
opening_balance = total_rent_collected_before_cutoff
                - total_commission_before_cutoff
                - total_expenses_before_cutoff
                - total_disbursed_before_cutoff
```

- **Positive** → agency owes the owner money
- **Zero** → clean slate
- **Negative** → owner was overpaid or has outstanding advances

### How it works

1. Only read on the **first row** per owner (keyed by owner email)
2. Creates a synthetic `transaction_type = 'opening_balance'` record
3. Positive balance → `status = 'completed'` (agency acknowledges the debt)
4. Negative balance → `status = 'pending'` (owner advance, flagged for review)
5. Subsequent rows for the same owner ignore the column

---

## 4. Commission Handling

Three ways to specify commission:

| Provided | Computation |
|----------|-------------|
| `commission_amount` only | `net_amount = amount - commission_amount` |
| `commission_rate` only | `commission_amount = amount × rate / 100`, then `net_amount = amount - commission_amount` |
| Both `commission_amount` and `commission_rate` | `commission_amount` takes precedence; `commission_rate` is stored as metadata |
| Neither | `commission_amount = 0`, `net_amount = amount` (no commission deducted) |

---

## 5. Examples

### Example A: Standard monthly disbursements

```csv
property_id,owner_email,amount,commission_amount,commission_rate,net_amount,disbursement_date,period_start,period_end,payment_method,transaction_reference,status,notes,opening_balance,skip_ledger
P-VILLA1,amadou@example.com,350000,35000,10,315000,2025-01-15,2025-01-01,2025-01-31,bank_transfer,DISB-001,completed,Versement janvier,630000,true
P-VILLA1,amadou@example.com,350000,35000,10,315000,2025-02-15,2025-02-01,2025-02-28,bank_transfer,DISB-002,completed,Versement février,,true
P-VILLA1,amadou@example.com,0,0,10,0,2025-03-15,2025-03-01,2025-03-31,,,pending,Locataire en défaut,,true
```

### Example B: Multiple owners

```csv
property_id,owner_email,amount,commission_rate,disbursement_date,period_start,period_end,payment_method,status,opening_balance,skip_ledger
P-VILLA1,amadou@example.com,350000,10,2025-01-15,2025-01-01,2025-01-31,bank_transfer,completed,630000,true
P-APT01,fatou@example.com,250000,10,2025-01-15,2025-01-01,2025-01-31,orange_money,completed,0,true
P-STUD1,moussa@example.com,175000,10,2025-01-15,2025-01-01,2025-01-31,check,completed,315000,true
P-DUPL1,oumar@example.com,500000,8,2025-01-15,2025-01-01,2025-01-31,bank_transfer,completed,-200000,true
```

Note: `oumar@example.com` has a **negative opening balance** (-200,000) — owner was overpaid in the legacy system.

### Example C: Reduced disbursement (maintenance deducted)

```csv
property_id,owner_email,amount,commission_amount,commission_rate,net_amount,disbursement_date,status,notes,skip_ledger
P-MAIS1,aissatou@example.com,300000,30000,10,270000,2025-01-15,completed,Normal month,true
P-MAIS1,aissatou@example.com,300000,30000,10,150000,2025-02-15,completed,120k maintenance deducted (plumbing),true
P-MAIS1,aissatou@example.com,0,0,10,0,2025-03-15,pending,Renter defaulted,true
```

---

## 6. ZIP Structure

```
agency-disbursements-2025.zip
├── data.csv
└── documents/
    └── statements/
        ├── amadou_jan.pdf
        ├── amadou_feb.pdf
        ├── fatou_jan.pdf
        └── moussa_jan.pdf
```

---

## 7. Validation Rules

| Check | Severity | Action |
|-------|:--------:|--------|
| `property_id` missing | Error | Row rejected |
| `owner_email` missing | Error | Row rejected |
| Property not found | Error | Row rejected |
| Owner not found by email | Error | Row rejected |
| `amount` missing or negative | Error | Row rejected |
| `disbursement_date` missing | Error | Row rejected |
| `status` not valid | Error | Row rejected |
| `commission_rate > 100` | Warning | Unusual but allowed |
| `net_amount` doesn't match `amount - commission` | Warning | `net_amount` from CSV takes precedence |
| Duplicate `property + owner + date` | Skip | When `skip_duplicates = true` |
