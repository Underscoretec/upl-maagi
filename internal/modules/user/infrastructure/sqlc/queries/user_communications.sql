-- identity.user_communications — FORCE row-level security. Every query is
-- bound to a tx from database.InTenantTx (SET LOCAL ROLE + app.current_tenant_id).
-- jsonb columns (variables, attachments, metadata) round-trip as raw bytes;
-- text[] columns (cc_addresses, bcc_addresses, tags) map to []string natively.
-- Mirrors UserCommunicationRepository.

-- name: CreateUserCommunication :exec
INSERT INTO identity.user_communications (
    id, tenant_id, created_at, updated_at, created_by, updated_by, user_id,
    type, channel, direction, status,
    subject, content, template, variables,
    from_address, to_address, cc_addresses, bcc_addresses,
    property_id, lease_id, work_order_id, invoice_id,
    sent_at, delivered_at, read_at, clicked_at, bounced_at,
    failure_reason, retry_count, max_retries, next_retry_at,
    thread_id, parent_id, priority,
    attachments, tags, metadata,
    external_id, provider_id, provider_type
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11,
    $12, $13, $14, $15,
    $16, $17, $18, $19,
    $20, $21, $22, $23,
    $24, $25, $26, $27, $28,
    $29, $30, $31, $32,
    $33, $34, $35,
    $36, $37, $38,
    $39, $40, $41
);

-- name: GetCommunicationByID :many
SELECT * FROM identity.user_communications
WHERE id = $1 AND tenant_id = $2
LIMIT 1;

-- name: GetCommunicationsByUserID :many
SELECT * FROM identity.user_communications
WHERE user_id = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: GetCommunicationsByStatus :many
SELECT * FROM identity.user_communications
WHERE status = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: GetCommunicationsByChannel :many
SELECT * FROM identity.user_communications
WHERE channel = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: GetCommunicationsByType :many
SELECT * FROM identity.user_communications
WHERE type = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: GetCommunicationsByDateRange :many
SELECT * FROM identity.user_communications
WHERE created_at >= $1 AND created_at <= $2 AND tenant_id = $3
ORDER BY created_at DESC
LIMIT $4 OFFSET $5;

-- name: GetCommunicationsByThreadID :many
SELECT * FROM identity.user_communications
WHERE thread_id = $1 AND tenant_id = $2
ORDER BY created_at ASC;

-- name: GetCommunicationReplies :many
SELECT * FROM identity.user_communications
WHERE parent_id = $1 AND tenant_id = $2
ORDER BY created_at ASC;

-- name: GetPendingRetryCommunications :many
SELECT * FROM identity.user_communications
WHERE status = $1 AND next_retry_at <= $2 AND retry_count < max_retries AND tenant_id = $3
ORDER BY next_retry_at ASC;

-- name: GetFailedCommunications :many
SELECT * FROM identity.user_communications
WHERE status IN ('failed', 'bounced') AND updated_at >= $1 AND tenant_id = $2
ORDER BY updated_at DESC;

-- name: GetUndeliveredCommunications :many
SELECT * FROM identity.user_communications
WHERE status IN ('sending', 'sent') AND created_at <= $1 AND tenant_id = $2
ORDER BY created_at ASC;

-- name: UpdateUserCommunication :execrows
-- Immutable: id, tenant_id, created_at, created_by. updated_at is passed by the
-- repo (time.Now().UTC()).
UPDATE identity.user_communications SET
    updated_at = sqlc.arg('updated_at'),
    updated_by = sqlc.arg('updated_by'),
    user_id = sqlc.arg('user_id'),
    type = sqlc.arg('type'),
    channel = sqlc.arg('channel'),
    direction = sqlc.arg('direction'),
    status = sqlc.arg('status'),
    subject = sqlc.arg('subject'),
    content = sqlc.arg('content'),
    template = sqlc.arg('template'),
    variables = sqlc.arg('variables'),
    from_address = sqlc.arg('from_address'),
    to_address = sqlc.arg('to_address'),
    cc_addresses = sqlc.arg('cc_addresses'),
    bcc_addresses = sqlc.arg('bcc_addresses'),
    property_id = sqlc.arg('property_id'),
    lease_id = sqlc.arg('lease_id'),
    work_order_id = sqlc.arg('work_order_id'),
    invoice_id = sqlc.arg('invoice_id'),
    sent_at = sqlc.arg('sent_at'),
    delivered_at = sqlc.arg('delivered_at'),
    read_at = sqlc.arg('read_at'),
    clicked_at = sqlc.arg('clicked_at'),
    bounced_at = sqlc.arg('bounced_at'),
    failure_reason = sqlc.arg('failure_reason'),
    retry_count = sqlc.arg('retry_count'),
    max_retries = sqlc.arg('max_retries'),
    next_retry_at = sqlc.arg('next_retry_at'),
    thread_id = sqlc.arg('thread_id'),
    parent_id = sqlc.arg('parent_id'),
    priority = sqlc.arg('priority'),
    attachments = sqlc.arg('attachments'),
    tags = sqlc.arg('tags'),
    metadata = sqlc.arg('metadata'),
    external_id = sqlc.arg('external_id'),
    provider_id = sqlc.arg('provider_id'),
    provider_type = sqlc.arg('provider_type')
WHERE id = sqlc.arg('id') AND tenant_id = sqlc.arg('tenant_id');

-- name: DeleteUserCommunication :execrows
DELETE FROM identity.user_communications
WHERE id = $1 AND tenant_id = $2;

-- name: CountCommunicationsByStatusSince :many
SELECT status, count(*) AS count
FROM identity.user_communications
WHERE created_at >= $1 AND tenant_id = $2
GROUP BY status;

-- name: CountCommunicationsByStatusForUserSince :many
SELECT status, count(*) AS count
FROM identity.user_communications
WHERE user_id = $1 AND created_at >= $2 AND tenant_id = $3
GROUP BY status;

-- name: CountCommunicationsByChannelStatusSince :many
SELECT channel, status, count(*) AS count
FROM identity.user_communications
WHERE created_at >= $1 AND tenant_id = $2
GROUP BY channel, status;

-- name: MarkCommunicationsAsRead :exec
UPDATE identity.user_communications
SET status = 'read', read_at = $1, updated_at = $1
WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND tenant_id = sqlc.arg('tenant_id');

-- name: MarkCommunicationsAsDelivered :exec
UPDATE identity.user_communications
SET status = 'delivered', delivered_at = $1, updated_at = $1
WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND tenant_id = sqlc.arg('tenant_id');

-- name: BulkUpdateCommunicationStatus :exec
UPDATE identity.user_communications
SET status = sqlc.arg('status'), updated_at = sqlc.arg('updated_at')
WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND tenant_id = sqlc.arg('tenant_id');

-- name: DeleteOldCommunications :execrows
DELETE FROM identity.user_communications
WHERE created_at < $1 AND tenant_id = $2;

-- name: ArchiveCommunications :exec
UPDATE identity.user_communications
SET metadata = jsonb_set(COALESCE(metadata, '{}'::jsonb), '{archived}', 'true'::jsonb)
WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND tenant_id = sqlc.arg('tenant_id');
