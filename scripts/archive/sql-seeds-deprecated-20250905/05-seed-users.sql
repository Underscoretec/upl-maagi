-- MAAGI Users Seeding
-- This script creates demo users with various roles

-- Create System Admin User
-- Note: Password is "password123" hashed with bcrypt
INSERT INTO user_management.users (id, created_at, updated_at, created_by, updated_by, tenant_id, version, 
                   email, password_hash, first_name, last_name, phone, user_type, status, email_verified_at, last_login_at) VALUES
('550e8400-e29b-41d4-a716-446655440300', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'admin@maagi-demo.com', '$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.', 'Admin', 'User', 
'+221771234567', 'system_admin', 'active', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Create Property Manager User  
INSERT INTO user_management.users (id, created_at, updated_at, created_by, updated_by, tenant_id, version,
                   email, password_hash, first_name, last_name, phone, user_type, status, email_verified_at, last_login_at) VALUES
('550e8400-e29b-41d4-a716-446655440301', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'manager@maagi-demo.com', '$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.', 'Property', 'Manager',
'+221771234568', 'agency_admin', 'active', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Create Property Owners
INSERT INTO user_management.users (id, created_at, updated_at, created_by, updated_by, tenant_id, version,
                   email, password_hash, first_name, last_name, phone, user_type, status, email_verified_at, last_login_at) VALUES
('550e8400-e29b-41d4-a716-446655440302', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'amadou.diop@example.com', '$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.', 'Amadou', 'Diop',
'+221771234569', 'owner', 'active', NOW(), NOW()),

('550e8400-e29b-41d4-a716-446655440303', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'fatou.sall@example.com', '$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.', 'Fatou', 'Sall',
'+221771234570', 'owner', 'active', NOW(), NOW()),

('550e8400-e29b-41d4-a716-446655440304', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'ousmane.ba@example.com', '$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.', 'Ousmane', 'Ba',
'+221771234571', 'owner', 'active', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Create Real Estate Agents
INSERT INTO user_management.users (id, created_at, updated_at, created_by, updated_by, tenant_id, version,
                   email, password_hash, first_name, last_name, phone, user_type, status, email_verified_at, last_login_at) VALUES
('550e8400-e29b-41d4-a716-446655440305', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'ibrahima.ndiaye@maagi-demo.com', '$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.', 'Ibrahima', 'Ndiaye',
'+221771234572', 'agent', 'active', NOW(), NOW()),

('550e8400-e29b-41d4-a716-446655440306', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 0,
'awa.cisse@maagi-demo.com', '$2a$10$tmiYU/hAhK7DVXnFufM23eRFEKBDJcuzj8ZxWZKCRmyTTfETwhV1.', 'Awa', 'Cisse',
'+221771234573', 'agent', 'active', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Assign roles to users
-- Admin user gets system_admin role
INSERT INTO user_management.user_roles (user_id, role_id) VALUES 
('550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440200')
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Manager user gets property_manager role
INSERT INTO user_management.user_roles (user_id, role_id) VALUES
('550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440201') 
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Owner users get property_owner role
INSERT INTO user_management.user_roles (user_id, role_id) VALUES
('550e8400-e29b-41d4-a716-446655440302', '550e8400-e29b-41d4-a716-446655440202'),
('550e8400-e29b-41d4-a716-446655440303', '550e8400-e29b-41d4-a716-446655440202'),
('550e8400-e29b-41d4-a716-446655440304', '550e8400-e29b-41d4-a716-446655440202')
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Agent users get agent role
INSERT INTO user_management.user_roles (user_id, role_id) VALUES
('550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440203'),
('550e8400-e29b-41d4-a716-446655440306', '550e8400-e29b-41d4-a716-446655440203')
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Create indexes for better user lookup performance
CREATE INDEX IF NOT EXISTS idx_users_email ON user_management.users USING gin(email);
CREATE INDEX IF NOT EXISTS idx_users_tenant_status ON user_management.users(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_users_type ON user_management.users(user_type);
CREATE INDEX IF NOT EXISTS idx_user_roles_user ON user_management.user_roles(user_id);

-- Add comments for clarity
COMMENT ON TABLE user_management.users IS 'System users with authentication and profile information';
COMMENT ON TABLE user_management.user_roles IS 'Junction table linking users to their roles';
COMMENT ON COLUMN user_management.users.password_hash IS 'Bcrypt hashed password (demo password is "password123" for all users)';
COMMENT ON COLUMN user_management.users.email IS 'Email address stored as text field';
COMMENT ON COLUMN user_management.users.phone IS 'Phone number stored as text field';