-- Migration: Fix money columns in work_orders to use JSONB
-- Purpose: Align with domain.Money type which serializes to JSON
-- Date: 2025-11-06
-- Related: Maintenance KPI tracking - work order auto-creation

-- +goose Up
-- +goose StatementBegin
-- Convert estimated_cost from numeric to jsonb (only if not already jsonb)
DO $$
BEGIN
  -- Check if estimated_cost is not already jsonb
  IF EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = 'maintenance'
      AND table_name = 'work_orders'
      AND column_name = 'estimated_cost'
      AND data_type != 'jsonb'
  ) THEN
    -- Perform conversion
    ALTER TABLE maintenance.work_orders
    ALTER COLUMN estimated_cost TYPE jsonb USING
      CASE
        WHEN estimated_cost IS NULL THEN NULL
        ELSE jsonb_build_object('amount', (estimated_cost::numeric * 100)::bigint, 'currency', 'XOF')
      END;
  END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Convert actual_cost from numeric to jsonb (only if not already jsonb)
DO $$
BEGIN
  -- Check if actual_cost is not already jsonb
  IF EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = 'maintenance'
      AND table_name = 'work_orders'
      AND column_name = 'actual_cost'
      AND data_type != 'jsonb'
  ) THEN
    -- Perform conversion
    ALTER TABLE maintenance.work_orders
    ALTER COLUMN actual_cost TYPE jsonb USING
      CASE
        WHEN actual_cost IS NULL THEN NULL
        ELSE jsonb_build_object('amount', (actual_cost::numeric * 100)::bigint, 'currency', 'XOF')
      END;
  END IF;
END $$;
-- +goose StatementEnd

-- Add comments (safe to run multiple times)
COMMENT ON COLUMN maintenance.work_orders.estimated_cost IS 'Estimated cost as Money type (JSON: {amount: cents, currency: code})';
COMMENT ON COLUMN maintenance.work_orders.actual_cost IS 'Actual cost as Money type (JSON: {amount: cents, currency: code})';

-- +goose Down
-- Revert actual_cost to numeric
ALTER TABLE maintenance.work_orders
ALTER COLUMN actual_cost TYPE numeric(15,2) USING
  CASE
    WHEN actual_cost IS NULL THEN NULL
    WHEN jsonb_typeof(actual_cost) = 'object' THEN ((actual_cost->>'amount')::bigint / 100.0)
    ELSE 0
  END;

-- Revert estimated_cost to numeric
ALTER TABLE maintenance.work_orders
ALTER COLUMN estimated_cost TYPE numeric(15,2) USING
  CASE
    WHEN estimated_cost IS NULL THEN NULL
    WHEN jsonb_typeof(estimated_cost) = 'object' THEN ((estimated_cost->>'amount')::bigint / 100.0)
    ELSE 0
  END;
