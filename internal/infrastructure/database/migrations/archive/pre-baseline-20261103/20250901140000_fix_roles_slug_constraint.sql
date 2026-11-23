-- +goose Up
-- Update existing roles to have proper slugs based on their names
UPDATE user_management.roles SET slug = 'system_admin' WHERE name = 'System Admin' AND slug IS NULL;
UPDATE user_management.roles SET slug = 'property_manager' WHERE name = 'Property Manager' AND slug IS NULL;
UPDATE user_management.roles SET slug = 'property_owner' WHERE name = 'Property Owner' AND slug IS NULL;
UPDATE user_management.roles SET slug = 'agent' WHERE name = 'Real Estate Agent' AND slug IS NULL;
UPDATE user_management.roles SET slug = 'finance_manager' WHERE name = 'Finance Manager' AND slug IS NULL;

-- For any other roles that might exist, generate slugs programmatically
-- This handles edge cases where roles might have been created outside the above list
UPDATE user_management.roles 
SET slug = LOWER(REGEXP_REPLACE(REGEXP_REPLACE(name, '[^a-zA-Z0-9 ]', '', 'g'), '\s+', '_', 'g'))
WHERE slug IS NULL OR slug = '';

-- +goose Down
-- Note: We cannot reliably reverse slug assignments, so this down migration is minimal
-- This is generally safe since we're just populating missing data
UPDATE user_management.roles SET slug = NULL;