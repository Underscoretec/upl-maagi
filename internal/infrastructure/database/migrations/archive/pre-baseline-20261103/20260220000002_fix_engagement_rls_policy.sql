-- +goose Up
-- +goose StatementBegin

-- Migration: Fix engagement RLS policy targeting wrong role
-- Purpose: The RLS policy on engagement.engagements was applied to maggi_user (superuser)
--          instead of maagi_app (app role). Since maggi_user bypasses RLS, the policy was
--          effectively a no-op, while maagi_app had no policy and was blocked from all rows.
-- Date: 2026-02-20

-- Drop the broken policy (targets maggi_user, OID 10)
DROP POLICY IF EXISTS tenant_isolation_engagements ON engagement.engagements;

-- Drop the original policy name if it exists
DROP POLICY IF EXISTS tenant_isolation ON engagement.engagements;

-- Recreate with the correct standardized pattern (applies to all roles including maagi_app)
CREATE POLICY tenant_isolation ON engagement.engagements
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Ensure schema USAGE grant (belt and suspenders)
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        EXECUTE 'GRANT USAGE ON SCHEMA engagement TO maagi_app';
        EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA engagement TO maagi_app';
        EXECUTE 'GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA engagement TO maagi_app';
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP POLICY IF EXISTS tenant_isolation ON engagement.engagements;

-- Restore the original (broken) policy for rollback consistency
CREATE POLICY tenant_isolation_engagements ON engagement.engagements
    FOR ALL TO maggi_user
    USING (tenant_id = (current_setting('app.current_tenant_id', true))::uuid);

-- +goose StatementEnd
