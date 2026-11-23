-- Documents module — documents.document_automation_settings.
-- FORCE RLS + tenant_isolation scope every row to the caller's tenant. The
-- repo's Upsert mirrors the GORM try-update-then-insert flow: run
-- UpdateAutomationSettings, and if it affects 0 rows, InsertAutomationSettings.

-- name: FindAutomationSettingsByTenantID :one
SELECT * FROM documents.document_automation_settings
WHERE tenant_id = $1;

-- name: InsertAutomationSettings :exec
INSERT INTO documents.document_automation_settings (
    id, tenant_id, auto_receipt_on_payment, auto_send_receipt_to_renter,
    auto_invoice_on_lease_activation, auto_overdue_notice,
    overdue_notice_delay_days, default_document_language,
    template_preferences, created_at, updated_at
) VALUES (
    $1, $2, $3, $4,
    $5, $6,
    $7, $8,
    $9, $10, $11
);

-- name: UpdateAutomationSettings :execrows
-- Full-column SET (excludes id/tenant_id/created_at). NOTE: this fixes a latent
-- GORM quirk — .Updates(&model) skipped false-valued booleans, so turning a
-- toggle OFF never persisted; the explicit SET here writes every toggle.
UPDATE documents.document_automation_settings
SET
    auto_receipt_on_payment = $2,
    auto_send_receipt_to_renter = $3,
    auto_invoice_on_lease_activation = $4,
    auto_overdue_notice = $5,
    overdue_notice_delay_days = $6,
    default_document_language = $7,
    template_preferences = $8,
    updated_at = $9
WHERE tenant_id = $1;
