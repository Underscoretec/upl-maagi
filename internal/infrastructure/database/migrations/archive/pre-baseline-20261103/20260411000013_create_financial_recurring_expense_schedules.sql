-- Migration: Create financial.recurring_expense_schedules
-- Purpose: Phase 5 — templates that auto-generate Expense rows on a fixed cadence
--          (monthly insurance, quarterly HOA, annual tax installments, SaaS, etc.)
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS financial.recurring_expense_schedules (
    id                        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id                 UUID NOT NULL,
    name                      VARCHAR(255) NOT NULL,
    description               TEXT NOT NULL,
    category                  VARCHAR(50) NOT NULL,
    bearer_type               VARCHAR(20) NOT NULL,
    bearer_id                 UUID,
    property_id               UUID,
    vendor_id                 UUID REFERENCES financial.vendors(id) ON DELETE SET NULL,
    amount                    JSONB NOT NULL,
    tax_amount                JSONB,
    frequency                 VARCHAR(20) NOT NULL,
    start_date                DATE NOT NULL,
    end_date                  DATE,
    next_generation_date      TIMESTAMPTZ NOT NULL,
    last_generated_at         TIMESTAMPTZ,
    last_generated_expense_id UUID,
    auto_approve              BOOLEAN NOT NULL DEFAULT false,
    status                    VARCHAR(20) NOT NULL DEFAULT 'active',
    failure_count             INTEGER NOT NULL DEFAULT 0,
    last_failure_at           TIMESTAMPTZ,
    last_failure_reason       TEXT,
    paused_at                 TIMESTAMPTZ,
    paused_reason             TEXT,
    generated_count           INTEGER NOT NULL DEFAULT 0,
    metadata                  JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by                UUID NOT NULL,
    updated_by                UUID NOT NULL,
    version                   INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_rec_exp_sched_frequency CHECK (frequency IN ('weekly','biweekly','monthly','quarterly','semiannual','annually')),
    CONSTRAINT chk_rec_exp_sched_status CHECK (status IN ('active','paused','completed','cancelled')),
    CONSTRAINT chk_rec_exp_sched_bearer_type CHECK (bearer_type IN ('owner','renter','agency','passthrough')),
    CONSTRAINT chk_rec_exp_sched_category CHECK (category IN (
        'maintenance','repair','insurance','utilities','hoa_fees','property_tax','land_tax',
        'cleaning','security','gardening','office_rent','software_subscription','marketing',
        'professional_legal','professional_accounting','bank_fees','office_supplies','travel',
        'damage','late_penalty','other'
    ))
);

CREATE INDEX IF NOT EXISTS idx_rec_exp_sched_tenant
    ON financial.recurring_expense_schedules(tenant_id);

CREATE INDEX IF NOT EXISTS idx_rec_exp_sched_tenant_status
    ON financial.recurring_expense_schedules(tenant_id, status);

-- Partial index covering only active schedules — used by the cross-tenant scheduler query.
CREATE INDEX IF NOT EXISTS idx_rec_exp_sched_next_due
    ON financial.recurring_expense_schedules(next_generation_date)
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS idx_rec_exp_sched_vendor
    ON financial.recurring_expense_schedules(tenant_id, vendor_id);

CREATE INDEX IF NOT EXISTS idx_rec_exp_sched_property
    ON financial.recurring_expense_schedules(tenant_id, property_id);

-- Row-Level Security: tenant isolation (same pattern as financial.expenses)
ALTER TABLE financial.recurring_expense_schedules ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.recurring_expense_schedules FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON financial.recurring_expense_schedules
    FOR ALL
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

COMMENT ON TABLE financial.recurring_expense_schedules IS
    'Phase 5 templates for auto-generated Expense rows. The FinancialScheduler cron job '
    'iterates active schedules with next_generation_date <= now() and creates matching '
    'expenses via RecurringExpenseScheduleService.GenerateDueExpenses.';

COMMENT ON COLUMN financial.recurring_expense_schedules.next_generation_date IS
    'UTC timestamp of the next scheduled generation. Indexed with WHERE status=''active'' for fast scheduler sweeps.';

COMMENT ON COLUMN financial.recurring_expense_schedules.failure_count IS
    'Consecutive failure counter. Resets to 0 on success. Auto-pauses at 5.';

COMMENT ON COLUMN financial.recurring_expense_schedules.auto_approve IS
    'When true, generated expenses are immediately submitted (draft→pending_approval). '
    'Full approval still requires a human approver.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS financial.recurring_expense_schedules;
-- +goose StatementEnd
