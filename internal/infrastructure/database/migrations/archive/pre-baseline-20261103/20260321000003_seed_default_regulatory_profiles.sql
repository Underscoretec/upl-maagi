-- +goose Up
-- +goose StatementBegin
-- Migration: Seed default regulatory profiles
-- Purpose: Insert the two built-in regulatory profiles that MAAGI ships with:
--
--   north_america_default  — covers Canada (CA) and the United States (US).
--                            The prospect pipeline omits physical delivery
--                            stages (pre_delivery, delivering, keys_handed_over)
--                            which are standard in some markets but not
--                            universally required in North America.
--                            All optional maintenance stages are enabled.
--
--   france_default         — covers France (FR).
--                            French regulatory practice requires the complete
--                            prospect-to-renter pipeline including all delivery
--                            stages.  No maintenance overrides are needed.
--
--          Uses ON CONFLICT DO NOTHING so re-running is safe.
-- Date: 2026-03-21

INSERT INTO tenant.regulatory_profiles
    (id, name, region, countries, config, is_active)
VALUES
(
    'north_america_default',
    'North America Default',
    'north_america',
    ARRAY['CA', 'US'],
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
                    "pre_delivery":     false,
                    "delivering":       false,
                    "keys_handed_over": false,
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
),
(
    'france_default',
    'France Default',
    'europe',
    ARRAY['FR'],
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
            }
        }
    }'::JSONB,
    true
)
ON CONFLICT (id) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Remove seeded regulatory profiles

DELETE FROM tenant.regulatory_profiles
WHERE id IN ('north_america_default', 'france_default');

-- +goose StatementEnd
