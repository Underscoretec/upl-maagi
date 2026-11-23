# MAAGI Backend — Codebase Reorganization: Counter-Proposal

A response to [`codebase-reorganization.md`](./codebase-reorganization.md), grounded in the same
findings ([critical-analysis.md](./analysis/critical-analysis.md), [api-surface.md](./analysis/api-surface.md)) plus a
fresh measurement pass over the current tree (2026-09-26). It **agrees with the diagnosis** and the
end-state vision, but **disagrees on strategy, sequencing, and the cost/benefit of the two most
expensive steps**. The short version: the original prescribes a phase-gated refactor toward
architectural purity; this proposes a **ratchet-first, selectively-pure** path that mirrors the
GORM-exit playbook this team has already executed successfully.

## Revision History

| Date | Change |
|------|--------|
| 2026-09-27 | Added §3.D **Transport / ConnectRPC** position + sequencing step 10: retire the loopback gRPC now (verified active auth-bypass — `ValidateToken` returns `Valid:true`); ConnectRPC assessed as a viable but **deferred, edge-only, conditional** route gated on WS D (contract+planes) + WS F (ports) + WS G (wiring) + Casbin cutover, with an honest ROI caveat (single-edge monolith; frontend cost). Grounded in a code-verification pass of the security findings. |
| 2026-09-26 | Initial counter-proposal. Adds a measurement pass (95 cross-module edges / 232 sites / 131 domain-imports; HTTP-convention majority; god-file sizes), three substantive disagreements (uniform ports, HTTP rename, sub-context split), and a ratchet-first strategy modelled on the GORM exit. |

---

## 1. Where this agrees with the original (not re-litigated)

These are correct and should proceed as written — no counter needed:

- **Stay a modular monolith; enforce modularity rather than split into services** (§1, §13).
- **Housekeeping** — delete 9 `.bak` files, deprecated `CanBe*` validators, rename `cmd/migrate`,
  retire the loopback gRPC server (§11 + critical-analysis C5/C6/S3). *Confirmed: 9 `.bak` files
  present.* Do these this week; they need no debate.
- **Boundary-enforcement tests in `internal/architecture`** (§10) — the single most valuable idea in
  the document. This counter-proposal promotes it from "phase 1" to **the organizing principle**
  (see §4).
- **Per-module `Deps`/`Module` wiring to shrink `bootstrap/modules/*`** (§6). *Confirmed:
  `financial.go` is 105 KB, plus `financial_invoice_adapters.go` 24 KB and `first_invoice_wiring.go`
  17 KB — ~147 KB of hand-wiring for one module.* This is high-ROI and lower-risk than the original
  implies; keep it, with a caveat in §5 below.
- **Promote `documents/files` → top-level `files`** (§8). It is a self-contained DDD module behind a
  `StorageService` port; the move is mechanical and the ownership fix is real.
- **Do NOT merge the `auth`/`user_management`/`tenant` DB schemas** (§9). Correct and important.
- **Do NOT start the structural reorg while Alt-B / GORM→sqlc / Casbin are in flight** (§12). This is
  the most important sentence in the original — and this counter-proposal elevates it to the thesis.

---

## 2. Ground-truth corrections (measured, not estimated)

The original's numbers are directionally right but off in ways that change the strategy. Measured on
the current tree (non-test files):

| Claim in original | Measured reality | Why it matters |
|---|---|---|
| financial "73 domain files, ~113 service dirs" | **49 domain files, 53 top-level service files** | Sprawl is real but ~30% smaller than stated; the pain is **concentration in god-files**, not file count. |
| rental "~50 domain files, ~54 service dirs" | **27 domain files, 27 service files** | Same: overstated count, understated concentration. |
| (implicit) the coupling problem is "financial imports other modules' domain" (P-2) | **95 distinct cross-module edges, 232 import sites, 131 importing another module's `domain`** | The problem is an order of magnitude larger and system-wide — and financial is mostly a **victim** (36 inbound sites) not a **culprit** (~10 outbound domain sites). |
| `interfaces/http` is "already used by" 7 modules → make it the standard (§4) | `presentation/` is the **majority (12 modules)**; `interfaces/http` is **9**; `api/` is 2 | The original standardizes on the **minority** convention, maximizing churn (12 moves vs 9). |
| god-files exist | **lease_service.go 101 KB, ledger_service.go 86 KB, payment_service.go 71 KB, invoice_service.go 51 KB** | The god-files, not the directory shape, are what actually hurts a reader. |

**The most important correction: cross-module coupling is a *hub* problem, not a *financial* problem.**
The most-imported surfaces are `user/domain` (26 sites), `rental/domain` (20), `financial/application`
(19), `property/domain` (18), `financial/domain` (17), `tenant/domain` (16). A handful of hubs are
read by everyone. That single fact reshapes the right fix (see §3.A).

---

## 3. The three substantive disagreements

### 3.A — §5 "consumer-defined ports & adapters for every synchronous cross-module read" is the wrong *default*

**The original calls this "the important one." It is also the most expensive, highest-risk, and
lowest-marginal-value part of the plan when applied uniformly.**

The rule as written — *every* cross-module read becomes a consumer-owned port in
`application/interfaces` + an adapter in `infrastructure/adapters` + a consumer-owned DTO — implies,
at today's scale:

- ~**95 ports** + ~**95 adapters** + **~95 DTO families with hand-written mapping** to eliminate
  131 domain-import sites, when only **15 adapter files exist today**. That is a multi-quarter effort
  whose output is mostly **indirection and DTO duplication**, not behavior.
- **N-consumer duplication on hub surfaces.** "Current user / tenant config / an invoice's status"
  are each read by 5–13 modules. Consumer-owned ports mean *each* consumer re-declares a near-identical
  port + DTO + mapping for the same underlying data. That is the opposite of DRY, and every hub schema
  change now ripples through N adapters.

The original explicitly rejects a provider-published `contract/` package as "foreign." That is a fair
critique of a *god-contract* that dumps a provider's whole surface. But the conclusion — *therefore
every consumer owns every port* — overcorrects. The right answer is **two tools, chosen by fan-in**:

1. **Hub surfaces (high fan-in): a narrow, provider-published read-port.** Where ≥3 modules read the
   same slice of a hub (`user` identity, `tenant` config, `financial` invoice/ledger reads,
   `rental` lease reads), the **provider** publishes one deliberately narrow read interface (e.g.
   `user/application/interfaces.IdentityReader`, `tenant/.../TenantConfigReader`) with a
   provider-owned read DTO. Consumers depend on that one interface. This is *not* a god-contract — it
   is a curated, minimal driving surface, and it is what the original already blesses for events. One
   port, one DTO, one mapping site — versus N.
2. **One-off edges (low fan-in): consumer-owned port + adapter**, exactly as the original describes.
   This is the right idiom precisely when a single consumer needs an idiosyncratic slice.

**And critically — do not hand-convert 131 sites. Ratchet them.** (See §4.) Freeze the 95 edges as a
baseline that can only shrink; forbid *new* `domain` imports immediately; let existing edges migrate
opportunistically when a file is already being touched (the GORM-exit model). This converts a
big-bang refactor into background attrition with a hard floor.

> **Net:** keep ports & adapters, but (a) provider-published narrow read-ports for hubs, consumer-owned
> for one-offs; (b) never a from-scratch 95-edge conversion — a directional ratchet that shrinks the
> baseline per-PR. This delivers *enforced boundaries* (the actual goal) far sooner than *pure
> boundaries* (the original's goal).

### 3.B — §4 HTTP-layer rename: standardize on the majority, and only *dedup* the real bug

Two problems with picking `interfaces/http`:

1. **It is the minority convention (9 modules) — `presentation/` is the majority (12).** Standardizing
   on `interfaces/http` means renaming 12 modules; standardizing on `presentation/` means renaming 9.
   The api-surface doc itself lists both as acceptable (R4: "recommend `interfaces/http` … **or**
   `presentation/`"). If we rename at all, pick the one that moves fewer files.
2. **The actual defect is narrower than "inconsistent naming."** The real bug is the **three modules
   with two HTTP trees at once** — `owner` (`presentation` + `interfaces/http`), `rental`
   (`presentation` + `api`), `tenant`/`user` (`presentation` + `interfaces/http`). *That* is what makes
   "where are the endpoints?" unanswerable. Deduping those 3–4 modules is high-value and low-churn.

**Counter-recommendation:** (1) **Dedup the double-tree modules now** — collapse each to a single tree
(fold `rental/api` and the stray `owner/interfaces/http` into their primary tree). (2) Treat the
*global* rename as **optional cosmetic churn**, and if done, standardize on **`presentation/`** (fewer
moves) — or better, **don't**: a boundary test that asserts "exactly one HTTP tree per module" buys
95% of the clarity without touching 12 modules' import paths. Naming uniformity across 20 modules is a
readability nicety, not a coupling fix; spend the churn budget on §3.A instead.

### 3.C — §7 split of `financial`/`rental` into sub-contexts is premature; split the *files*, not the *boundaries*

The original (rightly) rates this "Higher" risk and sequences it last. This counter goes further:
**most of the benefit comes from breaking up the god-files, and that needs no new architectural
boundary at all.**

- The measured pain is `lease_service.go` (101 KB), `ledger_service.go` (86 KB), `payment_service.go`
  (71 KB) — single files with enormous blast radius. **Extracting cohesive slices into smaller files /
  unexported sub-packages inside the existing module** delivers the "smaller change footprint" the
  original wants, with a pure-mechanical, compiler-checked refactor and **zero new internal ports**.
- Inventing `financial/ledger`, `financial/invoicing`, `financial/payments`, … *now* means guessing
  the internal sub-boundaries **before** Alt-B settles which feeder owns what. If the guess is wrong,
  you have carved internal ports across a seam that then moves — the most expensive kind of rework.
- Sub-contexts also multiply the §3.A cost: each internal seam wants its own ports.

**Counter-recommendation:** replace §7 with a **file-decomposition pass** (split god-files by cohesive
responsibility into the *same* package or unexported sub-packages; add a per-file size guard test, e.g.
"no service file > ~1,500 lines"). Only promote a slice to a real sub-context **after** it has
demonstrably stabilized (Alt-B done, its dependencies already expressed as ports) *and* it earns a
distinct release/scaling reason. For most slices, that day never needs to come.

> **Independent corroboration.** [`../bounded-contexts/bounded-contexts-review-and-applicability.md`](../bounded-contexts/bounded-contexts-review-and-applicability.md)
> — a **pre-existing, independent** review (from 2026-08, predating this reorg; it lives in its own
> folder, not among this reorg's inputs) of an external greenfield DDD context-map (Portfolio→Engagement→
> Leasing→Billing→Payments→Ledger) — reaches the *same* conclusion from the domain-modelling side: "**adopt the concepts
> incrementally within the existing module structure (the strangler approach) — do NOT do a big-bang
> bounded-context reorg**," and specifically "treat **Billing as a subsystem within `financial`**, not a
> new top-level module." That is exactly this section's position (split files/sub-packages now; promote a
> top-level context only when it earns it), arrived at independently — which strengthens the case against
> the original §7's up-front sub-context carve-up.

### 3.D — Transport: retire the loopback gRPC now; treat ConnectRPC as a deferred *edge* bet, not a reorg deliverable

The security review settles gRPC's fate: the in-process loopback server is **retired, not completed**,
and ConnectRPC-at-the-edge is the stated forward transport. Two positions:

**(1) Retire the loopback gRPC now — it is an active liability, not dormant.** Verified in code:
`grpc_server_enabled:true` + `grpc_traffic_percent:100` + `use_grpc_notify:true` mean notifications
route through it *today*, while `server.go` leaves the auth interceptor `// TODO` in both chains and
`auth_server.go:ValidateToken` returns **`Valid: true`** with a nil user — an actual auth bypass on a
listening socket. Disable it (notify-off + fallback-verify → server-off), then delete the ~82-file
server/bridge/client surface; **keep** the 18 `.proto` + `buf` pipeline as reusable IDL. This is pure
surface reduction and belongs in the housekeeping wave.

**(2) ConnectRPC is viable, but as a *late, edge-only, incremental* migration — not part of this reorg,
and gated on the reorg's own outputs.** Assessment:

- **Why it's attractive.** Unlike raw gRPC (why the loopback failed for browsers), ConnectRPC serves
  gRPC, gRPC-Web, **and** plain HTTP/JSON on one endpoint — so it can sit beside REST and be adopted
  route-by-route with no proxy. The `.proto` IDL + `buf` already exist; typed codegen would eliminate
  the api-surface consistency defects (3 response envelopes, optional error codes) *by construction*.
- **Why it must be sequenced last, and depends on the reorg.** ConnectRPC is a *transport* migration; if
  started now it becomes the **5th simultaneous migration** — the exact anti-pattern
  `critical-analysis.md` names as the #1 risk. It also depends on reorg outputs:
  - **WS D** (one response contract R1–R3 + the plane taxonomy) — Connect services map onto the planes;
    codegen needs the unified contract first. **Hard prerequisite.**
  - **WS F** (hub read-ports) — a Connect handler at the edge should call a module's ports, never reach
    into another module's `domain`; the ports *are* the service seams. **Hard prerequisite.**
  - **WS G** (per-module `Module` wiring) — gives each module a surface a Connect service registers
    against; the composition root mounts REST + Connect side by side during migration.
  - **Casbin cutover (security S4)** — Connect auth is one interceptor sharing the Casbin decision;
    starting before the cutover reproduces the two-authz-systems problem at a new layer. **Hard prerequisite.**
- **Honest ROI caveat — is it worth it at all?** For a *single-edge modular monolith*, ConnectRPC's
  concrete wins (typed contracts, codegen, streaming) are real but modest, and most of the
  *consistency* win is also reachable via response-contract unification (R1–R3) + generated OpenAPI
  (R7) at far lower cost — and those are prerequisites regardless. ConnectRPC's decisive payoff arrives
  only when there are **real service boundaries** to type (the §13 extraction candidates: `files`,
  realtime, OCR) or a genuine **browser-streaming** need. There is also a non-trivial **frontend cost**:
  the Vue app consumes REST/JSON today, so adoption means connect-web clients or living in Connect's
  JSON mode — a frontend workstream this backend-focused reorg does not budget.

**Verdict:** *Retire the loopback gRPC now (housekeeping). Adopt ConnectRPC only after the migrations +
WS D/F/G + Casbin land, and only when a concrete driver appears (service extraction or streaming);
until then capture 80% of the benefit via R1–R3 + generated OpenAPI.* It is a viable route — but a
deferred, conditional one, entered at the edge incrementally, never as a big-bang transport swap.

---

## 4. The reframed strategy: ratchet-first, modelled on the GORM exit

The original is a **phase-gated refactor**: do phase 3 (ports), then phase 4 (wiring), then phase 5
(splits). The risk is that phases 3 and 5 are large, and they compete for exactly the engineers who
must first finish Alt-B/sqlc/Casbin (the critical-analysis's own #1 risk).

**This team already owns a proven alternative in this repo: the GORM-exit ratchet.** It worked because
it was *enforcement-first and incremental*:

- a **baseline file** (`internal/architecture/gorm_infra_baseline.txt`) enumerating every offending
  importer;
- a **shrink-only test** (`TestInfraGormFootprintOnlyShrinks`) that fails CI if the count grows;
- **per-PR attrition** — each feature PR that touches a file also converts it, and the baseline is
  edited down. No big-bang branch, no feature freeze, no multi-quarter refactor PR.

Apply the identical machinery to coupling:

- **`cross_module_baseline.txt`** — the 95 edges (or 131 domain-import sites), generated by the same
  AST scan the §10 boundary test would use.
- **`TestCrossModuleCouplingOnlyShrinks`** — new `domain`-import edges fail CI immediately (stops the
  bleeding on day one); the existing 95 can only shrink.
- **Sanctioned edges** encoded as allowlist: another module's `events` package, and adapters
  satisfying a published/consumer port. Everything else counts against the baseline.

This inverts the original's ordering in the way that matters: **enforcement is cheap and immediate;
cleanup is expensive and can be amortized.** You get the guarantee ("coupling cannot get worse") in
one PR, and you never need a coordinated refactor sprint. It also composes cleanly with the ongoing
migrations instead of competing with them.

---

## 5. One caveat on §6 (per-module wiring): do it, but expect the adapter-ordering tax

The `Deps`/`Module` decomposition is worth doing and mostly mechanical. Two grounded cautions:

- **Ordering fragility moves, it doesn't vanish.** The original notes financial's `OwnerCommission`
  adapter needs owner's repo built first. With 95 edges, the composition root has a real build-order
  DAG. Recommend generating the wiring with **`google/wire`** (compile-time provider graph) rather than
  a hand-written root — the original mentions it as optional; at 95 edges it is closer to necessary,
  and it makes a missing/mis-ordered dependency a *compile* error rather than a nil-panic at boot.
- **Do wiring decomposition *after* the ratchet is in place**, so that as you move construction into
  `module.go` you are moving code whose cross-module edges are already frozen/typed — otherwise the
  wiring move and the coupling cleanup thrash the same files twice.

---

## 6. Revised sequencing

Ordered by (value ÷ risk), enforcement-first, migration-aware:

| # | Work | vs original | Risk | Payoff |
|---|---|---|---|---|
| 0 | Housekeeping: delete `.bak`, rename `cmd/migrate`, **disable + retire the loopback gRPC** (notify-off + fallback-verify → server-off → delete ~82 files, keep `.proto`) | = §11 + §3.D | Trivial→Low | Immediate; removes an **active auth-bypass** listener (S1) |
| 1 | **Coupling ratchet**: AST scan → `cross_module_baseline.txt` + shrink-only test; **new** `domain` imports fail CI | Promotes §10 to first-class; adds GORM-style baseline | Low | *Coupling can no longer get worse* — the whole guarantee, in one PR |
| 2 | Dedup the **double-tree** HTTP modules (owner/rental/tenant/user); add "one HTTP tree per module" test | Narrower than §4 | Low | Kills the real "where are the endpoints?" bug without 12-module churn |
| 3 | Split the **god-files** (`lease_service`, `ledger_service`, `payment_service`, …) in place; add file-size guard | Replaces §7 | Low, mechanical | 80% of the sprawl relief at 20% of the risk; no premature sub-boundaries |
| 4 | Promote `documents/files` → `files` | = §8 | Low, mechanical | Removes false ownership |
| 5 | **Finish the in-flight migrations** (Alt-B, GORM→sqlc, Casbin) and delete legacy paths | = §12 gate | Medium | Removes the dual-path tax — the #1 manageability risk |
| 6 | Provider-published read-ports for **hubs** (`user`,`tenant`,`financial`,`rental`); consumer ports for one-offs; ratchet the baseline down opportunistically | Modifies §5 | Medium (amortized) | Real, enforced boundaries — without a 95-edge big bang |
| 7 | Per-module `Deps`/`Module` wiring (prefer `google/wire`); shrink `bootstrap/*` | = §6 | Medium | Reviewable, typed wiring |
| 8 | `identity` grouping (`auth`+`user`+`tenant`, code only) — **bundled with** the `/me` resolver + Casbin cutover, not as standalone rename churn | = §9, re-timed | Low–medium | Matches real coupling; earns its churn by enabling `/me`+authz |
| 9 | Sub-context promotion — **only** for a slice that has stabilized and earns a distinct cadence | Demotes §7 to conditional | Higher | Rarely needed; do lazily or never |
| 10 | **ConnectRPC at the edge** — deferred/conditional; needs steps 2 (contract+planes), 6 (ports), 7 (wiring) + Casbin cutover (§3.D) | New (transport) | Larger; frontend cost | Only when a concrete driver appears (service extraction / streaming); else R1–R3 + OpenAPI suffice |

Steps 0–4 are safe to run *concurrently with* the in-flight migrations (they don't touch the dual
paths). Steps 6–10 wait behind step 5, exactly as the original insists — and step 10 (ConnectRPC) waits
behind 2, 6, 7 and the Casbin cutover, entered incrementally at the edge, never as a big-bang swap.

---

## 7. What to explicitly NOT do

- **Do not attempt a from-scratch 95-edge ports-&-adapters conversion.** Ratchet it.
- **Do not rename 12 modules' HTTP trees for uniformity.** Dedup the 3–4 double-tree modules; enforce
  "one tree per module"; leave the majority name alone.
- **Do not carve `financial`/`rental` into sub-contexts before Alt-B lands.** Split files, not
  boundaries.
- **Do not merge DB schemas** (the original agrees).
- **Do not start steps 6–9 while dual code paths are live.**

---

## 8. Honest risks of *this* counter-proposal

Intellectual honesty about where the original might be right and this might be wrong:

- **A ratchet can stall.** GORM-exit only finished because there was sustained will to chip at it.
  A coupling baseline that never shrinks is just documented debt with a CI gate. Mitigation: pair the
  ratchet with a per-quarter "shrink N edges" target, and convert edges whenever a file is already
  open (the discipline that actually drained the GORM baseline).
- **Provider-published read-ports risk re-growing into god-contracts.** The original's fear is real.
  Mitigation: keep each read-port to the *measured* slice consumers use (the AST scan already tells us
  which methods are called), and let the boundary test forbid importing anything but the port.
- **File-splitting without sub-contexts leaves the module boundary coarse.** True — a 27-file `rental`
  domain in one package is still one package. But a coarse, *correct* boundary beats a fine,
  *guessed* one; promotion stays available once the seams are proven.
- **Deferring the identity grouping delays the `/me` resolver home.** Accepted; the trade is avoiding
  a standalone tree-wide rename that delivers little until the authz work lands anyway.

---

## 9. Bottom line

The original proposal's **diagnosis and end-state are right**; the disagreement is about **how to get
there without a refactor that competes with the migrations already in flight**. Concretely:

1. **Enforce before you clean** — a coupling ratchet (GORM-exit machinery, reused) freezes the 95
   edges on day one; that guarantee is 90% of the value and 5% of the cost of the full ports rewrite.
2. **Selective purity** — provider-published read-ports for the handful of hubs, consumer-owned ports
   for one-offs; never a uniform 95-edge conversion.
3. **Split files, not module boundaries** — the god-files are the measured pain; sub-contexts are a
   guess best deferred past Alt-B.
4. **Rename nothing you don't have to** — dedup the double-tree modules and enforce "one tree each";
   skip the 12-module cosmetic migration.

Same destination, sequenced so it never blocks — or is blocked by — the work that matters more.
