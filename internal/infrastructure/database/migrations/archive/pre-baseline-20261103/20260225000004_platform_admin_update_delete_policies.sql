-- Migration: Add UPDATE and DELETE RLS policies for platform admins on tenant.organizations
-- Purpose: Platform admins need to update (deactivate) and delete tenants across tenant boundaries.
--          Migration 20260225000003 only added SELECT. This adds UPDATE and DELETE.
-- Date: 2026-02-21
-- Fixes: DELETE /api/v1/tenants/{id} returning 500 "violates row-level security policy"

-- +goose Up

-- UPDATE: allows platform admin to update any tenant (e.g. deactivate)
DROP POLICY IF EXISTS platform_admin_update ON tenant.organizations;
CREATE POLICY platform_admin_update ON tenant.organizations
    FOR UPDATE USING (tenant.is_platform_admin())
    WITH CHECK (tenant.is_platform_admin());

-- DELETE: allows platform admin to hard-delete any tenant (if ever needed)
DROP POLICY IF EXISTS platform_admin_delete ON tenant.organizations;
CREATE POLICY platform_admin_delete ON tenant.organizations
    FOR DELETE USING (tenant.is_platform_admin());

-- +goose Down

DROP POLICY IF EXISTS platform_admin_update ON tenant.organizations;
DROP POLICY IF EXISTS platform_admin_delete ON tenant.organizations;
