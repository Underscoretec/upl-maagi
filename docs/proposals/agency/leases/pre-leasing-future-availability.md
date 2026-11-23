# Pre-Leasing on Currently-Rented Units — Proposal

**Date:** 2026-05-08
**Status:** Draft (no implementation; backlog item)
**Related:** Lease creation wizard property/unit filter (`has_active_engagement`, `has_available_unit`)

## Revision History

| Date | Change |
|------|--------|
| 2026-05-08 | Initial draft. Two alternatives: A1 (data-only — treat auto-renew leases as blocking until opt-out signal recorded) and A2 (add explicit non-renewal notice workflow + lease field). Recommendation: A2. |

---

## Problem

The lease wizard currently hides units that are not in `available` status, so a user who wants to **pre-lease** a unit (sign a future-dated lease while the current renter is still in place) cannot find the property in the dropdown. The backend's `CreateLease` already permits non-overlapping future-dated leases on the same unit (see `lease_service.go:380-398`), so this is purely a UX gap — but in practice the gap means pre-leasing is not usable.

This is a real-world need because:
- Agencies often line up the next renter before the current one moves out (reduces vacancy).
- Owners expect agencies to start marketing 30–90 days before lease end.
- Renewal negotiations happen weeks before `end_date`.

---

## Constraint That Breaks the Naive Approach

A first attempt would expose a `available_on=<date>` filter on `GET /properties` and include any unit whose existing leases don't overlap the requested period. **This breaks down for auto-renewing leases.**

Per `lease_terms.go:152`, `LeaseTerms.AutoRenewal` is a boolean. When `true`, the lease's literal `end_date` is *not* the real end date — the lease will keep extending unless someone records a non-renewal/opt-out signal (today emitted as the `LeaseAutoRenewalOptedOutEvent` domain event, but not persisted on the lease entity itself).

If we filter purely on literal `end_date` overlap:
- A unit with an auto-renewing lease ending 2026-08-01 would show as available for a 2026-09-01 start.
- The wizard would let the user pick it.
- `CreateLease` would let the lease through (the literal overlap check passes).
- The renewal would fire and now there are two overlapping active leases on the same unit.

**Auto-renewing leases are the common case** in this product, so the filter has to model renewal explicitly or the feature creates more bugs than it fixes.

---

## Proposed Solutions

### Option A1 — Conservative: treat auto-renew as indefinite unless opted out (data-only)

Extend the `available_on=<date>` filter so a unit qualifies if **for every active/draft/pending/renewed lease on it**, one of:

1. The lease's `end_date` is before the requested date, **AND** `lease_terms->>'auto_renewal' = 'false'`, **OR**
2. The lease has a recorded non-renewal opt-out (whatever signal we land on — see A2).

SQL sketch (added to the property list query, alongside `has_active_engagement`):

```sql
NOT EXISTS (
  SELECT 1 FROM rental.leases l
  WHERE l.unit_id = u.id
    AND l.tenant_id = u.tenant_id
    AND l.status IN ('active', 'draft', 'pending', 'renewed')
    AND tstzrange(l.start_date, l.end_date, '[]') && tstzrange(?::timestamptz, ?::timestamptz, '[]')
    AND (
      (l.lease_terms->>'auto_renewal')::boolean = true
      OR l.end_date >= ?  -- still blocking on literal date
    )
    -- pending: AND NOT EXISTS opt-out signal
)
```

**Pros:** No schema change. Honest about what we know — if a lease auto-renews and there's no opt-out, treat it as blocking forever.

**Cons:** Pre-leasing is *only* useful for non-auto-renew leases (rare in this codebase) until A2 lands. Effectively a partial feature.

---

### Option A2 — Add a non-renewal notice workflow (recommended)

Introduce an explicit "non-renewal notice" concept that the agency or renter can record on a lease. Once recorded, the lease is treated as ending on `end_date` for availability purposes.

#### Schema

Add to `rental.leases`:

| Column | Type | Notes |
|--------|------|-------|
| `non_renewal_notice_at` | `timestamptz NULL` | When the notice was filed |
| `non_renewal_notice_by` | `uuid NULL` | User who filed it (`users.id`) |
| `non_renewal_notice_party` | `varchar(20) NULL` | `agency`, `renter`, `owner` |
| `non_renewal_notice_reason` | `text NULL` | Optional free-text |

Or alternatively a new `notice_period` lease status (less normalized, but already gestures at by the existing event-only modeling).

#### Domain

- New method `Lease.RecordNonRenewalNotice(party, reason, by)` that requires `Status IN (active, renewed)` and `AutoRenewal == true`.
- Emit existing `LeaseAutoRenewalOptedOutEvent`.
- Block double-recording with a domain rule.

#### API

```
POST /api/v1/rental/leases/{id}/non-renewal-notice
DELETE /api/v1/rental/leases/{id}/non-renewal-notice  (rescind)
```

#### UI

- Lease detail page: a "Non-renewal notice" panel with the current state and "Record notice" / "Rescind" buttons (role-aware: agency manager, primary renter).
- Lease list filter: `notice_filed=true` to surface upcoming vacancies for marketing.
- The lease wizard's `available_on=<date>` filter now does what it says.

#### Filter

Same SQL as A1, but the OR clause becomes:

```sql
(l.lease_terms->>'auto_renewal')::boolean = true
AND l.non_renewal_notice_at IS NULL
```

Combined with the literal overlap check, the result is: a unit is available on date X iff every blocking lease has either ended by X (literally) or has had its renewal cancelled.

**Pros:**
- Models reality: most jurisdictions require a written notice period, so the data we capture matches the legal artifact.
- Pre-leasing becomes a clean flow: notice filed → unit shows as available from `end_date` → wizard surfaces it.
- Audit trail: who filed the notice, when, why.
- Useful beyond pre-leasing — owners can see "leases without renewal intent" reports, agencies can plan marketing windows.

**Cons:**
- Schema migration + new endpoints + new UI surface.
- Requires user education ("file a non-renewal notice before pre-leasing").

---

## Recommendation

Ship **A2**. The non-renewal notice is something we should be capturing for legal/audit reasons regardless, and the pre-leasing UX falls out as a side benefit. **A1** is acceptable as a transitional state if A2's UI is far off — the SQL is the same, only the data source differs (lease field vs. event log).

---

## Out of Scope

- Renewal negotiations / counter-offers (separate workflow).
- Automatic notice firing N days before `end_date` (could be added later as a scheduled task).
- Showing pre-leased units' future status in the property dashboard (separate UI work).

---

## Open Questions

1. Who is allowed to record a non-renewal notice? Agency only, or renter as well? (Probably both, with party recorded.)
2. Should the notice have a minimum-days-before-end-date constraint per jurisdiction? (Senegal lease law specifics needed.)
3. When a lease has a notice filed, should the renter portal show a banner / move-out checklist?
4. Does the wizard need a separate badge ("Pre-lease — current lease ends YYYY-MM-DD") so the agency knows what they're signing up for?
