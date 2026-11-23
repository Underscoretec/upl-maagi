-- Migration: Fix system template flags for Go-bootstrapped templates
-- Purpose: Templates loaded by loadDefaultTemplates() in documents.go were created
--          with is_system_template=false and tenant_id=NULL due to a bug in the
--          bootstrap code (zero-value ID). This migration corrects those flags and
--          migrates them to the system tenant ID.
-- Date: 2026-03-19

-- +goose Up

-- Fix Go-bootstrapped templates: set is_system_template=true and migrate to system tenant.
-- These 11 templates have hardcoded UUIDs in cmd/api/bootstrap/modules/documents.go.
UPDATE documents_management.templates
SET is_system_template = true,
    tenant_id          = '00000000-0000-0000-0000-000000000001',
    updated_at         = NOW()
WHERE id IN (
    'ce2eef7a-0196-4608-a242-769b43eaf5bf',  -- Default Invoice Template
    'b2c3d4e5-f6a7-4b5c-9d0e-1f2a3b4c5d6e',  -- Default Owner Statement Template
    'a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d',  -- Default Lease Agreement Template
    '7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e',  -- Default Receipt Template
    '0f1e2d3c-4b5a-6978-8091-a2b3c4d5e6f7',  -- Default Letter Template
    '12345678-90ab-cdef-1234-567890abcdef',    -- Default Notice Template
    'abcdef12-3456-7890-abcd-ef1234567890',    -- Default Work Order Template
    'fedcba98-7654-3210-fedc-ba9876543210',    -- Default Inspection Template
    '9c8b7a6d-5e4f-3a2b-1c0d-efab12345678',   -- Default Report Template
    '89abcdef-0123-4567-89ab-cdef01234567',    -- Default Contract Template
    '01234567-89ab-cdef-0123-456789abcdef'     -- Default Proposal & Invoice Template
)
  AND (is_system_template = false OR tenant_id IS NULL OR tenant_id != '00000000-0000-0000-0000-000000000001');

-- +goose Down

-- Revert: restore NULL tenant_id and is_system_template=false for Go-bootstrapped templates.
-- Note: this restores the buggy state; the bootstrap code fix prevents re-creation issues.
UPDATE documents_management.templates
SET is_system_template = false,
    tenant_id          = NULL,
    updated_at         = NOW()
WHERE id IN (
    'ce2eef7a-0196-4608-a242-769b43eaf5bf',
    'b2c3d4e5-f6a7-4b5c-9d0e-1f2a3b4c5d6e',
    'a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d',
    '7a0a5a31-7c0b-4a6c-86a0-3b3f9a5c2d1e',
    '0f1e2d3c-4b5a-6978-8091-a2b3c4d5e6f7',
    '12345678-90ab-cdef-1234-567890abcdef',
    'abcdef12-3456-7890-abcd-ef1234567890',
    'fedcba98-7654-3210-fedc-ba9876543210',
    '9c8b7a6d-5e4f-3a2b-1c0d-efab12345678',
    '89abcdef-0123-4567-89ab-cdef01234567',
    '01234567-89ab-cdef-0123-456789abcdef'
);
