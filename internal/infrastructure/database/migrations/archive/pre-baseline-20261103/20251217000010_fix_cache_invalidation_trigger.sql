-- +goose Up
-- +goose StatementBegin
-- Fix the cache invalidation trigger to handle user_roles table correctly
-- The user_roles table doesn't have tenant_id column, so we need to get it from the users table

CREATE OR REPLACE FUNCTION user_management.queue_cache_invalidation()
RETURNS TRIGGER AS $function$
DECLARE
    event_payload JSONB;
    affected_user_id UUID;
    affected_tenant_id UUID;
BEGIN
    -- Build the event payload based on which table triggered this
    IF TG_TABLE_NAME = 'user_roles' THEN
        affected_user_id := COALESCE(NEW.user_id, OLD.user_id);

        -- Get tenant_id from the user (user_roles doesn't have tenant_id column)
        SELECT tenant_id INTO affected_tenant_id
        FROM user_management.users
        WHERE id = affected_user_id;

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
    -- IMPORTANT: Use messaging.event_outbox (not messaging.outbox)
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
        'authorization.cache.invalidate',
        1,
        event_payload,
        json_build_object('source', 'permission_cache_trigger'),
        NOW(),
        NULL,
        0
    );

    RETURN COALESCE(NEW, OLD);
END;
$function$ LANGUAGE plpgsql;

COMMENT ON FUNCTION user_management.queue_cache_invalidation() IS
'Queue cache invalidation events for authorization changes. Fixed to get tenant_id from users table for user_roles triggers.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Revert to the old (broken) version
CREATE OR REPLACE FUNCTION user_management.queue_cache_invalidation()
RETURNS TRIGGER AS $function$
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
        'authorization.cache.invalidate',
        1,
        event_payload,
        json_build_object('source', 'permission_cache_trigger'),
        NOW(),
        NULL,
        0
    );

    RETURN COALESCE(NEW, OLD);
END;
$function$ LANGUAGE plpgsql;
-- +goose StatementEnd
