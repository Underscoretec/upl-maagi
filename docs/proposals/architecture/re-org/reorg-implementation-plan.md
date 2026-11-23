# MAAGI Backend — Re-org Implementation Plan

Operationalizes [`codebase-reorganization-counter-proposal.md`](./codebase-reorganization-counter-proposal.md)
into a concrete, sequenced, per-PR plan. It keeps the counter-proposal's **ratchet-first,
selectively-pure** strategy and reuses the team's proven GORM-exit execution model (baseline file +
shrink-only CI test + per-PR attrition). The **god-file decomposition (Workstream C)** is expanded in
depth per the request — including the precise mechanism by which splitting resolves the issues raised,
and a file-by-file decomposition grounded in the current method inventories.

## Revision History

| Date | Change |
|------|--------|
| 2026-09-27 | **Folded in the supporting catalogs** (`security-definer-catalog`, `rls-catalog`, `database-schema`, `observability`, moved under `analysis/`): S8/S10 now catalog-authoritative (24 SECURITY DEFINER fns; 151/141/~10 RLS) with a verification note in §0.1; S7 downgraded (webhook signing already shipped); adopted the catalogs' automated guards into the ratchet family and DB R2/R7/R8 into §5. |
| 2026-09-27 | **Reconciled with `critical-analysis.md` + `security.md`.** Added §0.1 scope-reconciliation table (every C/S/P finding → owned / intersects / parallel); folded API-plane taxonomy + webhook plane + rate limiting into WS D (S6/S7/S9); added WS I Transport with a full ConnectRPC assessment (§4) — retire the loopback gRPC now, ConnectRPC-at-the-edge later, with its dependency chain (WS D contract/planes + WS F ports + WS G wiring + Casbin cutover); added §5 security/correctness parallel track; corrected the gRPC-disable steps for the live `use_grpc_notify` path. |
| 2026-09-27 | Initial implementation plan. Sequences the counter-proposal into workstreams A–H with acceptance criteria; expands the god-file section with per-file decomposition (lease_service, ledger_service, invoice_service, rental payment_service, financial_routes), the split mechanism, the size-ratchet guard, and Alt-B/sub-context sequencing. |

---

## 0. Execution model (applies to every workstream)

- **Enforcement before cleanup.** Each workstream ships its *guard test* (in `internal/architecture/`)
  **first**, seeded with a baseline of the current offenders, set to *shrink-only*. New violations fail
  CI immediately; existing ones are burned down per-PR. This is the exact GORM-exit mechanism
  (`gorm_infra_baseline.txt` + `TestInfraGormFootprintOnlyShrinks`) that this team has already run to
  completion, so it needs no new tooling or process.
- **Per-slice PRs.** Every PR is independently shippable, green, and small enough to review. No
  long-lived refactor branch.
- **No behavior change in a structural PR.** Moves, renames, and splits are compiler-verified and
  behavior-preserving; behavior changes ride separate PRs. This keeps review focused on "did anything
  actually change?" (answer must be "no").
- **Migration-aware sequencing.** Nothing in Workstreams C–H starts on `financial` code paths that are
  still dual (Alt-B), because splitting a file you're about to collapse doubles the work. Alt-B cleanup
  (Workstream 0, below) is the precondition for the financial god-file splits.

---

## 0.1 Scope reconciliation — critical-analysis & security coverage

This plan is a **reorganization** plan: it owns the *manageability/structure* axis. The companion
reviews ([`critical-analysis.md`](./analysis/critical-analysis.md), [`security.md`](./analysis/security.md),
[`api-surface.md`](./analysis/api-surface.md)) also raise **security, performance, and correctness** items. Some
are structural and belong here; most are a **parallel track** the reorg must neither block nor be
blocked by. This table is the explicit accounting so nothing is silently dropped.

| Finding (source) | Disposition | Where |
|---|---|---|
| C1 mega-bootstrap wiring | **Owned** | WS G |
| C2 module / god-file sprawl | **Owned** | WS C |
| C3 dual code paths (Alt-B) | **Owned** | WS 0 |
| C5 `.bak` / deprecated validators | **Owned** | WS A |
| C6 `cmd/migrate` name clash | **Owned** | WS A |
| C7 / S1 loopback gRPC (enabled, auth-off) | **Owned** | WS A (disable) + WS I (retire) |
| S4 two authz systems; Casbin scope non-enforcing | **Intersects** — reorg bundles the cutover with identity grouping | WS H (drives it); security track completes it |
| S5 `/me` handler-enforced scope + fail-open fallback | **Intersects** — one `SelfServiceContext` chokepoint lands with identity grouping | WS H + api-surface §9 |
| S6 no rate limiting / lockout | **Intersects** — global middleware is an HTTP-structure change | WS D |
| S7 webhooks on the JWT plane | **Intersects** — a dedicated provider-signed plane is an HTTP-structure change | WS D + api-surface §8 |
| S9 admin/ops share the public listener | **Intersects** — plane taxonomy + separate listener | WS D + api-surface §8 |
| S2 audit masking no-op; S3 weak password; S8 SECURITY DEFINER guard; S10 RLS force; S11 secrets | **Parallel track** — pure security, not structural | §5 (not owned here; must not be blocked) |
| P1 search is `ILIKE`, not FTS; P4 ledger snapshots; P2/P3 RLS-tx & N+1 | **Parallel track** — performance | §5 (not owned here) |
| §4 realtime deadlock; health metrics; maintenance currency/nil | **Parallel track** — correctness spot-fixes | §5 (not owned here) |

**Rule:** the security P0s in [`security.md`](./analysis/security.md) §4 (gRPC-off, audit masking, password
floor) are **higher priority than any reorg workstream** and ship first on their own track; the reorg
only *owns* the gRPC item because retiring the server is also a structure/surface reduction (WS A/I).

**Verification note (findings checked against code, 2026-09-27).** S1–S6, S11 confirmed (S1 and S5 are
*worse* than written — `auth_server.ValidateToken` returns `Valid:true`; the `/me` fallback fires on any
lookup miss). Three reconciliations: **S7 is largely addressed** — webhooks are already off the JWT path
*and* per-tenant signature-verified (mobile-money P0-2), so only IP-allowlist + plane separation remain
(WS D). **S8/S10 are now authoritative** via the new catalogs in `analysis/`: **24** distinct
`SECURITY DEFINER` functions ([`analysis/security-definer-catalog.md`](./analysis/security-definer-catalog.md))
— note `codebase-reorganization.md §9`'s "67" counts *occurrences*, not functions — and **151 enabled /
141 forced / 319 policies** with a real ~10-table enabled-not-forced gap
([`analysis/rls-catalog.md`](./analysis/rls-catalog.md)).

---

## 1. Workstream overview & order

| WS | Work | Depends on | Risk | Ships in |
|----|------|-----------|------|----------|
| **0** | Alt-B cleanup: collapse dual ledger paths, retire `event_driven_ledger_*` flags & `*_alt_b.go` | — | Low (dead-code) | ~6–9 PRs |
| **A** | Housekeeping: delete `.bak`, rename `cmd/migrate`, **disable + retire loopback gRPC** (WS I) | — | Trivial→Low | 1–2 PRs |
| **B** | Coupling ratchet: `cross_module_baseline.txt` + shrink-only test; new `domain` imports fail CI | — | Low | 1 PR |
| **C** | **God-file decomposition** (this doc's focus) + file-size ratchet | WS0 for financial files | Low, mechanical | ~10–14 PRs |
| **D** | HTTP structure: double-tree dedup + "one tree per module" test; **API-plane taxonomy, webhook plane, rate limiting** (api-surface §8, security S6/S7/S9) | — | Low–med | 4–6 PRs |
| **E** | Promote `documents/files` → top-level `files` | B | Low | 1–2 PRs |
| **F** | Hub read-ports (`user`,`tenant`,`financial`,`rental`); burn down coupling baseline | B | Medium | ongoing |
| **G** | Per-module `Deps`/`Module` wiring; shrink `bootstrap/*` | C, F | Medium | per module |
| **H** | `identity` grouping (bundled with `/me` chokepoint S5 + Casbin cutover S4) | F | Low–med | later |
| **I** | **Transport: retire loopback gRPC now; enable ConnectRPC-at-the-edge later** (§4) | A; ConnectRPC needs D, F, Casbin | Low now / larger later | phased |

Workstreams **0, A, B, C, D** can run concurrently with each other (disjoint files) and with the
in-flight migrations. **F–I(ConnectRPC)** wait behind the migrations, exactly as both the original §12
and the counter-proposal require. The **security/correctness parallel track (§5)** runs alongside all
of the above and is neither owned by nor blocked on this reorg — see the reconciliation in §0.1.

---

## 2. Workstream C — God-file decomposition (expanded)

### 2.1 The issue raised, restated precisely

`critical-analysis.md` C2 and the counter-proposal §3.C flag a small number of enormous single-file,
single-package services. Measured on current `main`:

| File | Lines |
|---|---|
| `rental/application/services/lease_service.go` | 2,533 |
| `financial/application/services/ledger_service.go` | 2,048 |
| `rental/application/services/payment_service.go` | 1,748 |
| `financial/application/services/invoice_service.go` | 1,374 |
| `financial/application/services/payment_service.go` | 1,138 |
| `financial/presentation/routes/financial_routes.go` | 1,108 |
| `rental/domain/renter.go` | 1,717 |
| `rental/domain/events.go` | 1,553 |

The concrete problems these cause — the "issues raised" — are four, and they are **mechanical
consequences of size**, not of design:

1. **Blast radius.** A one-line change to lease renewal sits in the same file as lease creation,
   parties, search, and schedule preview. A reader must scroll past ~2,400 unrelated lines to build
   confidence that a change is local.
2. **Merge-conflict magnet.** Any two engineers touching *anything* lease-related edit the same file;
   `git` conflicts are near-certain on an active module. `financial_routes.go` (1,108 lines, one file)
   is the canonical example — every new financial endpoint conflicts.
3. **Un-reviewable diffs.** A PR that adds a lifecycle transition shows up in a 2,500-line file; the
   reviewer cannot see the change's neighborhood, so review degrades to "looks plausible."
4. **Onboarding / discoverability.** "Where is lease termination handled?" has no answer shorter than
   grep, because the filename (`lease_service.go`) encodes no responsibility.

### 2.2 How splitting resolves each issue — the mechanism

The fix is to split each god-file into **several files in the same package, holding methods on the same
struct**, grouped by responsibility. Go allows a type's methods to live across any number of files in
one package, so this is legal and idiomatic. Crucially, this is a **pure move refactor**:

- the struct, its fields, and its constructor are unchanged;
- **every exported method keeps its identical signature and receiver**, so *no caller changes* — the
  compiler proves it (the package's public API is byte-identical);
- no new packages, no new interfaces/ports, no import-path churn, no wiring change, **no behavior
  change**.

Against each issue:

| Issue | Why splitting fixes it | Why it fixes it *safely* |
|---|---|---|
| **Blast radius** | A change now lives in the slice file for its responsibility (`lease_lifecycle.go`), surrounded only by related code. | The other slices are untouched, so "is this local?" is answered by which file the diff is in. |
| **Merge conflicts** | Two engineers on different concerns edit different files → no conflict. | Files are disjoint; `git` merges cleanly by construction. |
| **Un-reviewable diffs** | A PR touches one slice file; the reviewer sees the change with its true neighbors. | The split PR itself is a mechanical move (reviewed once); all *subsequent* feature PRs are small. |
| **Onboarding** | Filename = responsibility (`lease_parties.go`, `ledger_posting_expense.go`). | Nothing to learn beyond the naming convention. |
| **Premature-boundary risk** (the original's §7 sub-context carve-up) | **Avoided entirely** — no boundary is drawn. | Same package, same struct: there is no seam to guess wrong, and no cross-package port to build/rip out if the guess was wrong. |

The last row is the heart of the counter-proposal's disagreement with the original §7. Splitting *files*
delivers issues 1–4's relief **now, at zero architectural risk**, whereas splitting into *sub-contexts*
(`financial/ledger`, `financial/invoicing`, …) commits to internal boundaries that Alt-B has not yet
settled — and a wrong boundary is expensive to undo (built-then-ripped ports).

### 2.3 The compounding payoff: it makes a future sub-context split *cheap and evidence-based*

File-decomposition is not a dead end that forecloses the original's vision — it is the **de-risking
first half of it**. After the split:

- The real cohesion seams are now **visible in the file list**, discovered empirically (which methods
  clustered, which helpers they share) rather than guessed up front.
- If a cluster later earns its own sub-context (distinct release cadence, ownership, or scaling — the
  §13 bar), promotion is a mechanical `git mv` of *already-cohesive files* into a sub-package plus one
  round of import updates — not a from-scratch untangling of a 2,500-line file.
- Between-cluster calls that would become cross-package are already visible as
  same-struct method calls, so the port surface a promotion needs is enumerable before you commit.

So the sequence is: **split files (WS C, cheap, now) → observe the seams → promote only proven seams
(WS H+, later, if ever).** The original's end-state remains reachable; this just refuses to pay for it
before the evidence exists.

### 2.4 Technique & conventions

- **One receiver, many files.** e.g. `LeaseService` methods spread across `lease_service.go`
  (construction + shared helpers), `lease_lifecycle.go`, `lease_query.go`, `lease_parties.go`, …
- **Naming:** `<aggregate>_<responsibility>.go`. The base `<aggregate>_service.go` keeps the struct
  definition, constructor, `With*/Set*` wiring, and small shared unexported helpers.
- **Unexported helpers** move to the slice that uses them; a helper shared by ≥2 slices stays in the
  base file (or a `<aggregate>_internal.go`).
- **Tests move with their code:** `lease_lifecycle_test.go` beside `lease_lifecycle.go`.
- **Guard (ship first):** a `TestServiceFileSizeOnlyShrinks` in `internal/architecture/` seeded with a
  `file_size_baseline.txt` of every `*.go` over ~1,200 lines; new files over the threshold, or growth
  of a baselined file, fails CI. Same shrink-only ratchet as the GORM baseline.

### 2.5 Per-file decomposition (grounded in current method inventories)

#### `rental/lease_service.go` (2,533 → ~6 files)
Method clusters observed:

| New file | Methods (from current inventory) |
|---|---|
| `lease_service.go` (keep) | struct, constructor, `SetOutboxStore`/`SetTenantRepo`/`With*` (~10 wiring), shared helpers |
| `lease_crud.go` | `CreateLease`, `GetLease`, `GetLeaseByNumber`, `UpdateLease`, `PatchLease` |
| `lease_lifecycle.go` | `LinkRenterAndActivate`, `SignLease`, `ActivateLease`, `TerminateLease`, `CancelLease`, `RenewLease`, `GetAvailableTransitions`, `TransitionLease`, `BulkUpdateStatus` |
| `lease_query.go` | `ListLeases`, `ListLeasesWithFilters`, `GetActiveLeases`, `GetLeasesByUnit`, `GetExpiringLeases`, `SearchLeases` |
| `lease_parties.go` | `AddLeaseParty`, `GetLeaseParties`, `UpdateLeaseParty`, `RemoveLeaseParty` |
| `lease_schedule.go` | `PreviewPaymentSchedule`, `GetLeasePaymentSummary`, `ValidateLease` |

Each file lands ~250–500 lines. `lease_lifecycle.go` is the natural first sub-context candidate later
(it *is* the lease state machine), but it stays a file for now.

#### `financial/ledger_service.go` (2,048 → ~6 files) — **after WS0 Alt-B collapse**
Method clusters observed:

| New file | Methods |
|---|---|
| `ledger_service.go` (keep) | struct, constructor, `WithTxManager`/`With*PgxWriter` wiring, shared helpers (`applyReverseBalances`, `lockVoidAccount`, …) |
| `ledger_posting_renter.go` | `PostChargeToRenter`, `PostPaymentToRenter`, `PostRentPaymentDoubleEntry`, `PostRentCollectionSplit` |
| `ledger_posting_owner.go` | `PostChargeToOwner`, `PostPaymentToOwner` |
| `ledger_posting_expense.go` | `PostExpenseAccrual`, `PostExpensePayment`, `PostExpenseVoid`, `mirrorEntriesForVoid` |
| `ledger_posting_batch.go` | `PostBatchRenterEntries`, `PostBatchOwnerEntries` |
| `ledger_reads.go` | `GetAccountLedger`, `GetAccountLedgerByDateRange`, `ListEntries`, `GetTransactionEntries`, `GetUnbalancedTransactions`, `GetLatestEntryForAccount` |

**Sequencing note:** do this *after* WS0. Today each posting method has a `*AltB`/`*Legacy` twin
(`postChargeToRenterAltB`, `postExpensePaymentLegacy`, …); splitting first would carry the twins into
the new files and then require a second pass to collapse them. WS0 removes the twins → the split lands
clean, single-path methods.

#### `financial/invoice_service.go` (1,374 → ~4 files)

| New file | Methods |
|---|---|
| `invoice_service.go` (keep) | struct, constructor, `WithSQLCPilot`/`SetNumberer`/`SetTenantCountryReader`/`SetLedgerIntegration` |
| `invoice_write.go` | `CreateInvoice`, `UpdateInvoiceStatus`, `SendInvoice`, `MarkInvoicePaid`, `CancelInvoice`, `ProcessOverdueInvoices` |
| `invoice_render.go` | `PreviewInvoiceHTML`, `PreviewInvoiceDraftHTML`, `EnsureInvoicePDF` |
| `invoice_reads.go` | `GetInvoice`, `GetInvoiceByDocumentID`, `ListInvoices`, `GetInvoicesByClient`, `GetInvoicesByStatus`, `GetOverdueInvoices`, `GetInvoicesByRenter`, `GetInvoiceStats` |

#### `rental/payment_service.go` (1,748) & `financial/payment_service.go` (1,138)
Same treatment — split into `_collection`/`_matching`, `_schedule`/`_reminders`, `_query`, and the base
`_service.go`. Do a fresh method inventory at PR time (both have many unexported helpers); the cluster
boundaries are collection vs schedule vs query, mirroring the pattern above.

#### `financial/presentation/routes/financial_routes.go` (1,108 → per-sub-resource)
This is api-surface **R8**. Split the single 185-route file into `invoice_routes.go`,
`payment_routes.go`, `disbursement_routes.go`, `expense_routes.go`, `ledger_routes.go`, `webhook_routes.go`,
each exposing a `registerXRoutes(g *gin.RouterGroup, …)` called by a thin aggregator. Pure move; the
route table is identical (guard it with a before/after route-count assertion — see
[[feedback_router_regression]]).

#### Domain god-files (`rental/renter.go` 1,717, `rental/events.go` 1,553)
`events.go` splits trivially by aggregate (`lease_events.go`, `renter_payment_events.go`, …).
`renter.go` splits into `renter.go` (aggregate + invariants), `renter_pii.go` (encryption/PII helpers),
and `renter_activation.go` if those methods cluster — inventory at PR time.

### 2.6 Workstream C acceptance criteria (definition of done)

- No non-generated `*.go` in `internal/modules/**` exceeds the size threshold (~1,200 lines), enforced
  by the shrink-only `file_size_baseline.txt` ratchet.
- Every split PR is a **pure move**: `go build ./...` and the full test suite pass unchanged; the
  package's exported API diff is empty (verify with `go doc` or an API-diff check); route counts
  identical for `financial_routes` (per [[feedback_router_regression]]).
- No new package, interface, or import-path change introduced by any WS C PR (those are WS F/G/H).

---

## 3. The other workstreams (concise — see counter-proposal for rationale)

- **WS0 Alt-B cleanup** — collapse the ~20 `event_driven_ledger_*` dual paths to the (already-live)
  event-driven path, delete the flags + `*_alt_b.go` + inert `altBFlags` plumbing; keep the
  `20260519000001` schema and the `*_alt_b_test.go` behavioral assertions. Precondition for the
  financial god-file splits. ~6–9 PRs, low risk (deleting proven-dead code — all flags are already
  `true` in prod).
- **WS A Housekeeping** — delete 9 `.bak` files + deprecated `maintenance` `CanBe*`; rename `cmd/migrate`
  → `cmd/file-migrate`; **disable the loopback gRPC server** (see §4 for the exact steps — it is *not*
  a one-line flag flip today because `use_grpc_notify:true` + `grpc_traffic_percent:100` route live
  notification traffic through it).
- **WS B Coupling ratchet** — AST scan → `cross_module_baseline.txt` (the current 95 edges / 131
  domain-import sites); `TestCrossModuleCouplingOnlyShrinks` fails on any *new* cross-module `domain`
  import; sanctioned edges = another module's `events` package + adapters implementing a defined port.
- **WS D HTTP structure** — (1) collapse the double-tree modules (owner/rental/tenant/user) to one tree
  each + "exactly one HTTP tree per module" test (no 12-module rename); (2) **API-plane taxonomy**
  (public / portal / admin / ops / webhook) with per-plane router groups and an internal listener for
  ops/admin (api-surface §8, security S9); (3) **webhook plane** off the JWT path with provider
  signature verification (security S7); (4) **global rate limiting + auth lockout** (security S6).
  Items 2–4 are structural HTTP changes that belong with the tree work, not separate one-offs.
- **WS E `files` promotion** — move `documents/files` → `internal/modules/files`; consumers depend on the
  existing `StorageService` port; boundary test forbids re-nesting.
- **WS F hub read-ports** — provider-published narrow read-ports for `user`/`tenant`/`financial`/`rental`;
  consumer-owned ports for one-offs; burn down the WS B baseline opportunistically.
- **WS G per-module wiring** — `Deps`/`Module` per module (prefer `google/wire` at 95-edge scale);
  shrink `bootstrap/modules/*` (`financial.go` is 105 KB). After WS C + F.
- **WS H `identity` grouping** — `auth`+`user`+`tenant` code-only, bundled with the `/me`
  `SelfServiceContext` chokepoint (security S5) + Casbin cutover (security S4); DB schemas untouched.
- **WS I Transport** — see §4.

---

## 4. Workstream I — Transport: retire loopback gRPC now, ConnectRPC later

The decision recorded in [`security.md`](./analysis/security.md) S1 and `critical-analysis.md` C7/S3 is settled:
**the in-process loopback gRPC server is retired, not completed.** ConnectRPC-at-the-edge is the
forward transport. This plan treats that as two clearly separated phases.

### 4.1 Grounded current state (measured)

- `internal/grpc/` is **82 `.go` files** across `server`, `bridge`, `client`, `services`,
  `interceptors`, `middleware`, `metrics`, `generated` (31 files), plus `test`. There are **18
  `.proto`** definitions and a `bridge/` with HTTP↔gRPC **fallback** (auth, notification, property,
  listing).
- Committed `feature_flags.json`: `grpc_server_enabled: true`, `grpc_traffic_percent: 100`,
  **`use_grpc_notify: true`** (others false). So notifications **currently run through the in-process
  gRPC path in prod**, while `server.go:133,141` leave the auth interceptor TODO'd and `auth_server.go`
  token validation returns empty user/roles. This is the S1 exposure — and it means the server is *in
  use*, not merely *listening*.

### 4.2 Phase I-a — disable safely (P0, part of WS A)

Not a pure one-line flip, because of `use_grpc_notify`. Order:
1. Flip **`use_grpc_notify: false`** first and confirm notifications serve via the existing HTTP/direct
   fallback (`enable_fallback` is already true) — verify on the populated dev DB, then staging.
2. Then set **`grpc_server_enabled: false`** so nothing binds `:9090`.
3. Assert in every environment's generated config (the prod `.env` is GHA-generated —
   [[feedback_dynamic_env_pattern]]) that both stay off. Add a startup guard that refuses to start the
   gRPC listener unless an explicit opt-in is set, so it can't silently re-enable.

**Do NOT** invest in wiring the gRPC auth interceptor (S1/S3) — the server is being removed.

### 4.3 Phase I-b — retire the dead surface (WS I, after I-a soaks)

Once nothing routes through gRPC, delete the loopback server, bridges, client, interceptors, and
in-process wiring — ~82 files of surface removal (feeds C7's "reduce dead surface"). **Keep** the 18
`.proto` files + `buf` tooling (from CLAUDE.md's gRPC section): they are the reusable IDL for Connect.
Add this removal to the coupling/size ratchets so it can't regrow.

### 4.4 Phase I-c — ConnectRPC at the edge (LATER; assessment, not scheduled here)

ConnectRPC is a **separate future track** this reorg deliberately *enables* rather than includes. The
assessment — how the reorg pays for it:

- **Prerequisite: one HTTP contract.** ConnectRPC codegen wants a single, predictable request/response
  contract. api-surface R1–R3 (collapse the 3 response envelopes + the `Write*`/`Send*` split, add the
  error-code catalog) must land first, and WS D's plane taxonomy maps directly onto Connect service
  groupings (public / portal / admin / ops / webhook). **So WS D is a hard prerequisite for ConnectRPC.**
- **Prerequisite: ports as service seams.** A Connect handler at the edge should call **module
  application services / hub read-ports (WS F)**, never reach across into another module's `domain`.
  The ports built in WS F are, in effect, the internal RPC surface; ConnectRPC just puts a typed edge
  in front of them. **WS F makes each Connect service a thin adapter over an existing port.**
- **Prerequisite: one auth decision.** ConnectRPC auth is a **Connect interceptor sharing the Casbin
  decision** (security S1/S4). So the Casbin cutover (WS H track) must complete before ConnectRPC auth
  is wired — otherwise you reproduce the two-authz-systems problem at a new layer.
- **Per-module wiring (WS G)** gives each module a constructed `Module` whose surface a Connect service
  registers against — the composition root mounts REST and Connect side by side during migration.
- **Reuse, don't rebuild:** the 18 `.proto` + `buf` pipeline carry straight into `connect-go` codegen;
  only the server/bridge/interceptor *implementations* are new.

**Dependency summary for ConnectRPC:** `WS D (contract + planes)` + `WS F (ports)` + `WS G (module
wiring)` + `Casbin cutover` → *then* ConnectRPC-at-the-edge, edge-service by edge-service, REST kept as
fallback until each is proven. Nothing about ConnectRPC is on the critical path of this reorg; the
reorg is simply what makes it a series of thin adapters instead of a rewrite.

---

## 5. Security & correctness parallel track (not owned here; must not be blocked)

These items from [`security.md`](./analysis/security.md) / `critical-analysis.md` are **not structural** and are
therefore out of this plan's scope, but they are listed so the reconciliation (§0.1) is complete and so
the reorg is sequenced to neither block nor be blocked by them:

- **P0 security (ship first, ahead of any reorg WS):** audit payload masking is a no-op (S2); password
  floor `len<6` (S3); and the gRPC-off item (S1) — the last is the only one this plan co-owns (WS A/I).
- **P1 security:** Casbin scope enforcement + delete the hand-rolled authorizer (S4) — *intersects*
  WS H; `/me` `SelfServiceContext` chokepoint + delete the `user_id==owner_id` fallback (S5) —
  *intersects* WS H/WS D; rate limiting + lockout (S6) and the webhook plane (S7) — *folded into* WS D.
- **Performance (independent):** search is `ILIKE`, not FTS — add `tsvector`+GIN / `pg_trgm` (P1);
  ledger balance snapshots (P4); N+1 audit + pool sizing (P2/P3). None block the reorg; the god-file
  split (WS C) actually makes the search-repo and ledger-service perf work easier to land in isolation.
- **Schema/DB (independent, from [`analysis/database-schema.md`](./analysis/database-schema.md)):**
  separate the 335 KB seed migrations from DDL (R2 — reinforces WS A housekeeping); **retire the
  transitional dual columns after the Alt-B cutover (R8 — the direct DB-side companion to WS 0)**;
  index-coverage guardrails leading with `tenant_id` on RLS hot paths (R7, ties to keyset pagination).
- **Correctness spot-fixes (independent, do early):** realtime hub broadcast deadlock (§4 of
  critical-analysis); health-metric inaccuracies; maintenance USD-vs-XOF default + nil adapters.

**Adopt the catalogs' automated guards as part of the ratchet family (WS B-adjacent).** The two
inventories now in `analysis/` are authoritative and each proposes a CI guard that fits this plan's
enforcement-first philosophy exactly:
- [`analysis/security-definer-catalog.md`](./analysis/security-definer-catalog.md) §4 — a `pg_proc`
  test that fails if any `SECURITY DEFINER` function (the **24** cataloged) lacks a pinned
  `search_path`, and asserts the live set matches the catalog (so a new one can't be added silently).
- [`analysis/rls-catalog.md`](./analysis/rls-catalog.md) §5 — a coverage test that fails if any
  `tenant_id`-bearing table lacks RLS, plus an enabled-vs-forced check (the **151 enabled / 141 forced**
  posture, i.e. the ~10-table gap in S10). Generalize the rental module's existing `rls_bypass_lint_test.go`.

The only hard ordering constraint between the tracks: **finish the Casbin cutover before ConnectRPC
auth (I-c)**, and **land WS D's contract/plane work before ConnectRPC** — both captured in §4.4.

---

## 6. Risks & rollback

- **A "pure move" that isn't.** Mitigation: enforce the empty-API-diff + green-suite gate on every WS C
  PR; if a move accidentally changes a signature, CI (callers) breaks immediately.
- **Ratchet stalls** (WS B/C baselines never shrink). Mitigation: per-quarter "shrink N" target + the
  GORM-exit discipline of converting whatever file a feature PR already opens.
- **WS C on financial before WS0.** Mitigation: the WS-order table gates the financial god-file splits
  on Alt-B cleanup; the size ratchet can baseline those files (allowed to exist) until WS0 lands.
- **Disabling gRPC breaks notifications.** Because `use_grpc_notify:true`/`grpc_traffic_percent:100`
  route live notification traffic through the loopback server, flipping `grpc_server_enabled:false`
  without first flipping `use_grpc_notify:false` and verifying the HTTP fallback would drop
  notifications. Mitigation: the ordered Phase I-a steps (§4.2) — notify-off + fallback-verify first,
  then server-off — smoke-tested on the populated dev DB before staging ([[feedback_smoke_on_populated_db_not_testcontainer]]).
- **Rollback** is trivial for WS 0/A/C/D (pure code, revert the PR); WS E/F/G/H/I carry the usual
  import-churn risk and ship behind the migration gate.

---

## 7. Suggested first PRs

1. **Security P0s (own track, first)** — audit masking (S2) + password floor (S3) land ahead of reorg
   work; they're small and higher-severity than any structural change.
2. **WS A / Phase I-a** — flip `use_grpc_notify:false`, verify notification fallback, then
   `grpc_server_enabled:false` (closes the S1 exposure); plus `.bak` deletion + `cmd/migrate` rename.
3. **WS B** — coupling ratchet with the 95-edge baseline (stops new coupling on day one).
4. **WS C guard** — `file_size_baseline.txt` + `TestServiceFileSizeOnlyShrinks` seeded with today's
   offenders (stops new god-files; makes the split measurable).
5. **WS C first split** — `lease_service.go` → 6 files (highest line count, cleanest clusters, no Alt-B
   entanglement, so it proves the mechanical-move pattern with zero risk).
