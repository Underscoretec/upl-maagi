-- Notifications module queries (Track C — GORM removal).
-- Every query is bound to a pgx tx from database.InTenantTx, so FORCE row-level
-- security (tenant_isolation on tenant_id = app.current_tenant()) scopes every
-- row. tenant_id predicates that mirror the retired GORM code are kept for parity
-- (they are redundant no-ops under RLS but preserve the exact WHERE semantics).

-- ============================ notifications.notifications ====================

-- name: CreateNotification :exec
INSERT INTO notifications.notifications (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    type, priority, channel, status, title, message, data,
    recipient_id, recipient_email, recipient_phone,
    context_type, context_id,
    delivered_at, read_at, expires_at,
    attempts, max_attempts, next_retry_at, last_error,
    external_id, provider_response, batch_id
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12, $13,
    $14, $15, $16,
    $17, $18,
    $19, $20, $21,
    $22, $23, $24, $25,
    $26, $27, $28
);

-- name: GetNotificationByID :one
SELECT * FROM notifications.notifications WHERE id = $1;

-- name: UpdateNotification :exec
UPDATE notifications.notifications SET
    updated_at = $2,
    updated_by = $3,
    type = $4,
    priority = $5,
    channel = $6,
    status = $7,
    title = $8,
    message = $9,
    data = $10,
    recipient_id = $11,
    recipient_email = $12,
    recipient_phone = $13,
    context_type = $14,
    context_id = $15,
    delivered_at = $16,
    read_at = $17,
    expires_at = $18,
    attempts = $19,
    max_attempts = $20,
    next_retry_at = $21,
    last_error = $22,
    external_id = $23,
    provider_response = $24,
    batch_id = $25
WHERE id = $1;

-- name: DeleteNotification :exec
DELETE FROM notifications.notifications WHERE id = $1;

-- name: CountNotificationsByRecipient :one
SELECT COUNT(*) FROM notifications.notifications
WHERE recipient_id = $1 AND tenant_id = $2;

-- name: ListNotificationsByRecipient :many
SELECT * FROM notifications.notifications
WHERE recipient_id = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountUnreadByRecipient :one
SELECT COUNT(*) FROM notifications.notifications
WHERE recipient_id = $1 AND tenant_id = $2 AND status IN ('pending', 'delivered');

-- name: ListUnreadByRecipient :many
SELECT * FROM notifications.notifications
WHERE recipient_id = $1 AND tenant_id = $2 AND status IN ('pending', 'delivered')
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountNotificationsByTenant :one
SELECT COUNT(*) FROM notifications.notifications WHERE tenant_id = $1;

-- name: ListNotificationsByTenant :many
SELECT * FROM notifications.notifications
WHERE tenant_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountNotificationsByStatus :one
SELECT COUNT(*) FROM notifications.notifications
WHERE status = $1 AND tenant_id = $2;

-- name: ListNotificationsByStatus :many
SELECT * FROM notifications.notifications
WHERE status = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountNotificationsByChannel :one
SELECT COUNT(*) FROM notifications.notifications
WHERE channel = $1 AND tenant_id = $2;

-- name: ListNotificationsByChannel :many
SELECT * FROM notifications.notifications
WHERE channel = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountNotificationsByType :one
SELECT COUNT(*) FROM notifications.notifications
WHERE type = $1 AND tenant_id = $2;

-- name: ListNotificationsByType :many
SELECT * FROM notifications.notifications
WHERE type = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: ListNotificationsByContext :many
SELECT * FROM notifications.notifications
WHERE context_type = $1 AND context_id = $2 AND tenant_id = $3
ORDER BY created_at DESC;

-- name: ListNotificationsByBatch :many
SELECT * FROM notifications.notifications
WHERE batch_id = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: ListPendingNotifications :many
SELECT * FROM notifications.notifications
WHERE channel = $1
  AND status = 'pending'
  AND (next_retry_at IS NULL OR next_retry_at <= $2)
  AND attempts < max_attempts
ORDER BY created_at ASC
LIMIT $3;

-- name: ListRetryableNotifications :many
SELECT * FROM notifications.notifications
WHERE channel = $1
  AND status = 'pending'
  AND next_retry_at <= $2
  AND attempts < max_attempts
ORDER BY next_retry_at ASC
LIMIT $3;

-- name: ListExpiredNotifications :many
SELECT * FROM notifications.notifications
WHERE expires_at IS NOT NULL
  AND expires_at <= $1
  AND status IN ('pending', 'delivered');

-- name: GetUnreadCount :one
SELECT COUNT(*) FROM notifications.notifications
WHERE recipient_id = $1 AND tenant_id = $2 AND status IN ('pending', 'delivered');

-- name: BulkUpdateNotificationStatus :exec
UPDATE notifications.notifications
SET status = $2
WHERE id = ANY($1::uuid[]);

-- name: BulkMarkNotificationsAsRead :exec
UPDATE notifications.notifications
SET status = 'read', read_at = $4
WHERE id = ANY($1::uuid[]) AND recipient_id = $2 AND tenant_id = $3;

-- name: DeleteOldNotifications :execrows
DELETE FROM notifications.notifications
WHERE ctid IN (
    SELECT n.ctid FROM notifications.notifications n
    WHERE n.created_at < $1 AND n.status NOT IN ('pending')
    LIMIT $2
);

-- name: DeleteNotificationsByRecipient :exec
DELETE FROM notifications.notifications
WHERE recipient_id = $1 AND tenant_id = $2;

-- ---- statistics (GetNotificationStats) ----

-- name: CountNotificationsSentBetween :one
SELECT COUNT(*) FROM notifications.notifications
WHERE tenant_id = $1 AND created_at BETWEEN $2 AND $3;

-- name: CountNotificationsDeliveredBetween :one
SELECT COUNT(*) FROM notifications.notifications
WHERE tenant_id = $1 AND created_at BETWEEN $2 AND $3 AND status IN ('delivered', 'read');

-- name: CountNotificationsReadBetween :one
SELECT COUNT(*) FROM notifications.notifications
WHERE tenant_id = $1 AND created_at BETWEEN $2 AND $3 AND status = 'read';

-- name: CountNotificationsFailedBetween :one
SELECT COUNT(*) FROM notifications.notifications
WHERE tenant_id = $1 AND created_at BETWEEN $2 AND $3 AND status = 'failed';

-- name: CountNotificationsByTypeBetween :many
SELECT type, COUNT(*) AS count FROM notifications.notifications
WHERE tenant_id = $1 AND created_at BETWEEN $2 AND $3
GROUP BY type;

-- name: CountNotificationsByChannelBetween :many
SELECT channel, COUNT(*) AS count FROM notifications.notifications
WHERE tenant_id = $1 AND created_at BETWEEN $2 AND $3
GROUP BY channel;

-- name: CountNotificationsByStatusBetween :many
SELECT status, COUNT(*) AS count FROM notifications.notifications
WHERE tenant_id = $1 AND created_at BETWEEN $2 AND $3
GROUP BY status;

-- name: TopRecipientsBetween :many
SELECT
    recipient_id,
    COUNT(*) AS total_received,
    COUNT(*) FILTER (WHERE status = 'read') AS total_read,
    MAX(created_at) AS last_activity
FROM notifications.notifications
WHERE tenant_id = $1 AND created_at BETWEEN $2 AND $3
GROUP BY recipient_id
ORDER BY total_received DESC
LIMIT 10;

-- name: CountDeliveryStatsSent :one
SELECT COUNT(*) FROM notifications.notifications
WHERE channel = $1 AND tenant_id = $2 AND created_at BETWEEN $3 AND $4;

-- name: CountDeliveryStatsDelivered :one
SELECT COUNT(*) FROM notifications.notifications
WHERE channel = $1 AND tenant_id = $2 AND created_at BETWEEN $3 AND $4 AND status IN ('delivered', 'read');

-- name: CountDeliveryStatsFailed :one
SELECT COUNT(*) FROM notifications.notifications
WHERE channel = $1 AND tenant_id = $2 AND created_at BETWEEN $3 AND $4 AND status = 'failed';

-- ==================== notifications.notification_preferences =================

-- name: CreateNotificationPreferences :exec
INSERT INTO notifications.notification_preferences (
    id, tenant_id, created_at, updated_at, created_by, updated_by, user_id,
    email_enabled, sms_enabled, in_app_enabled, push_enabled,
    property_alerts, listing_updates, viewing_reminders, payment_reminders,
    maintenance_requests, system_alerts,
    immediate_delivery, daily_digest, weekly_digest,
    quiet_hours_enabled, quiet_hours_start, quiet_hours_end, timezone
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11,
    $12, $13, $14, $15,
    $16, $17,
    $18, $19, $20,
    $21, $22, $23, $24
);

-- name: GetNotificationPreferencesByUser :one
SELECT * FROM notifications.notification_preferences
WHERE user_id = $1 AND tenant_id = $2;

-- name: UpdateNotificationPreferences :exec
UPDATE notifications.notification_preferences SET
    updated_at = $3,
    updated_by = $4,
    email_enabled = $5,
    sms_enabled = $6,
    in_app_enabled = $7,
    push_enabled = $8,
    property_alerts = $9,
    listing_updates = $10,
    viewing_reminders = $11,
    payment_reminders = $12,
    maintenance_requests = $13,
    system_alerts = $14,
    immediate_delivery = $15,
    daily_digest = $16,
    weekly_digest = $17,
    quiet_hours_enabled = $18,
    quiet_hours_start = $19,
    quiet_hours_end = $20,
    timezone = $21
WHERE user_id = $1 AND tenant_id = $2;

-- name: DeleteNotificationPreferences :exec
DELETE FROM notifications.notification_preferences
WHERE user_id = $1 AND tenant_id = $2;

-- name: UpdateNotificationChannelPreferences :exec
UPDATE notifications.notification_preferences SET
    email_enabled  = COALESCE(sqlc.narg('email_enabled')::boolean, email_enabled),
    sms_enabled    = COALESCE(sqlc.narg('sms_enabled')::boolean, sms_enabled),
    in_app_enabled = COALESCE(sqlc.narg('in_app_enabled')::boolean, in_app_enabled),
    push_enabled   = COALESCE(sqlc.narg('push_enabled')::boolean, push_enabled)
WHERE user_id = sqlc.arg('user_id') AND tenant_id = sqlc.arg('tenant_id');

-- name: UpdateNotificationTypePreferences :exec
UPDATE notifications.notification_preferences SET
    property_alerts      = COALESCE(sqlc.narg('property_alerts')::boolean, property_alerts),
    listing_updates      = COALESCE(sqlc.narg('listing_updates')::boolean, listing_updates),
    viewing_reminders    = COALESCE(sqlc.narg('viewing_reminders')::boolean, viewing_reminders),
    payment_reminders    = COALESCE(sqlc.narg('payment_reminders')::boolean, payment_reminders),
    maintenance_requests = COALESCE(sqlc.narg('maintenance_requests')::boolean, maintenance_requests),
    system_alerts        = COALESCE(sqlc.narg('system_alerts')::boolean, system_alerts)
WHERE user_id = sqlc.arg('user_id') AND tenant_id = sqlc.arg('tenant_id');
