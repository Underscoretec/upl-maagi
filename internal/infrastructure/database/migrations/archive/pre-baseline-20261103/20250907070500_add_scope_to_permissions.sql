-- +goose Up
-- Add the missing scope column to permissions table
ALTER TABLE user_management.permissions 
ADD COLUMN scope VARCHAR(50) DEFAULT 'tenant';

-- Update existing permissions to have the default scope
UPDATE user_management.permissions 
SET scope = 'tenant' 
WHERE scope IS NULL;

-- Add a check constraint to ensure scope has valid values
ALTER TABLE user_management.permissions 
ADD CONSTRAINT check_permissions_scope 
CHECK (scope IN ('tenant', 'own', 'all'));

-- +goose Down
-- Remove the scope column and constraint
ALTER TABLE user_management.permissions 
DROP CONSTRAINT IF EXISTS check_permissions_scope;

ALTER TABLE user_management.permissions 
DROP COLUMN IF EXISTS scope;