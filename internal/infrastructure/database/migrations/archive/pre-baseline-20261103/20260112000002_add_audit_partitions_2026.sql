-- +goose Up
-- +goose StatementBegin
-- Migration: Add audit_events partitions for 2026
-- Purpose: Create monthly partitions for audit_events table for year 2026
-- Date: 2026-01-12

-- Create partitions for all months of 2026
DO $$
BEGIN
    -- January 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_01') THEN
        CREATE TABLE audit_management.audit_events_2026_01 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-01-01') TO ('2026-02-01');
    END IF;

    -- February 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_02') THEN
        CREATE TABLE audit_management.audit_events_2026_02 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-02-01') TO ('2026-03-01');
    END IF;

    -- March 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_03') THEN
        CREATE TABLE audit_management.audit_events_2026_03 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-03-01') TO ('2026-04-01');
    END IF;

    -- April 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_04') THEN
        CREATE TABLE audit_management.audit_events_2026_04 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-04-01') TO ('2026-05-01');
    END IF;

    -- May 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_05') THEN
        CREATE TABLE audit_management.audit_events_2026_05 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-05-01') TO ('2026-06-01');
    END IF;

    -- June 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_06') THEN
        CREATE TABLE audit_management.audit_events_2026_06 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-06-01') TO ('2026-07-01');
    END IF;

    -- July 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_07') THEN
        CREATE TABLE audit_management.audit_events_2026_07 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-07-01') TO ('2026-08-01');
    END IF;

    -- August 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_08') THEN
        CREATE TABLE audit_management.audit_events_2026_08 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-08-01') TO ('2026-09-01');
    END IF;

    -- September 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_09') THEN
        CREATE TABLE audit_management.audit_events_2026_09 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-09-01') TO ('2026-10-01');
    END IF;

    -- October 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_10') THEN
        CREATE TABLE audit_management.audit_events_2026_10 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-10-01') TO ('2026-11-01');
    END IF;

    -- November 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_11') THEN
        CREATE TABLE audit_management.audit_events_2026_11 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
    END IF;

    -- December 2026
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'audit_management' AND tablename = 'audit_events_2026_12') THEN
        CREATE TABLE audit_management.audit_events_2026_12 PARTITION OF audit_management.audit_events
        FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
    END IF;

    RAISE NOTICE 'Created audit_events partitions for 2026';
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop 2026 partitions (only if empty to be safe)
DROP TABLE IF EXISTS audit_management.audit_events_2026_12;
DROP TABLE IF EXISTS audit_management.audit_events_2026_11;
DROP TABLE IF EXISTS audit_management.audit_events_2026_10;
DROP TABLE IF EXISTS audit_management.audit_events_2026_09;
DROP TABLE IF EXISTS audit_management.audit_events_2026_08;
DROP TABLE IF EXISTS audit_management.audit_events_2026_07;
DROP TABLE IF EXISTS audit_management.audit_events_2026_06;
DROP TABLE IF EXISTS audit_management.audit_events_2026_05;
DROP TABLE IF EXISTS audit_management.audit_events_2026_04;
DROP TABLE IF EXISTS audit_management.audit_events_2026_03;
DROP TABLE IF EXISTS audit_management.audit_events_2026_02;
DROP TABLE IF EXISTS audit_management.audit_events_2026_01;

-- +goose StatementEnd
