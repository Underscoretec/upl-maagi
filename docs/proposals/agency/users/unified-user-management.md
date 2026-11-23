# Proposal: Unified User Management Hub for Agency Users

**Author:** Agency Platform Team
**Date:** 2026-03-28
**Status:** Draft
**Module:** Agency Management (Frontend + Backend)

---

## 1. Problem Statement

User management within an agency is fragmented across four separate views, each located in a different navigation section with inconsistent feature sets. Agency administrators and managers must navigate to different parts of the application to manage different categories of people, with no unified search, no consistent bulk operations, and no cross-category visibility.

This fragmentation leads to:

- **Discoverability issues**: New users struggle to find where a specific person type is managed.
- **Inconsistent UX**: Bulk operations, filtering, and export capabilities vary by category with no clear rationale.
- **No cross-category overview**: There is no single place to see how many people are associated with an agency or to search across all categories.
- **Redundant navigation patterns**: Each section reinvents its own table, filter, and action patterns.

---

## 2. Current State Analysis

### 2.1 Existing Views

| Category | Route | Navigation Section | Key Features |
|---|---|---|---|
| **Owners** | `/agency/property-owners` | Client Management | List, filter by status, bulk deactivate, export CSV |
| **Renters** | `/renters` (with sub-views: `/renters/active`, `/renters/applicants`, `/renters/past`) | Own top-level section | Lifecycle sub-views, individual actions, no bulk ops, no export |
| **Contractors/Vendors** | `/agency/maintenance/contractors` | Maintenance (nested) | List, filter by trade/availability, no bulk ops, limited export |
| **Staff** | `/operations/staff` | Operations | List, role assignment, department filter, bulk role update, export |

### 2.2 Feature Inconsistencies

| Feature | Owners | Renters | Vendors | Staff |
|---|---|---|---|---|
| List with pagination | Yes | Yes | Yes | Yes |
| Column sorting | Yes | Partial | No | Yes |
| Status filtering | Yes | Via sub-views | By availability | By role |
| Text search | Name, email | Name only | Name, trade | Name, email, role |
| Bulk select | Yes | No | No | Yes |
| Bulk deactivate | Yes | No | No | No |
| Bulk role/status change | No | No | No | Yes |
| CSV/Excel export | Yes | No | Partial (CSV only) | Yes |
| Inline quick actions | Edit, deactivate | View profile | View profile | Edit, deactivate |
| Add new | Yes | Via application flow | Yes | Yes |

### 2.3 Backend API Patterns

Each category uses its own set of endpoints with different response shapes:

- Owners: `GET /api/v1/agency/property-owners` (paginated, filterable)
- Renters: `GET /api/v1/renters?status=active` (paginated, status-based)
- Vendors: `GET /api/v1/maintenance/contractors` (paginated, trade-filterable)
- Staff: `GET /api/v1/operations/staff` (paginated, role-filterable)

There is no unified query endpoint or aggregation endpoint for cross-category counts.

---

## 3. Proposed Solution: "People" Hub

Introduce a unified **People** hub accessible from the main sidebar navigation. This hub provides a single entry point for managing all people associated with an agency, while preserving the existing dedicated views for deep domain-specific workflows.

### 3.1 Hub Structure

```
/agency/people
  /agency/people/staff          -- Staff tab (default for agency admins)
  /agency/people/owners         -- Property owners tab
  /agency/people/renters        -- Renters tab
  /agency/people/vendors        -- Vendors/contractors tab
```

### 3.2 Hub Dashboard (Landing View)

The landing view at `/agency/people` displays:

- **Quick stats cards**: Total count per category (staff, owners, renters, vendors) with trend indicators (new this month).
- **Cross-category search bar**: Search by name, email, or phone across all categories. Results grouped by category.
- **Recent activity feed**: Last 10 user-related events across all categories (new registrations, deactivations, role changes).
- **Quick action buttons**: "Add Staff", "Add Owner", "Add Vendor" (renter creation flows through application process).

### 3.3 Consistent Tab Features

Each tab (Staff, Owners, Renters, Vendors) will share a common set of features built on a single reusable `PeopleTable` component:

- **Filtering**: Consistent filter bar with category-specific filters (status, role, trade, lease status) plus shared filters (date added, search text).
- **Bulk operations**: Select-all, bulk deactivate, bulk export, bulk tag/label (all tabs).
- **Export**: CSV and Excel export with column selection (all tabs).
- **Column sorting**: All visible columns sortable (all tabs).
- **Inline actions**: Consistent action menu (View, Edit, Deactivate/Reactivate, Send message) plus category-specific actions.
- **Pagination**: Consistent cursor-based pagination with configurable page size.

### 3.4 Deep Links to Existing Views

The People hub does not replace the existing domain-specific views. Instead, each person row in the hub links to the appropriate detailed view:

- Renter row links to `/renters/{id}` for lifecycle management (applications, lease details, payment history).
- Vendor row links to `/agency/maintenance/contractors/{id}` for work order history, availability calendar.
- Owner row links to `/agency/property-owners/{id}` for property portfolio, financial summaries.
- Staff row links to `/operations/staff/{id}` for role management, department assignment.

### 3.5 Backend Changes

#### New Aggregation Endpoint

```
GET /api/v1/agency/people/stats
Response: {
  "data": {
    "staff": { "total": 12, "active": 10, "new_this_month": 2 },
    "owners": { "total": 45, "active": 42, "new_this_month": 3 },
    "renters": { "total": 128, "active": 115, "new_this_month": 8 },
    "vendors": { "total": 23, "active": 20, "new_this_month": 1 }
  }
}
```

#### Cross-Category Search Endpoint

```
GET /api/v1/agency/people/search?q=smith&categories=staff,owners,renters,vendors&limit=10
Response: {
  "data": {
    "results": [
      { "category": "renter", "id": "...", "name": "John Smith", "email": "...", "status": "active" },
      { "category": "owner", "id": "...", "name": "Jane Smith", "email": "...", "status": "active" }
    ],
    "counts": { "staff": 0, "owners": 1, "renters": 1, "vendors": 0 }
  }
}
```

#### Standardized List Endpoints

Ensure all four existing list endpoints support a consistent query interface:

- `page`, `page_size` for pagination
- `sort_by`, `sort_order` for sorting
- `search` for text search (name, email)
- `status` for status filtering
- `export_format` (csv, xlsx) for inline export

This may require updating the Vendors and Renters endpoints to match the pattern already established by Owners and Staff.

#### Domain Layer

Introduce a `PeopleQueryService` in the application layer that orchestrates queries across the `user`, `property` (owners), `rental` (renters), and `maintenance` (vendors) modules. This service does not own any domain entities but acts as a read-side aggregator following CQRS principles.

```
internal/modules/agency/application/queries/
  people_stats_query.go
  people_search_query.go
```

---

## 4. Navigation Changes

### Current Navigation (Agency Dashboard)

```
Dashboard
Client Management
  Property Owners
  ...
Renters
  Active Renters
  Applicants
  Past Renters
Maintenance
  Contractors
  ...
Operations
  Staff
  ...
```

### Proposed Navigation

```
Dashboard
People                          <-- NEW top-level item
  Overview                      <-- Hub dashboard
  Staff
  Owners
  Renters
  Vendors
Client Management               <-- Owners link removed (redirects to People > Owners)
  ...
Renters                         <-- Kept for deep lifecycle views
  Active Renters
  Applicants
  Past Renters
Maintenance                     <-- Contractors link removed (redirects to People > Vendors)
  ...
Operations                      <-- Staff link removed (redirects to People > Staff)
  ...
```

The existing dedicated section routes remain functional and accessible via deep links from the People hub. The removed sidebar links are replaced with redirects so bookmarks and shared links continue to work.

---

## 5. Implementation Phases

### Phase 1: Foundation (2-3 weeks)

- Create the `PeopleTable` reusable component with consistent filtering, sorting, pagination, bulk select, and export.
- Build the `/agency/people` route structure and tab navigation.
- Implement the Staff tab using the new `PeopleTable` component, migrating data from the existing Staff view.
- Add the "People" item to the sidebar navigation.
- Backend: Standardize query parameters across all four list endpoints.

### Phase 2: Category Tabs (2-3 weeks)

- Implement Owners, Renters, and Vendors tabs using `PeopleTable`.
- Add category-specific columns and filters for each tab.
- Implement consistent bulk operations (deactivate, export) for all tabs.
- Backend: Ensure all list endpoints support the standardized interface.
- Update navigation: add redirects from old locations to People hub tabs.

### Phase 3: Hub Dashboard and Search (1-2 weeks)

- Build the hub landing page with quick stats cards.
- Backend: Implement `/api/v1/agency/people/stats` aggregation endpoint.
- Backend: Implement `/api/v1/agency/people/search` cross-category search endpoint.
- Build the cross-category search bar with grouped results.
- Add recent activity feed (sourced from existing domain events via NATS).

### Phase 4: Polish and Migration (1 week)

- Add e2e tests for the People hub (all tabs, search, bulk ops).
- Update translations (en/fr) for all new navigation items and hub content.
- Performance testing: ensure hub dashboard loads within 3s target.
- Documentation and team walkthrough.

---

## 6. UI/UX Considerations

### 6.1 Role-Based Tab Visibility

Not all roles should see all tabs. Tab visibility follows the existing RBAC model:

| Tab | ADMIN_DASHBOARD | AGENCY_DASHBOARD | PROPERTY_DASHBOARD | FINANCIAL_DASHBOARD | OWNER_PORTAL | VENDOR_PORTAL | RENTER_PORTAL |
|---|---|---|---|---|---|---|---|
| Staff | Yes | Yes | No | No | No | No | No |
| Owners | Yes | Yes | Yes | Yes (read-only) | No | No | No |
| Renters | Yes | Yes | Yes | Yes (read-only) | No | No | No |
| Vendors | Yes | Yes | Yes | No | No | No | No |

External portals (Owner, Vendor, Renter) do not have access to the People hub. The hub is an internal agency management tool.

Implementation uses the existing `PermissionGuard` component:

```vue
<PermissionGuard requires-permission="people:staff:read">
  <TabPanel name="staff">...</TabPanel>
</PermissionGuard>
```

### 6.2 Responsive Design

- **Desktop**: Full table with all columns, side-by-side stats cards on hub dashboard.
- **Tablet**: Condensed table (hide less important columns), stacked stats cards.
- **Mobile**: Card-based list view instead of table, single-column stats, bottom sheet for bulk actions.

### 6.3 Accessibility

- Tabs follow WAI-ARIA tab pattern with keyboard navigation.
- Bulk select checkboxes have proper labels and announce selection count.
- Stats cards use semantic headings and ARIA live regions for dynamic counts.
- Cross-category search results are grouped with proper heading hierarchy.

### 6.4 Internationalization

All new UI strings must be added to both `en/` and `fr/` translation files under a new `people` namespace:

```json
{
  "people": {
    "hub_title": "People",
    "tabs": { "staff": "Staff", "owners": "Owners", "renters": "Renters", "vendors": "Vendors" },
    "stats": { "total": "Total", "active": "Active", "new_this_month": "New this month" },
    "search_placeholder": "Search across all people...",
    "bulk": { "deactivate": "Deactivate selected", "export": "Export selected" }
  }
}
```

---

## 7. Alternative Approaches Considered

### 7.1 Fix Existing Views Only (Minimal Approach)

**Description**: Standardize filtering, bulk ops, and export across the four existing views without creating a hub. Add a global search that returns results across categories.

**Pros**: Less development effort. No navigation changes. Minimal risk of disrupting existing workflows.

**Cons**: Does not solve discoverability. Users still need to know where each category lives. No unified overview or cross-category stats. Misses the opportunity to establish a consistent component library for people management.

**Verdict**: Rejected. Fixes symptoms but not the root problem.

### 7.2 Full Consolidation (Replace All Views)

**Description**: Move all user management into the People hub and remove the dedicated views entirely. Renter lifecycle management, vendor work order views, and owner portfolio views would all live within the hub.

**Pros**: Single source of truth. No duplicate navigation paths.

**Cons**: The hub would become bloated with domain-specific workflows that don't belong in a general people list. Renter lifecycle management (applications, lease signing, move-in/move-out) is fundamentally different from a people directory. Vendor availability calendars and work order assignment are maintenance-domain concerns. Forcing these into a generic hub degrades the UX for specialized tasks.

**Verdict**: Rejected. Over-consolidation sacrifices domain clarity.

### 7.3 Proposed Approach (Hub + Deep Links)

**Description**: Create a lightweight People hub for cross-category overview, search, and consistent list management. Keep existing dedicated views for deep domain-specific workflows. Link from hub rows to dedicated views.

**Pros**: Solves discoverability and consistency without sacrificing domain-specific UX. Incremental implementation. Existing bookmarks and workflows remain functional.

**Cons**: Moderate development effort. Two paths to reach the same data (hub tab vs. dedicated section). Requires maintaining redirects.

**Verdict**: Selected. Best balance of UX improvement and implementation pragmatism.

---

## Appendix: Component Architecture

```
src/
  components/
    people/
      PeopleTable.vue            -- Reusable table with filter, sort, bulk, export
      PeopleStatsCard.vue        -- Quick stats card component
      PeopleCrossSearch.vue      -- Cross-category search bar + results
      PeopleActivityFeed.vue     -- Recent activity feed
  views/
    agency/
      people/
        PeopleHub.vue            -- Hub layout with tabs
        PeopleOverview.vue       -- Landing dashboard
        PeopleStaffTab.vue       -- Staff tab content
        PeopleOwnersTab.vue      -- Owners tab content
        PeopleRentersTab.vue     -- Renters tab content
        PeopleVendorsTab.vue     -- Vendors tab content
  composables/
    usePeopleQuery.ts            -- Shared query logic for people endpoints
    usePeopleBulkActions.ts      -- Bulk operation logic
    usePeopleExport.ts           -- Export logic (CSV, Excel)
```
