-- +goose Up
-- Migration: Create the task schema + tasks table (Home Phase 4)
-- Purpose: net-new, editable-from-day-one work items backing Home's "My Work"
--   for the task categories that have no assignable work item today
--   (owner_decision, collection, move_in_out, dispute), plus rental/general
--   catch-alls and a maintenance-mirroring category for completeness. See
--   docs/proposals/agency/home-and-leasing/home-and-leasing-consolidation-proposal.md
--   §2/§6.
-- Date: 2026-09-29
--
-- Timestamps are ALWAYS timestamptz (stored/compared in UTC); the tenant's
-- IANA timezone is applied only by the River reminder/overdue sweep
-- (application-layer), never by this schema.


CREATE SCHEMA IF NOT EXISTS task;

CREATE TABLE task.tasks (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL,

    assignee_user_id    UUID,

    category            VARCHAR(30) NOT NULL,
    title               VARCHAR(255) NOT NULL,
    description         TEXT,

    related_entity_type VARCHAR(50),
    related_entity_id   UUID,

    status              VARCHAR(20) NOT NULL DEFAULT 'open',
    priority            VARCHAR(10) NOT NULL DEFAULT 'normal',

    due_at              TIMESTAMPTZ,
    snoozed_until       TIMESTAMPTZ,
    completed_at        TIMESTAMPTZ,

    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,

    CONSTRAINT chk_tasks_category CHECK (category IN (
        'maintenance', 'owner_decision', 'collection', 'move_in_out', 'dispute', 'rental', 'general'
    )),
    CONSTRAINT chk_tasks_status CHECK (status IN (
        'open', 'in_progress', 'done', 'cancelled', 'snoozed'
    )),
    CONSTRAINT chk_tasks_priority CHECK (priority IN ('urgent', 'normal'))
);

CREATE INDEX idx_tasks_tenant_id ON task.tasks(tenant_id);
CREATE INDEX idx_tasks_assignee_user_id ON task.tasks(assignee_user_id);
CREATE INDEX idx_tasks_status ON task.tasks(status);
CREATE INDEX idx_tasks_due_at ON task.tasks(due_at);
-- Common My-Day access path: this user's actionable tasks ordered by due date.
CREATE INDEX idx_tasks_tenant_assignee_status ON task.tasks(tenant_id, assignee_user_id, status);

ALTER TABLE task.tasks ENABLE ROW LEVEL SECURITY;
ALTER TABLE task.tasks FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON task.tasks
    FOR ALL USING (tenant_id = app.current_tenant());

COMMENT ON SCHEMA task IS 'Home Phase 4: editable work items (tasks) powering My Work — owner-decision/collection/move-in-out/dispute/rental/general, plus a maintenance-mirroring category.';
COMMENT ON TABLE task.tasks IS 'One editable work item: assignee, due date, status lifecycle, optional related-entity reference.';


-- +goose Down

DROP TABLE IF EXISTS task.tasks;
DROP SCHEMA IF EXISTS task CASCADE;

