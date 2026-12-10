-- Migration: files are stored in S3 (Garage), not MinIO
-- Purpose: every file was recorded with storage_provider 'minio' (hardcoded
--   in FileService), though files live in S3-compatible storage (Garage) or,
--   without S3 credentials, on local disk. Each row is relabelled from where
--   its file actually is (an s3:// path is S3, any other path local), and the
--   column defaults to 's3'. The enum keeps its 'minio' value: dropping an enum
--   value means rebuilding the type, for no gain.
-- Date: 2026-12-05
-- Idempotent, migration_role-runnable (migration_role bypasses RLS, so the
-- relabel covers every agency).

-- +goose Up
-- +goose StatementBegin
UPDATE storage.files
SET storage_provider = CASE WHEN storage_path LIKE 's3://%' THEN 's3'::storage.storage_provider
                            ELSE 'local'::storage.storage_provider END
WHERE storage_provider = 'minio';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE storage.files ALTER COLUMN storage_provider SET DEFAULT 's3'::storage.storage_provider;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE storage.files ALTER COLUMN storage_provider SET DEFAULT 'minio'::storage.storage_provider;
-- +goose StatementEnd
