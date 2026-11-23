-- MAAGI Financial Data Seeding
-- This script creates sample financial records to demonstrate API functionality

\echo 'Seeding sample financial data...'

-- Create sample invoices
INSERT INTO invoices (
    id, created_at, updated_at, created_by, updated_by, tenant_id, version,
    invoice_number, title, description, currency,
    subtotal_amount, subtotal_currency, tax_amount, tax_currency,
    total_amount, total_currency, paid_amount, paid_currency,
    outstanding_amount, outstanding_currency,
    client_id, client_name, client_email, client_phone,
    status, issue_date, due_date, tax_rate,
    service_type, billing_period_start, billing_period_end
) VALUES 
-- Invoice 1: Rental commission (paid)
('650e8400-e29b-41d4-a716-446655440001', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001', 0,
'INV-2024-001', 'Commission de location - Appartement Plateau', 'Commission pour la location d''un appartement 3 pièces au Plateau', 'XOF',
500000, 'XOF', 90000, 'XOF',
590000, 'XOF', 590000, 'XOF',
0, 'XOF',
'550e8400-e29b-41d4-a716-446655440302', 'Amadou Diop', 'amadou.diop@example.com', '+221771234569',
'paid', NOW() - INTERVAL '30 days', NOW() - INTERVAL '15 days', 18.0000,
'rental_commission', NOW() - INTERVAL '30 days', NOW()),

-- Invoice 2: Property sale commission (pending)
('650e8400-e29b-41d4-a716-446655440002', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001', 0,
'INV-2024-002', 'Commission de vente - Villa Almadies', 'Commission pour la vente d''une villa aux Almadies', 'XOF',
1500000, 'XOF', 270000, 'XOF',
1770000, 'XOF', 0, 'XOF',
1770000, 'XOF',
'550e8400-e29b-41d4-a716-446655440303', 'Fatou Sall', 'fatou.sall@example.com', '+221771234570',
'sent', NOW() - INTERVAL '10 days', NOW() + INTERVAL '20 days', 18.0000,
'sale_commission', NOW() - INTERVAL '10 days', NOW()),

-- Invoice 3: Monthly management fee (overdue)
('650e8400-e29b-41d4-a716-446655440003', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001', 0,
'INV-2024-003', 'Frais de gestion mensuel - Décembre 2024', 'Frais de gestion pour 5 propriétés', 'XOF',
250000, 'XOF', 45000, 'XOF',
295000, 'XOF', 0, 'XOF',
295000, 'XOF',
'550e8400-e29b-41d4-a716-446655440304', 'Ousmane Ba', 'ousmane.ba@example.com', '+221771234571',
'overdue', NOW() - INTERVAL '45 days', NOW() - INTERVAL '15 days', 18.0000,
'management_fee', NOW() - INTERVAL '45 days', NOW() - INTERVAL '15 days')
ON CONFLICT (id) DO NOTHING;

-- Create sample payments
INSERT INTO payments (
    id, created_at, updated_at, created_by, updated_by, tenant_id, version,
    payment_reference, external_reference, amount, currency, description, payment_method,
    payer_id, payer_name, payer_email, payer_phone,
    payee_id, payee_name,
    status, invoice_id, initiated_at, processed_at, completed_at
) VALUES 
-- Payment for first invoice
('650e8400-e29b-41d4-a716-446655440101', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001', 0,
'PAY-2024-001', 'OM-TXN-001', 590000, 'XOF', 'Paiement commission location', 'mobile_money',
'550e8400-e29b-41d4-a716-446655440302', 'Amadou Diop', 'amadou.diop@example.com', '+221771234569',
'550e8400-e29b-41d4-a716-446655440001', 'MAAGI Demo Company',
'completed', '650e8400-e29b-41d4-a716-446655440001', NOW() - INTERVAL '25 days', NOW() - INTERVAL '25 days', NOW() - INTERVAL '25 days'),

-- Partial payment for second invoice
('650e8400-e29b-41d4-a716-446655440102', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001', 0,
'PAY-2024-002', 'WAVE-TXN-002', 800000, 'XOF', 'Acompte commission vente villa', 'mobile_money',
'550e8400-e29b-41d4-a716-446655440303', 'Fatou Sall', 'fatou.sall@example.com', '+221771234570',
'550e8400-e29b-41d4-a716-446655440001', 'MAAGI Demo Company',
'completed', '650e8400-e29b-41d4-a716-446655440002', NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days')
ON CONFLICT (id) DO NOTHING;

-- Create sample transactions
INSERT INTO transactions (id, created_at, updated_at, created_by, updated_by, tenant_id, version,
                         transaction_type, amount, property_id, client_id, agent_id, 
                         description, metadata, commission_rate, commission_amount, status) VALUES

-- Villa sale transaction
('550e8400-e29b-41d4-a716-446655440900', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440001', 0,
'sale', 
'{"amount": 2200000000, "currency": "XOF"}'::jsonb,
'550e8400-e29b-41d4-a716-446655440400',
'550e8400-e29b-41d4-a716-446655440302',
'550e8400-e29b-41d4-a716-446655440305',
'Vente Villa Moderne Almadies',
'{"sale_date": "2025-08-01", "contract_reference": "SALE-001-2025", "notary": "Maître Thiaw"}'::jsonb,
7.0,
'{"amount": 154000000, "currency": "XOF"}'::jsonb,
'completed'),

-- Apartment rental transaction
('550e8400-e29b-41d4-a716-446655440901', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440001', 0,
'rental',
'{"amount": 350000, "currency": "XOF"}'::jsonb,
'550e8400-e29b-41d4-a716-446655440401',
'550e8400-e29b-41d4-a716-446655440303',
'550e8400-e29b-41d4-a716-446655440305',
'Location mensuelle Appartement Plateau',
'{"rental_period": "monthly", "lease_start": "2025-08-01", "lease_duration": "12 months"}'::jsonb,
10.0,
'{"amount": 35000, "currency": "XOF"}'::jsonb,
'completed'),

-- Studio rental transaction
('550e8400-e29b-41d4-a716-446655440902', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440306', '550e8400-e29b-41d4-a716-446655440306', '550e8400-e29b-41d4-a716-446655440001', 0,
'rental',
'{"amount": 180000, "currency": "XOF"}'::jsonb,
'550e8400-e29b-41d4-a716-446655440403',
'550e8400-e29b-41d4-a716-446655440302',
'550e8400-e29b-41d4-a716-446655440306',
'Location mensuelle Studio Mermoz',
'{"rental_period": "monthly", "lease_start": "2025-08-05", "lease_duration": "6 months"}'::jsonb,
10.0,
'{"amount": 18000, "currency": "XOF"}'::jsonb,
'completed')

ON CONFLICT (id) DO NOTHING;

-- Create sample commissions
INSERT INTO commissions (id, created_at, updated_at, created_by, updated_by, tenant_id, version,
                        agent_id, transaction_id, amount, commission_rate, status, 
                        earned_date, due_date, description) VALUES

-- Commission for villa sale
('550e8400-e29b-41d4-a716-446655441000', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'550e8400-e29b-41d4-a716-446655440305',
'550e8400-e29b-41d4-a716-446655440900',
'{"amount": 154000000, "currency": "XOF"}'::jsonb,
7.0,
'paid'::financial.commission_status,
NOW() - INTERVAL '10 days',
NOW() + INTERVAL '20 days',
'Commission vente Villa Moderne Almadies'),

-- Commission for apartment rental
('550e8400-e29b-41d4-a716-446655441001', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'550e8400-e29b-41d4-a716-446655440305',
'550e8400-e29b-41d4-a716-446655440901',
'{"amount": 35000, "currency": "XOF"}'::jsonb,
10.0,
'paid'::financial.commission_status,
NOW() - INTERVAL '5 days',
NOW() + INTERVAL '25 days',
'Commission location Appartement Plateau'),

-- Pending commission for studio rental
('550e8400-e29b-41d4-a716-446655441002', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'550e8400-e29b-41d4-a716-446655440306',
'550e8400-e29b-41d4-a716-446655440902',
'{"amount": 18000, "currency": "XOF"}'::jsonb,
10.0,
'pending'::financial.commission_status,
NOW(),
NOW() + INTERVAL '30 days',
'Commission location Studio Mermoz')

ON CONFLICT (id) DO NOTHING;

-- Create sample revenue records
INSERT INTO revenues (id, created_at, updated_at, created_by, updated_by, tenant_id, version,
                     amount, source, description, property_id, recognized_date, category) VALUES

-- Revenue from villa sale
('550e8400-e29b-41d4-a716-446655441100', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'{"amount": 154000000, "currency": "XOF"}'::jsonb,
'property_sale',
'Commission sur vente Villa Moderne Almadies',
'550e8400-e29b-41d4-a716-446655440400',
'2025-08-01'::date,
'sales_commission'),

-- Revenue from apartment management
('550e8400-e29b-41d4-a716-446655441101', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'{"amount": 35000000, "currency": "XOF"}'::jsonb,
'property_management',
'Frais de gestion Appartement Plateau',
'550e8400-e29b-41d4-a716-446655440401',
'2025-08-01'::date,
'management_fee'),

-- Revenue from rental commission
('550e8400-e29b-41d4-a716-446655441102', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'{"amount": 35000, "currency": "XOF"}'::jsonb,
'rental_commission',
'Commission location Appartement Plateau',
'550e8400-e29b-41d4-a716-446655440401',
'2025-08-01'::date,
'rental_commission'),

-- Revenue from studio rental commission
('550e8400-e29b-41d4-a716-446655441103', NOW(), NOW(), '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440001', 0,
'{"amount": 18000, "currency": "XOF"}'::jsonb,
'rental_commission',
'Commission location Studio Mermoz',
'550e8400-e29b-41d4-a716-446655440403',
'2025-08-05'::date,
'rental_commission')

ON CONFLICT (id) DO NOTHING;

-- Create indexes for financial data performance
CREATE INDEX IF NOT EXISTS idx_invoices_client ON invoices(client_id);
CREATE INDEX IF NOT EXISTS idx_invoices_status ON invoices(status);
CREATE INDEX IF NOT EXISTS idx_invoices_due_date ON invoices(due_date);
CREATE INDEX IF NOT EXISTS idx_invoices_tenant ON invoices(tenant_id);
CREATE INDEX IF NOT EXISTS idx_invoices_number ON invoices(invoice_number);

CREATE INDEX IF NOT EXISTS idx_payments_payer ON payments(payer_id);
CREATE INDEX IF NOT EXISTS idx_payments_payee ON payments(payee_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_method ON payments(payment_method);
CREATE INDEX IF NOT EXISTS idx_payments_invoice ON payments(invoice_id);
CREATE INDEX IF NOT EXISTS idx_payments_tenant ON payments(tenant_id);

CREATE INDEX IF NOT EXISTS idx_transactions_property ON transactions(property_id);
CREATE INDEX IF NOT EXISTS idx_transactions_client ON transactions(client_id);
CREATE INDEX IF NOT EXISTS idx_transactions_agent ON transactions(agent_id);
CREATE INDEX IF NOT EXISTS idx_transactions_type ON transactions(transaction_type);
CREATE INDEX IF NOT EXISTS idx_transactions_tenant ON transactions(tenant_id);

CREATE INDEX IF NOT EXISTS idx_commissions_agent ON commissions(agent_id);
CREATE INDEX IF NOT EXISTS idx_commissions_transaction ON commissions(transaction_id);
CREATE INDEX IF NOT EXISTS idx_commissions_status ON commissions(status);
CREATE INDEX IF NOT EXISTS idx_commissions_due_date ON commissions(due_date);
CREATE INDEX IF NOT EXISTS idx_commissions_tenant ON commissions(tenant_id);

CREATE INDEX IF NOT EXISTS idx_revenues_property ON revenues(property_id);
CREATE INDEX IF NOT EXISTS idx_revenues_source ON revenues(source);
CREATE INDEX IF NOT EXISTS idx_revenues_category ON revenues(category);
CREATE INDEX IF NOT EXISTS idx_revenues_date ON revenues(recognized_date);
CREATE INDEX IF NOT EXISTS idx_revenues_tenant ON revenues(tenant_id);

-- Add comments for documentation
COMMENT ON TABLE invoices IS 'Financial invoices issued to clients';
COMMENT ON TABLE payments IS 'Payment records for invoices and transactions';
COMMENT ON TABLE transactions IS 'Real estate transactions (sales, rentals, etc.)';
COMMENT ON TABLE commissions IS 'Agent commissions from transactions';
COMMENT ON TABLE revenues IS 'Company revenue from various sources';

COMMENT ON COLUMN invoices.amount IS 'JSONB Money object with amount and currency';
COMMENT ON COLUMN invoices.items IS 'JSONB array of invoice line items';
COMMENT ON COLUMN payments.metadata IS 'JSONB field containing payment provider specific data';
COMMENT ON COLUMN transactions.metadata IS 'JSONB field containing transaction specific information';
COMMENT ON COLUMN revenues.amount IS 'JSONB Money object with amount and currency';