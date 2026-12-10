-- +goose Up
-- A tiered engagement commission: the bands (major units, the last one
-- open-ended) and how they apply. The engagement keeps them for display; the
-- engagement-scope commission rule is what payments charge.
ALTER TABLE engagement.engagements
    ADD COLUMN IF NOT EXISTS commission_tiers jsonb,
    ADD COLUMN IF NOT EXISTS commission_tier_mode text;

-- +goose Down
ALTER TABLE engagement.engagements
    DROP COLUMN IF EXISTS commission_tier_mode,
    DROP COLUMN IF EXISTS commission_tiers;
