-- Migration: Seed owner financial test data
-- Purpose: Add test data for owner financial workflows (statements, rental income, expenses, payment schedules)
-- Date: 2025-10-21

-- +goose Up
-- +goose StatementBegin

-- ========================================
-- 1. Get existing IDs from database
-- ========================================
-- We'll use the existing owner "Amadou Diop" (550e8400-e29b-41d4-a716-446655440302)
-- and the demo tenant (550e8400-e29b-41d4-a716-446655440001)

DO $$
DECLARE
    v_tenant_id UUID := '550e8400-e29b-41d4-a716-446655440001';
    v_owner_id UUID := '550e8400-e29b-41d4-a716-446655440302';
    v_admin_id UUID;
    v_statement_id_oct UUID;
    v_statement_id_sep UUID;
    v_property_id UUID;
BEGIN
    -- Get admin user ID for created_by fields
    SELECT id INTO v_admin_id FROM user_management.users
    WHERE email = 'admin@maagi-demo.com' AND tenant_id = v_tenant_id LIMIT 1;

    -- Get a property to link (try property_owners first, then fall back to any property)
    SELECT property_id INTO v_property_id
    FROM owner.property_owners
    WHERE owner_id = v_owner_id
    LIMIT 1;

    -- If no property ownership found, get any property from the tenant
    IF v_property_id IS NULL THEN
        SELECT id INTO v_property_id
        FROM property.properties
        WHERE tenant_id = v_tenant_id
        LIMIT 1;
    END IF;

    -- ========================================
    -- 2. Create Payment Schedule (Bi-monthly: 11th and 20th)
    -- ========================================
    INSERT INTO owner.payment_schedules (
        id,
        owner_id,
        schedule_type,
        payment_day1,
        payment_day2,
        is_active,
        auto_generate,
        preferred_payment_method,
        minimum_amount,
        minimum_amount_currency,
        next_execution,
        tenant_id,
        created_by,
        created_at,
        updated_at
    ) VALUES (
        uuid_generate_v4(),
        v_owner_id,
        'bi_monthly',
        11,  -- First payment day
        20,  -- Second payment day
        TRUE,
        TRUE,
        'bank_transfer',
        1000000,  -- 10,000 XOF minimum (in cents)
        'XOF',
        DATE_TRUNC('month', CURRENT_DATE) + INTERVAL '11 days',  -- Next 11th
        v_tenant_id,
        v_admin_id,
        NOW(),
        NOW()
    ) ON CONFLICT DO NOTHING;

    -- ========================================
    -- 3. Create October 2025 Statement (Draft)
    -- ========================================
    v_statement_id_oct := uuid_generate_v4();

    INSERT INTO owner.owner_statements (
        id,
        statement_number,
        statement_type,
        owner_id,
        owner_name,
        owner_email,
        period_start_date,
        period_end_date,
        period_month,
        period_year,
        period_quarter,
        gross_rental_income,
        gross_rental_income_currency,
        total_expenses,
        total_expenses_currency,
        agency_commission,
        agency_commission_currency,
        net_amount,
        net_amount_currency,
        tax_withheld,
        tax_withheld_currency,
        amount_due,
        amount_due_currency,
        status,
        status_history,
        issued_date,
        due_date,
        tax_management,
        tax_rate,
        tax_amount,
        tax_amount_currency,
        tenant_id,
        created_by,
        created_at,
        updated_at
    ) VALUES (
        v_statement_id_oct,
        'STMT-2025-10-' || LPAD(v_owner_id::TEXT, 6, '0'),
        'monthly',
        v_owner_id,
        'Amadou Diop',
        'amadou.diop@example.com',
        '2025-10-01 00:00:00+00',
        '2025-10-31 23:59:59+00',
        10,  -- October
        2025,
        4,   -- Q4
        50000000,  -- 500,000 XOF gross rental (in cents)
        'XOF',
        5000000,   -- 50,000 XOF expenses (in cents)
        'XOF',
        7500000,   -- 75,000 XOF commission (15% of gross) (in cents)
        'XOF',
        37500000,  -- 375,000 XOF net (500k - 50k - 75k) (in cents)
        'XOF',
        0,         -- No tax withheld (owner manages)
        'XOF',
        37500000,  -- 375,000 XOF amount due (in cents)
        'XOF',
        'draft',
        '[]'::jsonb,
        '2025-10-31 00:00:00+00',
        '2025-11-10 00:00:00+00',
        'owner',   -- Owner manages their own taxes
        0,
        0,
        'XOF',
        v_tenant_id,
        v_admin_id,
        NOW(),
        NOW()
    ) ON CONFLICT DO NOTHING;

    -- ========================================
    -- 4. Add Rental Income for October Statement
    -- ========================================
    IF v_property_id IS NOT NULL THEN
        INSERT INTO owner.owner_rental_incomes (
            id,
            statement_id,
            property_id,
            property_address,
            property_reference,
            monthly_rent,
            monthly_rent_currency,
            rent_period,
            days_in_period,
            rent_received,
            rent_received_currency,
            paid_date,
            payment_reference,
            outstanding_amount,
            outstanding_amount_currency,
            tenant_id,
            tenant_name,
            commission_type,
            commission_rate,
            commission_amount,
            commission_amount_currency,
            tenant_id_system,
            created_by,
            created_at,
            updated_at
        ) VALUES (
            uuid_generate_v4(),
            v_statement_id_oct,
            v_property_id,
            'Rue de la Corniche Ouest, Dakar',
            'PROP-001',
            50000000,  -- 500,000 XOF/month (in cents)
            'XOF',
            '2025-10',
            31,  -- October has 31 days
            50000000,  -- Full rent received (in cents)
            'XOF',
            '2025-10-05 00:00:00+00',
            'PAY-2025-10-001',
            0,  -- No outstanding amount
            'XOF',
            NULL,  -- tenant_id (actual tenant, would be from rental module)
            'Jean Dupont',
            'percentage',
            15.00,  -- 15% commission
            7500000,  -- 75,000 XOF commission (in cents)
            'XOF',
            v_tenant_id,
            v_admin_id,
            NOW(),
            NOW()
        ) ON CONFLICT DO NOTHING;
    END IF;

    -- ========================================
    -- 5. Add Expenses for October Statement
    -- ========================================
    INSERT INTO owner.owner_expenses (
        id,
        statement_id,
        owner_id,
        expense_type,
        description,
        amount,
        currency,
        expense_date,
        category,
        invoice_date,
        is_approved,
        tenant_id,
        created_by,
        created_at,
        updated_at
    ) VALUES
    -- Maintenance expense
    (
        uuid_generate_v4(),
        v_statement_id_oct,
        v_owner_id,
        'maintenance',
        'Plumbing repair - kitchen sink replacement',
        3000000,  -- 30,000 XOF (in cents)
        'XOF',
        '2025-10-15 00:00:00+00',
        'maintenance',
        '2025-10-15 00:00:00+00',
        TRUE,
        v_tenant_id,
        v_admin_id,
        NOW(),
        NOW()
    ),
    -- Utility expense
    (
        uuid_generate_v4(),
        v_statement_id_oct,
        v_owner_id,
        'utilities',
        'Water and electricity charges',
        2000000,  -- 20,000 XOF (in cents)
        'XOF',
        '2025-10-20 00:00:00+00',
        'utilities',
        '2025-10-20 00:00:00+00',
        TRUE,
        v_tenant_id,
        v_admin_id,
        NOW(),
        NOW()
    ) ON CONFLICT DO NOTHING;

    -- ========================================
    -- 6. Add Adjustment (Credit for early payment bonus)
    -- ========================================
    INSERT INTO owner.owner_adjustments (
        id,
        statement_id,
        adjustment_type,
        description,
        amount,
        amount_currency,
        is_credit,
        reason,
        is_approved,
        approved_by,
        approved_at,
        tenant_id,
        created_by,
        created_at,
        updated_at
    ) VALUES (
        uuid_generate_v4(),
        v_statement_id_oct,
        'bonus',
        'Early payment incentive - tenant paid within 3 days',
        1000000,  -- 10,000 XOF credit (in cents)
        'XOF',
        TRUE,  -- This is a credit (positive adjustment)
        'Encouraging timely rent payments',
        TRUE,
        v_admin_id,
        NOW(),
        v_tenant_id,
        v_admin_id,
        NOW(),
        NOW()
    ) ON CONFLICT DO NOTHING;

    -- ========================================
    -- 7. Create September 2025 Statement (Issued & Sent)
    -- ========================================
    v_statement_id_sep := uuid_generate_v4();

    INSERT INTO owner.owner_statements (
        id,
        statement_number,
        statement_type,
        owner_id,
        owner_name,
        owner_email,
        period_start_date,
        period_end_date,
        period_month,
        period_year,
        period_quarter,
        gross_rental_income,
        gross_rental_income_currency,
        total_expenses,
        total_expenses_currency,
        agency_commission,
        agency_commission_currency,
        net_amount,
        net_amount_currency,
        tax_withheld,
        tax_withheld_currency,
        amount_due,
        amount_due_currency,
        status,
        status_history,
        issued_date,
        due_date,
        sent_date,
        tax_management,
        tax_rate,
        tax_amount,
        tax_amount_currency,
        notifications_sent,
        last_notification_at,
        tenant_id,
        created_by,
        created_at,
        updated_at
    ) VALUES (
        v_statement_id_sep,
        'STMT-2025-09-' || LPAD(v_owner_id::TEXT, 6, '0'),
        'monthly',
        v_owner_id,
        'Amadou Diop',
        'amadou.diop@example.com',
        '2025-09-01 00:00:00+00',
        '2025-09-30 23:59:59+00',
        9,   -- September
        2025,
        3,   -- Q3
        50000000,  -- 500,000 XOF gross rental (in cents)
        'XOF',
        3000000,   -- 30,000 XOF expenses (in cents)
        'XOF',
        7500000,   -- 75,000 XOF commission (15%) (in cents)
        'XOF',
        39500000,  -- 395,000 XOF net (in cents)
        'XOF',
        0,
        'XOF',
        39500000,  -- 395,000 XOF amount due (in cents)
        'XOF',
        'sent',
        '[{"status": "draft", "timestamp": "2025-09-30T10:00:00Z", "user_id": "' || v_admin_id || '"}, {"status": "issued", "timestamp": "2025-09-30T14:00:00Z", "user_id": "' || v_admin_id || '"}, {"status": "sent", "timestamp": "2025-09-30T15:30:00Z", "user_id": "' || v_admin_id || '"}]'::jsonb,
        '2025-09-30 14:00:00+00',
        '2025-10-10 00:00:00+00',
        '2025-09-30 15:30:00+00',
        'owner',
        0,
        0,
        'XOF',
        2,  -- Email and SMS sent
        '2025-10-09 09:00:00+00',  -- Reminder sent
        v_tenant_id,
        v_admin_id,
        '2025-09-30 10:00:00+00',
        '2025-09-30 15:30:00+00'
    ) ON CONFLICT DO NOTHING;

    -- ========================================
    -- 8. Add Rental Income for September Statement
    -- ========================================
    IF v_property_id IS NOT NULL THEN
        INSERT INTO owner.owner_rental_incomes (
            id,
            statement_id,
            property_id,
            property_address,
            property_reference,
            monthly_rent,
            monthly_rent_currency,
            rent_period,
            days_in_period,
            rent_received,
            rent_received_currency,
            paid_date,
            payment_reference,
            outstanding_amount,
            outstanding_amount_currency,
            tenant_name,
            commission_type,
            commission_rate,
            commission_amount,
            commission_amount_currency,
            tenant_id_system,
            created_by,
            created_at,
            updated_at
        ) VALUES (
            uuid_generate_v4(),
            v_statement_id_sep,
            v_property_id,
            'Rue de la Corniche Ouest, Dakar',
            'PROP-001',
            50000000,
            'XOF',
            '2025-09',
            30,  -- September has 30 days
            50000000,
            'XOF',
            '2025-09-03 00:00:00+00',
            'PAY-2025-09-001',
            0,
            'XOF',
            'Jean Dupont',
            'percentage',
            15.00,
            7500000,
            'XOF',
            v_tenant_id,
            v_admin_id,
            '2025-09-30 10:00:00+00',
            '2025-09-30 10:00:00+00'
        ) ON CONFLICT DO NOTHING;
    END IF;

    -- ========================================
    -- 9. Add Maintenance Expense for September
    -- ========================================
    INSERT INTO owner.owner_expenses (
        id,
        statement_id,
        owner_id,
        expense_type,
        description,
        amount,
        currency,
        expense_date,
        category,
        invoice_date,
        is_approved,
        tenant_id,
        created_by,
        created_at,
        updated_at
    ) VALUES (
        uuid_generate_v4(),
        v_statement_id_sep,
        v_owner_id,
        'maintenance',
        'Garden maintenance and landscaping',
        3000000,  -- 30,000 XOF
        'XOF',
        '2025-09-12 00:00:00+00',
        'maintenance',
        '2025-09-12 00:00:00+00',
        TRUE,
        v_tenant_id,
        v_admin_id,
        '2025-09-30 10:00:00+00',
        '2025-09-30 10:00:00+00'
    ) ON CONFLICT DO NOTHING;

    RAISE NOTICE '✅ Owner financial seed data created successfully';
    RAISE NOTICE '   - Payment schedule created (bi-monthly: 11th & 20th)';
    RAISE NOTICE '   - October 2025 statement (draft): 375,000 XOF';
    RAISE NOTICE '   - September 2025 statement (sent): 395,000 XOF';
    RAISE NOTICE '   - Rental income records: 2';
    RAISE NOTICE '   - Expense records: 3';
    RAISE NOTICE '   - Adjustment records: 1';

EXCEPTION
    WHEN OTHERS THEN
        RAISE WARNING 'Error seeding owner financial data: %', SQLERRM;
        RAISE NOTICE 'This is non-fatal - continuing migration';
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Clean up seed data in reverse order
DELETE FROM owner.owner_adjustments WHERE description LIKE '%Early payment incentive%';
DELETE FROM owner.owner_expenses WHERE description IN ('Garden maintenance and landscaping', 'Plumbing repair - kitchen sink replacement', 'Water and electricity charges');
DELETE FROM owner.owner_rental_incomes WHERE property_reference = 'PROP-001';
DELETE FROM owner.owner_statements WHERE statement_number LIKE 'STMT-2025-%';
DELETE FROM owner.payment_schedules WHERE owner_id = '550e8400-e29b-41d4-a716-446655440302';

-- +goose StatementEnd
