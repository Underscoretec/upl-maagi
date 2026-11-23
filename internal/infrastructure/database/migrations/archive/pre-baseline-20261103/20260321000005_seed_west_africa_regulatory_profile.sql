-- +goose Up
-- +goose StatementBegin
-- Migration: Seed West Africa regulatory profile
-- Purpose: Insert the default regulatory profile for the OHADA / West African market.
--
--   west_africa_default — covers Senegal (SN), Côte d'Ivoire (CI), Cameroon (CM),
--                          Mali (ML), Burkina Faso (BF), Guinea (GN), Togo (TG),
--                          Benin (BJ), Niger (NE), Chad (TD), Congo (CG),
--                          Gabon (GA), and Central African Republic (CF).
--
--                          The full prospect-to-renter pipeline is enabled,
--                          including all delivery stages which are standard
--                          practice in West African real estate markets.
--                          All maintenance stages are enabled.
--
--          Uses ON CONFLICT DO NOTHING so re-running is safe.
-- Date: 2026-03-21

INSERT INTO tenant.regulatory_profiles
    (id, name, region, countries, config, is_active)
VALUES
(
    'west_africa_default',
    'West Africa Default (OHADA)',
    'west_africa',
    ARRAY['SN', 'CI', 'CM', 'ML', 'BF', 'GN', 'TG', 'BJ', 'NE', 'TD', 'CG', 'GA', 'CF'],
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
                    "scheduled":   true,
                    "in_progress": true,
                    "completed":   true,
                    "closed":      true
                }
            }
        }
    }'::JSONB,
    true
)
ON CONFLICT (id) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Remove seeded West Africa regulatory profile

DELETE FROM tenant.regulatory_profiles
WHERE id = 'west_africa_default';

-- +goose StatementEnd
