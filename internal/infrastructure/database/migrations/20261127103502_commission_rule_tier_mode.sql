-- +goose Up
-- How a tiered commission turns the rent into a commission: flat_by_band (the
-- rent's band rate on the whole rent, the existing behaviour) or progressive
-- (each slice of the rent at its own band's rate).
ALTER TABLE financial.commission_rules
    ADD COLUMN IF NOT EXISTS tier_mode text NOT NULL DEFAULT 'flat_by_band';

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'commission_rules_tier_mode_check') THEN
        ALTER TABLE financial.commission_rules
            ADD CONSTRAINT commission_rules_tier_mode_check CHECK (tier_mode IN ('flat_by_band', 'progressive'));
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
ALTER TABLE financial.commission_rules DROP CONSTRAINT IF EXISTS commission_rules_tier_mode_check;
ALTER TABLE financial.commission_rules DROP COLUMN IF EXISTS tier_mode;
