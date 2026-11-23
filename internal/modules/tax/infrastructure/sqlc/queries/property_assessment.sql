-- Property tax assessment sqlc queries (GORM-exit, consolidated repo). tax.property_assessments
-- is FORCE RLS; every query runs tenant-scoped inside database.InTenantTx. Money is split columns
-- (assessed_value/tax_amount/exemption/adjustment/final_tax/total_paid/balance_due); tax_rate /
-- land_area / building_area / owner_share_percentage are numeric (pgconv float64); exemptions /
-- adjustments / metadata are jsonb; receipt_/appeal_document_urls are text[]. Reads filter
-- deleted_at IS NULL (soft delete; no update/delete is live on this repo). The by-account-ids
-- query backs the GORM Preload("PropertyAssessments") assembly.

-- name: CreatePropertyTaxAssessment :exec
INSERT INTO tax.property_assessments (
    id, tenant_id, tax_account_id, property_id, assessment_number, tax_year, tax_period,
    assessed_value_amount, assessed_value_currency, tax_rate, tax_amount_amount, tax_amount_currency,
    tax_authority, tax_authority_reference, tax_jurisdiction, property_tax_id, assessment_date,
    issued_date, due_date, delinquent_date, exemptions, exemption_amount_amount,
    exemption_amount_currency, adjustments, adjustment_amount_amount, adjustment_amount_currency,
    final_tax_amount_amount, final_tax_amount_currency, property_type, property_use, land_area,
    building_area, payment_status, total_paid_amount, total_paid_currency, balance_due_amount,
    balance_due_currency, owner_id, owner_share_percentage, appeal_status, appeal_date,
    appeal_reference, appeal_outcome, assessment_document_url, receipt_document_urls,
    appeal_document_urls, notes, metadata, created_at, updated_at, created_by, updated_by, version
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
    $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32, $33, $34, $35, $36, $37, $38, $39,
    $40, $41, $42, $43, $44, $45, $46, $47, $48, $49, $50, $51, $52, $53
);

-- name: GetPropertyTaxAssessmentByID :one
SELECT * FROM tax.property_assessments WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL;

-- name: ListPropertyTaxAssessmentsByOwner :many
SELECT * FROM tax.property_assessments
WHERE owner_id = $1 AND tenant_id = $2 AND deleted_at IS NULL
ORDER BY due_date ASC, created_at DESC LIMIT $3 OFFSET $4;

-- name: CountPropertyTaxAssessmentsByOwner :one
SELECT COUNT(*)::bigint FROM tax.property_assessments
WHERE owner_id = $1 AND tenant_id = $2 AND deleted_at IS NULL;

-- name: ListPropertyTaxAssessmentsByPropertyManager :many
SELECT pa.* FROM tax.property_assessments pa
JOIN tax.tax_accounts ta ON pa.tax_account_id = ta.id
WHERE ta.property_manager_id = $1 AND ta.tenant_id = $2 AND pa.deleted_at IS NULL
ORDER BY pa.due_date ASC, pa.created_at DESC LIMIT $3 OFFSET $4;

-- name: CountPropertyTaxAssessmentsByPropertyManager :one
SELECT COUNT(*)::bigint FROM tax.property_assessments pa
JOIN tax.tax_accounts ta ON pa.tax_account_id = ta.id
WHERE ta.property_manager_id = $1 AND ta.tenant_id = $2 AND pa.deleted_at IS NULL;

-- name: FindPropertyAssessmentsByTaxAccountIDs :many
SELECT * FROM tax.property_assessments
WHERE tax_account_id = ANY($1::uuid[]) AND deleted_at IS NULL
ORDER BY tax_year DESC, created_at DESC;
