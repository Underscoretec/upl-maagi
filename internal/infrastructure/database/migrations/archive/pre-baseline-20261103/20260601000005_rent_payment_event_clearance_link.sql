-- +goose Up
-- Per-cheque selective clearance: link a pending_recorded event to the
-- subsequent `cleared` event that consumed it. Without this, Clear() can only
-- settle the row's aggregate PendingAmount in one go — operators can't say
-- "cheque #1 cleared, cheque #2 still pending."

ALTER TABLE rental.rent_payment_events
  ADD COLUMN IF NOT EXISTS cleared_at TIMESTAMPTZ NULL;

ALTER TABLE rental.rent_payment_events
  ADD COLUMN IF NOT EXISTS cleared_by_event_id UUID NULL
    REFERENCES rental.rent_payment_events(id) ON DELETE SET NULL;

-- Lookup unsettled pending events for a payment (most common query path:
-- "show pending cheques on this row" + "find next pending event to clear").
CREATE INDEX IF NOT EXISTS idx_rent_payment_events_pending_unsettled
  ON rental.rent_payment_events(rent_payment_id, occurred_at)
  WHERE event_type = 'pending_recorded' AND cleared_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payment_events_pending_unsettled;
ALTER TABLE rental.rent_payment_events
  DROP COLUMN IF EXISTS cleared_by_event_id,
  DROP COLUMN IF EXISTS cleared_at;
