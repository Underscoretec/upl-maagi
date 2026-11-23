# Historical Transaction Import - Implementation Guide

## Overview

Agencies migrating to MAAGI carry years of historical payment data. This feature supports importing:

1. **Renter Payments** — rent collected from tenants (entity type: `renter_payments`)
2. **Owner Disbursements** — payments made to property owners (entity type: `owner_disbursements`)

### Two-Phase Approach

- **Phase A (Import)**: CSV upload creates `RentPayment` or `Transaction` records. Each row has a `skip_ledger` column (default `true`). Rows with `skip_ledger=true` get `ledger_status='pending'` (no ledger impact). Rows with `skip_ledger=false` are posted immediately.
- **Phase B (Selective Posting)**: Agency reviews pending records in the UI and selectively posts them via API endpoints.

## API Endpoints

### Import (Phase A)

Use the standard import job flow:

```
POST /api/v1/imports/jobs
Content-Type: multipart/form-data

entity_type: renter_payments (or owner_disbursements)
file: <CSV file>
```

### Ledger Posting (Phase B)

```
# Post selected records to ledger
POST /api/v1/imports/jobs/:id/post-ledger
{
  "payment_ids": ["uuid1", "uuid2"],  // Specific IDs (empty = use post_all)
  "post_all": false                    // If true, post all pending records
}

# Skip ledger posting for records
PATCH /api/v1/imports/jobs/:id/skip-ledger
{
  "payment_ids": ["uuid1", "uuid2"],
  "reason": "Historical data - no ledger impact needed"
}

# Get ledger status summary
GET /api/v1/imports/jobs/:id/ledger-status
# Returns: { "total": 100, "posted": 30, "pending": 60, "skipped": 10 }
```

## CSV Formats

### Renter Payments

| Column | Required | Description |
|--------|----------|-------------|
| `lease_id` | Conditional | Lease UUID or lease number (either this or `renter_code` required) |
| `renter_code` | Conditional | Renter code for lease resolution |
| `property_id` | No | Property UUID or code for disambiguation |
| `amount_due` | Yes | Amount due in XOF |
| `amount_paid` | Yes | Amount collected |
| `currency` | No | Default: XOF |
| `due_date` | Yes | YYYY-MM-DD, DD/MM/YYYY, or DD-MM-YYYY |
| `paid_date` | Conditional | Required if status is `paid` or `partial` |
| `status` | Yes | `paid`, `partial`, `overdue`, `cancelled`, `pending` |
| `payment_method` | No | `cash`, `bank_transfer`, `orange_money`, `wave`, `mtn_momo`, `check`, `card`, `other` |
| `transaction_reference` | No | External receipt number |
| `late_fee_amount` | No | Late fee in XOF |
| `notes` | No | Additional notes |
| `attachment_files` | No | Comma-separated filenames in ZIP |
| `skip_ledger` | No | Default: `true` |

### Owner Disbursements

| Column | Required | Description |
|--------|----------|-------------|
| `property_id` | Yes | Property UUID or code |
| `owner_email` | Yes | Owner email for resolution |
| `amount` | Yes | Gross disbursement amount in XOF |
| `currency` | No | Default: XOF |
| `commission_amount` | No | Agency commission deducted |
| `commission_rate` | No | Commission percentage (0-100) |
| `net_amount` | No | Net after commission (calculated if omitted) |
| `disbursement_date` | Yes | YYYY-MM-DD |
| `period_start` | No | Rental period start |
| `period_end` | No | Rental period end |
| `payment_method` | No | `bank_transfer`, `cash`, `check`, `orange_money`, `wave`, `other` |
| `transaction_reference` | No | External reference |
| `status` | Yes | `completed`, `pending`, `cancelled` |
| `notes` | No | Additional notes |
| `engagement_id` | No | Related engagement UUID |
| `attachment_files` | No | Comma-separated filenames |
| `skip_ledger` | No | Default: `true` |

## Database Changes

### rental.rent_payments

Added columns:
- `source` (varchar(20), default 'manual') — `manual` or `import`
- `ledger_status` (varchar(20), default 'posted') — `posted`, `pending`, `skipped`
- `import_job_id` (uuid, nullable) — link to import job

### financial.transactions

Added columns:
- `ledger_status` (varchar(20), default 'posted') — `posted`, `pending`, `skipped`
- `import_job_id` (uuid, nullable) — link to import job

## Key Files

| File | Purpose |
|------|---------|
| `internal/modules/import/infrastructure/processors/renter_payment_import_processor.go` | Renter payment processor |
| `internal/modules/import/infrastructure/processors/owner_disbursement_import_processor.go` | Owner disbursement processor |
| `internal/modules/import/application/services/ledger_posting_service.go` | Phase B ledger posting service |
| `internal/modules/import/interfaces/http/handlers/import_handler_v2.go` | HTTP handlers (PostToLedger, SkipLedger, GetLedgerStatus) |
| `cmd/api/bootstrap/modules/import.go` | Bootstrap wiring |
| `internal/infrastructure/database/migrations/20260226000001_*.sql` | rent_payments migration |
| `internal/infrastructure/database/migrations/20260226000002_*.sql` | transactions migration |
