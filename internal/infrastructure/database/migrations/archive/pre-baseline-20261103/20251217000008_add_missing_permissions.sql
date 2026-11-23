-- +goose Up
-- +goose StatementBegin
-- Add missing permissions that are referenced in role templates but don't exist in the database
-- These permissions are required for the role provisioning to work correctly

-- Helper function to add permissions if they don't exist
DO $$
DECLARE
    perm_slugs TEXT[] := ARRAY[
        -- Analytics permissions
        'analytics:read',
        'analytics:read:own',
        'analytics:read:team',
        'analytics:read:finance',
        'analytics:*:own',
        'analytics:*:office',
        'analytics:*:region',

        -- API permissions
        'api:read',
        'api:read:own',

        -- Applications permissions
        'applications:read',
        'applications:process',
        'applications:*:own',

        -- Amenities permissions
        'amenities:book',
        'amenities:manage:bookings',

        -- Commissions permissions
        'commissions:read',
        'commissions:read:own',
        'commissions:read:team',
        'commissions:read:office',
        'commissions:calculate',
        'commissions:*:region',

        -- Dashboards permissions
        'dashboards:*:region',

        -- Documents additional permissions
        'documents:read:own',
        'documents:verify',
        'documents:*:own',

        -- Financial additional permissions
        'financial:read:own',
        'financial:write',
        'financial:audit',
        'financial:*:own',
        'financial:*:office',
        'financial:*:region',

        -- Forecasting permissions
        'forecasting:read:own',

        -- Invoices permissions
        'invoices:read',
        'invoices:read:own',
        'invoices:create:own',
        'invoices:approve',
        'invoices:*:own',
        'invoices:*:office',
        'invoices:*:region',

        -- Lease permissions
        'lease:read:own',
        'lease:renew',
        'lease:*:own',

        -- Listings additional permissions
        'listings:read:own',
        'listings:read:team',
        'listings:write',
        'listings:publish',
        'listings:approve',
        'listings:assign:team',
        'listings:*:own',
        'listings:*:office',
        'listings:*:region',

        -- Maintenance additional permissions
        'maintenance:read:own',
        'maintenance:read:assigned',
        'maintenance:write',
        'maintenance:assign',
        'maintenance:approve',
        'maintenance:schedule',
        'maintenance:complete',
        'maintenance:update:assigned',
        'maintenance:*:own',

        -- Market data permissions
        'market_data:access',

        -- Messages permissions
        'messages:send',
        'messages:read:assigned',
        'messages:*:own',
        'messages:*:clients',
        'messages:*:vendors',
        'messages:*:assigned',

        -- Payments permissions
        'payments:read:own',
        'payments:make',
        'payments:process',
        'payments:schedule',
        'payments:*:own',

        -- Properties additional permissions
        'properties:read:own',
        'properties:read:team',
        'properties:read:assigned',
        'properties:write',
        'properties:write:assigned',
        'properties:update:own',
        'properties:audit',
        'properties:*:assigned',
        'properties:*:office',
        'properties:*:region',

        -- Property (rental context)
        'property:read:rented',

        -- Prospects permissions
        'prospects:read',
        'prospects:write',
        'prospects:*:own',

        -- Reports additional permissions
        'reports:read:own',
        'reports:read:team',
        'reports:generate',
        'reports:generate:own',
        'reports:generate:maintenance',
        'reports:*:own',
        'reports:*:office',
        'reports:*:finance',
        'reports:*:compliance',
        'reports:*:region',

        -- Roles additional permissions
        'roles:assign',
        'roles:assign:office',
        'roles:assign:region',

        -- Settings permissions
        'settings:read',
        'settings:write',
        'settings:write:region',

        -- Training permissions
        'training:access',

        -- Users additional permissions
        'users:write',
        'users:write:office',
        'users:read:team',
        'users:read:office',
        'users:audit',
        'users:manage:region',
        'users:coach:team',
        'users:coach:junior',

        -- Vendors permissions
        'vendors:read',
        'vendors:write',
        'vendors:assign',

        -- Viewings permissions
        'viewings:read',
        'viewings:schedule',
        'viewings:*:own',

        -- Work orders permissions
        'workorders:create',
        'workorders:read',
        'workorders:update'
    ];
    perm_slug TEXT;
    perm_name TEXT;
    perm_desc TEXT;
    perm_category TEXT;
BEGIN
    FOREACH perm_slug IN ARRAY perm_slugs
    LOOP
        -- Generate name from slug (capitalize and replace : with space)
        perm_name := initcap(replace(replace(perm_slug, ':', ' '), '_', ' '));

        -- Generate description
        perm_desc := 'Permission to ' || replace(replace(perm_slug, ':', ' '), '_', ' ');

        -- Determine category from slug prefix
        perm_category := split_part(perm_slug, ':', 1);

        -- Insert if not exists
        INSERT INTO user_management.permissions (id, slug, name, description, category, created_at, updated_at)
        VALUES (
            gen_random_uuid(),
            perm_slug,
            perm_name,
            perm_desc,
            perm_category,
            NOW(),
            NOW()
        )
        ON CONFLICT (slug) DO NOTHING;
    END LOOP;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Note: We don't delete permissions on rollback as they may be in use
-- This is intentional to prevent data loss
-- +goose StatementEnd
