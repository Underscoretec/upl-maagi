# Expenses Import — Specification

**Date:** 2026-05-06
**Entity type:** `expenses`
**Processor:** `ExpenseImportProcessor`
**Formats:** CSV, ZIP (CSV + receipt PDFs)

> **Note (2026-10):** this imports expense *records*. Any pre-window vendor/expense *opening balances* (unpaid bills at cutoff) would be seeded via the generic opening-balance core (`OpeningBalanceImportProcessor` + a `PartyOpeningBalanceStrategy`), the same mechanism as `renter_opening_balances`. See [opening-balance-semantics.md](./opening-balance-semantics.md) §0.

---

## 1. CSV Column Specification

| Column | Required | Type | Description | Example |
|--------|:--------:|------|-------------|---------|
| `category` | Yes | enum | Expense category. | `maintenance` |
| `subcategory` | No | string | Free-form subcategory. | `plumbing` |
| `description` | Yes | string | Human-readable description (max 2000 chars). | `Plumbing repair — kitchen` |
| `reference` | No | string | External invoice/bill reference (used for idempotency). | `FAC-2025-001` |
| `amount` | Yes | number | Expense amount (positive). Whole units. | `75000` |
| `currency` | No | string | ISO 4217 code. Default: `XOF`. | `XOF` |
| `tax_amount` | No | number | Tax amount (VAT etc.). Added to total. | `13500` |
| `bearer_type` | Yes | enum | Who bears the cost. | `owner` |
| `bearer_identifier` | Conditional | string | Owner email/code (bearer=owner) or renter email (bearer=renter). Required for owner/renter bearers. | `amadou@example.com` |
| `property_reference` | No | string | Property UUID or code. | `P-VILLA1` |
| `vendor_name` | No | string | Vendor display name. Auto-created if not found. | `Plomberie Express` |
| `incurred_date` | Yes | date | Date expense was incurred. `YYYY-MM-DD`. | `2025-01-15` |
| `due_date` | No | date | Payment due date. | `2025-02-15` |
| `status` | No | enum | Target lifecycle status. Default: `draft`. | `approved` |
| `notes` | No | string | Free-form notes. | `Emergency repair` |
| `attachment_files` | No | string | Paths to receipt PDFs in the ZIP. | `expenses/plumbing.pdf` |

### Category values

`maintenance`, `repair`, `insurance`, `utilities`, `hoa_fees`, `property_tax`, `land_tax`, `cleaning`, `security`, `gardening`, `office_rent`, `software_subscription`, `marketing`, `professional_legal`, `professional_accounting`, `bank_fees`, `office_supplies`, `travel`, `damage`, `late_penalty`, `other`

### Bearer type values

| Bearer | Who pays | `bearer_identifier` |
|--------|----------|-------------------|
| `owner` | Property owner (deducted from payout) | Owner email or owner code |
| `renter` | Renter/tenant (billed to renter) | Renter email |
| `agency` | Agency (agency P&L) | Not needed |
| `passthrough` | Passed through to owner (agency advance) | Not needed |

### Status values

| Status | Meaning |
|--------|---------|
| `draft` | Created, not yet reviewed |
| `pending_approval` | Awaiting manager approval |
| `approved` | Approved, ready for payment |
| `paid` | Payment completed |

The processor advances expenses through intermediate states automatically (e.g., `status=paid` will go through draft → approved → paid).

---

## 2. Entity Resolution

### Property

`property_reference` is resolved as UUID first, then as property code. Optional — expenses without a property are agency-level costs.

### Bearer (owner/renter)

When `bearer_type = owner`:
1. `bearer_identifier` is looked up as owner email first, then as owner code
2. If found, the expense is linked to the owner (deducted from their statement)
3. If not found, a warning is added to metadata and status is degraded to `draft`

When `bearer_type = renter`:
1. `bearer_identifier` is looked up as renter email
2. If found, the expense is linked to the renter

### Vendor

`vendor_name` is looked up by exact name match. If not found, a new vendor is **auto-created** with `kind = 'other'`. This avoids requiring a separate vendor import step.

---

## 3. How Expenses Affect Owners

Owner-bearer expenses are deducted from the owner's payout:

```
Owner Statement — January 2025
──────────────────────────────────────
Gross Rental Income:     +360,000 XOF   ← rent collected
Expenses:
  Plumbing repair:        -15,000 XOF   ← owner-bearer expense
  Security (monthly):     -10,000 XOF   ← owner-bearer expense
Agency Commission (10%):  -36,000 XOF
──────────────────────────────────────
Net Amount Due:          +299,000 XOF   ← disbursed to owner
```

When importing historical expenses alongside disbursements, the **owner's opening balance in the disbursement import should already account for historical expenses**:

```
opening_balance = total_rent_collected - total_expenses - total_commission - total_disbursed
                  (all before the cutoff date)
```

---

## 4. Examples

### Example A: Owner-bearer expenses

```csv
category,description,amount,currency,bearer_type,bearer_identifier,property_reference,vendor_name,incurred_date,status,notes,skip_ledger
maintenance,Plumbing repair — kitchen,75000,XOF,owner,amadou@example.com,P-VILLA1,Plomberie Express,2025-01-10,paid,Emergency repair,true
security,Monthly security fee,25000,XOF,owner,amadou@example.com,P-VILLA1,,2025-01-31,paid,Recurring charge,true
insurance,Annual property insurance,180000,XOF,owner,fatou@example.com,P-APT01,NSIA Assurances,2025-01-01,paid,Annual premium 2025,true
```

### Example B: Agency expenses

```csv
category,description,amount,currency,tax_amount,bearer_type,property_reference,vendor_name,incurred_date,status,skip_ledger
office_rent,Bureau Plateau janvier,500000,XOF,90000,agency,,Immo Plateau SARL,2025-01-01,paid,true
software_subscription,Comptabilité annuelle,240000,XOF,43200,agency,,Sage Cloud,2025-01-15,paid,true
marketing,Publicité Facebook Q1,75000,XOF,,agency,,Meta Ads,2025-03-31,paid,true
```

### Example C: Mixed bearers

```csv
category,description,amount,currency,bearer_type,bearer_identifier,property_reference,vendor_name,incurred_date,status,skip_ledger
maintenance,Roof repair,200000,XOF,owner,moussa@example.com,P-STUD1,Toiture Expert,2025-02-01,paid,true
damage,Broken window — tenant damage,45000,XOF,renter,tenant01@example.com,P-STUD1,Vitrerie Moderne,2025-03-10,approved,true
utilities,Office electricity Q1,85000,XOF,agency,,,Senelec,2025-03-31,paid,true
cleaning,End-of-lease cleaning,35000,XOF,owner,fatou@example.com,P-APT01,Clean Pro,2025-03-15,paid,true
```

---

## 5. ZIP Structure

```
agency-expenses-2025.zip
├── data.csv
└── documents/
    └── expenses/
        ├── plumbing_jan.pdf
        ├── insurance_2025.pdf
        ├── senelec_q1.pdf
        └── roof_repair.pdf
```

---

## 6. Validation Rules

| Check | Severity | Action |
|-------|:--------:|--------|
| `category` missing or invalid | Error | Row rejected |
| `description` missing | Error | Row rejected |
| `description` > 2000 chars | Error | Row rejected |
| `amount` missing, zero, or negative | Error | Row rejected |
| `bearer_type` missing or invalid | Error | Row rejected |
| `bearer_type = owner/renter` but `bearer_identifier` empty | Error | Row rejected |
| Owner not found by email/code | Warning | Status degraded to `draft`, `bearer_lookup_warning` in metadata |
| `incurred_date` missing or invalid | Error | Row rejected |
| `tax_amount` negative | Error | Row rejected |
| Property not found | Warning | Expense created without property link |
| Duplicate `reference` | Skip | When `skip_duplicates = true` |

---

## 7. Import Order

Expenses should be imported **after leases** but **before owner disbursements**:

```
1. Leases (creates lease + renter + property records)
2. Renter payments (creates payment records)
3. Expenses ← HERE (creates expense records, auto-creates vendors)
4. Owner disbursements (opening balance already accounts for expenses)
```
