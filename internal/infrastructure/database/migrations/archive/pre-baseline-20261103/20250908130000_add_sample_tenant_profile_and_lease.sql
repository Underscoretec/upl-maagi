-- +goose Up
-- +goose StatementBegin
-- =====================================================
-- Add Sample Tenant Profile and Lease Migration
-- =====================================================
-- This migration adds a sample tenant profile and lease for tenant01@maagi-demo.com
-- to enable testing of the maintenance request workflow
-- =====================================================

-- Insert sample tenant profile for tenant01
INSERT INTO rental.tenant_profiles (
    id, 
    tenant_id, 
    first_name, 
    last_name, 
    email, 
    phone, 
    secondary_phone,
    id_type,
    id_number,
    date_of_birth,
    employment_status,
    employer_name,
    monthly_income,
    emergency_contact_name,
    emergency_contact_phone,
    previous_address,
    created_at, 
    updated_at, 
    created_by, 
    updated_by
) VALUES (
    '550e8400-e29b-41d4-a716-446655440300',
    '550e8400-e29b-41d4-a716-446655440001',
    'John',
    'Tenant',
    'tenant01@maagi-demo.com',
    '+221 77 123 4567',
    '+221 33 123 4567',
    'national_id',
    'SN123456789',
    '1990-01-15',
    'employed',
    'Tech Company Ltd',
    500000.00,
    'Jane Tenant',
    '+221 77 987 6543',
    '{"street": "Old Street", "city": "Dakar", "country": "Senegal"}',
    NOW(),
    NOW(),
    '550e8400-e29b-41d4-a716-446655440001',
    '550e8400-e29b-41d4-a716-446655440001'
) ON CONFLICT (id) DO NOTHING;

-- Insert sample lease for tenant01 at Villa Moderne à Almadies
INSERT INTO rental.leases (
    id,
    tenant_id,
    lease_number,
    property_id,
    tenant_profile_id,
    lease_type,
    status,
    start_date,
    end_date,
    monthly_rent,
    security_deposit,
    currency,
    payment_day,
    grace_period_days,
    late_fee_percentage,
    renewal_notice_days,
    auto_renew,
    terms,
    utilities_included,
    contract_url,
    signed_at,
    created_at,
    updated_at,
    created_by,
    updated_by
) VALUES (
    '550e8400-e29b-41d4-a716-446655440500',
    '550e8400-e29b-41d4-a716-446655440001',
    'LEASE-2024-001',
    '550e8400-e29b-41d4-a716-446655440400', -- Villa Moderne à Almadies
    '550e8400-e29b-41d4-a716-446655440300', -- Reference to tenant profile
    'residential',
    'active',
    '2024-01-01',
    '2024-12-31',
    350000.00,
    700000.00,
    'XOF',
    1,
    5,
    5.0,
    30,
    false,
    '{
        "max_occupants": 4,
        "pets_allowed": true,
        "smoking_allowed": false
    }',
    '["water", "electricity"]',
    'https://example.com/contracts/lease-villa-moderne.pdf',
    '2023-12-15',
    NOW(),
    NOW(),
    '550e8400-e29b-41d4-a716-446655440001',
    '550e8400-e29b-41d4-a716-446655440001'
) ON CONFLICT (id) DO NOTHING;

-- Create initial rent payment records for the lease
INSERT INTO rental.rent_payments (
    id,
    lease_id,
    period_start,
    period_end,
    due_date,
    rent_amount,
    total_amount,
    paid_amount,
    status,
    payment_method,
    reference_number,
    payment_date,
    created_at,
    updated_at,
    created_by
) VALUES 
-- January 2024 payment (paid)
(
    '550e8400-e29b-41d4-a716-446655440600',
    '550e8400-e29b-41d4-a716-446655440500',
    '2024-01-01',
    '2024-01-31',
    '2024-01-01',
    350000.00,
    350000.00,
    350000.00,
    'paid',
    'bank_transfer',
    'TXN-2024-01-001',
    '2024-01-01',
    NOW(),
    NOW(),
    '550e8400-e29b-41d4-a716-446655440001'
),
-- February 2024 payment (paid)
(
    '550e8400-e29b-41d4-a716-446655440601',
    '550e8400-e29b-41d4-a716-446655440500',
    '2024-02-01',
    '2024-02-29',
    '2024-02-01',
    350000.00,
    350000.00,
    350000.00,
    'paid',
    'bank_transfer',
    'TXN-2024-02-001',
    '2024-02-01',
    NOW(),
    NOW(),
    '550e8400-e29b-41d4-a716-446655440001'
),
-- September 2024 payment (pending - current month)
(
    '550e8400-e29b-41d4-a716-446655440608',
    '550e8400-e29b-41d4-a716-446655440500',
    '2024-09-01',
    '2024-09-30',
    '2024-09-01',
    350000.00,
    350000.00,
    0.00,
    'pending',
    null,
    null,
    null,
    NOW(),
    NOW(),
    '550e8400-e29b-41d4-a716-446655440001'
) ON CONFLICT (id) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove sample rent payments
DELETE FROM rental.rent_payments WHERE lease_id = '550e8400-e29b-41d4-a716-446655440500';

-- Remove sample lease
DELETE FROM rental.leases WHERE id = '550e8400-e29b-41d4-a716-446655440500';

-- Remove sample tenant profile
DELETE FROM rental.tenant_profiles WHERE id = '550e8400-e29b-41d4-a716-446655440300';
-- +goose StatementEnd