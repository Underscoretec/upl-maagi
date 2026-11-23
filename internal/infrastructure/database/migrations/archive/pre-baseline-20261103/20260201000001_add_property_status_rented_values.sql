-- +goose Up
-- +goose StatementBegin
-- Add fully_rented and partially_rented to property.property_status enum.
-- The domain uses these for multi-unit properties; DB currently only had 'rented'.
-- Without these, ChangePropertyStatus and RecalculateStatusFromUnits fail with:
--   pq: invalid input value for enum property.property_status: "fully_rented"
ALTER TYPE property.property_status ADD VALUE IF NOT EXISTS 'fully_rented';
ALTER TYPE property.property_status ADD VALUE IF NOT EXISTS 'partially_rented';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- PostgreSQL does not support removing enum values. No-op.
-- +goose StatementEnd
