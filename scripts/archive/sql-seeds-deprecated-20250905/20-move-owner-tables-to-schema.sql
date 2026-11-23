-- Migration: Move owner tables to dedicated schema
-- Version: 002
-- Description: Create owner schema and move tables from public schema

-- Create owner schema
CREATE SCHEMA IF NOT EXISTS owner AUTHORIZATION maggi_user;

-- Move tables from public to owner schema
ALTER TABLE public.owners SET SCHEMA owner;
ALTER TABLE public.owner_bank_accounts SET SCHEMA owner;
ALTER TABLE public.property_owners SET SCHEMA owner;
ALTER TABLE public.owner_insurances SET SCHEMA owner;
ALTER TABLE public.owner_documents SET SCHEMA owner;
ALTER TABLE public.owner_statements SET SCHEMA owner;
ALTER TABLE public.owner_statement_items SET SCHEMA owner;
ALTER TABLE public.owner_communications SET SCHEMA owner;
ALTER TABLE public.owner_audit_logs SET SCHEMA owner;

-- Update comments for tables in new schema
COMMENT ON TABLE owner.owners IS 'Main table for property owner management with complete identity and business information';
COMMENT ON TABLE owner.owner_bank_accounts IS 'Bank account information for owner payment processing';
COMMENT ON TABLE owner.property_owners IS 'Many-to-many relationship between properties and owners with commission settings';
COMMENT ON TABLE owner.owner_insurances IS 'Insurance policy tracking for owner properties';
COMMENT ON TABLE owner.owner_documents IS 'Document storage and management for owners';
COMMENT ON TABLE owner.owner_statements IS 'Financial statements and payment records for owners';
COMMENT ON TABLE owner.owner_statement_items IS 'Line items for detailed statement breakdown';
COMMENT ON TABLE owner.owner_communications IS 'Communication history and tracking with owners';
COMMENT ON TABLE owner.owner_audit_logs IS 'Comprehensive audit trail for all owner-related actions';

-- Grant necessary permissions on the schema
GRANT USAGE ON SCHEMA owner TO maggi_user;
GRANT ALL ON ALL TABLES IN SCHEMA owner TO maggi_user;
GRANT ALL ON ALL SEQUENCES IN SCHEMA owner TO maggi_user;