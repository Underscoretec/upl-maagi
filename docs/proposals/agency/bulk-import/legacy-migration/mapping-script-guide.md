# Legacy Data Mapping Script Guide

**Date:** 2026-05-06

## Revision History

| Date | Change |
|------|--------|
| 2026-05-06 | Initial guide. |
| 2026-05-10 | Documented the new bundle-driven workflow (`--bundle`) plus the file-format pre-flight flags (`--skip-rows`, `--csv-dialect=excel-fr`, `--encoding latin-1`). Added a worked end-to-end example for the Butler `Paiement_locataire_v4.csv` and a Troubleshooting section for `unresolved-payments.csv` / `ambiguous-payments.csv`. |
| 2026-10-10 | **New directives + entity type** (§1.1). `line_items` components gained **`multiply_by`** (amount = `source × <column>`, e.g. monthly rent × `periode`; blank → ×1) and **`set_total_from_items`** (drive `amount_due`/`invoice_total` from the composed line sum); column mappings gained **`prefix`**; `--skip-rows` now skips **logical** CSV rows (handles multi-line quoted header cells). New output columns `legacy_renter_id`/`legacy_unit_id`/`legacy_owner_id`/`legacy_payment_id` carry correlation ids through. New **`--type renter_opening_balances`** (bundle-resolved) for pre-window balances. **Avoid `row_aggregation` for per-payment grain** — emit one row per payment so each allocation is recorded. |
| 2026-10-30 | **Re-import orchestration coverage + expenses wired** (§13). `reimport.sh` gained **`--with-expenses`** (transform `--type expenses` via the property bundle → `entity_type=expenses`); the `ExpenseImportProcessor` + entity type already existed, they just weren't orchestrated. Added the orchestration coverage table and the **Dry-Run export vetting** note (per-customer configs are calibrated to the *exact* source headers; a renamed/cleaner export needs its own config kept alongside the legacy one — configs live under the gitignored `examples/<customer>/`). Owner opening balances (`A2`) still have **no import type** — owner opening balance is derived from disbursements (§4); a direct `owner_opening_balances` type is a planned build. Export step removal is designed in [`internal-legacy-id-resolution.md`](./internal-legacy-id-resolution.md). |

---

## 1.1 Directives added 2026-10

- **`multiply_by`** (inside a `line_items` component): `{"source":"mntloyer","multiply_by":"periode","code":"rent","kind":"rent"}` → `amount = mntloyer × periode` (quantity=periode, unit_price=mntloyer). A blank/invalid multiplier resolves to ×1. Use it to bill the clean per-period charge instead of a running-balance column.
- **`set_total_from_items`**: `"set_total_from_items": ["amount_due","invoice_total"]` on `line_items_assembly` sets those output fields to the sum of the composed line amounts.
- **`prefix`** (column mapping): `{"target":"legacy_invoice_id","prefix":"PREMFACT-"}` prepends a literal to the mapped value.
- **`--skip-rows N`** skips N **logical** CSV rows (a multi-line quoted cell counts once) — use for exports whose section/hint header rows contain embedded newlines.
- **Legacy correlation columns** are emitted when mapped: `legacy_renter_id`, `legacy_unit_id`, `legacy_owner_id`, `legacy_payment_id` (ignored by the backend as business fields; for operator traceability + per-payment idempotency keying via the payment id).
- **`--type renter_opening_balances`**: one row per renter-unit, signed `balance` + `as_of_date`; bundle-resolved (`--bundle`). Positive → opening-balance arrears invoice; negative → on-ledger renter credit; 0 → skipped. See `opening-balance-semantics.md` §0.
- **Grain note:** for a legacy export with multiple payments per invoice, do **not** use `row_aggregation` — emit one row per payment (key `transaction_reference` off the per-payment id) so each payment is recorded as its own allocation; the invoice upserts idempotently on `legacy_invoice_id`.

## 1. Concept

Each legacy system has its own column names, date formats, currency conventions, and entity identifiers. Instead of writing a custom script per customer, we use a **generic transform engine** driven by a **per-customer mapping configuration** (JSON).

```
┌─────────────────────┐     ┌──────────────────┐     ┌─────────────────────┐
│  Legacy CSV          │     │  Mapping Config   │     │  MAAGI CSV          │
│  (customer format)   │ ──→ │  (JSON)           │ ──→ │  (import format)    │
│                      │     │                   │     │                     │
│  tenant_name         │     │  tenant_name →    │     │  renter_code        │
│  rent_amount         │     │    renter_code    │     │  amount_due         │
│  pay_date            │     │  rent_amount →    │     │  due_date           │
│  ...                 │     │    amount_due     │     │  ...                │
└─────────────────────┘     └──────────────────┘     └─────────────────────┘
```

The mapping config only needs to define:
1. **Column mapping** — which legacy column maps to which MAAGI column
2. **Entity mapping** — how legacy renter/owner IDs map to MAAGI codes
3. **Value mapping** — how legacy enums translate to MAAGI enums
4. **Format rules** — date formats, currency, amount scaling

---

## 2. Mapping Configuration Schema

```json
{
  "customer": {
    "name": "Butler Homes",
    "legacy_system": "Excel Spreadsheet",
    "currency": "XOF",
    "cutoff_date": "2025-01-01"
  },

  "entity_map": {
    "renters": {
      "lookup_by": "legacy_id",
      "mappings": {
        "T001": { "renter_code": "R-DIALL", "lease_number": "LSE-20250101-APT01" },
        "T002": { "renter_code": "R-KONE0", "lease_number": "LSE-20250301-STD01" },
        "T003": { "renter_code": "R-TRAOR", "property_code": "P-VILLA1" },
        "T004": { "renter_code": "R-SYLLA" },
        "T005": { "renter_code": "R-ABCDE", "property_code": "P-IMMEUBLE-A", "unit_number": "U-APT-301" },
        "T005-P": { "renter_code": "R-ABCDE", "property_code": "P-IMMEUBLE-A", "unit_number": "U-PRK-B12" }
      }
    },
    "owners": {
      "lookup_by": "legacy_id",
      "mappings": {
        "O001": { "owner_email": "amadou.diop@example.com", "property_code": "P-VILLA1" },
        "O002": { "owner_email": "fatou.ba@example.com", "property_code": "P-APT01" },
        "O003": { "owner_email": "moussa.camara@example.com", "property_code": "P-STUD1" }
      }
    },
    "properties": {
      "lookup_by": "legacy_id",
      "mappings": {
        "P01": "P-VILLA1",
        "P02": "P-APT01",
        "P03": "P-STUD1"
      }
    }
  },

  "renter_payments": {
    "columns": {
      "tenant_id":       { "target": "renter_code", "lookup": "renters" },
      "property_ref":    { "target": "property_id", "lookup": "properties" },
      "rent_amount":     { "target": "amount_due" },
      "paid_amount":     { "target": "amount_paid" },
      "due_date":        { "target": "due_date", "date_format": "DD/MM/YYYY" },
      "payment_date":    { "target": "paid_date", "date_format": "DD/MM/YYYY" },
      "status":          { "target": "status", "value_map": "payment_status" },
      "pay_method":      { "target": "payment_method", "value_map": "payment_methods" },
      "receipt_ref":     { "target": "transaction_reference" },
      "penalty":         { "target": "late_fee_amount" },
      "comment":         { "target": "notes" },
      "receipt_file":    { "target": "attachment_files" }
    },
    "defaults": {
      "currency": "XOF",
      "skip_ledger": "true"
    },
    "opening_balance": {
      "enabled": true,
      "source": "calculated"
    }
  },

  "owner_disbursements": {
    "columns": {
      "owner_id":        { "target": "owner_email", "lookup": "owners" },
      "property_ref":    { "target": "property_id", "lookup": "properties" },
      "gross_amount":    { "target": "amount" },
      "commission_pct":  { "target": "commission_rate" },
      "net_paid":        { "target": "net_amount" },
      "payout_date":     { "target": "disbursement_date", "date_format": "DD/MM/YYYY" },
      "period_from":     { "target": "period_start", "date_format": "DD/MM/YYYY" },
      "period_to":       { "target": "period_end", "date_format": "DD/MM/YYYY" },
      "pay_method":      { "target": "payment_method", "value_map": "payment_methods" },
      "bank_ref":        { "target": "transaction_reference" },
      "status":          { "target": "status", "value_map": "disbursement_status" },
      "remark":          { "target": "notes" }
    },
    "defaults": {
      "currency": "XOF",
      "skip_ledger": "true"
    },
    "opening_balance": {
      "enabled": true,
      "source": "calculated"
    }
  },

  "expenses": {
    "columns": {
      "expense_type":    { "target": "category", "value_map": "expense_categories" },
      "description":     { "target": "description" },
      "invoice_ref":     { "target": "reference" },
      "amount":          { "target": "amount" },
      "vat":             { "target": "tax_amount" },
      "charged_to":      { "target": "bearer_type", "value_map": "bearer_types" },
      "owner_id":        { "target": "bearer_identifier", "lookup": "owners", "field": "owner_email" },
      "property_ref":    { "target": "property_reference", "lookup": "properties" },
      "supplier":        { "target": "vendor_name" },
      "expense_date":    { "target": "incurred_date", "date_format": "DD/MM/YYYY" },
      "payment_due":     { "target": "due_date", "date_format": "DD/MM/YYYY" },
      "expense_status":  { "target": "status", "value_map": "expense_status" },
      "note":            { "target": "notes" }
    },
    "defaults": {
      "currency": "XOF"
    }
  },

  "value_maps": {
    "payment_status": {
      "PAID": "paid",
      "PARTIAL": "partial",
      "UNPAID": "overdue",
      "PENDING": "pending",
      "VOID": "cancelled",
      "CANCELLED": "cancelled"
    },
    "payment_methods": {
      "BANK": "bank_transfer",
      "CASH": "cash",
      "CHECK": "check",
      "CHEQUE": "check",
      "OM": "orange_money",
      "ORANGE": "orange_money",
      "WAVE": "wave",
      "MOMO": "mtn_momo",
      "MTN": "mtn_momo",
      "CARD": "card",
      "MOBILE": "other",
      "": "other"
    },
    "disbursement_status": {
      "PAID": "completed",
      "SENT": "completed",
      "PENDING": "pending",
      "CANCELLED": "cancelled"
    },
    "expense_categories": {
      "MAINTENANCE": "maintenance",
      "REPAIR": "repair",
      "INSURANCE": "insurance",
      "UTILITY": "utilities",
      "WATER": "utilities",
      "ELECTRICITY": "utilities",
      "SECURITY": "security",
      "CLEANING": "cleaning",
      "GARDEN": "gardening",
      "LEGAL": "professional_legal",
      "ACCOUNTING": "professional_accounting",
      "TAX": "property_tax",
      "OTHER": "other"
    },
    "bearer_types": {
      "OWNER": "owner",
      "TENANT": "renter",
      "AGENCY": "agency",
      "PROPRIETAIRE": "owner",
      "LOCATAIRE": "renter",
      "AGENCE": "agency"
    },
    "expense_status": {
      "PAID": "paid",
      "APPROVED": "approved",
      "PENDING": "pending_approval",
      "DRAFT": "draft"
    }
  }
}
```

---

## 3. Entity Map — The Key Piece

The `entity_map` section is the **only customer-specific part** that must be created manually for each migration. It maps legacy identifiers to MAAGI entities.

### Renter mappings

Each legacy renter ID maps to a MAAGI renter code, and optionally to a specific lease, property, or unit for disambiguation:

```json
"renters": {
  "lookup_by": "legacy_id",
  "mappings": {
    "T001": {
      "renter_code": "R-DIALL",
      "lease_number": "LSE-20250101-APT01"
    },
    "T002": {
      "renter_code": "R-KONE0"
    },
    "T003": {
      "renter_code": "R-TRAOR",
      "property_code": "P-VILLA1"
    },
    "T005": {
      "renter_code": "R-ABCDE",
      "property_code": "P-IMMEUBLE-A",
      "unit_number": "U-APT-301"
    },
    "T005-P": {
      "renter_code": "R-ABCDE",
      "property_code": "P-IMMEUBLE-A",
      "unit_number": "U-PRK-B12"
    }
  }
}
```

When the transform script encounters `tenant_id = T001` in a payment row:
1. Looks up `T001` in `entity_map.renters.mappings`
2. Finds `renter_code: "R-DIALL"` and `lease_number: "LSE-20250101-APT01"`
3. Outputs `lease_id = LSE-20250101-APT01` (preferred) or `renter_code = R-DIALL` (fallback)

**Resolution hierarchy for multi-lease renters:**

| Renter scenario | Required mapping fields |
|-----------------|----------------------|
| 1 lease total | `renter_code` only |
| Multiple leases on different properties | `renter_code` + `property_code` |
| Multiple leases on same property (different units) | `renter_code` + `property_code` + `unit_number` |
| Any scenario (safest) | `lease_number` |

Note: In legacy systems where a renter has an apartment AND a parking space in the same building, these are typically tracked as separate contracts/accounts. Each needs its own mapping entry (e.g., `T005` for the apartment, `T005-P` for the parking).

### Owner mappings

```json
"owners": {
  "lookup_by": "legacy_id",
  "mappings": {
    "O001": { "owner_email": "amadou@example.com", "property_code": "P-VILLA1" },
    "O002": { "owner_email": "fatou@example.com", "property_code": "P-APT01" }
  }
}
```

### Property mappings

```json
"properties": {
  "lookup_by": "legacy_id",
  "mappings": {
    "P01": "P-VILLA1",
    "P02": "P-APT01"
  }
}
```

### Building the entity map

The entity map can be built by:
1. Exporting renters/owners from MAAGI (`GET /renters/export`, `GET /owners/export`)
2. Exporting renters/owners from the legacy system
3. Matching by name, email, or phone number
4. For multi-lease renters, also matching by property address

This is a **manual one-time step** per customer. The mapping file is reusable across multiple import runs (e.g., if the first import has errors and needs to be re-run after corrections).

---

## 4. Opening Balance Calculation

When `opening_balance.source = "calculated"`, the script computes opening balances automatically from the legacy data:

### For renter payments

```
For each renter (grouped by legacy renter ID):
  1. Filter payments BEFORE cutoff_date
  2. total_due = sum of all due amounts before cutoff
  3. total_paid = sum of all paid amounts before cutoff
  4. opening_balance = total_due - total_paid
  5. Set on the FIRST row for this renter in the output CSV
  6. Only include rows ON or AFTER cutoff_date in the output
```

### For owner disbursements

```
For each owner (grouped by legacy owner ID):
  1. Filter disbursements BEFORE cutoff_date
  2. total_rent_collected = sum of gross amounts (what agency collected from renters)
  3. total_commission = sum of commissions taken
  4. total_expenses = sum of owner-bearer expenses before cutoff
  5. total_disbursed = sum of net amounts paid to owner
  6. opening_balance = total_rent_collected - total_commission - total_expenses - total_disbursed
  7. Set on the FIRST row for this owner in the output CSV
```

### When `opening_balance.source = "manual"`

The opening balance is provided as a separate CSV or JSON file:
```json
{
  "T001": 720000,
  "T002": 0,
  "T003": 1200000
}
```

Useful when the agency has already calculated balances manually or when the legacy data is incomplete.

---

## 5. Date Format Handling

The transform script supports multiple date formats per column via `date_format`:

| Format string | Example | Notes |
|--------------|---------|-------|
| `YYYY-MM-DD` | 2025-01-15 | ISO standard (default) |
| `DD/MM/YYYY` | 15/01/2025 | French convention |
| `DD-MM-YYYY` | 15-01-2025 | Alternative French |
| `MM/DD/YYYY` | 01/15/2025 | US convention |
| `DD.MM.YYYY` | 15.01.2025 | European alternative |
| `auto` | Any of the above | Auto-detect (slower, less reliable) |

All dates are output in `YYYY-MM-DD` format for MAAGI.

---

## 6. Amount Scaling

Some legacy systems store amounts differently:

| Legacy format | Config | Transformation |
|--------------|--------|---------------|
| Whole units (360000 = 360,000 XOF) | `"scale": 1` (default) | No change |
| With decimals (360000.00 = 360,000 XOF) | `"scale": 1, "truncate_decimals": true` | Truncate to integer |
| In thousands (360 = 360,000 XOF) | `"scale": 1000` | Multiply by 1000 |
| In cents (36000000 = 360,000 XOF) | `"scale": 0.01` | Multiply by 0.01 |

Configure per column if needed:
```json
"rent_amount": { "target": "amount_due", "scale": 1000 }
```

---

## 7. Transform Script Usage

```bash
# Install
pip install maagi-migrate   # or use the bundled script

# Run transform
maagi-migrate transform \
  --config butler-homes-mapping.json \
  --input legacy-payments.csv \
  --output-dir ./output/ \
  --type renter_payments

# Output:
#   ./output/renter-payments.csv          (MAAGI format)
#   ./output/renter-payments-report.json  (validation report)
#   ./output/renter-payments-balances.csv (opening balance summary)

# Package as ZIP with attachments
maagi-migrate package \
  --csv ./output/renter-payments.csv \
  --attachments ./legacy-receipts/ \
  --output butler-homes-payments-2025.zip

# Upload to MAAGI
curl -X POST http://maagi.example.com/api/v1/imports/jobs \
  -H "Authorization: Bearer $TOKEN" \
  -F "entity_type=renter_payments" \
  -F "file=@butler-homes-payments-2025.zip"
```

### Transform all three types at once

```bash
maagi-migrate transform-all \
  --config butler-homes-mapping.json \
  --payments legacy-payments.csv \
  --disbursements legacy-disbursements.csv \
  --expenses legacy-expenses.csv \
  --output-dir ./output/

# Outputs:
#   ./output/renter-payments.csv
#   ./output/owner-disbursements.csv
#   ./output/expenses.csv
#   ./output/migration-report.json
```

---

## 8. Validation Report

The transform script generates a validation report:

```json
{
  "source_file": "legacy-payments.csv",
  "total_rows": 250,
  "output_rows": 180,
  "skipped_rows": 70,
  "skipped_reason": {
    "before_cutoff": 65,
    "unmapped_renter": 3,
    "invalid_date": 2
  },
  "opening_balances": {
    "R-DIALL": 720000,
    "R-KONE0": 0,
    "R-TRAOR": 1200000
  },
  "warnings": [
    "Row 45: renter T099 not found in entity_map — skipped",
    "Row 112: date '31/02/2025' is invalid — skipped",
    "Row 200: amount_paid (500000) > amount_due (360000) — overpayment"
  ],
  "totals": {
    "total_due": 64800000,
    "total_paid": 54000000,
    "total_opening_balance": 1920000
  }
}
```

---

## 9. Creating a New Customer Mapping

### Step-by-step

1. **Get a sample of the legacy data** (first 10-20 rows of each CSV)
2. **Identify column names** and their MAAGI equivalents
3. **Export renters and owners from MAAGI** (after initial entity import)
4. **Match legacy IDs to MAAGI codes** by name/email/phone
5. **Create the mapping JSON** using the schema above
6. **Run transform on the sample** to verify
7. **Review the validation report** for warnings
8. **Run transform on the full data**
9. **Import to MAAGI** and verify totals

### Template for new customers

Start with a copy of `mapping-template.json` and fill in:
- `customer.name`
- `customer.cutoff_date`
- `entity_map.renters.mappings` (one entry per renter)
- `entity_map.owners.mappings` (one entry per owner)
- `entity_map.properties.mappings` (one entry per property)
- Column mappings (only change if legacy column names differ from the template)
- Value maps (only change if legacy uses different status/method names)

---

## 10. Bundle-driven workflow (`--bundle`)

The legacy-or-handwritten `entity_map` JSON above is being superseded for net-new
customer migrations by the **bundle** workflow described in
[`legacy-id-persistence-and-payment-resolver.md`](./legacy-id-persistence-and-payment-resolver.md).
Instead of asking the customer to hand-write an `entity_map`, the agency
exports a **single denormalised lease CSV** from MAAGI (the
`GET /api/v1/rental/leases/export?include_owner=true&include_legacy_ids=true&active_only=true`
endpoint, see [`lease-export-proposal.md`](../../leases/lease-export-proposal.md))
and hands it to `transform.py` via the `--bundle` flag.

### How it works

`transform.py --bundle <file.csv>` loads the bundle into five in-memory
lookup dicts keyed on the `legacy_*_id` columns:

- `leases_by_legacy_lease_id`        — for **resolver strategy 1**
- `leases_by_legacy_lease_number`    — for **resolver strategy 2**
- `renters_by_legacy_renter_id`      — for triangulation
- `properties_by_legacy_property_id` — for triangulation
- `units_by_legacy_unit_id`          — for triangulation disambiguation

For each row in the legacy payment file the script tries the three
resolver strategies in priority order:

1. **By `legacy_lease_id`.** If the customer's legacy system tracks leases
   as first-class entities, this is direct and unambiguous.
2. **By `legacy_lease_number`.** Same direct lookup against a different key —
   for legacy systems with human-readable lease numbers.
3. **Triangulation.** Resolve the renter via `legacy_renter_id`, the property
   via `legacy_property_id`, then filter the bundle's leases to those where
   `start_date <= payment_date <= end_date`. If the row also carries
   `legacy_unit_id`, narrow further by unit.

Each input row lands in exactly one of three buckets:

| Outcome | Output file | What's in the row |
|---------|-------------|-------------------|
| 1 match | `renter-payments.csv` | Canonical MAAGI columns, `lease_id` filled with the matched `lease_number`. Ready to import. |
| 0 matches | `unresolved-payments.csv` | Original legacy fields plus `_reason` (`renter not found`, `property not found`, `no active lease on date`, ...) |
| ≥2 matches | `ambiguous-payments.csv` | Original legacy fields plus `_reason="multiple leases match"` and `_candidate_lease_numbers` (comma-separated). |

### Bundle staleness contract

Because the bundle is a snapshot of MAAGI's data at export time, any
entities created between export and transform won't be in the lookup dicts.
`transform.py` checks the bundle's mtime against the current run time:

- **delta ≤ 24h** — silent.
- **24h < delta ≤ 7d** — prints a warning to stderr and proceeds.
- **delta > 7d** — hard-error; re-export and try again.

---

## 11. File-format pre-flight flags

Some francophone legacy exports (Butler's `Paiement_locataire_v4.csv` is a
representative example) ship with quirks that need to be accommodated
before parsing:

| Flag | Default | Purpose |
|------|---------|---------|
| `--encoding latin-1` | `utf-8` | Switches the file open to latin-1. UTF-8 with BOM is auto-handled when `--encoding utf-8`. |
| `--skip-rows N` | `0` | Discards N raw lines before the header row. The Butler file has 2 leading blank lines; use `--skip-rows 2`. |
| `--csv-dialect excel-fr` | (excel) | Preset for francophone Excel exports — semicolon delimiter (`;`), doubled quotes, BOM tolerance. Wins over `--delimiter`. |

These flags compose. For a francophone Excel CSV with leading blank lines
in latin-1 you would set all three.

---

## 12. Butler Homes worked example

End-to-end command for the Butler `Paiement_locataire_v4.csv` (945 rows,
latin-1, two leading blank lines, comma-delimited):

```bash
# 1. Agency exports the lease bundle from MAAGI (one click in the UI):
curl -sS \
  -H "Authorization: Bearer $AGENCY_TOKEN" \
  "https://maagi.example.com/api/v1/rental/leases/export?include_owner=true&include_legacy_ids=true&active_only=true" \
  -o butler-leases-export-2026-05-10.csv

# 2. Transform the legacy payment file:
python transform.py \
  --bundle butler-leases-export-2026-05-10.csv \
  --input  /tmp/Paiement_locataire_v4.csv \
  --output-dir ./out \
  --type renter_payments \
  --encoding latin-1 \
  --skip-rows 2

# 3. Inspect the splits:
ls ./out
#   renter-payments.csv         <- ready to import
#   unresolved-payments.csv     <- needs operator action
#   ambiguous-payments.csv      <- needs operator action
#   renter-payments-report.json <- summary counts

# 4. Import the resolved file via the standard path:
curl -X POST https://maagi.example.com/api/v1/imports/jobs \
  -H "Authorization: Bearer $AGENCY_TOKEN" \
  -F "entity_type=renter_payments" \
  -F "file=@./out/renter-payments.csv"
```

Notes:
- The Butler file is comma-delimited (not semicolon), so `--csv-dialect`
  is **not** needed. If a future export uses semicolons, add
  `--csv-dialect excel-fr`.
- Per Decisions §6 of the resolver proposal, the column map for Butler
  routes `iddem -> legacy_renter_id`, `id_bien -> legacy_property_id`,
  `idpro -> legacy_owner_id`. No customer re-export required for the
  renter side.

---

## 13. Troubleshooting

### `unresolved-payments.csv` rows

Each row carries a `_reason` column. Common values:

| `_reason` | What to do |
|-----------|------------|
| `renter not found` | The `legacy_renter_id` (e.g. `iddem`) on the payment row doesn't appear on any lease in the bundle. Either the renter wasn't part of the legacy combo import, or the bundle is stale. **Re-export the bundle**, or **re-run the legacy combo import** to bring this renter in, then re-run the transform. |
| `property not found` | Same shape but for the property. Check that the legacy property was imported with `legacy_property_id` populated. |
| `no active lease on date` | Renter and property both exist, but no lease in the bundle covers the payment date. Often means the lease was terminated/expired before the payment, or the lease was created after the payment date. Operator should hand-edit the row to set `lease_id` directly and move it into `renter-payments.csv`. |
| `missing legacy_renter_id` / `missing legacy_property_id` | The payment row didn't carry the expected legacy ID column. Re-check the column mapping config for typos. |

### `ambiguous-payments.csv` rows

Each row carries `_candidate_lease_numbers` (comma-separated). Common
cause: a renter has multiple overlapping leases on the same property
(e.g. apartment + parking spot in the same building) and the legacy
payment row has no `legacy_unit_id` to disambiguate.

Operator workflow:
1. Open the file in a spreadsheet.
2. For each row, look at the `_candidate_lease_numbers` and pick the
   correct one based on the amount, the date, or the operator's domain
   knowledge of that renter.
3. Move the row into `renter-payments.csv` with the chosen `lease_id`
   filled in.
4. Long-term fix: ask the customer if their legacy system can emit a
   unit-level identifier on the payment export. Even a free-text
   `unit_label` is enough — see Decisions §9 of the resolver proposal.

### Bundle staleness warning

```
warning: bundle is 38.5 hours old; entities created since export will
land in unresolved-payments.csv
```

Re-export the bundle if entities have been created in MAAGI since the
last export. If you're confident no new renters/leases/properties have
been created in the window, the warning is informational and you can
proceed.

### Bundle staleness hard-error

```
bundle is too old (8.2 days since export); re-export and try again.
```

The bundle is older than 7 days — `transform.py` refuses to run. Re-run
the lease export endpoint to get a fresh CSV.

---

## 13. Re-import orchestration (`reimport.sh`)

`scripts/legacy-migrate/reimport.sh` chains the whole cycle for one tenant (clean →
combo → export bundles → transform → import → reconcile). Current entity coverage:

| Source file | Entity type | transform `--type` | Processor | `reimport.sh` flag | Per-customer config |
|---|---|---|---|---|---|
| hierarchy (combo) | leases/renters/properties/units | — (uploaded raw) | legacy_combo | default | — |
| factures | invoices | `invoices` | invoices | `--invoice-first` | `mapping-template.json` / per-customer |
| paiements | renter payments | `renter_payments` | renter_payment | default | `payments-mapping-*.json` |
| premiers-paiements | first payments | `renter_payments` | renter_payment | `--with-premier` | `payments-mapping-premier.json` |
| reversements | owner disbursements | `owner_disbursements` | owner_disbursement | `--with-disbursements` | `disbursements-mapping-*.json` |
| depenses | **expenses** | `expenses` | expense | **`--with-expenses`** | `expenses-mapping.json` |
| A1 soldes-locataires | renter opening balances | `renter_opening_balances` | renter_opening_balance | `--with-opening-balances` | `balance-mapping-*.json` |
| A2 solde-proprietaires | **owner opening balances** | — (no type yet) | — | — | — (planned `owner_opening_balances`) |

Notes:
- Per-customer configs live under the **gitignored** `examples/<customer>/` (operator-local
  calibration data); only the generic `mapping-template.json` and these docs are committed.
- **Configs are calibrated to the exact source column headers.** A cleaner / renamed export
  (e.g. `mntloyer` → `monthly_rent`) needs its OWN config kept alongside the legacy one — don't
  edit the legacy config in place. `transform.py` maps by header name after `--skip-rows`.
- **Owner opening balances (A2)** now have a dedicated import path: `transform.py --type
  owner_opening_balances` (A2 `solde` → `balance` with `scale:-1`) → `entity_type=owner_opening_balances`
  → `OwnerAccountService` credit/debit, run via `reimport.sh --with-owner-balances` (after
  disbursements). See [`owner-opening-balances-import.md`](./owner-opening-balances-import.md) (built,
  rev 0.2). The disbursement-*derived* opening balance (§4) remains the fallback when no A2 file is provided.
- The **export steps (4–5)** that build the legacy-id→MAAGI-id bundle are slated for removal via
  server-side legacy-id resolution — see [`internal-legacy-id-resolution.md`](./internal-legacy-id-resolution.md).
