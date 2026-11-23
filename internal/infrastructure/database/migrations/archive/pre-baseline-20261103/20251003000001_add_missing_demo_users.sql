-- +goose Up
-- Migration: Add missing demo users (Finance Manager and Renter)
-- Purpose: Restore finance@maagi-demo.com and add renter01@maagi-demo.com for testing
-- Date: 2025-10-03

-- +goose StatementBegin
-- Add Finance Manager user
INSERT INTO user_management.users (
    id,
    created_at,
    updated_at,
    created_by,
    updated_by,
    tenant_id,
    version,
    email,
    password_hash,
    first_name,
    last_name,
    phone,
    status,
    email_verified_at,
    preferred_language
) VALUES (
    '550e8400-e29b-41d4-a716-446655440500',
    NOW(),
    NOW(),
    '550e8400-e29b-41d4-a716-446655440300', -- Created by admin
    '550e8400-e29b-41d4-a716-446655440300',
    '550e8400-e29b-41d4-a716-446655440001', -- MAAGI Demo Company tenant
    0,
    'finance@maagi-demo.com',
    '$2a$10$rZ1zK3qH5pEYxVx0yP6nN.VqV8F/KqYWJxGx5uZVxHZqYvGxYvGxY', -- password123
    'Finance',
    'Manager',
    '+221771234570',
    'active',
    NOW(),
    'en'
)
ON CONFLICT (email) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add Renter user (renamed from tenant01)
INSERT INTO user_management.users (
    id,
    created_at,
    updated_at,
    created_by,
    updated_by,
    tenant_id,
    version,
    email,
    password_hash,
    first_name,
    last_name,
    phone,
    status,
    email_verified_at,
    preferred_language
) VALUES (
    '550e8400-e29b-41d4-a716-446655440600',
    NOW(),
    NOW(),
    '550e8400-e29b-41d4-a716-446655440300', -- Created by admin
    '550e8400-e29b-41d4-a716-446655440300',
    '550e8400-e29b-41d4-a716-446655440001', -- MAAGI Demo Company tenant
    0,
    'renter01@maagi-demo.com',
    '$2a$10$rZ1zK3qH5pEYxVx0yP6nN.VqV8F/KqYWJxGx5uZVxHZqYvGxYvGxY', -- password123
    'John',
    'Renter',
    '+221771234571',
    'active',
    NOW(),
    'en'
)
ON CONFLICT (email) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
-- Assign Finance Manager role to finance user
DO $$
DECLARE
    v_finance_role_id UUID;
BEGIN
    -- Find the Finance Manager role
    SELECT id INTO v_finance_role_id
    FROM user_management.roles
    WHERE slug = 'finance_manager'
    LIMIT 1;

    -- If role exists, assign it to the finance user
    IF v_finance_role_id IS NOT NULL THEN
        INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
        VALUES (
            '550e8400-e29b-41d4-a716-446655440500',
            v_finance_role_id,
            NOW(),
            '550e8400-e29b-41d4-a716-446655440300' -- Assigned by admin
        )
        ON CONFLICT (user_id, role_id) DO NOTHING;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Assign Renter role to renter user
DO $$
DECLARE
    v_renter_role_id UUID;
BEGIN
    -- Find the Renter/Tenant role
    SELECT id INTO v_renter_role_id
    FROM user_management.roles
    WHERE slug IN ('renter', 'tenant')
    LIMIT 1;

    -- If role exists, assign it to the renter user
    IF v_renter_role_id IS NOT NULL THEN
        INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
        VALUES (
            '550e8400-e29b-41d4-a716-446655440600',
            v_renter_role_id,
            NOW(),
            '550e8400-e29b-41d4-a716-446655440300' -- Assigned by admin
        )
        ON CONFLICT (user_id, role_id) DO NOTHING;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add comments for documentation
COMMENT ON COLUMN user_management.users.email IS 'User email address (unique). Demo users: admin@maagi-demo.com, finance@maagi-demo.com, renter01@maagi-demo.com (all use password: password123)';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove role assignments
DELETE FROM user_management.user_roles
WHERE user_id IN (
    '550e8400-e29b-41d4-a716-446655440500',
    '550e8400-e29b-41d4-a716-446655440600'
);
-- +goose StatementEnd

-- +goose StatementBegin
-- Remove users
DELETE FROM user_management.users
WHERE email IN ('finance@maagi-demo.com', 'renter01@maagi-demo.com');
-- +goose StatementEnd
