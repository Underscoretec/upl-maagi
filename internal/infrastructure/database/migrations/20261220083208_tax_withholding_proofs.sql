-- Migration: renter withholding proofs (property tax redesign §6.2 part 5, P1.1 WH-c)
-- Purpose: a renter who withholds the owner's tax instalment from the rent pays the tax authority itself
--   and must give the agency proof (the authority's payment receipt and a withholding certificate) once
--   per owner instalment period. tax.withholding_proofs holds one proof request per lease, owner and due
--   date (the owner's instalment date), with the amount withheld on the rent invoices it covers; the
--   amounts themselves are read from the invoices' rent_withholding lines, never copied.
--   tax.withholding_proof_documents links each uploaded file (files module) to a proof request, tagged
--   with the proof code it answers (country pack: payment_receipt, withholding_certificate).
-- Date: 2026-12-20
-- migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.withholding_proofs (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     uuid NOT NULL,
    lease_id      uuid NOT NULL,
    owner_id      uuid NOT NULL,
    renter_id     uuid,
    property_id   uuid,
    due_date      date NOT NULL,
    period_from   date NOT NULL,
    period_to     date NOT NULL,
    amount        bigint NOT NULL DEFAULT 0 CHECK (amount >= 0),
    currency      text NOT NULL,
    invoice_count integer NOT NULL DEFAULT 0 CHECK (invoice_count >= 0),
    status        text NOT NULL DEFAULT 'expected'
                  CHECK (status IN ('expected', 'partial', 'received', 'verified', 'requested', 'credited')),
    verified_at   timestamptz,
    verified_by   uuid,
    requested_at  timestamptz,
    notes         text NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    CHECK (period_to >= period_from)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS withholding_proofs_lease_owner_due ON tax.withholding_proofs (tenant_id, lease_id, owner_id, due_date);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS withholding_proofs_due ON tax.withholding_proofs (tenant_id, due_date, status);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.withholding_proof_documents (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     uuid NOT NULL,
    proof_id      uuid NOT NULL REFERENCES tax.withholding_proofs (id) ON DELETE CASCADE,
    proof_code    text NOT NULL CHECK (proof_code ~ '^[a-z][a-z0-9_]{0,39}$'),
    file_id       uuid NOT NULL,
    reference     text NOT NULL DEFAULT '',
    amount        bigint CHECK (amount IS NULL OR amount >= 0),
    document_date date,
    uploaded_by   uuid NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS withholding_proof_documents_proof ON tax.withholding_proof_documents (tenant_id, proof_id);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.withholding_proofs ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE tax.withholding_proofs FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.withholding_proofs;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.withholding_proofs
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.withholding_proof_documents ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE tax.withholding_proof_documents FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.withholding_proof_documents;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.withholding_proof_documents
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.withholding_proofs, tax.withholding_proof_documents TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.withholding_proofs, tax.withholding_proof_documents TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.withholding_proof_documents;
-- +goose StatementEnd
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.withholding_proofs;
-- +goose StatementEnd
