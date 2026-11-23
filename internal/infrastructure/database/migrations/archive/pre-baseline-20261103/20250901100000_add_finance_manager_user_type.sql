-- +goose Up
-- +goose StatementBegin
-- =====================================================
-- Add Finance Manager User Type Migration
-- =====================================================
-- This migration adds 'finance_manager' as a valid user type
-- and updates the existing finance@maagi-demo.com user
-- =====================================================

-- First, check if there's a check constraint on user_type
-- If there is, we need to drop and recreate it with the new value
DO $$
BEGIN
    -- Drop existing check constraint if it exists
    ALTER TABLE user_management.users 
    DROP CONSTRAINT IF EXISTS users_user_type_check;
    
    -- Add new check constraint with finance_manager included
    ALTER TABLE user_management.users 
    ADD CONSTRAINT users_user_type_check 
    CHECK (user_type IN ('system_admin', 'agency_admin', 'agency_manager', 'finance_manager', 'property_manager', 'agent', 'owner', 'tenant', 'renter'));
EXCEPTION
    WHEN undefined_object THEN
        -- No constraint exists, which is fine
        NULL;
END $$;

-- Update the finance@maagi-demo.com user to have the correct user type
UPDATE user_management.users 
SET 
    user_type = 'finance_manager',
    updated_at = NOW()
WHERE email = 'finance@maagi-demo.com';

-- Ensure the Finance Manager role exists and is assigned
DO $$
DECLARE
    v_user_id UUID;
    v_role_id UUID;
BEGIN
    -- Get the user ID
    SELECT id INTO v_user_id 
    FROM user_management.users 
    WHERE email = 'finance@maagi-demo.com';
    
    -- Get the Finance Manager role ID
    SELECT id INTO v_role_id 
    FROM user_management.roles 
    WHERE slug = 'finance_manager';
    
    -- If both exist and user doesn't have the role, assign it
    IF v_user_id IS NOT NULL AND v_role_id IS NOT NULL THEN
        INSERT INTO user_management.user_roles (user_id, role_id, assigned_at, assigned_by)
        VALUES (v_user_id, v_role_id, NOW(), '550e8400-e29b-41d4-a716-446655440001')
        ON CONFLICT (user_id, role_id) DO NOTHING;
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Revert the finance@maagi-demo.com user back to agency_manager
UPDATE user_management.users 
SET 
    user_type = 'agency_manager',
    updated_at = NOW()
WHERE email = 'finance@maagi-demo.com';

-- Revert the check constraint (if we want to remove finance_manager)
DO $$
BEGIN
    ALTER TABLE user_management.users 
    DROP CONSTRAINT IF EXISTS users_user_type_check;
    
    ALTER TABLE user_management.users 
    ADD CONSTRAINT users_user_type_check 
    CHECK (user_type IN ('system_admin', 'agency_admin', 'agency_manager', 'property_manager', 'agent', 'owner', 'tenant', 'renter'));
EXCEPTION
    WHEN undefined_object THEN
        NULL;
END $$;

-- +goose StatementEnd