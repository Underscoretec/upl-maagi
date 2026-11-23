# Rental Module GORM → sqlc Migration Strategy

**Status:** Proposal for review
**Owner:** Platform / Architecture
**Builds on:** [`gorm-to-sqlc-migration.md`](./gorm-to-sqlc-migration.md), [`gorm-exit-master-plan.md`](./gorm-exit-master-plan.md), [`auth-user-sqlc-reconciliation-strategy.md`](./auth-user-sqlc-reconciliation-strategy.md) (the auth exit, PRs #928–933)

## Revision History

| Date | Change |
|------|--------|
| 2026-09-20 | Initial strategy, after the auth module reached 0 GORM files and the login-time SuperDB read was retired (#933). Rental is the next module (largest footprint) and the critical path to retiring the GORM `SuperDB` handle. |
| 2026-09-20 | **Migration executed — rental repos/domain/handlers all off GORM (baseline 24 → 1).** The single remaining file, `integration_config.go`, is a test-only DI file gated on two *cross-module* GORM constructors, not on any rental code. See §10 for the completion status and the exact path to rental baseline 0. |

---

## 1. Purpose & why rental is next

Rental is the **largest remaining GORM footprint (27 infra files)** and, more importantly, the **critical path to retiring `SuperDB`**. The outbox store keeps a GORM handle (`SuperDB`) alive because its GORM `SaveEvent(ctx, tx *gorm.DB, event)` path is **load-bearing for rental** — rental is now the last significant consumer of that path (financial/owner already use the pgx `SaveEventCtx`). Once rental's writers move to `RunInTenantTx` + `SaveEventCtx`, the outbox can drop its GORM handle, and `SuperDB` can be retired.

Chain: **rental exit → outbox → pgx → audit → pgx → delete `SuperDB` field.**

The migration follows the ADOPTED per-module policy: a `rentaldb` sqlc block, `rentalsqlc.NewQuerier(tx)` as the sole entrypoint guarded by an `rls_bypass_lint_test`, jsonb→`json.RawMessage`, hand row↔domain mappers, `RunInTenantTx`/`InTenantTx` for tenant work, SECURITY DEFINER under `RunInSystemTx` for pre-tenant reads, and **whole-flow conversion** for anything transactional.

---

## 2. Where things stand

**Migration is already partially underway (dormant).** Additive pgx primitives exist for the two biggest aggregates:
- `lease_pgx_reader.go` / `lease_pgx_writer.go`, `renter_pgx_reader.go` / `renter_pgx_writer.go` (all on `database.InTenantTx(ctx, r.pilotPool, …)`).
- `lease_repository.go` and `renter_repository.go` already branch to the pgx read path `if r.pilotPool != nil`.

**But the pgx paths are dormant** except where `infrastructure/config/integration_config.go` is the DI source — it holds both `DB *gorm.DB` and `PilotPool` and wires the pool into lease/renter repos. **Every other construction path passes `nil`** — notably `repository_factory.go` and `rental_repository.go`. So flipping rental requires routing all construction through a pool-aware path first (see Phase 0).

Rental table shapes are already exercised by sqlc elsewhere (the financial pilot reads `rental.leases`/`rental.renters`), so codegen input is stable.

---

## 3. The 27 files, categorized

| Category | Files | Conversion |
|----------|-------|------------|
| **(a) Leaf/CRUD repos** (no tx, no outbox) | `lease_repository`, `rent_payment_repository` (31 methods, largest), `renter_repository`, `statistics_repository`, `lease_amendment_repository`, `lease_transfer_repository`, `lease_party_event_repository`, `rent_payment_event_repository` | Mechanical sqlc. lease/renter half-done. |
| **(b) Transactional tx-writers** (GORM tx + outbox) | `payment_tx_writer`, `lease_activation_tx_writer` | Whole-flow → `RunInTenantTx` + `SaveEventCtx`. |
| **(c) Event publishers** (outbox-coupled) | `events/event_publisher` (~11 publish methods, all take `tx *gorm.DB`), `events/owner_event_publisher` (cross-module rental→owner) | Convert alongside their callers; drop the `tx *gorm.DB` params. |
| **(d) HTTP handlers** (GORM / RunInBackgroundRLSContext) | `renter_handler` (public invitation accept/validate), `renter_portal_handler`, `lease_handler` (CSV export raw join) | Last — depend on converted repos. |
| **(e) Domain structs — ACTIVE hooks, not inert tags** | `domain/lease.go` (`AfterFind`), `domain/renter.go` (`BeforeSave` + `AfterFind`) | **Port the hook logic into the sqlc row mappers** — these are behavioral, not a tag sweep. |
| **(f) Factory / config / adapter** | `repository_factory` (nil-pool), `rental_repository` (aggregate `WithTransaction` + stringly-typed ctx UoW), `config/integration_config` (real DI), `adapters/renter_invitation_event_adapter` (own `db.Begin()` outbox writer) | Phase 0 wiring + fold the adapter into Phase 3. |

Cross-schema special cases (not `rental.*`):
- `lease_numbering_repo` → `tenant.lease_numbering_schemes` / `tenant.lease_sequence_counters`.
- `lease_numbering_confirmation_store` → `tenant.organizations`; **explicitly needs the root non-RLS handle** (system-tx / superuser path), documented in-file.

---

## 4. The outbox coupling — the critical path (retires SuperDB)

Nine call sites write events on the **GORM** outbox path `outboxStore.SaveEvent(ctx, tx *gorm.DB, event)`. **The outbox is only freed once ALL of them move to `RunInTenantTx` + `outbox.SaveEventCtx`:**

| Site | Tx boundary |
|------|-------------|
| `payment_tx_writer.go` | `database.RunInTransaction` |
| `lease_activation_tx_writer.go` | `database.RunInTransaction` |
| `prospect_repository.go` (in `Save`) | self-opened `Transaction(...)` |
| `vetting_workflow_repository.go` (in `Save`) | self-opened `Transaction(...)` |
| `renter_activation_repository.go` (in `Save`) | self-opened `Transaction(...)` |
| `events/event_publisher.go` | caller-supplied `tx` |
| `events/owner_event_publisher.go` (×3) | caller-supplied `tx` |
| `adapters/renter_invitation_event_adapter.go` (×3) | self-opened `db.Begin()` |
| `application/services/lease_service.go` (`payment.scheduled`) | **non-transactional** `SaveEvent(ctx, nil, …)` |

The three self-opening `Save` repos and the adapter embed the tx boundary inside their own method — these are whole-flow conversions, not leaf swaps.

---

## 5. RLS & pre-tenant reads

**Every rental table is `FORCE ROW LEVEL SECURITY`** (`rental.leases`, `renters`, `rent_payments`, `prospects`, `vetting_workflows`, `renter_activations`, `lease_amendments`, `lease_transfers`, `lease_parties`, `*_events`, activation attempts/notifications, …). Tenant reads/writes run under `RunInTenantTx` (SET LOCAL ROLE + tenant GUC).

Pre-tenant / cross-tenant reads → SECURITY DEFINER under `RunInSystemTx`:
- `renter_repository.LookupInvitationTenant` → `rental.lookup_invitation_tenant(token)` (`SECURITY DEFINER STABLE`, returns `tenant_id, renter_id`), consumed by `renter_handler` before `RunInBackgroundRLSContext` — the canonical pre-tenant read, maps to `RunInSystemTx` + a sqlc call of the DEFINER function.
- `renter_portal_repository` (12 methods, all raw SQL across rental/financial/maintenance/messaging/documents) is RLS-scoped by `renterID, tenantID` — a large but mechanical read conversion; do after the leaves so read patterns are settled.

Rental does **not** use the auth/user superuser repos; the DEFINER function is its only RLS bypass.

---

## 6. Cross-module contracts (keep stable)

- **owner**: `owner_event_publisher` emits `RentCollectedEvent`/`PropertyOccupancyChangedEvent`/`LeaseExpiredEvent` (rental→owner via outbox). Event contracts must stay stable.
- **financial**: already reads `rental.leases`/`rental.renters` via sqlc (pilot). Table shapes must stay stable.
- **property / tenant**: unit-occupancy on lease activation; lease numbering.

Convert readers/writers **behind unchanged `rentalDomain` interfaces** (as lease/renter already demonstrate) so owner/financial/property consumers are unaffected.

---

## 7. Phased plan

Each phase is its own PR, gated by `make pre-push` (both lanes) + the CI-gated `./internal/modules/rental/infrastructure/repositories` suite (and `sqlc_pilot` for the RLS-fenced tx flows).

### Phase 0 — Foundation & wiring (no behavior change)
- Add the `rentaldb` sqlc block + `rentalsqlc.NewQuerier` + `rls_bypass_lint_test`.
- Route **all** repo construction through a pool-aware path: fix `repository_factory` / `rental_repository` to pass the real `PilotPool`, or retire the factory in favor of `IntegrationConfig`. Replace the aggregate `WithTransaction`'s stringly-typed `context.WithValue` UoW with the `RunInTenantTx` pattern.
- This activates the already-built lease/renter pgx paths and standardizes the UoW; nothing flips behavior yet.

### Phase 1 — Mechanical leaf repos (low risk, parallelizable)
`lease_amendment`, `lease_transfer`, `lease_party_event`, `rent_payment_event`, `statistics`, then `rent_payment_repository` (31 methods), and finish `lease_repository`/`renter_repository`. **Port the `domain/lease.go` + `domain/renter.go` `AfterFind`/`BeforeSave` hook logic into the sqlc mappers here** (behavioral, not tag-sweep).

### Phase 2 — Pre-tenant / cross-schema special cases
`LookupInvitationTenant` → `RunInSystemTx` + DEFINER sqlc call; `lease_numbering_repo` + `lease_numbering_confirmation_store` (tenant schema, root non-RLS handle) → system-tx sqlc; `renter_portal_repository` (large raw-SQL read conversion).

### Phase 3 — Outbox-coupled transactional flows (highest value — retires the SuperDB blocker)
Whole-flow conversions, each moving `SaveEvent(tx *gorm.DB)` → `RunInTenantTx` + `SaveEventCtx`:
1. **Payment flow**: `payment_service` → `payment_tx_writer` → `rent_payment_repo` + `event_publisher`.
2. **Lease activation flow**: `lease_service` (incl. the nil-tx `payment.scheduled`) → `lease_activation_tx_writer` → `lease_repo` + `event_publisher` + `owner_event_publisher`.
3. **Self-tx `Save` repos**: `prospect_repository`, `vetting_workflow_repository`, `renter_activation_repository`.
4. `renter_invitation_event_adapter` + the two event publishers (their `tx *gorm.DB` signatures change).
**Once all nine SaveEvent sites (§4) are off GORM, the outbox is free** → follow-up converts the outbox store + audit and deletes `SuperDB`.

### Phase 4 — Handlers
`renter_handler` (`RunInBackgroundRLSContext` → the pgx `BackgroundRLSRunner` + DEFINER lookup), `renter_portal_handler`, `lease_handler` (CSV export). Last, because they call the converted repos.

### Phase 5 — Tag sweep
Once rental is import-free of `gorm.io/gorm` and no `AutoMigrate` reads the structs, strip inert `gorm:""` tags (global sweep at baseline 0).

---

## 8. Risks & verification

| Risk | Mitigation |
|------|------------|
| **Domain hooks silently dropped** (`AfterFind`/`BeforeSave` on lease/renter are behavioral) | Port each hook into the sqlc row mapper explicitly; add mapper round-trip assertions. |
| **Outbox freed prematurely** (a missed SaveEvent site keeps GORM load-bearing) | Track all nine §4 sites; the outbox conversion is a *separate* follow-up that only starts once a grep confirms zero GORM `SaveEvent` callers remain repo-wide. |
| **Cross-module contract drift** (owner events, financial reads) | Convert behind unchanged domain interfaces + stable event payloads; run owner/financial integration suites. |
| **Dormant pgx paths / nil-pool wiring** | Phase 0 routes all construction through the pool; a lint/grep guards against new `nil` pilot-pool construction. |
| **Prod RLS surprise** (dev superuser masks grants) | Run RLS-real suites under `SetExecutionRole("app_user")`; smoke on the populated dev DB. |
| **Cross-module test callers** (bit us repeatedly) | `make pre-push` before every push; grep callers repo-wide incl. `_test.go`. |

---

## 9. Open decisions for reviewers
1. **Retire `repository_factory` vs make it pool-aware** in Phase 0. Recommendation: retire it in favor of `IntegrationConfig` (the real DI) to eliminate the nil-pool trap.
2. **Phase granularity** — leaves (Phase 1) can be one PR or a few; the transactional flows (Phase 3) should each be their own PR (payment / lease-activation / self-tx-Saves) given the outbox stakes.
3. **`rental/integration_tests` CI gating** — it is not in `INTEGRATION_TEST_PACKAGES`; decide whether to add it (cross-module + workflow coverage) before Phase 3.

---

## 10. Completion status & the path to rental baseline 0 (2026-09-20)

The migration is **done for all rental code**. The GORM-infra baseline
(`internal/architecture/gorm_infra_baseline.txt`, guarded by
`TestInfraGormFootprintOnlyShrinks`) went from **24 rental files → 1**.

### 10.1 What was migrated

Every rental repository, domain lifecycle hook, event publisher, and HTTP handler
is off `gorm.io/gorm`, each with a create-and-read-back reconciliation test where a
harness exists:

- **Leaf/event repos:** `lease_party_event`, `lease_transfer`, `lease_amendment`,
  `rent_payment_event`, `lease_numbering_confirmation_store`.
- **Core repos:** `renter` (profile), `lease`, `rent_payment` (31 methods, JSONB
  Money aggregates + applications GIN), `statistics`, and the aggregate
  `rental_repository` composite (dropped its `*gorm.DB`; `WithTransaction` is now a
  pgx `RunInTenantTx`).
- **Workflow repos:** `prospect`, `vetting_workflow`, `renter_activation`,
  `lease_numbering`.
- **Read repo:** `renter_portal_repository` (hand-rolled pgx; cross-schema reads).
- **Outbox-coordinated tx writers (atomicity preserved via `RunInTenantTx` +
  `outbox.SaveEventCtx` → `SaveEventOnTx`):** `payment_tx_writer`,
  `lease_activation_tx_writer`, and the `Save` paths of prospect/vetting/
  renter_activation.
- **Event publishers + adapter:** `event_publisher`, `owner_event_publisher`,
  `renter_invitation_event_adapter` (dropped `tx *gorm.DB` params; ctx-routed
  outbox).
- **Domain hooks:** `Lease.AfterFind` → `RecomputeTotals()`; `Renter` BeforeSave/
  AfterFind → `SyncToColumns()`/`HydrateFromColumns()` (called explicitly by the
  pgx mappers). Inert `gorm:""` struct tags remain (global tag sweep is separate).

`make pre-push` (both lanes) is green; the full rental repositories integration
package passes.

### 10.2 Pre-existing bugs surfaced & handled

- **`RenterActivation` struct ↔ schema drift.** The GORM repo wrote columns that
  don't exist in the `rental.renter_activations` Goose schema (`user_agent` vs the
  real `activation_user_agent`; `security_events`/`risk_score`/`delivery_*` have no
  columns; `delivery_status` is `jsonb`, not the struct's `varchar`). The
  conversion reconciled the struct: `UserAgent` now maps to `activation_user_agent`
  (fixes a latent `MarkAsActivated` bug), and the delivery/security-tracking fields
  are marked `gorm:"-"` (in-memory only), preserving the effective prior behavior.
  **Follow-up:** restoring delivery/security-tracking *persistence* needs a
  deliberate domain+schema redesign (the schema consolidates delivery into a
  `delivery_status` jsonb + `delivery_method` it never modelled here).

### 10.3 The one remaining file — `integration_config.go` → rental baseline 0

`internal/modules/rental/infrastructure/config/integration_config.go` is a
**test-only DI/wiring file**. Every *rental* repo it builds now takes the pilot
pgx pool. It still imports `gorm.io/gorm` and holds a `*gorm.DB` (`c.DB`) **solely
to construct two other modules' GORM repos**:

| File:line | Call | Owner module | Current (GORM) constructor |
|-----------|------|--------------|----------------------------|
| `integration_config.go:178` | `NewPropertyRepository(c.DB, nil)` | **property** | `func NewPropertyRepository(db *gorm.DB, pilotPool *pgxpool.Pool) *PropertyRepository` |
| `integration_config.go:186` | `NewPaymentWorkflowRepository(c.DB)` | **financial** | `func NewPaymentWorkflowRepository(db *gorm.DB) domain.PaymentWorkflowRepository` |
| `integration_config.go:422` | `if c.DB == nil` | — | nil guard |

To reach **rental baseline 0**, only these two constructors need pgx paths — then
lines 178/186 switch to `c.PilotPool`, `c.DB` + the gorm import are deleted, and
the nil guard drops. It is *not* a rename: both are genuinely still GORM.

**These are cross-module dependencies, not rental work.** As of 2026-09-20 the
codebase still has 100 GORM files; the two owners here are mid-migration:

- **property** — 7 GORM files (incl. `property_repository.go`, `unit_repository.go`).
  Note: `NewPropertyRepository` already takes a `pilotPool` param (passed `nil`
  here), so a pgx `Save`/`FindByID` path is the smaller lift.
- **financial** — 16 GORM files. The *application/service* layer already exited
  GORM (driver-agnostic `TxManager` + ctx-only repo ports), but the
  *infrastructure* layer has not: concrete repos (`renter_account`,
  `ledger_adjustment`, `payment_workflow`, `repository_factory`), the ledger
  projector, 8 event handlers, the scheduler, and `domain/invoice.go` +
  `domain/transaction.go`. `NewPaymentWorkflowRepository` is still live (called by
  financial's own `repository_factory.go:56` and this file).

**Recommended close-out:** fold the one-line `integration_config.go` switch into
whichever of the property/financial infra migrations lands the corresponding
constructor's pgx path — do not special-case it. Until then, this file is a
correct, isolated GORM straggler and the rental module is functionally complete.
