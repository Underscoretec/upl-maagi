-- +goose Up
-- +goose StatementBegin
-- Add version column to all existing tables that use AggregateRoot for optimistic locking

-- Maintenance module tables
ALTER TABLE maintenance.contractors ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;
ALTER TABLE maintenance.maintenance_requests ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;
ALTER TABLE maintenance.work_orders ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;

-- Property module tables
ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;

-- Rental module tables
ALTER TABLE rental.leases ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;
ALTER TABLE rental.tenant_profiles ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;

-- Tax module tables
ALTER TABLE tax.tax_accounts ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;

-- Create indexes for version columns to optimize optimistic locking queries
CREATE INDEX IF NOT EXISTS idx_contractors_version ON maintenance.contractors(version);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_version ON maintenance.maintenance_requests(version);
CREATE INDEX IF NOT EXISTS idx_work_orders_version ON maintenance.work_orders(version);
CREATE INDEX IF NOT EXISTS idx_properties_version ON property.properties(version);
CREATE INDEX IF NOT EXISTS idx_leases_version ON rental.leases(version);
CREATE INDEX IF NOT EXISTS idx_rent_payments_version ON rental.rent_payments(version);
CREATE INDEX IF NOT EXISTS idx_tenant_profiles_version ON rental.tenant_profiles(version);
CREATE INDEX IF NOT EXISTS idx_tax_accounts_version ON tax.tax_accounts(version);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove version indexes
DROP INDEX IF EXISTS maintenance.idx_contractors_version;
DROP INDEX IF EXISTS maintenance.idx_maintenance_requests_version;
DROP INDEX IF EXISTS maintenance.idx_work_orders_version;
DROP INDEX IF EXISTS property.idx_properties_version;
DROP INDEX IF EXISTS rental.idx_leases_version;
DROP INDEX IF EXISTS rental.idx_rent_payments_version;
DROP INDEX IF EXISTS rental.idx_tenant_profiles_version;
DROP INDEX IF EXISTS tax.idx_tax_accounts_version;

-- Remove version columns
ALTER TABLE maintenance.contractors DROP COLUMN IF EXISTS version;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS version;
ALTER TABLE maintenance.work_orders DROP COLUMN IF EXISTS version;
ALTER TABLE property.properties DROP COLUMN IF EXISTS version;
ALTER TABLE rental.leases DROP COLUMN IF EXISTS version;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS version;
ALTER TABLE rental.tenant_profiles DROP COLUMN IF EXISTS version;
ALTER TABLE tax.tax_accounts DROP COLUMN IF EXISTS version;
-- +goose StatementEnd