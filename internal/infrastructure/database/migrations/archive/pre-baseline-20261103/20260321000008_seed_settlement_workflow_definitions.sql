-- +goose Up
-- +goose StatementBegin
-- Migration: Seed settlement workflow definitions
-- Purpose: Insert the renter_account_settlement and owner_account_payout
--          workflow definitions from the account-ledger SWAD.
--          These workflows model the financial settlement lifecycle for
--          renter and owner accounts respectively.
--          Uses ON CONFLICT DO NOTHING so re-running is safe.
-- Date: 2026-03-21

INSERT INTO tenant.workflow_definitions
    (workflow_type, name, module, version, config, is_active)
VALUES
(
    'renter_account_settlement',
    'Renter Account Settlement',
    'financial',
    1,
    '{
        "stages": [
            {"id": "current",          "required": true,  "label": "accounts.status.current"},
            {"id": "in_arrears",       "required": false, "label": "accounts.status.in_arrears"},
            {"id": "settling",         "required": true,  "label": "accounts.status.settling"},
            {"id": "awaiting_payment", "required": false, "label": "accounts.status.awaiting_payment"},
            {"id": "awaiting_refund",  "required": false, "label": "accounts.status.awaiting_refund"},
            {"id": "in_collections",   "required": false, "label": "accounts.status.in_collections"},
            {"id": "settled",          "required": true,  "label": "accounts.status.settled"},
            {"id": "written_off",      "required": false, "label": "accounts.status.written_off"}
        ],
        "universal_transitions": ["written_off"],
        "terminal_states":       ["settled", "written_off"],
        "reopenable_states":     []
    }'::JSONB,
    true
),
(
    'owner_account_payout',
    'Owner Account Payout',
    'financial',
    1,
    '{
        "stages": [
            {"id": "active",            "required": true,  "label": "accounts.status.active"},
            {"id": "pending_payout",    "required": true,  "label": "accounts.status.pending_payout"},
            {"id": "payout_processing", "required": true,  "label": "accounts.status.payout_processing"},
            {"id": "overpaid",          "required": false, "label": "accounts.status.overpaid"},
            {"id": "closed",            "required": true,  "label": "accounts.status.closed"}
        ],
        "universal_transitions": ["suspended"],
        "terminal_states":       ["closed"],
        "reopenable_states":     ["suspended"]
    }'::JSONB,
    true
)
ON CONFLICT (workflow_type) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Remove seeded settlement workflow definitions

DELETE FROM tenant.workflow_definitions
WHERE workflow_type IN ('renter_account_settlement', 'owner_account_payout');

-- +goose StatementEnd
