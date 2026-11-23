-- Messaging message sqlc queries (GORM-exit sibling move to sqlc). messaging.messages is
-- tenant-scoped via its conversation's RLS; every query runs inside database.InTenantTx.
-- attachments/metadata are jsonb (override → json.RawMessage; the repo (un)marshals the domain
-- Attachments / JSONMap). Messages are soft-deleted (is_deleted + deleted_at).

-- name: CreateMessage :exec
INSERT INTO messaging.messages (
    id, conversation_id, sender_id, sender_type, content, content_type,
    attachments, metadata, is_deleted, deleted_at, created_at, updated_at
) VALUES (
    @id, @conversation_id, @sender_id, @sender_type, @content, @content_type,
    COALESCE(@attachments, '[]'::jsonb), COALESCE(@metadata, '{}'::jsonb),
    @is_deleted, @deleted_at, @created_at, @updated_at
);

-- name: BumpConversationOnMessage :exec
UPDATE messaging.conversations
SET last_message_at = @ts, message_count = message_count + 1, updated_at = @ts
WHERE id = @conversation_id;

-- name: IncrementUnreadForOthers :exec
UPDATE messaging.conversation_participants
SET unread_count = unread_count + 1
WHERE conversation_id = @conversation_id AND user_id != @sender_id AND left_at IS NULL;

-- name: GetMessageByID :one
SELECT * FROM messaging.messages WHERE id = @id AND is_deleted = false;

-- name: CountMessagesByConversation :one
SELECT COUNT(*) FROM messaging.messages
WHERE conversation_id = @conversation_id AND is_deleted = false;

-- name: ListMessagesByConversation :many
SELECT * FROM messaging.messages
WHERE conversation_id = @conversation_id AND is_deleted = false
ORDER BY created_at DESC
LIMIT @lim OFFSET @off;

-- name: GetLatestMessage :one
SELECT * FROM messaging.messages
WHERE conversation_id = @conversation_id AND is_deleted = false
ORDER BY created_at DESC LIMIT 1;

-- name: UpdateMessage :exec
UPDATE messaging.messages SET
    content = @content, content_type = @content_type,
    attachments = COALESCE(@attachments, '[]'::jsonb), metadata = COALESCE(@metadata, '{}'::jsonb),
    is_deleted = @is_deleted, deleted_at = @deleted_at, updated_at = @updated_at
WHERE id = @id;

-- name: SoftDeleteMessage :execrows
UPDATE messaging.messages SET is_deleted = true, deleted_at = @ts, updated_at = @ts
WHERE id = @id AND is_deleted = false;

-- name: MarkMessagesRead :execrows
UPDATE messaging.conversation_participants
SET last_read_at = @ts, unread_count = 0
WHERE conversation_id = @conversation_id AND user_id = @user_id AND left_at IS NULL;

-- name: GetUnreadCountsForUser :many
SELECT cp.conversation_id::text AS conversation_id, cp.unread_count
FROM messaging.conversation_participants cp
JOIN messaging.conversations c ON c.id = cp.conversation_id
WHERE cp.user_id = @user_id AND c.tenant_id = @tenant_id
  AND cp.left_at IS NULL AND c.deleted_at IS NULL AND cp.unread_count > 0;
