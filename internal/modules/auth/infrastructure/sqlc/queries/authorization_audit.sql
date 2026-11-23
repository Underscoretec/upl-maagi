-- audit.authorization_decisions — authorization decision audit log.
-- created_at is "timestamp without time zone" (pgtype.Timestamp).

-- name: InsertAuthorizationDecision :exec
INSERT INTO audit.authorization_decisions (
    id, user_id, tenant_id, resource, action, resource_id, decision, reason,
    request_path, request_method, duration_ms, created_at
) VALUES (
    gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW()
);

-- name: ListAuthorizationDecisionsByUser :many
SELECT * FROM audit.authorization_decisions
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: ListAuthorizationDecisionsByTenant :many
SELECT * FROM audit.authorization_decisions
WHERE tenant_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: ListDeniedAuthorizationDecisionsByTenant :many
SELECT * FROM audit.authorization_decisions
WHERE tenant_id = $1 AND decision = 'deny'
ORDER BY created_at DESC
LIMIT $2;

-- name: DeleteAuthorizationDecisionsOlderThan :execrows
DELETE FROM audit.authorization_decisions
WHERE created_at < NOW() - make_interval(days => $1::int);
