-- +goose Up
-- +goose StatementBegin
-- Migration: Fix prospect column name mismatches and add missing columns
-- Purpose: Align database schema with domain model expectations
-- Date: 2025-10-31

-- Rename contact_references to references (quoted because references is a reserved keyword)
ALTER TABLE rental.prospects
RENAME COLUMN contact_references TO "references";

-- Add missing consent and lifecycle columns
ALTER TABLE rental.prospects
ADD COLUMN IF NOT EXISTS consent_given_at TIMESTAMP WITH TIME ZONE;

ALTER TABLE rental.prospects
ADD COLUMN IF NOT EXISTS vetting_started_at TIMESTAMP WITH TIME ZONE;

-- Add descriptive comments (quoted column name)
COMMENT ON COLUMN rental.prospects."references" IS 'Array of reference contacts (previous landlords, employers, etc.)';
COMMENT ON COLUMN rental.prospects.consent_given_at IS 'Timestamp when prospect gave consent for background/credit checks';
COMMENT ON COLUMN rental.prospects.vetting_started_at IS 'Timestamp when automated vetting process began';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Reverse the changes (quoted column name)
ALTER TABLE rental.prospects DROP COLUMN IF EXISTS vetting_started_at;
ALTER TABLE rental.prospects DROP COLUMN IF EXISTS consent_given_at;
ALTER TABLE rental.prospects RENAME COLUMN "references" TO contact_references;

-- +goose StatementEnd
