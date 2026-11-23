-- Migration: backfill rental.leases.settings → config.entity_configs (config consolidation C2.3)
-- Purpose: Move each lease's L3 payment-profile override out of the per-aggregate rental.leases.settings
--   JSONB and into the centralized entity store as an entity_type='lease' row. Maps each payment_profile
--   field to its canonical registry key; includes ONLY fields that actually override under the resolver's
--   non-zero-wins merge (non-empty strings, non-zero due_day/deposit, and the *int pointer fields when
--   present), so the store-sourced effective profile equals the legacy lease.Settings-sourced one
--   field-for-field. Idempotent (ON CONFLICT DO NOTHING); the dual-read in leaseL3Override still falls
--   back to lease.Settings, so this is behaviour-neutral. The fallback + the settings column are dropped
--   only once the lease write path (C2.5) writes to the store.
--   See docs/proposals/architecture/l3-entity-config-generic-override-map.md (§8, C2.3).
-- Date: 2026-10-29
--
-- Reads rental.leases (tenant RLS) + writes config.entity_configs (tenant RLS) cross-tenant — runs under
-- the migration/superuser role that bypasses RLS, same as the files.tenant_storage_usage backfill.
-- migration_role-runnable; idempotent.

-- +goose Up
WITH computed AS (
    SELECT
        l.tenant_id,
        l.id AS entity_id,
        jsonb_strip_nulls(jsonb_build_object(
            'billing.payment_schedule.billing_basis',
                CASE WHEN NULLIF(pp->>'basis', '') IS NOT NULL THEN pp->'basis' END,
            'billing.payment_schedule.frequency',
                CASE WHEN NULLIF(pp->>'frequency', '') IS NOT NULL THEN pp->'frequency' END,
            'billing.payment_schedule.due_day',
                CASE WHEN COALESCE((pp->>'due_day')::int, 0) <> 0 THEN pp->'due_day' END,
            'billing.payment_schedule.day_overflow_policy',
                CASE WHEN NULLIF(pp->>'due_day_overflow', '') IS NOT NULL THEN pp->'due_day_overflow' END,
            'billing.payment_schedule.grace_period_days',
                CASE WHEN pp ? 'grace_days' AND pp->'grace_days' <> 'null'::jsonb THEN pp->'grace_days' END,
            'billing.payment_schedule.lead_time_days',
                CASE WHEN pp ? 'lead_time_days' AND pp->'lead_time_days' <> 'null'::jsonb THEN pp->'lead_time_days' END,
            'billing.first_payment.security_deposit_months',
                CASE WHEN COALESCE((fp->>'deposit_months')::int, 0) <> 0 THEN fp->'deposit_months' END,
            'billing.first_payment.advance_rent_months',
                CASE WHEN fp ? 'prepaid_rent_months' AND fp->'prepaid_rent_months' <> 'null'::jsonb THEN fp->'prepaid_rent_months' END,
            'billing.first_payment.additional_charge_codes',
                CASE WHEN jsonb_typeof(fp->'fee_codes') = 'array' AND jsonb_array_length(fp->'fee_codes') > 0 THEN fp->'fee_codes' END
        )) AS ov
    FROM rental.leases l
    CROSS JOIN LATERAL (
        SELECT l.settings->'payment_profile' AS pp,
               l.settings #> '{payment_profile,first_payment}' AS fp
    ) s
    WHERE l.settings IS NOT NULL
      AND l.settings ? 'payment_profile'
),
filtered AS (
    SELECT tenant_id, entity_id, ov FROM computed WHERE ov <> '{}'::jsonb
),
ins AS (
    INSERT INTO config.entity_configs (tenant_id, entity_type, entity_id, overrides, version)
    SELECT tenant_id, 'lease', entity_id, ov, 1 FROM filtered
    ON CONFLICT (tenant_id, entity_type, entity_id) DO NOTHING
    RETURNING tenant_id, entity_id, overrides
)
INSERT INTO config.entity_config_versions (tenant_id, entity_type, entity_id, version, overrides, change_kind)
SELECT tenant_id, 'lease', entity_id, 1, overrides, 'backfill' FROM ins;

-- +goose Down
DELETE FROM config.entity_config_versions WHERE entity_type = 'lease' AND change_kind = 'backfill' AND version = 1;
DELETE FROM config.entity_configs WHERE entity_type = 'lease' AND version = 1;
