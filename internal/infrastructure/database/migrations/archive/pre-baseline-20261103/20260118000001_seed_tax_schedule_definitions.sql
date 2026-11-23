-- Migration: Seed tax reminder schedule definitions
-- Purpose: Insert schedule types for tax payment reminders, overdue notices, and escalations
-- Date: 2026-01-18
-- Dependencies: 20251122000001_create_scheduling_infrastructure.sql, 20251122000002_seed_schedule_definitions.sql
-- Reference: Integration with Universal Scheduler for per-agency customization

-- +goose Up

-- ============================================================================
-- Insert Tax Reminder Schedule Definitions
-- ============================================================================

-- 1. Tax Due Reminders
-- Sends reminders for upcoming tax payments (7, 3, 1 days before due)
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
    'tax_due_reminder',
    'Tax Payment Due Reminders',
    'Automated reminders for upcoming property tax payments sent to property owners before due date',
    'notification',
    'tax.payment.reminder.due',
    'tax-events',
    '0 9 * * *',  -- Daily at 9:00 AM
    '["email", "sms", "in_app"]'::jsonb,
    '{
        "reminder_days": {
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
            "default": ["email", "in_app"],
            "validation": {
                "enum": ["email", "sms", "in_app"]
            }
        },
        "include_payment_link": {
            "type": "boolean",
            "description": "Include direct payment link in notification",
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

-- 2. Tax Overdue Reminders
-- Sends reminders for overdue tax payments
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
    'tax_overdue_reminder',
    'Tax Payment Overdue Reminders',
    'Automated reminders for overdue property tax payments with penalty information',
    'notification',
    'tax.payment.reminder.overdue',
    'tax-events',
    '0 10 * * *',  -- Daily at 10:00 AM
    '["email", "sms", "in_app"]'::jsonb,
    '{
        "min_days_overdue": {
            "type": "integer",
            "description": "Minimum days overdue before sending reminder",
            "default": 1,
            "validation": {
                "min": 1,
                "max": 30
            }
        },
        "max_days_overdue": {
            "type": "integer",
            "description": "Maximum days overdue (after this, escalation takes over)",
            "default": 7,
            "validation": {
                "min": 1,
                "max": 60
            }
        },
        "time": {
            "type": "string",
            "description": "Time of day to send notifications (HH:MM format)",
            "default": "10:00"
        },
        "channels": {
            "type": "array",
            "description": "Notification channels to use",
            "default": ["email", "sms", "in_app"],
            "validation": {
                "enum": ["email", "sms", "in_app"]
            }
        },
        "include_penalty_info": {
            "type": "boolean",
            "description": "Include penalty amount information",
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

-- 3. Tax Payment Escalation
-- Handles escalation for severely overdue payments (warning, formal notice, legal action)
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
    'tax_escalation',
    'Tax Payment Escalation',
    'Escalation process for severely overdue tax payments with progressive notification levels',
    'notification',
    'tax.payment.escalation.triggered',
    'tax-events',
    '0 11 * * 1',  -- Weekly on Monday at 11:00 AM
    '["email", "sms", "in_app"]'::jsonb,
    '{
        "escalation_days": {
            "type": "array",
            "description": "Days overdue for each escalation level",
            "default": [7, 14, 30],
            "validation": {
                "min_length": 1,
                "max_length": 5
            }
        },
        "escalation_levels": {
            "type": "array",
            "description": "Escalation levels (1=warning, 2=formal notice, 3=legal warning)",
            "default": [1, 2, 3],
            "validation": {
                "enum": [1, 2, 3, 4, 5]
            }
        },
        "time": {
            "type": "string",
            "description": "Time of day to process escalations (HH:MM format)",
            "default": "11:00"
        },
        "channels": {
            "type": "array",
            "description": "Notification channels for escalation notices",
            "default": ["email", "in_app"],
            "validation": {
                "enum": ["email", "sms", "in_app"]
            }
        },
        "notify_agency": {
            "type": "boolean",
            "description": "Also notify agency staff about escalations",
            "default": true
        },
        "create_legal_proceeding": {
            "type": "boolean",
            "description": "Automatically create legal proceeding record at highest level",
            "default": false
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
-- Verification Query
-- ============================================================================

-- Comment with verification query for admins
-- SELECT schedule_type, name, category, is_active
-- FROM messaging.schedule_definitions
-- WHERE schedule_type LIKE 'tax_%'
-- ORDER BY schedule_type;

-- +goose Down

-- ============================================================================
-- Rollback: Remove tax schedule definitions
-- ============================================================================

DELETE FROM messaging.schedule_definitions
WHERE schedule_type IN (
    'tax_due_reminder',
    'tax_overdue_reminder',
    'tax_escalation'
);
