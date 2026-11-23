-- +goose Up
-- +goose StatementBegin
-- Migration: Seed canonical workflow definitions
-- Purpose: Insert the two built-in workflow definitions that ship with MAAGI:
--          prospect_to_renter (rental module) and maintenance_request
--          (maintenance module).  These definitions are system-wide and shared
--          by all tenants; per-tenant stage enablement is controlled via
--          regulatory_profiles (see migration 20260321000003).
--          Uses ON CONFLICT DO NOTHING so re-running is safe.
-- Date: 2026-03-21

INSERT INTO tenant.workflow_definitions
    (workflow_type, name, module, version, config, is_active)
VALUES
(
    'prospect_to_renter',
    'Prospect to Renter',
    'rental',
    1,
    '{
        "stages": [
            {"id": "prospect",         "required": true,  "label": "prospects.status.prospect"},
            {"id": "visiting",         "required": false, "label": "prospects.status.visiting"},
            {"id": "applicant",        "required": true,  "label": "prospects.status.applicant"},
            {"id": "in_vetting",       "required": false, "label": "prospects.status.in_vetting"},
            {"id": "approved",         "required": true,  "label": "prospects.status.approved"},
            {"id": "lease_created",    "required": false, "label": "prospects.status.lease_created"},
            {"id": "payment_received", "required": false, "label": "prospects.status.payment_received"},
            {"id": "pre_delivery",     "required": false, "label": "prospects.status.pre_delivery"},
            {"id": "delivering",       "required": false, "label": "prospects.status.delivering"},
            {"id": "keys_handed_over", "required": false, "label": "prospects.status.keys_handed_over"},
            {"id": "renter",           "required": true,  "label": "prospects.status.renter"}
        ],
        "universal_transitions": ["rejected", "closed"],
        "terminal_states":       ["renter", "rejected"],
        "reopenable_states":     ["closed", "rejected"]
    }'::JSONB,
    true
),
(
    'maintenance_request',
    'Maintenance Request',
    'maintenance',
    1,
    '{
        "stages": [
            {"id": "submitted",   "required": true,  "label": "maintenance.status.submitted"},
            {"id": "reviewing",   "required": false, "label": "maintenance.status.reviewing"},
            {"id": "assessing",   "required": false, "label": "maintenance.status.assessing"},
            {"id": "approved",    "required": false, "label": "maintenance.status.approved"},
            {"id": "assigned",    "required": false, "label": "maintenance.status.assigned"},
            {"id": "scheduled",   "required": false, "label": "maintenance.status.scheduled"},
            {"id": "in_progress", "required": true,  "label": "maintenance.status.in_progress"},
            {"id": "completed",   "required": true,  "label": "maintenance.status.completed"},
            {"id": "closed",      "required": true,  "label": "maintenance.status.closed"}
        ],
        "universal_transitions": ["rejected", "cancelled", "on_hold"],
        "suspendable_states":    ["on_hold"],
        "terminal_states":       ["closed", "cancelled"]
    }'::JSONB,
    true
)
ON CONFLICT (workflow_type) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Remove seeded workflow definitions

DELETE FROM tenant.workflow_definitions
WHERE workflow_type IN ('prospect_to_renter', 'maintenance_request');

-- +goose StatementEnd
