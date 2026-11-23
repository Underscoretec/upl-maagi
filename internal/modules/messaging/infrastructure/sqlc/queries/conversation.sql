-- Messaging conversation + participant sqlc queries (GORM-exit). messaging.conversations and
-- messaging.conversation_participants are tenant-scoped (messaging.* RLS); every query runs inside
-- database.InTenantTx. conversations.metadata is jsonb (override → json.RawMessage; the repo
-- (un)marshals domain.JSONMap). Conversations are soft-deleted (deleted_at); participants use
-- left_at as the "active" marker.

-- name: CreateConversation :exec
INSERT INTO messaging.conversations (
    id, tenant_id, subject, type, status, property_id, context_type, context_id,
    last_message_at, message_count, metadata, created_at, updated_at, deleted_at,
    created_by, updated_by, version
) VALUES (
    @id, @tenant_id, @subject, @type, @status, @property_id, @context_type, @context_id,
    @last_message_at, @message_count, COALESCE(@metadata, '{}'::jsonb), @created_at, @updated_at,
    @deleted_at, @created_by, @updated_by, @version
);

-- name: GetConversationByID :one
SELECT * FROM messaging.conversations
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: UpdateConversation :exec
UPDATE messaging.conversations SET
    subject = @subject, type = @type, status = @status, property_id = @property_id,
    context_type = @context_type, context_id = @context_id, last_message_at = @last_message_at,
    message_count = @message_count, metadata = COALESCE(@metadata, '{}'::jsonb),
    updated_at = @updated_at, deleted_at = @deleted_at, updated_by = @updated_by, version = @version
WHERE id = @id;

-- name: SoftDeleteConversation :execrows
UPDATE messaging.conversations SET deleted_at = @deleted_at
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: GetConversationsByContext :many
SELECT * FROM messaging.conversations
WHERE tenant_id = @tenant_id AND context_type = @context_type AND context_id = @context_id
  AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: ListConversationsForUser :many
SELECT DISTINCT c.* FROM messaging.conversations c
WHERE c.tenant_id = @tenant_id AND c.deleted_at IS NULL
  AND (
    EXISTS (
      SELECT 1 FROM messaging.conversation_participants cp
      WHERE cp.conversation_id = c.id AND cp.user_id = @user_id AND cp.left_at IS NULL
    )
    OR (
      @include_unclaimed::boolean
      AND c.type = 'support'
      AND NOT EXISTS (
        SELECT 1 FROM messaging.conversation_participants cp2
        WHERE cp2.conversation_id = c.id AND cp2.participant_type = 'staff' AND cp2.left_at IS NULL
      )
    )
  )
  AND (sqlc.narg('status')::text IS NULL OR c.status = sqlc.narg('status'))
  AND (sqlc.narg('ctype')::text IS NULL OR c.type = sqlc.narg('ctype'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR c.property_id = sqlc.narg('property_id'))
ORDER BY c.last_message_at DESC NULLS LAST, c.created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountConversationsForUser :one
SELECT COUNT(DISTINCT c.id) FROM messaging.conversations c
WHERE c.tenant_id = @tenant_id AND c.deleted_at IS NULL
  AND (
    EXISTS (
      SELECT 1 FROM messaging.conversation_participants cp
      WHERE cp.conversation_id = c.id AND cp.user_id = @user_id AND cp.left_at IS NULL
    )
    OR (
      @include_unclaimed::boolean
      AND c.type = 'support'
      AND NOT EXISTS (
        SELECT 1 FROM messaging.conversation_participants cp2
        WHERE cp2.conversation_id = c.id AND cp2.participant_type = 'staff' AND cp2.left_at IS NULL
      )
    )
  )
  AND (sqlc.narg('status')::text IS NULL OR c.status = sqlc.narg('status'))
  AND (sqlc.narg('ctype')::text IS NULL OR c.type = sqlc.narg('ctype'))
  AND (sqlc.narg('property_id')::uuid IS NULL OR c.property_id = sqlc.narg('property_id'));

-- name: ListConversationsByProperty :many
SELECT c.* FROM messaging.conversations c
WHERE c.tenant_id = @tenant_id AND c.property_id = @property_id AND c.deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR c.status = sqlc.narg('status'))
  AND (sqlc.narg('ctype')::text IS NULL OR c.type = sqlc.narg('ctype'))
ORDER BY c.last_message_at DESC NULLS LAST, c.created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountConversationsByProperty :one
SELECT COUNT(*) FROM messaging.conversations c
WHERE c.tenant_id = @tenant_id AND c.property_id = @property_id AND c.deleted_at IS NULL
  AND (sqlc.narg('status')::text IS NULL OR c.status = sqlc.narg('status'))
  AND (sqlc.narg('ctype')::text IS NULL OR c.type = sqlc.narg('ctype'));

-- name: AddParticipant :exec
INSERT INTO messaging.conversation_participants (
    id, conversation_id, user_id, participant_type, role, last_read_at,
    is_muted, unread_count, joined_at, left_at
) VALUES (
    @id, @conversation_id, @user_id, @participant_type, @role, @last_read_at,
    @is_muted, @unread_count, @joined_at, @left_at
);

-- name: RemoveParticipant :execrows
UPDATE messaging.conversation_participants SET left_at = @left_at
WHERE conversation_id = @conversation_id AND user_id = @user_id AND left_at IS NULL;

-- name: GetParticipants :many
SELECT * FROM messaging.conversation_participants
WHERE conversation_id = @conversation_id AND left_at IS NULL
ORDER BY joined_at ASC;

-- name: GetParticipant :one
SELECT * FROM messaging.conversation_participants
WHERE conversation_id = @conversation_id AND user_id = @user_id AND left_at IS NULL;

-- name: UpdateParticipant :exec
UPDATE messaging.conversation_participants SET
    participant_type = @participant_type, role = @role, last_read_at = @last_read_at,
    is_muted = @is_muted, unread_count = @unread_count, left_at = @left_at
WHERE id = @id;
