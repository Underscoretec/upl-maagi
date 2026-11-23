-- +goose Up
-- Migration: Seed the well-known non-login system user (domain.SystemUserID).
-- Purpose: SystemUserID is the actor stamped on records created by background/system
--   processes (owner-statement schedule provisioner, payment/receipt system postings,
--   import pending-drain loop). Historically the SystemUserID constant held the system
--   TENANT's UUID (00000000-…-001), so it pointed at a user row that never existed —
--   any FK-constrained `created_by = SystemUserID` insert failed 23503. Observed as:
--   messaging.tenant_schedules violates fk_tenant_schedules_created_by, so the
--   owner-statement provisioner could never create a schedule for ANY tenant at startup.
--   The constant is now de-conflated to 00000000-…-00f1; this seeds that user.
-- Date: 2026-10-25
--
-- Non-login by construction: status='inactive' (login denies on the user-status check)
-- AND an unusable password_hash ('!' is never a valid bcrypt hash, so VerifyPassword is
-- always false). The user belongs to the system tenant (SystemTenantID). No
-- tenant_memberships row — created_by is a pure audit FK; memberships only gate
-- login/tenant-switching, which this actor never does.
--
-- Idempotent; migration_role-runnable (plain DML into user_management.users; the role
-- has INSERT and bypasses RLS). Guards against both the PK and the
-- (email, tenant_id) unique index.
INSERT INTO user_management.users (
    id, tenant_id, email, password_hash, first_name, last_name, status, preferred_language
)
SELECT
    '00000000-0000-0000-0000-0000000000f1',
    '00000000-0000-0000-0000-000000000001',
    'system@maagi.internal',
    '!',
    'System',
    'Account',
    'inactive',
    'en'
WHERE NOT EXISTS (
    SELECT 1 FROM user_management.users
    WHERE id = '00000000-0000-0000-0000-0000000000f1'
       OR (email = 'system@maagi.internal'
           AND tenant_id = '00000000-0000-0000-0000-000000000001')
);

-- +goose Down
DELETE FROM user_management.users
WHERE id = '00000000-0000-0000-0000-0000000000f1';
