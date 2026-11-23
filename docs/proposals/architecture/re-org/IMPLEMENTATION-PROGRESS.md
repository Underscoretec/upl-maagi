# Re-org Implementation — Progress Tracker

Live status of executing [`reorg-implementation-plan.md`](./reorg-implementation-plan.md). **Update
this after each major phase** (one row per workstream; note the PR and the local-test evidence).

Legend: ⬜ not started · 🟡 in progress · ✅ done · ⛔ blocked

## Revision History

| Date | Change |
|------|--------|
| 2026-09-27 | Tracker created. Foundation batch (bounded-contexts move + WS A + WS B + WS C-guard) started. |
| 2026-09-28 | WS C-split ✅ (size baseline 41→1; only the deferred gRPC `role_service.go` remains, retires under WS I). WS 0 ✅. WS E ✅ (#1045). WS F started 🟡 — coupling baseline 111; #1046 (messaging→rental) + #1047 (maintenance→financial/files) merged. |
| 2026-10-02 | **Reconciliation pass.** Size baseline now **4** (further god-file splits landed). Coupling baseline **104** (frozen, shrink-only). ~136 commits merged since 2026-09-28 — predominantly **product** (home & leasing #1074–#1087, invoice-first + lease-activation + universal payment-clearance #1088–#1091, mobile-money) and **GORM-exit** (opportunistic, per-module), **not** structural workstreams. Structural WS **D/F/G/H/I remain paused**; **WS A-gRPC retire not done** (`grpc_server_enabled: true`). Current structural focus: GORM-exit + the **SuperDB/outbox capstone** (release-readiness §4). See `docs/release-readiness.md` for the pre-prod view. |
| 2026-10-04 | **GORM-exit: cmd-wiring slice 1 + property harness → infra baseline 11.** `recurring_invoice_wiring.go` adapters → pgx on `app.PilotPgxPool` (baseline 13→12), integration-tested in `cmd/api/bootstrap/modules` (`TestTenantListerAdapter`/`SysRunner`/`RlsRunner`). Property HTTP integration harness rewritten off the removed GORM `TestDBContainer` onto the shared pgx testbed, renamed `_test.go` → off the ratchet (12→11); package back in `INTEGRATION_TEST_PACKAGES`. Two dormant pre-existing breaks fixed (momo arg-count, property-file-handler nil resolver); two stale Bug #268 tests skipped; `auth/integration_tests` compiles but stays excluded (Discovery/Registration drift). Remaining GORM: shared RLS core 4 + cmd 5 + test harnesses 2. |
| 2026-10-05 | **GORM-exit → infra baseline 8.** cmd-wiring (recurring + first invoice) + prod-code batch (temporal, schema_check, import orphan-finder) → pgx; property HTTP harness rewritten onto the shared pgx testbed. Remaining is the pool-collapse capstone: shared RLS core 4 (+2 RLSConnFromContext readers) + test harnesses 2 + application.go + encrypt-documents CLI, then drop gorm from go.mod. |
| 2026-10-04 | **GORM-exit: messaging INFRA now pgx-only → infra baseline 13** (financial, reporting, property modules also cleared since the tax+messaging pass → 15; then messaging-infra to 13). **Outbox store pgx-only** (#1135 `outbox.Writer` port + `outboxtest.Fake` on financial; #1136 owner/user; #1137 collapsed `outbox/store.go` — dropped `*gorm.DB`/legacy constructors/`SaveEvent(tx)`/GORM fallbacks + gorm import; prod `NewOutboxStorePgx(app.SuperPgxPool)`). **Inbox store pgx-only** (#1138, open: `inbox/store.go` over `*pgxpool.Pool` via `database.RunInSystemTx`; `inbox.Store` interface + `inboxtest.Fake`; ~40 handler files swept; prod `NewInboxStorePgx(app.PilotPgxPool)`). Remaining GORM is only the dead-last tail: the shared RLS core (`tenant_context.go`/`transaction_context.go`), `postgres.go` `app.DB` factory, test harnesses, and cmd wiring. |
| 2026-10-04 | **GORM-exit: tax + messaging modules cleared → infra baseline 87 (2026-09-23) → 33** (owner, import, audit also cleared since the last pass). Tax fully gorm-free (#1107–#1118: leaf repos + consolidated repo/store/handlers + the `tax_legal_proceeding` domain↔table reshape + 3 cross-tenant SECDEF reads); messaging fully gorm-free (#1119 conversation/message/template → sqlc; #1121 announcement → sqlc + 2 SECDEF reads). Remaining GORM: **financial 14, shared-core 9, cmd 6, reporting 3, property 1**. **Scheduling-on-River consolidation COMPLETE** (orthogonal to re-org WS, but retires the ad-hoc schedulers the plan flagged): every live scheduler now on River — messaging announcements (#1121), tax installment-due (#1122), financial sweeps / `FinancialScheduler` retired (#1124), and the **Universal/Tenant-Schedule engine → River dispatcher-sweep** (#1125–#1129; in-process robfig/cron engine **deleted**). Dead crons removed (tax reminder #1122, rental reminder #1123). Structural WS **D/F/G/H/I still paused**. |
| 2026-10-06 | **✅ GORM-exit COMPLETE — infra baseline 0; `gorm.io/*` dropped from `go.mod`/`go.sum` (PR #1155).** The pool-collapse capstone this tracker flagged is done: the prod shared-RLS-core collapse landed on main (0 real importers), and PR #1155 finishes the tail (datatypes→`json.RawMessage`, vestigial `gorm:""` tag strip, `schema_check.go` retirement, last `_test.go` harness conversion, `go mod tidy`). App + infra + cmd + test harnesses are all GORM-free; the app-layer guard now asserts the empty set. Structural WS **D/F/G/H/I still paused** — this closes the GORM-exit line that was the current structural focus (see release-readiness §4). Also bundled (unrelated app-log fixes found while verifying): Temporal PaymentCycle non-retryable-on-missing-payment, bootstrap cross-module port ordering (`/api/v1/reporting` 503 + `tenant.feeCatalogResolver`), scheduler-function self-heal + `financial.payments` status-CHECK alignment, and `schedule.*.triggered` stream binding. |
| 2026-10-06 | **WS A(gRPC) scoped — retirement DE-RISKED (not yet executed).** Grounding the gRPC-off work surfaced that the HTTP↔gRPC **bridges (auth/notification/property/listing) are dead code**: no `New*ServiceBridge` is constructed anywhere, and the live notification path uses `notificationModule.GetNotificationService()` directly (`main.go:359`), NOT the bridge. So the plan's §4.1 premise ("notifications currently run through the in-process gRPC path in prod") is **stale** — `grpc_server_enabled` only binds the standalone `:9090` server (`initializeGRPCServer`, `main.go:234`) with no in-process consumer routing traffic to it. Also found: the `use_grpc_notify` key in `feature_flags.json` is **mismatched** (struct/loader use `use_grpc_notification`), so it never bound. **Phase I-a plan (low-risk, no live-path change, closes S1):** set `GRPC_SERVER_ENABLED=false` / `GRPC_TRAFFIC_PERCENT=0` / `USE_GRPC_NOTIFICATION=false` (committed `feature_flags.json` + `configs/deployment/env.template` + deploy workflows), fix the JSON-key mismatch, add a startup guard against silent re-enable; dev boot smoke (`:9090` unbound, notifications still send) → staging soak. **WS I-b** (delete the ~82-file loopback surface, keep the 18 `.proto` + buf) then becomes near-pure deletion. §4.1 of `reorg-implementation-plan.md` to be corrected with this finding. |

## Workstream status

| WS | Description | Status | PR | Local test evidence |
|----|-------------|--------|----|--------------------|
| — | Move bounded-contexts review to its own folder | ✅ | foundation | docs only; link-checker green |
| **A** | Housekeeping: delete 9 `.bak`, rename `cmd/migrate`→`cmd/file-migrate` (+refs) | ✅ | foundation | `go build ./cmd/...` OK; `make pre-push` OK |
| **A**(gRPC) | Disable + retire loopback gRPC (Phase I-a flags-off → WS I-b surface deletion) | 🟡 scoped (2026-10-06) | — | **Bridges are dead code** (no `New*ServiceBridge` constructed; live notify path is direct) → `grpc_server_enabled:false` has no live-path impact; closes S1. Plan: flags-off + `use_grpc_notify`→`use_grpc_notification` key fix + startup guard; dev `:9090`-unbound + notify smoke → staging; then I-b deletion. |
| **B** | Coupling ratchet: `cross_module_baseline.txt` (94 files) + shrink-only test | ✅ | foundation | `go test ./internal/architecture/` green |
| **C-guard** | File-size ratchet: `file_size_baseline.txt` (41 god-files, >1200 ln) + shrink-only test | ✅ | foundation | `go test ./internal/architecture/` green |
| **C-split** | **DONE — size baseline 41→1** (the lone remaining `role_service.go` 1267 is deferred gRPC, removed wholesale by WS I, not split). God-file decomposition (pure moves). B1(#1016): `lease_service` 2533→948, rental `payment_service` 1748→746, `owner_statement_service` 1546→1039. B2(#1016): `owner_portal_service` 1608→740, `owner_handler` 1616→257. B3(#1017): `lease_handler` 2472→492, `renter_handler` 2172→174. B4(#1018): rental domain `events.go` 1554→44, `renter.go` 1717→1170. B5(#1019): import `legacy_combo_import_processor.go` 3853→285, `owners_properties_handler_v2.go` 2337→264. B6(#1020): `owner_portal_repository.go` 2950→395, financial `account_handler.go` 3250→1076. B7: `renter_portal_repository.go` 1693→499, `renter_payment_import_processor.go` 1990→345, `consolidated_tax_service.go` 2054→596. B8(#1021 base): maintenance handler/service/work-order splits. B9: import lease/tax_record/property processors. **Size baseline 41→19.** | ✅ | #1016–#1021 merged; #1022 merged; B9(#1023). B10: property_handler + tenant_service + tenant_settings_handler. B11(#1024 base merged): document_generation_service + email_service + owner_portal_handler. B12: import_orchestrator + invoice_service + invoice_sqlc_reader + generated-code ratchet exemption. **Size baseline 41→4** (remaining are deferred: Alt-B + gRPC). _[2026-10-02: now 4.]_  | build/vet/module unit tests green; `make pre-push` OK |
| **0** | Alt-B cleanup — collapse the dual ledger paths and retire the `event_driven_ledger_*` flag family. **DONE.** All writers now run their single (Alt-B) path with a fail-loud nil guard; the 20 flags are fully removed from `feature_flags.go` + `feature_flags.json`. Shipped as: #1030 (5 financial account services, dead-flag scaffolding), #1031 (sales_offer, LIVE collapse), #1032 (rent-collection import `ledger_posting_service`, LIVE), #1033 (`owner_disbursement_import_processor`, LIVE), then the ledger_service `EventDrivenLedgerFlags` struct + the flag-family deletion (this PR). | ✅ | #1030–#1033 merged; struct + flag-defs in this PR | build/vet + financial/config unit tests green; full CI (cmd/api touched) |
| **D** | HTTP structure: double-tree dedup + planes + webhook + rate-limit | ⬜ | — | — |
| **E** | Promote `documents/files` → top-level `files` | ✅ | #1045 | build/vet + ratchets green; `make pre-push` OK |
| **F** | Hub read-ports; burn down coupling baseline (~**104 files** remaining, 2026-10-02) | 🟡 | #1046 (messaging→rental), #1047 (maintenance→financial/files), #1048 (documents→0), audited-services→user (−3) | services-pkg unit + ratchets green per PR |
| **G** | Per-module `Deps`/`Module` wiring | ⬜ | — | — |
| **H** | `identity` grouping (+ `/me` chokepoint, Casbin cutover) **+ portal per-party isolation** (DB-enforced: token party binding, `app.current_party` GUC, RESTRICTIVE `portal_party_isolation` RLS — [proposal](../authz/portal-party-isolation.md)) | ⬜ | — | — |
| **I** | ConnectRPC at the edge (deferred, conditional) | ⬜ | — | — |

## Testing policy (per user directive)

- **All new code is tested locally before opening a PR.** CI integration tests take ~9–10 min, so
  batch multiple commits, run the relevant local suites, and only then open a PR.
- Ratchet guards (WS B / WS C-guard) are **unit-lane** (`go test ./internal/architecture/`) — fast, no DB.
- God-file splits (WS C) are pure moves → `go build ./...` + the affected module's unit tests + `make pre-push`.
- Behavior-touching work (WS 0, D, F …) → the relevant integration suite locally before PR.

## WS F strategy & exit criteria (how the coupling burn-down ends)

**End goal.** No file in `internal/modules/**` imports another module's `/domain` package. Cross-module
calls go through an explicit narrow port instead: a **provider-published read-port** for the hub modules
that everyone reads (`user`, `tenant`, `financial`, `rental`), or a **consumer-owned port + bootstrap
adapter** for one-offs (the pattern used in #1046/#1047 — see [[feedback_wsf_consumer_owned_port_pattern]]).
The `cross_module_baseline.txt` ratchet drives the count to 0 (a small sanctioned set — another module's
`events` package + adapters — is allowed).

**The durable win is already banked.** WS B's ratchet (shipped in foundation) means **no new coupling
can be added** — the 111 remaining files are frozen debt, not growing debt. Burning them to zero is
long-tail cleanup, not a correctness gate.

**F does NOT have to reach zero before feature work.** Two ways to spend it, and they compose:
1. **Opportunistic (default, GORM-exit discipline):** when a feature PR already opens a coupled file,
   port-ify it in the same PR. Zero dedicated cost; the baseline shrinks as a side effect of normal work.
2. **Targeted (only ahead of WS G/H on a specific module):** WS G (per-module `Deps`/`Module` wiring,
   shrink `bootstrap/modules/*`) and WS H (identity grouping) both **depend on F** — but *per module*,
   not globally. You only need a module's outbound coupling port-ified before you do G/H **for that
   module**. So F and G interleave: port-ify module X (F) → wire module X (G).

**Impact on WS G.** G cannot cleanly extract a module's wiring while that module reaches into other
modules' domains (the dependency graph is tangled and `google/wire` can't express it). So the F→G order
is real, but scoped: do F for the module you're about to wire, then G it. The big hub modules
(`user`/`tenant`/`financial`/`rental`) are worth a published read-port up front because many consumers
share them; the long tail (`import` 31, `auth` 19) can stay opportunistic.

**Recommended cut line.** Publish read-ports for the 4 hubs (retires the bulk of the 111 by giving
consumers a port to target), then switch F to opportunistic and let feature work resume. Full-zero is a
"nice to have" the ratchet already protects — it does not block features, WS D (HTTP structure, no F
dependency), or the security P0 track.

**Demand-driver update (2026-09-28):** two planned features — top-level **Home** (Overview + My Work) and
the **Renter/Lease consolidation** — are the largest new cross-module read consumers on the roadmap, so
they are the natural way to pull the hub read-ports into existence *demand-first* (Overview extends the
existing `reporting` `KPIReader` port; a new `tasks` leaf reads maintenance/calendar/activity via ports).
Assessment + build plan + re-org weave-in:
[`../../agency/home-and-leasing/home-and-leasing-consolidation-proposal.md`](../../agency/home-and-leasing/home-and-leasing-consolidation-proposal.md).

### Scoping (measured 2026-09-28) — where the 111 actually live

Cross-module consumers per provider `/domain`: user 26, rental 25, property 20, financial 18, tenant 16,
owner 13, engagement 13, documents 6, import 1, auth 0. **But two clusters dominate and are NOT cheap
hub-port wins:**

- **`import` (~35 consumer sites across rental/property/financial/user/owner)** — import processors
  *construct* other contexts' aggregates via their domain constructors. A narrow read-port can't expose a
  constructor; decoupling import means routing it through provider **application services** — a
  behavior-touching refactor, deferred (or accept `import` as a sanctioned ETL edge).
- **identity cluster (auth↔user↔tenant, ~28 sites)** — WS H merges these into one `identity` module,
  making the imports intra-module (they fall off the ratchet **for free**). Building `user`/`tenant`
  read-ports now is work WS H discards → **defer to WS H.**

**The cheap, real wins are the read-mostly consumers**, processed **consumer-first** (the ratchet is
per-file: a file drops only when *all* its foreign-domain imports are gone, so retire a whole consumer at
once — as #1047 did for maintenance):

| Consumer | Baselined files | Foreign domains it reads | Treatment |
|---|---|---|---|
| `documents` | 7 → **0 ✅** | rental, property, financial, owner | **DONE — restored to a pure renderer** (see note below) |
| `_audited.go` wrappers (financial×2, property×1) | 3 | user (acting actor) | small actor/identity read-port |
| `reporting` | 3 | property, financial | read-ports (reuse) |
| `owner`, `tax`, `sales` externals | ~8 | financial, rental, property | read-ports (reuse) / consumer-owned |
| `import` | 31 | many (constructs aggregates) | **deferred** — decision pending; see [`analysis/import-module-analysis.md`](./analysis/import-module-analysis.md) (drift on 2 axes: direct foreign writes + its own orchestrator bypass) |
| `auth` | 19 | user, tenant (identity) | **deferred to WS H** |

So the hub read-ports (rental / property / financial) get **built through the `documents` consumer
first**, then reused by reporting/owner/externals. Net cheap retirement ≈ 20 files; import (31) + identity
(~28) are explicitly out of the pre-features scope.

## Phase log

- **2026-09-28** — **`documents` restored to its intended shape (7→0 coupling).** The module was
  meant to be a pure renderer that other modules feed, but its data **assemblers** held provider
  repositories and pulled rental/property/financial/owner data before rendering (the inversion). Fix,
  as one PR of 5 local commits: (1) moved the 3 rental-fed assemblers (lease-receipt, rental-invoice,
  proforma) to `rental/infrastructure/adapters/documentgen`; (2) moved the owner-statement assembler to
  `owner/infrastructure/adapters/documentgen` — assemblers still implement documents' `DataAssembler`
  port and register at bootstrap, but now live in the module whose data they read (rental/owner domain
  becomes intra-module); (3) `file_category_mapping` now uses the files SERVICE re-export instead of
  files/domain; (4) the rental-event and batch-schedule handlers (inbound adapters) moved to
  `documents/infrastructure/adapters/autogen`. Net: documents' domain/application/rendering layers are
  free of every foreign module domain; only its adapter layer crosses boundaries (standard hexagonal,
  ratchet-exempt). Coupling baseline **111→104**. Pure moves — assembler tests pass unchanged, no
  behavior change. This also makes documents a trivial WS-G leaf (no provider ports in its wiring).
- **2026-09-28** — **WS 0/C/E complete; WS F started.** WS 0 (Alt-B) done → the 4 deferred Alt-B
  god-files then split, taking the **size baseline 41→1** (only deferred gRPC `role_service.go` left).
  WS E (`files` promotion) merged (#1045). WS F opened with the consumer-owned-port pattern: #1046
  (messaging drops `rental/domain`), #1047 (maintenance drops `financial/domain` + `files/domain`).
  **Coupling baseline 94→111** during the C-splits (relocated imports moved to sibling files) → **now
  111** and shrinking. See the WS F strategy note above for the exit criteria and the F↔G interleave.
- **2026-09-27** — **God-file split batch 1** on `chore/reorg-godfile-splits` (off merged `main`):
  split 3 god-files via an AST-exact byte-offset mover (`gosplit`) + goimports/gofmt — `lease_service`
  (2533→948, 5 files), rental `payment_service` (1748→746, 2 files), `owner_statement_service`
  (1546→1039, 3 files). Pure moves (identical exported API). Size baseline 41→38; coupling baseline
  94→97 (relocated cross-module imports move to sibling files, same total coupling). Local: builds,
  vet, rental+owner unit tests, both ratchets, and `make pre-push` all green (only the pre-existing
  `TestRefundPayment_Success` fails, confirmed on `main`).
- **2026-09-27** — **Foundation batch complete** on `chore/reorg-foundation` (off `main` after #1014
  merged): bounded-contexts move; WS A (9 `.bak` deleted, `cmd/migrate`→`cmd/file-migrate` + refs);
  WS B coupling ratchet (94 baselined); WS C-guard file-size ratchet (41 god-files baselined). Local:
  `go build ./cmd/...`, `go test ./internal/architecture/` (all guards), `go vet`, and `make pre-push`
  all green. Next wave: WS C god-file splits (lease_service first — no Alt-B entanglement), parallelizable per file.
