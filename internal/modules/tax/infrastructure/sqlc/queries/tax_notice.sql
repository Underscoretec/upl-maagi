-- Tax notice sqlc queries (GORM-exit). tax.tax_notices is FORCE RLS; every query runs
-- tenant-scoped inside database.InTenantTx (the id/number reads rely on RLS, matching the GORM
-- path). Amount is a nullable jsonb Money → the repo (un)marshals it inline. The business
-- finders filter tenant_id directly (the GORM path JOINed tax_accounts) and use the real
-- issue_date / response_date columns (the GORM path ordered by non-existent issued_date /
-- response_deadline).

-- name: CreateTaxNotice :exec
INSERT INTO tax.tax_notices (
    id, tenant_id, tax_account_id, notice_number, notice_type, status, issue_date, due_date,
    title, description, amount, document_url, response_required, response_date, issued_by,
    processed_by, notes, created_at, updated_at, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21
);

-- name: UpdateTaxNotice :execrows
UPDATE tax.tax_notices SET
    tax_account_id = $2, notice_number = $3, notice_type = $4, status = $5, issue_date = $6,
    due_date = $7, title = $8, description = $9, amount = $10, document_url = $11,
    response_required = $12, response_date = $13, issued_by = $14, processed_by = $15,
    notes = $16, updated_by = $17, updated_at = NOW()
WHERE id = $1;

-- name: GetTaxNoticeByID :one
SELECT * FROM tax.tax_notices WHERE id = $1;

-- name: DeleteTaxNotice :execrows
DELETE FROM tax.tax_notices WHERE id = $1;

-- name: GetTaxNoticeByNoticeNumber :one
SELECT * FROM tax.tax_notices WHERE notice_number = $1;

-- name: FindTaxNoticesByTaxAccountID :many
SELECT * FROM tax.tax_notices WHERE tax_account_id = $1 ORDER BY issue_date DESC;

-- name: FindTaxNoticesByStatus :many
SELECT * FROM tax.tax_notices
WHERE tenant_id = $1 AND status = $2 ORDER BY issue_date DESC;

-- name: FindTaxNoticesByType :many
SELECT * FROM tax.tax_notices
WHERE tenant_id = $1 AND notice_type = $2 ORDER BY issue_date DESC;

-- name: FindPendingResponseTaxNotices :many
SELECT * FROM tax.tax_notices
WHERE tenant_id = $1 AND status = 'pending' AND response_required = true
ORDER BY due_date ASC;
