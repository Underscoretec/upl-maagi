# MAAGI Backend — Critical Analysis & Recommendations

This document assesses the MAAGI Go backend for **manageability**, **performance**, and
**security**, and gives a prioritized set of recommendations. It is grounded in direct source
inspection; specific claims cite files (and line numbers where verified). It is intended as an
honest engineering review to guide investment, not a criticism of the team — MAAGI is an
ambitious, largely well-structured system with real strengths.

## 0. Summary judgment

MAAGI is a mature, feature-rich modular monolith with a genuinely strong domain core: an
immutable double-entry ledger, DDD layering with clear invariants, a transactional
outbox/inbox for reliable eventing, database-enforced multi-tenancy (RLS), and durable Temporal
workflows. These are the right foundations.

The dominant risks are **accumulated transitional state** and **scale of the wiring layer**, not
fundamental design errors. The team is visibly mid-flight on several large migrations (GORM→sqlc,
schedule→invoice ledger feeders "Alt-B", hand-rolled authz→Casbin, HTTP→gRPC). Each migration is
individually sensible, but running all of them simultaneously — with both old and new paths live
— roughly doubles the surface area a new engineer must hold in their head and is the largest
threat to long-term manageability. Several correctness/security gaps (below) should be closed
before further feature growth.

Overall: **solid architecture, high complexity, finish-the-migrations-and-close-the-gaps posture.**

---

## 1. Manageability

### 1.1 Strengths
- **Consistent DDD layering** across all ~20 modules makes navigation predictable once learned.
- **Explicit invariants and state machines** in domain code (leases, disbursements, maintenance
  requests, notifications) — correctness lives in the domain layer, not scattered in handlers.
- **Outbox/inbox** gives reliable, debuggable eventing with a DLQ.
- **Strong test presence**: extensive integration tests (the financial module alone has 44
  integration-test files), architecture-guard tests (`internal/architecture/`), and smoke scripts.

### 1.2 Concerns

**C1 — Oversized wiring/bootstrap files (highest manageability risk).**
`cmd/api/bootstrap/modules/` contains enormous hand-written dependency-injection files:
`financial.go` (~105 KB), `import.go` (~49 KB), `temporal.go` (~41 KB), `documents.go` (~37 KB),
`rental.go` (~37 KB), `owner.go` (~29 KB), `user.go` (~24 KB). These are single points of
churn/merge-conflict and are extremely hard to onboard onto. They encode ordering-sensitive,
implicit construction dependencies with no compile-time guarantee of correctness.

**C2 — Module-internal sprawl.** `financial` has 73 domain files, ~105 repository
subdirectories, and ~113 application-service subdirectories; `rental` has ~50 domain files and
~54 service subdirectories. Some modules are effectively subsystems and are candidates for being
split into sub-bounded-contexts (e.g. financial → ledger / invoicing / payments / disbursement /
expenses).

**C3 — Simultaneous in-flight migrations create dual code paths.** All must be finished and the
legacy side deleted:
- **Ledger "Alt-B":** two feeders (`LedgerProjector` schedule-mode vs `InvoiceLedgerPoster`
  invoice-mode) gated per-lease by `billing_mode` with `IF-9` exclusivity
  (`invoice_ledger_poster.go`). Powerful, but any reasoning about money requires knowing which
  feeder a given lease uses.
- **Persistence:** GORM and sqlc/pgx repositories coexist; `Money` is JSONB in some tables and
  split columns + GORM hooks in others.
- **Authz:** the hand-rolled `UnifiedAuthorizationService` is authoritative while Casbin runs in
  non-enforcing Phase 0 shadow mode (`internal/shared/authz/model.conf`).
- **Transport:** an HTTP↔gRPC bridge with fallback; much of the gRPC server is still stubs.

**C4 — Duplicated / conflicting domain concepts.** Sub-agent review found the "user-in-a-tenant"
relationship represented three ways (User, TenantMembership, and role/permission grants), and two
racing `tenant.created` handlers (`RoleProvisioningHandler` and `TenantCreatedHandler`). Both are
inbox-idempotent, but two independent consumers provisioning overlapping state is fragile.

**C5 — Dead/backup code committed.** Nine `*.go.bak` files exist in the tree (8 in `maintenance`,
1 in `property`), e.g. `maintenance/application/services/work_order_lifecycle_service.go.bak`.
`maintenance` also carries deprecated `CanBe*` validation alongside a newer
`WorkflowConfigService`. Backup files belong in version control history, not the working tree.

**C6 — Naming collision.** `cmd/migrate` is a *file-storage* migration tool, while `cmd/api`
also exposes a `migrate` subcommand for DB migrations (`cmd/api/main.go`). This is an
onboarding trap.

**C7 — Stubbed gRPC handlers.** `internal/grpc/server/` is full of `TODO` stubs
(`rental_bulk_handlers.go`, `rental_renter_service.go`, `auth_server.go` token validation is a
TODO). Shipping a half-implemented parallel transport increases confusion about the "real" path.

### 1.3 Manageability recommendations
1. **Freeze feature work behind the migrations; finish and delete legacy paths.** Set explicit
   "old path removed" milestones for Alt-B, GORM→sqlc, and authz cut-over. Dual paths are the
   single biggest tax on this codebase.
2. **Refactor the mega-wiring files.** Move construction into per-module `Provide()`/`Module`
   constructors that own their own dependencies, or adopt a DI approach (e.g. `google/wire` for
   compile-time-checked wiring, or a lightweight service-locator with explicit registration).
   Target < ~500 lines per bootstrap file.
3. **Delete all `*.go.bak` files** and the deprecated `maintenance` `CanBe*` validators; rely on
   git history.
4. **Rename `cmd/migrate`** to something unambiguous (e.g. `cmd/file-migrate`).
5. **Collapse the racing `tenant.created` handlers** into one provisioning saga with a single
   owner of tenant-bootstrap state.
6. **gRPC's fate is decided — retire the loopback server.** Turn off the in-process gRPC server and
   remove the stubs/mesh/bridge; keep HTTP as the sole transport for now. The forward path is
   **ConnectRPC at the edge** (replacing REST) and only at real service boundaries — see
   [`connectrpc-adoption-path.md`](./connectrpc-adoption-path.md) and
   [`grpc-inter-module-assessment.md`](./grpc-inter-module-assessment.md). Do not complete the
   half-built loopback gRPC transport.

---

## 2. Performance

### 2.1 Strengths
- **Async by default** for expensive work (ledger projection, statement generation, notifications,
  search indexing) via events/Temporal keeps the request path lean.
- **pgx/v5** and sqlc bring efficient, typed data access; a dedicated `internal/performance`
  package with benchmarks exists.
- **Redis caching** for sessions and search results.

### 2.2 Concerns

**P1 — Search is not what it claims and won't scale.** The README advertises "Full-text search
with PostgreSQL FTS" and "Geospatial queries with PostGIS," but
`internal/modules/search/infrastructure/repositories/postgres_search_repository.go` uses
**`ILIKE '%term%'`** across many columns (18 occurrences) with **no** `to_tsvector`/`ts_rank`/
`plainto_tsquery` anywhere in the module (verified: zero matches). Leading-wildcard `ILIKE` cannot
use a btree index and forces sequential scans; relevance score is constant, so ranking is
meaningless. This degrades sharply as tenant data grows.

**P2 — RLS transaction-per-request cost.** Every authenticated request does `BEGIN` + `SET LOCAL`
+ `SET ROLE` and runs inside one transaction with a `SavepointConnPool`. This is correct and
secure, but it holds a connection for the whole request and adds round-trips. Under load, pool
sizing and long handlers (or N+1 GORM access) can starve connections.

**P3 — GORM N+1 and JSONB scans.** Mixed GORM usage invites N+1 query patterns and lazy
preloading; JSONB `Money`/settings columns can't be indexed/aggregated as cheaply as typed
columns (the reporting aggregators already work around JSONB amount columns).

**P4 — Ledger growth.** An append-only ledger with balances derived by projection is correct but
grows unbounded; balance/report queries over full history will slow without snapshotting.

**P5 — WebSocket broadcast under a read lock (also a correctness risk, see S-realtime).** The
broadcast fan-out holds a lock while iterating all clients, bounding throughput and coupling one
slow/full client to all others.

### 2.3 Performance recommendations
1. **Fix search properly.** Add generated `tsvector` columns + GIN indexes and use
   `plainto_tsquery`/`ts_rank`; use `pg_trgm` GIN indexes if substring/`ILIKE` matching must stay;
   ensure PostGIS `GIST` indexes back the geo queries. Update the README to match reality now.
2. **Establish query-performance guardrails:** enable `pg_stat_statements`, add slow-query logging,
   and add integration tests asserting index usage on hot search/report paths.
3. **Audit hot paths for N+1**; prefer sqlc for read-heavy endpoints and explicit joins over GORM
   lazy preloads.
4. **Add ledger balance snapshots** (periodic per-account checkpoints) so balance/report queries
   read `snapshot + tail` instead of full history.
5. **Right-size the pgx pool** relative to expected concurrency and cap handler duration; move any
   remaining synchronous heavy work off the request transaction.

---

## 3. Security

### 3.1 Strengths
- **Database-enforced tenant isolation via RLS** (`SET LOCAL` + `SET ROLE` to a NOLOGIN app role)
  is the right, defense-in-depth choice — far stronger than app-only tenant checks.
- **Vault-backed field & document encryption** with a key-rotation service and dynamic DB
  credentials.
- **Modern auth options** (WebAuthn/passkeys, OTP, magic links) with single-use, attempt-limited,
  constant-time-compared, bcrypt-hashed tokens.
- **Transactional outbox** avoids leaking events for rolled-back writes.
- **Audit module** and Casbin shadow mode show a maturing security posture.

### 3.2 Concerns

**S1 — Weak password policy (verified).** `user/domain/user.go` enforces only `len(password) < 6`
(lines 59, 176, 201) — a 6-character minimum with no complexity, length-vs-entropy, or
breach-list check. This is well below current guidance for a system holding financial and PII
data.

**S2 — Two authorization systems, one non-enforcing (verified).** The live decision is the
hand-rolled `UnifiedAuthorizationService`; Casbin is Phase-0 **shadow / non-enforcing** and its
`scope` column is **non-deciding** (`model.conf`). Until cut-over, PBAC scoping (own/region/
office/assigned) is *not actually enforced* by Casbin, and two divergent implementations of an
access decision are a classic source of authz bugs. Sub-agent review also found
`CrossTenantAccess.HasPermission` only partially implemented.

**S3 — Unused gRPC server listens with authentication disabled (verified).**
`internal/grpc/server/server.go` lines 133 & 141: `// TODO: Add authentication interceptor when
ready`; `auth_server.go` token validation is a TODO returning empty user/roles/expiry. The server
is started when `grpc_server_enabled` is true (`cmd/api/main.go:288`), which is the default in
`feature_flags.json` — so it binds `:9090` effectively unauthenticated. **Given the ConnectRPC
direction** ([`grpc-inter-module-assessment.md`](./grpc-inter-module-assessment.md),
[`connectrpc-adoption-path.md`](./connectrpc-adoption-path.md)), this loopback gRPC server is being
**retired, not completed**, so the fix is simply to **turn it off** (`grpc_server_enabled: false`) —
a trivial config change that removes the exposure. This drops the item from a High/P0 "wire the auth
interceptor" to a **Medium** "disable the unused listener"; do not invest in the interceptor. When
ConnectRPC is adopted at the edge, auth is wired fresh as a Connect interceptor sharing the Casbin
decision.

**S4 — Audit payload masking is a no-op (compliance gap).** Sub-agent review found the audit
enrich→mask→persist pipeline's masking step does not actually redact sensitive payload fields,
and streaming/GeoIP enrichment are stubs. For a system logging financial actions, unmasked PII in
the audit store is both a leakage risk and a likely compliance problem.

**S5 — Pre-auth RLS bypass surface.** Login/registration use `SECURITY DEFINER` functions that
bypass RLS by design. This is necessary, but each such function is a privileged escape hatch;
they must be minimal, parameterized, and individually reviewed. They widen the blast radius of
any SQL bug on the auth path.

**S6 — Secrets & config hygiene.** Numerous `.env*.example`, compose files, and `scripts/vault-*`
exist. Verify no real secrets are committed, that production defaults never fall back to
dev/superuser DB roles silently, and that JWT secret strength is enforced.

**S7 — Missing rate limiting on sensitive endpoints.** The realtime hub has a 100/min limiter,
but sub-agent review did not find consistent rate limiting on search or auth endpoints, leaving
room for brute-force (login/OTP) and scraping (search) abuse.

### 3.3 Security recommendations (do these first)
1. **Raise the password floor** to ≥12 chars with a breached-password check (e.g. HIBP k-anonymity
   or a local blocklist); keep bcrypt but consider argon2id for new hashes. This is a small,
   high-value change (`user/domain/user.go`).
2. **Gate or complete the gRPC auth interceptor** before any gRPC endpoint is network-reachable;
   treat the current state as "gRPC is not production-ready."
3. **Make audit masking real** — redact PII/financial fields before persistence, with tests
   asserting no sensitive value survives; document a retention/access policy.
4. **Finish the Casbin cut-over and enable scope enforcement**, then delete the hand-rolled
   authorizer so there is exactly one enforced authz decision. Complete
   `CrossTenantAccess.HasPermission`.
5. **Add rate limiting + lockout** on login/OTP/magic-link and search endpoints.
6. **Review every `SECURITY DEFINER` function** for least privilege and injection safety; add a
   test/lint that flags new ones.
7. **Run a secrets scan** (gitleaks/trufflehog) in CI and assert prod config never silently falls
   back to superuser/dev DB credentials.

---

## 4. Correctness/reliability spot-findings (verified)

- **Realtime hub self-deadlock hazard.** `realtime/hub/websocket_hub.go` `handleBroadcast`
  (line 246) holds `h.mu.RLock()` (line 247, deferred RUnlock) and inside the client loop sends
  `h.unregister <- client` (line 271). The single `Run` goroutine services both `broadcast` and
  `unregister`, and `unregisterClient` takes `h.mu.Lock()`. If the `unregister` channel can't be
  drained while broadcast is in progress, this blocks/deadlocks. **Fix:** collect clients-to-remove
  under the read lock and unregister them *after* releasing it, or make unregister non-blocking.
- **Health module inaccuracies.** Sub-agent review found a hardcoded trend value, an incorrect
  `TotalCount`, and swallowed publish errors — health signals that operators rely on may be wrong.
- **Maintenance nil-wired adapters & currency default.** Some adapters are wired to nil and the
  default currency is USD in places where the platform default is XOF — a latent money bug.

---

## 5. Prioritized roadmap

**P0 — Security correctness (days):**
- Disable the unused gRPC listener (S3 — set `grpc_server_enabled: false`; trivial); audit masking
  (S4); password policy (S1); login/OTP rate-limiting (S7).

**P1 — Correctness (1–2 weeks):**
- Realtime broadcast lock fix (§4); maintenance currency/nil-adapter fixes; health metric fixes;
  consolidate racing `tenant.created` handlers (C4).

**P2 — Performance (2–4 weeks):**
- Real full-text + geo indexing for search (P1); ledger balance snapshots (P4); N+1 audit and
  pool sizing (P2/P3). Update README claims to match reality.

**P3 — Manageability / finish migrations (ongoing, highest long-term ROI):**
- Complete and delete legacy paths for Alt-B, GORM→sqlc, and Casbin cut-over (C3, S2).
- Refactor the mega bootstrap files (C1) and consider splitting `financial`/`rental` into
  sub-contexts (C2).
- Delete `.go.bak` files and deprecated validators (C5); rename `cmd/migrate` (C6); decide gRPC's
  fate (C7).

---

## 6. What NOT to change

Preserve these — they are the system's strengths and should anchor future work:
- RLS-based tenant isolation.
- The immutable double-entry ledger and outbox/inbox eventing.
- DDD layering with invariants in the domain layer.
- Temporal for durable, long-running processes with fail-open gating.
- Vault-backed encryption and key rotation.
