-- MAAGI Tax Module - Views, Functions, and Triggers
-- This script creates tax module statistics views, helper functions, and automation triggers

\echo 'Creating tax module statistics views...';

-- Tax account statistics view
CREATE VIEW tax.tax_account_statistics AS
SELECT 
    tenant_id,
    COUNT(*) as total_accounts,
    COUNT(*) FILTER (WHERE status = 'active') as active_accounts,
    COUNT(*) FILTER (WHERE status = 'suspended') as suspended_accounts,
    COUNT(*) FILTER (WHERE status = 'closed') as closed_accounts,
    COUNT(*) FILTER (WHERE is_compliant = true) as compliant_accounts,
    COUNT(*) FILTER (WHERE is_compliant = false) as non_compliant_accounts,
    AVG(compliance_score) as avg_compliance_score,
    MIN(compliance_score) as min_compliance_score,
    MAX(compliance_score) as max_compliance_score,
    COUNT(DISTINCT country) as countries_covered,
    COUNT(DISTINCT tax_year) as tax_years_covered,
    SUM(current_assessment_amount) as total_assessment_value,
    AVG(current_assessment_amount) as avg_assessment_value
FROM tax.tax_accounts
GROUP BY tenant_id;

-- Tax payment statistics view
CREATE VIEW tax.tax_payment_statistics AS
SELECT 
    tp.tenant_id,
    tp.tax_year,
    COUNT(*) as total_payments,
    COUNT(*) FILTER (WHERE status = 'completed') as completed_payments,
    COUNT(*) FILTER (WHERE status = 'pending') as pending_payments,
    COUNT(*) FILTER (WHERE status = 'failed') as failed_payments,
    COUNT(*) FILTER (WHERE is_late = true) as late_payments,
    COUNT(*) FILTER (WHERE is_reconciled = true) as reconciled_payments,
    SUM(amount) as total_payment_amount,
    SUM(CASE WHEN status = 'completed' THEN amount ELSE 0 END) as total_collected,
    SUM(penalty_applied) as total_penalties,
    AVG(CASE WHEN is_late THEN days_late END) as avg_late_days,
    COUNT(DISTINCT payment_method) as payment_methods_used,
    AVG(amount) as avg_payment_amount
FROM tax.tax_payments tp
GROUP BY tp.tenant_id, tp.tax_year;

-- Tax declaration statistics view
CREATE VIEW tax.tax_declaration_statistics AS
SELECT 
    td.tenant_id,
    td.tax_year,
    COUNT(*) as total_declarations,
    COUNT(*) FILTER (WHERE status = 'submitted') as submitted_declarations,
    COUNT(*) FILTER (WHERE status = 'accepted') as accepted_declarations,
    COUNT(*) FILTER (WHERE status = 'rejected') as rejected_declarations,
    COUNT(*) FILTER (WHERE is_amendment = true) as amendment_declarations,
    COUNT(*) FILTER (WHERE is_validated = true) as validated_declarations,
    AVG(property_value_amount) as avg_property_value,
    AVG(rental_income_amount) as avg_rental_income,
    AVG(taxable_income_amount) as avg_taxable_income,
    SUM(property_value_amount) as total_property_value,
    SUM(rental_income_amount) as total_rental_income,
    SUM(taxable_income_amount) as total_taxable_income
FROM tax.tax_declarations td
GROUP BY td.tenant_id, td.tax_year;

-- Tax compliance overview view
CREATE VIEW tax.tax_compliance_overview AS
SELECT 
    ta.tenant_id,
    ta.tax_year,
    ta.country,
    COUNT(ta.id) as total_accounts,
    
    -- Compliance metrics
    COUNT(ta.id) FILTER (WHERE ta.is_compliant = true) as compliant_accounts,
    COUNT(ta.id) FILTER (WHERE ta.is_compliant = false) as non_compliant_accounts,
    ROUND(AVG(ta.compliance_score), 2) as avg_compliance_score,
    
    -- Payment metrics
    COUNT(tp.id) as total_payments,
    COUNT(tp.id) FILTER (WHERE tp.status = 'completed') as completed_payments,
    COUNT(tp.id) FILTER (WHERE tp.is_late = true) as late_payments,
    COALESCE(SUM(tp.amount) FILTER (WHERE tp.status = 'completed'), 0) as total_collected,
    COALESCE(SUM(tp.penalty_applied), 0) as total_penalties,
    
    -- Declaration metrics
    COUNT(td.id) as total_declarations,
    COUNT(td.id) FILTER (WHERE td.status = 'accepted') as accepted_declarations,
    COUNT(td.id) FILTER (WHERE td.is_amendment = true) as amendment_declarations,
    
    -- Notice metrics
    COUNT(tn.id) as total_notices,
    COUNT(tn.id) FILTER (WHERE tn.notice_type = 'overdue_notice') as overdue_notices,
    COUNT(tn.id) FILTER (WHERE tn.is_urgent = true) as urgent_notices,
    
    -- Legal proceedings
    COUNT(tlp.id) as total_legal_proceedings,
    COUNT(tlp.id) FILTER (WHERE tlp.status = 'in_progress') as active_legal_proceedings
    
FROM tax.tax_accounts ta
LEFT JOIN tax.tax_payments tp ON ta.id = tp.tax_account_id
LEFT JOIN tax.tax_declarations td ON ta.id = td.tax_account_id
LEFT JOIN tax.tax_notices tn ON ta.id = tn.tax_account_id
LEFT JOIN tax.tax_legal_proceedings tlp ON ta.id = tlp.tax_account_id
GROUP BY ta.tenant_id, ta.tax_year, ta.country;

-- Overdue payments view
CREATE VIEW tax.overdue_payments_view AS
SELECT 
    ti.tenant_id,
    ti.tax_account_id,
    ti.id as installment_id,
    ti.installment_number,
    ti.tax_year,
    ti.amount,
    ti.currency,
    ti.due_date,
    ti.days_overdue,
    ti.penalty_amount,
    ta.tax_identifier,
    ta.country,
    ta.owner_id,
    ta.property_id
FROM tax.tax_installments ti
JOIN tax.tax_accounts ta ON ti.tax_account_id = ta.id
WHERE ti.status IN ('pending', 'overdue', 'partial')
  AND ti.due_date < CURRENT_DATE;

\echo 'Creating tax module helper functions...';

-- Function to calculate tax compliance score
CREATE OR REPLACE FUNCTION tax.calculate_compliance_score(account_id UUID, tax_year_param INTEGER)
RETURNS DECIMAL(5,2) AS $$
DECLARE
    compliance_score DECIMAL(5,2) := 100.00;
    payment_compliance DECIMAL(5,2);
    declaration_compliance DECIMAL(5,2);
    notice_compliance DECIMAL(5,2);
    total_installments INTEGER;
    paid_installments INTEGER;
    overdue_installments INTEGER;
    required_declarations INTEGER;
    submitted_declarations INTEGER;
    validated_declarations INTEGER;
    pending_notices INTEGER;
    urgent_notices INTEGER;
BEGIN
    -- Payment compliance (50% weight)
    SELECT COUNT(*), 
           COUNT(*) FILTER (WHERE status = 'paid'),
           COUNT(*) FILTER (WHERE status = 'overdue')
    INTO total_installments, paid_installments, overdue_installments
    FROM tax.tax_installments
    WHERE tax_account_id = account_id AND tax_year = tax_year_param;
    
    IF total_installments > 0 THEN
        payment_compliance := (paid_installments::DECIMAL / total_installments) * 100;
        -- Penalty for overdue payments
        payment_compliance := payment_compliance - (overdue_installments * 10);
    ELSE
        payment_compliance := 100;
    END IF;
    
    -- Declaration compliance (30% weight)
    SELECT 1, -- Assuming 1 declaration required per year
           COUNT(*) FILTER (WHERE status IN ('submitted', 'accepted')),
           COUNT(*) FILTER (WHERE status = 'accepted')
    INTO required_declarations, submitted_declarations, validated_declarations
    FROM tax.tax_declarations
    WHERE tax_account_id = account_id AND tax_year = tax_year_param;
    
    IF submitted_declarations >= required_declarations THEN
        declaration_compliance := 100;
        -- Bonus for validated declarations
        IF validated_declarations >= required_declarations THEN
            declaration_compliance := 105;
        END IF;
    ELSE
        declaration_compliance := (submitted_declarations::DECIMAL / required_declarations) * 100;
    END IF;
    
    -- Notice compliance (20% weight)
    SELECT COUNT(*) FILTER (WHERE requires_response = true AND response_date IS NULL),
           COUNT(*) FILTER (WHERE is_urgent = true AND acknowledged_date IS NULL)
    INTO pending_notices, urgent_notices
    FROM tax.tax_notices
    WHERE tax_account_id = account_id AND created_at >= (tax_year_param || '-01-01')::DATE;
    
    notice_compliance := 100;
    -- Penalty for pending responses
    notice_compliance := notice_compliance - (pending_notices * 5);
    -- Higher penalty for urgent notices
    notice_compliance := notice_compliance - (urgent_notices * 15);
    
    -- Calculate weighted average
    compliance_score := (payment_compliance * 0.5) + (declaration_compliance * 0.3) + (notice_compliance * 0.2);
    
    -- Ensure score is within bounds
    compliance_score := GREATEST(0, LEAST(100, compliance_score));
    
    RETURN compliance_score;
END;
$$ LANGUAGE plpgsql STABLE;

-- Function to update installment status based on due dates
CREATE OR REPLACE FUNCTION tax.update_installment_status()
RETURNS INTEGER AS $$
DECLARE
    updated_count INTEGER;
BEGIN
    UPDATE tax.tax_installments 
    SET 
        status = 'overdue',
        is_overdue = true,
        days_overdue = EXTRACT(days FROM (CURRENT_DATE - due_date))::INTEGER,
        updated_at = NOW()
    WHERE status = 'pending' 
      AND due_date < CURRENT_DATE;
    
    GET DIAGNOSTICS updated_count = ROW_COUNT;
    RETURN updated_count;
END;
$$ LANGUAGE plpgsql;

-- Function to calculate penalty amount
CREATE OR REPLACE FUNCTION tax.calculate_penalty_amount(
    base_amount BIGINT, 
    days_late INTEGER, 
    penalty_rate DECIMAL DEFAULT 0.02
) RETURNS BIGINT AS $$
BEGIN
    -- Simple daily penalty calculation
    -- penalty_rate is daily rate (e.g., 0.02 = 2% per day)
    RETURN GREATEST(0, ROUND(base_amount * penalty_rate * days_late));
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Function to generate installments for a tax account
CREATE OR REPLACE FUNCTION tax.generate_installments(
    account_id UUID,
    year_param INTEGER,
    total_amount BIGINT,
    schedule_param tax.payment_schedule
) RETURNS INTEGER AS $$
DECLARE
    installment_count INTEGER;
    installment_amount BIGINT;
    due_date_base DATE;
    i INTEGER;
    month_offset INTEGER;
BEGIN
    -- Determine number of installments based on schedule
    CASE schedule_param
        WHEN 'monthly' THEN installment_count := 12;
        WHEN 'quarterly' THEN installment_count := 4;
        WHEN 'semi_annual' THEN installment_count := 2;
        WHEN 'annual' THEN installment_count := 1;
    END CASE;
    
    installment_amount := total_amount / installment_count;
    due_date_base := (year_param || '-01-01')::DATE;
    
    -- Generate installments
    FOR i IN 1..installment_count LOOP
        CASE schedule_param
            WHEN 'monthly' THEN month_offset := i - 1;
            WHEN 'quarterly' THEN month_offset := (i - 1) * 3;
            WHEN 'semi_annual' THEN month_offset := (i - 1) * 6;
            WHEN 'annual' THEN month_offset := 0;
        END CASE;
        
        INSERT INTO tax.tax_installments (
            tax_account_id,
            tenant_id,
            installment_number,
            tax_year,
            amount,
            currency,
            due_date,
            created_by,
            updated_by
        ) 
        SELECT 
            account_id,
            ta.tenant_id,
            i,
            year_param,
            installment_amount,
            ta.current_assessment_currency,
            due_date_base + INTERVAL '1 month' * month_offset,
            ta.created_by,
            ta.updated_by
        FROM tax.tax_accounts ta
        WHERE ta.id = account_id;
    END LOOP;
    
    RETURN installment_count;
END;
$$ LANGUAGE plpgsql;

-- Function to get overdue installments for a tenant
CREATE OR REPLACE FUNCTION tax.get_overdue_installments(tenant_uuid UUID)
RETURNS TABLE(
    installment_id UUID, 
    tax_account_id UUID, 
    amount BIGINT, 
    days_overdue INTEGER,
    penalty_amount BIGINT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        ti.id,
        ti.tax_account_id,
        ti.amount,
        ti.days_overdue,
        tax.calculate_penalty_amount(ti.amount, ti.days_overdue)
    FROM tax.tax_installments ti
    WHERE ti.tenant_id = tenant_uuid
      AND ti.status IN ('pending', 'overdue', 'partial')
      AND ti.due_date < CURRENT_DATE
    ORDER BY ti.due_date ASC;
END;
$$ LANGUAGE plpgsql STABLE;

-- Function to update compliance scores for all accounts
CREATE OR REPLACE FUNCTION tax.update_all_compliance_scores(year_param INTEGER)
RETURNS INTEGER AS $$
DECLARE
    account_record RECORD;
    updated_count INTEGER := 0;
    new_score DECIMAL(5,2);
    is_compliant_status BOOLEAN;
BEGIN
    FOR account_record IN 
        SELECT id, tenant_id FROM tax.tax_accounts WHERE tax_year = year_param
    LOOP
        new_score := tax.calculate_compliance_score(account_record.id, year_param);
        is_compliant_status := new_score >= 80; -- 80% threshold for compliance
        
        UPDATE tax.tax_accounts 
        SET 
            compliance_score = new_score,
            is_compliant = is_compliant_status,
            last_compliance_check = NOW(),
            updated_at = NOW()
        WHERE id = account_record.id;
        
        updated_count := updated_count + 1;
    END LOOP;
    
    RETURN updated_count;
END;
$$ LANGUAGE plpgsql;

-- Function to get tax revenue summary
CREATE OR REPLACE FUNCTION tax.get_revenue_summary(
    tenant_uuid UUID, 
    year_param INTEGER,
    country_param CHAR(2) DEFAULT NULL
)
RETURNS TABLE(
    total_assessed BIGINT,
    total_collected BIGINT,
    total_pending BIGINT,
    total_overdue BIGINT,
    total_penalties BIGINT,
    collection_rate DECIMAL(5,2)
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        COALESCE(SUM(ta.current_assessment_amount), 0)::BIGINT as total_assessed,
        COALESCE(SUM(tp.amount) FILTER (WHERE tp.status = 'completed'), 0)::BIGINT as total_collected,
        COALESCE(SUM(ti.amount) FILTER (WHERE ti.status = 'pending'), 0)::BIGINT as total_pending,
        COALESCE(SUM(ti.amount) FILTER (WHERE ti.status = 'overdue'), 0)::BIGINT as total_overdue,
        COALESCE(SUM(tp.penalty_applied), 0)::BIGINT as total_penalties,
        CASE 
            WHEN SUM(ta.current_assessment_amount) > 0 THEN
                (SUM(tp.amount) FILTER (WHERE tp.status = 'completed') * 100.0 / SUM(ta.current_assessment_amount))
            ELSE 0
        END as collection_rate
    FROM tax.tax_accounts ta
    LEFT JOIN tax.tax_installments ti ON ta.id = ti.tax_account_id
    LEFT JOIN tax.tax_payments tp ON ta.id = tp.tax_account_id
    WHERE ta.tenant_id = tenant_uuid
      AND ta.tax_year = year_param
      AND (country_param IS NULL OR ta.country = country_param);
END;
$$ LANGUAGE plpgsql STABLE;

\echo 'Creating triggers for automatic updates...';

-- Function to update the updated_at timestamp
CREATE OR REPLACE FUNCTION tax.update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Function to automatically update compliance when payments are made
CREATE OR REPLACE FUNCTION tax.update_compliance_on_payment()
RETURNS TRIGGER AS $$
DECLARE
    account_id UUID;
    tax_year_val INTEGER;
    new_score DECIMAL(5,2);
BEGIN
    IF TG_OP = 'INSERT' OR TG_OP = 'UPDATE' THEN
        account_id := NEW.tax_account_id;
        tax_year_val := NEW.tax_year;
    ELSE
        account_id := OLD.tax_account_id;
        tax_year_val := OLD.tax_year;
    END IF;
    
    -- Recalculate compliance score
    new_score := tax.calculate_compliance_score(account_id, tax_year_val);
    
    -- Update tax account
    UPDATE tax.tax_accounts 
    SET 
        compliance_score = new_score,
        is_compliant = (new_score >= 80),
        last_compliance_check = NOW(),
        updated_at = NOW()
    WHERE id = account_id;
    
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

-- Function to update installment status when payment is processed
CREATE OR REPLACE FUNCTION tax.update_installment_on_payment()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status = 'completed' AND NEW.installment_id IS NOT NULL THEN
        UPDATE tax.tax_installments 
        SET 
            status = 'paid',
            paid_amount = paid_amount + NEW.amount,
            paid_date = NEW.processed_at,
            updated_at = NOW()
        WHERE id = NEW.installment_id;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create triggers for all tables with updated_at column
CREATE TRIGGER update_tax_accounts_updated_at
    BEFORE UPDATE ON tax.tax_accounts
    FOR EACH ROW EXECUTE FUNCTION tax.update_updated_at_column();

CREATE TRIGGER update_tax_installments_updated_at
    BEFORE UPDATE ON tax.tax_installments
    FOR EACH ROW EXECUTE FUNCTION tax.update_updated_at_column();

CREATE TRIGGER update_tax_payments_updated_at
    BEFORE UPDATE ON tax.tax_payments
    FOR EACH ROW EXECUTE FUNCTION tax.update_updated_at_column();

CREATE TRIGGER update_tax_declarations_updated_at
    BEFORE UPDATE ON tax.tax_declarations
    FOR EACH ROW EXECUTE FUNCTION tax.update_updated_at_column();

CREATE TRIGGER update_tax_notices_updated_at
    BEFORE UPDATE ON tax.tax_notices
    FOR EACH ROW EXECUTE FUNCTION tax.update_updated_at_column();

CREATE TRIGGER update_tax_legal_proceedings_updated_at
    BEFORE UPDATE ON tax.tax_legal_proceedings
    FOR EACH ROW EXECUTE FUNCTION tax.update_updated_at_column();

-- Create compliance update triggers
CREATE TRIGGER update_compliance_on_payment_change
    AFTER INSERT OR UPDATE OR DELETE ON tax.tax_payments
    FOR EACH ROW EXECUTE FUNCTION tax.update_compliance_on_payment();

CREATE TRIGGER update_installment_on_payment_completed
    AFTER UPDATE ON tax.tax_payments
    FOR EACH ROW EXECUTE FUNCTION tax.update_installment_on_payment();

\echo 'Granting permissions to application users...';

-- Grant permissions on tables
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA tax TO maagi_user;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA tax TO maagi_user;

-- Grant permissions on views
GRANT SELECT ON tax.tax_account_statistics TO maagi_user;
GRANT SELECT ON tax.tax_payment_statistics TO maagi_user;
GRANT SELECT ON tax.tax_declaration_statistics TO maagi_user;
GRANT SELECT ON tax.tax_compliance_overview TO maagi_user;
GRANT SELECT ON tax.overdue_payments_view TO maagi_user;

-- Grant execute on functions
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA tax TO maagi_user;

\echo 'Adding comprehensive table and column comments...';

-- Table comments
COMMENT ON TABLE tax.tax_accounts IS 'West Africa property tax accounts with multi-country support';
COMMENT ON TABLE tax.tax_installments IS 'Tax payment installments based on payment schedule';
COMMENT ON TABLE tax.tax_payments IS 'Individual tax payments with reconciliation tracking';
COMMENT ON TABLE tax.tax_declarations IS 'Tax declarations and amendments with validation workflow';
COMMENT ON TABLE tax.tax_notices IS 'Tax notices and official communications';
COMMENT ON TABLE tax.tax_legal_proceedings IS 'Legal proceedings and dispute management';

-- Critical column comments
COMMENT ON COLUMN tax.tax_accounts.tenant_id IS 'CRITICAL: Tenant organization ID for multi-tenant isolation';
COMMENT ON COLUMN tax.tax_accounts.current_assessment_amount IS 'Assessment amount in smallest currency unit (cents/centimes)';
COMMENT ON COLUMN tax.tax_accounts.compliance_score IS 'Compliance score from 0-100 based on payments, declarations, and notices';
COMMENT ON COLUMN tax.tax_payments.amount IS 'Payment amount in smallest currency unit (cents/centimes)';
COMMENT ON COLUMN tax.tax_payments.penalty_applied IS 'Penalty amount in smallest currency unit (cents/centimes)';
COMMENT ON COLUMN tax.tax_declarations.property_value_amount IS 'Property value in smallest currency unit (cents/centimes)';
COMMENT ON COLUMN tax.tax_declarations.taxable_income_amount IS 'Calculated taxable income in smallest currency unit (cents/centimes)';

-- View comments
COMMENT ON VIEW tax.tax_account_statistics IS 'Aggregated statistics for tax accounts by tenant';
COMMENT ON VIEW tax.tax_payment_statistics IS 'Payment statistics and collection rates by tenant and year';
COMMENT ON VIEW tax.tax_declaration_statistics IS 'Declaration submission and validation statistics';
COMMENT ON VIEW tax.tax_compliance_overview IS 'Comprehensive compliance overview across all tax activities';
COMMENT ON VIEW tax.overdue_payments_view IS 'Current overdue payments requiring attention';

-- Function comments
COMMENT ON FUNCTION tax.calculate_compliance_score IS 'Calculates weighted compliance score based on payments, declarations, and notices';
COMMENT ON FUNCTION tax.update_installment_status IS 'Updates installment status to overdue based on due dates';
COMMENT ON FUNCTION tax.calculate_penalty_amount IS 'Calculates penalty amount based on base amount and days late';
COMMENT ON FUNCTION tax.generate_installments IS 'Generates payment installments for a tax account based on schedule';
COMMENT ON FUNCTION tax.get_revenue_summary IS 'Returns comprehensive revenue summary for a tenant and tax year';

\echo 'Tax module views, functions, and triggers created successfully!';