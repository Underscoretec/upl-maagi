-- +goose Up
-- Migration: Add SECURITY DEFINER function for activation code lookup
-- Purpose: During account activation, the system needs to find activation codes
--          before any RLS context is established (public endpoint, no auth).
--          This function safely bypasses RLS for a narrow lookup by code_hash.
-- Affected table: user_management.activation_codes
-- Pattern: Follows tenant.lookup_tenant_name from 20260328000002
-- Date: 2026-04-04

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION user_management.lookup_activation_code(p_code_hash VARCHAR)
RETURNS TABLE (
    id UUID,
    tenant_id UUID,
    user_email VARCHAR,
    code_hash VARCHAR,
    expires_at TIMESTAMP WITH TIME ZONE,
    used_at TIMESTAMP WITH TIME ZONE,
    status VARCHAR,
    attempt_count INTEGER,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE,
    created_by UUID,
    updated_by UUID,
    version INTEGER
)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, user_management
AS $$
    SELECT ac.id, ac.tenant_id, ac.user_email, ac.code_hash,
           ac.expires_at, ac.used_at, ac.status, ac.attempt_count,
           ac.metadata, ac.created_at, ac.updated_at,
           ac.created_by, ac.updated_by, ac.version
    FROM user_management.activation_codes ac
    WHERE ac.code_hash = p_code_hash
      AND ac.status = 'active'
    LIMIT 1;
$$;
-- +goose StatementEnd

COMMENT ON FUNCTION user_management.lookup_activation_code(VARCHAR) IS
    'Safe RLS bypass for looking up activation codes by hash. Used during account activation (public endpoint, no auth context).';

GRANT EXECUTE ON FUNCTION user_management.lookup_activation_code(VARCHAR) TO maagi_app;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_user') THEN
        EXECUTE 'GRANT EXECUTE ON FUNCTION user_management.lookup_activation_code(VARCHAR) TO app_user';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS user_management.lookup_activation_code(VARCHAR);
