-- +goose Up
-- The rental.activation_status enum was created with only
-- {pending, activated, expired, revoked, failed}, but the RenterActivation domain
-- transitions through and persists 'delivered', 'attempted', 'completed' and
-- 'cancelled' (renter_activation.go MarkAsDelivered/RecordAttempt/MarkAsActivated/
-- Cancel). Against the real enum those writes fail with
-- "invalid input value for enum rental.activation_status". The GORM AutoMigrate
-- test harness masked this by backing the column with a plain varchar. Add the
-- four missing labels so the enforced schema matches the domain model the
-- application already relies on. ADD VALUE is additive and leaves the existing
-- 'activated'/'revoked' labels in place.
ALTER TYPE rental.activation_status ADD VALUE IF NOT EXISTS 'delivered';
ALTER TYPE rental.activation_status ADD VALUE IF NOT EXISTS 'attempted';
ALTER TYPE rental.activation_status ADD VALUE IF NOT EXISTS 'completed';
ALTER TYPE rental.activation_status ADD VALUE IF NOT EXISTS 'cancelled';

-- +goose Down
-- PostgreSQL does not support removing a value from an enum type, so this
-- migration is not reversible. The added labels are harmless if unused.
SELECT 1;
