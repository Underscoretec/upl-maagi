-- identity.otp_codes — phone OTP persistence.
-- ip_address is an inet column; projected as ::text on read and written via
-- NULLIF($n,'')::inet so the domain's plain-string IPAddress round-trips (empty
-- string ⇒ SQL NULL). All reads share one projection ⇒ a single row struct.

-- name: GetOtpBySessionID :one
SELECT id, tenant_id, phone_number, code, session_id, purpose, expires_at,
       used_at, attempts, max_attempts, COALESCE(ip_address::text, '')::text AS ip_address,
       user_agent, created_at, updated_at
FROM identity.otp_codes
WHERE session_id = $1;

-- name: GetOtpByPhoneAndCode :one
SELECT id, tenant_id, phone_number, code, session_id, purpose, expires_at,
       used_at, attempts, max_attempts, COALESCE(ip_address::text, '')::text AS ip_address,
       user_agent, created_at, updated_at
FROM identity.otp_codes
WHERE phone_number = $1 AND code = $2 AND used_at IS NULL
ORDER BY created_at DESC
LIMIT 1;

-- name: GetLatestOtpByPhone :one
SELECT id, tenant_id, phone_number, code, session_id, purpose, expires_at,
       used_at, attempts, max_attempts, COALESCE(ip_address::text, '')::text AS ip_address,
       user_agent, created_at, updated_at
FROM identity.otp_codes
WHERE phone_number = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: CreateOtp :exec
INSERT INTO identity.otp_codes (
    id, tenant_id, phone_number, code, session_id, purpose, expires_at,
    used_at, attempts, max_attempts, ip_address, user_agent, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NULLIF($11::text, '')::inet, $12, $13, $14
);

-- name: UpdateOtp :exec
UPDATE identity.otp_codes SET
    tenant_id = $2,
    phone_number = $3,
    code = $4,
    session_id = $5,
    purpose = $6,
    expires_at = $7,
    used_at = $8,
    attempts = $9,
    max_attempts = $10,
    ip_address = NULLIF($11::text, '')::inet,
    user_agent = $12,
    updated_at = now()
WHERE id = $1;

-- name: CountOtpByPhoneSince :one
SELECT count(*) FROM identity.otp_codes
WHERE phone_number = $1 AND created_at > $2;

-- name: DeleteExpiredOtp :execrows
DELETE FROM identity.otp_codes
WHERE expires_at < $1 OR (used_at IS NOT NULL AND created_at < $2);
