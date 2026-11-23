-- +goose Up
-- +goose StatementBegin
-- Migration: Add missing property types to the enum
-- Purpose: Add building, villa, studio, concession, venue, unknown to property_type enum
-- Date: 2025-12-30

-- Add missing values to property.property_type enum
-- PostgreSQL requires ALTER TYPE for adding enum values
ALTER TYPE property.property_type ADD VALUE IF NOT EXISTS 'building';
ALTER TYPE property.property_type ADD VALUE IF NOT EXISTS 'villa';
ALTER TYPE property.property_type ADD VALUE IF NOT EXISTS 'studio';
ALTER TYPE property.property_type ADD VALUE IF NOT EXISTS 'concession';
ALTER TYPE property.property_type ADD VALUE IF NOT EXISTS 'venue';
ALTER TYPE property.property_type ADD VALUE IF NOT EXISTS 'unknown';

-- Also add missing property status values
ALTER TYPE property.property_status ADD VALUE IF NOT EXISTS 'draft';
ALTER TYPE property.property_status ADD VALUE IF NOT EXISTS 'pending';
ALTER TYPE property.property_status ADD VALUE IF NOT EXISTS 'inactive';
-- +goose StatementEnd

-- +goose Down
-- Note: PostgreSQL does not support removing enum values directly
-- To rollback, you would need to recreate the enum type without these values
-- This is a one-way migration
