-- +goose Up
-- +goose StatementBegin
-- Fix cache.invalidate event type to match NATS stream configuration
-- The database trigger was using 'cache.invalidate' but NATS expects 'authorization.cache.invalidate'

-- Update the trigger function to use the correct event type
CREATE OR REPLACE FUNCTION user_management.queue_cache_invalidation()
RETURNS TRIGGER AS $$
DECLARE
    event_payload JSONB;
    affected_user_id UUID;
    affected_tenant_id UUID;
BEGIN
    -- Build the event payload based on which table triggered this
    IF TG_TABLE_NAME = 'user_roles' THEN
        affected_user_id := COALESCE(NEW.user_id, OLD.user_id);
        affected_tenant_id := COALESCE(NEW.tenant_id, OLD.tenant_id);
        event_payload := json_build_object(
            'operation', TG_OP,
            'table', TG_TABLE_NAME,
            'user_id', affected_user_id::TEXT,
            'role_id', COALESCE(NEW.role_id, OLD.role_id)::TEXT,
            'timestamp', NOW()::TEXT
        )::JSONB;
    ELSIF TG_TABLE_NAME = 'role_permissions' THEN
        affected_user_id := NULL; -- Role permission changes affect all users with that role
        -- Get tenant_id from the role
        SELECT tenant_id INTO affected_tenant_id
        FROM user_management.roles
        WHERE id = COALESCE(NEW.role_id, OLD.role_id);

        event_payload := json_build_object(
            'operation', TG_OP,
            'table', TG_TABLE_NAME,
            'role_id', COALESCE(NEW.role_id, OLD.role_id)::TEXT,
            'permission_id', COALESCE(NEW.permission_id, OLD.permission_id)::TEXT,
            'timestamp', NOW()::TEXT
        )::JSONB;
    ELSE
        event_payload := json_build_object(
            'operation', TG_OP,
            'table', TG_TABLE_NAME,
            'timestamp', NOW()::TEXT
        )::JSONB;
    END IF;

    -- Insert event into outbox for reliable delivery via NATS JetStream
    -- Using the correct event type: authorization.cache.invalidate (matches NATS stream config)
    INSERT INTO messaging.event_outbox (
        id,
        tenant_id,
        aggregate_type,
        aggregate_id,
        event_type,
        event_version,
        payload,
        metadata,
        created_at,
        published_at,
        published_attempts
    ) VALUES (
        gen_random_uuid(),
        COALESCE(affected_tenant_id, '00000000-0000-0000-0000-000000000001'::UUID), -- System tenant if unknown
        'Authorization',
        COALESCE(affected_user_id, gen_random_uuid()),
        'authorization.cache.invalidate',  -- Fixed: was 'cache.invalidate'
        1,
        event_payload,
        json_build_object('source', 'permission_cache_trigger'),
        NOW(),
        NULL,  -- Will be set when published
        0
    );

    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION user_management.queue_cache_invalidation() IS
    'Trigger function that inserts cache invalidation events into the outbox for NATS publishing. Uses authorization.cache.invalidate event type.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Revert to the old event type (not recommended, but included for completeness)
CREATE OR REPLACE FUNCTION user_management.queue_cache_invalidation()
RETURNS TRIGGER AS $$
DECLARE
    event_payload JSONB;
    affected_user_id UUID;
    affected_tenant_id UUID;
BEGIN
    -- Build the event payload based on which table triggered this
    IF TG_TABLE_NAME = 'user_roles' THEN
        affected_user_id := COALESCE(NEW.user_id, OLD.user_id);
        affected_tenant_id := COALESCE(NEW.tenant_id, OLD.tenant_id);
        event_payload := json_build_object(
            'operation', TG_OP,
            'table', TG_TABLE_NAME,
            'user_id', affected_user_id::TEXT,
            'role_id', COALESCE(NEW.role_id, OLD.role_id)::TEXT,
            'timestamp', NOW()::TEXT
        )::JSONB;
    ELSIF TG_TABLE_NAME = 'role_permissions' THEN
        affected_user_id := NULL;
        SELECT tenant_id INTO affected_tenant_id
        FROM user_management.roles
        WHERE id = COALESCE(NEW.role_id, OLD.role_id);

        event_payload := json_build_object(
            'operation', TG_OP,
            'table', TG_TABLE_NAME,
            'role_id', COALESCE(NEW.role_id, OLD.role_id)::TEXT,
            'permission_id', COALESCE(NEW.permission_id, OLD.permission_id)::TEXT,
            'timestamp', NOW()::TEXT
        )::JSONB;
    ELSE
        event_payload := json_build_object(
            'operation', TG_OP,
            'table', TG_TABLE_NAME,
            'timestamp', NOW()::TEXT
        )::JSONB;
    END IF;

    INSERT INTO messaging.event_outbox (
        id,
        tenant_id,
        aggregate_type,
        aggregate_id,
        event_type,
        event_version,
        payload,
        metadata,
        created_at,
        published_at,
        published_attempts
    ) VALUES (
        gen_random_uuid(),
        COALESCE(affected_tenant_id, '00000000-0000-0000-0000-000000000001'::UUID),
        'Authorization',
        COALESCE(affected_user_id, gen_random_uuid()),
        'cache.invalidate',  -- Old incorrect event type
        1,
        event_payload,
        json_build_object('source', 'permission_cache_trigger'),
        NOW(),
        NULL,
        0
    );

    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
