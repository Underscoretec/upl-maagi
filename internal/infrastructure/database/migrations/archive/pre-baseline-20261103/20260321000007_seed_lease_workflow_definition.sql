-- +goose Up
-- +goose StatementBegin
-- Migration: Seed lease lifecycle workflow definition
-- Purpose: Insert the built-in lease_lifecycle workflow definition that ships
--          with MAAGI.  The lifecycle covers the full journey from draft through
--          to terminal states (terminated / cancelled).  Optional stages such as
--          pending, expired, and renewed can be toggled per-tenant via
--          regulatory_profiles.
--          Uses ON CONFLICT DO NOTHING so re-running is safe.
-- Date: 2026-03-21

INSERT INTO tenant.workflow_definitions
    (workflow_type, name, module, version, config, is_active)
VALUES
(
    'lease_lifecycle',
    'Lease Lifecycle',
    'rental',
    1,
    '{
        "stages": [
            {"id": "draft",      "required": true,  "label": "leases.status.draft"},
            {"id": "pending",    "required": false, "label": "leases.status.pending"},
            {"id": "active",     "required": true,  "label": "leases.status.active"},
            {"id": "expired",    "required": false, "label": "leases.status.expired"},
            {"id": "terminated", "required": false, "label": "leases.status.terminated"},
            {"id": "renewed",    "required": false, "label": "leases.status.renewed"}
        ],
        "universal_transitions": ["cancelled"],
        "terminal_states":       ["cancelled", "terminated"],
        "reopenable_states":     ["cancelled"]
    }'::JSONB,
    true
)
ON CONFLICT (workflow_type) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Remove seeded lease lifecycle workflow definition

DELETE FROM tenant.workflow_definitions
WHERE workflow_type = 'lease_lifecycle';

-- +goose StatementEnd
