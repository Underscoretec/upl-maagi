-- +goose Up
-- renter_activation_repository.go writes updated_by on INSERT/UPSERT, and the
-- sibling rental tables (lease_transfers, vetting_workflows, lease_amendments) all
-- carry updated_by alongside created_by. rental.renter_activations was missing it
-- — the column the GORM AutoMigrate test harness used to invent from the struct tag
-- — so the repo would fail against the real schema. Add it for parity.
ALTER TABLE rental.renter_activations ADD COLUMN IF NOT EXISTS updated_by uuid;

-- +goose Down
ALTER TABLE rental.renter_activations DROP COLUMN IF EXISTS updated_by;
