-- MAAGI Owner Seeding
-- This script creates owner records based on users with 'owner' user_type

-- Create owners based on existing users with 'owner' user_type
INSERT INTO owner.owners (id, tenant_id, created_by, updated_by, created_at, updated_at,
                         first_name, last_name, email, phone, owner_type, status, verification_status) VALUES

-- Amadou Diop (Property Owner)
('550e8400-e29b-41d4-a716-446655440302', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', 
 NOW(), NOW(), 'Amadou', 'Diop', 'amadou.diop@example.com', '+221771234569', 'individual', 'active', 'verified'),

-- Fatou Sall (Property Owner)  
('550e8400-e29b-41d4-a716-446655440303', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300',
 NOW(), NOW(), 'Fatou', 'Sall', 'fatou.sall@example.com', '+221771234570', 'individual', 'active', 'verified'),

-- Ousmane Ba (Property Owner)
('550e8400-e29b-41d4-a716-446655440304', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300',
 NOW(), NOW(), 'Ousmane', 'Ba', 'ousmane.ba@example.com', '+221771234571', 'individual', 'active', 'verified'),

ON CONFLICT (id) DO NOTHING;

-- Additional demo owner for testing (Company)
-- Insert with all required fields for corporate
INSERT INTO owner.owners (id, tenant_id, created_by, updated_by, created_at, updated_at,
                         company_name, manager_name, email, phone, owner_type, status, verification_status) VALUES
('11111111-2222-3333-4444-555555555555', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300',
 NOW(), NOW(), 'Senegal Properties Ltd', 'Amadou Test Manager', 'amadou.test@example.com', '+221771234999', 'corporate', 'active', 'pending')

ON CONFLICT (id) DO NOTHING;

-- Create sample bank accounts for owners
INSERT INTO owner.owner_bank_accounts (id, owner_id, account_name, bank_name, account_number, is_primary, status, verification_status) VALUES

-- Bank accounts for Amadou Diop
('ba000001-1111-2222-3333-444444444444', '550e8400-e29b-41d4-a716-446655440302', 'Amadou Diop', 'Banque Agricole', '0012345678901', true, 'active', 'verified'),

-- Bank accounts for Fatou Sall
('ba000002-1111-2222-3333-444444444444', '550e8400-e29b-41d4-a716-446655440303', 'Fatou Sall', 'SGBS', '0098765432109', true, 'active', 'verified'),

-- Bank accounts for Ousmane Ba
('ba000003-1111-2222-3333-444444444444', '550e8400-e29b-41d4-a716-446655440304', 'Ousmane Ba', 'CBAO', '0055443322110', true, 'active', 'verified'),

-- Bank account for company owner
('ba000004-1111-2222-3333-444444444444', '11111111-2222-3333-4444-555555555555', 'Senegal Properties Ltd', 'UBA', '0011223344556', true, 'active', 'pending')

ON CONFLICT (id) DO NOTHING;

-- Add some addresses directly to owner records
UPDATE owner.owners SET 
    address_street = 'Rue 10 x 15, Medina',
    address_city = 'Dakar',
    address_postal_code = '10200',
    address_country = 'Senegal'
WHERE id = '550e8400-e29b-41d4-a716-446655440302';

UPDATE owner.owners SET 
    address_street = 'Avenue Cheikh Anta Diop, Fann',
    address_city = 'Dakar', 
    address_postal_code = '10700',
    address_country = 'Senegal'
WHERE id = '550e8400-e29b-41d4-a716-446655440303';

UPDATE owner.owners SET 
    address_street = 'Boulevard du Centenaire, Almadies',
    address_city = 'Dakar',
    address_postal_code = '12000', 
    address_country = 'Senegal'
WHERE id = '550e8400-e29b-41d4-a716-446655440304';

UPDATE owner.owners SET 
    address_street = 'Place de l''Independance, Plateau',
    address_city = 'Dakar',
    address_postal_code = '11000',
    address_country = 'Senegal'
WHERE id = '11111111-2222-3333-4444-555555555555';

-- Add comments for clarity
COMMENT ON TABLE owner.owners IS 'Property owners with personal and contact information';
COMMENT ON TABLE owner.owner_bank_accounts IS 'Bank account information for property owners';