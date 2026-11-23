-- +goose Up
-- +goose StatementBegin
-- Migration: Change interested_properties from ARRAY to JSONB
-- Purpose: Fix type mismatch - PropertyIDList.Value() returns JSON string, not array literal
-- Date: 2025-10-31

-- Change column type from array to JSONB
ALTER TABLE rental.prospects
ALTER COLUMN interested_properties TYPE jsonb USING
  CASE
    WHEN interested_properties IS NULL OR interested_properties = '{}' THEN '[]'::jsonb
    ELSE to_jsonb(interested_properties)
  END;

-- Update default value to JSONB empty array
ALTER TABLE rental.prospects
ALTER COLUMN interested_properties SET DEFAULT '[]'::jsonb;

-- Add comment
COMMENT ON COLUMN rental.prospects.interested_properties IS 'JSONB array of property UUIDs the prospect is interested in';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Revert back to UUID array
ALTER TABLE rental.prospects
ALTER COLUMN interested_properties TYPE uuid[] USING
  CASE
    WHEN interested_properties::text = '[]' THEN '{}'::uuid[]
    ELSE (SELECT array_agg(elem::uuid) FROM jsonb_array_elements_text(interested_properties) elem)
  END;

-- Restore array default
ALTER TABLE rental.prospects
ALTER COLUMN interested_properties SET DEFAULT '{}'::uuid[];

-- +goose StatementEnd
