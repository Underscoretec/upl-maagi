-- +goose Up
-- Migration: Fix renter email + backfill renter user_id links
-- Purpose:
--   1. Fix the demo renter profile email (tenant01 → renter01) and last_name
--   2. Backfill rental.renters.user_id for all orphaned records by matching
--      email + tenant_id against user_management.users.
-- Affected tables: rental.renters
-- Date: 2026-03-29

-- Part 1: Fix demo renter — email was not updated when user was renamed from tenant01 to renter01
-- +goose StatementBegin
DO $$
BEGIN
    UPDATE rental.renters
    SET email = 'renter01@maagi-demo.com',
        last_name = 'Renter',
        updated_at = NOW()
    WHERE id = '550e8400-e29b-41d4-a716-446655440300'
      AND email = 'tenant01@maagi-demo.com';

    IF FOUND THEN
        RAISE NOTICE 'Fixed demo renter email: tenant01@maagi-demo.com → renter01@maagi-demo.com';
    END IF;
END $$;
-- +goose StatementEnd

-- Part 2: Backfill orphaned rental.renters.user_id by matching email + tenant_id
-- +goose StatementBegin
DO $$
DECLARE
    linked_count INTEGER := 0;
BEGIN
    UPDATE rental.renters r
    SET user_id = u.id,
        updated_at = NOW()
    FROM user_management.users u
    WHERE r.user_id IS NULL
      AND LOWER(r.email) = LOWER(u.email)
      AND r.tenant_id = u.tenant_id
      AND u.status = 'active'
      AND NOT EXISTS (
          SELECT 1 FROM rental.renters r2
          WHERE r2.user_id = u.id
            AND r2.tenant_id = r.tenant_id
            AND r2.id != r.id
      );

    GET DIAGNOSTICS linked_count = ROW_COUNT;
    RAISE NOTICE 'Backfilled user_id for % orphaned renter records', linked_count;
END $$;
-- +goose StatementEnd

-- +goose Down
SELECT 1; -- no-op
