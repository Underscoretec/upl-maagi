-- MAAGI Owner Seeding - Simple version
-- Create basic owner records based on existing users with 'owner' user_type

-- Create natural person owners
INSERT INTO owner.owners (id, tenant_id, created_by, updated_by, 
                         first_name, last_name, email, phone, owner_type, status, verification_status) VALUES

-- Amadou Diop (Property Owner)
('550e8400-e29b-41d4-a716-446655440302', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', 
 'Amadou', 'Diop', 'amadou.diop@example.com', '+221771234569', 'individual', 'active', 'verified'),

-- Fatou Sall (Property Owner)  
('550e8400-e29b-41d4-a716-446655440303', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300',
 'Fatou', 'Sall', 'fatou.sall@example.com', '+221771234570', 'individual', 'active', 'verified'),

-- Ousmane Ba (Property Owner)
('550e8400-e29b-41d4-a716-446655440304', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300',
 'Ousmane', 'Ba', 'ousmane.ba@example.com', '+221771234571', 'individual', 'active', 'verified')

ON CONFLICT (id) DO NOTHING;

-- Add addresses to owners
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