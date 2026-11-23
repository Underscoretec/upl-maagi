# Account status model & owner lifecycle — design note

> Status semantics for the account-per-role ledger: how **relationship lifecycle** and
> **accounting state** are (today) conflated, what the owner/renter/engagement state machines
> actually are, and a proposed target model that separates the two axes and derives the owner
> lifecycle from the engagement portfolio.

## Revision history

| Date | Version | Change |
|------------|---------|--------|
| 2026-10-07 | 1.0 | Initial draft. Captures as-is state machines (engagement, owner account, owner record, renter), the 92-vs-91 drift root cause, and a proposed two-axis target model. |
| 2026-10-08 | 1.1 | **Decisions locked (§8).** Adopt the four-state owner lifecycle (`draft/active/dormant/inactive`) as a **projection** of the engagement portfolio; `dormant` **freezes** the account; **split** `owner_accounts.status` into `lifecycle` + `account_state` columns **up front** (a migration); surface `lease.status` as the renter lifecycle chip (no renter schema change). §7/§9 updated accordingly; this is now a **committed plan**. |

---

## 1. Purpose & scope

The KCRA re-import surfaced a question that looks like a UI bug ("why 92 active owners on the
dashboard but 91 on the ledger?") but is really a **modelling** question: *what does "active" mean
for an owner, who owns that truth, and how does it relate to the money we hold on their behalf?*

This note:
- frames the ledger from a **business** perspective so the status model serves real decisions (§2),
- documents the **current** state machines and how they link (§3–§5),
- explains the **drift** we observed (§6),
- proposes a **target model** that separates lifecycle from accounting and derives owner lifecycle
  from engagements (§7),
- lists the **decisions** we need to make before any code (§8).

Out of scope: the Model B trust-accounting leg rework (see
[model-b-trust-accounting-implementation-plan.md](./model-b-trust-accounting-implementation-plan.md));
this note is about *status semantics*, which Model B assumes but does not define.

---

## 2. Business framing — what the ledger is *for*

The agency ledger is a **trust-accounting** system: the agency continuously holds and moves *other
people's money* — renters' rent, owners' payouts, security deposits. The status model exists to
answer **operational** questions, and it should be judged by whether it answers them cleanly:

| Business question | Who/what it concerns | What it needs from "status" |
|---|---|---|
| Is our trust position correct? | agency | agency cash = Σ owner payables + Σ deposits held + Σ other (Model B invariant) |
| **Can I pay this owner?** | owner | relationship live **and** a positive balance **and** not frozen **and** payout details present |
| Do we still owe a *former* owner a final payout? | owner | relationship ended **but** balance still > 0 |
| Is this renter delinquent, and how badly? | renter | in-arrears **and** amount **and** days overdue |
| Is this tenancy still live? | renter/lease | lease active vs terminated |
| Is this a new client being onboarded, or a churned one? | owner | brand-new (no mandate yet) vs wound-down |

**The critical insight:** several of these are *two independent questions* — a **relationship/lifecycle**
question ("is this party still a client?") and an **accounting** question ("what is the money state?").
A single `status` field cannot answer both without losing information. The clearest proof is a real
business case we **cannot currently represent**:

> An owner terminates their mandate, but the agency still owes them one final payout.
> The relationship is **closed**, yet the account is **pending_payout**.

Today `closed` and `pending_payout` are *mutually exclusive values of the same field* on
`owner_accounts`, so this state is unrepresentable — you must choose one and lose the other. That is a
business gap, not just a tidiness concern.

---

## 3. The core problem — one field, two questions

| Aggregate | `status` field encodes… | Lifecycle lives… |
|---|---|---|
| **Renter account** | **accounting only** — `current, in_arrears, settling, awaiting_payment, awaiting_refund, in_collections, settled, written_off` | on **`lease.status`** (active / terminated) — a *separate* field |
| **Owner account** | **mixed** — lifecycle (`active, suspended, closed`) **and** payout accounting (`pending_payout, payout_processing, overpaid`) in one field | partly here, partly on `owner.owners.status`, partly implied by engagements |

So the two aggregates are **asymmetric**. Renters keep lifecycle (lease) separate from money
(ledger); owners jam both into `owner_account.status` **and** additionally carry a second lifecycle
flag on the owner record. That is why owners can drift three ways and renters (so far) do not.

---

## 4. Current state machines (as-is)

### 4.1 Engagement — the mandate (`engagement.engagements.status`)

The engagement is the **management mandate** (rental / tax / sales) for one owner + property. It is
the closest thing to a contract, and therefore the natural source of truth for "is this owner being
served?".

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> active
    draft --> closed
    active --> paused
    active --> closed
    paused --> active
    paused --> closed
    closed --> [*]
```

States: `draft, active, paused, closed` (closed is terminal). `IsActive()` is true **only** in
`active` — a `paused` engagement is *not* active.

### 4.2 Owner account — the money position (`financial.owner_accounts.status`)

```mermaid
stateDiagram-v2
    [*] --> active
    active --> pending_payout
    active --> overpaid
    active --> suspended
    active --> closed
    pending_payout --> payout_processing
    pending_payout --> active
    pending_payout --> suspended
    payout_processing --> active
    payout_processing --> overpaid
    overpaid --> active
    suspended --> active
    suspended --> closed
    closed --> [*]
```

- Created as **`active`** unconditionally (`NewOwnerAccount`).
- **Mixed axes** (the problem): `active / suspended / closed` are *lifecycle*; `pending_payout /
  payout_processing / overpaid` are *payout accounting*.
- `closed` is terminal via the normal path; reopen is allowed only through a dedicated `Reopen` method
  used by the import reconciliation sweep.

### 4.3 Owner record — the relationship flag (`owner.owners.status`)

Binary free-text: **`active` / `inactive`**. Toggled by `Activate()` / `Deactivate()` (emit
`owner.status_changed`). **No state machine, no `draft`/`pending`, no validation.** Defaults to
`active` on creation — including at import, regardless of whether any engagement exists.
`CanReceivePayments()` = `IsActive()` **and** `IsVerified()`.

### 4.4 Renter account + lease

- `renter_account.status` = accounting state (above). `settling` explicitly means *"lease terminated,
  settlement in progress"*; `settled` = *terminated and reconciled*. So termination is encoded
  **implicitly** through the money state.
- `lease.status` = the authoritative lifecycle: **`active` / `terminated`**. For KCRA this maps
  cleanly: `active` lease → `current`/`in_arrears`; `terminated` lease → `settled`.

### 4.5 Runtime linkage — engagement → owner account

| Event | Handler | Effect on owner **account** | Effect on owner **record** |
|---|---|---|---|
| `engagement.closed` | `EngagementClosedFinancialHandler` | **suspends** (freezes new postings); if balance ≠ 0 → `pending_payout` | — none — |
| `engagement.closed` | `EngagementTerminatedOwnerAccountHandler` | finalises: `== 0` → **closed**, `> 0` → **pending_payout**, `< 0` → **overpaid** | — none — |
| `engagement.paused` | **none in financial** | — nothing — | — nothing — |
| `engagement.activated` | **none in financial** | — nothing — (account already active from creation) | — nothing — |

**Two gaps fall straight out of this table:**
1. **The owner *record* status is never driven by engagements at runtime.** Nothing flips
   `owner.owners.status` to `inactive` when the last mandate ends. It is only ever changed by an
   explicit manual `Deactivate()` or the import default.
2. **Pause is invisible to the ledger.** If every engagement is paused, no handler fires: the account
   stays `active`, the owner record stays `active`, yet the owner has **no active engagement**.

---

## 5. The observed drift (92 vs 91)

| Source | Definition | Count |
|---|---|---|
| Dashboard "active owners" | `owner.owners.status = 'active'` | **92** |
| Owner Trust Ledgers tab | `owner_accounts.status = 'active'` | **91** |
| Owners with ≥1 active engagement | ground truth | **91** |

The **account** status is a faithful projection of engagement activity (91 active ↔ active
engagement; 23 closed ↔ no active engagement). The **record** status is not — it was defaulted to
`active` and never reconciled. Exactly **one** owner drifts:

> **SCI Cotes D'Or** (owner code **P-68JZB**, a *company*; manager Dattie Jean-Louis) — 0 engagements,
> 0 properties, 0 balance. Account correctly `closed`; record stuck at `active` → inflates the
> dashboard to 92.

Root cause: `owner.owners.status` and `owner_account.status` are set by **different rules** and only
the latter is engagement-aware.

---

## 6. Design questions raised

1. **Draft state for owners without an engagement — or is `inactive` enough?**
2. **What happens when all engagements are paused?**
3. Should the owner **lifecycle** be a stored field at all, or a **projection** of engagements?
4. How do we keep the dashboard and the ledger from disagreeing again?

---

## 7. Proposed target model

### 7.1 Separate the two axes — everywhere

Model **two orthogonal statuses** on each party, mirroring how renters already split lease vs ledger:

| Axis | Question it answers | Owner | Renter |
|---|---|---|---|
| **Relationship lifecycle** | Is this party still a client? | derived from the **engagement portfolio** | derived from **`lease.status`** |
| **Account / accounting** | What is the money state? | balance + payout workflow (`in good standing / pending_payout / payout_processing / overpaid`) + `suspended`(frozen) | `current / in_arrears / settled / written_off …` |

This makes "relationship ended **but** we still owe a final payout" representable (lifecycle =
`closed`, account = `pending_payout`) — the §2 business case.

### 7.2 Owner lifecycle as a **projection** of engagements (single source of truth)

Rather than a second hand-maintained flag, derive the owner relationship lifecycle from the owner's
engagements. Proposed derivation (highest-precedence rule wins):

| Owner has… | Lifecycle |
|---|---|
| ≥1 **active** engagement | **active** |
| no active, but ≥1 **paused** engagement | **dormant** |
| only **draft** engagement(s), or **no** engagement yet | **draft** (onboarding / prospective) |
| engagements exist but **all closed** (or manually deactivated) | **inactive** |

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> active : first engagement activated
    active --> dormant : all active engagements paused
    dormant --> active : an engagement resumed
    active --> inactive : last engagement closed
    dormant --> inactive : last engagement closed
    draft --> inactive : manual deactivate / abandoned onboarding
    inactive --> active : a new engagement activated
```

**Answering the questions directly:**
- **(Q1) Draft vs inactive — introduce `draft`.** A brand-new owner mid-onboarding (no mandate yet, or
  only a `draft` engagement — note the engagement machine *already* starts in `draft`) is
  business-distinct from a churned owner. Collapsing both into `inactive` loses onboarding visibility
  and would mislabel SCI Cotes D'Or as "churned" when it may simply be "never completed". `draft` maps
  one-to-one onto the engagement's own `draft`. *(If we want the smallest change, `active/inactive`
  can ship first and `draft`/`dormant` follow — but the recommendation is to model them.)*
- **(Q2) All engagements paused → `dormant`,** not `inactive` and not `active`. Pause is temporary
  (owner travelling, property off-market); the mandate is intact but no money should move. The
  **account** should be **frozen** (no new postings) while `dormant`, but **not closed** — closing
  implies the relationship ended. This also closes the current blind spot where pause is invisible to
  the ledger.

### 7.3 Reconciliation — event-driven forward, self-healing on import

- **Forward (runtime):** add financial/owner handlers for `engagement.activated` and
  `engagement.paused` (today only `engagement.closed` is handled), so the owner lifecycle projection
  updates as mandates change. Owner creation defaults to **`draft`**, not `active`.
- **Backfill (import):** a `PostProcess` reconciliation pass sets each owner's lifecycle from its
  engagement portfolio using the §7.2 table — idempotent, so a re-import self-heals existing drift
  (flips SCI Cotes D'Or to `draft`/`inactive`). This matches the "prefer re-import / self-healing over
  one-off backfill scripts" convention.
- **Single source of truth:** the dashboard KPI and the ledger tab both read the **projected
  lifecycle**, so 92-vs-91 cannot recur.
- **Secondary fix:** stamp `closed_at` when an account closes (currently `NULL` on all 23 "closed"
  accounts, so closure is not auditable).

### 7.4 UI — two chips, consistent across tabs

Each row shows a **lifecycle** chip and an **accounting** chip:
- Renter: `Active / Terminated` (lease) + `Current / In Arrears / Settled …` (ledger).
- Owner: `Draft / Active / Dormant / Inactive` (relationship) + `In good standing / Pending payout /
  Overpaid / Frozen` (account).

This is also the clean home for the **badges** requested on the Renter and Owner ledger tabs.

---

## 8. Decisions (locked 2026-10-08)

| # | Decision | Resolution |
|---|---|---|
| 1 | Owner lifecycle states | **Four states** — `draft / active / dormant / inactive` (§7.2). |
| 2 | Projection vs stored | **Projection** — owner lifecycle is computed from the engagement portfolio, not a hand-maintained flag. |
| 3 | `dormant` account behaviour | **Freeze** — no new postings while dormant, but the account stays open (not closed). |
| 4 | Owner enum split | **Yes, split** `owner_accounts.status` into an accounting axis + a lifecycle axis. |
| 5 | Renter symmetry | **Yes** — surface `lease.status` as the renter lifecycle chip (no renter schema change); the renter status enum stays as-is. |
| 6 | Scope of first cut | **Do the enum split up front** (not deferred). |

### 8.1 Reconciling "projection" (#2) with "split into columns" (#4/#6)

These combine as follows — stated explicitly so execution is unambiguous:

- **`owner_accounts.account_state`** — a new **stored** column, migrated from today's *accounting* status
  values (`pending_payout / payout_processing / overpaid`), plus a **`frozen`** value for the dormant
  freeze (#3) and `closed` for a wound-down account. This is the "split" (#4) and it lands **up front**
  (#6).
- **`lifecycle`** (`draft / active / dormant / inactive`) — **not** a hand-synced stored column. It is a
  **projection** (#2) computed from the owner's engagement portfolio, exposed as a **computed column in
  the owner read view / read model** (so it is still a "column" to consumers, but always derived — no
  event-sync drift possible). The dashboard and the ledger tab both read this projection → the
  92-vs-91 drift cannot recur.
- `owner.owners.status` is **superseded** as a source of truth by the projection; reads switch to the
  projection. (Keep the physical column for now as a cache / back-compat; deprecate later.)

---

## 9. Committed plan & execution order

With §8 locked, the plan is no longer "phase it / defer the migration" — the **enum split is first**.

1. **Schema (up front).** Migration: add `owner_accounts.account_state` (stored accounting axis,
   incl. `frozen`); backfill it from the current `status`; add the owner **lifecycle read view/model**
   that projects `draft/active/dormant/inactive` from the engagement portfolio (§7.2 table). Stamp
   `closed_at` on close. *(Decisions #2, #3, #4, #6.)*
2. **Domain.** Introduce the two-axis owner model: `OwnerAccountState` (accounting) + a derived
   `OwnerLifecycle` (projection). `dormant → frozen` blocks new postings (#3). Owner creation starts
   `draft` (#1).
3. **Reconciliation + single source of truth.** Import `PostProcess` + runtime handlers
   (`engagement.activated` / `engagement.paused`, extending the existing `engagement.closed` path) keep
   the projection correct; dashboard + ledger both read it (kills the drift).
4. **UI — two chips.** Renter: `lease.status` lifecycle chip (#5) + existing financial chip. Owner:
   projected lifecycle chip + `account_state` chip (§7.4) — the originally requested badges.
5. **SWAD refresh** to document the two-axis model once in place.

This supersedes the S1–S4 ordering in the roadmap's status-model track (which deferred the enum split);
the tracker is updated to match.
