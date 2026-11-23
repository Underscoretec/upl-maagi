-- +goose Up
-- Revoke direct INSERT/UPDATE/DELETE on financial.ledger_entries from the
-- application role (app_user). After Phase 4 of the Alt-B redesign, the
-- LedgerProjector is the SOLE legitimate writer — it runs under the
-- `migration_role` permissions via the projector wrapper. Any service
-- attempting direct ledger writes from app_user will now fail loudly,
-- catching regressions before they corrupt customer data.
--
-- DEPLOY ORDER: this migration must run AFTER all 20 P4 feature flags
-- have been flipped ON in production AND stable for >= 1 week. Running
-- earlier breaks any service still using the legacy code path.
--
-- Reads (SELECT) are unchanged — the agency UI continues to read freely.
--
-- IMPORTANT: This file lives in migrations/manual/ which is NOT picked up
-- by the auto-startup Goose runner (the //go:embed directive covers only
-- migrations/*.sql, not migrations/manual/*.sql). Apply manually:
--
--   goose -dir internal/infrastructure/database/migrations/manual postgres "$DB_URL" up
--
-- See docs/operations/p5-lockdown-runbook.md for the full deployment checklist.

REVOKE INSERT, UPDATE, DELETE ON financial.ledger_entries FROM app_user;

-- +goose Down
GRANT INSERT, UPDATE, DELETE ON financial.ledger_entries TO app_user;
