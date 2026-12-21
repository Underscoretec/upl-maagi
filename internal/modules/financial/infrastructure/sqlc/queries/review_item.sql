-- Review items: paid lines held in the review bucket until decided. Runs
-- under database.InTenantTx (RLS scopes the tenant); tenant_id predicates are
-- a redundant second layer.

-- name: CreateReviewItem :exec
INSERT INTO financial.review_items (
    id, tenant_id, reason, status, source_type, source_ref, owner_id, property_id,
    amount, occurred_on, description, reason_detail, proposed, decision,
    decided_by, decided_at, hold_transaction_id, release_transaction_id,
    created_at, created_by, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8,
    $9, $10, $11, $12, $13, $14,
    $15, $16, $17, $18,
    $19, $20, $21
);

-- name: UpdateReviewItem :execrows
UPDATE financial.review_items SET
    status = $3, owner_id = $4, property_id = $5, proposed = $6, decision = $7,
    decided_by = $8, decided_at = $9, hold_transaction_id = $10,
    release_transaction_id = $11, updated_at = $12
WHERE id = $1 AND tenant_id = $2;

-- name: GetReviewItem :one
SELECT * FROM financial.review_items WHERE id = $1 AND tenant_id = $2;

-- name: ListReviewItems :many
-- status 'open' selects every line not decided yet (pending and asked).
SELECT * FROM financial.review_items
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')
       OR (sqlc.narg('status') = 'open' AND status <> 'decided'))
  AND (sqlc.narg('reason')::text IS NULL OR reason = sqlc.narg('reason'))
  AND (sqlc.narg('owner_id')::uuid IS NULL OR owner_id = sqlc.narg('owner_id'))
ORDER BY occurred_on ASC, created_at ASC
LIMIT sqlc.arg('row_limit') OFFSET sqlc.arg('row_offset');

-- name: CountReviewItems :one
SELECT count(*) FROM financial.review_items
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')
       OR (sqlc.narg('status') = 'open' AND status <> 'decided'))
  AND (sqlc.narg('reason')::text IS NULL OR reason = sqlc.narg('reason'))
  AND (sqlc.narg('owner_id')::uuid IS NULL OR owner_id = sqlc.narg('owner_id'));

-- name: SummarizeOpenReviewItems :many
SELECT reason,
       count(*)::bigint AS item_count,
       COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total
FROM financial.review_items
WHERE tenant_id = $1 AND status <> 'decided'
GROUP BY reason
ORDER BY reason;

-- name: OpenReviewTotalForOwner :one
SELECT count(*)::bigint AS item_count,
       COALESCE(SUM((amount->>'amount')::bigint), 0)::bigint AS total
FROM financial.review_items
WHERE tenant_id = $1 AND owner_id = $2 AND status <> 'decided';
