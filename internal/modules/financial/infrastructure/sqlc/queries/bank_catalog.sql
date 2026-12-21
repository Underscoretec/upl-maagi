-- Track C — Phase 1 reads: bank_catalog. This is a GLOBAL reference table with
-- no tenant_id column and no Row-Level Security policy, so these queries carry no
-- tenant predicate and the reader binds them to database.RunInSystemTx (SET LOCAL
-- ROLE only, no tenant GUC) — mirroring the GORM path, which bypasses the
-- RLS-scoped per-request transaction. SELECT * so both queries share the
-- generated FinancialBankCatalog model (one mapper).

-- name: ListBankCatalogByCountry :many
-- Mirrors BankCatalogRepository.ListByCountry: active banks for the given
-- ISO 3166-1 alpha-2 country code, ordered alphabetically by short_name.
SELECT * FROM financial.bank_catalog
WHERE country = $1 AND active = true
ORDER BY short_name;

-- name: SearchBankCatalog :many
-- Mirrors BankCatalogRepository.Search: active banks whose short_name or
-- full_name contain the query string (case-insensitive). When $2 (country) is
-- empty the result spans all countries; otherwise it is filtered to that country.
SELECT * FROM financial.bank_catalog
WHERE active = true
  AND (app.search_key(short_name) LIKE '%' || app.search_pattern(sqlc.arg(query)::text) || '%'
       OR app.search_key(full_name) LIKE '%' || app.search_pattern(sqlc.arg(query)::text) || '%')
  AND (sqlc.arg(country)::text = '' OR country = sqlc.arg(country)::text)
ORDER BY short_name;

-- C-write (Phase B pilot): bank_catalog. BankCatalogRepository is now
-- GORM-free. This table has no RLS (global catalog) — the write runs through
-- database.RunInSystemTx (SET LOCAL ROLE only), mirroring the reads above and
-- the GORM path's deliberate bypass of the RLS-scoped per-request tx.
--
-- CreateBank (the only caller, presentation/handlers/bank_catalog_handler.go)
-- builds the entry with ID and CreatedAt left at their Go zero values,
-- relying on the table's DEFAULT gen_random_uuid() / DEFAULT now() — GORM
-- detects the zero-valued primary key / autoCreateTime field and omits them
-- from the INSERT column list so the DB default applies, then reads the
-- generated values back onto the struct via RETURNING. COALESCE(narg, default)
-- reproduces that "omit when zero" behavior for a caller that DOES pre-set
-- ID/CreatedAt (there is none today, but the interface allows it), and
-- RETURNING * lets the writer reuse bankCatalogRowToDomain to populate the
-- caller's struct exactly like GORM would.

-- name: CreateBankCatalogEntry :one
INSERT INTO financial.bank_catalog (
    id, country, short_name, full_name, swift_code, active, created_at
) VALUES (
    COALESCE(sqlc.narg('id')::uuid, gen_random_uuid()),
    sqlc.arg('country'), sqlc.arg('short_name'), sqlc.arg('full_name'),
    sqlc.narg('swift_code'), sqlc.arg('active'),
    COALESCE(sqlc.narg('created_at')::timestamptz, now())
)
RETURNING *;
