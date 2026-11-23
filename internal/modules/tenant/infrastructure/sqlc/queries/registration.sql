-- registration.sql — sqlc queries for tenant.registrations (self-service
-- sign-up records).
--
-- ip_address is a Postgres `inet` column but the domain carries it as a plain
-- string, exactly as the GORM model did. Reads cast it to text
-- (ip_address::text) and writes cast the text param back (NULLIF(...,'')::inet),
-- so an empty string maps to SQL NULL instead of erroring on an invalid inet —
-- strictly more tolerant than the old GORM string→inet write.

-- name: InsertRegistration :exec
INSERT INTO tenant.registrations (
    id, status, request_data, result_data, ip_address, user_agent, fraud_score,
    block_reason, tenant_id, admin_user_id, activation_code, failure_reason,
    created_at, updated_at, expires_at, completed_at
) VALUES (
    $1, $2, $3, $4, NULLIF($5::text, '')::inet, $6, $7,
    $8, $9, $10, $11, $12,
    $13, $14, $15, $16
);

-- name: GetRegistrationByID :one
SELECT
    id, status, request_data, result_data, ip_address::text AS ip_address,
    user_agent, fraud_score, block_reason, tenant_id, admin_user_id,
    activation_code, failure_reason, created_at, updated_at, expires_at, completed_at
FROM tenant.registrations
WHERE id = $1;

-- name: UpdateRegistrationStatus :exec
UPDATE tenant.registrations SET
    status = $2,
    result_data = COALESCE($3, result_data),
    completed_at = COALESCE($4, completed_at),
    updated_at = $5
WHERE id = $1;

-- name: FindPendingExpiredRegistrations :many
SELECT
    id, status, request_data, result_data, ip_address::text AS ip_address,
    user_agent, fraud_score, block_reason, tenant_id, admin_user_id,
    activation_code, failure_reason, created_at, updated_at, expires_at, completed_at
FROM tenant.registrations
WHERE status = $1 AND expires_at < $2;

-- name: CountRegistrationsByIPAddress :one
SELECT COUNT(*) FROM tenant.registrations
WHERE ip_address = NULLIF($1::text, '')::inet AND created_at >= $2;

-- name: CountRegistrationsByEmail :one
SELECT COUNT(*) FROM tenant.registrations
WHERE request_data->>'admin_email' = $1::text AND created_at >= $2;
