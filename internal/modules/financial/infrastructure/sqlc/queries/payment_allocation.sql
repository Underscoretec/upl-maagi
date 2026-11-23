-- Aggregates wave — PaymentAllocationRepository.SumByInvoice. New seam:
-- PaymentAllocationRepository had no sqlc reader before this file.
--
-- SumByInvoice takes no tenantID parameter on the domain interface — the
-- GORM path (FindByInvoice, which SumByInvoice sums in app code) never
-- filters by tenant_id either, relying entirely on the RLS-scoped connection
-- TenantContextMiddleware attaches to ctx. The sqlc reader reproduces that
-- exactly: tenant scope for RunInTenantTx comes from
-- database.TenantFromContext(ctx), same pattern as commission_sqlc_reader.go
-- / recurring_schedule_sqlc_reader.go.
--
-- amount is a Money-shaped jsonb column ({amount,currency}) —
-- SUM((amount->>'amount')::bigint) cast back to ::bigint mirrors the ledger
-- SumBySource idiom (ledger_entry.sql) exactly.

-- Final deferred-reads phase: FindByInvoice/FindByPayment/FindByReceiptRef.
-- All three are fixed-predicate, unpaginated list reads (no COUNT companion,
-- matching the domain interface's single-slice return), ordered exactly like
-- their GORM counterparts. SELECT * so all three share one generated model
-- (FinancialPaymentAllocation) and one mapper -- this is the repository's
-- first SELECT * query; the aggregates wave only ever selected SUM/MAX
-- scalars, never the full row, so amount needed its own sqlc.yaml override
-- (added alongside this query) to decode as domain.Money.

-- name: ListPaymentAllocationsByInvoice :many
-- Mirrors FindByInvoice: an invoice's allocations, oldest first. No tenant_id
-- predicate -- the GORM path does not filter by tenant_id either (RLS-only,
-- same posture as SumByInvoice above).
SELECT * FROM financial.payment_allocations
WHERE invoice_id = $1
ORDER BY applied_at ASC;

-- name: ListPaymentAllocationsByPayment :many
-- Mirrors FindByPayment: the allocations a single payment produced, oldest
-- first. No tenant_id predicate, same posture as FindByInvoice.
SELECT * FROM financial.payment_allocations
WHERE payment_id = $1
ORDER BY applied_at ASC;

-- name: ListPaymentAllocationsByReceiptRef :many
-- Mirrors FindByReceiptRef: tenant-scoped receipt-reference probe (proposal
-- 18). Unlike the two queries above, the GORM path DOES filter by tenant_id
-- here, so this one carries the explicit predicate too, matching exactly.
SELECT * FROM financial.payment_allocations
WHERE tenant_id = sqlc.arg(tenant_id) AND receipt_ref = sqlc.arg(receipt_ref)::text
ORDER BY applied_at ASC;

-- name: SumPaymentAllocationsByInvoice :one
-- Mirrors PaymentAllocationRepository.SumByInvoice. COALESCE both aggregates
-- so a no-match result reads as (0, "") — the zero-value sharedDomain.Money{}
-- the GORM in-app-loop returns for zero allocations — computed in SQL rather
-- than Go. See ledger_entry.sql's SumLedgerEntriesBySource comment for why
-- the currency COALESCE is required (sqlc does not infer MAX(...)::text as
-- nullable here, even though Postgres returns NULL for it over zero rows).
SELECT
  COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total,
  COALESCE(MAX(amount->>'currency'), '')::text AS currency
FROM financial.payment_allocations
WHERE invoice_id = $1;

-- Bundle 5a-4 (additive): pgx write primitive for PaymentAllocationRepository,
-- alongside the existing GORM writers (Create/CreateBatch) in
-- payment_allocation_repository.go. Nothing is flipped by this query — see
-- payment_allocation_pgx_writer.go. CreateBatchOnTx loops this single-row
-- INSERT on the caller's tx (mirroring CreateBatch's GORM
-- `Create(&allocations)`, which is itself a batch INSERT of the same columns).

-- name: CreatePaymentAllocation :exec
-- Mirrors PaymentAllocationRepository.Create (GORM db.Create(allocation)).
INSERT INTO financial.payment_allocations (
    id, tenant_id, payment_id, invoice_id, amount, applied_at, method, receipt_ref,
    created_at, updated_at, created_by, updated_by
) VALUES (
    sqlc.arg(id), sqlc.arg(tenant_id), sqlc.arg(payment_id), sqlc.arg(invoice_id), sqlc.arg(amount), sqlc.arg(applied_at),
    sqlc.arg(method), sqlc.arg(receipt_ref), sqlc.arg(created_at), sqlc.arg(updated_at), sqlc.arg(created_by), sqlc.arg(updated_by)
);
