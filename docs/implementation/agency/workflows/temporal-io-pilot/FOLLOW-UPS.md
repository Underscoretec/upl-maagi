# Temporal.io Pilot — Latent Bugs Surfaced by Phase 0

> **Status update 2026-06-17 — these have all shipped.** F1 (broader
> bulk-status sweep, including F4's three additional invariants) landed
> via main `45c4cfbf`. F2 via `336eaad2`. F5 (grandfather column +
> backfill, strategy 5c) via `a4a2c0a7` + tests at `027f9504`. F6 (PATCH
> lease replaces broken PUT) covered in `45c4cfbf` + hardening via
> `dcb2e075` / `eae9416f`. F7 (PATCH-on-action for lease lifecycle)
> backend in `45c4cfbf`, frontend in `5356dadd`. F8 (Unit.current_lease_id)
> via `4265734f`. F-AUDIT not separately tracked — F5's idempotent
> backfill stamps every existing-active lease that violates an invariant,
> so the audit-then-remediate two-step collapsed into one migration.
>
> The body below is preserved as historical context for the design
> decisions (the "why grandfather column over backfill or mass-
> deactivation" rationale stays relevant). The "Status — re-stated"
> section at the end is stale; treat F1/F2/F5/F6/F7/F8 as done.
>
> **Original framing (2026-06-07):**
>
> Re-classified 2026-06-07. These started as "follow-ups" while we worked
> the pilot. After a second test run hit a different invariant violation on
> the same lease (`signed` after `first_payment`), it's clear these are
> **real P1/P2 data-integrity bugs**, not backlog garnish. The pilot's gate
> path exposed them; they exist independently of Temporal.
>
> Recommended sequencing: F1 + F4 (forward-fix all four invariant skips at
> source) → F-AUDIT (find existing inconsistent leases) → F5 (backfill or
> remediation script) → F2 + F3 (UX/operator-recovery polish). F1 + F4 are
> blocking the pilot smoke test in dev; the rest can wait one PR.

---

## F1 — `BulkUpdateStatus` bypasses domain transitions for non-Active statuses

**Date surfaced:** 2026-06-07
**Severity:** P1 — silent state-machine bypass; data-integrity scope is the entire active-lease population that ever went through this endpoint
**File:** `internal/modules/rental/application/services/lease_service.go:1868` (`BulkUpdateStatus`)

**What was found**

Phase 0 fixed the Active case: when the bulk endpoint transitions a lease to
`active`, it now routes through `ActivateLease()` (gate + unit-occupied flip +
event publish). The fix in commit (TBD) covers ONLY the Active path. All other
target statuses (`cancelled`, `terminated`, `expired`, `pending`, `pending_renewal`,
etc.) still take the legacy direct-update path:

```go
lease.Status = req.Status   // raw assignment, no domain method called
lease.UpdatedBy = updatedBy
s.leaseRepo.Update(ctx, lease)
```

That bypasses:
- The corresponding `lease.Terminate(...)`, `lease.Cancel(...)`, etc. domain methods
- Their preconditions (e.g. `Terminate` rejects already-terminated leases; bulk
  raw-update succeeds anyway)
- Side effects on adjacent aggregates (unit status, KPI counters, etc.)
- Any domain events those transitions should emit

**Fix shape**

Route every target status through the appropriate domain transition:

```go
switch req.Status {
case rentalDomain.LeaseStatusActive:
    _, err = s.ActivateLease(ctx, leaseID, tenantID, updatedBy)
case rentalDomain.LeaseStatusTerminated:
    _, err = s.TerminateLease(ctx, leaseID, TerminateLeaseRequest{...}, tenantID, updatedBy)
case rentalDomain.LeaseStatusCancelled:
    _, err = s.CancelLease(ctx, leaseID, ..., tenantID, updatedBy)
// etc.
}
```

The `TerminateLease`/`CancelLease` signatures need additional fields (reason,
date) that the current `BulkUpdateStatusRequest` doesn't carry — either extend
the request shape, or restrict the bulk endpoint to a smaller set of valid
target statuses (active + cancelled, where cancelled doesn't need extras).

**Why now (not later)**

Every operator use of the bulk endpoint today creates a lease in a state the
domain model doesn't recognise. The lease shows up as `active` in the DB but
the unit is still `available`, the KPI counters are off, no events fired.
Forward-fix: this PR. Backfill of historical inconsistencies: separate
operation, probably a one-shot script that re-applies the correct transitions
for any lease whose state doesn't match its companion aggregates.

---

## F2 — Bulk endpoint returns HTTP 200 even when all items fail

**Date surfaced:** 2026-06-07
**Severity:** P3 — UX/observability
**File:** `internal/modules/rental/presentation/handlers/lease_handler.go:1856` (`BulkUpdateLeaseStatus`)

**What was found**

The handler always returns 200 OK regardless of per-item success/failure:

```go
response, err := h.leaseService.BulkUpdateStatus(...)
if err != nil {
    presentation.SendErrorResponse(c, http.StatusInternalServerError, ...)
    return
}
presentation.SendSuccessResponse(c, http.StatusOK, ...)
```

Real example from 2026-06-07 testing:

```json
{
  "success": true,                          ← misleading outer envelope
  "message": "Bulk status update completed",
  "data": {
    "results": [
      {
        "lease_id": "3e1114be-...",
        "success": false,                   ← actual outcome
        "error": "failed to activate: ... first payment is still pending"
      }
    ],
    "success_count": 0,
    "failure_count": 1
  }
}
```

Toasts in the UI (`Échec de la mise à jour de 1 bail(s)`) currently work
because the FE parses the per-item `success` field — but the HTTP layer is
lying to monitoring (200 = success in any reasonable dashboard).

**Fix shape**

Three response codes mapped to summary state:

| All items succeed | All items fail | Mixed |
|---|---|---|
| 200 OK | 400 Bad Request (with the same response body shape) | 207 Multi-Status |

Use `failure_count == 0 → 200`, `success_count == 0 → 400`, otherwise `207`.
Update the handler + Swagger annotations + frontend toast logic (the FE may
need to read HTTP status in addition to the per-item flags for the alert
banner level).

Same fix probably applies to other bulk endpoints elsewhere in the codebase —
worth a small audit of `BulkUpdate*` handlers as part of the same PR.

---

## F3 — No operator path to re-activate a lease whose first_payment status doesn't permit the gate

**Date surfaced:** 2026-06-07
**Severity:** P2 — operator can't recover state without raw SQL
**Files:** `lease_service.go:124` (`activateLeaseWithGate`), and the bulk handler from F1

**What was found**

After F1's fix, re-activating a lease via the bulk endpoint now goes through
`activateLeaseWithGate`, which requires `first_payment.Status ∈ {paid, overpaid}`.

But a real lease in the dev DB (lease `3e1114be-...`) has:
- `lease.status = active` (set by the OLD bulk path that bypassed the gate)
- `first_payment.status = pending` (never collected — was bypassed)

The user deactivates it (works — non-Active path is still raw). Then tries to
re-activate. The new gate-enforcing path rejects with
`ErrLeaseFirstPaymentNotCollected`. Operator has no UI path forward without
either:
- Manually recording a first payment (correct in principle, but operators may
  not have the payment data — the lease was originally activated without one)
- Direct SQL update to set `first_payment.status = paid` (data-mutation hack
  the team explicitly avoids)
- Direct SQL update on `lease.status` (re-introduces the bypass we just closed)

**Fix shape**

Three options ordered by soundness:

1. **Backfill missing first_payment records.** One-shot script that finds
   active leases whose first_payment.Status is pending and creates the
   corresponding payment artefact (or marks the lease as legacy-grandfathered
   in a new column `first_payment_required: bool` defaulting to true,
   set to false for pre-fix legacy leases).
2. **Operator override action** — a new explicit "activate without first
   payment" action gated on platform admin role, with audit logging. Adds
   complexity but matches the existing operator-rescue patterns elsewhere.
3. **Soften the gate for re-activation** — if the lease has ever been in
   `active` before (visible via a status_history table or by checking
   `updated_at > created_at` and current status is non-active), permit
   re-activation. Risky — masks legitimate gate failures.

Recommend option 1 as a one-time backfill + option 2 for future operator
recovery. F3 is unblocked by F1 (must land first).

---

## F4 — `BulkUpdateStatus` also skipped signing-gate, date-window, and status-transition checks

**Date surfaced:** 2026-06-07 (after F3 walk-around hit the next failure)
**Severity:** P1 — same root cause as F1, broader invariant set
**File:** `internal/modules/rental/domain/lease.go` (`Lease.Activate`)

**What was found**

When the pilot's gate-enforced path replaced the raw `lease.Status = active`
assignment, it surfaced THREE more checks that the bulk bypass had been
skipping all along:

```go
// internal/modules/rental/domain/lease.go (Activate method)
if l.SignedDate == nil {
    return fmt.Errorf("lease must be signed before activation")
}
if !l.Status.CanTransitionTo(LeaseStatusActive) {
    return ...  // can't activate a terminated/cancelled lease, etc.
}
now := time.Now()
if now.Before(l.StartDate) {
    return fmt.Errorf("cannot activate lease before start date")
}
if now.After(l.EndDate) {
    return fmt.Errorf("cannot activate expired lease")
}
```

Combined with F1's service-level first-payment gate, that's **four**
invariants the bulk endpoint was silently skipping. Every active lease that
ever went through this endpoint may violate any one of them. Real example
from 2026-06-07 dev test:

| Lease attribute | DB state | Should require |
|---|---|---|
| `status` | `active` (set via bypass) | sign + first-payment + date-window + transition |
| `signed_date` | `NULL` | non-null |
| `first_payment.status` | `pending` (then `paid` after option-A workaround) | `paid` / `overpaid` |
| Net | inconsistent on at least 2 axes | — |

**Fix shape**

Covered by F1's broader sweep — routing every status target through the
appropriate domain method makes all four checks fire naturally. No separate
code change needed once F1 is done correctly.

---

## F-AUDIT — Inventory query for inconsistent leases

**Date surfaced:** 2026-06-07
**Severity:** Diagnostic — must run before F5 can be scoped

Find every lease whose state violates one or more invariants. This query is
the input for F5's remediation script.

```sql
-- Run as maagi_user; respects RLS so tenant scope is JWT-bounded.
WITH first_payment_status AS (
  SELECT lease_id,
         tenant_id,
         status        AS fp_status,
         total_amount  AS fp_total_amount,
         paid_amount   AS fp_paid_amount
  FROM rental.rent_payments
  WHERE payment_kind = 'first_payment'
)
SELECT
  l.id                                                  AS lease_id,
  l.tenant_id,
  l.status                                              AS lease_status,
  l.signed_at,
  l.start_date,
  l.end_date,
  fp.fp_status,
  -- Per-invariant flags
  (l.signed_at IS NULL)                               AS missing_signed_at,
  (NOW() < l.start_date)                                AS active_before_start,
  (NOW() > l.end_date)                                  AS active_after_end,
  COALESCE(fp.fp_status NOT IN ('paid','overpaid'), TRUE) AS first_payment_not_collected
FROM rental.leases l
LEFT JOIN first_payment_status fp
  ON fp.lease_id = l.id
WHERE l.status = 'active'
  AND (
       l.signed_at IS NULL
    OR NOW() < l.start_date
    OR NOW() > l.end_date
    OR COALESCE(fp.fp_status NOT IN ('paid','overpaid'), TRUE)
  )
ORDER BY l.tenant_id, l.id;
```

### Dev audit results (run 2026-06-07 on local podman DB)

| Metric | Count | % of active |
|---|---:|---:|
| Total active leases | 952 | 100% |
| Missing `signed_at` | **951** | **99.9%** |
| First payment not collected | **942** | **98.9%** |
| Active after end date | 198 | 20.8% |
| Active before start date | 0 | 0% |
| **Any invariant violated** | **952** | **100%** |

**Every active lease in dev is in a state the domain model rejects.** The
bulk-status bypass wasn't a corner case — it was the primary activation path.
Worth running this same audit against prod before scoping F5; the dev counts
imply the prod population is likely also fully-invariant-violated, but
prod-specific data flows (imports, manual operator activations, etc.) may
differ.

Expected prod count: **run F-AUDIT against prod before sizing F5.**

Counts to capture in the F5 plan doc:
- Total inconsistent leases
- Breakdown by which invariant(s) violated
- Per-tenant distribution (single-tenant cleanup vs. fleet-wide)

---

## F5 — Backfill or remediate the inconsistent population

**Date surfaced:** 2026-06-07
**Severity:** P1 — blocked on F-AUDIT counts; cannot ship Temporal pilot to prod tenants with unresolved population
**Recommended strategy:** **5c — grandfather column** (decided 2026-06-07 after the practical-signing question — see "Why 5c" below)

### Recommended strategy: 5c — grandfather column

Add a single nullable timestamp column `lease.import_grandfathered_at` to
`rental.leases`. NULL means "this lease was created natively through the
proper sign + first-payment + activate flow." Non-NULL means "this lease was
created in a context where one or more invariants couldn't be enforced —
typically a legacy import, or pre-fix bulk-status activation." The activation
gate short-circuits for grandfathered leases.

**Why 5c (vs 5a or 5b)**

The practical-signing reality settles this. MAAGI's signing model is BYO —
the `/sign` endpoint just records a `signed_contract_url`; the signature
itself happens out-of-band (print/scan, DocuSign, etc.). Legacy imports from
prior PMS systems (Excel, older SaaS, paper records) typically don't have
digital signed contracts to attach. Same for first-payment records: legacy
agencies just have "this lease was already active and the renter has been
paying" — they can't reconstruct a digital first-payment row.

Strategy 5a (synthesise signed_at from created_at, fake a paid first_payment)
**lies about provenance** — three years later an auditor can't tell which
leases were truly signed and which were back-filled. 5b (mass-deactivate) is
operationally hostile — every imported lease becomes inactive overnight and
operators have to triage hundreds of "renters whose lease just stopped"
support tickets.

5c is honest: "we don't know this lease's pre-MAAGI history; it's
grandfathered." Native flow (UI lease creation → sign → record first-payment
→ activate) stays strict. Importers stamp the column at row creation. F5
remediation backfills `import_grandfathered_at = NOW()` for the existing
inconsistent population.

### Migration (Goose)

```sql
-- internal/infrastructure/database/migrations/<timestamp>_add_lease_grandfather_column.sql

-- +goose Up

ALTER TABLE rental.leases
  ADD COLUMN IF NOT EXISTS import_grandfathered_at TIMESTAMPTZ NULL;

COMMENT ON COLUMN rental.leases.import_grandfathered_at IS
  'Set when the lease entered MAAGI through a path that could not enforce '
  'the full activation invariant set (legacy import, pre-fix bulk-status '
  'bypass). NULL = lease went through the proper sign + first-payment + '
  'activate flow. Activation gate short-circuits when non-NULL.';

-- Partial index for the "needs operator attention" dashboard
CREATE INDEX IF NOT EXISTS idx_leases_grandfathered
  ON rental.leases(tenant_id, import_grandfathered_at)
  WHERE import_grandfathered_at IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS rental.idx_leases_grandfathered;
ALTER TABLE rental.leases DROP COLUMN IF EXISTS import_grandfathered_at;
```

**RLS:** inherits the existing `tenant_isolation` policy on `rental.leases` —
additive column only, no new RLS work.

### Code changes

1. **Domain — `internal/modules/rental/domain/lease.go`**

   Add field:
   ```go
   ImportGrandfatheredAt *time.Time `json:"import_grandfathered_at,omitempty"`
   ```

2. **Activation gate — `internal/modules/rental/application/services/lease_service.go:activateLeaseWithGate`**

   Short-circuit when grandfathered:
   ```go
   if lease.ImportGrandfatheredAt != nil {
       // Skip first-payment + signed-at checks. Date-window stays — that's
       // about whether the lease is *currently* valid, not how it was created.
       return lease.Activate(activatedBy)
   }
   // existing checks…
   ```

3. **Domain `Lease.Activate`** also short-circuits the `signed_at` check
   when grandfathered (same rationale).

4. **Importers — `internal/modules/import/infrastructure/processors/*.go`**

   Every place that bulk-inserts active leases stamps the column:
   ```go
   now := time.Now()
   lease.ImportGrandfatheredAt = &now
   ```

   Affects `LeaseImportProcessor`, `LeaseOnboardingImportProcessor`,
   `LegacyComboImportProcessor`. Native lease creation (`CreateLease`) leaves
   the field NULL — that's the audit signal.

5. **F5 backfill migration — one-shot UPDATE**

   ```sql
   -- internal/infrastructure/database/migrations/<timestamp>_grandfather_existing_active_leases.sql
   -- +goose Up
   -- Mark every currently-active lease that violates any invariant as
   -- grandfathered. NULL = clean / natively-created; non-NULL = legacy.
   -- Idempotent — only stamps rows that aren't already stamped.
   UPDATE rental.leases l
   SET import_grandfathered_at = NOW()
   WHERE l.status = 'active'
     AND l.import_grandfathered_at IS NULL
     AND (
       l.signed_at IS NULL
       OR NOW() < l.start_date
       OR NOW() > l.end_date
       OR NOT EXISTS (
         SELECT 1 FROM rental.rent_payments fp
         WHERE fp.lease_id = l.id
           AND fp.payment_kind = 'first_payment'
           AND fp.status IN ('paid','overpaid')
       )
     );

   -- +goose Down
   -- No down — grandfather marks are a one-way assertion. Removing them
   -- would put leases back into the invariant-violating state the gate
   -- now rejects, breaking re-activation.
   ```

### Operator visibility

Surface `import_grandfathered_at` in the lease detail view (frontend):

- Badge on the lease header: "📋 Legacy / Imported" when non-NULL
- Tooltip: "This lease was imported and may be missing signed contract or
  first-payment records. Activation gates are relaxed for legacy leases —
  add the missing data anytime to upgrade."
- Optional "Upgrade to fully-validated lease" action that clears
  `import_grandfathered_at` once the operator has filled in the signed
  contract URL + recorded the first payment manually. Goes through the
  full gate.

### Tradeoff (acknowledged)

The grandfather flag persists in the DB forever. You'll always have a
population of leases the audit can't fully vouch for. That's the honest
shape — the alternative (synthesise + lie) is worse for compliance.

### Per-invariant fallback strategies (for completeness)

If 5c is rejected in review, the other options:

**5a. Per-invariant backfill** — write the missing artefact (synthesise
signed_at from start_date, create a synthetic paid first_payment with a
"legacy_backfill" tag, etc.). Lies about provenance.

**5b. Mass de-activation** — flip all violating leases back to `pending`.
Operationally hostile.

---

## F8 — Unit ↔ Lease binding integrity (track CurrentLeaseID, sync on deactivation)

**Date surfaced:** 2026-06-07 (third invariant violation during the pilot smoke test)
**Severity:** P2 — silent state desync between `rental.leases` and `property.units`
**Files:**
- `internal/modules/property/domain/unit.go` (`MarkOccupied`, `Vacate`)
- `internal/modules/rental/application/services/lease_service.go` (deactivation paths)

**What was found**

The `property.units` table has no `current_lease_id` column. `MarkOccupied`
flips status to `rented` and emits a `UnitOccupiedEvent` carrying the
leaseID, but the leaseID isn't persisted on the unit row itself. So the
unit can know "I'm rented" but not "by whom."

Combined with: deactivation paths (bulk-status from active → pending, the
existing transition handlers when they flip a lease away from active)
**don't call `unit.Vacate()`**. Result: deactivating a lease leaves the
unit stuck in `rented` state. Re-activating the same lease then hits the
non-idempotent `MarkOccupied` guard and fails.

Surfaced 2026-06-07 in the pilot smoke test:
```
"failed to mark unit as occupied: cannot mark unit as occupied: current status is rented"
```

**Workaround landed in current branch** (NOT the real fix): `MarkOccupied`
is now idempotent for `rented → rented`. This unblocks the smoke test but
masks the real bug — a DIFFERENT lease trying to occupy an already-rented
unit also silently succeeds today. Acceptable trade-off without
`current_lease_id` to distinguish "same lease re-claiming" from "another
lease conflicting."

**Real fix shape**

1. **Schema:** add `current_lease_id UUID NULL REFERENCES rental.leases(id)`
   to `property.units`. Index it. (Goose migration.)
2. **Domain:** `MarkOccupied(leaseID, ...)` sets `CurrentLeaseID`; rejects
   if non-nil and != incoming leaseID. Truly idempotent when same lease.
3. **Domain:** `Vacate(...)` clears `CurrentLeaseID`.
4. **Service:** every lease deactivation path (cancel, terminate, the
   bulk-status non-active routes after F1's broader sweep) calls
   `unit.Vacate()` inside the same transaction as the status flip.
5. **Backfill:** one-shot migration sets `current_lease_id` from the
   most recent active lease on each rented unit. Same shape as F5.

Tracks well with F5's remediation work — both touch the same data layer
and benefit from being done in the same pass.

---

## F7 — Lease lifecycle endpoints should migrate to PATCH-on-action

**Date surfaced:** 2026-06-07
**Severity:** P2 — API guideline violation; same shape as the planned tenant-admin-actions migration
**Files:** `internal/modules/rental/presentation/routes/rental_routes.go:71-78` (5 action-verb POSTs)

**What was found**

The lease lifecycle is built from five action-verb POSTs:

```go
leases.POST("/:id/sign",      leaseHandler.SignLease)
leases.POST("/:id/activate",  leaseHandler.ActivateLease)
leases.POST("/:id/terminate", leaseHandler.TerminateLease)
leases.POST("/:id/cancel",    leaseHandler.CancelLease)
leases.POST("/:id/renew",     leaseHandler.RenewLease)
```

This violates `CLAUDE-API-GUIDELINES.md`'s no-action-verbs-in-URLs rule and
duplicates the exact pattern already targeted by the
[tenant-admin-actions migration plan](../../../proposals/api-simplification/patch-on-action-migration-tenant-admin-actions.md)
and the in-flight prospects+documents pilot. There's also already a unified
transition endpoint (`POST /:id/transition` at line 68) that takes
`{ "action": "..." }` — but it's POST too, and the per-action verb POSTs
weren't removed when it landed.

**Fix shape — converge on PATCH-on-action**

```
PATCH /api/v1/rental/leases/:id
Content-Type: application/json

{
  "action": "sign" | "activate" | "terminate" | "cancel" | "renew",
  // action-specific payload:
  "signed_contract_url": "..."      // sign
  "reason": "..."                   // terminate, cancel
  "termination_date": "..."         // terminate
  "new_end_date": "..."             // renew
  "new_monthly_rent": {...}         // renew
}
```

This **replaces** the current `POST /:id/transition` + `PATCH /:id` (F6 fix)
+ 5 action-verb POSTs with **one** dispatcher. Field-only updates (no
`action`) take the field-update path (PatchLease). With `action`, takes the
transition path (routes to SignLease / ActivateLease / etc.).

**Migration is a sibling planning doc** — fits the existing pattern:

- Planning doc: [docs/proposals/api-simplification/patch-on-action-migration-lease-lifecycle.md](../../../proposals/api-simplification/patch-on-action-migration-lease-lifecycle.md) (created with this entry)
- Phases mirror the tenant-admin-actions migration: dispatcher → FE migration → deprecation headers → sunset
- Deprecation cadence: 60 days, same as B17

**Why this matters for the pilot**

The Workflow Starter Consumer's deterministic workflow IDs already work
regardless of which endpoint triggered activation — `lease-activation:<id>`
is the same whether activation came from POST /activate, POST /bulk/status,
or PATCH /:id { action: "activate" }. So F7 doesn't block the pilot, but
shipping the pilot AND immediately reorganising the endpoints below it is a
churn-y reviewer experience. Worth grouping F7 into the same hardening
epic as F1 broader sweep so the lease module's API shape settles in one
coordinated change.

---

## F6 — `PUT /rental/leases/:id` silently drops most fields, blocking "edit lease" UI

**Date surfaced:** 2026-06-07 (while trying option-3 workaround for F4)
**Severity:** P1 — lease editing in the UI appears to work (200 OK) but most edits don't persist
**File:** `internal/modules/rental/application/services/lease_service.go:237` (`UpdateLeaseRequest`)

**What was found**

`UpdateLeaseRequest` accepts only 5 fields:
```go
Status, LeaseTerms, RentalConditions, ContractURL, Settings
```

The FE's "edit lease" page sends ~18 fields including `startDate`, `endDate`,
`rentAmount`, `securityDeposit`, `propertyId`, `unitId`, `renterId`,
`paymentDay`, `type`, `sendPortalInvite`. The handler binds → service applies
→ none of those 13 fields are read or written. Response shows the unchanged
DB values, which looks like "successful no-op" to the operator.

Compounding bug: FE sends **camelCase** (`startDate`), the struct tags are
**snake_case** (`start_date`). Even if a field existed in the request struct,
Gin's binder wouldn't match. So adding `StartDate *time.Time \`json:"start_date"\``
wouldn't help — would still drop because the FE key is `startDate`.

Real example from 2026-06-07 testing:
- Request: `{ "startDate": "2026-06-07", ... }`
- Response: `{ "start_date": "2026-06-14T00:00:00Z", ... }` (unchanged from DB)
- Operator concludes "date didn't take effect" — actually nothing took effect.

**Fix shape — three options**

### 6a. Make PUT actually do PUT (replace-the-resource semantics)

Extend `UpdateLeaseRequest` to cover every field the FE sends. Fix FE↔BE
casing mismatch (either FE switches to snake_case or backend accepts both via
custom JSON unmarshaler). Domain validations fire on the full diff.

Heaviest; preserves REST semantics. Risk: PUT means "replace" so omitting a
field implies "clear it" — operators rarely send the full prior state, so this
makes PUT genuinely dangerous unless the FE always sends the full lease.

### 6b. Rename PUT → PATCH, add the missing fields properly

PATCH semantics ("only update fields present"). All fields become optional
pointer types. Operator can send `{ "startDate": "..." }` alone to change just
the date. Fits the project convention. Keeps existing call sites that send the
5 currently-supported fields working without changes.

Requires FE migration to snake_case OR a JSON unmarshaler that accepts both.

### 6c. Add a new `PATCH /rental/leases/:id` alongside existing PUT, deprecate PUT

Same as 6b but coexists with PUT during the migration window. Matches the
deprecation pattern from `patch-on-action-migration-prospects-documents.md`
and the in-flight tenant-admin-actions migration. No big-bang FE change
required; FE migrates per surface as it touches them.

**Recommendation: 6c**, paired with the FE casing fix (FE switches to
snake_case to match CLAUDE-API-GUIDELINES standard). Lowest risk, highest
forward compat.

**Relationship to F-AUDIT**

F6 partially explains how the inconsistent population in F-AUDIT got there:
operators trying to fix dates/rent/etc. via the UI thought they were editing
the lease but the BE was no-op'ing. Combined with the bulk-status bypass (F1),
the practical effect is "operators can edit lease status but nothing else,
and status changes skip all gates." That's the data-integrity story in one
sentence.

---

## Status — re-stated

**Blocking the pilot (must land before any tenant enablement):**
- F1 (narrow Active fix) ✓ shipped in current branch
- F4 (the three other invariants) — naturally covered by F1's broader sweep
- F-AUDIT — ran 2026-06-07 in dev; **952/952 active leases violate ≥1 invariant**. Run against prod next.

**P1 — blocking fleet-wide enablement:**
- F1 broader sweep (covers F4) — non-Active transitions also bypass gates
- F5 — remediation via grandfather column (5c, decided 2026-06-07)
- F6 — UpdateLease drops most fields; operators can't actually edit lease data

**P2-P3 quality-of-life / pattern alignment:**
- F2 (bulk endpoint HTTP status code)
- F3 (operator-override path for legitimate re-activation)
- F7 (lease action-verb POSTs → PATCH-on-action) — see sibling planning doc

**Honest path forward**

Given the dev audit (100% violation rate), the pilot **cannot ship even to
KCRA** until F1's broader sweep + F5's remediation + F6's fix all land. The
workflow code is correct — the activation gate is correct — but they exist on
top of a data layer that's never honoured those invariants. Activating
Temporal workflows on a fleet that's 100% inconsistent is asking for
unrecoverable workflow failures on every lease that didn't go through the
proper path historically.

Recommended sequence:
1. **Pilot code lands as-is** behind `TEMPORAL_ENABLED=false` everywhere
   (no tenant has the flag on). Code is correct; it just doesn't fire.
2. **F1 broader sweep + F6 fix** in the same PR — closes the bypass surface.
3. **F-AUDIT run against prod**, counts captured, F5 strategy chosen.
4. **F5 executes** — backfill, mass-deactivate, or grandfather. Audit re-runs
   to confirm 0 violations.
5. **THEN flip `temporal_enabled=true` for KCRA.**

Steps 2–4 are a separate epic from the Temporal pilot itself but gate it.
