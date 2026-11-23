-- MAAGI Rental Module - Database Schema Migration
-- This script creates all rental-related tables with proper indexes and security

\echo 'Creating rental module tables and constraints...';

-- Create rental schema enums first
CREATE TYPE rental.lease_status AS ENUM (
    'draft', 'pending', 'active', 'expired', 'terminated', 'renewed', 'cancelled'
);

CREATE TYPE rental.payment_status AS ENUM (
    'pending', 'paid', 'overdue', 'partial', 'cancelled', 'refunded'
);

CREATE TYPE rental.verification_status AS ENUM (
    'pending', 'verified', 'rejected', 'incomplete', 'expired'
);

-- Create tenant_profiles table
CREATE TABLE rental.tenant_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version BIGINT DEFAULT 0,
    
    -- Tenant isolation (CRITICAL)
    tenant_id UUID NOT NULL,
    
    -- Basic identity (references User from auth module)
    tenant_user_id UUID NOT NULL,
    
    -- Personal information
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    date_of_birth DATE,
    
    -- Emergency contact
    emergency_contact JSONB DEFAULT '{}',
    
    -- Employment information
    employment_info JSONB DEFAULT '{}',
    
    -- Financial information
    monthly_income JSONB, -- Money object
    credit_score INTEGER CHECK (credit_score >= 300 AND credit_score <= 850),
    bank_info JSONB DEFAULT '{}',
    
    -- Rental history
    rental_history JSONB DEFAULT '[]',
    
    -- References
    references JSONB DEFAULT '[]',
    
    -- Documents
    documents JSONB DEFAULT '{}',
    
    -- Verification
    verification_status rental.verification_status DEFAULT 'pending',
    verified_at TIMESTAMPTZ,
    verification_notes TEXT,
    
    -- Preferences
    rental_preferences JSONB DEFAULT '{}',
    
    -- Background check
    background_check_status VARCHAR(20) DEFAULT 'pending',
    background_check_date TIMESTAMPTZ,
    background_check_provider VARCHAR(100),
    
    -- Audit fields
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT chk_tenant_profiles_email_format CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'),
    CONSTRAINT chk_tenant_profiles_phone_format CHECK (phone ~ '^\+?221[0-9]{8,9}$|^[0-9]{9}$')
);

-- Create leases table
CREATE TABLE rental.leases (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version BIGINT DEFAULT 0,
    
    -- Tenant isolation (CRITICAL)
    tenant_id UUID NOT NULL,
    
    -- Core relationships
    property_id UUID NOT NULL,
    tenant_id_ref UUID NOT NULL, -- References tenant_user_id, not tenant_id
    landlord_id UUID NOT NULL,   -- User ID of the landlord
    
    -- Financial terms
    monthly_rent JSONB NOT NULL, -- Money object
    security_deposit JSONB NOT NULL, -- Money object
    
    -- Timeline
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    signed_date TIMESTAMPTZ,
    move_in_date TIMESTAMPTZ,
    move_out_date TIMESTAMPTZ,
    
    -- Terms and conditions
    lease_terms JSONB NOT NULL DEFAULT '{}',
    rental_conditions JSONB DEFAULT '{}',
    
    -- Status
    status rental.lease_status DEFAULT 'draft',
    
    -- Document management
    contract_url TEXT,
    signed_contract_url TEXT,
    
    -- Renewal information
    renewed_from_lease_id UUID,
    renewed_to_lease_id UUID,
    
    -- Termination information
    termination_reason TEXT,
    termination_date TIMESTAMPTZ,
    termination_notice_days INTEGER,
    
    -- Audit fields
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT chk_leases_dates CHECK (end_date > start_date),
    CONSTRAINT chk_leases_move_dates CHECK (
        move_in_date IS NULL OR move_in_date >= start_date
    ),
    CONSTRAINT chk_leases_termination_notice CHECK (
        termination_notice_days IS NULL OR termination_notice_days >= 0
    ),
    
    -- Foreign key constraints (if tables exist)
    -- CONSTRAINT fk_leases_property FOREIGN KEY (property_id) REFERENCES properties(id),
    -- CONSTRAINT fk_leases_tenant FOREIGN KEY (tenant_id_ref) REFERENCES users(id),
    -- CONSTRAINT fk_leases_landlord FOREIGN KEY (landlord_id) REFERENCES users(id),
    CONSTRAINT fk_leases_renewed_from FOREIGN KEY (renewed_from_lease_id) REFERENCES rental.leases(id),
    CONSTRAINT fk_leases_renewed_to FOREIGN KEY (renewed_to_lease_id) REFERENCES rental.leases(id)
);

-- Create rent_payments table
CREATE TABLE rental.rent_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version BIGINT DEFAULT 0,
    
    -- Tenant isolation (CRITICAL)
    tenant_id UUID NOT NULL,
    
    -- Relationships
    lease_id UUID NOT NULL,
    
    -- Payment details
    amount_due JSONB NOT NULL, -- Money object
    amount_paid JSONB DEFAULT '{"amount": 0, "currency": "XOF"}', -- Money object
    
    -- Timeline
    due_date DATE NOT NULL,
    paid_date TIMESTAMPTZ,
    
    -- Status and processing
    status rental.payment_status DEFAULT 'pending',
    payment_method VARCHAR(50),
    
    -- Late fees
    late_fee_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}', -- Money object
    late_fee_applied BOOLEAN DEFAULT FALSE,
    
    -- Integration with financial module
    financial_transaction_id UUID,
    
    -- Payment processing
    external_transaction_id VARCHAR(100),
    processor_response TEXT,
    
    -- Notes
    payment_notes TEXT,
    
    -- Audit fields
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT chk_rent_payments_dates CHECK (
        paid_date IS NULL OR paid_date >= created_at
    ),
    
    -- Foreign key constraints
    CONSTRAINT fk_rent_payments_lease FOREIGN KEY (lease_id) REFERENCES rental.leases(id) ON DELETE CASCADE
);

-- Create lease_documents table for document management
CREATE TABLE rental.lease_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Tenant isolation
    tenant_id UUID NOT NULL,
    
    -- Relationships
    lease_id UUID NOT NULL,
    
    -- Document info
    document_type VARCHAR(50) NOT NULL, -- 'lease_agreement', 'addendum', 'inspection_report', etc.
    document_name VARCHAR(255) NOT NULL,
    file_url TEXT NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    
    -- Versioning
    version_number INTEGER DEFAULT 1,
    is_active BOOLEAN DEFAULT TRUE,
    
    -- Signatures
    signed_by_tenant BOOLEAN DEFAULT FALSE,
    signed_by_landlord BOOLEAN DEFAULT FALSE,
    tenant_signature_date TIMESTAMPTZ,
    landlord_signature_date TIMESTAMPTZ,
    
    -- Audit
    uploaded_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT fk_lease_documents_lease FOREIGN KEY (lease_id) REFERENCES rental.leases(id) ON DELETE CASCADE
);

-- Create lease_renewals table for tracking renewal history
CREATE TABLE rental.lease_renewals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Tenant isolation
    tenant_id UUID NOT NULL,
    
    -- Relationships
    original_lease_id UUID NOT NULL,
    new_lease_id UUID NOT NULL,
    
    -- Renewal details
    renewal_date TIMESTAMPTZ NOT NULL,
    new_end_date DATE NOT NULL,
    rent_increase_percentage INTEGER DEFAULT 0, -- in basis points
    new_monthly_rent JSONB, -- Money object
    
    -- Terms changes
    terms_changed BOOLEAN DEFAULT FALSE,
    terms_change_summary TEXT,
    
    -- Approval
    approved_by UUID,
    approved_at TIMESTAMPTZ,
    
    -- Audit
    created_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT fk_lease_renewals_original FOREIGN KEY (original_lease_id) REFERENCES rental.leases(id),
    CONSTRAINT fk_lease_renewals_new FOREIGN KEY (new_lease_id) REFERENCES rental.leases(id),
    CONSTRAINT chk_lease_renewals_rent_increase CHECK (rent_increase_percentage >= 0)
);

-- Create maintenance_requests table (rental-specific)
CREATE TABLE rental.maintenance_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Tenant isolation
    tenant_id UUID NOT NULL,
    
    -- Relationships
    lease_id UUID NOT NULL,
    property_id UUID NOT NULL,
    
    -- Request details
    request_type VARCHAR(50) NOT NULL, -- 'plumbing', 'electrical', 'heating', 'general', etc.
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    priority VARCHAR(20) DEFAULT 'medium', -- 'low', 'medium', 'high', 'emergency'
    
    -- Status
    status VARCHAR(20) DEFAULT 'open', -- 'open', 'in_progress', 'completed', 'cancelled'
    
    -- Assignment
    assigned_to UUID,
    assigned_at TIMESTAMPTZ,
    
    -- Resolution
    resolved_at TIMESTAMPTZ,
    resolution_notes TEXT,
    
    -- Cost tracking
    estimated_cost JSONB, -- Money object
    actual_cost JSONB,    -- Money object
    
    -- Photos/documents
    photos JSONB DEFAULT '[]', -- Array of file URLs
    documents JSONB DEFAULT '[]', -- Array of file URLs
    
    -- Audit
    requested_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT fk_maintenance_requests_lease FOREIGN KEY (lease_id) REFERENCES rental.leases(id),
    CONSTRAINT chk_maintenance_requests_priority CHECK (priority IN ('low', 'medium', 'high', 'emergency')),
    CONSTRAINT chk_maintenance_requests_status CHECK (status IN ('open', 'in_progress', 'completed', 'cancelled'))
);

\echo 'Creating indexes for optimal performance...';

-- Tenant Profiles Indexes
CREATE INDEX idx_tenant_profiles_tenant_id ON rental.tenant_profiles(tenant_id);
CREATE INDEX idx_tenant_profiles_tenant_user_id ON rental.tenant_profiles(tenant_id, tenant_user_id);
CREATE INDEX idx_tenant_profiles_email ON rental.tenant_profiles(tenant_id, email);
CREATE INDEX idx_tenant_profiles_phone ON rental.tenant_profiles(tenant_id, phone);
CREATE INDEX idx_tenant_profiles_verification ON rental.tenant_profiles(tenant_id, verification_status);
CREATE INDEX idx_tenant_profiles_name ON rental.tenant_profiles(tenant_id, last_name, first_name);
CREATE INDEX idx_tenant_profiles_created_at ON rental.tenant_profiles(tenant_id, created_at DESC);

-- Leases Indexes (CRITICAL for performance)
CREATE INDEX idx_leases_tenant_id ON rental.leases(tenant_id);
CREATE INDEX idx_leases_property ON rental.leases(tenant_id, property_id);
CREATE INDEX idx_leases_tenant_ref ON rental.leases(tenant_id, tenant_id_ref);
CREATE INDEX idx_leases_landlord ON rental.leases(tenant_id, landlord_id);
CREATE INDEX idx_leases_status ON rental.leases(tenant_id, status);
CREATE INDEX idx_leases_dates ON rental.leases(tenant_id, start_date, end_date);
CREATE INDEX idx_leases_start_date ON rental.leases(tenant_id, start_date DESC);
CREATE INDEX idx_leases_end_date ON rental.leases(tenant_id, end_date);
CREATE INDEX idx_leases_created_at ON rental.leases(tenant_id, created_at DESC);
CREATE INDEX idx_leases_active ON rental.leases(tenant_id, status) WHERE status = 'active';
CREATE INDEX idx_leases_expiring ON rental.leases(tenant_id, end_date) WHERE status = 'active';

-- Rent Payments Indexes
CREATE INDEX idx_rent_payments_tenant_id ON rental.rent_payments(tenant_id);
CREATE INDEX idx_rent_payments_lease ON rental.rent_payments(tenant_id, lease_id);
CREATE INDEX idx_rent_payments_due_date ON rental.rent_payments(tenant_id, due_date);
CREATE INDEX idx_rent_payments_status ON rental.rent_payments(tenant_id, status);
CREATE INDEX idx_rent_payments_paid_date ON rental.rent_payments(tenant_id, paid_date DESC) WHERE paid_date IS NOT NULL;
CREATE INDEX idx_rent_payments_overdue ON rental.rent_payments(tenant_id, due_date) WHERE status IN ('pending', 'overdue');
CREATE INDEX idx_rent_payments_financial ON rental.rent_payments(tenant_id, financial_transaction_id) WHERE financial_transaction_id IS NOT NULL;
CREATE INDEX idx_rent_payments_external ON rental.rent_payments(external_transaction_id) WHERE external_transaction_id IS NOT NULL;

-- Lease Documents Indexes
CREATE INDEX idx_lease_documents_tenant_id ON rental.lease_documents(tenant_id);
CREATE INDEX idx_lease_documents_lease ON rental.lease_documents(tenant_id, lease_id);
CREATE INDEX idx_lease_documents_type ON rental.lease_documents(tenant_id, document_type);
CREATE INDEX idx_lease_documents_active ON rental.lease_documents(tenant_id, lease_id, is_active) WHERE is_active = TRUE;

-- Lease Renewals Indexes
CREATE INDEX idx_lease_renewals_tenant_id ON rental.lease_renewals(tenant_id);
CREATE INDEX idx_lease_renewals_original ON rental.lease_renewals(tenant_id, original_lease_id);
CREATE INDEX idx_lease_renewals_new ON rental.lease_renewals(tenant_id, new_lease_id);
CREATE INDEX idx_lease_renewals_date ON rental.lease_renewals(tenant_id, renewal_date DESC);

-- Maintenance Requests Indexes
CREATE INDEX idx_maintenance_requests_tenant_id ON rental.maintenance_requests(tenant_id);
CREATE INDEX idx_maintenance_requests_lease ON rental.maintenance_requests(tenant_id, lease_id);
CREATE INDEX idx_maintenance_requests_property ON rental.maintenance_requests(tenant_id, property_id);
CREATE INDEX idx_maintenance_requests_status ON rental.maintenance_requests(tenant_id, status);
CREATE INDEX idx_maintenance_requests_priority ON rental.maintenance_requests(tenant_id, priority);
CREATE INDEX idx_maintenance_requests_assigned ON rental.maintenance_requests(tenant_id, assigned_to) WHERE assigned_to IS NOT NULL;
CREATE INDEX idx_maintenance_requests_created ON rental.maintenance_requests(tenant_id, created_at DESC);

\echo 'Setting up Row Level Security (RLS) for tenant isolation...';

-- Enable RLS on all rental tables
ALTER TABLE rental.tenant_profiles ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.leases ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.rent_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.lease_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.lease_renewals ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.maintenance_requests ENABLE ROW LEVEL SECURITY;

-- Create RLS policies for tenant isolation
-- Tenant Profiles
CREATE POLICY tenant_isolation_tenant_profiles ON rental.tenant_profiles
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Leases
CREATE POLICY tenant_isolation_leases ON rental.leases
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Rent Payments
CREATE POLICY tenant_isolation_rent_payments ON rental.rent_payments
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Lease Documents
CREATE POLICY tenant_isolation_lease_documents ON rental.lease_documents
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Lease Renewals
CREATE POLICY tenant_isolation_lease_renewals ON rental.lease_renewals
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Maintenance Requests
CREATE POLICY tenant_isolation_maintenance_requests ON rental.maintenance_requests
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

\echo 'Creating rental module statistics views...';

-- Lease statistics view
CREATE VIEW rental.lease_statistics AS
SELECT 
    tenant_id,
    COUNT(*) as total_leases,
    COUNT(*) FILTER (WHERE status = 'active') as active_leases,
    COUNT(*) FILTER (WHERE status = 'expired') as expired_leases,
    COUNT(*) FILTER (WHERE status = 'terminated') as terminated_leases,
    AVG(CAST(monthly_rent->>'amount' AS NUMERIC)) as avg_monthly_rent,
    SUM(CAST(monthly_rent->>'amount' AS NUMERIC)) as total_rental_value,
    MIN(start_date) as earliest_lease_start,
    MAX(end_date) as latest_lease_end
FROM rental.leases
GROUP BY tenant_id;

-- Payment statistics view
CREATE VIEW rental.payment_statistics AS
SELECT 
    rp.tenant_id,
    COUNT(*) as total_payments,
    COUNT(*) FILTER (WHERE status = 'paid') as paid_payments,
    COUNT(*) FILTER (WHERE status = 'overdue') as overdue_payments,
    COUNT(*) FILTER (WHERE status = 'pending') as pending_payments,
    SUM(CAST(amount_due->>'amount' AS NUMERIC)) as total_due,
    SUM(CAST(amount_paid->>'amount' AS NUMERIC)) as total_collected,
    SUM(CAST(late_fee_amount->>'amount' AS NUMERIC)) as total_late_fees,
    AVG(CASE 
        WHEN paid_date IS NOT NULL AND due_date IS NOT NULL 
        THEN EXTRACT(epoch FROM (paid_date::date - due_date)) / 86400 
    END) as avg_payment_delay_days
FROM rental.rent_payments rp
GROUP BY rp.tenant_id;

-- Tenant profile statistics view
CREATE VIEW rental.tenant_statistics AS
SELECT 
    tenant_id,
    COUNT(*) as total_profiles,
    COUNT(*) FILTER (WHERE verification_status = 'verified') as verified_profiles,
    COUNT(*) FILTER (WHERE verification_status = 'pending') as pending_profiles,
    COUNT(*) FILTER (WHERE verification_status = 'rejected') as rejected_profiles,
    AVG(CASE 
        WHEN monthly_income IS NOT NULL 
        THEN CAST(monthly_income->>'amount' AS NUMERIC) 
    END) as avg_monthly_income,
    COUNT(*) FILTER (WHERE background_check_status = 'passed') as background_checks_passed
FROM rental.tenant_profiles
GROUP BY tenant_id;

\echo 'Creating rental module helper functions...';

-- Function to calculate lease duration in months
CREATE OR REPLACE FUNCTION rental.calculate_lease_duration_months(start_date DATE, end_date DATE)
RETURNS INTEGER AS $$
BEGIN
    RETURN EXTRACT(YEAR FROM AGE(end_date, start_date)) * 12 + 
           EXTRACT(MONTH FROM AGE(end_date, start_date));
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Function to check if a lease is expiring soon
CREATE OR REPLACE FUNCTION rental.is_lease_expiring_soon(lease_id UUID, days_threshold INTEGER DEFAULT 30)
RETURNS BOOLEAN AS $$
DECLARE
    lease_end_date DATE;
BEGIN
    SELECT end_date INTO lease_end_date 
    FROM rental.leases 
    WHERE id = lease_id AND status = 'active';
    
    IF lease_end_date IS NULL THEN
        RETURN FALSE;
    END IF;
    
    RETURN lease_end_date <= CURRENT_DATE + INTERVAL '1 day' * days_threshold;
END;
$$ LANGUAGE plpgsql STABLE;

-- Function to calculate total rent collected for a lease
CREATE OR REPLACE FUNCTION rental.get_lease_total_collected(lease_id UUID)
RETURNS NUMERIC AS $$
BEGIN
    RETURN COALESCE(
        (SELECT SUM(CAST(amount_paid->>'amount' AS NUMERIC))
         FROM rental.rent_payments 
         WHERE lease_id = get_lease_total_collected.lease_id),
        0
    );
END;
$$ LANGUAGE plpgsql STABLE;

-- Function to get overdue payments for a tenant
CREATE OR REPLACE FUNCTION rental.get_overdue_payments(tenant_uuid UUID)
RETURNS TABLE(payment_id UUID, lease_id UUID, amount_due NUMERIC, days_overdue INTEGER) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        rp.id,
        rp.lease_id,
        CAST(rp.amount_due->>'amount' AS NUMERIC),
        EXTRACT(days FROM (CURRENT_DATE - rp.due_date))::INTEGER
    FROM rental.rent_payments rp
    WHERE rp.tenant_id = tenant_uuid
      AND rp.status IN ('pending', 'overdue', 'partial')
      AND rp.due_date < CURRENT_DATE;
END;
$$ LANGUAGE plpgsql STABLE;

-- Function to update payment status based on due date
CREATE OR REPLACE FUNCTION rental.update_overdue_payments()
RETURNS INTEGER AS $$
DECLARE
    updated_count INTEGER;
BEGIN
    UPDATE rental.rent_payments 
    SET status = 'overdue', updated_at = NOW()
    WHERE status = 'pending' 
      AND due_date < CURRENT_DATE;
    
    GET DIAGNOSTICS updated_count = ROW_COUNT;
    RETURN updated_count;
END;
$$ LANGUAGE plpgsql;

-- Function to generate rent payment schedule for a lease
CREATE OR REPLACE FUNCTION rental.generate_payment_schedule(lease_uuid UUID)
RETURNS TABLE(due_date DATE, amount NUMERIC, payment_type TEXT) AS $$
DECLARE
    lease_record RECORD;
    current_date DATE;
    payment_day INTEGER;
    monthly_amount NUMERIC;
BEGIN
    -- Get lease details
    SELECT l.start_date, l.end_date, l.monthly_rent, l.lease_terms
    INTO lease_record
    FROM rental.leases l
    WHERE l.id = lease_uuid;
    
    IF NOT FOUND THEN
        RETURN;
    END IF;
    
    monthly_amount := CAST(lease_record.monthly_rent->>'amount' AS NUMERIC);
    payment_day := COALESCE(CAST(lease_record.lease_terms->>'payment_day' AS INTEGER), 1);
    
    current_date := DATE_TRUNC('month', lease_record.start_date) + 
                    INTERVAL '1 month' * FLOOR(EXTRACT(day FROM lease_record.start_date - 1) / payment_day) +
                    INTERVAL '1 day' * (payment_day - 1);
    
    -- Generate monthly payments
    WHILE current_date <= lease_record.end_date LOOP
        due_date := current_date;
        amount := monthly_amount;
        payment_type := 'rent';
        
        RETURN NEXT;
        
        current_date := current_date + INTERVAL '1 month';
    END LOOP;
END;
$$ LANGUAGE plpgsql STABLE;

\echo 'Granting permissions to application user...';

-- Grant permissions on tables
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA rental TO maggi_user;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA rental TO maggi_user;

-- Grant permissions on views
GRANT SELECT ON rental.lease_statistics TO maggi_user;
GRANT SELECT ON rental.payment_statistics TO maggi_user;
GRANT SELECT ON rental.tenant_statistics TO maggi_user;

-- Grant execute on functions
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA rental TO maggi_user;

\echo 'Adding table comments for documentation...';

-- Table comments
COMMENT ON TABLE rental.tenant_profiles IS 'Detailed tenant profiles for rental applications and tenant management';
COMMENT ON TABLE rental.leases IS 'Central lease agreements with comprehensive lifecycle management';
COMMENT ON TABLE rental.rent_payments IS 'Individual rent payments tracking with status and late fee management';
COMMENT ON TABLE rental.lease_documents IS 'Document management for lease agreements and related paperwork';
COMMENT ON TABLE rental.lease_renewals IS 'Lease renewal tracking and history';
COMMENT ON TABLE rental.maintenance_requests IS 'Rental property maintenance requests from tenants';

-- Critical column comments
COMMENT ON COLUMN rental.leases.tenant_id IS 'CRITICAL: Tenant organization ID for multi-tenant isolation';
COMMENT ON COLUMN rental.leases.tenant_id_ref IS 'References the actual tenant user ID, not the tenant organization';
COMMENT ON COLUMN rental.rent_payments.tenant_id IS 'CRITICAL: Tenant organization ID for multi-tenant isolation';
COMMENT ON COLUMN rental.tenant_profiles.tenant_id IS 'CRITICAL: Tenant organization ID for multi-tenant isolation';

\echo 'Creating triggers for automatic timestamp updates...';

-- Function to update the updated_at timestamp
CREATE OR REPLACE FUNCTION rental.update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create triggers for all tables with updated_at column
CREATE TRIGGER update_tenant_profiles_updated_at
    BEFORE UPDATE ON rental.tenant_profiles
    FOR EACH ROW EXECUTE FUNCTION rental.update_updated_at_column();

CREATE TRIGGER update_leases_updated_at
    BEFORE UPDATE ON rental.leases
    FOR EACH ROW EXECUTE FUNCTION rental.update_updated_at_column();

CREATE TRIGGER update_rent_payments_updated_at
    BEFORE UPDATE ON rental.rent_payments
    FOR EACH ROW EXECUTE FUNCTION rental.update_updated_at_column();

CREATE TRIGGER update_lease_documents_updated_at
    BEFORE UPDATE ON rental.lease_documents
    FOR EACH ROW EXECUTE FUNCTION rental.update_updated_at_column();

CREATE TRIGGER update_maintenance_requests_updated_at
    BEFORE UPDATE ON rental.maintenance_requests
    FOR EACH ROW EXECUTE FUNCTION rental.update_updated_at_column();

\echo 'Rental module database schema created successfully!';
\echo '';
\echo 'Summary:';
\echo '- 6 main tables created with proper relationships';
\echo '- 35+ performance indexes created';
\echo '- Row Level Security (RLS) enabled for tenant isolation';
\echo '- 3 statistics views for reporting';
\echo '- 7 utility functions for business logic';
\echo '- Automatic timestamp triggers';
\echo '- Comprehensive constraints and validations';
\echo '';
\echo 'Next steps:';
\echo '1. Test the schema with sample data';
\echo '2. Implement repository layer';
\echo '3. Create integration tests';
\echo '4. Set up monitoring for RLS policies';