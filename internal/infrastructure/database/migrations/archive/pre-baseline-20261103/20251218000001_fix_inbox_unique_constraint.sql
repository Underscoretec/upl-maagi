-- +goose Up
-- +goose StatementBegin
-- Fix the inbox table to allow multiple handlers to process the same message
-- The unique constraint should be on (message_id, handler_name), not message_id alone

-- Drop the incorrect unique constraint on message_id alone
ALTER TABLE messaging.event_inbox DROP CONSTRAINT IF EXISTS event_inbox_message_id_key;

-- Ensure the correct composite unique index exists
CREATE UNIQUE INDEX IF NOT EXISTS idx_inbox_message_handler
    ON messaging.event_inbox(message_id, handler_name);

COMMENT ON INDEX messaging.idx_inbox_message_handler IS
    'Ensures each handler only processes each message once (idempotency), but allows multiple handlers to process the same message';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Re-add the incorrect unique constraint (for rollback)
ALTER TABLE messaging.event_inbox ADD CONSTRAINT event_inbox_message_id_key UNIQUE (message_id);
-- +goose StatementEnd
