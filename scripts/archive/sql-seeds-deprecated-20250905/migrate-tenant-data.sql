-- Migration script to move tenant data from public schema to tenant schema
-- This script should be run manually after the schema is created

-- Check if data exists in public.tenants
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables 
               WHERE table_schema = 'public' 
               AND table_name = 'tenants') THEN
        
        -- Copy data from public.tenants to tenant.tenants if not already migrated
        INSERT INTO tenant.tenants (
            id, created_at, updated_at, created_by, updated_by, tenant_id, version,
            name, domain, status, subscription, onboarding_state, settings, 
            company_info, billing_info
        )
        SELECT 
            id, created_at, updated_at, created_by, updated_by, tenant_id, version,
            name, domain, 
            CASE 
                WHEN status::text = 'active' THEN 'active'::tenant.tenant_status
                WHEN status::text = 'suspended' THEN 'suspended'::tenant.tenant_status
                WHEN status::text = 'inactive' THEN 'inactive'::tenant.tenant_status
                WHEN status::text = 'onboarding' THEN 'onboarding'::tenant.tenant_status
                WHEN status::text = 'trial' THEN 'trial'::tenant.tenant_status
                ELSE 'active'::tenant.tenant_status
            END as status,
            subscription, onboarding_state, settings, company_info, billing_info
        FROM public.tenants
        ON CONFLICT (id) DO NOTHING;
        
        RAISE NOTICE 'Migrated % rows from public.tenants to tenant.tenants', 
                     (SELECT COUNT(*) FROM public.tenants);
        
        -- Optional: Drop the old table after successful migration
        -- Uncomment the following line only after verifying the migration
        -- DROP TABLE IF EXISTS public.tenants CASCADE;
        
    ELSE
        RAISE NOTICE 'No public.tenants table found, skipping migration';
    END IF;
END $$;

-- Verify the migration
SELECT 'Tenants in tenant schema:', COUNT(*) FROM tenant.tenants;