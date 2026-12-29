-- Migration: property declarations on the tax files (property tax redesign P1.3).
-- Purpose: the declarations the agency prepares and files on its owners' behalf (Déclaration foncière, CGI article
--   177), one per parcel and fiscal year, tied to the tax file: kind (annual, initial, supplementary), the workflow
--   from the yearly review to the tax office's acknowledgement, deadlines from the rule set, the optional owner
--   approval, the form snapshot (taxpayer, parcel, lease rows) and the declaration fee charged on submission.
--   The old tax.tax_declarations (the old yearly tax records) is left as it is until it is exported and dropped.
-- Forced row-level security on app.current_tenant(); grants to app_user and app_readonly.
-- Date: 2026-12-28
-- migration_role-runnable (CREATE TABLE in the tax schema migration_role owns).

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.property_declarations (
    id                        uuid PRIMARY KEY,
    tenant_id                 uuid NOT NULL,
    dossier_id                uuid NOT NULL REFERENCES tax.annual_dossiers (id),
    taxable_asset_id          uuid NOT NULL,
    taxpayer_profile_id       uuid,
    owner_id                  uuid NOT NULL,
    fiscal_year               integer NOT NULL,
    kind                      text NOT NULL CHECK (kind IN ('annual', 'initial', 'supplementary')),
    status                    text NOT NULL CHECK (status IN ('fiscal_review_scheduled', 'declaration_required',
                                  'no_filing_required', 'in_preparation', 'awaiting_approval', 'ready_for_submission',
                                  'submitted', 'acknowledged', 'cancelled')),
    declaration_category      text NOT NULL DEFAULT '',
    review_outcome            text NOT NULL DEFAULT '' CHECK (review_outcome IN ('', 'declaration_required', 'annual_review_only')),
    review_note               text NOT NULL DEFAULT '',
    reviewed_at               timestamptz,
    trigger                   text NOT NULL DEFAULT '',
    trigger_note              text NOT NULL DEFAULT '',
    effective_date            date,
    discovery_date            date,
    statutory_due_date        date,
    internal_targets          jsonb NOT NULL DEFAULT '{}'::jsonb,
    requires_owner_approval   boolean NOT NULL DEFAULT false,
    approval_requested_at     timestamptz,
    approved_on               date,
    approval_note             text NOT NULL DEFAULT '',
    approval_file_id          uuid,
    form                      jsonb NOT NULL DEFAULT '{}'::jsonb,
    form_prepared_at          timestamptz,
    annual_rental_value       bigint NOT NULL DEFAULT 0,
    currency                  varchar(3) NOT NULL DEFAULT '',
    fee_scale                 bigint NOT NULL DEFAULT 0,
    fee_excl_vat              bigint NOT NULL DEFAULT 0,
    fee_vat                   bigint NOT NULL DEFAULT 0,
    fee_total                 bigint NOT NULL DEFAULT 0,
    fee_policy                text NOT NULL DEFAULT '',
    fee_charged_at            timestamptz,
    submitted_on              date,
    submission_method         text NOT NULL DEFAULT 'paper' CHECK (submission_method IN ('paper', 'online')),
    submission_reference      text NOT NULL DEFAULT '',
    submitted_by              uuid,
    acknowledged_on           date,
    acknowledgement_reference text NOT NULL DEFAULT '',
    acknowledgement_file_id   uuid,
    amendment_of              uuid REFERENCES tax.property_declarations (id),
    notes                     text NOT NULL DEFAULT '',
    cancelled_reason          text NOT NULL DEFAULT '',
    created_by                uuid,
    created_at                timestamptz NOT NULL DEFAULT now(),
    updated_at                timestamptz NOT NULL DEFAULT now()
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS property_declarations_one_per_file ON tax.property_declarations (tenant_id, dossier_id, kind)
    WHERE kind IN ('annual', 'initial') AND status <> 'cancelled'
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS property_declarations_year ON tax.property_declarations (tenant_id, fiscal_year, status)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS property_declarations_owner ON tax.property_declarations (tenant_id, owner_id)
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_declarations ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.property_declarations FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.property_declarations
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.property_declarations
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.property_declarations TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.property_declarations TO app_readonly
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.property_declarations
-- +goose StatementEnd
