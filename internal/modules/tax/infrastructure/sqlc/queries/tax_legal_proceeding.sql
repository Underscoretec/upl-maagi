-- Tax legal proceeding sqlc queries (GORM-exit). tax.tax_legal_proceedings is FORCE RLS; every
-- query runs tenant-scoped inside database.InTenantTx. Money is split columns (disputed/penalty/
-- interest/settlement *_amount + *_currency); payment_plan/metadata are jsonb maps and
-- case_documents is a jsonb array → the repo (un)marshals them inline. Hard delete (no soft-delete
-- column). The domain was reshaped to this (authoritative) table schema; the business finders filter
-- tenant_id directly.

-- name: CreateTaxLegalProceeding :exec
INSERT INTO tax.tax_legal_proceedings (
    id, tenant_id, tax_account_id, case_number, case_type, initiated_by, tax_authority,
    legal_representative, disputed_amount_amount, disputed_amount_currency, penalty_amount_amount,
    penalty_amount_currency, interest_amount_amount, interest_amount_currency, status, filing_date,
    hearing_date, decision_date, appeal_deadline, outcome, settlement_amount_amount,
    settlement_amount_currency, payment_plan, case_documents, notes, metadata, created_at,
    updated_at, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
    $21, $22, $23, $24, $25, $26, $27, $28, $29, $30
);

-- name: UpdateTaxLegalProceeding :execrows
UPDATE tax.tax_legal_proceedings SET
    tax_account_id = $2, case_type = $3, initiated_by = $4, tax_authority = $5,
    legal_representative = $6, disputed_amount_amount = $7, disputed_amount_currency = $8,
    penalty_amount_amount = $9, penalty_amount_currency = $10, interest_amount_amount = $11,
    interest_amount_currency = $12, status = $13, filing_date = $14, hearing_date = $15,
    decision_date = $16, appeal_deadline = $17, outcome = $18, settlement_amount_amount = $19,
    settlement_amount_currency = $20, payment_plan = $21, case_documents = $22, notes = $23,
    metadata = $24, updated_by = $25, updated_at = NOW()
WHERE id = $1;

-- name: GetTaxLegalProceedingByID :one
SELECT * FROM tax.tax_legal_proceedings WHERE id = $1;

-- name: DeleteTaxLegalProceeding :execrows
DELETE FROM tax.tax_legal_proceedings WHERE id = $1;

-- name: GetTaxLegalProceedingByCaseNumber :one
SELECT * FROM tax.tax_legal_proceedings WHERE case_number = $1;

-- name: FindTaxLegalProceedingsByTaxAccountID :many
SELECT * FROM tax.tax_legal_proceedings WHERE tax_account_id = $1 ORDER BY filing_date DESC;

-- name: FindTaxLegalProceedingsByStatus :many
SELECT * FROM tax.tax_legal_proceedings
WHERE tenant_id = $1 AND status = $2 ORDER BY filing_date DESC;

-- name: FindTaxLegalProceedingsByCaseType :many
SELECT * FROM tax.tax_legal_proceedings
WHERE tenant_id = $1 AND case_type = $2 ORDER BY filing_date DESC;

-- name: FindActiveTaxLegalProceedings :many
SELECT * FROM tax.tax_legal_proceedings
WHERE tenant_id = $1 AND status IN ('open', 'in_progress', 'appealed')
ORDER BY filing_date DESC;

-- name: GetTaxLegalProceedingStats :one
SELECT
    COUNT(*) FILTER (WHERE status IN ('open', 'in_progress', 'appealed'))::bigint AS active_proceedings,
    COUNT(*) FILTER (WHERE status IN ('settled', 'closed'))::bigint AS resolved_proceedings,
    COUNT(*)::bigint AS total_proceedings,
    COALESCE(SUM(disputed_amount_amount) FILTER (WHERE status IN ('open', 'in_progress', 'appealed')), 0)::bigint AS total_outstanding,
    MAX(disputed_amount_currency) AS currency,
    COALESCE(AVG(EXTRACT(EPOCH FROM (decision_date - filing_date)) / 86400.0) FILTER (WHERE decision_date IS NOT NULL), 0)::float8 AS avg_duration_days
FROM tax.tax_legal_proceedings
WHERE tenant_id = $1;
