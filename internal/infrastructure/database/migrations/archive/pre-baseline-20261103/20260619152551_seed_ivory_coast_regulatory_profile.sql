-- +goose Up
-- +goose StatementBegin
-- Migration: Seed ivory_coast regulatory profile (more specific than west_africa_default)
-- Purpose: PR-3 of the customizations framework MVP slice — seeds the L1
--          country pack for Côte d'Ivoire with the fee catalog and other
--          defaults that today are hardcoded in Go (DefaultFeeCatalog at
--          internal/modules/tenant/domain/lease_defaults.go:253).
--
--          The pack's countries array is exactly ['CI'] — strictly more
--          specific than west_africa_default (13 countries). The
--          CountryPackReader's "most specific wins" lookup (ORDER BY
--          cardinality(countries) ASC) returns this row for Ivorian
--          tenants while non-Ivorian OHADA tenants continue to fall
--          through to west_africa_default.
--
--          The config.workflows substructure mirrors west_africa_default
--          so Ivorian tenants don't lose any workflow stages by being
--          promoted to a more-specific pack. The defaults.fee_catalog
--          carries the three Ivorian baseline fees.
--
--          Idempotent via ON CONFLICT DO NOTHING.
-- Date: 2026-06-19
-- Proposal: docs/proposals/customizations/01-framework-proposal.md
--           §"Country packs — the new lever" / "Concrete packs to ship at L1"

INSERT INTO tenant.regulatory_profiles
    (id, name, region, countries, config, is_active)
VALUES
(
    'ivory_coast',
    'Côte d''Ivoire',
    'west_africa',
    ARRAY['CI'],
    '{
        "workflows": {
            "prospect_to_renter": {
                "enabled_stages": {
                    "prospect":         true,
                    "visiting":         true,
                    "applicant":        true,
                    "in_vetting":       true,
                    "approved":         true,
                    "lease_created":    true,
                    "payment_received": true,
                    "pre_delivery":     true,
                    "delivering":       true,
                    "keys_handed_over": true,
                    "renter":           true
                }
            },
            "maintenance_request": {
                "enabled_stages": {
                    "submitted":   true,
                    "reviewing":   true,
                    "assessing":   true,
                    "approved":    true,
                    "assigned":    true,
                    "in_progress": true,
                    "completed":   true,
                    "closed":      true
                }
            }
        },
        "defaults": {
            "fee_catalog": [
                {
                    "code": "agency_fee",
                    "translations": {
                        "fr": "Frais d''agence",
                        "en": "Agency fee"
                    },
                    "default_amount": "50000",
                    "currency": "XOF",
                    "default_kind": "fixed"
                },
                {
                    "code": "registration_fee",
                    "translations": {
                        "fr": "Frais d''enregistrement",
                        "en": "Registration fee"
                    },
                    "default_amount": "25000",
                    "currency": "XOF",
                    "default_kind": "fixed"
                },
                {
                    "code": "notary_fee",
                    "translations": {
                        "fr": "Frais de notaire",
                        "en": "Notary fee"
                    },
                    "default_amount": "30000",
                    "currency": "XOF",
                    "default_kind": "fixed"
                }
            ]
        }
    }'::jsonb,
    true
)
ON CONFLICT (id) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM tenant.regulatory_profiles WHERE id = 'ivory_coast';
-- +goose StatementEnd
