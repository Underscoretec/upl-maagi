-- +goose Up
-- Migration: Split the owner account status into a stored accounting axis
-- Purpose:
--   Model B status model (docs/proposals/agency/ledger/
--   account-status-model-and-owner-lifecycle.md, §8 decisions locked). The single
--   financial.owner_accounts.status column conflates the owner RELATIONSHIP
--   lifecycle (active/suspended/closed) with the ACCOUNTING/payout state
--   (pending_payout/payout_processing/overpaid). This splits them:
--     - account_state (THIS column, stored) = the accounting / posting axis.
--     - lifecycle (draft/active/dormant/inactive) = a PROJECTION of the owner's
--       engagement portfolio, computed on read (not stored here).
--   The legacy `status` column is kept for back-compat and deprecated once the
--   domain + readers migrate to account_state + the lifecycle projection.
-- Date: 2026-10-07

ALTER TABLE financial.owner_accounts
    ADD COLUMN IF NOT EXISTS account_state VARCHAR(30) NOT NULL DEFAULT 'good_standing';

-- Backfill the accounting axis from the conflated legacy status.
-- 'active'    -> good_standing (normal, postable)
-- 'suspended' -> frozen        (no new postings; e.g. dormant owner)
-- payout/overpaid/closed carry over unchanged in meaning.
UPDATE financial.owner_accounts
SET account_state = CASE status
    WHEN 'active'            THEN 'good_standing'
    WHEN 'pending_payout'    THEN 'pending_payout'
    WHEN 'payout_processing' THEN 'payout_processing'
    WHEN 'overpaid'          THEN 'overpaid'
    WHEN 'suspended'         THEN 'frozen'
    WHEN 'closed'            THEN 'closed'
    ELSE 'good_standing'
END;

-- closed_at was never stamped on the close path; best-effort backfill for
-- already-closed accounts so "closed" is auditable going forward.
UPDATE financial.owner_accounts
SET closed_at = updated_at
WHERE account_state = 'closed' AND closed_at IS NULL;

ALTER TABLE financial.owner_accounts
    ADD CONSTRAINT chk_owner_account_state
    CHECK (account_state IN (
        'good_standing', 'pending_payout', 'payout_processing',
        'overpaid', 'frozen', 'closed'
    ));

CREATE INDEX IF NOT EXISTS idx_owner_accounts_account_state
    ON financial.owner_accounts (account_state);

COMMENT ON COLUMN financial.owner_accounts.account_state IS
    'Accounting axis of the owner account (Model B two-axis status). The relationship lifecycle (draft/active/dormant/inactive) is projected from the engagement portfolio, not stored. Supersedes the accounting role of the legacy status column.';

-- +goose Down
ALTER TABLE financial.owner_accounts DROP CONSTRAINT IF EXISTS chk_owner_account_state;
DROP INDEX IF EXISTS financial.idx_owner_accounts_account_state;
ALTER TABLE financial.owner_accounts DROP COLUMN IF EXISTS account_state;
