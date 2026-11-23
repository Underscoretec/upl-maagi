-- identity.user_preferences — FORCE row-level security. Every query is
-- bound to a tx from database.InTenantTx (SET LOCAL ROLE + app.current_tenant_id).
-- jsonb columns (dashboard_layout, default_property_filters, saved_searches,
-- working_hours, custom_fields, metadata) round-trip as raw bytes; text[] columns
-- (favorite_reports, recent_searches, preferred_areas) map to []string natively.
-- Mirrors UserPreferencesRepository.

-- name: CreateUserPreferences :exec
INSERT INTO identity.user_preferences (
    id, tenant_id, created_at, updated_at, created_by, updated_by, user_id,
    theme, language, timezone, date_format, time_format, currency,
    email_enabled, sms_enabled, push_enabled,
    property_alerts, maintenance_alerts, financial_alerts, rental_alerts, marketing_emails, system_notifications,
    profile_visibility, share_analytics, share_usage_data,
    default_dashboard, dashboard_layout, favorite_reports,
    default_property_filters, saved_searches, recent_searches,
    working_hours, auto_assign_leads, max_concurrent_leads, preferred_areas,
    custom_fields, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12, $13,
    $14, $15, $16,
    $17, $18, $19, $20, $21, $22,
    $23, $24, $25,
    $26, $27, $28,
    $29, $30, $31,
    $32, $33, $34, $35,
    $36, $37
);

-- name: GetPreferencesByUserID :many
SELECT * FROM identity.user_preferences
WHERE user_id = $1 AND tenant_id = $2
LIMIT 1;

-- name: GetPreferencesByTenant :many
SELECT * FROM identity.user_preferences
WHERE tenant_id = $1
ORDER BY created_at DESC;

-- name: GetPreferencesByTheme :many
SELECT * FROM identity.user_preferences
WHERE theme = $1 AND tenant_id = $2;

-- name: GetPreferencesByLanguage :many
SELECT * FROM identity.user_preferences
WHERE language = $1 AND tenant_id = $2;

-- name: GetPreferencesWithNotificationsEnabled :many
SELECT * FROM identity.user_preferences
WHERE (email_enabled = true OR sms_enabled = true OR push_enabled = true)
  AND tenant_id = $1;

-- name: UpdateUserPreferences :execrows
-- Immutable: id, tenant_id, created_at, created_by, user_id (matches the retired
-- buildUpdate). updated_at is passed by the repo (time.Now().UTC()).
UPDATE identity.user_preferences SET
    updated_at = sqlc.arg('updated_at'),
    updated_by = sqlc.arg('updated_by'),
    theme = sqlc.arg('theme'),
    language = sqlc.arg('language'),
    timezone = sqlc.arg('timezone'),
    date_format = sqlc.arg('date_format'),
    time_format = sqlc.arg('time_format'),
    currency = sqlc.arg('currency'),
    email_enabled = sqlc.arg('email_enabled'),
    sms_enabled = sqlc.arg('sms_enabled'),
    push_enabled = sqlc.arg('push_enabled'),
    property_alerts = sqlc.arg('property_alerts'),
    maintenance_alerts = sqlc.arg('maintenance_alerts'),
    financial_alerts = sqlc.arg('financial_alerts'),
    rental_alerts = sqlc.arg('rental_alerts'),
    marketing_emails = sqlc.arg('marketing_emails'),
    system_notifications = sqlc.arg('system_notifications'),
    profile_visibility = sqlc.arg('profile_visibility'),
    share_analytics = sqlc.arg('share_analytics'),
    share_usage_data = sqlc.arg('share_usage_data'),
    default_dashboard = sqlc.arg('default_dashboard'),
    dashboard_layout = sqlc.arg('dashboard_layout'),
    favorite_reports = sqlc.arg('favorite_reports'),
    default_property_filters = sqlc.arg('default_property_filters'),
    saved_searches = sqlc.arg('saved_searches'),
    recent_searches = sqlc.arg('recent_searches'),
    working_hours = sqlc.arg('working_hours'),
    auto_assign_leads = sqlc.arg('auto_assign_leads'),
    max_concurrent_leads = sqlc.arg('max_concurrent_leads'),
    preferred_areas = sqlc.arg('preferred_areas'),
    custom_fields = sqlc.arg('custom_fields'),
    metadata = sqlc.arg('metadata')
WHERE user_id = sqlc.arg('user_id') AND tenant_id = sqlc.arg('tenant_id');

-- name: DeleteUserPreferences :execrows
DELETE FROM identity.user_preferences
WHERE user_id = $1 AND tenant_id = $2;

-- name: UpdateNotificationPreferences :execrows
-- Whitelisted boolean columns only. A NULL narg leaves the column unchanged
-- (COALESCE), so only the keys the caller passed are modified — preserving the
-- retired dynamic-column UPDATE semantics exactly.
UPDATE identity.user_preferences SET
    email_enabled = COALESCE(sqlc.narg('email_enabled'), email_enabled),
    sms_enabled = COALESCE(sqlc.narg('sms_enabled'), sms_enabled),
    push_enabled = COALESCE(sqlc.narg('push_enabled'), push_enabled),
    property_alerts = COALESCE(sqlc.narg('property_alerts'), property_alerts),
    maintenance_alerts = COALESCE(sqlc.narg('maintenance_alerts'), maintenance_alerts),
    financial_alerts = COALESCE(sqlc.narg('financial_alerts'), financial_alerts),
    rental_alerts = COALESCE(sqlc.narg('rental_alerts'), rental_alerts),
    marketing_emails = COALESCE(sqlc.narg('marketing_emails'), marketing_emails),
    system_notifications = COALESCE(sqlc.narg('system_notifications'), system_notifications)
WHERE user_id = ANY(sqlc.arg('user_ids')::uuid[]) AND tenant_id = sqlc.arg('tenant_id');
