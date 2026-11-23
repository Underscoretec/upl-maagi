-- +goose Up
-- +goose StatementBegin
-- Add all missing columns to owners table to match GORM model

-- Version column (already added by previous migration, but included for completeness)
-- ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0 NOT NULL;

-- Additional identity fields
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS manager_name VARCHAR(255);
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS verification_status VARCHAR(50) DEFAULT 'pending' CHECK (verification_status IN ('pending', 'verified', 'rejected'));
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS profession VARCHAR(255);
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS nationality VARCHAR(100);
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS date_of_birth DATE;
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS place_of_birth VARCHAR(255);

-- Address fields (flattened from JSONB to individual columns)
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS address_street VARCHAR(500);
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS address_city VARCHAR(255);  
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS address_postal_code VARCHAR(50);
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS address_country VARCHAR(100) DEFAULT 'Senegal';

-- Tax and Commission management
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS tax_management_preference VARCHAR(50) DEFAULT 'agency_managed' CHECK (tax_management_preference IN ('self_managed', 'agency_managed'));
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS default_commission_type VARCHAR(50) DEFAULT 'percentage' CHECK (default_commission_type IN ('percentage', 'fixed', 'tiered'));
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS default_commission_value DECIMAL(10,4) DEFAULT 0.0;

-- Metadata field
ALTER TABLE owner.owners ADD COLUMN IF NOT EXISTS metadata JSONB DEFAULT '{}';

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_owners_manager_name ON owner.owners(manager_name) WHERE manager_name IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_owners_verification_status ON owner.owners(verification_status);
CREATE INDEX IF NOT EXISTS idx_owners_nationality ON owner.owners(nationality) WHERE nationality IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_owners_address_city ON owner.owners(address_city) WHERE address_city IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_owners_tax_management ON owner.owners(tax_management_preference);
CREATE INDEX IF NOT EXISTS idx_owners_commission_type ON owner.owners(default_commission_type);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove indexes
DROP INDEX IF EXISTS owner.idx_owners_manager_name;
DROP INDEX IF EXISTS owner.idx_owners_verification_status;
DROP INDEX IF EXISTS owner.idx_owners_nationality;
DROP INDEX IF EXISTS owner.idx_owners_address_city;
DROP INDEX IF EXISTS owner.idx_owners_tax_management;
DROP INDEX IF EXISTS owner.idx_owners_commission_type;

-- Remove columns
ALTER TABLE owner.owners DROP COLUMN IF EXISTS manager_name;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS verification_status;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS profession;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS nationality;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS date_of_birth;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS place_of_birth;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS address_street;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS address_city;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS address_postal_code;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS address_country;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS tax_management_preference;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS default_commission_type;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS default_commission_value;
ALTER TABLE owner.owners DROP COLUMN IF EXISTS metadata;
-- +goose StatementEnd