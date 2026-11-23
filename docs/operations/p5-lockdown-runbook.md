# P5 Lock-down Runbook — Revoke Direct Ledger Writes

## Revision History

| Date | Change |
|------|--------|
| 2026-05-19 | Initial draft — P5 implementation complete |

---

## What This Lock-down Does

Phase P5 ships a migration that revokes INSERT, UPDATE, and DELETE on
`financial.ledger_entries` from the `app_user` database role.

After Phase P4 (all 20 sub-phases), the `LedgerProjector` is the sole
legitimate writer to the ledger table. Any service that still tries to write
directly will fail with a PostgreSQL permission-denied error, surfacing
regressions immediately rather than silently corrupting customer data.

**SELECT (read) is NOT revoked.** The agency UI and all reporting queries
continue to work without change.

The migration file is:

```
internal/infrastructure/database/migrations/manual/20260520000001_revoke_app_user_ledger_writes.sql
```

It lives in `migrations/manual/`, which is NOT picked up by the Goose
auto-startup runner. Applying it requires an explicit operator command
(see Applying the Migration below).

---

## Pre-requisites

Before applying this migration, ALL of the following must be true:

1. All 20 Phase P4 feature flags are ON in production:
   - `use_alt_b_for_owner_payouts`
   - `use_alt_b_for_post_charge_to_renter`
   - `use_alt_b_for_post_payment_to_renter`
   - `use_alt_b_for_rent_collection_runtime`
   - `use_alt_b_for_post_charge_to_owner`
   - `use_alt_b_for_post_payment_to_owner`
   - `use_alt_b_for_owner_account_credit`
   - `use_alt_b_for_owner_account_debit`
   - `use_alt_b_for_renter_settlement`
   - `use_alt_b_for_renter_refund`
   - `use_alt_b_for_agency_income`
   - `use_alt_b_for_agency_expense`
   - `use_alt_b_for_ledger_adjustment`
   - `use_alt_b_for_expense_accrual`
   - `use_alt_b_for_expense_payment`
   - `use_alt_b_for_expense_void`
   - `use_alt_b_for_owner_advance_disbursement`
   - `use_alt_b_for_owner_advance_recoupment`
   - `use_alt_b_for_sales_offers`
   - `use_alt_b_for_renter_import`

2. All flags have been stable for **at least 1 week** in production with zero
   shadow-mismatch alerts firing.

3. The shadow-mismatch Prometheus metric `ledger_shadow_mismatch_total` has
   been at 0 for the stability window.

4. A full database backup has been taken within the past 24 hours.

---

## Applying the Migration

The migration file is in `migrations/manual/` and must be run explicitly via
the Goose CLI (not through the application startup).

```bash
# Set connection string
export DB_URL="postgres://app_user:PASSWORD@HOST:5432/maagi_db?sslmode=require"

# Dry-run first (check what would be applied)
goose -dir internal/infrastructure/database/migrations/manual \
  postgres "$DB_URL" status

# Apply the lock-down migration
goose -dir internal/infrastructure/database/migrations/manual \
  postgres "$DB_URL" up
```

If Goose CLI is not installed:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

---

## Verifying the Lock-down

After the migration runs, verify that the permission has been revoked:

```bash
# Connect as app_user and try a direct INSERT — should fail with permission denied
psql "$DB_URL" -c "
  INSERT INTO financial.ledger_entries
    (id, account_id, account_type, entry_type, category, description,
     amount, balance, transaction_id, tenant_id, created_by, occurred_at, posted_at)
  VALUES
    (gen_random_uuid(), gen_random_uuid(), 'agency', 'debit', 'test', 'test',
     '{\"amount\":1,\"currency\":\"XOF\"}'::jsonb,
     '{\"amount\":0,\"currency\":\"XOF\"}'::jsonb,
     gen_random_uuid(), gen_random_uuid(), gen_random_uuid(),
     now(), now());
"
# Expected output: ERROR: permission denied for table ledger_entries

# Verify SELECT still works
psql "$DB_URL" -c "SELECT COUNT(*) FROM financial.ledger_entries LIMIT 1;"
# Expected output: count row (any number) — no error
```

---

## Using the Rebuild Tool (if something goes wrong)

If a bug or data fix corrupts the ledger projection, use the admin rebuild
endpoint to re-derive entries from the source-of-truth transactions table:

```bash
# Requires a valid platform-admin JWT
curl -X POST \
  -H "Authorization: Bearer $ADMIN_JWT" \
  'https://api.maagi.io/api/v1/outbox/replay-transactions-to-ledger?tenant_id=<TENANT_UUID>'
```

The response includes:
- `ledger_rows_deleted` — projection-owned rows wiped
- `transactions_replayed` — transactions iterated
- `ledger_rows_created` — new entries inserted
- `errors` — per-transaction errors (non-fatal; rebuild continues)
- `started_at` / `completed_at` — timing

The rebuild is idempotent — running it twice produces the same result with
no duplicate rows (unique partial index on `(transaction_id, leg_index)`).

---

## Rollback

To restore direct-write access to `app_user` (emergency only):

```bash
goose -dir internal/infrastructure/database/migrations/manual \
  postgres "$DB_URL" down
```

This executes the `-- +goose Down` section of the migration, which runs:

```sql
GRANT INSERT, UPDATE, DELETE ON financial.ledger_entries TO app_user;
```

After rollback, investigate why the lock-down caused a failure — the root
cause is almost certainly a code path that was not yet migrated to the
Alt-B pipeline.
