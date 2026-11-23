-- Documents module — documents.document_sequences.
-- Backs DocumentRepository.GetNextSequence: a SELECT ... FOR UPDATE followed by
-- an INSERT (first use) or an increment UPDATE, all inside one InTenantTx — the
-- exact shape of the GORM Transaction + clause.Locking{Strength:"UPDATE"} path.

-- name: GetDocumentSequenceForUpdate :one
-- Row-locks the counter for (tenant, type, year, entity_code, period).
SELECT * FROM documents.document_sequences
WHERE tenant_id = $1
  AND document_type = $2
  AND year = $3
  AND entity_code = $4
  AND period = $5
FOR UPDATE;

-- name: InsertDocumentSequence :exec
-- First use for the scope: seed last_sequence = 1 (prefix/padding_length/
-- last_sequence_old fall to their column defaults, matching the GORM insert
-- which only set these columns).
INSERT INTO documents.document_sequences (
    id, tenant_id, document_type, year, entity_code, period,
    last_sequence, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9
);

-- name: UpdateDocumentSequenceValue :exec
-- Increment path: persist the bumped last_sequence + updated_at by id.
UPDATE documents.document_sequences
SET last_sequence = $2, updated_at = $3
WHERE id = $1;
