-- +goose Up
-- Owners with an active engagement and no open ledger account, across agencies,
-- for the startup pass that opens their accounts (each one then opened under its
-- agency, RLS). An account whose status is closed counts as not open (the import
-- closes the account of an owner without an active engagement; closed_at is not
-- set), so it is reopened. An owner created in the app had no account until an engagement
-- activation opened one; the import opened its own.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION financial.find_owners_without_account(p_limit INT)
RETURNS TABLE(tenant_id UUID, owner_id UUID)
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, engagement, financial, owner
AS $$
    SELECT DISTINCT e.tenant_id, e.owner_id
    FROM engagement.engagements e
    JOIN owner.owners o ON o.id = e.owner_id AND o.tenant_id = e.tenant_id AND o.deleted_at IS NULL
    WHERE e.status = 'active'
      AND NOT EXISTS (
          SELECT 1 FROM financial.owner_accounts a
          WHERE a.tenant_id = e.tenant_id AND a.owner_id = e.owner_id
            AND a.closed_at IS NULL AND a.status <> 'closed'
      )
    ORDER BY e.tenant_id, e.owner_id
    LIMIT p_limit;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
REVOKE ALL ON FUNCTION financial.find_owners_without_account(INT) FROM PUBLIC;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT EXECUTE ON FUNCTION financial.find_owners_without_account(INT) TO app_user;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS financial.find_owners_without_account(INT);
-- +goose StatementEnd
