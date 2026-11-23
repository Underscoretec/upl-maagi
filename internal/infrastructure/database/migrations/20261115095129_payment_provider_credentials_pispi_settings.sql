-- Migration: PI-SPI provider + generic provider settings / extra secrets on payment credentials
-- Purpose: PI-SPI (BCEAO instant payments) needs credentials beyond the three fixed secrets
--   (OAuth2 client id, token URL, participant code, mTLS certificate and key). Two generic
--   columns hold them for any provider:
--     settings                 non-secret values, validated per provider by the service
--     encrypted_extra_secrets  a JSON object of additional secrets, encrypted as one
--                              FieldEncryptor envelope (same scheme as encrypted_api_key)
--   The provider CHECK constraint (mirrored by domain.IsValidPaymentProvider) gains 'pispi'.
--   RLS (tenant_isolation, forced) and table grants are unchanged; new columns inherit the
--   table-level grants.
--   See docs/proposals/architecture/mobile-money/mobile-money-pispi-instant-payments.md §7.
-- Date: 2026-11-15
-- Additive, idempotent, migration_role-runnable (migration_role owns the table).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.payment_provider_credentials
    ADD COLUMN IF NOT EXISTS settings JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS encrypted_extra_secrets BYTEA;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payment_provider_credentials
    DROP CONSTRAINT IF EXISTS payment_provider_credentials_provider_check;
ALTER TABLE financial.payment_provider_credentials
    ADD CONSTRAINT payment_provider_credentials_provider_check
    CHECK (provider = ANY (ARRAY['orange_money'::text, 'wave'::text, 'mtn_momo'::text, 'mock_momo'::text, 'pispi'::text]));
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN financial.payment_provider_credentials.settings IS
    'Non-secret provider settings (e.g. PI-SPI client_id, token_url, participant_code), validated per provider';
COMMENT ON COLUMN financial.payment_provider_credentials.encrypted_extra_secrets IS
    'Additional provider secrets as one encrypted JSON object (e.g. PI-SPI mTLS certificate and key)';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM financial.payment_provider_credentials WHERE provider = 'pispi';
ALTER TABLE financial.payment_provider_credentials
    DROP CONSTRAINT IF EXISTS payment_provider_credentials_provider_check;
ALTER TABLE financial.payment_provider_credentials
    ADD CONSTRAINT payment_provider_credentials_provider_check
    CHECK (provider = ANY (ARRAY['orange_money'::text, 'wave'::text, 'mtn_momo'::text, 'mock_momo'::text]));
ALTER TABLE financial.payment_provider_credentials
    DROP COLUMN IF EXISTS encrypted_extra_secrets,
    DROP COLUMN IF EXISTS settings;
-- +goose StatementEnd
