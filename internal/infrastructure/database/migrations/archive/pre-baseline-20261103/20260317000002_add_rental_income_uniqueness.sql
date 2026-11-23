-- +goose Up
-- +goose StatementBegin
-- Migration: Add uniqueness constraint on owner_rental_incomes
-- Purpose: Prevent duplicate rows caused by NATS event redelivery. When the rental
--          module publishes a PaymentReceivedEvent and the owner module's handler
--          processes it, a replay of that event must not insert a second income row
--          for the same payment on the same statement. The composite index on
--          (statement_id, payment_reference) enforces this invariant at the database
--          level, making the event handler idempotent regardless of retry behaviour.
-- Date: 2026-03-17

CREATE UNIQUE INDEX IF NOT EXISTS idx_rental_incomes_statement_payment_ref
    ON owner.owner_rental_incomes(statement_id, payment_reference)
    WHERE payment_reference IS NOT NULL;

COMMENT ON INDEX owner.idx_rental_incomes_statement_payment_ref IS
    'Prevents duplicate rental income rows from NATS event replays: the same payment '
    'reference can only appear once per statement, ensuring idempotent event handling';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS owner.idx_rental_incomes_statement_payment_ref;
-- +goose StatementEnd
