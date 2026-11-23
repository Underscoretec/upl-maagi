# IF-6 — Enabling invoice-first generation + verifying via the harness

**Status:** Flag plumbing shipped (env-overridable, default OFF). Dev verification runbook below.
**Refs:** `docs/BACKLOG.md` §A IF-6; `05-invoice-first-target-model.md` §9.

## What shipped
`invoice_generation_enabled` (`FeatureFlags.InvoiceGenerationEnabled`) is now overridable per-env:
- **Config:** `configs/features/feature_flags.json` → `"financial.invoice_generation_enabled": false` (default OFF).
- **Env:** `INVOICE_GENERATION_ENABLED=true|false` (parsed in `feature_flags.go LoadFromEnv`).

It is a **cutover flag** — deliberately default OFF (not a normal always-on feature). Turning it on makes **new** leases invoice-mode (`billing_mode='invoice'`); **existing** leases stay `schedule`, and IF-9 exclusivity guarantees exactly one ledger feeder per lease — so it's safe to flip alongside legacy data.

## Verify in dev (safe — dev tenant only)
1. **Turn it on + restart** the API with `INVOICE_GENERATION_ENABLED=true` (env). The flag is read from the global singleton at startup, so a restart is required.
   - Confirm at startup: `IsInvoiceGenerationEnabled()` true (the `InvoiceLedgerPostingHandler` subscribes to `invoice.created` regardless; the gate is per-account `billing_mode`).
2. **Create + activate a fresh lease** (new, so it gets `billing_mode='invoice'`). Activation emits `rental.lease.activated` → `FirstInvoiceGenerator` issues the first invoice → `invoice.created` → the renter-AR charge posts; a recorded payment allocates → owner/agency legs post (IF-4).
3. **Verify parity via the harness:**
   ```
   GET /api/v1/financial/reconciliation/invoice-ledger?lease_id=<new-lease-id>
   ```
   Expect the lease's row: `status: match`, `delta: 0` (ledger balance == invoice outstanding). This is the same delta-0 the go-forward parity integration test proves (`go_forward_parity_test.go`).
4. **Confirm no double-count:** the new lease's `renter_accounts.balance` reflects the invoice legs only (the schedule 4-leg no-ops for invoice-mode leases per IF-9).

## Staging / prod (NOT yet)
Do **not** enable in staging/prod until IF-11 (legacy backfill) + IF-10 (cutover) are done — existing leases aren't invoice-native yet (KCRA reconciliation: 368/636 `no_invoice`). When ready, plumb via the GHA variable / `env.template` pattern (never hand-edit `.env`), still default OFF, enabled per-env deliberately.

## Rollback
Set `INVOICE_GENERATION_ENABLED=false` (or remove it) + restart. New leases revert to `schedule`; already-created invoice-mode leases keep their mode (they're already invoice-fed and reconcile delta-0). No data migration needed to turn it off.
