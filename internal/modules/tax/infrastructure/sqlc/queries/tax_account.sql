-- Tax account sqlc queries (GORM-exit, consolidated repo). tax.tax_accounts is FORCE RLS;
-- every query runs tenant-scoped inside database.InTenantTx. Money is split columns
-- (current_assessment/yearly_tax → *_amount/*_currency); compliance_score is numeric. Reads
-- filter deleted_at IS NULL (soft delete; no hard delete is live). UpdateTaxAccount uses
-- optimistic locking (WHERE version = $3, version = version + 1).

-- name: CreateTaxAccount :exec
INSERT INTO tax.tax_accounts (
    id, tenant_id, property_id, owner_id, tax_identifier, status, country, tax_jurisdiction,
    local_tax_code, payment_schedule, currency, language, legal_system,
    current_assessment_amount, current_assessment_currency, yearly_tax_amount_amount,
    yearly_tax_amount_currency, current_tax_year, tax_period_start, tax_period_end,
    last_assessment_date, next_payment_due, is_compliant, compliance_score, last_audit_date,
    property_manager_id, created_at, updated_at, created_by, updated_by, version
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
    $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31
);

-- name: UpdateTaxAccount :execrows
UPDATE tax.tax_accounts SET
    property_id = $4, owner_id = $5, tax_identifier = $6, status = $7, country = $8,
    tax_jurisdiction = $9, local_tax_code = $10, payment_schedule = $11, currency = $12,
    language = $13, legal_system = $14, current_assessment_amount = $15,
    current_assessment_currency = $16, yearly_tax_amount_amount = $17,
    yearly_tax_amount_currency = $18, current_tax_year = $19, tax_period_start = $20,
    tax_period_end = $21, last_assessment_date = $22, next_payment_due = $23, is_compliant = $24,
    compliance_score = $25, last_audit_date = $26, property_manager_id = $27, updated_by = $28,
    version = version + 1, updated_at = NOW()
WHERE id = $1 AND tenant_id = $2 AND version = $3;

-- name: GetTaxAccountByID :one
SELECT * FROM tax.tax_accounts WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL;

-- name: GetTaxAccountByProperty :one
SELECT * FROM tax.tax_accounts WHERE property_id = $1 AND tenant_id = $2 AND deleted_at IS NULL;

-- name: FindTaxAccountByTaxIdentifier :one
SELECT * FROM tax.tax_accounts WHERE tax_identifier = $1 AND deleted_at IS NULL;

-- name: ListTaxAccountsByOwner :many
SELECT * FROM tax.tax_accounts
WHERE owner_id = $1 AND tenant_id = $2 AND deleted_at IS NULL
ORDER BY created_at DESC LIMIT $3 OFFSET $4;

-- name: CountTaxAccountsByOwner :one
SELECT COUNT(*)::bigint FROM tax.tax_accounts
WHERE owner_id = $1 AND tenant_id = $2 AND deleted_at IS NULL;

-- name: ListTaxAccountsByPropertyManager :many
SELECT * FROM tax.tax_accounts
WHERE property_manager_id = $1 AND tenant_id = $2 AND deleted_at IS NULL
ORDER BY created_at DESC LIMIT $3 OFFSET $4;

-- name: CountTaxAccountsByPropertyManager :one
SELECT COUNT(*)::bigint FROM tax.tax_accounts
WHERE property_manager_id = $1 AND tenant_id = $2 AND deleted_at IS NULL;

-- name: GetOwnerTaxSummary :one
SELECT
    COUNT(DISTINCT pa.id)::bigint AS assessment_count,
    COUNT(DISTINCT pa.property_id)::bigint AS property_count,
    COALESCE(SUM(pa.final_tax_amount_amount), 0)::bigint AS total_assessed,
    COALESCE(SUM(pa.total_paid_amount), 0)::bigint AS total_paid,
    COALESCE(SUM(pa.exemption_amount_amount), 0)::bigint AS total_exemptions,
    COALESCE(SUM(pa.balance_due_amount), 0)::bigint AS total_owed,
    COUNT(*) FILTER (WHERE pa.payment_status IN ('overdue', 'delinquent'))::bigint AS overdue_count,
    COALESCE(AVG(ta.compliance_score), 0)::float8 AS compliance_score
FROM tax.property_assessments pa
JOIN tax.tax_accounts ta ON pa.tax_account_id = ta.id
WHERE ta.owner_id = $1 AND ta.tenant_id = $2 AND pa.tax_year = $3 AND pa.deleted_at IS NULL
  AND (ta.property_manager_id = sqlc.narg('property_manager_id') OR sqlc.narg('property_manager_id') IS NULL);

-- name: GetPropertyManagerTaxDashboard :one
SELECT
    COUNT(DISTINCT ta.owner_id)::bigint AS total_owners,
    COUNT(DISTINCT ta.property_id)::bigint AS total_properties,
    COUNT(pa.id)::bigint AS total_assessments,
    COALESCE(SUM(pa.balance_due_amount), 0)::bigint AS total_outstanding,
    COALESCE(SUM(pa.balance_due_amount) FILTER (WHERE pa.payment_status IN ('overdue', 'delinquent')), 0)::bigint AS total_overdue,
    COUNT(*) FILTER (WHERE pa.payment_status IN ('overdue', 'delinquent'))::bigint AS overdue_assessments,
    COALESCE(AVG(ta.compliance_score), 0)::float8 AS average_compliance,
    COUNT(*) FILTER (WHERE pa.due_date BETWEEN $3 AND $4 AND pa.payment_status IN ('pending', 'partial'))::bigint AS upcoming_payments
FROM tax.tax_accounts ta
LEFT JOIN tax.property_assessments pa
    ON ta.id = pa.tax_account_id AND pa.tax_year = $5 AND pa.deleted_at IS NULL
WHERE ta.property_manager_id = $1 AND ta.tenant_id = $2 AND ta.deleted_at IS NULL;

-- name: GetTaxAccountByIDCrossTenant :one
-- Cross-tenant lookup for the background installment-due sweeper (no tenant in scope). Reads via a
-- SECURITY DEFINER function so the FORCE-RLS table is readable under the NOBYPASSRLS runtime role;
-- the repo calls this inside database.RunInSystemTx.
SELECT * FROM tax.get_tax_account_by_id($1);
