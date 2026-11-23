-- owner.owner_messages — portal message CRUD + threads + unread (sqlc). RLS-forced;
-- bound via RunInTenantTx/InTenantTx. attachments jsonb → json.RawMessage. The
-- domain embeds Entity (no Version field); the version column keeps its DB default.
-- Dynamic list uses sqlc.narg (incl. a tri-state unread flag) + whitelisted CASE sort.

-- name: GetMessageByID :one
SELECT id, owner_id, sender_type, sender_id, recipient_type, recipient_id,
       COALESCE(topic,'') AS topic, message_text,
       COALESCE(delivery_method,'') AS delivery_method,
       COALESCE(delivery_status,'sent') AS delivery_status,
       COALESCE(attachments,'[]'::jsonb) AS attachments,
       related_property_id, related_tenant_id, parent_message_id,
       COALESCE(created_at,now()) AS created_at, read_at, delivered_at,
       tenant_id, created_by, COALESCE(updated_at,now()) AS updated_at, updated_by
FROM owner.owner_messages
WHERE id = $1 AND tenant_id = $2;

-- name: GetMessageThread :many
SELECT id, owner_id, sender_type, sender_id, recipient_type, recipient_id,
       COALESCE(topic,'') AS topic, message_text,
       COALESCE(delivery_method,'') AS delivery_method,
       COALESCE(delivery_status,'sent') AS delivery_status,
       COALESCE(attachments,'[]'::jsonb) AS attachments,
       related_property_id, related_tenant_id, parent_message_id,
       COALESCE(created_at,now()) AS created_at, read_at, delivered_at,
       tenant_id, created_by, COALESCE(updated_at,now()) AS updated_at, updated_by
FROM owner.owner_messages
WHERE tenant_id = $1 AND parent_message_id = $2
ORDER BY created_at ASC;

-- name: CountUnreadMessages :one
SELECT COUNT(*) FROM owner.owner_messages
WHERE tenant_id = $1 AND owner_id = $2 AND read_at IS NULL;

-- name: CountMessagesByOwner :one
SELECT COUNT(*)
FROM owner.owner_messages
WHERE tenant_id = @tenant_id AND owner_id = @owner_id
  AND (sqlc.narg('sender_type')::text IS NULL OR sender_type = sqlc.narg('sender_type'))
  AND (sqlc.narg('related_property_id')::uuid IS NULL OR related_property_id = sqlc.narg('related_property_id'))
  AND (sqlc.narg('parent_message_id')::uuid IS NULL OR parent_message_id = sqlc.narg('parent_message_id'))
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR created_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR created_at <= sqlc.narg('date_to'))
  AND (sqlc.narg('unread')::bool IS NULL
       OR (sqlc.narg('unread')::bool = true AND read_at IS NULL)
       OR (sqlc.narg('unread')::bool = false AND read_at IS NOT NULL));

-- name: ListMessagesByOwner :many
SELECT id, owner_id, sender_type, sender_id, recipient_type, recipient_id,
       COALESCE(topic,'') AS topic, message_text,
       COALESCE(delivery_method,'') AS delivery_method,
       COALESCE(delivery_status,'sent') AS delivery_status,
       COALESCE(attachments,'[]'::jsonb) AS attachments,
       related_property_id, related_tenant_id, parent_message_id,
       COALESCE(created_at,now()) AS created_at, read_at, delivered_at,
       tenant_id, created_by, COALESCE(updated_at,now()) AS updated_at, updated_by
FROM owner.owner_messages
WHERE tenant_id = @tenant_id AND owner_id = @owner_id
  AND (sqlc.narg('sender_type')::text IS NULL OR sender_type = sqlc.narg('sender_type'))
  AND (sqlc.narg('related_property_id')::uuid IS NULL OR related_property_id = sqlc.narg('related_property_id'))
  AND (sqlc.narg('parent_message_id')::uuid IS NULL OR parent_message_id = sqlc.narg('parent_message_id'))
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR created_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR created_at <= sqlc.narg('date_to'))
  AND (sqlc.narg('unread')::bool IS NULL
       OR (sqlc.narg('unread')::bool = true AND read_at IS NULL)
       OR (sqlc.narg('unread')::bool = false AND read_at IS NOT NULL))
ORDER BY
  CASE WHEN @sort_by::text = 'created_at' AND NOT @sort_desc::bool THEN created_at END ASC NULLS LAST,
  created_at DESC
LIMIT @lim OFFSET @off;

-- name: CreateMessage :exec
INSERT INTO owner.owner_messages (
    id, owner_id, sender_type, sender_id, recipient_type, recipient_id, topic,
    message_text, delivery_method, delivery_status, attachments, related_property_id,
    related_tenant_id, parent_message_id, created_at, read_at, delivered_at,
    tenant_id, created_by, updated_at, updated_by
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21);

-- name: UpdateMessage :execrows
UPDATE owner.owner_messages SET
    sender_type=$2, sender_id=$3, recipient_type=$4, recipient_id=$5, topic=$6,
    message_text=$7, delivery_method=$8, delivery_status=$9, attachments=$10,
    related_property_id=$11, related_tenant_id=$12, parent_message_id=$13,
    read_at=$14, delivered_at=$15, updated_at=$16, updated_by=$17
WHERE id=$1 AND tenant_id=$18;

-- name: DeleteMessage :execrows
DELETE FROM owner.owner_messages WHERE id = $1 AND tenant_id = $2;

-- name: MarkMessageAsRead :execrows
UPDATE owner.owner_messages
SET read_at = $3, delivery_status = 'read', updated_at = $3
WHERE id = $1 AND tenant_id = $2 AND read_at IS NULL;
