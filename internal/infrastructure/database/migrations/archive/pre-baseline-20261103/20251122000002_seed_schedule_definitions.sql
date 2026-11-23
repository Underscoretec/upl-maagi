-- Migration: Seed predefined schedule definitions
-- Purpose: Insert system schedule types for notifications and financial operations
-- Date: 2025-11-22
-- Dependencies: 20251122000001_create_scheduling_infrastructure.sql
-- Reference: docs/implementation/agency/settings/REVISED_IMPLEMENTATION_PLAN.md

-- +goose Up

-- ============================================================================
-- Insert Notification Schedule Definitions
-- ============================================================================

-- 1. Rent Payment Reminders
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
    'rent_reminder',
    'Rent Payment Reminders',
    'Automated rent payment reminder notifications sent to renters before payment due date',
    'notification',
    'schedule.rent_reminder.triggered',
    'notification-events',
    '0 9 * * *',  -- Daily at 9:00 AM (refined by days_before config)
    '["email", "sms", "whatsapp"]'::jsonb,
    '{
        "days_before": {
            "type": "array",
            "description": "Days before due date to send reminders",
            "default": [7, 3, 1],
            "validation": {
                "min": 1,
                "max": 30
            }
        },
        "time": {
            "type": "string",
            "description": "Time of day to send notifications (HH:MM format)",
            "default": "09:00",
            "validation": {
                "pattern": "^([0-1][0-9]|2[0-3]):[0-5][0-9]$"
            }
        },
        "channels": {
            "type": "array",
            "description": "Notification channels to use",
            "default": ["email"],
            "validation": {
                "enum": ["email", "sms", "whatsapp"]
            }
        },
        "template_id": {
            "type": "string",
            "description": "Message template UUID",
            "default": null,
            "required": false
        }
    }'::jsonb,
    true,
    true
) ON CONFLICT (schedule_type) DO NOTHING;

-- 2. Lease Expiry Notices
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
    'lease_expiry_notice',
    'Lease Expiry Notices',
    'Notifications sent to renters and owners before lease expiration',
    'notification',
    'schedule.lease_expiry_notice.triggered',
    'notification-events',
    '0 9 * * *',  -- Daily at 9:00 AM
    '["email", "sms", "whatsapp"]'::jsonb,
    '{
        "days_before": {
            "type": "array",
            "description": "Days before lease expiry to send notices",
            "default": [90, 60, 30, 14, 7],
            "validation": {
                "min": 1,
                "max": 180
            }
        },
        "time": {
            "type": "string",
            "description": "Time of day to send notifications (HH:MM format)",
            "default": "09:00"
        },
        "channels": {
            "type": "array",
            "description": "Notification channels to use",
            "default": ["email"]
        },
        "include_owners": {
            "type": "boolean",
            "description": "Also notify property owners",
            "default": true
        },
        "template_id": {
            "type": "string",
            "description": "Message template UUID",
            "default": null,
            "required": false
        }
    }'::jsonb,
    true,
    true
) ON CONFLICT (schedule_type) DO NOTHING;

-- 3. Payment Confirmation Notifications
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
    'payment_confirmation',
    'Payment Confirmation Notifications',
    'Automated payment confirmation notifications sent after successful payment processing',
    'notification',
    'schedule.payment_confirmation.triggered',
    'notification-events',
    '*/15 * * * *',  -- Every 15 minutes (check for new payments)
    '["email", "sms"]'::jsonb,
    '{
        "channels": {
            "type": "array",
            "description": "Notification channels to use",
            "default": ["email"],
            "validation": {
                "enum": ["email", "sms"]
            }
        },
        "include_receipt": {
            "type": "boolean",
            "description": "Include payment receipt PDF",
            "default": true
        },
        "template_id": {
            "type": "string",
            "description": "Message template UUID",
            "default": null,
            "required": false
        }
    }'::jsonb,
    true,
    true
) ON CONFLICT (schedule_type) DO NOTHING;

-- 4. Maintenance Update Notifications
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
    'maintenance_update',
    'Maintenance Update Notifications',
    'Notifications about maintenance request status updates',
    'notification',
    'schedule.maintenance_update.triggered',
    'notification-events',
    '*/30 * * * *',  -- Every 30 minutes
    '["email", "sms", "whatsapp"]'::jsonb,
    '{
        "channels": {
            "type": "array",
            "description": "Notification channels to use",
            "default": ["email"]
        },
        "status_changes": {
            "type": "array",
            "description": "Which status changes to notify about",
            "default": ["assigned", "in_progress", "completed"],
            "validation": {
                "enum": ["submitted", "assigned", "in_progress", "on_hold", "completed", "cancelled"]
            }
        },
        "template_id": {
            "type": "string",
            "description": "Message template UUID",
            "default": null,
            "required": false
        }
    }'::jsonb,
    true,
    true
) ON CONFLICT (schedule_type) DO NOTHING;

-- ============================================================================
-- Insert Financial Schedule Definitions
-- ============================================================================

-- 5. Recurring Invoice Generation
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
    'invoice_generation',
    'Recurring Invoice Generation',
    'Automated recurring invoice generation based on schedule configuration (migrated from legacy system)',
    'financial',
    'schedule.invoice_generation.triggered',
    'financial-events',
    NULL,  -- Dynamic based on frequency
    '[]'::jsonb,  -- Not channel-based
    '{
        "frequency": {
            "type": "string",
            "description": "Recurrence frequency",
            "default": "monthly",
            "validation": {
                "enum": ["weekly", "biweekly", "monthly", "quarterly", "semiannual", "annually"]
            }
        },
        "interval": {
            "type": "integer",
            "description": "Every X frequencies (e.g., every 2 months)",
            "default": 1,
            "validation": {
                "min": 1,
                "max": 12
            }
        },
        "start_date": {
            "type": "date",
            "description": "Schedule start date",
            "required": true
        },
        "end_date": {
            "type": "date",
            "description": "Schedule end date (null = unlimited)",
            "default": null,
            "required": false
        },
        "max_occurrences": {
            "type": "integer",
            "description": "Maximum number of invoices to generate (null = unlimited)",
            "default": null,
            "required": false
        },
        "invoice_config": {
            "type": "object",
            "description": "Invoice-specific configuration (client, items, tax, etc.)",
            "required": true
        }
    }'::jsonb,
    true,
    true
) ON CONFLICT (schedule_type) DO NOTHING;

-- ============================================================================
-- Insert Reporting Schedule Definitions
-- ============================================================================

-- 6. Monthly Financial Reports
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
    'monthly_financial_report',
    'Monthly Financial Reports',
    'Automated monthly financial report generation and distribution',
    'reporting',
    'schedule.monthly_financial_report.triggered',
    'reporting-events',
    '0 9 1 * *',  -- First day of month at 9:00 AM
    '["email"]'::jsonb,
    '{
        "report_types": {
            "type": "array",
            "description": "Types of reports to generate",
            "default": ["income_statement", "balance_sheet"],
            "validation": {
                "enum": ["income_statement", "balance_sheet", "cash_flow", "rent_roll"]
            }
        },
        "recipients": {
            "type": "array",
            "description": "Email addresses to send reports to",
            "default": [],
            "required": true
        },
        "format": {
            "type": "string",
            "description": "Report format",
            "default": "pdf",
            "validation": {
                "enum": ["pdf", "excel", "both"]
            }
        }
    }'::jsonb,
    true,
    true
) ON CONFLICT (schedule_type) DO NOTHING;

-- ============================================================================
-- Verification Query
-- ============================================================================

-- Comment with verification query for admins
-- SELECT schedule_type, name, category, is_active
-- FROM messaging.schedule_definitions
-- ORDER BY category, schedule_type;

-- +goose Down

-- ============================================================================
-- Rollback: Remove seeded schedule definitions
-- ============================================================================

DELETE FROM messaging.schedule_definitions
WHERE schedule_type IN (
    'rent_reminder',
    'lease_expiry_notice',
    'payment_confirmation',
    'maintenance_update',
    'invoice_generation',
    'monthly_financial_report'
);
