-- tax_authorizations.sql — the owner's tax authorization (property tax redesign P0.5b2).

-- name: InsertTaxAuthorization :exec
INSERT INTO tax.tax_authorizations (id, tenant_id, taxpayer_profile_id, owner_id, kinds, source, status, engagement_id, contract_signed_on,
    valid_from, valid_to, file_id, approved_at, approved_by, approved_from, created_by, created_at, updated_at)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('taxpayer_profile_id'), sqlc.arg('owner_id'), sqlc.arg('kinds'), sqlc.arg('source'),
    sqlc.arg('status'), sqlc.narg('engagement_id'), sqlc.narg('contract_signed_on'), sqlc.arg('valid_from'), sqlc.narg('valid_to'),
    sqlc.narg('file_id'), sqlc.narg('approved_at'), sqlc.narg('approved_by'), sqlc.arg('approved_from'), sqlc.arg('created_by'),
    sqlc.arg('created_at'), sqlc.arg('created_at'));

-- name: GetTaxAuthorization :one
SELECT * FROM tax.tax_authorizations WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: GetLiveTaxAuthorization :one
SELECT * FROM tax.tax_authorizations
WHERE tenant_id = sqlc.arg('tenant_id') AND taxpayer_profile_id = sqlc.arg('profile_id') AND status IN ('proposed', 'approved')
LIMIT 1;

-- name: ListTaxAuthorizations :many
SELECT * FROM tax.tax_authorizations
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('profile_id')::uuid IS NULL OR taxpayer_profile_id = sqlc.narg('profile_id')::uuid)
  AND (sqlc.narg('owner_id')::uuid IS NULL OR owner_id = sqlc.narg('owner_id')::uuid)
ORDER BY created_at DESC;

-- name: UpdateTaxAuthorizationStatus :execrows
UPDATE tax.tax_authorizations SET status = sqlc.arg('status'), approved_at = sqlc.narg('approved_at'), approved_by = sqlc.narg('approved_by'),
    approved_from = sqlc.arg('approved_from'), revoked_at = sqlc.narg('revoked_at'), revoked_by = sqlc.narg('revoked_by'), updated_at = sqlc.arg('updated_at')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: SetTaxDocumentOwnerAnswer :execrows
-- The owner's answer to a document asked of them: received (with the file) or not held (with the owner's note).
UPDATE tax.tax_document_items SET status = sqlc.arg('status'), file_id = sqlc.narg('file_id'), owner_note = sqlc.arg('owner_note'),
    received_at = sqlc.arg('received_at'), updated_at = sqlc.arg('received_at')
WHERE tenant_id = sqlc.arg('tenant_id') AND taxpayer_profile_id = sqlc.arg('profile_id') AND document_key = sqlc.arg('document_key')
  AND owner_id = sqlc.arg('owner_id') AND requested_from = 'owner' AND status IN ('requested', 'received', 'not_held');

-- name: ListOwnerDocumentItems :many
-- Documents asked of owners, not answered (requested) or answered (received with a file, not held), across taxpayers.
SELECT i.*, (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                      trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation
FROM tax.tax_document_items i
LEFT JOIN owner.owners o ON o.id = i.owner_id AND o.tenant_id = i.tenant_id
WHERE i.tenant_id = sqlc.arg('tenant_id') AND i.requested_from = 'owner' AND i.status IN ('requested', 'received', 'not_held')
ORDER BY i.taxpayer_profile_id, i.created_at;

-- name: ListOwnerRequestsToRemind :many
-- Requests to owners sent before the cutoff, not reminded yet, with documents still not answered.
SELECT r.id, r.taxpayer_profile_id, r.owner_id, r.sent_at
FROM tax.tax_document_requests r
WHERE r.tenant_id = sqlc.arg('tenant_id') AND r.requested_from = 'owner' AND r.status = 'open' AND r.reminded_at IS NULL
  AND r.sent_at < sqlc.arg('cutoff')
  AND EXISTS (SELECT 1 FROM tax.tax_document_items i WHERE i.tenant_id = r.tenant_id AND i.request_id = r.id AND i.status = 'requested')
ORDER BY r.sent_at;

-- name: ListRequestItems :many
SELECT * FROM tax.tax_document_items WHERE tenant_id = sqlc.arg('tenant_id') AND request_id = sqlc.arg('request_id') ORDER BY fiscal_year DESC, document_key;

-- name: SetTaxDocumentRequestReminded :exec
UPDATE tax.tax_document_requests SET reminded_at = sqlc.arg('reminded_at') WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: ListOwnerTaxpayerProfiles :many
-- The taxpayer profiles of an owner (the owner portal).
SELECT id FROM tax.property_tax_accounts WHERE tenant_id = sqlc.arg('tenant_id') AND owner_id = sqlc.arg('owner_id') ORDER BY created_at;

-- name: GetTaxDocumentRequest :one
SELECT id, taxpayer_profile_id, owner_id, requested_from, note, sent_at, created_at
FROM tax.tax_document_requests WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: GetHeldDocumentFile :one
-- The file of a document the taxpayer's records hold: a statement or certificate of the taxpayer, a verified receipt,
-- a notice whose file reference is a stored file. Empty when there is none.
SELECT COALESCE((CASE sqlc.arg('kind')::text
    WHEN 'statement' THEN (SELECT s.file_id::text FROM tax.dgi_account_statements s
                           WHERE s.tenant_id = sqlc.arg('tenant_id') AND s.id = sqlc.arg('id') AND s.taxpayer_profile_id = sqlc.arg('profile_id'))
    WHEN 'certificate' THEN (SELECT c.file_id::text FROM tax.tax_certificates c
                             WHERE c.tenant_id = sqlc.arg('tenant_id') AND c.id = sqlc.arg('id') AND c.taxpayer_profile_id = sqlc.arg('profile_id'))
    WHEN 'receipt' THEN (SELECT r.file_id::text FROM tax.tax_receipts r
                         WHERE r.tenant_id = sqlc.arg('tenant_id') AND r.id = sqlc.arg('id') AND r.status = 'verified')
    WHEN 'notice' THEN (SELECT n.document_url FROM tax.tax_notices n
                        WHERE n.tenant_id = sqlc.arg('tenant_id') AND n.id = sqlc.arg('id')
                          AND n.document_url ~ '^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$')
END), '')::text AS file_id;
