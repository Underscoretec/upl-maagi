# Entity-List Page UX Modernization

**Status:** Draft v1
**Author:** Product / Design / Frontend
**Companion to:** [`../data-management/data-management-import-ux.md`](../data-management/data-management-import-ux.md) (imports, migration & selection-driven bulk actions)
**Exemplar screen:** Owners (`/owners`)
**Date:** 2026-08-06

---

## Revision History

| Date | Change |
|---|---|
| 2026-08-06 | Initial draft. Written from a structured critique of the current Owners page (see the issue → recommendation table below). Establishes a **reusable modernization spec for every MAAGI entity-list page** — Owners, Properties, Renters, Leases, Prospects, and future list screens — covering page hierarchy, KPI density, filter/pagination separation, table density & row actions, sidebar/navigation, accessibility, and cleanup of debug-like/stale UI. The import/data-management and selection-driven bulk-action concerns are split into the companion [`data-management-import-ux.md`](../data-management/data-management-import-ux.md); this doc owns the visual + interaction shell they plug into. |

---

## Why this doc exists

MAAGI's entity-list pages (Owners is the exemplar) have accreted controls faster than their layout has been rethought. The result reads as several unrelated concepts competing in one horizontal band: primary create, bulk/import/export, filters, sort, view toggle, page size, and result counts. A structured review of the Owners page surfaced 18 issues that are **structural and systemic**, not one-off polish — the same patterns repeat on Properties, Renters, Leases, and Prospects.

This proposal turns that critique into a single modernization spec so the fix is applied **once as a shared convention** and inherited by every list page, rather than re-litigated per screen.

> **Scope note.** Two of the issues below (permanent *Bulk Operations* button; import/export scalability) are interaction-architecture problems whose full solution lives in the companion [`data-management-import-ux.md`](../data-management/data-management-import-ux.md) (centralize imports, make bulk actions selection-driven, collapse export formats). This doc references those decisions and focuses on the page's visual hierarchy, density, navigation, and accessibility.

---

## Critique → recommendation (source of truth)

| Issue | Current problem | Recommendation |
|---|---|---|
| Excessive whitespace | Huge gap between header and the actual Owners controls | Compress the page header substantially |
| Redundant branding | "MAAGI" appears in the sidebar **and** again in the top bar | Keep the logo/brand in the sidebar only |
| Bulk Operations | Mixes import/export with actual bulk actions | Remove the permanent bulk button; actions appear **after selection** |
| Import/export scalability | Menu becomes unwieldy with ~8 options | Dedicated `Data ▾` with grouped Import / Export / Templates / History |
| Export formats | CSV, JSON, Excel occupy separate menu entries | `Export →` then choose format |
| KPI cards | Consume substantial vertical space for only 3 numbers | Make them much more compact |
| Active KPI styling | Large green outline looks like a selected interactive card | Use restrained semantic color instead |
| Filters | Filters and pagination (`50 per page`) are mixed together | Separate filtering from pagination |
| Filter scalability | Every new filter requires another dropdown in the row | Keep common filters + `More filters` |
| Table actions | Tiny eye/edit icons are visually weak and don't scale | Row click for details + `⋮` (kebab) menu |
| Table density | Large row/card spacing reduces visible information | Slightly tighter, enterprise-style table |
| Result information | "Showing 50 of 95 owners" competes with table content | Simple `95 owners` above the table + range in pagination |
| Pagination | Page-size selector is currently among the filters | Move it to the table footer |
| Sidebar icons | Mixed icon styles / emoji-like appearance | One consistent outline icon family |
| Navigation | Sidebar is relatively wide | Slightly narrower + collapsible |
| Debug-like information | `Navigation optimized (98/100)` appears user-facing | Remove from the production UI |
| NEW badge | Permanent "NEW" labels eventually become stale | Time-limit them or use onboarding/announcements |
| Accessibility | Some controls rely primarily on icon/color | Labels/tooltips, visible focus states, sufficient contrast |

---

## Target page anatomy

The list page resolves into **five stacked zones**, each with one job. Nothing shares a band with an unrelated concept.

```
┌───────────────────────────────────────────────────────────────────────────┐
│ 1  HEADER (compact)                                                         │
│    Owners  ·  Manage property owners in your portfolio        [Data ▾] [+ Add Owner] │
│    Owners | Owner Groups   ← tabs sit directly under, no large gap          │
├───────────────────────────────────────────────────────────────────────────┤
│ 2  KPIs (compact, secondary)                                               │
│    Total 117   ·   ● Active 95   ·   Inactive 22    (single slim row)       │
├───────────────────────────────────────────────────────────────────────────┤
│ 3  FILTER BAR (filtering only)                                             │
│    [🔍 Search owners…]  [Status: Active ▾]  [Contact: All ▾]  [More filters]      Reset │
├───────────────────────────────────────────────────────────────────────────┤
│ 4  TABLE                                                                    │
│    95 owners                                        Sort: Name A–Z ▾  [☰|▦] │
│    ☐  OWNER            TYPE      CONTACT        PROPERTIES  STATUS      ⋮    │
│    ☐  SCI Kncig …      Company   +225…          1           ● Active    ⋮    │
│    … (tighter rows, row click → details)                                    │
├───────────────────────────────────────────────────────────────────────────┤
│ 5  TABLE FOOTER (pagination only)                                          │
│    Rows per page [50 ▾]                                 1–50 of 95   ‹  ›    │
└───────────────────────────────────────────────────────────────────────────┘
```

When one or more rows are selected, zone 4's result line (`95 owners · Sort · View`) is replaced by a **selection toolbar** (`5 owners selected · Activate/Deactivate · Assign group · Export selection · More`). That behavior is specified in [`data-management-import-ux.md`](../data-management/data-management-import-ux.md) § *Selection-driven bulk behavior*; this doc only reserves the zone for it.

---

## Detailed requirements

### 1. Header & whitespace
- Collapse the oversized gap between the title block and the controls. Title + one-line subtitle + primary/secondary actions live on **one compact band**; the entity sub-tabs (Owners | Owner Groups) sit immediately beneath.
- The **only dominant action** in the header is `+ Add Owner` (the primary create). Everything else that used to live here (bulk, import/export) is either removed or folded into a single restrained `Data ▾` menu — see the companion proposal.
- Remove the duplicate "MAAGI" wordmark from the top bar. Branding lives in the **sidebar only**; the top bar carries context (tenant switcher, notifications, account) not brand.

### 2. KPI cards — compact & secondary
- Replace the three large outlined cards with a **single slim KPI row** (or a compact inline stat strip). They summarize; they are not the page's focal point — the table is.
- **Active KPI styling:** drop the large green outline that reads as a *selected interactive card*. Use a **restrained semantic accent** (a small status dot / muted tint) to convey "active", not a full emphasized border. KPIs should not look clickable unless they actually filter the table — and if they do, that affordance must be explicit and consistent.

### 3. Filters vs. pagination (separate concerns)
- The filter bar contains **filtering only**: search, the two or three most-used filters (Status, Contact person), and a `More filters` disclosure for the long tail. New filters go **behind `More filters`**, never as another permanent dropdown in the row (fixes filter scalability).
- `Reset` appears **only when at least one filter is active**.
- The **page-size selector moves out of the filter bar** into the table footer (zone 5). Filtering and paginating are different tasks and must not share a band.

### 4. Result information
- Above the table, show a plain **`95 owners`** (the filtered count) — not "Showing 50 of 95 owners", which competes with the data and duplicates what pagination already says.
- The **range** (`1–50 of 95`) belongs in the pagination control in the footer.

### 5. Table density & row actions
- Tighten row height and cell padding to an **enterprise-density** table so more records are visible without scrolling — while keeping comfortable touch targets and readable line-height.
- Replace the tiny eye/edit icons with:
  - **Row click → details** (the whole row is the primary affordance to open/inspect), and
  - a single **`⋮` (kebab) menu** per row for secondary actions (Edit, Deactivate, Assign group, …). This scales as actions grow, unlike a fixed strip of icons.
- Keep sort and the list/grid view toggle on the table's own control line (right-aligned), not in the filter bar.

### 6. Sidebar & navigation
- Adopt **one consistent outline icon family** across all nav items (no mixed/emoji-like glyphs).
- Make the sidebar **slightly narrower** and **collapsible** (icon-only rail with tooltips when collapsed), remembering the user's preference.
- **Remove debug-like text** such as `Navigation optimized (98/100)` from the production UI. If a health signal is useful, it belongs in an internal/admin diagnostic surface, never in the operator's chrome.

### 7. Badges & announcements
- Permanent **"NEW" badges go stale**. Either **time-limit** them (auto-expire N days after a feature ships, per user/tenant first-seen) or move "what's new" into an onboarding / product-announcement surface. A badge that never disappears stops meaning anything.

### 8. Accessibility (applies to every zone)
- No control relies on **icon or color alone**: provide text labels or tooltips (kebab items, view toggles, status).
- **Visible focus states** on all interactive elements; logical tab order; dialogs return focus to their trigger on close.
- **Status is conveyed with text + shape/icon**, not color only (color-blind safe); meet WCAG 2.1 AA contrast.
- All labels/tooltips are **localization-ready (EN/FR)** — no baked-in text inside icons (consistent with MAAGI's `useRoleAwareI18n` / enhanced locales).

---

## Shared component model

Implement the zones as **shared Vue components/design tokens** so every entity-list page inherits the same behavior and future screens don't re-solve this. Suggested primitives (align names with existing components where they already exist):

| Component | Responsibility |
|---|---|
| `EntityPageHeader` | Title, subtitle, primary create, `Data ▾` slot; compact by default |
| `KpiStrip` | Compact, secondary stat row; restrained semantic accents |
| `FilterToolbar` | Search + common filters + `More filters` disclosure; `Reset` when active |
| `DataTable` / `DataTableToolbar` | Enterprise-density table, result count, sort, view toggle, row-click, kebab row menu |
| `TableFooterPagination` | Rows-per-page + range + prev/next, in the footer |
| `SelectionToolbar` | Mounts when `selectedCount > 0` (spec in companion proposal) |
| `AppSidebar` | Consistent outline icons, narrower, collapsible |

Business rules stay **out** of these generic components (they're presentation primitives), consistent with MAAGI's role-aware architecture.

---

## Implementation plan

| Phase | Scope | Done when |
|---|---|---|
| 1 — Owners exemplar | Apply the five-zone anatomy to Owners: compact header, KPI strip, filter/pagination split, denser table, row-click + kebab, footer pagination | Owners establishes the reusable entity-list pattern |
| 2 — Chrome cleanup | Remove duplicate top-bar brand; consistent outline sidebar icons; narrower + collapsible sidebar; remove `Navigation optimized (…)`; badge time-limiting | Global chrome matches the spec |
| 3 — Roll out | Apply the shared components to Properties, Renters, Leases, Prospects | All primary entity-list pages share one pattern |
| 4 — Accessibility pass | Labels/tooltips, focus states, non-color-only status, contrast, keyboard nav across all list pages | Accessibility review passes on every migrated page |

---

## Definition of done / acceptance criteria

- **AC-01** The page header is compact — no large gap between title and controls; `+ Add Owner` is the only dominant header action.
- **AC-02** "MAAGI" branding appears only in the sidebar; the top bar carries context, not brand.
- **AC-03** KPIs render as a compact, secondary strip; the active state uses a restrained semantic accent, not a large outline that mimics selection.
- **AC-04** The filter bar contains filtering only (search + common filters + `More filters`); `Reset` shows only when a filter is active.
- **AC-05** Rows-per-page and the record range live in the table footer, not in the filter bar.
- **AC-06** A plain filtered count (`95 owners`) appears above the table; the range appears only in pagination.
- **AC-07** Rows open details on click and expose secondary actions via a single `⋮` menu; no reliance on tiny eye/edit icons.
- **AC-08** The table uses enterprise density (more rows visible) without regressing touch targets or readability.
- **AC-09** The sidebar uses one consistent outline icon family, is narrower, and is collapsible with tooltips.
- **AC-10** No debug-like text (e.g. `Navigation optimized (98/100)`) is present in the production UI.
- **AC-11** "NEW" badges auto-expire (or are replaced by an announcements surface); none are permanent.
- **AC-12** All controls have text/label or tooltip, visible focus, non-color-only status, and AA contrast; all strings are EN/FR localization-ready.
- **AC-13** The zones are implemented as shared components and reused by at least Owners + one more entity page.

---

## Handoff notes

The mockup direction defines **hierarchy and interaction intent**, not pixel-perfect tokens. Engineering implements it with MAAGI's existing Vue component system and design tokens, standardizing the new patterns so future entity pages inherit the same behavior. Bulk actions and imports are intentionally **out of scope here** — they are specified in the companion [`data-management-import-ux.md`](../data-management/data-management-import-ux.md), which shares this same page shell.
