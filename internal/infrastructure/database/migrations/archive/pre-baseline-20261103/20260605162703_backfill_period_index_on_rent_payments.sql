-- +goose Up
-- One-shot backfill of period_index for existing recurring rows. Calls the
-- IMMUTABLE function from migration 20260605162702 with each lease's anchor
-- and cadence config. Idempotent — only fills rows where period_index IS NULL.
--
-- RLS: runs as maagi_user (superuser, BYPASSRLS) during Goose startup. The
-- cross-tenant join is safe — Goose runs as the migration role; tenant-scoped
-- runtime queries continue to see only their own rows.

-- +goose StatementBegin
UPDATE rental.rent_payments rp
SET period_index = rental.period_index(
      rp.due_date,
      l.start_date,
      (l.settings -> 'payment_profile' ->> 'frequency')::text,
      (l.settings -> 'payment_profile' ->> 'basis')::text
    )
FROM rental.leases l
WHERE rp.lease_id = l.id
  AND rp.payment_kind = 'recurring'
  AND rp.period_index IS NULL
  AND l.settings IS NOT NULL
  AND l.settings ? 'payment_profile';
-- +goose StatementEnd

-- +goose Down
-- Intentional no-op. Down does not un-backfill; rolling back the column is
-- handled by the column-add migration's Down.
SELECT 1;
