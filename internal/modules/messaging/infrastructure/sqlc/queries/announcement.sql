-- Messaging announcement + acknowledgment sqlc queries (GORM-exit phase 2). messaging.announcements
-- is FORCE RLS (tenant_isolation); tenant-scoped queries run inside database.InTenantTx. The
-- cross-tenant scheduler reads (scheduled-due / expired-published) run with NO tenant in scope, so
-- they go through SECURITY DEFINER functions under database.RunInSystemTx (announcements FORCE RLS →
-- a direct NOBYPASSRLS read returns zero rows). target_audience/delivery_channels/metadata are jsonb
-- (override → json.RawMessage; the repo (un)marshals the domain TargetAudience / DeliveryChannels /
-- JSONMap). messaging.announcement_acknowledgments has no tenant_id (FK to the announcement).

-- name: CreateAnnouncement :exec
INSERT INTO messaging.announcements (
    id, tenant_id, title, content, priority, status, target_audience, delivery_channels,
    scheduled_at, published_at, expires_at, view_count, acknowledgment_count,
    requires_acknowledgment, metadata, created_at, updated_at, deleted_at,
    created_by, updated_by, version
) VALUES (
    @id, @tenant_id, @title, @content, @priority, @status,
    COALESCE(@target_audience, '{"type":"all"}'::jsonb), COALESCE(@delivery_channels, '["in_app"]'::jsonb),
    @scheduled_at, @published_at, @expires_at, @view_count, @acknowledgment_count,
    @requires_acknowledgment, COALESCE(@metadata, '{}'::jsonb), @created_at, @updated_at, @deleted_at,
    @created_by, @updated_by, @version
);

-- name: GetAnnouncementByID :one
SELECT * FROM messaging.announcements
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: UpdateAnnouncement :exec
UPDATE messaging.announcements SET
    title = @title, content = @content, priority = @priority, status = @status,
    target_audience = COALESCE(@target_audience, '{"type":"all"}'::jsonb),
    delivery_channels = COALESCE(@delivery_channels, '["in_app"]'::jsonb),
    scheduled_at = @scheduled_at, published_at = @published_at, expires_at = @expires_at,
    view_count = @view_count, acknowledgment_count = @acknowledgment_count,
    requires_acknowledgment = @requires_acknowledgment, metadata = COALESCE(@metadata, '{}'::jsonb),
    updated_at = @updated_at, updated_by = @updated_by, version = @version
WHERE id = @id;

-- name: SoftDeleteAnnouncement :execrows
UPDATE messaging.announcements SET deleted_at = @deleted_at
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: ListAnnouncements :many
SELECT * FROM messaging.announcements
WHERE tenant_id = @tenant_id AND deleted_at IS NULL
  AND (
    sqlc.narg('status')::text IS NULL
    OR (sqlc.narg('status') = 'published' AND status = 'published' AND (expires_at IS NULL OR expires_at > @now))
    OR (sqlc.narg('status') = 'expired' AND (status = 'expired' OR (status = 'published' AND expires_at IS NOT NULL AND expires_at <= @now)))
    OR (sqlc.narg('status') NOT IN ('published', 'expired') AND status = sqlc.narg('status'))
  )
  AND (sqlc.narg('priority')::text IS NULL OR priority = sqlc.narg('priority'))
  AND (sqlc.narg('search')::text IS NULL OR app.search_key(title) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%' OR app.search_key(content) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%')
ORDER BY created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountAnnouncements :one
SELECT COUNT(*) FROM messaging.announcements
WHERE tenant_id = @tenant_id AND deleted_at IS NULL
  AND (
    sqlc.narg('status')::text IS NULL
    OR (sqlc.narg('status') = 'published' AND status = 'published' AND (expires_at IS NULL OR expires_at > @now))
    OR (sqlc.narg('status') = 'expired' AND (status = 'expired' OR (status = 'published' AND expires_at IS NOT NULL AND expires_at <= @now)))
    OR (sqlc.narg('status') NOT IN ('published', 'expired') AND status = sqlc.narg('status'))
  )
  AND (sqlc.narg('priority')::text IS NULL OR priority = sqlc.narg('priority'))
  AND (sqlc.narg('search')::text IS NULL OR app.search_key(title) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%' OR app.search_key(content) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%');

-- name: ListAnnouncementsForUser :many
SELECT * FROM messaging.announcements
WHERE tenant_id = @tenant_id AND status = 'published' AND deleted_at IS NULL
  AND (expires_at IS NULL OR expires_at > @now)
  AND (
    NOT @apply_targeting::boolean
    OR target_audience->>'type' = ANY(@audience_types::text[])
    OR (target_audience->>'type' = 'custom' AND jsonb_contains(target_audience->'user_ids', @user_ids_json::jsonb))
  )
  AND (sqlc.narg('priority')::text IS NULL OR priority = sqlc.narg('priority'))
ORDER BY published_at DESC
LIMIT @lim OFFSET @off;

-- name: CountAnnouncementsForUser :one
SELECT COUNT(*) FROM messaging.announcements
WHERE tenant_id = @tenant_id AND status = 'published' AND deleted_at IS NULL
  AND (expires_at IS NULL OR expires_at > @now)
  AND (
    NOT @apply_targeting::boolean
    OR target_audience->>'type' = ANY(@audience_types::text[])
    OR (target_audience->>'type' = 'custom' AND jsonb_contains(target_audience->'user_ids', @user_ids_json::jsonb))
  )
  AND (sqlc.narg('priority')::text IS NULL OR priority = sqlc.narg('priority'));

-- name: ListScheduledAnnouncementsDue :many
-- Cross-tenant (scheduler, no tenant in scope) via SECURITY DEFINER; called under RunInSystemTx.
SELECT * FROM messaging.list_scheduled_announcements_due(@now);

-- name: ListExpiredPublishedAnnouncements :many
-- Cross-tenant (scheduler, no tenant in scope) via SECURITY DEFINER; called under RunInSystemTx.
SELECT * FROM messaging.list_expired_published_announcements(@now);

-- name: InsertAcknowledgment :exec
INSERT INTO messaging.announcement_acknowledgments (
    id, announcement_id, user_id, acknowledged_at, channel, metadata
) VALUES (
    @id, @announcement_id, @user_id, @acknowledged_at, @channel, COALESCE(@metadata, '{}'::jsonb)
);

-- name: IncrementAcknowledgmentCount :exec
UPDATE messaging.announcements SET acknowledgment_count = acknowledgment_count + 1
WHERE id = @id;

-- name: GetAcknowledgment :one
SELECT * FROM messaging.announcement_acknowledgments
WHERE announcement_id = @announcement_id AND user_id = @user_id;

-- name: ListAcknowledgments :many
SELECT * FROM messaging.announcement_acknowledgments
WHERE announcement_id = @announcement_id
ORDER BY acknowledged_at DESC;

-- name: CountUserAcknowledgment :one
SELECT COUNT(*) FROM messaging.announcement_acknowledgments
WHERE announcement_id = @announcement_id AND user_id = @user_id;
