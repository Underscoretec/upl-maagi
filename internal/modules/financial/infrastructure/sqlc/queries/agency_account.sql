-- Track C — Phase 1 reads: agency_accounts. RLS on the RunInTenantTx connection
-- scopes every row to the caller's tenant, so these queries carry no tenant_id
-- predicate (mirroring the renter-statement read queries). SELECT * so both
-- queries share the generated FinancialAgencyAccount model (one mapper).

-- name: GetAgencyAccountByID :one
-- Mirrors AgencyAccountRepository.GetByID (id lookup; RLS scopes tenant).
SELECT * FROM financial.agency_accounts
WHERE id = $1;

-- name: GetAgencyAccountByKind :one
-- Mirrors AgencyAccountRepository.FindByTenantAndKind (and GetByTenantID, which
-- passes kind='commission_revenue'). RLS scopes tenant; kind selects the row.
SELECT * FROM financial.agency_accounts
WHERE kind = $1;

-- GetAgencyAccountByIDForUpdate adds a FOR UPDATE row lock over
-- GetAgencyAccountByID: the deadlock-guard read the LedgerProjector's
-- fetchAccountBalance documents needing (see ledger_projector.go:481) for the
-- pgx write path. Scoped by id AND tenant_id to match the GORM path's Where
-- clause exactly (RLS also scopes tenant on the RunInTenantTx connection).

-- name: GetAgencyAccountByIDForUpdate :one
SELECT * FROM financial.agency_accounts
WHERE id = $1 AND tenant_id = $2
FOR UPDATE;

-- Bundle 5a-2 (ADDITIVE — no caller flipped yet): agency_accounts writes.
-- CreateAgencyAccount / UpdateAgencyAccount mirror AgencyAccountRepository.Create
-- (plain db.Create(account)) and .Update (db.Save(account), with UpdatedAt
-- stamped by the writer at call time — AgencyAccount's domain methods
-- (UpdateBalance, UpdateStatus) never set UpdatedAt themselves; GORM's
-- autoUpdateTime tag was the sole stamping mechanism on the GORM path).
-- Update excludes id/tenant_id/created_at/created_by from SET — id/tenant_id
-- are the WHERE, and created_at/created_by are treated as immutable, matching
-- the existing invoice/vendor pgx writers.
--
-- CreateAgencyAccount backs GetOrCreateOnTx's create branch: on a
-- uq_agency_account_tenant_kind unique-violation (a concurrent request created
-- the row first), the caller re-reads via GetAgencyAccountByKind inside a
-- savepoint, mirroring AgencyAccountRepository.GetOrCreate's create-then-reread
-- race guard.

-- name: CreateAgencyAccount :exec
INSERT INTO financial.agency_accounts (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    name, status, kind, balance, currency, fiscal_year_start,
    opened_at, closed_at, notes, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12,
    $13, $14, $15, $16
);

-- name: UpdateAgencyAccount :execrows
UPDATE financial.agency_accounts
SET
    updated_at = $3, updated_by = $4,
    name = $5, status = $6, kind = $7, balance = $8, currency = $9, fiscal_year_start = $10,
    opened_at = $11, closed_at = $12, notes = $13, metadata = $14
WHERE id = $1 AND tenant_id = $2;
