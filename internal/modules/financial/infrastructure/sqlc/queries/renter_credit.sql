-- Aggregates wave — RenterCreditRepository.BalanceByClient. New seam:
-- RenterCreditRepository had no sqlc reader before this file.
--
-- amount is a Money-shaped jsonb column ({amount,currency}) —
-- SUM((amount->>'amount')::bigint) cast back to ::bigint mirrors the ledger
-- SumBySource idiom (ledger_entry.sql) exactly. RLS on the RunInTenantTx
-- connection is a second, redundant layer on top of the explicit
-- tenant_id/client_id predicate, matching the GORM path.

-- name: SumRenterCreditByClient :one
-- Mirrors RenterCreditRepository.BalanceByClient. COALESCE both aggregates so
-- a no-match result reads as (0, "") — the zero-value sharedDomain.Money{}
-- the GORM in-app-loop returns for zero entries — computed in SQL rather than
-- Go. See ledger_entry.sql's SumLedgerEntriesBySource comment for why the
-- currency COALESCE is required (sqlc does not infer MAX(...)::text as
-- nullable here, even though Postgres returns NULL for it over zero rows).
SELECT
  COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total,
  COALESCE(MAX(amount->>'currency'), '')::text AS currency
FROM financial.renter_credit_entries
WHERE tenant_id = $1 AND client_id = $2;

-- Bundle 5a-4 (additive): pgx write primitive for RenterCreditRepository,
-- alongside the existing GORM AddCredit in renter_credit_repository.go.
-- Nothing is flipped by this query — see renter_credit_pgx_writer.go. This
-- table has no version/optimistic-lock column and entries are append-only
-- (no Update/Delete).

-- name: CreateRenterCreditEntry :exec
-- Mirrors RenterCreditRepository.AddCredit's GORM
-- db.Create(&entry) via domain.NewRenterCreditEntry.
INSERT INTO financial.renter_credit_entries (
    id, tenant_id, client_id, amount, reason, source_payment_id,
    created_at, updated_at, created_by, updated_by
) VALUES (
    sqlc.arg(id), sqlc.arg(tenant_id), sqlc.arg(client_id), sqlc.arg(amount), sqlc.arg(reason), sqlc.arg(source_payment_id),
    sqlc.arg(created_at), sqlc.arg(updated_at), sqlc.arg(created_by), sqlc.arg(updated_by)
);
