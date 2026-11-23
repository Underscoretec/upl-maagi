# Owner Statements Unification — Decisions Log

**Date:** 2026-05-28
**Companion:** `implementation-plan.md`, `progress-tracker.md`

Captures answers to the open questions in `docs/proposals/agency/owner-statements-unification.md` §8. Anything still **OPEN** must be resolved before the relevant phase begins.

## Revision History

| Date       | Change |
|------------|--------|
| 2026-05-28 | Initial entry. Q1, Q3, Q4, Q5 answered by user. Q2 (pending-clearance) requires clarification — proposing conservative default below pending confirmation. |
| 2026-05-28 | Q2 confirmed by user: count when cleared + separate `ScheduledRecovery` memo line on the snapshot. Plan approved; Phase A dispatching. |
| 2026-05-28 | **Q2 upgraded** to per-tenant configurable `AttributionMode: clearance | deposit`, default `clearance`. Better long-term fit for a platform serving agencies with different accounting practices. SendMessage sent to the in-flight Phase A agent to widen the aggregator option. Tenant-settings storage + lookup deferred to Phase A.5 (post-Phase-A small follow-up; doesn't block B/C). |
| 2026-05-28 | **Correction:** SendMessage isn't available in this harness — in-flight Phase A agent cannot be amended mid-flight. Plan adjusted: Phase A ships with hard-coded clearance behaviour (matches today's accidental semantics — preserves exactly today's PDF output). Phase A.5 now does TWO additive things: (a) widens the aggregator to accept an `AttributionMode` option (zero-value → `clearance` preserves Phase A's behaviour for every caller), adds the `deposit` branch + 2 tests; (b) adds the tenant-settings column + lookup. Both pieces are independent; A.5 can split into two PRs if useful. Net: no behavioural regression; the configurable option lands one short PR later. |

---

## Q1 — Overpaid contribution

> For an `overpaid` payment, does "recovered" mean `AmountDue` (excess goes to renter credit) or `AmountPaid` (cash received in the period)?

**Decision: `AmountPaid` (full cash received).**

Rationale: some owners explicitly request the full remittance for the period in which cash physically arrived. The excess is still tracked separately on the renter account; reporting the gross cash on the owner statement is what they expect to see.

**Aggregator contract:** for `Overpaid` rows, `recovered = AmountPaid.Amount`. No clamping. The renter-credit side is owned by the renter account, not by the owner-statement aggregator.

**Status:** Already implemented in the Step 2 fix shipped 2026-05-28 (see `owner_statement_assembler.go:439-446`). The aggregator extracted in Phase A inherits this behaviour as-is.

## Q2 — Pending-clearance payments

> A cheque deposited in July with `ClearanceStatus = pending` clears in August. Does it count toward July (the recorded period) or August (the cleared period)?

**Decision (2026-05-28, revised twice same day):**
- **Behavioural target:** per-tenant configurable `AttributionMode: clearance | deposit`, default `clearance`. Pending cheques always surface as a separate `ScheduledRecovery` memo line on the snapshot regardless of mode.
- **Phase A** ships with hard-coded `clearance` behaviour only (the in-flight agent's contract — couldn't be amended; see Revision History 2026-05-28 entry 3).
- **Phase A.5** adds the configurability without changing default behaviour:
  - Widens the aggregator's `AggregateOptions` with `AttributionMode AttributionMode` field. Empty value (zero value) → treat as `clearance`. Every existing caller (Phase A's call sites in the assembler) keeps its current behaviour.
  - Adds the `deposit` branch in the per-payment gating loop: payment counts toward the period it was recorded (Phase A.5 picks `PaidDate` if non-nil else `DueDate`; documents the choice in a comment).
  - Adds 2 new tests: cleared-in-August-deposited-in-July case under both modes.
  - Adds a tenant-settings column: new migration with `app.current_tenant()` + `FORCE` RLS preserved (additive column on an existing RLS-enabled table — no policy change needed).
  - Adds the tenant-settings repo getter and wires it into B + C's aggregator call sites.
  - Admin-UI exposure of the setting: deferred, file as future backlog item.

Behavioural target is the same as v2 of this decision; only the rollout is split across Phase A + A.5.

**Sequencing:** A.5 runs in parallel with B/C after Phase A lands. B/C default to `clearance` (the zero value of `AttributionMode`) until A.5 wires the tenant-settings lookup — they don't need to wait for A.5 to ship.

**Rationale for default:**
- Matches Path B's accidental current behaviour (`Status == paid` filter implicitly excludes pending).
- Matches Path C's SQL behaviour.
- Cash-basis accounting aligns with what owners actually receive.
- The separate memo line means agencies don't lose visibility of in-flight money.

**Alternative (deposit-date attribution):** count cheques toward the period they were recorded, regardless of clearance. Simpler reconciliation for agencies that match against bank-statement dates. Trade-off: a July statement could "recover" a cheque that bounces in August, requiring supersede.

**Action:** confirm direction with user before Phase A. If the user picks the alternative, the aggregator gets a per-tenant config bit (`AttributionMode: clearance | deposit`) rather than baking one choice in.

## Q3 — Drop `owner_rental_incomes` rows entirely?

> Once the aggregator is the source of truth, can we stop persisting `OwnerRentalIncome` child rows?

**Decision: defer.**

Rationale: out of scope for the current unification work. The table stays as a cache-aside read path during Phases B + C. A separate effort can audit whether any consumer (FE, exports, reports) reads individual line items vs only the parent `OwnerStatement` scalars. Once that audit is done, the dropping decision can be made.

**Tracker:** add as a future backlog item after Phase D lands.

## Q4 — Disbursement-side numbers stay separate

> `CumulativeRemitted` and `OutstandingBalance` on `AnnualOwnerStatement` are "what has been paid out", not "what rent was recovered". Should the aggregator own them?

**Decision: no — keep them sourced from `owner_disbursements`.**

Rationale: the aggregator owns the **recovery** side of the ledger (cash in from renters). The disbursement side (cash out to owners) is a separate concern with its own state machine and audit trail. Conflating them in a single aggregator would couple two independent flows.

**Phase C contract:** `GetAnnualStatement` populates `CumulativeRemitted` / `OutstandingBalance` from their existing query path (`owner_disbursements` or wherever current code reads them). The aggregator's 12 calls produce the recovery columns only.

## Q5 — Owner-portal monthly view

> The proposal covers the annual portal view. Is there a monthly endpoint that needs unifying?

**Decision: out of scope for this work; track as future planning.**

User note: *"The monthly statement that the agency will create should be visible in the owner portal. A monthly view can provide a live update prior to the actual statement generation."*

Interpretation:
- **Phase 1 (existing scope):** an owner can view their **persisted** monthly `OwnerStatement` rows in the portal (a list view on the existing `owner_statements` table). No aggregator changes required — same persisted data path.
- **Phase 2 (future, out of scope):** a **live preview** monthly view in the portal — run the aggregator on demand for the current period, no DB write. This is where the aggregator extracted in Phase A naturally extends.

**Tracker:** add to "Out-of-scope follow-ups" in the implementation plan. Backlog item to file after Phase D: "Owner-portal monthly statement view — persisted list + live preview".

## Cross-cutting answers

### API guidelines compliance

All new or modified handlers MUST follow `CLAUDE-API-GUIDELINES.md`:
- `presentation.SendSuccessResponse` / `presentation.SendErrorResponseWithCode` (no direct `c.JSON`).
- Snake_case JSON tags on every struct that reaches the response wire.
- Tenant + user extraction per the §Handler Template.
- snake_case path segments, no action verbs in URLs.

This work doesn't anticipate new handlers, but if a phase needs one (e.g. an explicit "recompute statement" endpoint), the phase agent follows the template verbatim.

### RLS preservation

The aggregator reads the same tables via `database.GetDB(ctx, db)`. RLS policies on `rental.rent_payments`, `rental.leases`, `property.properties`, `owner.property_owners` are unchanged — the call site already runs in the tenant-scoped context established by the HTTP middleware (or by `RunInBackgroundRLSContext` for async paths).

If any phase introduces a new table or policy, the phase agent updates `docs/implementation/security/dynamic-credentials/rls-table-inventory.md` per project convention (`app.current_tenant()` helper + `FORCE`).

### i18n

No UI changes anticipated. If a phase surfaces a new label, both EN + FR must ship together. The aggregator's French month formatter is already in place from the Step 2 fix.

### Testing

Every phase runs `make test-unit` AND `make test-integration` before reporting completion. Pre-existing failures are documented and ignored; the bar is "no NEW failures introduced".
