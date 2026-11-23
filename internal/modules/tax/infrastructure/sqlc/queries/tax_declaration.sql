-- Tax declaration sqlc queries (GORM-exit). tax.tax_declarations is FORCE RLS; every
-- query runs tenant-scoped inside database.InTenantTx (the id/number/reference reads rely
-- on RLS for tenant isolation, matching the GORM path). Money columns (declared_amount,
-- assessed_amount, previous_arrears, penalties) and validation_errors are jsonb → the repo
-- (un)marshals them to domain.Money / domain.JSONMap inline. The domain owns a subset of
-- this wide table's columns; the rest keep their DB defaults (the GORM model mapped the
-- same subset). The business finders filter tax_declarations.tenant_id directly (the GORM
-- path JOINed tax_accounts purely to reach a tenant_id the table already carries).

-- name: CreateTaxDeclaration :exec
INSERT INTO tax.tax_declarations (
    id, tenant_id, tax_account_id, property_id, property_code, tax_center, accounting_post,
    declaration_number, filing_reference, tax_year, period_start, period_end,
    declaration_type, filing_date, filing_deadline, submission_date, status,
    declared_amount, assessed_amount, previous_arrears, penalties, amendment_of,
    document_url, validation_errors, submitted_by, reviewed_by, reviewed_at, notes,
    created_at, updated_at, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18,
    $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32
);

-- name: UpdateTaxDeclaration :execrows
UPDATE tax.tax_declarations SET
    tax_account_id = $2, property_id = $3, property_code = $4, tax_center = $5,
    accounting_post = $6, declaration_number = $7, filing_reference = $8, tax_year = $9,
    period_start = $10, period_end = $11, declaration_type = $12, filing_date = $13,
    filing_deadline = $14, submission_date = $15, status = $16, declared_amount = $17,
    assessed_amount = $18, previous_arrears = $19, penalties = $20, amendment_of = $21,
    document_url = $22, validation_errors = $23, submitted_by = $24, reviewed_by = $25,
    reviewed_at = $26, notes = $27, updated_by = $28, updated_at = NOW()
WHERE id = $1;

-- name: GetTaxDeclarationByID :one
SELECT * FROM tax.tax_declarations WHERE id = $1;

-- name: DeleteTaxDeclaration :execrows
DELETE FROM tax.tax_declarations WHERE id = $1;

-- name: GetTaxDeclarationByNumber :one
SELECT * FROM tax.tax_declarations WHERE declaration_number = $1;

-- name: GetTaxDeclarationByFilingReference :one
SELECT * FROM tax.tax_declarations WHERE filing_reference = $1;

-- name: FindTaxDeclarationsByTaxAccountID :many
SELECT * FROM tax.tax_declarations
WHERE tax_account_id = $1 ORDER BY tax_year DESC, filing_date DESC;

-- name: FindTaxDeclarationsByTaxYear :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1 AND tax_year = $2 ORDER BY filing_date DESC;

-- name: FindTaxDeclarationsByTenantAndYear :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1 AND tax_year = $2 ORDER BY created_at DESC;

-- name: FindTaxDeclarationsByStatus :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1 AND status = $2 ORDER BY filing_date DESC;

-- name: FindTaxDeclarationsByType :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1 AND declaration_type = $2 ORDER BY filing_date DESC;

-- name: FindOverdueTaxDeclarations :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1
  AND status IN ('draft', 'pending')
  AND filing_deadline < NOW()
ORDER BY filing_deadline ASC;

-- name: FindTaxDeclarationAmendments :many
SELECT * FROM tax.tax_declarations
WHERE amendment_of = $1 ORDER BY filing_date DESC;

-- name: FindPendingValidationTaxDeclarations :many
SELECT * FROM tax.tax_declarations
WHERE tenant_id = $1 AND status = 'submitted' AND is_validated = false
ORDER BY filing_date ASC;

-- name: GetTaxDeclarationStats :one
SELECT
    COUNT(*)::bigint AS total_declarations,
    COUNT(*) FILTER (WHERE status = 'pending')::bigint AS pending_declarations,
    COUNT(*) FILTER (WHERE status = 'accepted')::bigint AS accepted_declarations,
    COUNT(*) FILTER (WHERE status = 'rejected')::bigint AS rejected_declarations,
    COUNT(*) FILTER (
        WHERE status IN ('draft', 'pending') AND filing_deadline < NOW()
    )::bigint AS overdue_declarations,
    COUNT(*) FILTER (
        WHERE status IN ('submitted', 'accepted') AND filing_date <= filing_deadline
    )::bigint AS on_time_filings
FROM tax.tax_declarations
WHERE tenant_id = $1 AND tax_year = $2;
