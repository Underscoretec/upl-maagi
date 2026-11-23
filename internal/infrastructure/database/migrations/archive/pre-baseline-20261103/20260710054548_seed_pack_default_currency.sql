-- +goose Up
-- +goose StatementBegin
-- Migration: Seed a top-level `currency` on active regulatory packs so
--            the CurrencyResolver's L1 layer fires (rather than always
--            falling through to the platform default XOF).
-- Purpose:   Introduces the pack.config.defaults.currency field
--            documented in docs/proposals/customizations/01-framework-proposal.md.
--            Currency was mentioned as a planned pack default in the M1
--            code comments (see postgres_country_pack_reader.go
--            packDefaults) — this migration + the CurrencyResolver
--            (application/resolvers/currency_resolver.go) close that loop.
--
--            Values seeded here reflect the currency each pack's target
--            country uses today; packs added later (or updated) SHOULD
--            declare currency in the same slot.
--
--            Seed values (best-effort primary currency per pack):
--              cote_d_ivoire         → XOF (CFA franc BCEAO)
--              west_africa_default   → XOF (OHADA member states)
--              france                → EUR
--              north_america_default → USD
--
--            Idempotent — uses jsonb_set with create_missing=true; safe
--            to re-run.
-- Date:      2026-07-10
-- Proposal:  docs/proposals/customizations/01-framework-proposal.md

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    COALESCE(config, '{}'::jsonb),
    '{defaults,currency}',
    to_jsonb('XOF'::text),
    true
)
WHERE id IN ('cote_d_ivoire', 'west_africa_default');

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    COALESCE(config, '{}'::jsonb),
    '{defaults,currency}',
    to_jsonb('EUR'::text),
    true
)
WHERE id = 'france';

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    COALESCE(config, '{}'::jsonb),
    '{defaults,currency}',
    to_jsonb('USD'::text),
    true
)
WHERE id = 'north_america_default';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove the currency key from every pack's defaults. Symmetric with Up.
UPDATE tenant.regulatory_profiles
SET config = config #- '{defaults,currency}'
WHERE config -> 'defaults' ? 'currency';
-- +goose StatementEnd
