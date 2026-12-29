-- Migration: rent invoices carry their lease's property
--
-- The first and recurring invoice generators and the invoice imports set the lease but not the property, so
-- financial.invoices.property_id was empty on every invoice generated from a lease. Commission rules at the
-- property level, the legacy engagement-rate fallback, the property tax set-aside and the property on ledger
-- legs read it. The generators and imports now copy it from the lease; this fills the invoices already written.
-- Idempotent (only empty property ids are filled); migration_role-runnable. Down leaves the data as it is.

-- +goose Up
-- +goose StatementBegin
UPDATE financial.invoices i
SET property_id = l.property_id
FROM rental.leases l
WHERE i.lease_id = l.id
  AND i.tenant_id = l.tenant_id
  AND i.property_id IS NULL
  AND l.property_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
