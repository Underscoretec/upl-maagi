-- +goose Up
-- Migration: Fix demo users password hashes
-- Purpose: Update finance and renter users with correct bcrypt hash for password123
-- Date: 2025-10-03

-- +goose StatementBegin
-- Update finance user password hash to match admin (password123)
UPDATE user_management.users
SET password_hash = '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.',
    updated_at = NOW()
WHERE email = 'finance@maagi-demo.com';
-- +goose StatementEnd

-- +goose StatementBegin
-- Update renter user password hash to match admin (password123)
UPDATE user_management.users
SET password_hash = '$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.',
    updated_at = NOW()
WHERE email = 'renter01@maagi-demo.com';
-- +goose StatementEnd

-- +goose StatementBegin
-- Add comment documenting the password
COMMENT ON COLUMN user_management.users.password_hash IS 'Bcrypt password hash. All demo users (admin, finance, renter01) use password: password123';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback not needed - password fix is non-destructive
-- +goose StatementEnd
