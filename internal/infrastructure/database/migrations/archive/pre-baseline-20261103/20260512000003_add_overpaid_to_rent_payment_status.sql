-- Migration: Allow 'overpaid' as a valid rent_payment.status value
-- Purpose: Bug #463 — backend domain rule (RentPayment.RecordPayment) was
--          rejecting any payment whose total exceeded amount_due. The fix
--          relaxes the rule and adds a new PaymentStatusOverpaid value to
--          distinguish overpayments from exact-due 'paid' rows. Excess is
--          held as credit on the renter's RenterAccount (per product Q1
--          decision in docs/proposals/bug-fixes/bug-463-allow-overpayment.md).
--
--          The existing CHECK constraint
--          rent_payments_status_check enumerates the allowed status values;
--          this migration drops and recreates it with 'overpaid' added.
-- Date: 2026-05-12

-- +goose Up
-- +goose StatementBegin

ALTER TABLE rental.rent_payments DROP CONSTRAINT IF EXISTS rent_payments_status_check;

ALTER TABLE rental.rent_payments ADD CONSTRAINT rent_payments_status_check CHECK (
    status::text = ANY (ARRAY[
        'pending'::character varying,
        'partial'::character varying,
        'paid'::character varying,
        'overpaid'::character varying,
        'overdue'::character varying,
        'waived'::character varying,
        'cancelled'::character varying,
        'refunded'::character varying,
        'failed'::character varying
    ]::text[])
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore previous allowed-values list. Any rows currently in 'overpaid'
-- state would violate the down-migration's constraint — but the down
-- migration is conservative and does not transform them. Operators must
-- manually decide how to recategorise such rows before rolling back.
ALTER TABLE rental.rent_payments DROP CONSTRAINT IF EXISTS rent_payments_status_check;

ALTER TABLE rental.rent_payments ADD CONSTRAINT rent_payments_status_check CHECK (
    status::text = ANY (ARRAY[
        'pending'::character varying,
        'partial'::character varying,
        'paid'::character varying,
        'overdue'::character varying,
        'waived'::character varying,
        'cancelled'::character varying,
        'refunded'::character varying,
        'failed'::character varying
    ]::text[])
);

-- +goose StatementEnd
