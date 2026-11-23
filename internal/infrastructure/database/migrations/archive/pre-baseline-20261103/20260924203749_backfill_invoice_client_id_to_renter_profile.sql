-- Migration: Canonicalize financial.invoices.client_id to the renter PROFILE id
-- Purpose: The first/recurring invoice writers historically stored the renter's
--   portal user id in client_id when the renter had a linked login, and the
--   renter-profile id (rental.renters.id) otherwise. That made the invoice
--   billing party depend on login state. Ownership checks, the ledger poster's
--   GetByRenterID account resolution, renter statements, and the invoice numberer
--   all key on the renter-profile id — so re-key the stragglers to the profile id.
--   The writers no longer perform the user-id substitution (see
--   first_invoice_wiring.go / recurring_invoice_wiring.go).
-- Date: 2026-09-24
--
-- Match is exact and safe: client_id UUIDs that equal a renter's user_id within
-- the same tenant are, by construction, renter invoices keyed by the user id.

-- +goose Up
UPDATE financial.invoices AS i
SET client_id = r.id
FROM rental.renters AS r
WHERE r.tenant_id = i.tenant_id
  AND r.user_id = i.client_id
  AND r.user_id IS NOT NULL;

-- +goose Down
-- Irreversible normalization: once client_id is the renter-profile id, rows that
-- were backfilled cannot be distinguished from rows that were always keyed by the
-- profile id (user-less renters, import/billing invoices). Reversing would
-- corrupt the latter, so Down is intentionally a no-op. Reverting the writer code
-- resumes user-id-keyed writes for NEW invoices only; existing rows stay
-- profile-id-keyed, which every reader already prefers.
SELECT 1;
