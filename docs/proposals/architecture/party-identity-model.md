# Party Identity Model — Decision Record

> **STATUS: DEFERRED (2026-09-29).** The Party universal master is **not being built now** —
> the transitional field duplication + the backfill/`LeaseParty`-repoint migration are not
> worth the cost/risk without a concrete driver. This document is retained as the **recorded
> future plan**. The security-motivated goal of WS-H — **portal per-party isolation** — is
> being delivered **without** the Party master, keyed on the existing role-profile ids
> (renter-profile id / owner id / vendor id); see
> [`authz/portal-party-isolation.md`](authz/portal-party-isolation.md). Revisit this master
> when cross-role dedup / unified KYC / a generic `LeaseParty.PartyID` becomes a real need.

How MAAGI would model a **Party** (the universal identity master for renters, owners, vendors,
and contractors), how it relates to **User** (the authentication account), and how a staged
rollout would avoid permanent field duplication. This is the design contract for a FUTURE
Party master (deferred — see status above).

## Revision History

| Date | Change |
|------|--------|
| 2026-09-28 | Initial decision record — Party vs User, shared-vs-role-specific field split, dedup policy, staged plan. Written to resolve the duplication + role-specific-fields concerns before 8a commit. |

---

## 1. Context / problem

Four aggregates independently model a person or organization, each with its **own copy** of
the same contact-identity fields (name, email, phone), free to drift:

- `rental.renters` (has `user_id`; type: individual/company/association/government)
- `owner.owners` (has `user_id`; type: individual/company/trust/partnership/joint_tenancy)
- `financial.vendors` (no `user_id`; `vendor_kind`; org-only)
- `maintenance.contractors` (no `user_id`; `business_type`; linked to a vendor only by shared UUID convention)

Two problems follow:
1. **Duplication / drift** — one real person who is both an owner and a renter has two
   identity records that can diverge; the same is true across any overlap.
2. **No shared identity** — there is no single "who is this party" record to hang portal
   access, KYC, dedup, or cross-role views on. `LeaseParty` references a concrete
   `renter_id`, not a generic party.

A related question: **Party vs User** — don't these overlap?

---

## 2. Decision: Party and User are distinct, linked 1—0..1

They model different things and must not be merged:

| | **User** (`user_management.users`) | **Party** (`party.parties`) |
|---|---|---|
| Answers | *Who can log in, and what may they do?* | *Who do we transact with / who holds this role?* |
| Owns | Login credentials, login email, roles/permissions, tenant membership | Domain contact identity: legal/display name, primary email, phone, individual-vs-org |
| Exists for | Anyone with an account — **including agency staff** | Renters/owners/vendors/contractors — **including those who never log in** |

- **Not every Party has a User.** Most renters/owners never log in; **vendors and
  contractors have no account at all** today.
- **Not every User is a Party.** Agency **staff** (agents, managers, admins) are Users but
  are not renters/owners/vendors.

**Relationship:** `party.parties.user_id` is **nullable** — a Party links to a User only
when it needs portal access (mirroring today's `renters.user_id` / `owners.user_id`).

### Source-of-truth contract (resolves the User↔Party overlap)
- **Party** owns the **domain contact identity** (name, email, phone) used for
  correspondence, billing, statements, KYC.
- **User** owns the **auth identity** (login email + credentials + roles).
- When a Party is linked to a User, the shared contact fields are kept consistent; **Party
  is canonical** for contact info, User's email is treated as login-only. (A future admin
  merge/sync tool enforces this; for now the link is set at invite/activation and updated
  through the Party.)

---

## 3. Decision: Party holds SHARED identity only; role tables keep role-specific data

Each role table becomes a **role-profile** referencing `party_id`. **No role loses any
field.** Only the fields that are the *same regardless of role* move to Party.

| Aggregate | Moves to `party.parties` (shared) | **Stays on the role table (role-specific)** |
|---|---|---|
| **Renter** | name, email, phone, coarse type (individual/org) | fine-grain `renter_type` (association/government), employment, references, rental history, verification status, budget, `renter_code`, renter status (upcoming/active/former) |
| **Owner** | name, email, phone, coarse type | fine-grain `owner_type` (**trust/partnership/joint_tenancy**), commission %, tax-management preference, payout/bank details, `owner_code`, `manager_name` |
| **Vendor** | display/legal name, email, phone (type = organization) | `vendor_kind`, `tax_id`, `bank_details`, `business_type`, vendor status |
| **Contractor** | company/contact name, email, phone | specialties, `license_number`, insurance, ratings, `business_type` |

**Coarse vs fine-grained type:** Party carries only `individual | organization`. The
fine-grained legal structures (owner's trust/partnership/joint_tenancy, renter's
association/government, vendor_kind) are **role-specific and stay on the role table**. This
directly answers "what about fields not in parties" — they are never forced into `parties`.

---

## 4. Dedup / uniqueness policy

`party.parties` enforces **one party per email per tenant**:
`UNIQUE (tenant_id, lower(email)) WHERE email IS NOT NULL AND email <> ''`.

- Owner + renter with the **same email** collapse to **one Party** (two role-profiles).
- Rows with **no email** get their own Party (no false merges).
- Backfill (8b) dedups on `lower(email)` per tenant; genuine collisions are resolved
  Party-first, then each role-profile points at the shared Party.

---

## 5. Duplication is transitional — the end state has LESS duplication than today

Today: four tables each duplicate name/email/phone (four drifting copies). Target: one copy
on Party. The staged rollout has a temporary dual-write window, then drops the duplicated
columns:

- **Transitional (8b–8c):** role tables gain `party_id`; writes go to **both** Party and the
  role table (dual-write) so nothing breaks while readers migrate.
- **Final (8d cleanup):** role tables **drop** name/email/phone; Party is the single source.

Net: duplication goes **down**, not up. The transitional overlap is bounded and removed by
the final step.

---

## 6. Staged plan (each slice shippable)

| Slice | Scope | Risk |
|---|---|---|
| **8a** | New `party` module + `party.parties` table (shared identity, nullable `user_id`, dedup unique index), RLS + `app_user` grants, sqlc/pgx. **Additive — nothing reads it.** | Low (additive) |
| **8b** | Nullable `party_id` on renter/owner/vendor/contractor + **backfill** (dedup on email) + **dual-write** on create/update. | Medium (backfill correctness on live data) |
| **8c** | Repoint `LeaseParty.RenterID → PartyID` (+ reads); Party becomes the lease party identity. | Medium/High (FK migration) |
| **8d** | Portal per-party isolation (JWT `party_type`/`party_id` binding + `RunInPartyTx` + RESTRICTIVE `portal_party_isolation` RLS, fail-closed + `portal:*` gates) **and** the cleanup that drops the now-duplicated identity columns from the role tables. | High (RLS + column drop) |

Companion: [`authz/portal-party-isolation.md`](authz/portal-party-isolation.md).

---

## 7. Open items / risks

- **Backfill dedup correctness (8b)** — merging real owner+renter overlaps on a live,
  populated tenant DB; validate on the populated dev DB before staging.
- **Vendor/Contractor portal linkage** — neither has a `user_id` today; a vendor portal
  (8d) needs that link established. Out of scope until 8d.
- **`rental.renters.user_id` oddity** — it has `DEFAULT gen_random_uuid()`; per-party RLS
  must key on `renters.id` / `invoices.client_id` (the renter-profile id), never this
  defaulted `user_id`.
- **Column-drop timing (8d)** — dropping identity columns from role tables is irreversible
  data movement; gate it behind a verification that all readers use Party first.
