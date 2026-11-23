# Grace Period + Period-Based Matching — Rollout Runbook

**Branch:** `feat/payment-grace-and-period-matching`
**Worktree:** `/Users/seby/Projects/maagi-grace-period`
**Proposal:** [../../../../proposals/agency/leases/lease-payment-grace-period-and-period-matching.md](../../../../proposals/agency/leases/lease-payment-grace-period-and-period-matching.md)

This document covers the **deploy + cut-over** steps for the grace period + period-based payment matching feature. It assumes Phases 1-5 have landed and tests are green. Phase 7 (KCRA source-data re-import) is a separate downstream step coordinated with the agency.

---

## 1. Pre-deploy checklist (local)

```bash
# Build + unit + integration green
go test ./internal/modules/rental/... ./internal/modules/import/... ./internal/modules/tenant/...
cd frontend/maagi-ui && npm run test:unit && cd ../..

# Smoke against local DB + API
bash scripts/ops/smoke-lease-cadence.sh           # baseline cadence still green
bash scripts/ops/smoke-grace-period-and-matching.sh   # NEW: this feature
```

The matcher smoke validates: 6 migrations applied, schema columns present, indexes present, trigger fires, API accepts `grace_days`, API rejects unknown `overpayment_policy` with the right error code. Expected runtime: <10 s.

---

## 2. Deploy order

1. **Backend**: deploy API. Migrations run automatically at boot (`GooseStartupCoordinator`). On the prod VPS resource budget (4 vCPU / 8 GB total, ~1.5 GB allocated to API) the 6 new migrations are non-blocking — the backfill migration (`20260605162703`) is a single `UPDATE ... WHERE period_index IS NULL` and on KCRA volumes (~15k recurring rows) completes in <30 s without locking writes.
2. **Frontend**: deploy after API is healthy. Backwards-compat: when the API has not been rolled yet, the frontend reads `payment_profile.grace_days` as `undefined` and falls through to the platform default (0). The new payments table columns (`period`, `late_after`, `applications[]`) are likewise `undefined` against the old API and the table renders an em-dash placeholder.
3. **Smoke after deploy**: re-run `scripts/ops/smoke-grace-period-and-matching.sh` against the prod API base URL (set `API_BASE=https://...`).

---

## 3. Cut-over actions (operator)

These are agency-side configuration toggles, not deploy-time. Surface them to the agency at hand-off:

| Action | Where | When |
|---|---|---|
| Set agency-wide `grace_days` (default 0 if unset) | Settings → Lease Defaults → Grace period | Before first invoice cycle after deploy |
| Optional per-lease override of `grace_days` | Lease detail → Payment terms → Override → Grace period | Any time |
| Confirm Payments tab renders Period column | Lease detail → Payments tab | First spot-check after deploy |
| Verify expandable drawer on a paid row | Lease detail → Payments tab → click chevron | First spot-check after deploy |

---

## 4. KCRA source-data re-import (Phase 7 — downstream)

The 4 new optional columns are wired in `transform.py` (`type_paiement`, `ligne_items_json`, `nb_periodes`, `lot_recouvrement`) and accepted by the renter-payment importer. Until the source CSV is retrofitted, the importer falls back to the heuristic classifier and the legacy code path. The agency does NOT need to retrofit before deploying; they retrofit when ready.

When ready:

1. Agency updates the source export to emit the 4 columns. Reference values for `type_paiement` are listed in `scripts/legacy-migrate/mapping-template.json` under `value_maps.payment_kinds` (LOYER / CAUTION / AVANCE / etc).
2. Operator runs `transform.py --bundle` against the new export. Composition cross-check rejects mis-decomposed first-payment rows up-front.
3. Operator runs the renter-payment import. Matcher routes rows through the hook. Summary report exposes the 17 §9.7 counters (clean_match / bootstrapped / drift / already_imported / first_payment_clean / first_payment_partial / first_payment_excess / first_payment_likely_misclassified / lease_not_found / outside_lease_term / currency_mismatch / duplicate_period_conflict / source_marker_missing / …) for audit.

---

## 5. Rollback

The 6 migrations are additive (new columns, new indexes, new trigger). The Down direction is implemented for each. To roll back **the schema**:

```sql
-- Order matters: drop dependents (trigger, indexes) before the columns.
DROP TRIGGER  IF EXISTS trg_rent_payments_paid_amount ON rental.rent_payments;
DROP FUNCTION IF EXISTS rental.recompute_paid_amount_from_applications();
DROP INDEX    IF EXISTS rental.idx_rent_payments_applications_gin;
DROP INDEX    IF EXISTS rental.idx_rent_payments_lease_period_unique;
ALTER TABLE   rental.rent_payments DROP COLUMN IF EXISTS applications;
ALTER TABLE   rental.rent_payments DROP COLUMN IF EXISTS period_index;
ALTER TABLE   rental.leases DROP COLUMN IF EXISTS credit_balance;
DROP FUNCTION IF EXISTS rental.derive_period_index(date, date, text, text);
-- Then bump goose_db_version accordingly.
```

**Frontend rollback**: redeploying the previous bundle is sufficient — the old code ignores the new fields (they were absent before).

The matcher hook on the renter-payment importer is opt-in (only fires when the new columns are present in the CSV row), so rolling back without the schema is safe — old-format rows continue to flow through the legacy code path unchanged.

---

## 6. Known limitations

- **Schedule generation does NOT regenerate on grace_days change**. Operators editing the override per-lease will see the new grace days apply to NEW receipts going forward; the existing scheduled rows keep their original `due_date`. This matches the cadence-phase precedent for the other PaymentProfile fields.
- **Bootstrap-on-import** (matcher `ActionRecurringBootstrap`) is currently a soft-skip — the row surfaces in the summary as "bootstrap required" so the operator can manually invoke the schedule generator for that period. Wiring the real bootstrapper into the import processor is Phase 4b.5 follow-up; not blocking for first deploy.
- **Pre-cadence leases** (leases created BEFORE the Phase 1 cadence work) have no first-payment artefact. Importing a first-payment receipt against such a lease surfaces as ProcessingErrorNotFound with a "retroactive synthesis required" hint. The operator can either ignore (legacy rows already settled out-of-band) or trigger a one-off retroactive synthesis tool (TBD).
