-- +goose Up
-- +goose StatementBegin
-- Migration: Zero the outstanding amount of rejected owner advances
-- Purpose: a rejected advance was never disbursed, but it kept
--          outstanding_amount = principal and showed as "still to recover".
-- Date: 2026-12-29
UPDATE financial.owner_advances
SET outstanding_amount = jsonb_set(outstanding_amount, '{amount}', '0'::jsonb)
WHERE status = 'rejected' AND COALESCE((outstanding_amount->>'amount')::bigint, 0) <> 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
