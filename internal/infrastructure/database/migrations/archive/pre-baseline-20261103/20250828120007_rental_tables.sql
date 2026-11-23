-- +goose Up
-- +goose StatementBegin
-- Create rental schema tables

-- Leases table
CREATE TABLE rental.leases (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    lease_number VARCHAR(100) UNIQUE NOT NULL,
    
    -- Related entities
    property_id UUID NOT NULL,
    tenant_profile_id UUID NOT NULL,
    
    -- Lease details
    lease_type VARCHAR(50) NOT NULL CHECK (lease_type IN ('residential', 'commercial', 'short_term', 'vacation')),
    status rental.lease_status NOT NULL DEFAULT 'pending',
    
    -- Dates
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    move_in_date DATE,
    move_out_date DATE,
    renewal_date DATE,
    termination_date DATE,
    
    -- Financial terms
    monthly_rent DECIMAL(15, 2) NOT NULL,
    security_deposit DECIMAL(15, 2) DEFAULT 0,
    last_month_rent DECIMAL(15, 2) DEFAULT 0,
    pet_deposit DECIMAL(15, 2) DEFAULT 0,
    currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Payment terms
    payment_day INTEGER DEFAULT 1 CHECK (payment_day >= 1 AND payment_day <= 31),
    grace_period_days INTEGER DEFAULT 5,
    late_fee_amount DECIMAL(15, 2) DEFAULT 0,
    late_fee_percentage DECIMAL(5, 2) DEFAULT 0,
    
    -- Terms and conditions
    terms JSONB DEFAULT '{}',
    special_conditions TEXT,
    utilities_included JSONB DEFAULT '[]',
    
    -- Auto-renewal
    auto_renew BOOLEAN DEFAULT FALSE,
    renewal_notice_days INTEGER DEFAULT 30,
    
    -- Documents
    contract_url TEXT,
    signed_at TIMESTAMP WITH TIME ZONE,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Tenant profiles (renters)
CREATE TABLE rental.tenant_profiles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Personal information
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(50) NOT NULL,
    secondary_phone VARCHAR(50),
    
    -- Identification
    id_type VARCHAR(50),
    id_number VARCHAR(100),
    id_expiry_date DATE,
    date_of_birth DATE,
    nationality VARCHAR(100),
    
    -- Address (previous)
    previous_address JSONB,
    
    -- Employment
    employment_status VARCHAR(50),
    employer_name VARCHAR(255),
    employer_phone VARCHAR(50),
    monthly_income DECIMAL(15, 2),
    income_verified BOOLEAN DEFAULT FALSE,
    
    -- Emergency contact
    emergency_contact_name VARCHAR(255),
    emergency_contact_phone VARCHAR(50),
    emergency_contact_relationship VARCHAR(100),
    
    -- References
    tenant_references JSONB DEFAULT '[]',
    
    -- Credit check
    credit_score INTEGER,
    credit_check_date DATE,
    credit_check_status VARCHAR(50),
    
    -- Status
    status VARCHAR(50) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'blacklisted')),
    blacklist_reason TEXT,
    
    -- Notes
    notes TEXT,
    tags JSONB DEFAULT '[]',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- Rent payments
CREATE TABLE rental.rent_payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    lease_id UUID NOT NULL REFERENCES rental.leases(id) ON DELETE CASCADE,
    payment_id UUID,
    
    -- Payment details
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    due_date DATE NOT NULL,
    
    -- Amounts
    rent_amount DECIMAL(15, 2) NOT NULL,
    late_fee DECIMAL(15, 2) DEFAULT 0,
    other_charges DECIMAL(15, 2) DEFAULT 0,
    total_amount DECIMAL(15, 2) NOT NULL,
    paid_amount DECIMAL(15, 2) DEFAULT 0,
    balance DECIMAL(15, 2) GENERATED ALWAYS AS (total_amount - paid_amount) STORED,
    
    -- Payment information
    payment_date DATE,
    payment_method VARCHAR(50),
    reference_number VARCHAR(255),
    
    -- Status
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'partial', 'paid', 'overdue', 'waived')),
    
    -- Late payment tracking
    days_late INTEGER DEFAULT 0,
    late_notice_sent BOOLEAN DEFAULT FALSE,
    late_notice_sent_at TIMESTAMP WITH TIME ZONE,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL
);

-- Lease renewals
CREATE TABLE rental.lease_renewals (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    original_lease_id UUID NOT NULL REFERENCES rental.leases(id),
    new_lease_id UUID REFERENCES rental.leases(id),
    
    -- Renewal details
    renewal_type VARCHAR(50) NOT NULL CHECK (renewal_type IN ('automatic', 'negotiated', 'extension')),
    proposed_start_date DATE NOT NULL,
    proposed_end_date DATE NOT NULL,
    proposed_rent DECIMAL(15, 2) NOT NULL,
    rent_increase_amount DECIMAL(15, 2),
    rent_increase_percentage DECIMAL(5, 2),
    
    -- Status
    status VARCHAR(50) DEFAULT 'proposed' CHECK (status IN ('proposed', 'negotiating', 'accepted', 'rejected', 'expired')),
    
    -- Communication
    proposal_sent_at TIMESTAMP WITH TIME ZONE,
    response_received_at TIMESTAMP WITH TIME ZONE,
    tenant_response TEXT,
    landlord_notes TEXT,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL
);

-- Create indexes
CREATE INDEX idx_leases_tenant_id ON rental.leases(tenant_id);
CREATE INDEX idx_leases_property ON rental.leases(property_id);
CREATE INDEX idx_leases_tenant_profile ON rental.leases(tenant_profile_id);
CREATE INDEX idx_leases_status ON rental.leases(status);
CREATE INDEX idx_leases_start_date ON rental.leases(start_date);
CREATE INDEX idx_leases_end_date ON rental.leases(end_date);

CREATE INDEX idx_tenant_profiles_tenant ON rental.tenant_profiles(tenant_id);
CREATE INDEX idx_tenant_profiles_email ON rental.tenant_profiles(email);
CREATE INDEX idx_tenant_profiles_status ON rental.tenant_profiles(status);

CREATE INDEX idx_rent_payments_lease ON rental.rent_payments(lease_id);
CREATE INDEX idx_rent_payments_due_date ON rental.rent_payments(due_date);
CREATE INDEX idx_rent_payments_status ON rental.rent_payments(status);
CREATE INDEX idx_rent_payments_period ON rental.rent_payments(period_start, period_end);

CREATE INDEX idx_lease_renewals_original ON rental.lease_renewals(original_lease_id);
CREATE INDEX idx_lease_renewals_new ON rental.lease_renewals(new_lease_id) WHERE new_lease_id IS NOT NULL;
CREATE INDEX idx_lease_renewals_status ON rental.lease_renewals(status);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS rental.lease_renewals;
DROP TABLE IF EXISTS rental.rent_payments;
DROP TABLE IF EXISTS rental.tenant_profiles;
DROP TABLE IF EXISTS rental.leases;
-- +goose StatementEnd