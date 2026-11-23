-- +goose Up
-- +goose StatementBegin
-- Create financial schema tables

-- Invoices table
CREATE TABLE financial.invoices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    invoice_number VARCHAR(100) UNIQUE NOT NULL,
    
    -- Related entities
    property_id UUID,
    owner_id UUID,
    customer_id UUID,
    lease_id UUID,
    
    -- Invoice details
    invoice_type VARCHAR(50) NOT NULL CHECK (invoice_type IN ('rental', 'maintenance', 'utility', 'penalty', 'deposit', 'other')),
    status VARCHAR(50) DEFAULT 'draft' CHECK (status IN ('draft', 'sent', 'partial', 'paid', 'overdue', 'cancelled', 'refunded')),
    
    -- Dates
    issue_date DATE NOT NULL,
    due_date DATE NOT NULL,
    paid_date DATE,
    period_start DATE,
    period_end DATE,
    
    -- Amounts
    subtotal DECIMAL(15, 2) NOT NULL,
    tax_amount DECIMAL(15, 2) DEFAULT 0,
    discount_amount DECIMAL(15, 2) DEFAULT 0,
    total_amount DECIMAL(15, 2) NOT NULL,
    paid_amount DECIMAL(15, 2) DEFAULT 0,
    balance_amount DECIMAL(15, 2) GENERATED ALWAYS AS (total_amount - paid_amount) STORED,
    currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Additional information
    description TEXT,
    notes TEXT,
    payment_terms TEXT,
    late_fee_percentage DECIMAL(5, 2),
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Invoice line items
CREATE TABLE financial.invoice_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    invoice_id UUID NOT NULL REFERENCES financial.invoices(id) ON DELETE CASCADE,
    
    -- Item details
    item_type VARCHAR(50) NOT NULL,
    description VARCHAR(500) NOT NULL,
    quantity DECIMAL(10, 2) DEFAULT 1,
    unit_price DECIMAL(15, 2) NOT NULL,
    tax_rate DECIMAL(5, 2) DEFAULT 0,
    discount_rate DECIMAL(5, 2) DEFAULT 0,
    
    -- Calculated amounts
    subtotal DECIMAL(15, 2) GENERATED ALWAYS AS (quantity * unit_price) STORED,
    tax_amount DECIMAL(15, 2) GENERATED ALWAYS AS ((quantity * unit_price) * tax_rate / 100) STORED,
    discount_amount DECIMAL(15, 2) GENERATED ALWAYS AS ((quantity * unit_price) * discount_rate / 100) STORED,
    total DECIMAL(15, 2) GENERATED ALWAYS AS ((quantity * unit_price) + ((quantity * unit_price) * tax_rate / 100) - ((quantity * unit_price) * discount_rate / 100)) STORED,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Payments table
CREATE TABLE financial.payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    payment_number VARCHAR(100) UNIQUE NOT NULL,
    
    -- Related entities
    invoice_id UUID REFERENCES financial.invoices(id) ON DELETE SET NULL,
    property_id UUID,
    payer_id UUID,
    
    -- Payment details
    payment_type VARCHAR(50) NOT NULL CHECK (payment_type IN ('cash', 'check', 'bank_transfer', 'credit_card', 'mobile_money', 'other')),
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'refunded', 'cancelled')),
    
    -- Amounts
    amount DECIMAL(15, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Payment information
    payment_date DATE NOT NULL,
    reference_number VARCHAR(255),
    payment_method_details JSONB,
    
    -- Processing information
    processed_at TIMESTAMP WITH TIME ZONE,
    processor_reference VARCHAR(255),
    processing_fee DECIMAL(15, 2) DEFAULT 0,
    
    -- Additional information
    description TEXT,
    notes TEXT,
    receipt_url TEXT,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- Transactions table (general ledger)
CREATE TABLE financial.transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    transaction_number VARCHAR(100) UNIQUE NOT NULL,
    
    -- Transaction details
    transaction_type financial.transaction_type NOT NULL,
    category VARCHAR(100) NOT NULL,
    subcategory VARCHAR(100),
    
    -- Related entities
    property_id UUID,
    invoice_id UUID REFERENCES financial.invoices(id) ON DELETE SET NULL,
    payment_id UUID REFERENCES financial.payments(id) ON DELETE SET NULL,
    
    -- Amounts
    amount DECIMAL(15, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Accounting
    debit_account VARCHAR(100),
    credit_account VARCHAR(100),
    
    -- Transaction information
    transaction_date DATE NOT NULL,
    description TEXT NOT NULL,
    reference VARCHAR(255),
    
    -- Status
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'posted', 'reconciled', 'void')),
    posted_at TIMESTAMP WITH TIME ZONE,
    reconciled_at TIMESTAMP WITH TIME ZONE,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- Expense categories
CREATE TABLE financial.expense_categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    code VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    parent_id UUID REFERENCES financial.expense_categories(id) ON DELETE CASCADE,
    is_active BOOLEAN DEFAULT TRUE,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    UNIQUE(tenant_id, name)
);

-- Budgets table
CREATE TABLE financial.budgets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    property_id UUID,
    name VARCHAR(255) NOT NULL,
    budget_type VARCHAR(50) NOT NULL CHECK (budget_type IN ('annual', 'quarterly', 'monthly', 'project')),
    fiscal_year INTEGER NOT NULL,
    period INTEGER,
    total_amount DECIMAL(15, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'XOF',
    status VARCHAR(50) DEFAULT 'draft' CHECK (status IN ('draft', 'approved', 'active', 'closed')),
    approved_by UUID,
    approved_at TIMESTAMP WITH TIME ZONE,
    notes TEXT,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    
    UNIQUE(tenant_id, property_id, budget_type, fiscal_year, period)
);

-- Budget line items
CREATE TABLE financial.budget_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    budget_id UUID NOT NULL REFERENCES financial.budgets(id) ON DELETE CASCADE,
    category_id UUID REFERENCES financial.expense_categories(id),
    description VARCHAR(500) NOT NULL,
    planned_amount DECIMAL(15, 2) NOT NULL,
    actual_amount DECIMAL(15, 2) DEFAULT 0,
    variance DECIMAL(15, 2) GENERATED ALWAYS AS (actual_amount - planned_amount) STORED,
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Bank accounts
CREATE TABLE financial.bank_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    account_name VARCHAR(255) NOT NULL,
    account_type VARCHAR(50) NOT NULL CHECK (account_type IN ('checking', 'savings', 'investment', 'credit', 'other')),
    bank_name VARCHAR(255) NOT NULL,
    account_number VARCHAR(255),
    iban VARCHAR(50),
    swift_code VARCHAR(20),
    routing_number VARCHAR(20),
    currency VARCHAR(3) DEFAULT 'XOF',
    current_balance DECIMAL(15, 2) DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    is_default BOOLEAN DEFAULT FALSE,
    notes TEXT,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    
    UNIQUE(tenant_id, account_number, bank_name)
);

-- Create indexes
CREATE INDEX idx_invoices_tenant_id ON financial.invoices(tenant_id);
CREATE INDEX idx_invoices_number ON financial.invoices(invoice_number);
CREATE INDEX idx_invoices_status ON financial.invoices(status);
CREATE INDEX idx_invoices_due_date ON financial.invoices(due_date);
CREATE INDEX idx_invoices_property ON financial.invoices(property_id) WHERE property_id IS NOT NULL;
CREATE INDEX idx_invoices_customer ON financial.invoices(customer_id) WHERE customer_id IS NOT NULL;
CREATE INDEX idx_invoices_issue_date ON financial.invoices(issue_date);

CREATE INDEX idx_invoice_items_invoice ON financial.invoice_items(invoice_id);

CREATE INDEX idx_payments_tenant_id ON financial.payments(tenant_id);
CREATE INDEX idx_payments_invoice ON financial.payments(invoice_id) WHERE invoice_id IS NOT NULL;
CREATE INDEX idx_payments_date ON financial.payments(payment_date);
CREATE INDEX idx_payments_status ON financial.payments(status);
CREATE INDEX idx_payments_type ON financial.payments(payment_type);

CREATE INDEX idx_transactions_tenant_id ON financial.transactions(tenant_id);
CREATE INDEX idx_transactions_date ON financial.transactions(transaction_date);
CREATE INDEX idx_transactions_type ON financial.transactions(transaction_type);
CREATE INDEX idx_transactions_property ON financial.transactions(property_id) WHERE property_id IS NOT NULL;
CREATE INDEX idx_transactions_status ON financial.transactions(status);

CREATE INDEX idx_expense_categories_tenant ON financial.expense_categories(tenant_id);
CREATE INDEX idx_expense_categories_code ON financial.expense_categories(code);
CREATE INDEX idx_expense_categories_parent ON financial.expense_categories(parent_id) WHERE parent_id IS NOT NULL;

CREATE INDEX idx_budgets_tenant ON financial.budgets(tenant_id);
CREATE INDEX idx_budgets_property ON financial.budgets(property_id) WHERE property_id IS NOT NULL;
CREATE INDEX idx_budgets_year ON financial.budgets(fiscal_year);
CREATE INDEX idx_budgets_status ON financial.budgets(status);

CREATE INDEX idx_budget_items_budget ON financial.budget_items(budget_id);
CREATE INDEX idx_budget_items_category ON financial.budget_items(category_id) WHERE category_id IS NOT NULL;

CREATE INDEX idx_bank_accounts_tenant ON financial.bank_accounts(tenant_id);
CREATE INDEX idx_bank_accounts_default ON financial.bank_accounts(tenant_id, is_default) WHERE is_default = TRUE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS financial.budget_items;
DROP TABLE IF EXISTS financial.budgets;
DROP TABLE IF EXISTS financial.bank_accounts;
DROP TABLE IF EXISTS financial.transactions;
DROP TABLE IF EXISTS financial.payments;
DROP TABLE IF EXISTS financial.invoice_items;
DROP TABLE IF EXISTS financial.invoices;
DROP TABLE IF EXISTS financial.expense_categories;
-- +goose StatementEnd