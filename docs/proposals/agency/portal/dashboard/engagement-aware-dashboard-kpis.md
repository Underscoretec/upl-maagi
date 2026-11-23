# Engagement-Aware Dashboard KPIs Proposal

**Status**: Approved — Option C selected
**Created**: 2026-02-15
**Category**: Agency Portal — Dashboard Redesign
**Depends on**: Engagement Module (complete), Account Ledger (complete), Sales Module (complete)

---

## Context

The agency dashboard currently shows 6 KPI cards plus a revenue card:

| Card | Primary Metric | Breakdown |
|------|---------------|-----------|
| Property Owners | 112 "under management" | Active 90 / Inactive 22 |
| Managed Properties | 145 | With Leases 103 / Vacant 42 |
| Managed Units | 370 (71.6% occupancy) | Occupied 265 / Vacant 49 / Maintenance 0 |
| Active Renters | 269 | _(none)_ |
| Maintenance Requests | 0 "Active requests" | Awaiting 0 / In Progress 0 / Completed 0 |
| Monthly Revenue | 0 F CFA | _(none)_ |

**Problems with the current layout:**

1. **No engagement visibility** — The agency has no idea how its mandate portfolio is structured (rental vs. tax vs. sales). Engagement type/status is the core concept that drives the agency's business, yet it's invisible on the main dashboard.
2. **Revenue is misleading** — Shows only invoice-based revenue; ignores commission income from the ledger and agency account.
3. **No financial health signal** — No arrears, outstanding balances, or collection rate. The agency can't see if tenants are paying on time.
4. **Owner/Property cards are flat** — They count entities but don't distinguish mandate types. "112 owners" doesn't tell you how many are rental-managed vs. tax-managed vs. sales-listed.
5. **No actionable urgency** — Nothing highlights expiring engagements, overdue payments, or properties without active mandates.

---

## Data Available from Existing APIs

| Source | Endpoint | Metrics |
|--------|----------|---------|
| KPI Dashboard | `GET /reporting/kpi-dashboard` | owner_count, property_count, renter_count, unit_stats, maintenance_count, revenue |
| Engagement Stats | `GET /engagements/statistics` | total, by_status, by_type, by_type_and_status, expiring_soon, drafts_count |
| Agency Account | `GET /accounts/agency/stats` | net_balance, mtd_income, mtd_expenses |
| Renter Accounts | `GET /accounts/renters` | per-account balance (arrears derivable) |
| Owner Accounts | `GET /accounts/owners` | per-account balance (pending payouts derivable) |

No new backend endpoints are required for any of the three options. All data is already served by existing APIs.

---

## Option A: Engagement-First Layout

**Philosophy**: The engagement is the agency's core business unit. Lead with mandate portfolio health, then drill into operations and finance.

### Row 1 — Mandate Portfolio (4 cards)

| Card | Primary | Subtitle | Breakdown |
|------|---------|----------|-----------|
| Active Engagements | **156** | "across 145 properties" | Rental 130 / Tax 20 / Sales 6 |
| Rental Mandates | **130** | "occupancy 71.6%" | Active 125 / Paused 3 / Draft 2 |
| Tax Mandates | **20** | "under management" | Active 18 / Draft 2 |
| Sales Mandates | **6** | "listed for sale" | Active 4 / Draft 2 |

### Row 2 — Operations + Finance (3 cards)

| Card | Primary | Subtitle | Breakdown |
|------|---------|----------|-----------|
| Occupancy | **71.6%** | "265 of 370 units" | Occupied 265 / Vacant 49 / Maintenance 0 |
| Agency Revenue (MTD) | **450,000 F CFA** | "commission income" | Income 450K / Expenses 30K / Net 420K |
| Attention Required | **8** | "items need action" | Expiring Soon 3 / Drafts 4 / Arrears 1 |

### Row 3 — Recent Activity + Quick Actions (unchanged)

**Pros:**
- Engagement types are front and center — the agency immediately sees its mandate mix
- Each mandate type gets its own card with relevant sub-metrics
- "Attention Required" card creates urgency and drives action
- Clean mapping: engagement type = business line

**Cons:**
- Owners and renters disappear from the top level (available via drill-down)
- 7 cards may feel crowded on smaller screens
- Requires the user to mentally map "engagement" = "mandate" (terminology)

---

## Option B: Hybrid Portfolio + Operations Layout

**Philosophy**: Keep familiar entity counts (owners, properties, renters) but overlay engagement context onto each card. Add a financial summary row.

### Row 1 — Portfolio Overview (4 cards, enhanced)

| Card | Primary | Subtitle | Breakdown |
|------|---------|----------|-----------|
| Property Owners | **112** | "under management" | Rental 90 / Tax 18 / Sales 4 |
| Managed Properties | **145** | "71.6% occupancy" | Rented 103 / Vacant 42 / For Sale 6 |
| Active Renters | **269** | "across 130 leases" | Current 255 / In Arrears 14 |
| Active Engagements | **156** | "3 expiring soon" | Active 148 / Paused 3 / Draft 5 |

### Row 2 — Financial Health (3 cards)

| Card | Primary | Subtitle | Breakdown |
|------|---------|----------|-----------|
| Monthly Revenue | **450,000 F CFA** | "commission income (MTD)" | Rental 420K / Tax 20K / Sales 10K |
| Outstanding Balance | **1,200,000 F CFA** | "across 14 accounts" | 30-day 800K / 60-day 300K / 90+ day 100K |
| Owner Payouts | **3,500,000 F CFA** | "pending disbursement" | Ready 2.8M / Processing 700K |

### Row 3 — Maintenance + Recent Activity + Quick Actions

| Card | Primary | Subtitle | Breakdown |
|------|---------|----------|-----------|
| Maintenance | **0** | "active requests" | Awaiting 0 / In Progress 0 / Completed 0 |

_Recent Activity and Quick Actions remain as current._

**Pros:**
- Familiar card structure — owners, properties, renters stay visible
- Engagement card added without removing anything
- Owner breakdown now shows engagement type instead of active/inactive
- Property breakdown distinguishes rented/vacant/for-sale
- Renters card shows arrears count — immediate financial signal
- Dedicated financial row with collection health and payout status

**Cons:**
- 8 cards total (4 + 3 + maintenance) — may need responsive layout work
- "Outstanding Balance" and "Owner Payouts" require aggregating account data (light computation, but a new API call)
- Information density is higher — could overwhelm casual users

---

## Option C: Compact Command Center

**Philosophy**: Reduce card count by combining related metrics. Use a single "Portfolio Health" score and a "Revenue Pulse" card to maximize signal-to-noise ratio.

### Row 1 — Command Overview (3 wide cards)

| Card | Left Section | Center Section | Right Section |
|------|-------------|----------------|---------------|
| **Portfolio** | Owners: **112** | Properties: **145** (Occupancy **71.6%**) | Engagements: **156** (3 expiring) |
| **Leasing** | Active Renters: **269** | Leases: **130** | Arrears: **14** accounts |
| **Revenue Pulse** | MTD Income: **450K** | MTD Expenses: **30K** | Net: **420K F CFA** |

### Row 2 — Engagement Donut + Maintenance + Alerts (3 cards)

| Card | Content |
|------|---------|
| **Engagement Mix** | Donut chart: Rental 83% / Tax 13% / Sales 4%. Below: Active 148 / Paused 3 / Draft 5 / Closed 0 |
| **Maintenance** | Active: **0**. Breakdown: Awaiting 0 / In Progress 0 / Completed 0 |
| **Action Items** | Badge list: "3 engagements expiring within 30 days" / "14 renters in arrears" / "5 draft engagements to activate" |

### Row 3 — Recent Activity + Quick Actions (unchanged)

**Pros:**
- Only 6 cards (same as current), so no layout changes
- Wide cards pack more data without feeling like more cards
- "Revenue Pulse" replaces the uninformative "Monthly Revenue" card with income/expense/net
- Donut chart provides instant visual grasp of mandate portfolio mix
- "Action Items" card is the most actionable — direct links to resolve each item
- Scales well: as the agency grows, numbers change but card count stays the same

**Cons:**
- Wide multi-section cards are more complex to implement (3-column internal layout)
- Donut chart requires a charting library (already available via existing sparkline dependencies)
- Less familiar than simple number + subtitle cards
- "Action Items" requires backend to compute alerts (new lightweight endpoint or compose from existing)

---

## Comparison Matrix

| Criterion | Option A (Engagement-First) | Option B (Hybrid) | Option C (Command Center) |
|-----------|----------------------------|-------------------|---------------------------|
| Engagement visibility | Excellent — 4 cards dedicated | Good — 1 card + type breakdowns | Good — donut chart + counts |
| Financial visibility | Good — 1 MTD card | Excellent — 3 finance cards | Good — revenue pulse |
| Familiar layout | Low — new structure | High — extends current | Medium — new wide cards |
| Implementation effort | Low — swap card data sources | Medium — new finance row | Medium — wide cards + chart |
| Card count | 7 | 8 | 6 |
| Actionability | Medium — "Attention" card | Medium — arrears visible | High — dedicated "Action Items" |
| Scalability | Good | Good | Excellent |
| Mobile friendliness | Good (standard cards) | Fair (many cards) | Fair (wide cards need stacking) |

---

## Decision: Option C — Compact Command Center (Selected)

**Option C** was selected for implementation because:
1. Same card count as current (6 cards) — no layout restructuring needed
2. Wide multi-section cards maximize information density without feeling crowded
3. "Revenue Pulse" replaces the uninformative "Monthly Revenue" card with income/expense/net
4. Donut chart provides instant visual grasp of mandate portfolio mix
5. "Action Items" card is the most actionable — direct links to resolve each item
6. Scales well: as the agency grows, numbers change but card count stays the same

---

## Role-Based Access Control (RBAC) for KPI Cards

### Design Principle

Not all users should see financial KPIs. The dashboard uses **two layers** of permission gating:

1. **Card-level gating** — Entire cards are hidden/shown based on the user's permissions. The existing `DashboardStats.vue` component already supports this via the `stat.permissions` array and `hasAnyPermission()` filtering.
2. **Line-level gating** — Within composite cards (e.g., "Action Items"), individual lines are filtered by permission. Financial action items (arrears) are hidden from non-financial users while operational items (expiring engagements) remain visible.

### Permission Matrix

| Card | Permission Gate | Roles That See It |
|------|----------------|-------------------|
| **Portfolio** (owners, properties, engagements) | _none_ — visible to all agency users | Agency Admin, Agency Manager, Property Manager, Leasing Agent, Finance Manager |
| **Leasing** (renters, leases, arrears count) | `leases:read` | Agency Admin, Agency Manager, Property Manager, Leasing Agent, Finance Manager |
| **Revenue Pulse** (MTD income/expenses/net) | `financial:read` | Agency Admin, Finance Manager |
| **Engagement Mix** (donut chart) | _none_ — visible to all agency users | Agency Admin, Agency Manager, Property Manager, Leasing Agent, Finance Manager |
| **Maintenance** | `maintenance:read` | Agency Admin, Agency Manager, Property Manager, Leasing Agent, Finance Manager |
| **Action Items** | _none_ (card always visible) — **individual lines gated** | Everyone sees operational items; only `financial:read` users see financial items |

### Action Items Line-Level Gating

| Action Item | Permission Gate | Example |
|-------------|----------------|---------|
| "X engagements expiring within 30 days" | _none_ | All users |
| "X draft engagements to activate" | _none_ | All users |
| "X renters in arrears" | `financial:read` | Agency Admin, Finance Manager only |
| "X maintenance requests pending" | `maintenance:read` | Most agency users |

### Implementation Approach

**Card-level** (already supported by `DashboardStats.vue`):
```typescript
{
  id: 'revenue-pulse',
  permissions: ['financial:read'],  // Automatically hidden for non-financial roles
  // ...
}
```

**Line-level** (within Action Items component):
```typescript
const actionItems = computed(() => {
  const items = []
  // Always visible
  if (engagementStats.expiringSoon > 0) items.push({ ... })
  if (engagementStats.draftsCount > 0) items.push({ ... })
  // Financial-gated
  if (hasPermission('financial', 'read') && arrearsCount > 0) items.push({ ... })
  // Maintenance-gated
  if (hasPermission('maintenance', 'read') && maintenancePending > 0) items.push({ ... })
  return items
})
```

### Adaptive Card Count

When cards are hidden due to permissions, the grid layout adapts automatically. A property manager who cannot see "Revenue Pulse" will see 5 cards in a responsive grid instead of 6.

---

## Backend Changes Required

1. **Extend `KPIDashboardResponse`** — Add engagement stats (by_type, by_status, expiring_soon) and agency account stats (mtd_income, mtd_expenses, net_balance) to the existing KPI dashboard endpoint, avoiding multiple API round-trips.

2. **Add arrears summary** — A lightweight query on `financial.renter_accounts` counting accounts where balance > 0.

3. **Add action items summary** — A lightweight computed section aggregating expiring_soon, drafts_count, arrears_count, and maintenance pending into a single array.

No new tables, schemas, or migrations are needed.

---

## Frontend Changes Required

| Component | Change |
|-----------|--------|
| `DashboardStats.vue` | Updated card data bindings, wide card layout support |
| `analyticsService.ts` | Parse new fields from KPI response |
| `useDashboardRealtimeKPIs.ts` | Map new fields to reactive state |
| _New_ | `WideStatCard.vue` — 3-section wide card component |
| _New_ | `EngagementDonutChart.vue` — Small donut using existing chart deps |
| _New_ | `ActionItemsCard.vue` — Permission-gated badge list |
| `AgencyDashboard.vue` | Replace stat card definitions with new Option C layout |

---

## Testing Requirements

### Backend Tests

| Test | File | Coverage |
|------|------|----------|
| Extended KPI response | `kpi_tracker_service_test.go` | Engagement + financial fields populated correctly |
| Arrears count query | `kpi_tracker_service_test.go` | Counts renter accounts with positive balance |
| Empty state handling | `kpi_tracker_service_test.go` | Zero values when no engagements/accounts exist |
| Permission isolation | Handler test | Financial fields only returned to authorized users (or returned but gated on frontend) |

### Frontend Unit Tests (Vitest)

| Test | File | Coverage |
|------|------|----------|
| Permission filtering | `DashboardStats.spec.ts` | Cards with `permissions` array hidden when user lacks permission |
| Wide card rendering | `WideStatCard.spec.ts` | 3-section layout renders correctly |
| Donut chart data | `EngagementDonutChart.spec.ts` | Correct percentages from engagement type counts |
| Action items gating | `ActionItemsCard.spec.ts` | Financial items hidden, operational items visible per role |
| KPI data mapping | `useDashboardRealtimeKPIs.spec.ts` | New engagement/financial WebSocket events mapped correctly |

### Frontend E2E Tests (Playwright)

| Test | File | Coverage |
|------|------|----------|
| Agency admin dashboard | `agency-dashboard-kpis.spec.ts` | All 6 cards visible, correct data displayed |
| Finance manager dashboard | `agency-dashboard-kpis.spec.ts` | Revenue Pulse visible, financial action items shown |
| Property manager dashboard | `agency-dashboard-kpis.spec.ts` | Revenue Pulse hidden, non-financial items visible |
| Responsive layout | `agency-dashboard-kpis.spec.ts` | Grid adapts when cards are permission-filtered |

---

## References

- Current KPI endpoint: `internal/modules/reporting/application/services/kpi_tracker_service.go`
- KPI tests: `internal/modules/reporting/application/services/kpi_tracker_service_test.go`
- Engagement stats: `internal/modules/engagement/application/services/engagement_service.go`
- Agency account stats: `internal/modules/financial/application/services/agency_account_service.go`
- Frontend dashboard: `frontend/maagi-ui/src/components/dashboard/DashboardStats.vue`
- Dashboard composable test: `frontend/maagi-ui/src/composables/__tests__/useDashboardRealtimeKPIs.spec.ts`
- Realtime KPIs: `docs/proposals/agency/portal/realtime-dashboard-kpis-proposal.md`
- Implementation plan: `docs/implementation/agency/portal/dashboard/IMPLEMENTATION_PLAN.md`
- Progress tracker: `docs/implementation/agency/portal/dashboard/PROGRESS_TRACKER.md`
