-- MAAGI Tax Module - Country Tax Configuration Data
-- This script creates country-specific tax configurations for West Africa

\echo 'Creating tax country configuration data...';

-- Create country tax configurations table if not exists
CREATE TABLE IF NOT EXISTS tax.country_tax_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Country identification
    country_code CHAR(2) NOT NULL UNIQUE, -- ISO country code
    country_name VARCHAR(100) NOT NULL,
    
    -- Currency information
    currency_code CHAR(3) NOT NULL,
    currency_name VARCHAR(50) NOT NULL,
    smallest_unit_name VARCHAR(20), -- e.g., "centime", "pesewa", "kobo"
    
    -- Tax calculation parameters
    property_tax_rate DECIMAL(5,4) NOT NULL, -- Annual property tax rate (e.g., 0.0150 = 1.5%)
    rental_income_tax_rate DECIMAL(5,4), -- Tax rate on rental income
    
    -- Payment schedule defaults
    default_payment_schedule tax.payment_schedule DEFAULT 'quarterly',
    payment_due_day INTEGER DEFAULT 15, -- Day of month when payments are due
    
    -- Penalty and interest rates
    late_payment_penalty_rate DECIMAL(5,4) DEFAULT 0.02, -- Daily penalty rate (2%)
    interest_rate DECIMAL(5,4) DEFAULT 0.05, -- Annual interest rate (5%)
    grace_period_days INTEGER DEFAULT 30, -- Grace period before penalties apply
    
    -- Compliance thresholds
    compliance_threshold DECIMAL(3,2) DEFAULT 80.00, -- Minimum score for compliance (80%)
    critical_threshold DECIMAL(3,2) DEFAULT 50.00, -- Below this is critical non-compliance
    
    -- Declaration requirements
    requires_annual_declaration BOOLEAN DEFAULT TRUE,
    declaration_deadline_month INTEGER DEFAULT 3, -- March
    declaration_deadline_day INTEGER DEFAULT 31, -- March 31st
    
    -- Legal framework
    tax_law_reference TEXT,
    enforcement_authority VARCHAR(200),
    appeals_authority VARCHAR(200),
    
    -- Exemptions and deductions
    standard_deduction BIGINT DEFAULT 0, -- Standard deduction amount in smallest currency unit
    max_deduction_percentage DECIMAL(3,2) DEFAULT 20.00, -- Maximum deduction as % of property value
    
    -- Administrative details
    tax_office_address TEXT,
    tax_office_phone VARCHAR(50),
    tax_office_email VARCHAR(100),
    online_portal_url VARCHAR(500),
    
    -- Configuration status
    is_active BOOLEAN DEFAULT TRUE,
    effective_from DATE NOT NULL,
    effective_to DATE,
    
    -- Notes and metadata
    notes TEXT,
    metadata JSONB DEFAULT '{}'
);

-- Create indexes for country configs
CREATE INDEX idx_country_tax_configs_country ON tax.country_tax_configs(country_code);
CREATE INDEX idx_country_tax_configs_active ON tax.country_tax_configs(is_active, effective_from);

\echo 'Inserting West Africa country tax configurations...';

-- Senegal (SN) Configuration
INSERT INTO tax.country_tax_configs (
    country_code,
    country_name,
    currency_code,
    currency_name,
    smallest_unit_name,
    property_tax_rate,
    rental_income_tax_rate,
    default_payment_schedule,
    payment_due_day,
    late_payment_penalty_rate,
    interest_rate,
    grace_period_days,
    compliance_threshold,
    critical_threshold,
    requires_annual_declaration,
    declaration_deadline_month,
    declaration_deadline_day,
    tax_law_reference,
    enforcement_authority,
    appeals_authority,
    standard_deduction,
    max_deduction_percentage,
    tax_office_address,
    tax_office_phone,
    tax_office_email,
    online_portal_url,
    effective_from,
    notes
) VALUES (
    'SN',
    'Senegal',
    'XOF',
    'West African CFA Franc',
    'centime',
    0.0150, -- 1.5% annual property tax rate
    0.1500, -- 15% rental income tax rate
    'quarterly',
    15, -- Due on 15th of each quarter month
    0.02, -- 2% daily penalty rate
    0.05, -- 5% annual interest rate
    30, -- 30-day grace period
    80.00, -- 80% compliance threshold
    50.00, -- 50% critical threshold
    TRUE,
    3, -- March
    31, -- March 31st
    'Loi n° 2013-10 du 28 décembre 2013 portant Code général des Impôts',
    'Direction Générale des Impôts et des Domaines (DGID)',
    'Cour Suprême du Sénégal',
    50000, -- 500 XOF standard deduction
    20.00, -- 20% maximum deduction
    'Avenue Léopold Sédar Senghor, Dakar, Sénégal',
    '+221 33 889 28 00',
    'info@impots.sn',
    'https://impots.gouv.sn',
    '2024-01-01',
    'Based on Senegalese tax code with quarterly payment system'
);

-- Ghana (GH) Configuration
INSERT INTO tax.country_tax_configs (
    country_code,
    country_name,
    currency_code,
    currency_name,
    smallest_unit_name,
    property_tax_rate,
    rental_income_tax_rate,
    default_payment_schedule,
    payment_due_day,
    late_payment_penalty_rate,
    interest_rate,
    grace_period_days,
    compliance_threshold,
    critical_threshold,
    requires_annual_declaration,
    declaration_deadline_month,
    declaration_deadline_day,
    tax_law_reference,
    enforcement_authority,
    appeals_authority,
    standard_deduction,
    max_deduction_percentage,
    tax_office_address,
    tax_office_phone,
    tax_office_email,
    online_portal_url,
    effective_from,
    notes
) VALUES (
    'GH',
    'Ghana',
    'GHS',
    'Ghana Cedi',
    'pesewa',
    0.0075, -- 0.75% annual property tax rate
    0.0800, -- 8% rental income tax rate
    'annual',
    31, -- Due on 31st of month
    0.015, -- 1.5% daily penalty rate
    0.06, -- 6% annual interest rate
    60, -- 60-day grace period
    75.00, -- 75% compliance threshold
    45.00, -- 45% critical threshold
    TRUE,
    4, -- April
    30, -- April 30th
    'Ghana Revenue Authority Act, 2009 (Act 791)',
    'Ghana Revenue Authority (GRA)',
    'High Court of Ghana',
    20, -- 0.20 GHS standard deduction
    25.00, -- 25% maximum deduction
    'Revenue House, Ring Road Central, Accra, Ghana',
    '+233 302 904 900',
    'info@gra.gov.gh',
    'https://gra.gov.gh',
    '2024-01-01',
    'Ghana Revenue Authority property tax system with annual assessment'
);

-- Nigeria (NG) Configuration  
INSERT INTO tax.country_tax_configs (
    country_code,
    country_name,
    currency_code,
    currency_name,
    smallest_unit_name,
    property_tax_rate,
    rental_income_tax_rate,
    default_payment_schedule,
    payment_due_day,
    late_payment_penalty_rate,
    interest_rate,
    grace_period_days,
    compliance_threshold,
    critical_threshold,
    requires_annual_declaration,
    declaration_deadline_month,
    declaration_deadline_day,
    tax_law_reference,
    enforcement_authority,
    appeals_authority,
    standard_deduction,
    max_deduction_percentage,
    tax_office_address,
    tax_office_phone,
    tax_office_email,
    online_portal_url,
    effective_from,
    notes
) VALUES (
    'NG',
    'Nigeria',
    'NGN',
    'Nigerian Naira',
    'kobo',
    0.0050, -- 0.5% annual property tax rate
    0.1000, -- 10% rental income tax rate
    'annual',
    31, -- Due on 31st of month
    0.025, -- 2.5% daily penalty rate
    0.07, -- 7% annual interest rate
    45, -- 45-day grace period
    80.00, -- 80% compliance threshold
    50.00, -- 50% critical threshold
    TRUE,
    6, -- June
    30, -- June 30th
    'Land Use Act 1978 and State Property Tax Laws',
    'Federal Inland Revenue Service (FIRS) / State Internal Revenue Service',
    'Federal High Court / State High Court',
    10000, -- 100 NGN standard deduction
    15.00, -- 15% maximum deduction
    'Plot 768/769 Cadastral Zone AO1, Central Business District, Abuja',
    '+234 9 461 4444',
    'contactcenter@firs.gov.ng',
    'https://www.firs.gov.ng',
    '2024-01-01',
    'Nigerian federal and state property tax system with state-level administration'
);

-- Sierra Leone (SL) Configuration
INSERT INTO tax.country_tax_configs (
    country_code,
    country_name,
    currency_code,
    currency_name,
    smallest_unit_name,
    property_tax_rate,
    rental_income_tax_rate,
    default_payment_schedule,
    payment_due_day,
    late_payment_penalty_rate,
    interest_rate,
    grace_period_days,
    compliance_threshold,
    critical_threshold,
    requires_annual_declaration,
    declaration_deadline_month,
    declaration_deadline_day,
    tax_law_reference,
    enforcement_authority,
    appeals_authority,
    standard_deduction,
    max_deduction_percentage,
    tax_office_address,
    tax_office_phone,
    tax_office_email,
    online_portal_url,
    effective_from,
    notes
) VALUES (
    'SL',
    'Sierra Leone',
    'SLE',
    'Sierra Leone Leone',
    'cent',
    0.0100, -- 1.0% annual property tax rate
    0.1500, -- 15% rental income tax rate
    'semi_annual',
    30, -- Due on 30th of month
    0.03, -- 3% daily penalty rate
    0.08, -- 8% annual interest rate
    21, -- 21-day grace period
    75.00, -- 75% compliance threshold
    45.00, -- 45% critical threshold
    TRUE,
    5, -- May
    31, -- May 31st
    'Income Tax Act 2000 and Local Tax Act',
    'National Revenue Authority (NRA)',
    'High Court of Sierra Leone',
    500, -- 5.00 SLE standard deduction
    20.00, -- 20% maximum deduction
    'NRA Building, George Street, Freetown, Sierra Leone',
    '+232 22 226 481',
    'info@nra.gov.sl',
    'https://nra.gov.sl',
    '2024-01-01',
    'Sierra Leone National Revenue Authority property tax with semi-annual payments'
);

-- Liberia (LR) Configuration
INSERT INTO tax.country_tax_configs (
    country_code,
    country_name,
    currency_code,
    currency_name,
    smallest_unit_name,
    property_tax_rate,
    rental_income_tax_rate,
    default_payment_schedule,
    payment_due_day,
    late_payment_penalty_rate,
    interest_rate,
    grace_period_days,
    compliance_threshold,
    critical_threshold,
    requires_annual_declaration,
    declaration_deadline_month,
    declaration_deadline_day,
    tax_law_reference,
    enforcement_authority,
    appeals_authority,
    standard_deduction,
    max_deduction_percentage,
    tax_office_address,
    tax_office_phone,
    tax_office_email,
    online_portal_url,
    effective_from,
    notes
) VALUES (
    'LR',
    'Liberia',
    'LRD',
    'Liberian Dollar',
    'cent',
    0.0075, -- 0.75% annual property tax rate
    0.1250, -- 12.5% rental income tax rate
    'quarterly',
    15, -- Due on 15th of month
    0.025, -- 2.5% daily penalty rate
    0.06, -- 6% annual interest rate
    30, -- 30-day grace period
    75.00, -- 75% compliance threshold
    50.00, -- 50% critical threshold
    TRUE,
    4, -- April
    15, -- April 15th
    'Revenue Code of Liberia Title 35',
    'Liberia Revenue Authority (LRA)',
    'Supreme Court of Liberia',
    2500, -- 25.00 LRD standard deduction
    18.00, -- 18% maximum deduction
    'LRA Building, UN Drive, Monrovia, Liberia',
    '+231 77 123 456',
    'info@lra.gov.lr',
    'https://lra.gov.lr',
    '2024-01-01',
    'Liberian property tax system with quarterly payment schedule'
);

\echo 'Creating country-specific helper functions...';

-- Function to get country tax configuration
CREATE OR REPLACE FUNCTION tax.get_country_config(country_param CHAR(2))
RETURNS tax.country_tax_configs AS $$
DECLARE
    config_record tax.country_tax_configs;
BEGIN
    SELECT * INTO config_record
    FROM tax.country_tax_configs
    WHERE country_code = country_param 
      AND is_active = TRUE
      AND effective_from <= CURRENT_DATE
      AND (effective_to IS NULL OR effective_to >= CURRENT_DATE);
    
    IF NOT FOUND THEN
        RAISE EXCEPTION 'No active tax configuration found for country: %', country_param;
    END IF;
    
    RETURN config_record;
END;
$$ LANGUAGE plpgsql STABLE;

-- Function to calculate property tax for a country
CREATE OR REPLACE FUNCTION tax.calculate_property_tax(
    property_value BIGINT,
    country_param CHAR(2),
    rental_income BIGINT DEFAULT 0,
    deductions BIGINT DEFAULT 0
) RETURNS BIGINT AS $$
DECLARE
    config tax.country_tax_configs;
    property_tax BIGINT;
    rental_tax BIGINT;
    total_deductions BIGINT;
    max_deductions BIGINT;
BEGIN
    config := tax.get_country_config(country_param);
    
    -- Calculate property tax on assessed value
    property_tax := ROUND(property_value * config.property_tax_rate);
    
    -- Calculate rental income tax if applicable
    rental_tax := 0;
    IF rental_income > 0 AND config.rental_income_tax_rate IS NOT NULL THEN
        rental_tax := ROUND(rental_income * config.rental_income_tax_rate);
    END IF;
    
    -- Apply deductions (limited by max percentage)
    max_deductions := ROUND(property_value * config.max_deduction_percentage / 100);
    total_deductions := LEAST(deductions + config.standard_deduction, max_deductions);
    
    -- Calculate final tax amount
    RETURN GREATEST(0, property_tax + rental_tax - ROUND(total_deductions * config.property_tax_rate));
END;
$$ LANGUAGE plpgsql STABLE;

-- Function to get payment due dates for a tax year
CREATE OR REPLACE FUNCTION tax.get_payment_due_dates(
    country_param CHAR(2),
    tax_year_param INTEGER,
    schedule_param tax.payment_schedule DEFAULT NULL
) RETURNS TABLE(due_date DATE, installment_number INTEGER) AS $$
DECLARE
    config tax.country_tax_configs;
    schedule tax.payment_schedule;
    base_date DATE;
    installment_count INTEGER;
    month_interval INTEGER;
    i INTEGER;
BEGIN
    config := tax.get_country_config(country_param);
    schedule := COALESCE(schedule_param, config.default_payment_schedule);
    
    -- Determine installment count and interval
    CASE schedule
        WHEN 'monthly' THEN 
            installment_count := 12;
            month_interval := 1;
        WHEN 'quarterly' THEN 
            installment_count := 4;
            month_interval := 3;
        WHEN 'semi_annual' THEN 
            installment_count := 2;
            month_interval := 6;
        WHEN 'annual' THEN 
            installment_count := 1;
            month_interval := 12;
    END CASE;
    
    -- Generate due dates
    FOR i IN 1..installment_count LOOP
        base_date := make_date(tax_year_param, ((i-1) * month_interval) + 1, config.payment_due_day);
        due_date := base_date;
        installment_number := i;
        RETURN NEXT;
    END LOOP;
END;
$$ LANGUAGE plpgsql STABLE;

-- Function to check if declaration is required for a tax year
CREATE OR REPLACE FUNCTION tax.is_declaration_required(
    country_param CHAR(2),
    tax_year_param INTEGER
) RETURNS BOOLEAN AS $$
DECLARE
    config tax.country_tax_configs;
BEGIN
    config := tax.get_country_config(country_param);
    RETURN config.requires_annual_declaration;
END;
$$ LANGUAGE plpgsql STABLE;

-- Function to get declaration deadline for a tax year
CREATE OR REPLACE FUNCTION tax.get_declaration_deadline(
    country_param CHAR(2),
    tax_year_param INTEGER
) RETURNS DATE AS $$
DECLARE
    config tax.country_tax_configs;
BEGIN
    config := tax.get_country_config(country_param);
    
    IF NOT config.requires_annual_declaration THEN
        RETURN NULL;
    END IF;
    
    RETURN make_date(
        tax_year_param + 1, -- Following year
        config.declaration_deadline_month,
        config.declaration_deadline_day
    );
END;
$$ LANGUAGE plpgsql STABLE;

\echo 'Granting permissions on country configurations...';

-- Grant permissions
GRANT ALL PRIVILEGES ON tax.country_tax_configs TO maagi_user;
GRANT EXECUTE ON FUNCTION tax.get_country_config TO maagi_user;
GRANT EXECUTE ON FUNCTION tax.calculate_property_tax TO maagi_user;
GRANT EXECUTE ON FUNCTION tax.get_payment_due_dates TO maagi_user;
GRANT EXECUTE ON FUNCTION tax.is_declaration_required TO maagi_user;
GRANT EXECUTE ON FUNCTION tax.get_declaration_deadline TO maagi_user;

-- Add comments
COMMENT ON TABLE tax.country_tax_configs IS 'Country-specific tax configurations for West Africa';
COMMENT ON FUNCTION tax.get_country_config IS 'Retrieves active tax configuration for a country';
COMMENT ON FUNCTION tax.calculate_property_tax IS 'Calculates property tax based on country-specific rates and rules';
COMMENT ON FUNCTION tax.get_payment_due_dates IS 'Generates payment due dates based on country schedule';
COMMENT ON FUNCTION tax.is_declaration_required IS 'Checks if annual declaration is required for a country';
COMMENT ON FUNCTION tax.get_declaration_deadline IS 'Returns declaration deadline date for a country and tax year';

\echo 'Tax country configurations created successfully!';