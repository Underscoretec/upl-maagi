-- Migration: drop rental.rent_payments and rental.rent_payment_events
-- Purpose: schedule billing is retired. Rent is billed by invoices
--   (financial.invoices) and payments are financial.payments settled against
--   them; nothing reads or writes the two rental tables any more. Any lease or
--   renter account still marked schedule moves to invoice, then both tables
--   are dropped with their indexes, policies and grants.
-- Date: 2026-11-29
-- Idempotent, migration_role-runnable. Down recreates the empty tables as
-- the baseline defined them; dropped rows are not restored.

-- +goose Up
-- +goose StatementBegin
UPDATE rental.leases SET billing_mode = 'invoice' WHERE billing_mode IS DISTINCT FROM 'invoice';
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE financial.renter_accounts SET billing_mode = 'invoice' WHERE billing_mode IS DISTINCT FROM 'invoice';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.leases.billing_mode IS 'Ledger-feeder mode for this lease. Always invoice: rent notices feed the ledger. The schedule mode (rental.rent_payments) was retired on 2026-11-29.';
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS rental.rent_payment_events;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS rental.rent_payments;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE TABLE rental.rent_payments (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    lease_id uuid NOT NULL,
    payment_id uuid,
    period_start date,
    period_end date,
    due_date date NOT NULL,
    rent_amount numeric(15,2) DEFAULT 0,
    late_fee numeric(15,2) DEFAULT 0,
    other_charges numeric(15,2) DEFAULT 0,
    total_amount numeric(15,2) DEFAULT 0,
    paid_amount numeric(15,2) DEFAULT 0,
    payment_date date,
    payment_method character varying(50),
    reference_number character varying(255),
    status character varying(50) DEFAULT 'pending'::character varying,
    days_late integer DEFAULT 0,
    late_notice_sent boolean DEFAULT false,
    late_notice_sent_at timestamp with time zone,
    metadata jsonb DEFAULT '{}'::jsonb,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by uuid NOT NULL,
    version integer DEFAULT 0 NOT NULL,
    tenant_id uuid NOT NULL,
    updated_by uuid NOT NULL,
    amount_due jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
    amount_paid jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
    late_fee_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
    paid_date timestamp with time zone,
    late_fee_applied boolean DEFAULT false,
    financial_transaction_id uuid,
    external_transaction_id character varying(255),
    processor_response text,
    failure_reason text,
    notes text,
    receipt_url character varying(500),
    payment_notes text,
    source character varying(20) DEFAULT 'manual'::character varying NOT NULL,
    ledger_status character varying(20) DEFAULT 'posted'::character varying NOT NULL,
    import_job_id uuid,
    refund_amount jsonb DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,
    refund_reason text DEFAULT ''::text,
    refunded_at timestamp with time zone,
    payment_type character varying(50) DEFAULT 'rent'::character varying NOT NULL,
    clearance_status text DEFAULT 'cleared'::text NOT NULL,
    cleared_at timestamp with time zone,
    cleared_by uuid,
    clearance_reference text DEFAULT ''::text NOT NULL,
    reversed_at timestamp with time zone,
    reversed_by uuid,
    reversal_reason text DEFAULT ''::text NOT NULL,
    unapplied_amount numeric DEFAULT 0 NOT NULL,
    pending_amount numeric DEFAULT 0 NOT NULL,
    pending_payment_method text DEFAULT ''::text NOT NULL,
    pending_transaction_id text DEFAULT ''::text NOT NULL,
    payment_kind character varying(32) DEFAULT 'recurring'::character varying NOT NULL,
    line_items jsonb,
    period_index integer,
    applications jsonb DEFAULT '[]'::jsonb NOT NULL,
    CONSTRAINT rent_payments_clearance_status_check CHECK ((clearance_status = ANY (ARRAY['pending'::text, 'cleared'::text, 'reversed'::text]))),
    CONSTRAINT rent_payments_payment_kind_chk CHECK (((payment_kind)::text = ANY ((ARRAY['recurring'::character varying, 'first_payment'::character varying])::text[]))),
    CONSTRAINT rent_payments_pending_amount_check CHECK ((pending_amount >= (0)::numeric)),
    CONSTRAINT rent_payments_status_check CHECK (((status)::text = ANY (ARRAY[('pending'::character varying)::text, ('partial'::character varying)::text, ('paid'::character varying)::text, ('overpaid'::character varying)::text, ('overdue'::character varying)::text, ('waived'::character varying)::text, ('cancelled'::character varying)::text, ('refunded'::character varying)::text, ('failed'::character varying)::text]))),
    CONSTRAINT rent_payments_unapplied_amount_check CHECK ((unapplied_amount >= (0)::numeric))
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE rental.rent_payment_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    rent_payment_id uuid NOT NULL,
    event_type text NOT NULL,
    amount numeric DEFAULT 0 NOT NULL,
    currency text DEFAULT ''::text NOT NULL,
    payment_method text DEFAULT ''::text NOT NULL,
    transaction_id text DEFAULT ''::text NOT NULL,
    cheque_bank text DEFAULT ''::text NOT NULL,
    cheque_number text DEFAULT ''::text NOT NULL,
    clearance_reference text DEFAULT ''::text NOT NULL,
    reversal_reason text DEFAULT ''::text NOT NULL,
    notes text DEFAULT ''::text NOT NULL,
    actor_id uuid NOT NULL,
    occurred_at timestamp with time zone DEFAULT now() NOT NULL,
    cleared_at timestamp with time zone,
    cleared_by_event_id uuid,
    CONSTRAINT rent_payment_events_event_type_check CHECK ((event_type = ANY (ARRAY['payment_recorded'::text, 'pending_recorded'::text, 'cleared'::text, 'reversed'::text, 'refunded'::text, 'late_fee_applied'::text])))
);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE ONLY rental.rent_payment_events FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE ONLY rental.rent_payments FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.rent_payments.source IS 'How the payment was created: manual, import, api';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.rent_payments.ledger_status IS 'Ledger posting status: posted, pending, skipped';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.rent_payments.import_job_id IS 'Reference to the import job that created this record';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.rent_payments.refund_amount IS 'Amount refunded (tracked separately from amount_paid to preserve original payment record)';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.rent_payments.refund_reason IS 'Reason for the refund';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.rent_payments.refunded_at IS 'Timestamp when the refund was processed';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.rent_payments.payment_type IS 'Payment classification: rent (default), opening_balance (legacy import carry-forward), late_fee, deposit, other';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.rent_payments.period_index IS '1-based, lease-relative ordinal of the rent period this row covers. Computed from due_date + lease.start_date + cadence via rental.period_index(). NULL on legacy rows pending backfill; tightened to NOT NULL in a follow-up.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.rent_payments.applications IS 'Append-only array of payment receipts applied to this period. Each entry: {receipt_id, received_at, amount{amount,currency}, method, transaction_ref, cheque_bank, cheque_number, cheque_scan_url, notes, recorded_by, recorded_at, late, applied_period_index_chosen_by}. paid_amount = SUM(applications[].amount.amount), denormalised by trigger trg_rent_payments_paid_amount.';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE ONLY rental.rent_payment_events
    ADD CONSTRAINT rent_payment_events_pkey PRIMARY KEY (id);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE ONLY rental.rent_payments
    ADD CONSTRAINT rent_payments_pkey PRIMARY KEY (id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payment_events_payment_id ON rental.rent_payment_events USING btree (rent_payment_id, occurred_at);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payment_events_pending_unsettled ON rental.rent_payment_events USING btree (rent_payment_id, occurred_at) WHERE ((event_type = 'pending_recorded'::text) AND (cleared_at IS NULL));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payment_events_tenant_occurred ON rental.rent_payment_events USING btree (tenant_id, occurred_at);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_applications_gin ON rental.rent_payments USING gin (applications jsonb_path_ops);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_clearance_status ON rental.rent_payments USING btree (tenant_id, clearance_status) WHERE (clearance_status = 'pending'::text);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_due_date ON rental.rent_payments USING btree (due_date);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_import_job_id ON rental.rent_payments USING btree (import_job_id) WHERE (import_job_id IS NOT NULL);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_lease ON rental.rent_payments USING btree (lease_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_lease_period ON rental.rent_payments USING btree (lease_id, period_index) WHERE ((payment_kind)::text = 'recurring'::text);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_ledger_status ON rental.rent_payments USING btree (ledger_status);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_payment_id ON rental.rent_payments USING btree (payment_id) WHERE (payment_id IS NOT NULL);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_payment_type ON rental.rent_payments USING btree (payment_type);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_pending_first ON rental.rent_payments USING btree (tenant_id, status) WHERE (((payment_kind)::text = 'first_payment'::text) AND ((status)::text <> ALL ((ARRAY['paid'::character varying, 'overpaid'::character varying])::text[])));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_period ON rental.rent_payments USING btree (period_start, period_end);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_source ON rental.rent_payments USING btree (source);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_status ON rental.rent_payments USING btree (status);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_tenant ON rental.rent_payments USING btree (tenant_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_tenant_period ON rental.rent_payments USING btree (tenant_id, period_end);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_rent_payments_version ON rental.rent_payments USING btree (version);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE ONLY rental.rent_payments
    ADD CONSTRAINT fk_rent_payments_financial_payment FOREIGN KEY (payment_id) REFERENCES financial.payments(id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE ONLY rental.rent_payment_events
    ADD CONSTRAINT rent_payment_events_cleared_by_event_id_fkey FOREIGN KEY (cleared_by_event_id) REFERENCES rental.rent_payment_events(id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE ONLY rental.rent_payment_events
    ADD CONSTRAINT rent_payment_events_rent_payment_id_fkey FOREIGN KEY (rent_payment_id) REFERENCES rental.rent_payments(id) ON DELETE CASCADE;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE ONLY rental.rent_payments
    ADD CONSTRAINT rent_payments_lease_id_fkey FOREIGN KEY (lease_id) REFERENCES rental.leases(id) ON DELETE CASCADE;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.rent_payment_events ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.rent_payments ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON rental.rent_payment_events USING ((tenant_id = app.current_tenant()));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON rental.rent_payments USING ((tenant_id = app.current_tenant()));
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE rental.rent_payment_events TO app_user;
GRANT SELECT ON TABLE rental.rent_payment_events TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE rental.rent_payments TO app_user;
GRANT SELECT ON TABLE rental.rent_payments TO app_readonly;
-- +goose StatementEnd
