# Expense Bulk Import — Template Reference

**Entity type**: `expenses`  
**Import endpoint**: `POST /api/v1/imports/jobs` with `entity_type=expenses`  
**Sample file**: `expenses_sample.csv`

---

## Column Reference

| Column | Required | Format | Description |
|---|---|---|---|
| `category` | Yes | enum | Expense category. See valid values below. |
| `subcategory` | No | string | Free-form sub-classification for reporting. |
| `description` | Yes | string (max 2000) | Human-readable expense description. |
| `reference` | No | string | External invoice/bill reference. Used for idempotency — duplicate rows with the same reference + bearer + date are skipped. |
| `amount` | Yes | decimal > 0 | Amount in the given currency (e.g. `150000` = 150 000 XOF). |
| `currency` | No | ISO 4217 | 3-letter currency code. Defaults to `XOF` when empty. |
| `tax_amount` | No | decimal ≥ 0 | Tax portion. Added to `total_amount` by the service. |
| `bearer_type` | Yes | enum | `owner`, `renter`, `agency`, `passthrough` |
| `bearer_identifier` | No | string | Email or owner-code for `bearer_type=owner`; renter email for `bearer_type=renter`. Ignored for `agency`/`passthrough`. |
| `property_reference` | No | string | Property UUID or property code. Looked up at import time; expense is created with `property_id=null` and a warning if not found. |
| `vendor_name` | No | string | Vendor display name. Looked up by exact name (case-insensitive). Created as `kind=other` if not found. |
| `incurred_date` | Yes | YYYY-MM-DD | Date the expense was incurred. |
| `due_date` | No | YYYY-MM-DD | Payment due date. |
| `status` | No | enum | Target lifecycle status: `draft` (default), `pending_approval`, `approved`, `paid`. The processor advances the expense through intermediate steps in order. |
| `notes` | No | string | Free-form notes stored in expense metadata. |

---

## Valid `category` Values

`maintenance`, `repair`, `insurance`, `utilities`, `hoa_fees`, `property_tax`, `land_tax`, `cleaning`, `security`, `gardening`, `office_rent`, `software_subscription`, `marketing`, `professional_legal`, `professional_accounting`, `bank_fees`, `office_supplies`, `travel`, `damage`, `late_penalty`, `other`

---

## Status Advancement

When `status` is higher than `draft`, the processor calls the expense lifecycle methods in order:

`draft` → **Submit** → `pending_approval` → **Approve** → `approved` → **MarkPaid** → `paid`

Each step stops on the first failure. The expense is left at its last successfully reached status and a `status_advance_error` key is added to the row metadata.

**Important limitation**: If `bearer_type=owner` and the `bearer_identifier` cannot be resolved to a known owner, a `status` of `approved` or `paid` is automatically degraded to `draft`. This is because the ledger accrual posting (triggered at `Approve`) requires a valid `bearer_id` for owner-bearer expenses. The degradation is noted in the row metadata under `status_degraded_to_draft`.

---

## Idempotency

If `SkipDuplicates` is enabled (default) and `reference` is non-empty, the processor checks for an existing expense with the same `reference`, `bearer_id`, `property_id`, `vendor_id`, and `incurred_date`. If a match is found, the row is counted as a duplicate (skipped, not an error).

Running the same CSV twice is safe: duplicate rows are skipped, not re-created.

---

## Examples

```csv
category,subcategory,description,reference,amount,currency,tax_amount,bearer_type,bearer_identifier,property_reference,vendor_name,incurred_date,due_date,status,notes
maintenance,plumbing,Réparation robinetterie,FAC-001,75000,XOF,,owner,amadou@example.sn,PROP-001,,2024-01-10,2024-02-10,approved,
utilities,,Facture eau janvier,EAU-2024-01,28000,XOF,,agency,,PROP-001,SDE,2024-01-31,,paid,
```
