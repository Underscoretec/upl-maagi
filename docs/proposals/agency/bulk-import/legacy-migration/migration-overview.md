# Legacy Migration — Overview

**Date:** 2026-05-06

---

## 1. Migration Process

```
┌─────────────────────────────────────────────────────────────┐
│  LEGACY SYSTEM                                              │
│                                                             │
│  Step 1: Export raw data                                    │
│  ├─ Renters / tenants list                                  │
│  ├─ Owners list                                             │
│  ├─ Properties + units                                      │
│  ├─ Leases / contracts                                      │
│  ├─ Payment history                                         │
│  ├─ Owner disbursement history                              │
│  ├─ Expense records                                         │
│  └─ Scanned receipts / statements (PDFs)                    │
│                                                             │
│  Step 2: Agency decides cutoff date                         │
│  ├─ e.g., "Jan 1, 2025"                                    │
│  ├─ Records before cutoff → opening balances                │
│  └─ Records from cutoff onwards → imported individually     │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  TRANSFORM (mapping script)                                 │
│                                                             │
│  Step 3: Create mapping config (per-customer JSON)          │
│  ├─ Map legacy renter IDs → MAAGI renter codes              │
│  ├─ Map legacy property IDs → MAAGI lease numbers           │
│  ├─ Map legacy owner IDs → MAAGI owner emails               │
│  ├─ Map legacy payment methods → MAAGI payment methods      │
│  └─ Map legacy statuses → MAAGI statuses                    │
│                                                             │
│  Step 4: Run transform script                               │
│  ├─ Reads legacy CSV + mapping config                       │
│  ├─ Calculates opening balances per renter/owner            │
│  ├─ Outputs MAAGI-format CSVs + ZIP with attachments        │
│  └─ Generates import verification report                    │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  MAAGI IMPORT                                               │
│                                                             │
│  Step 5: Import in order                                    │
│  ├─ 1. Leases (via legacy_combo or lease import)            │
│  ├─ 2. Invoices (legacy appels/avis)                        │
│  ├─ 3. Renter opening balances (pre-window)                 │
│  ├─ 4. Renter payments                                      │
│  ├─ 5. Expenses                                             │
│  └─ 6. Owner disbursements                                  │
│                                                             │
│  Step 6: Verify                                             │
│  ├─ Compare total outstanding per renter                    │
│  ├─ Compare owner account balances                          │
│  ├─ Spot-check a few payment histories                      │
│  └─ Verify receipt/statement PDFs are linked                │
│                                                             │
│  Step 7: (Optional) Post to ledger                          │
│  └─ POST /imports/jobs/:id/post-ledger                      │
└─────────────────────────────────────────────────────────────┘
```

## 2. Prerequisites

Before importing financial records, these entities must already exist in MAAGI:

| Entity | How to create | Required for |
|--------|--------------|:------------:|
| Properties + Units | `legacy_combo` import or `properties` import | All imports |
| Owners | `legacy_combo` import or `owners` import | Disbursements, expenses |
| Renters | `legacy_combo` import or `renters` import | Payments |
| Leases | `legacy_combo` import or `leases` import | Payments |
| Vendors | Auto-created during expense import | Expenses (optional) |

**Import order matters:**
```
1. legacy_combo (or properties → owners → renters → leases)
2. invoices                  ← legacy appels/avis; payments settle these
3. renter_opening_balances   ← pre-window net balance per renter-unit (after invoices, BEFORE payments)
4. renter_payments           ← requires leases + invoices; one row per payment (see renter-payments-import.md §1.4)
5. expenses                  ← requires properties + owners; vendors auto-created
6. owner_disbursements       ← requires properties + owners
7. (optional) post-ledger for each import job
```

> **Why `renter_opening_balances` before payments:** a negative opening balance seeds a standing renter credit that must be on-ledger before any in-window invoice issue/settlement reads it; a positive balance seeds an opening-balance arrears invoice that must exist before statements are generated. See [opening-balance-semantics.md](./opening-balance-semantics.md) §0.

## 3. Cutoff Date Strategy

The cutoff date determines where "historical summary" ends and "individual records" begin.

### Full History Import

Import every payment/disbursement from lease start. No opening balance needed. Best for agencies with clean, complete data.

### Partial History Import (Recommended)

Import records from a cutoff date (e.g., Jan 1, 2025). For each renter/owner, calculate the net balance at the cutoff and carry it forward as an `opening_balance`.

```
Before cutoff                        Cutoff    After cutoff (imported individually)
│                                       │
│  total_due: 2,400,000                 │  Jan 2025: 360,000 paid
│  total_paid: 1,680,000                │  Feb 2025: 360,000 paid
│  ─────────────────────                │  Mar 2025: 200,000 partial
│  opening_balance: 720,000             │  Apr 2025: 360,000 paid
│  (carried forward as one record)      │  May 2025: 0 pending
```

### No History Import

Import leases only, no payment records. Set `opening_balance` = total accumulated rent owed. All payments start fresh from today.

## 4. Entity Resolution

All financial imports need to link records to existing MAAGI entities. The system supports multiple identifiers:

### Renter Payments → Lease Resolution

| Identifier | Columns | Resolution | When to use |
|------------|---------|-----------|-------------|
| **Lease UUID/number** | `lease_id` | Direct lookup | Always works — safest option |
| **Renter + Property + Unit** | `renter_code` + `property_id` + `unit_id` | Renter → property → unit → lease | Multi-unit buildings (apt + parking in same building) |
| **Renter + Property** | `renter_code` + `property_id` | Renter → property → lease | Different properties (villa + separate studio) |
| **Renter alone** | `renter_code` | Renter → only active lease | Simple portfolios (1 lease per renter) |

**Resolution priority:** `lease_id` → `renter_code + property_id + unit_id` → `renter_code + property_id` → `renter_code` alone.

**Multi-unit properties:** A building (concession, immeuble) can have multiple units. If a renter leases apartment 301 AND parking B12 in the same building, `property_id` alone is ambiguous — `unit_id` is required to identify which lease.

**Error examples:**
- `"renter R-XXXXX has 3 active leases; provide lease_id, property_id, or unit_id to disambiguate"`
- `"renter R-XXXXX has 2 active leases on property P-IMMEUBLE-A; provide unit_id to disambiguate"`

### Owner Disbursements → Owner + Property Resolution

| Identifier | Column | Resolution |
|------------|--------|-----------|
| **Property UUID/code** | `property_id` | Lookup by UUID or property code |
| **Owner email** | `owner_email` | Lookup owner, verify owns the property |

Both are required for each disbursement row.

### Expenses → Property + Owner/Renter Resolution

| Identifier | Column | Resolution |
|------------|--------|-----------|
| **Property UUID/code** | `property_reference` | Lookup by UUID or property code |
| **Bearer identifier** | `bearer_identifier` | Owner email/code or renter email (based on `bearer_type`) |
| **Vendor name** | `vendor_name` | Lookup by name; auto-created if not found |

## 5. Currency Handling

All amounts are in **whole units** of the specified currency (no decimal conversion):

| Currency | Exponent | Example | Stored as |
|----------|:--------:|---------|:---------:|
| XOF (CFA Franc) | 0 | 360,000 F CFA | `360000` |
| XAF (Central CFA) | 0 | 250,000 F CFA | `250000` |
| USD | 2 | $1,500.50 | `150050` |
| EUR | 2 | €2,000.00 | `200000` |

**Default currency:** XOF (if `currency` column is empty).

## 6. Verification Checklist

After import, verify:

- [ ] Total renter outstanding matches legacy system
- [ ] Total owner balance matches legacy system
- [ ] Opening balance records appear correctly in renter portal
- [ ] Payment history shows imported records with correct dates
- [ ] Receipt PDFs are linked and downloadable
- [ ] Statement PDFs are linked to owner disbursements
- [ ] Expense records appear in the expense list with correct categories
- [ ] Vendors were auto-created correctly
- [ ] Arrears display correctly on the agency lease detail view
- [ ] No duplicate payment records (check import report)

## 7. Rollback

If an import job produces bad data:

1. Note the `import_job_id` from the import report
2. All imported records have `source = 'import'` and `import_job_id` set
3. Records can be identified and deleted with:
   ```sql
   DELETE FROM rental.rent_payments WHERE import_job_id = '<job_id>';
   ```
4. Re-import after correcting the CSV

**Caution:** If `post-ledger` was already run, ledger entries must also be reversed.
