-- withholding_proof.sql — sqlc queries for tax.withholding_proofs and tax.withholding_proof_documents
-- (property tax redesign §6.2 part 5, P1.1 WH-c). Both tables are FORCE RLS on tenant_id.

-- name: UpsertWithholdingProof :one
-- Creates the proof request of a lease, owner and due date, or refreshes the amount and periods it
-- covers; status and verification stay as they are.
INSERT INTO tax.withholding_proofs (
    id, tenant_id, lease_id, owner_id, renter_id, property_id, due_date,
    period_from, period_to, amount, currency, invoice_count, status, created_at, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, 'expected', now(), now())
ON CONFLICT (tenant_id, lease_id, owner_id, due_date) DO UPDATE SET
    renter_id = EXCLUDED.renter_id,
    property_id = EXCLUDED.property_id,
    period_from = EXCLUDED.period_from,
    period_to = EXCLUDED.period_to,
    amount = EXCLUDED.amount,
    currency = EXCLUDED.currency,
    invoice_count = EXCLUDED.invoice_count,
    updated_at = CASE
        WHEN tax.withholding_proofs.amount <> EXCLUDED.amount
          OR tax.withholding_proofs.invoice_count <> EXCLUDED.invoice_count THEN now()
        ELSE tax.withholding_proofs.updated_at END
RETURNING *;

-- name: GetWithholdingProof :one
SELECT * FROM tax.withholding_proofs WHERE id = $1 AND tenant_id = $2;

-- name: ListWithholdingProofs :many
SELECT * FROM tax.withholding_proofs
WHERE tenant_id = $1
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('lease_id')::uuid IS NULL OR lease_id = sqlc.narg('lease_id')::uuid)
  AND (sqlc.narg('owner_id')::uuid IS NULL OR owner_id = sqlc.narg('owner_id')::uuid)
  AND (sqlc.narg('due_before')::date IS NULL OR due_date <= sqlc.narg('due_before')::date)
ORDER BY due_date, id
LIMIT $2 OFFSET $3;

-- name: CountWithholdingProofs :one
SELECT COUNT(*) FROM tax.withholding_proofs
WHERE tenant_id = $1
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('lease_id')::uuid IS NULL OR lease_id = sqlc.narg('lease_id')::uuid)
  AND (sqlc.narg('owner_id')::uuid IS NULL OR owner_id = sqlc.narg('owner_id')::uuid)
  AND (sqlc.narg('due_before')::date IS NULL OR due_date <= sqlc.narg('due_before')::date);

-- name: UpdateWithholdingProofStatus :exec
UPDATE tax.withholding_proofs
SET status = $3, verified_at = $4, verified_by = $5, requested_at = $6, updated_at = now()
WHERE id = $1 AND tenant_id = $2;

-- name: CreateWithholdingProofDocument :exec
INSERT INTO tax.withholding_proof_documents (
    id, tenant_id, proof_id, proof_code, file_id, reference, amount, document_date, uploaded_by, created_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: ListWithholdingProofDocuments :many
SELECT * FROM tax.withholding_proof_documents
WHERE tenant_id = $1 AND proof_id = ANY(sqlc.arg('proof_ids')::uuid[])
ORDER BY created_at, id;

-- name: DeleteWithholdingProofDocument :execrows
DELETE FROM tax.withholding_proof_documents WHERE id = $1 AND proof_id = $2 AND tenant_id = $3;

-- name: DeleteStaleWithholdingProofs :execrows
-- Removes the tenant's proof requests no withheld invoice backs any more (for example the invoices were
-- cancelled), as long as nothing was given or done on them: still expected, no document.
DELETE FROM tax.withholding_proofs w
WHERE w.tenant_id = $1
  AND w.status = 'expected'
  AND NOT (w.id = ANY(sqlc.arg('kept_ids')::uuid[]))
  AND NOT EXISTS (SELECT 1 FROM tax.withholding_proof_documents d WHERE d.proof_id = w.id AND d.tenant_id = w.tenant_id);

-- name: RecordWithholdingProofRequest :exec
INSERT INTO tax.withholding_proof_requests (id, tenant_id, proof_id, channel, sent_to, text, status, error, manual, sent_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, now());

-- name: ListWithholdingProofRequests :many
SELECT * FROM tax.withholding_proof_requests
WHERE tenant_id = $1 AND proof_id = $2
ORDER BY created_at, id;
