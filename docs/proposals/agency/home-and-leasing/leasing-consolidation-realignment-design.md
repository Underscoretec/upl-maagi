# Leasing Consolidation — Re-alignment with the Proposal (Slice 6)

Corrects the Slice 5 workspace + Slice 3 New-Lease flow to match
`02-PMS_Renter_Lease_Consolidation_Proposal.pdf` and the six feedback points
(2026-09-29). Supersedes parts of Slices 3 & 5.

## Revision History

| Date | Change |
|------|--------|
| 2026-09-29 | Initial. Re-aligns nav (3 sidebar items; workspace tabs Renters/Leases/Calendar; Prospects independent; Overview retired → header KPIs), party-first New-Lease flow, richer new-renter form, billing cadence/mode override, agency-driven deposit auto-calc. |

## 1. Where Slice 5 diverged from the proposal

| Aspect | Proposal | Slice 5 (shipped) | Fix |
|--------|----------|-------------------|-----|
| Sidebar Leasing items | **Renters, Leases, Prospects** (Prospects self-contained) | 5 items (Overview, Leases, Renters, Prospects, Calendar) | **3 items: Prospects, Leases, Renters** |
| Workspace tabs | **Renters · Leases · Calendar** | Overview · Leases · Renters · Prospects · Calendar | **Renters · Leases · Calendar** (Prospects NOT a tab; Overview removed) |
| Prospects | Independent screen (own sidebar item) | A workspace tab; `/prospects` redirected into workspace | **Standalone again** — sidebar Prospects → `/prospects` |
| Lease Dashboard | Retire; KPIs → workspace header rows | Kept as an "Overview" tab | **Remove Overview tab; KPI strip in Renters + Leases tab headers** |
| Calendar | A tab, no sidebar item | Both a tab and a sidebar item | **Tab only; no sidebar item** |

## 2. Target navigation (corrected)

- **Sidebar → Leasing:** `Prospects`, `Leases`, `Renters` (lifecycle order — see §7 recommendation).
  - `Prospects` → `/prospects` (independent, self-contained; unchanged pipeline).
  - `Leases` → workspace **Leases** tab.
  - `Renters` → workspace **Renters** tab (the workspace default).
- **Workspace** (`/leasing`, opened by Leases/Renters): tabs = **Renters · Leases · Calendar** (3). No Overview tab. Single **New Lease** in the header.
- KPI strips (from the retired Lease Dashboard) move into the **Renters** and **Leases** tab headers (proposal p.1 mockup): Renters → Total / Active / Former / Outstanding / Monthly Rent; Leases → Total / Active / Expiring Soon / Terminated / Drafts.

## 3. New-Lease flow — party-first (feedback #3)

**Why it's property-first today:** Slice 3 reused the existing 4-step wizard
(Basics = property→unit first) and only swapped the Parties step to the 3-mode
selector — it did not re-sequence the steps. The proposal (flow A/B) is
**party-first**. Re-order to match:

| Step | Screen | Notes |
|------|--------|-------|
| 1 | **Renter / party** | Context-driven: existing renter (preselected from a renter), approved prospect (carried in), or new party inline. |
| 2 | **Property & Unit** | Available unit under the rental engagement. |
| 3 | **Lease Terms** | Dates, rent, **cadence + mode** (feedback #5), recurrence, notice, charges. |
| 4 | **Security Deposit** | Amount **auto-calculated** from agency config (feedback #6) + custody. |
| 5 | **Review & Create** | Draft lease; activation stays separate. |

**Entry contexts (proposal §5 — "New Lease" everywhere):** from a renter detail →
preselect that renter; from Leases → nothing preselected; from an **Approved**
prospect → carry the prospect (Slice 3 already supports `?prospect_id=`). Add the
renter-detail entry (`/leases/create?renter_id=`) — the wizard already accepts it.

## 4. New-renter form — icons + identification (feedback #4)

The inline new-party form (Slice 3) is missing the type **icons** and the
**Identification** fields the standalone `RenterCreateView` has. Bring them over:
- Four type cards with icons: Individual (user), Company (building-office),
  Association (user-group), Government (building-library).
- Identity: `id_type` (select) + `id_number`; plus the existing name/company +
  email/phone. (These map to the backend `new_renter` block, which already
  accepts `id_type`/`id_number`.)

## 5. Billing cadence + mode (feedback #5)

Agency config already carries these — `tenant.LeaseDefaults.PaymentProfile`:
`Frequency` (monthly/quarterly/…) and `Basis` (advance/arrears), plus `DueDay`.
On the **Lease Terms** step, surface **Cadence** + **Payment mode** selects,
**defaulted from the agency config** and **overridable per lease**; persist the
override into `lease.settings.payment_profile` (the read path already prefers the
per-lease override — Slice 4 detail shows it). Backend already resolves
tenant→platform defaults (`resolvePaymentProfile`); the FE just needs to read the
agency default (GET lease-defaults) and send the override.

## 6. Security deposit auto-calc (feedback #6)

Agency config carries `LeaseDefaults.PaymentProfile.FirstPayment.DepositMonths`
(e.g. **2** for CIV). On rent entry, **auto-fill** the deposit =
`deposit_months × monthly_rent`, **overridable**; keep the deposit-custody
selector (Slice 3). Read the multiplier from the agency lease-defaults endpoint;
fall back to 2 when unset (CIV norm). Recompute on rent change unless the user
has manually edited the deposit.

## 7. Sidebar order — recommendation

Feedback #1 offered **Prospects → Leases → Renters** (lifecycle) or
**Renters → Leases → Prospects**. **Recommendation: Prospects, Leases, Renters** —
it reads as the acquisition funnel (pipeline → contract → occupancy), matches the
domain lifecycle, and is the order you leaned toward. (The proposal's mockup lists
Renters first because Renters is the workspace *default view*; that's preserved —
Renters is still the default tab — but the sidebar tells the lifecycle story.)

## 8. Phasing (single PR, batched commits)

| Phase | Scope | Tests |
|-------|-------|-------|
| **1** | Nav + workspace IA fix: sidebar → 3 items (Prospects/Leases/Renters); workspace tabs → Renters/Leases/Calendar; restore standalone `/prospects` (drop the redirect); remove Overview tab/route. | workspace renders 3 tabs; sidebar renders 3 items |
| **2** | Retire Lease Dashboard → KPI header strips on the Renters + Leases tabs (reuse the dashboard KPI queries). | KPI strip renders on each tab |
| **3** | New-Lease **party-first** re-order + renter-detail entry context. | wizard step order; preselect from renter_id |
| **4** | New-renter form **icons + identification**. | type icons render; id fields in payload |
| **5** | **Cadence + mode** override (agency default → per-lease) + **deposit auto-calc** (deposit_months × rent). | default+override payloads; deposit recompute |

## 9. Testing & verification
- vitest per phase; touched-file `vue-tsc` clean; `eslint`; `vite build`.
- Backend: none expected (agency config + endpoints already exist); if a
  lease-defaults read endpoint is missing for the FE, add a thin GET (no migration).
- No route deletions — `/leases`, `/renters` stay as redirects; `/prospects`
  restored to a real page.

## 10. Implementation progress
- [x] **Phase 1 — nav + workspace tabs + Prospects standalone + drop Overview.**
  Sidebar LEASING → 3 items (Prospects/Leases/Renters); workspace tabs → Renters/
  Leases/Calendar (default Renters); `/prospects` restored to a standalone page;
  Overview tab/route retired (`/leasing/overview` + `/leases/dashboard` → leases).
  Tests updated (3 tabs); build clean.
- [x] **Phase 2 — KPI header strips.** Folded the retired Lease Dashboard's KPIs (Terminated, Monthly Rent, Occupancy, Renewal) into the Leases tab header (Renters tab already had its own stat strip). Build clean.
- [x] **Phase 3 — party-first flow + renter-detail entry.** Wizard steps re-ordered to Parties → Basics → Terms → Fees → Review; added a "New Lease" action on the renter detail that preselects the renter (?renterId=). Build clean.
- [x] **Phase 4 — new-renter icons + identification.** Added type-card icons
  (Individual/user, Company/building-office, Association/user-group,
  Government/building-library) and an Identity row (`id_type` select + `id_number`)
  to the inline new-party form. Fields carry through `newRenter` → `leaseApi`
  (`id_type`/`id_number` already mapped) into the backend `new_renter` block.
  en/fr i18n keys added; spec asserts icons render + identity in payload. Build clean.
- [x] **Phase 5 — cadence/mode override + deposit auto-calc.** On the New-Lease
  Basics step: **Billing cadence** (frequency) + **Payment mode** (advance/arrears)
  selects, seeded from the agency lease-defaults (`leaseDefaultsApi.get()` →
  `paymentProfile`) and overridable per lease; persisted into
  `lease.settings.payment_profile` (basis/frequency/due_day) and forwarded by
  `leaseApi.createLease` (merged over tenant/platform defaults by the backend
  resolver). **Security deposit auto-calc** = `deposit_months × monthly_rent`
  (agency `firstPayment.depositMonths`, default 2 for CIV), recomputed on rent
  change until the operator edits it (with a "reset to agency default" affordance).
  `CreateLeaseRequest` gained `settings`/`paymentFrequency`; en/fr keys added;
  leaseApi spec covers the settings passthrough. Build clean.

### Post-review UI alignment (mockup fidelity)
Follow-up polish after reviewing the proposal mockups on the running UI:
- [x] Layout order corrected to **title → KPIs → tabs → filters → table** (tabs
  were at the top of the shell). New shared `LeasingTabs` (Renters/Leases/Calendar,
  icons + active count) renders inside each screen below its title + KPIs; the
  workspace shell is now a thin outlet; New Lease moved into each header; lease
  table cells truncate.
- [x] Calendar tab: "Upcoming (Next 30 days)" side rail (chronological lease
  events for the next 30 days) alongside the month grid, on the leasing-calendar
  route only. Reuses `schedulesApi.getCalendarEvents` + `formatCalendarDate`.
- [x] **Renters tab data alignment (backend + FE).** `GET /api/v1/renters` now
  returns, per renter, `active_lease` (property, unit, dates, monthly_rent,
  **payment_frequency + amount_due_next_cycle** — rent is cadence-aware, not
  always monthly) and `outstanding_balance`, plus a tenant-wide `summary`
  (total/active/former renters, with_outstanding, total_outstanding,
  total_monthly_rent_active). Backend: new pgx enrichment repo (reuses the
  renter-portal balance SQL + runInTenantTx RLS), service `ListRenterProfilesEnriched`,
  handler wired, bootstrap wired, integration tests. FE: 5-card KPI strip + table
  columns (Current Property / Lease Dates / Rent Due (per-cycle) / Balance).
  Note: this handler's `data` envelope changed from the generic paginated wrapper
  to `{ renter_profiles, total, page, page_size, summary }` — verified no other FE
  consumer relied on the old `data.items`/pagination fields.

## 11. Risks / notes
- Reversing the Prospects redirect + removing the Overview tab must keep old
  deep links working (redirect `/leasing/overview` → `/leasing/leases`; keep
  `/prospects` standalone; `/leases/dashboard` → `/leasing/leases`).
- Deposit auto-calc must not clobber a user-edited value (track "dirty").
- Cadence/mode override writes `lease.settings.payment_profile`; the invoice/
  cadence engine already consumes it — verify no double-generation.
