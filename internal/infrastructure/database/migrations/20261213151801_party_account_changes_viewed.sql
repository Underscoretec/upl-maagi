-- Migration: account history records who looked at a full account number
-- Purpose: payout account numbers are now masked in every list and detail response; showing a
--   full number is a separate read (GET /payment-destinations/{id}/details) that leaves a
--   'viewed' row in financial.party_account_changes (who and when, no changes). The action check
--   allows 'viewed'.
-- Date: 2026-12-13
-- Constraint swap, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.party_account_changes DROP CONSTRAINT IF EXISTS party_account_changes_action_check;
ALTER TABLE financial.party_account_changes ADD CONSTRAINT party_account_changes_action_check
    CHECK (action IN ('created', 'updated', 'verified', 'removed', 'viewed'));
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE financial.party_account_changes IS 'Append-only history of changes to financial.party_accounts, and of who viewed a full account number (action viewed). changes holds {field: {from, to}}; sensitive values (account number, IBAN, SWIFT, routing number, RIB key) are masked to their last 4 characters.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Views are an audit trail, not account changes: they are dropped with the action.
DELETE FROM financial.party_account_changes WHERE action = 'viewed';
ALTER TABLE financial.party_account_changes DROP CONSTRAINT IF EXISTS party_account_changes_action_check;
ALTER TABLE financial.party_account_changes ADD CONSTRAINT party_account_changes_action_check
    CHECK (action IN ('created', 'updated', 'verified', 'removed'));
-- +goose StatementEnd
