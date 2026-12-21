-- +goose Up
-- Migration: Give the system service account its well-known id (domain.SystemUserID).
-- Purpose: the startup seeder created system@maagi.internal with a generated id, while background
--   processes stamp SystemUserID (00000000-…-00f1) as created_by, so every FK-constrained insert
--   failed 23503 (e.g. the owner-statement provisioner, for every tenant). The previous migration
--   (20261122141126) only inserts when no such account exists, so it left the seeded one alone.
--   The seeder now pins the id; this fixes databases it already seeded.
-- Date: 2026-11-22
--
-- Idempotent; a no-op where the account already has the id (e.g. production, seeded by the
-- original 2026-10-25 migration). Only re-ids an unreferenced row: a referenced one raises a
-- foreign-key error, which is caught and reported instead of failing the migration.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM identity.users WHERE id = '00000000-0000-0000-0000-0000000000f1') THEN
        RETURN;
    END IF;
    BEGIN
        UPDATE identity.users
        SET id = '00000000-0000-0000-0000-0000000000f1'
        WHERE tenant_id = '00000000-0000-0000-0000-000000000001'
          AND email = 'system@maagi.internal';
    EXCEPTION WHEN foreign_key_violation THEN
        RAISE NOTICE 'system@maagi.internal is referenced under its generated id; left unchanged';
    END;
END $$;
-- +goose StatementEnd

-- +goose Down
SELECT 1;
