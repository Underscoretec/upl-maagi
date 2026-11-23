-- Migration: Seed batch document generation schedule definitions
-- Purpose: Insert schedule types for monthly owner statements and monthly rental invoices
-- Date: 2026-02-21
-- Dependencies: 20251122000001_create_scheduling_infrastructure.sql, 20251122000002_seed_schedule_definitions.sql
-- Reference: Phase 4 of contextual document generation - scheduled batch generation

-- +goose Up

-- ============================================================================
-- Insert Batch Document Generation Schedule Definitions
-- ============================================================================

-- 1. Monthly Owner Statements
-- Generates an owner account statement for every active owner in the tenant
INSERT INTO messaging.schedule_definitions (
    schedule_type,
    name,
    description,
    category,
    event_type,
    event_stream,
    default_cron_expression,
    available_channels,
    configurable_fields,
    is_system_schedule,
    is_active
) VALUES (
    'monthly_owner_statements',
    'Monthly Owner Statements',
    'Generates account statements for all active property owners at the end of each billing period',
    'financial',
    'schedule.monthly_owner_statements.triggered',
    'financial-events',
    '0 8 1 * *',  -- 1st of each month at 8:00 AM
    '["document"]'::jsonb,
    '{
        "language": {
            "type": "string",
            "description": "Language for generated documents (en or fr)",
            "default": "fr",
            "validation": {
                "enum": ["en", "fr"]
            }
        },
        "period": {
            "type": "string",
            "description": "Billing period in YYYY-MM format. Defaults to previous month if omitted.",
            "default": null,
            "required": false,
            "validation": {
                "pattern": "^[0-9]{4}-[0-9]{2}$"
            }
        }
    }'::jsonb,
    false,
    true
) ON CONFLICT (schedule_type) DO NOTHING;

-- 2. Monthly Rental Invoices
-- Generates a rental invoice (Avis d'Echeance) for every active lease in the tenant
INSERT INTO messaging.schedule_definitions (
    schedule_type,
    name,
    description,
    category,
    event_type,
    event_stream,
    default_cron_expression,
    available_channels,
    configurable_fields,
    is_system_schedule,
    is_active
) VALUES (
    'monthly_rental_invoices',
    'Monthly Rental Invoices',
    'Generates rental invoices (Avis d''Echeance) for all active leases at the beginning of each billing period',
    'financial',
    'schedule.monthly_rental_invoices.triggered',
    'financial-events',
    '0 8 1 * *',  -- 1st of each month at 8:00 AM
    '["document"]'::jsonb,
    '{
        "language": {
            "type": "string",
            "description": "Language for generated documents (en or fr)",
            "default": "fr",
            "validation": {
                "enum": ["en", "fr"]
            }
        },
        "period": {
            "type": "string",
            "description": "Billing period in YYYY-MM format. Defaults to previous month if omitted.",
            "default": null,
            "required": false,
            "validation": {
                "pattern": "^[0-9]{4}-[0-9]{2}$"
            }
        }
    }'::jsonb,
    false,
    true
) ON CONFLICT (schedule_type) DO NOTHING;

-- ============================================================================
-- Verification Query
-- ============================================================================

-- Comment with verification query for admins
-- SELECT schedule_type, name, category, is_active
-- FROM messaging.schedule_definitions
-- WHERE schedule_type LIKE 'monthly_%'
-- ORDER BY schedule_type;

-- +goose Down

-- ============================================================================
-- Rollback: Remove batch document generation schedule definitions
-- ============================================================================

DELETE FROM messaging.schedule_definitions
WHERE schedule_type IN (
    'monthly_owner_statements',
    'monthly_rental_invoices'
);
