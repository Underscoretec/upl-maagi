-- Track C — Phase 1 reads: vendors. RLS on the RunInTenantTx connection scopes
-- every row to the caller's tenant, so these queries carry no tenant_id
-- predicate. SELECT * so both queries share the generated FinancialVendor model
-- (one mapper). List() stays on GORM (variable WHERE clauses + pagination).

-- name: GetVendorByID :one
-- Mirrors VendorRepository.GetByID (id lookup; RLS scopes tenant).
SELECT * FROM financial.vendors
WHERE id = $1;

-- name: ListVendorsByKind :many
-- Mirrors VendorRepository.GetByKind: all vendors of a kind, display_name ASC.
SELECT * FROM financial.vendors
WHERE vendor_kind = $1
ORDER BY display_name ASC;

-- Final deferred-reads phase: List's 3 optional predicates via sqlc.narg.
-- tenant_id stays an explicit fixed predicate (matches the GORM path's
-- `tenant_id = ?`); RLS on RunInTenantTx is a redundant second layer.

-- name: ListVendorsFiltered :many
-- Mirrors VendorRepository.List.
SELECT * FROM financial.vendors
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('kind')::text IS NULL OR vendor_kind = sqlc.narg('kind'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('search')::text IS NULL OR (
        app.search_key(display_name) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
        OR app.search_key(legal_name) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
        OR app.search_key(email) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
      ))
ORDER BY display_name ASC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountVendorsFiltered :one
-- Total for ListVendorsFiltered — identical predicates, no pagination.
SELECT COUNT(*) FROM financial.vendors
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('kind')::text IS NULL OR vendor_kind = sqlc.narg('kind'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('search')::text IS NULL OR (
        app.search_key(display_name) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
        OR app.search_key(legal_name) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
        OR app.search_key(email) LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%'
      ));

-- C-writes (Phase B pilot): vendors. VendorRepository is now GORM-free.
-- Vendor's domain methods (UpdateIdentity, and Suspend/Reactivate/Close via
-- transitionStatus) do NOT set UpdatedAt themselves (unlike Disbursement) —
-- GORM's autoUpdateTime tag was the sole stamping mechanism. The writer
-- stamps updated_at = now() at write time to reproduce that behavior exactly,
-- and mutates the passed-in aggregate's UpdatedAt field to match what was
-- persisted (mirroring GORM's in-place struct mutation). `version` is
-- gorm:"-" on AggregateRoot (never written by GORM; stays at its DB DEFAULT 1
-- forever) so it is omitted here too — not a regression, a faithful mirror.
-- `updated_by` is written as-is from the aggregate — no domain method ever
-- reassigns it away from CreatedBy, a pre-existing characteristic of the GORM
-- path, not something introduced by this migration.

-- name: CreateVendor :exec
-- Bank details are not a vendor column: they are the vendor's primary payout
-- account in financial.party_accounts (VendorRepository writes both).
-- Mirrors VendorRepository.Create (plain db.Create(vendor); no hooks besides
-- GORM's autoCreateTime/autoUpdateTime, both already satisfied by the values
-- NewVendor's NewAggregateRoot sets at construction time).
INSERT INTO financial.vendors (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    vendor_kind, display_name, legal_name, business_type, tax_id,
    email, phone, address, payment_terms,
    status, notes, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11,
    $12, $13, $14, $15,
    $16, $17, $18
);

-- name: UpdateVendor :execrows
-- Mirrors VendorRepository.Update's column set exactly (id/tenant_id/
-- created_at/created_by are immutable and excluded from SET). WHERE is
-- id+tenant_id — no optimistic-lock predicate, matching the GORM path exactly
-- (unlike Disbursement, Vendor's GORM Update never attempted an updated_at
-- WHERE clause at all).
UPDATE financial.vendors
SET
    updated_at = $3, updated_by = $4,
    vendor_kind = $5, display_name = $6, legal_name = $7, business_type = $8, tax_id = $9,
    email = $10, phone = $11, address = $12, payment_terms = $13,
    status = $14, notes = $15, metadata = $16
WHERE id = $1 AND tenant_id = $2;
