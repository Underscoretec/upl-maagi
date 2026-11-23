-- MAAGI Simple Financial Data Seeding
-- This script creates basic sample financial records for API testing

\echo 'Seeding simple financial data for API testing...'

-- Insert sample financial data using the minimal required fields
DO $$
BEGIN
    -- Check if financial data already exists
    IF (SELECT COUNT(*) FROM financial.invoices) = 0 THEN
        -- Insert sample invoices
        INSERT INTO financial.invoices (
            id, created_by, updated_by, tenant_id, invoice_number, title, description, currency,
            subtotal_amount, total_amount, paid_amount, outstanding_amount,
            client_id, client_name, status, issue_date, due_date
        ) VALUES 
        ('650e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'INV-2024-001', 'Commission Location', 'Commission pour location appartement', 'XOF',
         500000, 590000, 590000, 0,
         '550e8400-e29b-41d4-a716-446655440302', 'Amadou Diop', 'paid', NOW() - INTERVAL '30 days', NOW() - INTERVAL '15 days'),
        
        ('650e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001', 
         'INV-2024-002', 'Commission Vente', 'Commission pour vente villa', 'XOF',
         1500000, 1770000, 800000, 970000,
         '550e8400-e29b-41d4-a716-446655440303', 'Fatou Sall', 'sent', NOW() - INTERVAL '10 days', NOW() + INTERVAL '20 days'),
         
        ('650e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'INV-2024-003', 'Frais Gestion', 'Frais de gestion mensuel', 'XOF', 
         250000, 295000, 0, 295000,
         '550e8400-e29b-41d4-a716-446655440304', 'Ousmane Ba', 'overdue', NOW() - INTERVAL '45 days', NOW() - INTERVAL '15 days');

        -- Insert sample payments  
        INSERT INTO financial.payments (
            id, created_by, updated_by, tenant_id, payment_reference, amount, currency, description, payment_method,
            payer_id, payer_name, payee_id, payee_name,
            status, invoice_id, initiated_at
        ) VALUES
        ('650e8400-e29b-41d4-a716-446655440101', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'PAY-2024-001', 590000, 'XOF', 'Paiement commission location', 'mobile_money',
         '550e8400-e29b-41d4-a716-446655440302', 'Amadou Diop', '550e8400-e29b-41d4-a716-446655440001', 'MAAGI Demo Company',
         'completed', '650e8400-e29b-41d4-a716-446655440001', NOW() - INTERVAL '25 days'),
         
        ('650e8400-e29b-41d4-a716-446655440102', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'PAY-2024-002', 800000, 'XOF', 'Acompte commission vente', 'mobile_money', 
         '550e8400-e29b-41d4-a716-446655440303', 'Fatou Sall', '550e8400-e29b-41d4-a716-446655440001', 'MAAGI Demo Company',
         'completed', '650e8400-e29b-41d4-a716-446655440002', NOW() - INTERVAL '5 days');

        -- Insert sample transactions
        INSERT INTO financial.transactions (
            id, created_by, updated_by, tenant_id, transaction_number, transaction_type, amount, currency, description,
            from_party_id, from_party_name, to_party_id, to_party_name,
            agent_id, client_id, transaction_date, status
        ) VALUES
        ('650e8400-e29b-41d4-a716-446655440201', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'TXN-2024-001', 'commission', 590000, 'XOF', 'Commission location appartement',
         '550e8400-e29b-41d4-a716-446655440302', 'Amadou Diop', '550e8400-e29b-41d4-a716-446655440001', 'MAAGI Demo Company',
         '550e8400-e29b-41d4-a716-446655440305', '550e8400-e29b-41d4-a716-446655440302', NOW() - INTERVAL '25 days', 'completed'),
         
        ('650e8400-e29b-41d4-a716-446655440202', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'TXN-2024-002', 'sale', 800000, 'XOF', 'Acompte vente villa',
         '550e8400-e29b-41d4-a716-446655440303', 'Fatou Sall', '550e8400-e29b-41d4-a716-446655440001', 'MAAGI Demo Company',
         '550e8400-e29b-41d4-a716-446655440306', '550e8400-e29b-41d4-a716-446655440303', NOW() - INTERVAL '5 days', 'pending');

        -- Insert sample commissions
        INSERT INTO financial.commissions (
            id, created_by, updated_by, tenant_id, commission_number, agent_id, agent_name, transaction_id,
            base_amount, base_currency, commission_rate, commission_amount, commission_currency,
            status, calculated_at, due_date
        ) VALUES
        ('650e8400-e29b-41d4-a716-446655440301', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'COM-2024-001', '550e8400-e29b-41d4-a716-446655440305', 'Ibrahima Ndiaye', '650e8400-e29b-41d4-a716-446655440201',
         590000, 'XOF', 5.0000, 29500, 'XOF',
         'paid', NOW() - INTERVAL '25 days', NOW() - INTERVAL '10 days'),
         
        ('650e8400-e29b-41d4-a716-446655440302', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'COM-2024-002', '550e8400-e29b-41d4-a716-446655440306', 'Awa Cisse', '650e8400-e29b-41d4-a716-446655440202',
         800000, 'XOF', 3.0000, 24000, 'XOF',
         'approved', NOW() - INTERVAL '5 days', NOW() + INTERVAL '25 days');

        -- Insert sample revenue records  
        INSERT INTO financial.revenues (
            id, created_by, updated_by, tenant_id, revenue_number, amount, currency, category, source, description,
            transaction_id, agent_id, revenue_date, recognition_date
        ) VALUES
        ('650e8400-e29b-41d4-a716-446655440401', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'REV-2024-001', 590000, 'XOF', 'commissions', 'rental_commission', 'Commission location appartement',
         '650e8400-e29b-41d4-a716-446655440201', '550e8400-e29b-41d4-a716-446655440305', NOW() - INTERVAL '25 days', NOW() - INTERVAL '25 days'),
         
        ('650e8400-e29b-41d4-a716-446655440402', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'REV-2024-002', 800000, 'XOF', 'sales', 'sale_commission', 'Acompte commission vente villa',
         '650e8400-e29b-41d4-a716-446655440202', '550e8400-e29b-41d4-a716-446655440306', NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days'),
         
        ('650e8400-e29b-41d4-a716-446655440403', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440300', '550e8400-e29b-41d4-a716-446655440001',
         'REV-2024-003', 150000, 'XOF', 'fees', 'management_fee', 'Frais de gestion mensuel',
         NULL, NULL, NOW() - INTERVAL '30 days', NOW() - INTERVAL '30 days');

        RAISE NOTICE 'Sample financial data created:';
        RAISE NOTICE '  - 3 invoices (1 paid, 1 partial, 1 overdue)';
        RAISE NOTICE '  - 2 payments (1 complete, 1 partial)';
        RAISE NOTICE '  - 2 transactions (rental commission, sale partial)';
        RAISE NOTICE '  - 2 agent commissions (1 paid, 1 pending)';
        RAISE NOTICE '  - 3 revenue records';
    ELSE
        RAISE NOTICE 'Financial data already exists, skipping seed...';
    END IF;
END $$;

\echo 'Simple financial data seeding completed!'