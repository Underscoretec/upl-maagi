-- baseline-public-hygiene.sql — fold the public-schema function cleanup into the baseline.
--
-- `public` should hold only the goose version table + extension-owned functions.
-- These 4 app-authored functions are the exception; this script resolves them. It is:
--   (a) applied to DB-REF when generating/verifying the baseline (so the baseline
--       captures the clean state), and
--   (b) run as a SUPERUSER one-time step on already-migrated envs during the baseline
--       cutover (the functions are owned by the bootstrap superuser there, so only a
--       superuser can move/drop them — same ownership class as revoke_* in the merge).
--
-- Relocations use ALTER FUNCTION … SET SCHEMA, so the attached triggers follow by OID
-- (no trigger recreate needed). Idempotent-ish via IF EXISTS.

-- Dead: the app sets the RLS GUCs via RunInTenantTx (SET LOCAL ROLE + set_config),
-- never these. Created in the RLS-enablement migration, never wired in.
DROP FUNCTION IF EXISTS public.set_tenant_context(uuid, text);
DROP FUNCTION IF EXISTS public.clear_tenant_context();

-- Relocate to the schema that owns the triggering table.
-- notify_outbox_event: only trigger is on messaging.event_outbox.
ALTER FUNCTION public.notify_outbox_event() SET SCHEMA messaging;
-- update_updated_at_column: the one public trigger is on financial.invoice_html_templates
-- (every other schema already has its own copy). Move the function to financial; the
-- trigger follows by OID. (No collision — financial has no copy of its own.)
ALTER FUNCTION public.update_updated_at_column() SET SCHEMA financial;
