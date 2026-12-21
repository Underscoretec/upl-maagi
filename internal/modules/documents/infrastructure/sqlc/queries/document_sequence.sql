-- Documents module — documents.document_sequences.
-- Backs DocumentRepository.GetNextSequence: one upsert that seeds or
-- increments the counter.

-- name: NextDocumentSequence :one
-- Takes the next number of the counter for (tenant, type, year, entity_code,
-- period) in one statement: seeds it at 1 on first use, otherwise increments
-- it. Concurrent first uses no longer race (SELECT ... FOR UPDATE has no row to
-- lock then, and every insert but one failed on the unique index).
INSERT INTO documents.document_sequences (
    id, tenant_id, document_type, year, entity_code, period,
    last_sequence, created_at, updated_at
) VALUES (
    sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('document_type'), sqlc.arg('year'),
    sqlc.arg('entity_code'), sqlc.arg('period'), 1, sqlc.arg('now'), sqlc.arg('now')
)
ON CONFLICT (tenant_id, document_type, year, entity_code, period)
DO UPDATE SET last_sequence = documents.document_sequences.last_sequence + 1,
              updated_at = EXCLUDED.updated_at
RETURNING last_sequence;
