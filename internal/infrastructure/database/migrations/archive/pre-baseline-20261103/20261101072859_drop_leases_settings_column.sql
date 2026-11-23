-- Migration: CFG.C3.5 — drop the L3 blob column rental.leases.settings
-- Purpose: A lease's per-lease (L3) config override is fully homed in config.entity_configs (the C2/C3
--   store), populated in delta form by the re-import and read via the always-on store hydration
--   (lease_pgx_override_hydration.go). The column is now a redundant copy — no reader/writer references it
--   after the C3.5 code repoint (reader SELECT/scan, writer INSERT/UPDATE, and the renter-list enrichment
--   label all read the store). No data loss: resolved lease config is reconstructed from the store delta
--   over the L0→L2 floor, byte-identical to before; a re-import repopulates the store if ever needed.
-- Date: 2026-11-01
--
-- migration_role-runnable (ALTER on rental.leases, which migration_role owns). The Down re-adds the column
-- for SCHEMA reversibility only — the dropped JSONB data is not restored (it lives in config.entity_configs).

-- +goose Up
ALTER TABLE rental.leases DROP COLUMN IF EXISTS settings;

-- +goose Down
ALTER TABLE rental.leases ADD COLUMN IF NOT EXISTS settings jsonb;
