-- Migration: Create messaging domain tables for Communication Center
-- Purpose: Enable conversations, announcements, and message templates for agency communication
-- Date: 2025-12-02
-- Pattern: DDD Aggregate tables with tenant isolation
-- Reference: docs/implementation/agency/communication/IMPLEMENTATION_PLAN.md

-- +goose Up

-- ============================================================================
-- 1. Conversations Table (Aggregate Root)
-- ============================================================================

CREATE TABLE IF NOT EXISTS messaging.conversations (
    -- Primary key and tenant isolation
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,

    -- Conversation metadata
    subject VARCHAR(500),
    type VARCHAR(20) NOT NULL DEFAULT 'direct' CHECK (type IN ('direct', 'group', 'support')),
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived', 'closed')),

    -- Optional context linking (property, maintenance request, lease, etc.)
    property_id UUID,
    context_type VARCHAR(50),  -- 'maintenance_request', 'lease', 'payment', 'inspection'
    context_id UUID,

    -- Tracking
    last_message_at TIMESTAMP WITH TIME ZONE,
    message_count INTEGER NOT NULL DEFAULT 0,

    -- Metadata
    metadata JSONB DEFAULT '{}',

    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER NOT NULL DEFAULT 1,

    -- Foreign key constraints
    CONSTRAINT fk_conversations_tenant
        FOREIGN KEY (tenant_id)
        REFERENCES tenant.organizations(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_conversations_property
        FOREIGN KEY (property_id)
        REFERENCES property.properties(id)
        ON DELETE SET NULL,

    CONSTRAINT fk_conversations_created_by
        FOREIGN KEY (created_by)
        REFERENCES user_management.users(id)
        ON DELETE RESTRICT
);

-- Indexes for conversations
CREATE INDEX IF NOT EXISTS idx_conversations_tenant_id
    ON messaging.conversations(tenant_id);

CREATE INDEX IF NOT EXISTS idx_conversations_status
    ON messaging.conversations(status)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_conversations_property_id
    ON messaging.conversations(property_id)
    WHERE property_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_conversations_context
    ON messaging.conversations(context_type, context_id)
    WHERE context_type IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_conversations_last_message
    ON messaging.conversations(tenant_id, last_message_at DESC)
    WHERE deleted_at IS NULL AND status = 'active';

CREATE INDEX IF NOT EXISTS idx_conversations_deleted_at
    ON messaging.conversations(deleted_at)
    WHERE deleted_at IS NOT NULL;

-- ============================================================================
-- 2. Conversation Participants Table (Entity)
-- ============================================================================

CREATE TABLE IF NOT EXISTS messaging.conversation_participants (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- References
    conversation_id UUID NOT NULL,
    user_id UUID NOT NULL,

    -- Participant details
    participant_type VARCHAR(20) NOT NULL DEFAULT 'member' CHECK (participant_type IN ('renter', 'owner', 'staff', 'system')),
    role VARCHAR(20) NOT NULL DEFAULT 'member' CHECK (role IN ('member', 'admin')),

    -- Status tracking
    last_read_at TIMESTAMP WITH TIME ZONE,
    is_muted BOOLEAN NOT NULL DEFAULT false,
    unread_count INTEGER NOT NULL DEFAULT 0,

    -- Audit fields
    joined_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    left_at TIMESTAMP WITH TIME ZONE,

    -- Foreign key constraints
    CONSTRAINT fk_participants_conversation
        FOREIGN KEY (conversation_id)
        REFERENCES messaging.conversations(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_participants_user
        FOREIGN KEY (user_id)
        REFERENCES user_management.users(id)
        ON DELETE CASCADE,

    -- Unique constraint: one user per conversation
    CONSTRAINT uq_participant_conversation_user
        UNIQUE (conversation_id, user_id)
);

-- Indexes for participants
CREATE INDEX IF NOT EXISTS idx_participants_conversation_id
    ON messaging.conversation_participants(conversation_id);

CREATE INDEX IF NOT EXISTS idx_participants_user_id
    ON messaging.conversation_participants(user_id);

CREATE INDEX IF NOT EXISTS idx_participants_unread
    ON messaging.conversation_participants(user_id, unread_count)
    WHERE unread_count > 0 AND left_at IS NULL;

-- ============================================================================
-- 3. Messages Table (Entity)
-- ============================================================================

CREATE TABLE IF NOT EXISTS messaging.messages (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- References
    conversation_id UUID NOT NULL,
    sender_id UUID,  -- NULL for system messages

    -- Message content
    sender_type VARCHAR(20) NOT NULL DEFAULT 'user' CHECK (sender_type IN ('user', 'system')),
    content TEXT NOT NULL,
    content_type VARCHAR(20) NOT NULL DEFAULT 'text' CHECK (content_type IN ('text', 'html', 'template')),

    -- Attachments and metadata
    attachments JSONB DEFAULT '[]',
    metadata JSONB DEFAULT '{}',

    -- Status
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    deleted_at TIMESTAMP WITH TIME ZONE,

    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- Foreign key constraints
    CONSTRAINT fk_messages_conversation
        FOREIGN KEY (conversation_id)
        REFERENCES messaging.conversations(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_messages_sender
        FOREIGN KEY (sender_id)
        REFERENCES user_management.users(id)
        ON DELETE SET NULL
);

-- Indexes for messages
CREATE INDEX IF NOT EXISTS idx_messages_conversation_id
    ON messaging.messages(conversation_id);

CREATE INDEX IF NOT EXISTS idx_messages_conversation_created
    ON messaging.messages(conversation_id, created_at DESC)
    WHERE is_deleted = false;

CREATE INDEX IF NOT EXISTS idx_messages_sender_id
    ON messaging.messages(sender_id)
    WHERE sender_id IS NOT NULL;

-- ============================================================================
-- 4. Announcements Table (Aggregate Root)
-- ============================================================================

CREATE TABLE IF NOT EXISTS messaging.announcements (
    -- Primary key and tenant isolation
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,

    -- Announcement content
    title VARCHAR(500) NOT NULL,
    content TEXT NOT NULL,
    priority VARCHAR(20) NOT NULL DEFAULT 'normal' CHECK (priority IN ('normal', 'important', 'urgent')),
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'scheduled', 'published', 'expired', 'cancelled')),

    -- Targeting
    target_audience JSONB NOT NULL DEFAULT '{"type": "all"}',
    delivery_channels JSONB NOT NULL DEFAULT '["in_app"]',

    -- Scheduling
    scheduled_at TIMESTAMP WITH TIME ZONE,
    published_at TIMESTAMP WITH TIME ZONE,
    expires_at TIMESTAMP WITH TIME ZONE,

    -- Metrics
    view_count INTEGER NOT NULL DEFAULT 0,
    acknowledgment_count INTEGER NOT NULL DEFAULT 0,
    requires_acknowledgment BOOLEAN NOT NULL DEFAULT false,

    -- Metadata
    metadata JSONB DEFAULT '{}',

    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER NOT NULL DEFAULT 1,

    -- Foreign key constraints
    CONSTRAINT fk_announcements_tenant
        FOREIGN KEY (tenant_id)
        REFERENCES tenant.organizations(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_announcements_created_by
        FOREIGN KEY (created_by)
        REFERENCES user_management.users(id)
        ON DELETE RESTRICT
);

-- Indexes for announcements
CREATE INDEX IF NOT EXISTS idx_announcements_tenant_id
    ON messaging.announcements(tenant_id);

CREATE INDEX IF NOT EXISTS idx_announcements_status
    ON messaging.announcements(status)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_announcements_scheduled
    ON messaging.announcements(scheduled_at)
    WHERE status = 'scheduled' AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_announcements_published
    ON messaging.announcements(tenant_id, published_at DESC)
    WHERE status = 'published' AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_announcements_deleted_at
    ON messaging.announcements(deleted_at)
    WHERE deleted_at IS NOT NULL;

-- ============================================================================
-- 5. Announcement Acknowledgments Table (Entity)
-- ============================================================================

CREATE TABLE IF NOT EXISTS messaging.announcement_acknowledgments (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- References
    announcement_id UUID NOT NULL,
    user_id UUID NOT NULL,

    -- Acknowledgment details
    acknowledged_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    channel VARCHAR(20) NOT NULL DEFAULT 'in_app' CHECK (channel IN ('in_app', 'email', 'sms')),

    -- Metadata
    metadata JSONB DEFAULT '{}',

    -- Foreign key constraints
    CONSTRAINT fk_acknowledgments_announcement
        FOREIGN KEY (announcement_id)
        REFERENCES messaging.announcements(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_acknowledgments_user
        FOREIGN KEY (user_id)
        REFERENCES user_management.users(id)
        ON DELETE CASCADE,

    -- Unique constraint: one acknowledgment per user per announcement
    CONSTRAINT uq_acknowledgment_announcement_user
        UNIQUE (announcement_id, user_id)
);

-- Indexes for acknowledgments
CREATE INDEX IF NOT EXISTS idx_acknowledgments_announcement_id
    ON messaging.announcement_acknowledgments(announcement_id);

CREATE INDEX IF NOT EXISTS idx_acknowledgments_user_id
    ON messaging.announcement_acknowledgments(user_id);

-- ============================================================================
-- 6. Message Templates Table (Aggregate Root)
-- ============================================================================

CREATE TABLE IF NOT EXISTS messaging.message_templates (
    -- Primary key and tenant isolation
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,

    -- Template metadata
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(100) NOT NULL,
    category VARCHAR(50) NOT NULL CHECK (category IN ('welcome', 'payment_reminder', 'maintenance', 'lease', 'general', 'marketing', 'emergency')),
    description TEXT,

    -- Template content
    subject VARCHAR(500),
    content TEXT NOT NULL,
    content_type VARCHAR(20) NOT NULL DEFAULT 'text' CHECK (content_type IN ('text', 'html', 'markdown')),

    -- Variables
    variables JSONB DEFAULT '[]',

    -- Status
    is_active BOOLEAN NOT NULL DEFAULT true,
    is_system BOOLEAN NOT NULL DEFAULT false,
    usage_count INTEGER NOT NULL DEFAULT 0,

    -- Metadata
    tags JSONB DEFAULT '[]',
    metadata JSONB DEFAULT '{}',

    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER NOT NULL DEFAULT 1,

    -- Foreign key constraints
    CONSTRAINT fk_templates_tenant
        FOREIGN KEY (tenant_id)
        REFERENCES tenant.organizations(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_templates_created_by
        FOREIGN KEY (created_by)
        REFERENCES user_management.users(id)
        ON DELETE RESTRICT,

    -- Unique constraint: slug must be unique per tenant
    CONSTRAINT uq_template_tenant_slug
        UNIQUE (tenant_id, slug)
);

-- Indexes for templates
CREATE INDEX IF NOT EXISTS idx_templates_tenant_id
    ON messaging.message_templates(tenant_id);

CREATE INDEX IF NOT EXISTS idx_templates_category
    ON messaging.message_templates(category)
    WHERE deleted_at IS NULL AND is_active = true;

CREATE INDEX IF NOT EXISTS idx_templates_slug
    ON messaging.message_templates(tenant_id, slug)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_templates_active
    ON messaging.message_templates(tenant_id, is_active)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_templates_deleted_at
    ON messaging.message_templates(deleted_at)
    WHERE deleted_at IS NOT NULL;

-- ============================================================================
-- 7. Updated At Triggers (reuse existing function from scheduling migration)
-- ============================================================================

-- Trigger for conversations
DROP TRIGGER IF EXISTS trigger_conversations_updated_at ON messaging.conversations;
CREATE TRIGGER trigger_conversations_updated_at
    BEFORE UPDATE ON messaging.conversations
    FOR EACH ROW
    EXECUTE FUNCTION messaging.update_updated_at_column();

-- Trigger for messages
DROP TRIGGER IF EXISTS trigger_messages_updated_at ON messaging.messages;
CREATE TRIGGER trigger_messages_updated_at
    BEFORE UPDATE ON messaging.messages
    FOR EACH ROW
    EXECUTE FUNCTION messaging.update_updated_at_column();

-- Trigger for announcements
DROP TRIGGER IF EXISTS trigger_announcements_updated_at ON messaging.announcements;
CREATE TRIGGER trigger_announcements_updated_at
    BEFORE UPDATE ON messaging.announcements
    FOR EACH ROW
    EXECUTE FUNCTION messaging.update_updated_at_column();

-- Trigger for templates
DROP TRIGGER IF EXISTS trigger_templates_updated_at ON messaging.message_templates;
CREATE TRIGGER trigger_templates_updated_at
    BEFORE UPDATE ON messaging.message_templates
    FOR EACH ROW
    EXECUTE FUNCTION messaging.update_updated_at_column();

-- ============================================================================
-- 8. Table Comments
-- ============================================================================

COMMENT ON TABLE messaging.conversations IS
    'Conversations between users (direct, group, or support). Aggregate root for messaging.';

COMMENT ON TABLE messaging.conversation_participants IS
    'Participants in a conversation with their role and read status.';

COMMENT ON TABLE messaging.messages IS
    'Individual messages within a conversation.';

COMMENT ON TABLE messaging.announcements IS
    'Broadcast announcements from agency to targeted audience. Aggregate root.';

COMMENT ON TABLE messaging.announcement_acknowledgments IS
    'User acknowledgments of announcements that require confirmation.';

COMMENT ON TABLE messaging.message_templates IS
    'Reusable message templates with variable substitution. Aggregate root.';

-- +goose Down

-- Drop triggers
DROP TRIGGER IF EXISTS trigger_templates_updated_at ON messaging.message_templates;
DROP TRIGGER IF EXISTS trigger_announcements_updated_at ON messaging.announcements;
DROP TRIGGER IF EXISTS trigger_messages_updated_at ON messaging.messages;
DROP TRIGGER IF EXISTS trigger_conversations_updated_at ON messaging.conversations;

-- Drop tables in reverse order (respect foreign keys)
DROP TABLE IF EXISTS messaging.message_templates;
DROP TABLE IF EXISTS messaging.announcement_acknowledgments;
DROP TABLE IF EXISTS messaging.announcements;
DROP TABLE IF EXISTS messaging.messages;
DROP TABLE IF EXISTS messaging.conversation_participants;
DROP TABLE IF EXISTS messaging.conversations;
