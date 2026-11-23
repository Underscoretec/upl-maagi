# Leasing Workspace Consolidation — Design & Implementation

Consolidate the four separate leasing screens into **one Leasing workspace** with
tabs, a single **New Lease** entry, and the standalone Lease Dashboard folded in
as the **Overview** tab. This is the visible IA rework that the earlier proposal
described but Slices 3–4 didn't touch (they delivered the creation flow + field
surfacings). Part of Phase 6 in [`IMPLEMENTATION-PROGRESS.md`](./IMPLEMENTATION-PROGRESS.md).

## Revision History

| Date | Change |
|------|--------|
| 2026-09-29 | Initial design. Nested-route workspace shell; fold Lease Dashboard → Overview tab (per user decision); keep old routes as redirects. |
| 2026-09-29 | Decisions confirmed (user): sidebar **keeps LEASING sub-links, repointed to the workspace tabs** (not a single entry); **build after PR #1085 merges**, then rebase. |

## 1. Current state

Four separate routes + nav items under LEASING (`StableEnhancedNavigation`):

| Nav item | Route name | Path | View |
|----------|-----------|------|------|
| Lease Dashboard | `lease-dashboard` | `/leases/dashboard` | `LeaseDashboardView.vue` |
| Leases | `leases` | `/leases` | `LeaseListView.vue` |
| Renters | `renters` | `/renters` | `RenterListView.vue` |
| Prospects | `prospects` | `/prospects` | `ProspectListView.vue` |

A global calendar exists (`agency-calendar` → `/calendar` → `views/CalendarView.vue`).
Each list view renders its own full-page header (title/subtitle) + action bar. "New
Lease" today is a button inside `LeaseListView`; renters/prospects have their own
create entries (renter create is deprecated → New Lease per Slice 3).

## 2. Target

One workspace at `/leasing` with a shared header (breadcrumb + **New Lease** +
tenant context) and a **tab bar**:

```
Leasing                                                   [ + New Lease ]
┌ Overview | Leases | Renters | Prospects | Calendar ┐
│  (Overview = the folded Lease Dashboard KPIs)       │
└─────────────────────────────────────────────────────┘
   <router-view> renders the active tab's existing view
```

- **Overview** = `LeaseDashboardView` content (KPIs, expiring, renewals) — the
  standalone Lease Dashboard nav item is removed.
- **Leases / Renters / Prospects** = the existing list views, embedded.
- **Calendar** = the existing `CalendarView` (leasing-relevant events).
- **Single New Lease** entry lives in the workspace header (→ `leases-create`),
  so it's available from any tab; the per-view "New Lease" button is removed.

## 3. Approach — nested routes + a thin workspace shell (lowest risk)

Add a parent route `/leasing` → `LeasingWorkspaceView.vue` (header + tab bar +
`<router-view>`), with children that **reuse the existing view components**:

```
/leasing            → redirect to /leasing/overview
/leasing/overview   → LeaseDashboardView   (name: leasing-overview)
/leasing/leases     → LeaseListView        (name: leasing-leases)
/leasing/renters    → RenterListView       (name: leasing-renters)
/leasing/prospects  → ProspectListView     (name: leasing-prospects)
/leasing/calendar   → CalendarView         (name: leasing-calendar)
```

**Reuse, don't rewrite** the list views — they mount unchanged inside the tab
`<router-view>`. To avoid a double page-header (workspace header + each view's own
`<h1>`), Phase 2 trims the redundant top title/subtitle from the embedded views
(keeping their action bars/filters); detail/create routes are unaffected.

**Back-compat (no route deletions — see the router-regression rule):** keep the
old paths working as **redirects** to the new tabs:
`/leases → /leasing/leases`, `/renters → /leasing/renters`,
`/prospects → /leasing/prospects`, `/leases/dashboard → /leasing/overview`.
Detail/create/edit routes (`/leases/:id`, `/leases/create`, `/renters/:id`,
`/prospects/:id`, …) stay exactly as-is.

**Nav:** the LEASING `CollapsibleSection` keeps quick sub-links but repoints them
to the workspace tabs (Overview/Leases/Renters/Prospects/Calendar); the separate
"Lease Dashboard" item is replaced by "Overview". `agency-my-work`/others
unchanged.

## 4. Phasing (single PR, batched commits)

| Phase | Scope | Verify |
|-------|-------|--------|
| **1** | Workspace shell (`LeasingWorkspaceView`) + nested routes + tab bar + header New Lease; children reuse existing views; `/leasing`→overview redirect. | vitest: workspace renders tabs + active-tab routing; vite build |
| **2** | Old-route → new-tab **redirects**; nav repoint (Overview replaces Lease Dashboard); remove per-view "New Lease" button (now in the shell). | route count unchanged/greater; nav renders |
| **3** | Trim redundant embedded-view page headers; en/fr i18n for tabs/labels; polish (active-tab styling, responsive, keyboard). | vitest + build; visual |

## 5. Testing & verification
- vitest: `LeasingWorkspaceView` renders the 5 tabs, marks the active one, and
  the New Lease action routes to `leases-create`; redirect routes resolve.
- Touched-file `vue-tsc` clean; `eslint` clean; `vite build` succeeds.
- No backend change; no migration. FE-only IA rework.

## 6. Implementation progress
- [x] **Phase 1 — workspace shell + nested routes + tabs + New Lease.**
  `LeasingWorkspaceView` (header + New Lease + tab bar + `<router-view>`); nested
  `/leasing` route with children (overview/leases/renters/prospects/calendar)
  reusing the existing views; `/leasing`→overview redirect. en/fr `leasing.workspace.*`.
  Tests: `LeasingWorkspaceView.spec` (4) green; touched files vue-tsc clean (router
  errors are pre-existing, verified on main); build OK.
- [x] **Phase 2 — old-route redirects + nav repoint + remove per-view New Lease.**
  Legacy `/leases`, `/leases/dashboard`, `/renters`, `/prospects` now redirect into
  the workspace tabs (names kept → existing links resolve; no route deletions).
  Sidebar LEASING sub-links repointed to `leasing-*` tabs (Overview replaces Lease
  Dashboard) + a Calendar tab. Removed the redundant header New Lease button from
  `LeaseListView` (now in the workspace header; empty-state CTA kept). Build clean
  (remaining errors pre-existing, verified on main).
- [x] **Phase 3 — resolve double-header + polish.** Instead of trimming each
  embedded view, made the workspace shell a **compact tab strip** (tabs + New Lease,
  no big title) so each tab's own view header stands as the page title — cleaner and
  far lower-risk than editing 4 views. i18n in place; active-tab styling + responsive
  overflow. Test green; build OK.

## 7. Risks / notes
- **Router regression rule:** never delete routes — old paths become redirects;
  count routes before/after.
- **Double header:** mitigated in Phase 2 by trimming embedded views' own titles;
  until then Phase 1 may show two headers (acceptable mid-PR, resolved before merge).
- **Deep links / bookmarks** to `/leases`, `/renters`, `/prospects` keep working
  via redirects.
- **Calendar** is currently global; the Leasing tab reuses it as-is (a later slice
  can scope it to leasing events).
- Independent of the merged/ pending home slices; rebases cleanly (touches router,
  nav, a new view, and embedded list-view headers only).
