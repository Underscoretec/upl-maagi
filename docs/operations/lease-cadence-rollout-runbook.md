# Lease Payment Cadence + First-Payment Rollout Runbook

**Implements:** Lease payment cadence + first-payment artefact (`feat/lease-payment-cadence-and-first-payment`)
**Proposal:** [`docs/proposals/agency/leases/payment-cadence-and-first-payment-configuration.md`](../proposals/agency/leases/payment-cadence-and-first-payment-configuration.md)
**Plan:** [`docs/implementation/agency/leases/payment-cadence-and-first-payment/PLAN.md`](../implementation/agency/leases/payment-cadence-and-first-payment/PLAN.md)
**Tracker:** [`docs/implementation/agency/leases/payment-cadence-and-first-payment/PROGRESS.md`](../implementation/agency/leases/payment-cadence-and-first-payment/PROGRESS.md)
**Access required:** Platform admin for tenant settings; agency admin for lease defaults
**Migrations affected:** `rental.leases` (additive `settings JSONB` column), new `rental.lease_first_payments` table
**Branch under rollout:** `feat/lease-payment-cadence-and-first-payment` (merge target: `main`)

---

## Revision History

| Date | Change |
|------|--------|
| 2026-05-31 | Initial runbook for the Phase 1–3 rollout (backend + import processors + frontend) |

---

## Scope

This rollout ships the lease-payment-cadence + first-payment artefact feature end-to-end:

- **New behaviour:** every new lease gets a first-payment artefact (`pending_collection → collected | waived`). Lease activation is gated on this artefact reaching a terminal state.
- **Legacy leases (pre-feature) are unaffected:** the activation gate falls back to "collected" when no first-payment row exists, so existing leases remain activatable.
- **Owner statements** for months covered by `prepaid_rent_months` now show synthetic recovered-rent rows (labelled `Prépayé <Mois>`) instead of showing 0 collected. Per-cadence period attribution applies to non-monthly leases (monthly behaviour byte-identical to pre-rollout).
- **Tenant operators** get a new "Lease defaults" section under Accounting Settings to configure agency-wide cadence + first-payment defaults + a fee catalog.
- **Per-lease overrides** are settable from the lease detail page (Payments tab → Payment terms card) and from CSV imports (6 new optional columns).

This rollout is **safe to ship to all tenants at once**. There are no per-tenant feature flags. Tenants who don't configure `lease_defaults` fall through to the platform default (`advance` + `monthly` + `due_day=1` + `deposit_months=2` + `prepaid_rent_months=cadence default`).

---

## Pre-rollout checklist

Run through these before deploying.

### Build + tests

```bash
# Backend build + targeted test sweep
cd /path/to/repo
go build ./internal/modules/... ./cmd/api/...
go test -short ./internal/modules/{rental,tenant,owner,import}/...
```

Expected: only **two long-documented pre-existing failures** (`TestPaymentServiceTestSuite/TestRefundPayment_Success`, `TestWorkflowSettingsProvider_SaveWithoutRLS_Fails`). Both confirmed unrelated to cadence work via stash-tests on parent commits. If you see any NEW failures, **stop and investigate**.

```bash
# Integration tests (requires Docker / Podman + testcontainers)
go test -tags integration -run TestLeaseFirstPaymentRepositoryIntegrationTestSuite \
  ./internal/modules/rental/infrastructure/repositories/...
```

Expected: 4 sub-tests pass.

```bash
# Frontend typecheck + unit tests
cd frontend/maagi-ui
npx vue-tsc --noEmit                  # must exit 0
npx vitest run src/services/__tests__/leaseFirstPaymentApi.test.ts   # 6/6
npx vitest run                        # full FE test suite — only pre-existing failures
```

### Schema migrations to be applied

The Goose framework will apply these automatically on API startup. Verify they exist and are correctly timestamped:

```bash
ls -la internal/infrastructure/database/migrations/20260531170901_add_settings_to_leases.sql
ls -la internal/infrastructure/database/migrations/20260531170902_create_lease_first_payments.sql
```

Both are additive — no destructive operations on existing tables.

- `20260531170901_add_settings_to_leases.sql` — adds `settings JSONB` (nullable) column to `rental.leases`. Existing `tenant_isolation` policy continues to cover the new column unchanged.
- `20260531170902_create_lease_first_payments.sql` — creates `rental.lease_first_payments` with full RLS (`app.current_tenant()` + `FORCE` + `tenant_isolation` policy). 1:1 with `rental.leases` via `ON DELETE CASCADE`.

### RLS inventory check

```bash
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "
  SELECT n.nspname AS schema, c.relname AS table, p.polname AS policy
  FROM pg_policy p
  JOIN pg_class c ON c.oid = p.polrelid
  JOIN pg_namespace n ON n.oid = c.relnamespace
  WHERE c.relname IN ('leases','lease_first_payments')
  ORDER BY 1, 2;"
```

Expected post-migration:
```
rental | lease_first_payments | tenant_isolation
rental | leases               | tenant_isolation
```

See [`rls-table-inventory.md`](../implementation/security/dynamic-credentials/rls-table-inventory.md) **Rev 31**.

### Production database snapshot

Take a pre-deploy snapshot of:
- `rental.leases` (existing table; the new `settings` column will be NULL for all rows)
- `tenant.organizations` (existing table; the new `settings.lease_defaults` JSONB sub-object will be absent for all rows)

This is your rollback baseline. Standard PG backup procedures apply.

### Configuration / feature flags

**None.** This feature has no flag toggles. Code paths gate purely on the presence of `lease.Settings` (per-lease override) and `tenant.Settings.LeaseDefaults` (tenant policy); both fields are NULL/absent by default and the platform default kicks in.

---

## Deployment

Standard deploy order:

1. **Deploy backend binary.** Migrations run automatically on startup; check the API log for `Migration applied: 20260531170901_add_settings_to_leases.sql` and `20260531170902_create_lease_first_payments.sql` lines.
2. **Verify backend health:** `curl -sf https://api.maagi.cloud/api/v1/rental/health` returns 200.
3. **Deploy frontend bundle.** No special steps; the new Vue routes/components are picked up by the existing glob loaders.
4. **Smoke-validate** (see next section).

There are no shared assets, NATS subjects, or external integrations introduced. Existing JWT roles and middleware cover all new endpoints (agency admins can hit `/tenants/current/lease-defaults`; lease operators can hit `/rental/leases/{id}/first-payment`).

---

## Post-deploy smoke validation

Two end-to-end scripts are committed in the repo. They are **idempotent and re-runnable** — each terminates its own smoke lease at teardown.

### Smoke 1 — Activation gate (the production-critical path)

```bash
bash scripts/ops/smoke-lease-cadence.sh
```

Asserts (15 checks):
- DB schema (settings JSONB, lease_first_payments table, RLS policy)
- Lease create → first-payment row exists with correct total (`(deposit_months + prepaid_months) × monthly_rent`)
- Activate before collect → 409 `LEASE_FIRST_PAYMENT_NOT_COLLECTED`
- PATCH `{action: "collect"}` → status=collected, version=2
- Double-collect → 409 `LEASE_FIRST_PAYMENT_INVALID_TRANSITION`
- Unknown action → 400 `LEASE_FIRST_PAYMENT_INVALID_ACTION`
- Activate after collect → 200
- Recurring schedule = 12 monthly rows generated
- Cleanup → terminates the smoke lease

Exit 0 = all assertions passed. Non-zero = a `FAIL` line above shows the failing assertion.

### Smoke 2 — Tenant defaults + first-payment inheritance

```bash
bash scripts/ops/smoke-lease-defaults.sh
```

Asserts (12 checks):
- PATCH `/lease-defaults` full payload + partial-merge preservation
- 6 typed error-code validations (basis, frequency, due_day, overflow, deposit_months, unknown_fee_code)
- PUT `/lease-defaults/fee-catalog` happy / bad-entry / empty
- Lease creation inherits tenant defaults: first-payment total + `snapshot.prepaid_rent_months_resolved` reflect the tenant policy
- Per-lease `settings` JSONB round-trip

Snapshots and restores the original tenant `lease_defaults` so the run doesn't permanently mutate state. Use `--keep-defaults` to skip the restore for follow-up inspection.

### Smoke 3 — Backend matrix (cadence × basis)

Already covered by unit tests; re-run after deploy if you want belt-and-suspenders verification:

```bash
go test -v -count=1 -run 'TestPerCadence|TestEffectiveSchedule|TestFirstCoveredMonth' \
  ./internal/modules/owner/application/services/aggregator/... \
  ./internal/modules/rental/domain/...
```

Expected: all `TestPerCadence_*` (5 cases) + `TestEffectiveSchedule_*` (18 cases) + `TestFirstCoveredMonth_*` (11 cases) pass.

### Smoke 4 — Frontend manual walkthrough

In a browser, signed in as an agency admin (e.g. `admin@maagi-demo.com`):

1. **Configuration → Accounting Settings** → scroll past the attribution-mode card → confirm two new cards appear: **Payment cadence** and **Fee catalog**.
2. Edit and save the Payment cadence form → success toast → re-open the page → values persist.
3. Add a fee in the catalog (`agency_fee`, FR + EN labels, `50000 XOF fixed`) → Save catalog → success toast → row appears.
4. **Create a new lease** → go to its detail page → **Payments tab** → top card shows "Payment terms" with `default` chips on every field (inheriting tenant defaults).
5. Same Payments tab: scroll past the Payment terms card → the rent schedule table should be visible (existing functionality, unchanged).
6. **First Payment tab** (separate top-level tab) → shows the composition breakdown + `pending_collection` status chip → **Activation banner** is visible at top of page → click **Record collection** → fill the modal → status flips to `collected`, banner disappears.
7. Toggle FR / EN — verify both languages render with no missing-key warnings in the console.

### Smoke 5 — Import round-trip (manual)

Download the lease import template, add a row with the new cadence columns populated (see [CHANGELOG v1.18.1 §Migrations](../api/CHANGELOG.md) or the import processor's `GetTemplate()` field descriptions), upload, confirm:
- The lease is created with `lease.settings.payment_profile` set per the row.
- The corresponding `rental.lease_first_payments` row reflects the override.

If the row uses fee codes not in the tenant catalog, expect a row-level validation error or a snapshot-time `UNKNOWN_FEE_CODE` failure (depending on which catalog code is wrong).

---

## Rollback plan

The feature was designed to be additive with no destructive changes to existing data. The rollback steps are graduated by severity.

### Rollback A — Code-only revert (preferred when DB is healthy)

If the bug is in application code (handler, service, UI), revert the deploy and redeploy the previous binary. The new migrations stay applied; the additive `settings` column on `rental.leases` and the `rental.lease_first_payments` table remain in the schema but are simply unused by the rolled-back code. **No data loss, no schema rollback needed.**

```bash
# Standard rollback to previous tag
git checkout <previous-good-tag>
make build && deploy
```

Any `rental.lease_first_payments` rows created during the broken deploy are orphaned but harmless (the `ON DELETE CASCADE` from `rental.leases.id` keeps them garbage-collectable when leases are deleted).

### Rollback B — Schema rollback (only if migrations themselves are broken)

The Goose migrations include `+goose Down` blocks. If you absolutely need to undo the schema changes:

```bash
# Roll back the most recent two migrations
podman exec maagi-postgres-dev psql -U maagi_user -d maagi_db -c "
  SELECT version_id FROM goose_db_version ORDER BY id DESC LIMIT 5;"

# Then via the GooseMigrator programmatic interface (NOT raw psql):
# - DownTo(version_before_20260531170901)
# This drops rental.lease_first_payments and removes the settings column.
```

⚠️ **Schema rollback drops the first-payment table including all rows.** Operators will lose any collected-first-payment records. If any leases were created with non-NULL `settings`, those override values are also lost. **Strongly prefer Rollback A.**

### Rollback C — Disable the activation gate without code revert

If the activation gate is the specific source of breakage (e.g. an edge case where legacy leases unexpectedly need to bypass it), the gate already has a built-in escape hatch: missing `rental.lease_first_payments` rows resolve to `collected` per the adapter's documented contract. To force the gate open globally:

```sql
-- TEMPORARY: opt every lease into the "no row = collected" path by
-- deleting all first-payment rows. This DOES NOT release any cash —
-- it only disables the activation gate. Use only if the gate is
-- blocking critical operator workflows during an incident.
DELETE FROM rental.lease_first_payments;
```

⚠️ Reverts the gate to its "legacy lease" behaviour for ALL leases. Use only as a last resort during an incident. Re-enable by redeploying with a code path that re-emits first-payment rows for affected leases (would require manual or scripted backfill — out of scope for this runbook).

---

## Operator enablement after rollout

What agency operators need to do once the feature is live:

1. **(Optional, per-tenant)** Configure tenant defaults via Configuration → Accounting Settings → Lease defaults section. If skipped, all new leases use the platform default (`advance`, `monthly`, `due_day=1`, `deposit_months=2`, `prepaid_rent_months=1`).
2. **(Optional)** Seed the tenant fee catalog so leases can reference fees by code in imports and UI. Recommended starter entries: `agency_fee`, `registration_fee`, `notary_fee` (the platform default catalog if you don't want to customise).
3. **For every new lease created after the rollout:** the operator MUST collect or waive the first payment before they can activate the lease. The lease detail view shows an amber banner and the gate error message guides them to the right action.
4. **Existing leases (pre-rollout):** continue to behave exactly as before. No first-payment row exists for them, the activation gate's "no row = collected" fallback keeps activations working.

---

## Known issues / pre-existing failures to be aware of

These were present before this feature and are NOT regressions:

| Test | Module | Status |
|---|---|---|
| `TestPaymentServiceTestSuite/TestRefundPayment_Success` | `rental/application/services` | Pre-existing — verified via stash-test on parent commits. Unrelated to cadence work. |
| `TestWorkflowSettingsProvider_SaveWithoutRLS_Fails` | `tenant/infrastructure` | Pre-existing — appears intermittently with full integration suite. Unrelated. |
| `make swagger` regeneration | toolchain | Blocked by a pre-existing annotation bug in `internal/modules/financial/presentation/handlers/recurring_schedule_handler.go` (`cannot find type definition: ErrorResponse`). The cadence-work swag annotations on the 4 new handlers parse correctly and will land in `docs/swagger/` once the unrelated financial-handler annotation is fixed. |
| `docs/api/openapi.yaml` | docs | Hand-maintained per-path YAML files NOT updated for the 4 new endpoints. Tracked as a separate follow-up. The annotations live on the handler code; the bundled file just isn't regenerated. |
| `LeaseFirstPaymentPanel` placement | frontend | Currently lives in its own "First Payment" tab on the lease detail view. **Operator feedback says it should move to the top of the existing Payments tab** so the full payment story is one tab. Deferred follow-up. See [`feedback_first_payment_in_payments_tab.md`](#) memory note. |

---

## Monitoring after rollout

Watch for the following in the first 24h:

- **`lease_first_payment_status` field** on `POST /api/v1/rental/leases` responses. Any value other than `"ok"` means the first-payment row failed to create. Alert / investigate.
- **API logs** for `ERROR: failed to create first-payment row for lease` — these are visible-failure cases where the lease was created but its first-payment row could not be. Each indicates a lease that will silently bypass the gate.
- **`rental.lease_first_payments` row count** should track lease-create rate after rollout. If new leases are created without first-payment rows landing, something in the snapshot generation is broken.
- **Activation 409s with code `LEASE_FIRST_PAYMENT_NOT_COLLECTED`** are EXPECTED and indicate the gate is working as designed. These are not errors — they're operator-facing prompts to use the new workflow.

---

## References

- Proposal: [`docs/proposals/agency/leases/payment-cadence-and-first-payment-configuration.md`](../proposals/agency/leases/payment-cadence-and-first-payment-configuration.md)
- API changelog: [`docs/api/CHANGELOG.md`](../api/CHANGELOG.md) §1.18.0 + §1.18.1
- RLS inventory: [`docs/implementation/security/dynamic-credentials/rls-table-inventory.md`](../implementation/security/dynamic-credentials/rls-table-inventory.md) Rev 31
- Smoke scripts: `scripts/ops/smoke-lease-cadence.sh` + `scripts/ops/smoke-lease-defaults.sh`
- Project memory: `feedback_first_payment_in_payments_tab.md`, `feedback_migration_timestamps_actual_date.md`, `feedback_api_no_action_verbs.md`, `feedback_backend_error_codes_not_i18n.md`
