# Messaging Module GORM → sqlc/pgx Migration Strategy

> Companion to the per-module plans + the [master plan](./gorm-exit-master-plan.md).
> The messaging module is **part-migrated** — `message_repository.go` and
> `template_repository.go` are already pgx. Three files remain on GORM.

## Revision History
| Date | Change |
|------|--------|
| 2026-10-03 | **`announcement_repository` → sqlc/pgx + `messaging_scheduler` cron→River (phase 2+3) — MESSAGING NOW FULLY GORM-FREE.** The announcement repo (13 methods over `messaging.announcements` FORCE RLS + `announcement_acknowledgments`) → sqlc: CRUD + the dynamic `List` (published/expired on-the-fly expiration logic via `sqlc.narg` + `@now`) + `GetForUser` target-audience filtering (role→`audience_types::text[]` + `jsonb_contains(target_audience->'user_ids', @user_ids_json)` for custom, guarded by a `@apply_targeting` bool) + the `AddAcknowledgment` insert+increment in one `InTenantTx`. **The two cross-tenant scheduler reads** (`GetScheduledForPublishing`/`GetExpiredPublished`) go through new `SECURITY DEFINER` functions `messaging.list_scheduled_announcements_due` / `messaging.list_expired_published_announcements` (`RETURNS SETOF messaging.announcements`) under `RunInSystemTx` — the FORCE-RLS table returns 0 rows to a naive NOBYPASSRLS cross-tenant read (the old GORM path only worked in prod via `maagi_user`'s BYPASSRLS). `Update` is scoped to the announcement's OWN `tenant_id` so the per-tenant publish/expire write-back works from the background path. **Scheduler:** deleted the robfig/cron + GORM `RunInSystemContext` `messaging_scheduler.go`; replaced with a River runtime (`internal/modules/messaging/infrastructure/jobs/announcement_sweep_worker.go` — two `PeriodicJob`s: publish ~1m, expire ~5m, on a dedicated `messaging` queue; intervals overridable via `MESSAGING_PUBLISH_INTERVAL`/`MESSAGING_EXPIRE_INTERVAL`), reusing financial's `NewRiverPool`/`NewRiverRuntime`. Bootstrap `messaging.go`: announcement repo on `app.PilotPgxPool`, River runtime replaces the cron scheduler (Start/Stop). **Ratchet −2** (`announcement_repository.go` + `messaging_scheduler.go`) → messaging has ZERO non-test gorm importers. Integration test covers CRUD/jsonb round-trips, targeting (all/renter/custom), the acknowledgment count, and the cross-tenant SECDEF reads + per-tenant publish across 2 tenants. Migration `20261003214221`; inventories (SECDEF #29–30, RLS Rev 37) updated. (Advances the "River for all scheduling" goal — messaging is the first scheduler migrated; tax/financial/rental/shared cron schedulers remain.) |
| 2026-10-03 | **`conversation_repository` → sqlc + the two pgx siblings (`message`/`template`) moved to sqlc too (phase 1 + consistency).** Scaffolded the module's first sqlc block (`messagingsqlc`/`messagingdb` over `internal/modules/messaging/infrastructure/sqlc/{queries,gen}`; jsonb→json.RawMessage override; added to sqlc.yaml). **conversation** (the only GORM file of the three) → sqlc: static CRUD + `GetByContext` + the two dynamic finders as single sqlc queries — `GetByUser` folds the IncludeUnclaimedSupport OR-branch into one query via an `@include_unclaimed::boolean` param + `sqlc.narg` status/type/property filters; `GetByProperty` likewise. Ratchet −1. **message** + **template** were already raw-pgx (no ratchet impact) but moved to sqlc for in-module consistency per the sqlc-first directive: message keeps its 3-statement Create (insert + bump conversation + increment others' unread) as three sqlc calls in one `InTenantTx`; template's dynamic `List` uses `sqlc.narg` (category/is_active/search ILIKE) + `jsonb_exists_any(tags, @tags)` for the tag-overlap filter (the `?|` operator's function form, which sqlc can parse) guarded by `cardinality(@tags)=0`. All mapping via the shared `pgconv` helpers + local jsonb (un)marshal helpers. Integration tests cover all three repos (jsonb round-trips, the unclaimed-support branch, message Create side-effects, template dynamic filters incl. tag overlap, system-template delete guard); package added to INTEGRATION_TEST_PACKAGES. **Remaining messaging GORM: `announcement_repository` (tx + JSONB targeting + the RunInSystemContext→RunInSystemTx role contract) + `messaging_scheduler` → next PR (phase 2+3).** |
| 2026-10-02 | Initial plan from module catalog. 3 files: 2 CRUD repos + 1 scheduler wrapper. pgx siblings already in-package. |

## 1. The 3 files, categorized
| File (lines) | Role | Tables | Coupling | Conversion | Risk |
|--------------|------|--------|----------|------------|------|
| `infrastructure/repositories/conversation_repository.go` (334) | CRUD repo (conversations + participants) | `messaging.conversations`, `messaging.conversation_participants` | No tx/outbox; relies on the GORM tenant-context callback for RLS (not ctx-threaded). Has 2 raw `.Raw().Scan` OR-query blocks (unclaimed-support). | pgx/sqlc alongside the existing pgx repos; the raw OR-query ports near-verbatim to sqlc. | MED (dynamic filter + DISTINCT/pagination) |
| `infrastructure/repositories/announcement_repository.go` (354) | CRUD repo + 1 in-repo tx | `messaging.announcements`, `messaging.announcement_acknowledgments` | `AddAcknowledgment` uses `db.Transaction` (ack + counter atomically); `Update`/`GetScheduledForPublishing`/`GetExpiredPublished` use `database.GetDB(ctx,…)` (scheduler calls them via `RunInSystemContext`, SET ROLE app_user — `maagi_app` is NOINHERIT in prod). Complex JSONB targeting (`target_audience->>'type'`, `@>`). | pgx: `.Transaction` → pgx tx; JSONB predicates port directly; **preserve the SET-ROLE/system-context contract** (run on the pgx system/tenant tx). | MED-HIGH (JSONB targeting + background-job role contract) |
| `infrastructure/scheduler/messaging_scheduler.go` (228) | Background cron wrapper; holds `db` only for `database.RunInSystemContext` around announcement-service calls | none directly | `RunInSystemContext` | Convert WITH announcement repo: swap GORM `RunInSystemContext` → pgx `RunInSystemTx`; drop `db`. Wired at `bootstrap/modules/messaging.go:133`. | LOW (thin wrapper) |

## 2. Cross-module contracts (keep stable)
- `ConversationRepository` / `AnnouncementRepository` interfaces — pgx impls satisfy the same signatures.
- The scheduler's public start/stop surface — unchanged (only the driver changes).

## 3. RLS & role contract
- Both repos are tenant-scoped (`messaging.*` RLS policies + manual `tenant_id = ?`).
- The announcement scheduler path runs under **system context with SET ROLE app_user** (NOINHERIT prod role) — the pgx conversion MUST preserve this (use the pgx system/tenant tx that issues SET ROLE), or scheduled publishing will fail on grants in prod.

## 4. Phased plan
1. **`conversation_repository` → pgx/sqlc** (independent leaf; mirror in-package pgx repos). (−1)
2. **`announcement_repository` → pgx** (tx + JSONB; keep role contract). (−1)
3. **`messaging_scheduler` → pgx** `RunInSystemTx`; drop `db`; rewire `messaging.go:133`. (−1)

## 5. Risks & verification
| Risk | Mitigation |
|------|------------|
| JSONB targeting-audience predicates | Port `->>`/`@>` predicates verbatim; test `GetForUser` targeting. |
| NOINHERIT/SET-ROLE background contract | pgx system/tenant tx must SET ROLE app_user; smoke scheduled publish on the populated dev DB (testcontainers mask grants). |
| Dynamic filter/pagination in conversations | Parameterize carefully in sqlc; test DISTINCT + pagination. |
| Cross-module test callers | `make pre-push` before every push. |
