-- +goose Up
-- Migration: Add rental.prospects.engagement_type (Home Phase 6a)
-- Purpose: generalize the prospect funnel beyond rental — the engagement dimension
--   (rental|sales|tax) lets the same pipeline serve sales/tax engagements later.
--   Defaults to 'rental' (the historical implicit behaviour). See
--   rental/domain/prospect_engagement_type.go.
-- Date: 2026-09-29
--
-- Plain DDL (goose splits on ';'); constant default → fast add, no table rewrite.
-- Existing rows adopt 'rental' via the default.

ALTER TABLE rental.prospects
    ADD COLUMN IF NOT EXISTS engagement_type VARCHAR(20) NOT NULL DEFAULT 'rental';

ALTER TABLE rental.prospects
    ADD CONSTRAINT prospects_engagement_type_check
    CHECK ((engagement_type)::text = ANY ((ARRAY['rental','sales','tax']::character varying[])::text[]));

CREATE INDEX IF NOT EXISTS idx_prospects_engagement_type ON rental.prospects(engagement_type);

COMMENT ON COLUMN rental.prospects.engagement_type IS 'What the prospect is funneled toward: rental|sales|tax (default rental). Mirrors engagement.EngagementType.';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_prospects_engagement_type;
ALTER TABLE rental.prospects DROP CONSTRAINT IF EXISTS prospects_engagement_type_check;
ALTER TABLE rental.prospects DROP COLUMN IF EXISTS engagement_type;
