# Unified "New Lease" — Frontend Design & Implementation

Design + build doc for the **frontend** of the unified New Lease workflow (the
UI slice of Phase 6 in [`IMPLEMENTATION-PROGRESS.md`](./IMPLEMENTATION-PROGRESS.md)).
The backend orchestrator already shipped in Phase 6b (PR #1069); this slice makes
the UI consume it and retires the standalone Add-Renter entry.

## Revision History

| Date | Change |
|------|--------|
| 2026-09-29 | Initial design. Scope: adopt the unified `POST /leases` (renter_id \| new_renter \| prospect_id), surface deposit custody, retire standalone Add-Renter as a primary entry. |

## 1. Background & current state

The backend `POST /api/v1/leases` was upgraded in place into a **unified
orchestrator**. Its `CreateLeaseRequest` accepts exactly one of three
mutually-exclusive party fields, plus deposit custody:

| Field | Mode | Notes |
|-------|------|-------|
| `renter_id` | **A — existing renter** | pick an existing renter |
| `new_renter` (`CreateRenterProfileRequest`) | **B — new party inline** | `renter_type` ∈ individual/company/association/government |
| `prospect_id` | **C — approved prospect** | reuses/creates the prospect's draft lease, converts (renter born `Upcoming`) |
| `deposit_custody` | — | `held_by_agency` \| `held_by_owner` \| `previously_satisfied` \| `no_deposit_required` (defaults from amount) |

Providing more than one party field → **400**. `monthly_rent`, `security_deposit`,
`start_date`, `end_date` are required for all modes. Standard envelope response
`{ data: { lease, payment_schedule_status, first_payment_status } }`.

**Standalone `POST /renters`** is deprecated (Sunset **2027-03-15**); it still
works but advertises the successor: "Create a renter as part of a lease via
`POST /leases` with a `new_renter` block."

### What the frontend does today (the gaps)

- `types/lease.ts` `CreateLeaseRequest` has **no** `newRenter` / `prospectId` /
  `depositCustody`; `renterId` is effectively required.
- `services/leaseApi.ts createLease` emits only `renter_id` (never `new_renter`,
  `prospect_id`, `deposit_custody`).
- **Two** Add-Renter UIs both POST to the deprecated `/renters`:
  - standalone `features/renters/views/RenterCreateView.vue` (`/renters/create`, full 4-type form),
  - in-wizard `features/leases/components/RenterCreateModal.vue` (only individual/corporate).
- Prospect→lease uses the legacy `approve` → `convert_to_renter` (with a manual
  `lease_id` text box); it never calls `POST /leases` with `prospect_id`.

## 2. Target UX

The existing 4-step `LeaseCreationWizard` stays; the **Parties step** becomes a
3-mode selector and the **Terms step** gains deposit custody.

```
New Lease (wizard)
├─ 1. Basics      property → unit, dates
├─ 2. Terms       monthly rent, security deposit, DEPOSIT CUSTODY (new), fees
├─ 3. Parties     ◉ Existing renter   ○ New renter   ○ Approved prospect     (new: mode selector)
│                 └─ Existing → renter picker (as today)
│                 └─ New      → inline form: type [Individual|Company|Association|Government] + fields
│                 └─ Prospect → approved-prospect picker (engagement type shown read-only)
└─ 4. Review      submit → POST /leases with exactly one party field + deposit_custody
```

- **Mode B (new renter)** submits inline via `new_renter` on the lease call — **no
  separate `POST /renters`**. Supports all four `renter_type` values.
- **Mode C (approved prospect)** can be entered directly, or pre-selected by
  navigating from a prospect ("Create Lease" on an approved prospect →
  `/leases/create?prospect_id=…`, wizard opens on Mode C).
- **Standalone Add-Renter** (`/renters/create`) gets a deprecation banner + a
  primary CTA to New Lease; kept functional (non-primary) to avoid breaking links.

## 3. FE → backend field mapping

`leaseApi.createLease` builds snake_case; money in **minor units** (XOF exponent 0
→ 1:1, but always via the money util, never hardcoded ×100).

| Wizard state | Request field |
|--------------|---------------|
| mode = existing → `renterId` | `renter_id` |
| mode = new → `newRenter{...}` | `new_renter` (`renter_type`, names/company fields, `email`*, `phone`*, …) |
| mode = prospect → `prospectId` | `prospect_id` |
| `depositCustody` | `deposit_custody` |
| rent / deposit `{amount,currency}` | `monthly_rent` / `security_deposit` |
| dates | `start_date` / `end_date` (RFC3339) |
| property/unit | `property_id` / `unit_id` |

Exactly one party field is sent (the FE enforces the same mutual-exclusion the
backend does, so the error path is unreachable in normal use).

> **Note on `engagement_type`:** the lease endpoint keys off `engagement_id`
> (resolved from the property's rental engagement), not `engagement_type`.
> `engagement_type` is a **prospect** dimension (Phase 6a). In Mode C the
> prospect's engagement type is shown read-only; editing it on the prospect form
> is Slice 4 (field surfacing), not this slice.

## 4. Phasing (single PR, batched commits)

| Phase | Scope | Tests |
|-------|-------|-------|
| **1** | Types + service foundation: extend `CreateLeaseRequest` (newRenter/prospectId/depositCustody, 4-type renterType); `leaseApi.createLease` emits the new fields. No UX change. | `leaseApi` unit tests: 3 party modes + deposit_custody payload |
| **2** | Unified **Parties step**: 3-mode selector; inline new-renter form (4 types) → `new_renter` (drop the wizard's direct `POST /renters`); approved-prospect picker → `prospect_id`; wizard submit wiring. | component tests: mode switch → correct request shape |
| **3** | **Deposit custody** selector on Terms step (default from amount); prospect entry point (`/leases/create?prospect_id=` preloads Mode C); en/fr i18n. | tests: custody default + prospect preselect |
| **4** | Deprecate standalone **Add-Renter** UI (banner + CTA on `/renters/create`); retire `RenterCreateModal`'s deprecated call; final i18n + tracker update. | build/lint/type-check green |

Progress is tracked in §6 below (updated at the end of each phase) and mirrored
by a revision-history line in the tracker.

## 5. Testing & verification

- **Unit (vitest):** `leaseApi.createLease` payload per mode; Parties-step mode
  switching; deposit-custody default; prospect preselect from query.
- **Verify (per the FE build convention):** `vue-tsc` adds zero new errors from
  touched files, `eslint` clean, `vite build` succeeds (`npm run build` is not a
  gate — it fails on ~2.2k pre-existing type errors on main).
- No backend change in this slice (the endpoint already supports every field).

## 6. Implementation progress

- [x] **Phase 1 — types + service foundation.** `CreateLeaseRequest` extended
  (`newRenter`/`prospectId`/`depositCustody` + `RenterType`/`DepositCustody`/
  `NewRenterInput`); `leaseApi.createLease` emits `new_renter`/`prospect_id`/
  `deposit_custody`. Tests: `leaseApi.unifiedCreate.spec.ts` (5) green; vue-tsc
  clean on touched files; eslint matches repo test baseline.
- [x] **Phase 2 — unified Parties step (3 modes).** `LeasePartiesForm` now has an
  Existing / New / Approved-prospect selector: existing keeps the renter search;
  New is an inline 4-type form (individual/company/association/government) →
  `newRenter`; Prospect loads approved prospects → `prospectId`. Mode switch clears
  the other party fields (exactly one reaches the backend). Wizard `submitLease`
  forwards `newRenter`/`prospectId`/`depositCustody`. en/fr i18n. Tests:
  `LeasePartiesForm.spec.ts` (4) green; touched files vue-tsc clean; vite build OK.
- [x] **Phase 3 — deposit custody + prospect entry + i18n.** Deposit-custody
  selector added to the Basics step (defaults from amount: >0 → held_by_agency,
  0 → no_deposit_required; operator can override). `/leases/create?prospect_id=…`
  preloads the wizard on Approved-prospect mode (wizard `prospectId` prop →
  `LeaseCreateView` query). en/fr i18n. Tests: prospect-preselect added to
  `LeasePartiesForm.spec` (5 total green); touched files vue-tsc clean (the
  LeaseBasicInfoForm errors are pre-existing owner/property type debt); build OK.
- [x] **Phase 4 — deprecate standalone Add-Renter + tracker update.** `/renters/create`
  now shows a deprecation banner + "Go to New Lease" CTA (form still works until
  the backend Sunset 2027-03-15). Deleted the now-dead in-wizard `RenterCreateModal`
  (superseded by the inline new-renter mode). Tracker revision-history line added.
  en/fr i18n. Build/type-check/tests green.

## 7. Risks / notes

- **Money units:** reuse the existing minor-unit conversion in `leaseApi`; never
  hardcode ×100 (XOF exponent 0).
- **Backward compatibility:** Mode A (existing renter) keeps the current payload
  exactly, so existing lease creation is unaffected.
- **Deprecated endpoint stays live** until 2027-03-15, so retiring the standalone
  Add-Renter is a UI re-pointing, not a breaking removal.
