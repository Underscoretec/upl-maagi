-- +goose Up
-- Migration: Add Calendar Event Support
-- Purpose: Extend scheduling infrastructure to support calendar events (interviews, viewings, deadlines, etc.)
-- Date: 2025-11-23
-- Author: Claude Code

-- ============================================================================
-- Step 1: Update category constraint to allow 'calendar_event'
-- ============================================================================

-- Drop both possible constraint names (from inline CHECK and named CONSTRAINT)
-- +goose StatementBegin
ALTER TABLE messaging.schedule_definitions
DROP CONSTRAINT IF EXISTS schedule_definitions_category_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.schedule_definitions
DROP CONSTRAINT IF EXISTS chk_schedule_definitions_category;
-- +goose StatementEnd

-- Add updated constraint
-- +goose StatementBegin
ALTER TABLE messaging.schedule_definitions
ADD CONSTRAINT chk_schedule_definitions_category
CHECK (category IN ('notification', 'financial', 'reporting', 'maintenance', 'system', 'calendar_event'));
-- +goose StatementEnd

-- ============================================================================
-- Step 2: Add Calendar Event Fields to tenant_schedules
-- ============================================================================

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS calendar_event_type VARCHAR(100);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS event_title TEXT;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS event_description TEXT;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS event_location TEXT;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS event_start_time TIMESTAMPTZ;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS event_end_time TIMESTAMPTZ;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS event_attendees JSONB DEFAULT '[]'::jsonb;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS event_reminder_minutes INTEGER DEFAULT 30;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS is_all_day BOOLEAN DEFAULT false;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS is_calendar_event BOOLEAN DEFAULT false;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS calendar_event_metadata JSONB DEFAULT '{}'::jsonb;
-- +goose StatementEnd

-- Add indexes for calendar event queries
-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_tenant_schedules_calendar_event_type
ON messaging.tenant_schedules(calendar_event_type)
WHERE is_calendar_event = true;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_tenant_schedules_event_start_time
ON messaging.tenant_schedules(event_start_time)
WHERE is_calendar_event = true;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_tenant_schedules_event_end_time
ON messaging.tenant_schedules(event_end_time)
WHERE is_calendar_event = true;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_tenant_schedules_event_date_range
ON messaging.tenant_schedules(tenant_id, event_start_time, event_end_time)
WHERE is_calendar_event = true AND deleted_at IS NULL;
-- +goose StatementEnd

-- Add comments
-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.calendar_event_type IS 'Type of calendar event (interview, viewing, deadline, follow_up, contract_signing, inspection, meeting, close_date)';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.event_title IS 'User-friendly title for the calendar event (localized in frontend)';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.event_description IS 'Detailed description of the event';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.event_location IS 'Physical or virtual location of the event';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.event_start_time IS 'Start date/time of the calendar event';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.event_end_time IS 'End date/time of the calendar event';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.event_attendees IS 'Array of attendee objects with user_id, email, name, role';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.event_reminder_minutes IS 'Minutes before event to send reminder notification';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.is_all_day IS 'Whether this is an all-day event';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.is_calendar_event IS 'Distinguishes calendar events from recurring notifications';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.calendar_event_metadata IS 'Additional metadata for calendar events (color, tags, custom fields)';
-- +goose StatementEnd

-- ============================================================================
-- Add Calendar Event Schedule Definitions
-- ============================================================================

-- Interview Event
-- +goose StatementBegin
INSERT INTO messaging.schedule_definitions (
    schedule_type,
    name,
    description,
    category,
    event_type,
    default_cron_expression,
    default_config,
    is_system_schedule,
    is_active,
    metadata
) VALUES (
    'calendar_interview',
    'Interview Event',
    'Schedule and track interviews with prospective tenants or vendors',
    'calendar_event',
    'calendar.interview.created',
    '0 0 * * *',
    '{"event_type": "interview", "default_duration_minutes": 30, "default_reminder_minutes": 30, "default_timezone": "America/New_York", "attendee_roles": ["prospect", "agent", "manager"]}'::jsonb,
    true,
    true,
    '{"color": "#3B82F6", "icon": "UserGroupIcon", "requires_location": true, "supports_virtual": true, "translationKey": "calendar.event.interview"}'::jsonb
) ON CONFLICT (schedule_type) DO NOTHING;
-- +goose StatementEnd

-- Property Viewing Event
-- +goose StatementBegin
INSERT INTO messaging.schedule_definitions (
    schedule_type,
    name,
    description,
    category,
    event_type,
    default_cron_expression,
    default_config,
    is_system_schedule,
    is_active,
    metadata
) VALUES (
    'calendar_viewing',
    'Property Viewing',
    'Schedule property viewings with prospective tenants',
    'calendar_event',
    'calendar.viewing.created',
    '0 0 * * *',
    '{"event_type": "viewing", "default_duration_minutes": 45, "default_reminder_minutes": 60, "default_timezone": "America/New_York", "attendee_roles": ["prospect", "agent"], "required_fields": ["property_id"]}'::jsonb,
    true,
    true,
    '{"color": "#10B981", "icon": "HomeIcon", "requires_location": true, "supports_virtual": false, "translationKey": "calendar.event.viewing"}'::jsonb
) ON CONFLICT (schedule_type) DO NOTHING;
-- +goose StatementEnd

-- Follow-up Event
-- +goose StatementBegin
INSERT INTO messaging.schedule_definitions (
    schedule_type,
    name,
    description,
    category,
    event_type,
    default_cron_expression,
    default_config,
    is_system_schedule,
    is_active,
    metadata
) VALUES (
    'calendar_follow_up',
    'Follow-up Task',
    'Schedule follow-up calls or meetings with prospects, tenants, or owners',
    'calendar_event',
    'calendar.follow_up.created',
    '0 0 * * *',
    '{"event_type": "follow_up", "default_duration_minutes": 15, "default_reminder_minutes": 30, "default_timezone": "America/New_York", "attendee_roles": ["agent", "manager"]}'::jsonb,
    true,
    true,
    '{"color": "#F59E0B", "icon": "PhoneIcon", "requires_location": false, "supports_virtual": true, "translationKey": "calendar.event.followUp"}'::jsonb
) ON CONFLICT (schedule_type) DO NOTHING;
-- +goose StatementEnd

-- Contract Signing Event
-- +goose StatementBegin
INSERT INTO messaging.schedule_definitions (
    schedule_type,
    name,
    description,
    category,
    event_type,
    default_cron_expression,
    default_config,
    is_system_schedule,
    is_active,
    metadata
) VALUES (
    'calendar_contract_signing',
    'Contract Signing',
    'Schedule lease or contract signing appointments',
    'calendar_event',
    'calendar.contract_signing.created',
    '0 0 * * *',
    '{"event_type": "contract_signing", "default_duration_minutes": 60, "default_reminder_minutes": 1440, "default_timezone": "America/New_York", "attendee_roles": ["tenant", "owner", "agent", "manager"], "required_fields": ["lease_id"]}'::jsonb,
    true,
    true,
    '{"color": "#8B5CF6", "icon": "DocumentTextIcon", "requires_location": true, "supports_virtual": true, "translationKey": "calendar.event.contractSigning"}'::jsonb
) ON CONFLICT (schedule_type) DO NOTHING;
-- +goose StatementEnd

-- Property Inspection Event
-- +goose StatementBegin
INSERT INTO messaging.schedule_definitions (
    schedule_type,
    name,
    description,
    category,
    event_type,
    default_cron_expression,
    default_config,
    is_system_schedule,
    is_active,
    metadata
) VALUES (
    'calendar_inspection',
    'Property Inspection',
    'Schedule routine or move-in/move-out property inspections',
    'calendar_event',
    'calendar.inspection.created',
    '0 0 * * *',
    '{"event_type": "inspection", "default_duration_minutes": 90, "default_reminder_minutes": 1440, "default_timezone": "America/New_York", "attendee_roles": ["agent", "manager", "tenant", "owner"], "required_fields": ["property_id"]}'::jsonb,
    true,
    true,
    '{"color": "#EF4444", "icon": "ClipboardDocumentCheckIcon", "requires_location": true, "supports_virtual": false, "translationKey": "calendar.event.inspection"}'::jsonb
) ON CONFLICT (schedule_type) DO NOTHING;
-- +goose StatementEnd

-- Deadline Event
-- +goose StatementBegin
INSERT INTO messaging.schedule_definitions (
    schedule_type,
    name,
    description,
    category,
    event_type,
    default_cron_expression,
    default_config,
    is_system_schedule,
    is_active,
    metadata
) VALUES (
    'calendar_deadline',
    'Deadline Reminder',
    'Track important deadlines (lease renewal, payment due, report submission)',
    'calendar_event',
    'calendar.deadline.created',
    '0 0 * * *',
    '{"event_type": "deadline", "default_duration_minutes": 0, "default_reminder_minutes": 1440, "default_timezone": "America/New_York", "is_all_day": true}'::jsonb,
    true,
    true,
    '{"color": "#DC2626", "icon": "ExclamationCircleIcon", "requires_location": false, "supports_virtual": false, "translationKey": "calendar.event.deadline"}'::jsonb
) ON CONFLICT (schedule_type) DO NOTHING;
-- +goose StatementEnd

-- Close Date Event
-- +goose StatementBegin
INSERT INTO messaging.schedule_definitions (
    schedule_type,
    name,
    description,
    category,
    event_type,
    default_cron_expression,
    default_config,
    is_system_schedule,
    is_active,
    metadata
) VALUES (
    'calendar_close_date',
    'Close Date',
    'Track property sale or lease close dates',
    'calendar_event',
    'calendar.close_date.created',
    '0 0 * * *',
    '{"event_type": "close_date", "default_duration_minutes": 120, "default_reminder_minutes": 2880, "default_timezone": "America/New_York", "attendee_roles": ["owner", "agent", "manager"], "required_fields": ["property_id"]}'::jsonb,
    true,
    true,
    '{"color": "#059669", "icon": "CheckCircleIcon", "requires_location": true, "supports_virtual": false, "translationKey": "calendar.event.closeDate"}'::jsonb
) ON CONFLICT (schedule_type) DO NOTHING;
-- +goose StatementEnd

-- General Meeting Event
-- +goose StatementBegin
INSERT INTO messaging.schedule_definitions (
    schedule_type,
    name,
    description,
    category,
    event_type,
    default_cron_expression,
    default_config,
    is_system_schedule,
    is_active,
    metadata
) VALUES (
    'calendar_meeting',
    'General Meeting',
    'Schedule team meetings, client meetings, or general appointments',
    'calendar_event',
    'calendar.meeting.created',
    '0 0 * * *',
    '{"event_type": "meeting", "default_duration_minutes": 60, "default_reminder_minutes": 30, "default_timezone": "America/New_York"}'::jsonb,
    true,
    true,
    '{"color": "#6366F1", "icon": "CalendarIcon", "requires_location": false, "supports_virtual": true, "translationKey": "calendar.event.meeting"}'::jsonb
) ON CONFLICT (schedule_type) DO NOTHING;
-- +goose StatementEnd

-- ============================================================================
-- Validation
-- ============================================================================

-- Verify calendar event fields were added
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'messaging'
        AND table_name = 'tenant_schedules'
        AND column_name = 'is_calendar_event'
    ) THEN
        RAISE EXCEPTION 'Calendar event columns were not added successfully';
    END IF;
END $$;
-- +goose StatementEnd

-- Log migration completion
-- +goose StatementBegin
DO $$
BEGIN
    RAISE NOTICE 'Calendar event support migration completed successfully';
    RAISE NOTICE 'Added 11 new columns to tenant_schedules table';
    RAISE NOTICE 'Created 4 indexes for calendar event queries';
    RAISE NOTICE 'Seeded 8 calendar event schedule definitions';
END $$;
-- +goose StatementEnd

-- +goose Down
-- Remove calendar event schedule definitions
-- +goose StatementBegin
DELETE FROM messaging.schedule_definitions WHERE category = 'calendar_event';
-- +goose StatementEnd

-- Restore original category constraint
-- Drop both possible constraint names
-- +goose StatementBegin
ALTER TABLE messaging.schedule_definitions
DROP CONSTRAINT IF EXISTS schedule_definitions_category_check;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.schedule_definitions
DROP CONSTRAINT IF EXISTS chk_schedule_definitions_category;
-- +goose StatementEnd

-- Add original constraint back
-- +goose StatementBegin
ALTER TABLE messaging.schedule_definitions
ADD CONSTRAINT chk_schedule_definitions_category
CHECK (category IN ('notification', 'financial', 'reporting', 'maintenance', 'system'));
-- +goose StatementEnd

-- Remove indexes
-- +goose StatementBegin
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_event_date_range;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_event_end_time;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_event_start_time;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_calendar_event_type;
-- +goose StatementEnd

-- Remove columns
-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS calendar_event_metadata;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS is_calendar_event;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS is_all_day;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS event_reminder_minutes;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS event_attendees;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS event_end_time;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS event_start_time;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS event_location;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS event_description;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS event_title;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS calendar_event_type;
-- +goose StatementEnd
