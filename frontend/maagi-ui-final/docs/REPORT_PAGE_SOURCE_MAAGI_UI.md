# Report page source: maagi-ui (Analytics Dashboard)

The **Reports** route in `frontend/maagi-ui` renders `ReportsView.vue`, which only mounts **`AnalyticsDashboard.vue`** (`@/features/analytics/views/AnalyticsDashboard.vue`). So “what the report page shows” in maagi-ui is exactly what the Analytics Dashboard shows.

## What the Analytics Dashboard shows (maagi-ui)

1. **Page header**
   - Title: **Property Analytics**
   - Subtitle: *Comprehensive insights and performance metrics for your properties*
   - **Period selector**: Monthly | Quarterly | Yearly
   - **Export** button (exports analytics data as CSV)

2. **Key metrics (4 cards)**
   - **Total Properties** (with optional change %)
   - **Occupancy Rate** (e.g. 85%)
   - **Monthly Revenue** (currency)
   - **Net Income** (currency)

3. **Charts row (2 charts)**
   - **Revenue Trends** – revenue over time by selected period
   - **Occupancy Trends** – occupancy over time

4. **Property Performance table**
   - Columns: property name, occupancy rate, monthly revenue, monthly expenses, ROI, profit margin, maintenance score

5. **Maintenance & Financial (2 cards)**
   - **Maintenance Overview**: total requests, pending, completed; avg resolution time (days); avg cost per request; top issue categories (with bars); total maintenance cost
   - **Financial Summary**: Revenue (rental income, other income, total revenue); Expenses (maintenance, utilities, insurance, property tax, management fees, total expenses); Net Operating Income; Cash flow; Profit margin (with progress bar)

## Data sources in maagi-ui

- `AnalyticsService` (`@/services/analyticsService.ts`): `getPropertyMetrics()`, `getRevenueTrends()`, `getOccupancyTrends()`, `getPropertyPerformance()`, `getMaintenanceMetrics()`, `getFinancialSummary()`, `exportAnalytics()`.

## What maagi-ui-final Reports page should align to

- **At a glance**: Key metrics (properties, occupancy, revenue, and e.g. net income or active leases) from existing APIs (e.g. KPI dashboard, revenue stats).
- **Revenue report**: Already present (period selector, total, growth, chart, by category).
- **Export**: Optional Export button for the revenue report or visible data.
- **Maintenance overview**: Compact block using KPI `maintenance_count` (submitted, in progress, completed) when available.
- **Financial summary**: Full revenue/expenses/NOI/cash flow/profit margin when the backend exposes a reporting/financial-summary API; otherwise placeholder or link to dashboard.

This doc is the single reference for “what to show on the report page” in maagi-ui-final.
