-- +goose Up
-- +goose StatementBegin
-- Add missing legal information columns to properties table

ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS title_deed_number VARCHAR(100);
ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS title_deed_date DATE;
ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS land_certificate VARCHAR(100);
ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS tax_id VARCHAR(100);
ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS zoning_type VARCHAR(50);
ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS building_permit VARCHAR(100);
ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS compliance_status VARCHAR(50);
ALTER TABLE property.properties ADD COLUMN IF NOT EXISTS legal_restrictions JSONB;

-- Create indexes for commonly queried columns
CREATE INDEX IF NOT EXISTS idx_properties_title_deed_number ON property.properties(title_deed_number);
CREATE INDEX IF NOT EXISTS idx_properties_tax_id ON property.properties(tax_id);
CREATE INDEX IF NOT EXISTS idx_properties_compliance_status ON property.properties(compliance_status);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove legal information columns

DROP INDEX IF EXISTS property.idx_properties_compliance_status;
DROP INDEX IF EXISTS property.idx_properties_tax_id;
DROP INDEX IF EXISTS property.idx_properties_title_deed_number;

ALTER TABLE property.properties DROP COLUMN IF EXISTS legal_restrictions;
ALTER TABLE property.properties DROP COLUMN IF EXISTS compliance_status;
ALTER TABLE property.properties DROP COLUMN IF EXISTS building_permit;
ALTER TABLE property.properties DROP COLUMN IF EXISTS zoning_type;
ALTER TABLE property.properties DROP COLUMN IF EXISTS tax_id;
ALTER TABLE property.properties DROP COLUMN IF EXISTS land_certificate;
ALTER TABLE property.properties DROP COLUMN IF EXISTS title_deed_date;
ALTER TABLE property.properties DROP COLUMN IF EXISTS title_deed_number;
-- +goose StatementEnd