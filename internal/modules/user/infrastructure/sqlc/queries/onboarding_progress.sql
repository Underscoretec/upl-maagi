-- identity.onboarding_progress — FORCE row-level security. Every query is
-- bound to a tx from database.InTenantTx (SET LOCAL ROLE + app.current_tenant_id),
-- so RLS scopes every row exactly like the retired raw-pgx path. `version` is
-- gorm:"-" on the domain aggregate (not persisted) and is left at its column
-- default. Mirrors OnboardingProgressRepository.

-- name: CreateOnboardingProgress :exec
INSERT INTO identity.onboarding_progress (
    id, user_id, tenant_id, completed, current_step, team_size, has_migration_data,
    milestones, created_by, updated_by, dismissed_at, completed_at, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
);

-- name: GetOnboardingByUserID :many
SELECT id, user_id, tenant_id, completed, current_step, team_size, has_migration_data,
    milestones, created_by, updated_by, dismissed_at, completed_at, created_at, updated_at
FROM identity.onboarding_progress
WHERE user_id = $1 AND tenant_id = $2
LIMIT 1;

-- name: GetOnboardingByTenant :many
SELECT id, user_id, tenant_id, completed, current_step, team_size, has_migration_data,
    milestones, created_by, updated_by, dismissed_at, completed_at, created_at, updated_at
FROM identity.onboarding_progress
WHERE tenant_id = $1
ORDER BY created_at DESC;

-- name: GetIncompleteOnboardingByTenant :many
SELECT id, user_id, tenant_id, completed, current_step, team_size, has_migration_data,
    milestones, created_by, updated_by, dismissed_at, completed_at, created_at, updated_at
FROM identity.onboarding_progress
WHERE tenant_id = $1 AND completed = false
ORDER BY created_at DESC;

-- name: GetOnboardingByCurrentStep :many
SELECT id, user_id, tenant_id, completed, current_step, team_size, has_migration_data,
    milestones, created_by, updated_by, dismissed_at, completed_at, created_at, updated_at
FROM identity.onboarding_progress
WHERE current_step = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: UpdateOnboarding :execrows
UPDATE identity.onboarding_progress SET
    completed = $3,
    current_step = $4,
    team_size = $5,
    has_migration_data = $6,
    milestones = $7,
    updated_by = $8,
    dismissed_at = $9,
    completed_at = $10,
    updated_at = now()
WHERE user_id = $1 AND tenant_id = $2;

-- name: DeleteOnboarding :execrows
DELETE FROM identity.onboarding_progress
WHERE user_id = $1 AND tenant_id = $2;

-- name: CountOnboardingTotal :one
SELECT count(*) FROM identity.onboarding_progress WHERE tenant_id = $1;

-- name: CountOnboardingCompleted :one
SELECT count(*) FROM identity.onboarding_progress
WHERE tenant_id = $1 AND completed = true;

-- name: CountOnboardingInProgress :one
SELECT count(*) FROM identity.onboarding_progress
WHERE tenant_id = $1 AND completed = false AND dismissed_at IS NULL;

-- name: CountOnboardingDismissed :one
SELECT count(*) FROM identity.onboarding_progress
WHERE tenant_id = $1 AND dismissed_at IS NOT NULL;

-- name: CountOnboardingByStep :many
SELECT current_step, count(*) AS count
FROM identity.onboarding_progress
WHERE tenant_id = $1 AND completed = false
GROUP BY current_step;

-- name: CountOnboardingByTeamSize :many
SELECT team_size, count(*) AS count
FROM identity.onboarding_progress
WHERE tenant_id = $1
GROUP BY team_size;
