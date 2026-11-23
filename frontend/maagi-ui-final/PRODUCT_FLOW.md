# MAAGI — Complete Product Walkthrough

> Generated from the Vue 3 frontend codebase at `frontend/maagi-ui-final/`.
> Every screen, action, and flow below is derived from actual route definitions, page components, stores, API services, navigation configs, and permission guards.
> Last updated: 2026-03-01

---

# Table of Contents

1. [System Overview](#1-system-overview)
2. [Role Architecture & Permissions](#2-role-architecture--permissions)
3. [Feature Flags](#3-feature-flags)
4. [Navigation Map](#4-navigation-map)
5. [Master Walkthrough](#5-master-walkthrough)
6. [Authentication & Onboarding](#6-authentication--onboarding)
7. [Dashboard (HomePage)](#7-dashboard-homepage)
8. [Owner Management](#8-owner-management)
9. [Property Management](#9-property-management)
10. [Unit Management](#10-unit-management)
11. [Renter Management](#11-renter-management)
12. [Prospect Management](#12-prospect-management)
13. [Lease Management](#13-lease-management)
14. [Engagement Management](#14-engagement-management)
15. [Financial & Accounting](#15-financial--accounting)
16. [Payment Processing](#16-payment-processing)
17. [Payment Waves (Owner Payouts)](#17-payment-waves-owner-payouts)
18. [Invoice Management](#18-invoice-management)
19. [Maintenance](#19-maintenance)
20. [Sales & Listings](#20-sales--listings)
21. [Scheduling](#21-scheduling)
22. [Property Tax](#22-property-tax)
23. [Documents & Templates](#23-documents--templates)
24. [Document Generation](#24-document-generation)
25. [Data Import](#25-data-import)
26. [Reports & Analytics](#26-reports--analytics)
27. [User & Role Administration](#27-user--role-administration)
28. [Agency Operations & Team Management](#28-agency-operations--team-management)
29. [Settings & Configuration](#29-settings--configuration)
30. [Admin Panel (System Administrators)](#30-admin-panel-system-administrators)
31. [Renter Self-Service Portal](#31-renter-self-service-portal)
32. [Owner Self-Service Portal](#32-owner-self-service-portal)
33. [Communication & Notifications](#33-communication--notifications)
34. [Draft Approvals](#34-draft-approvals)
35. [Reality Simulation Scenario](#35-reality-simulation-scenario)
36. [Complete User Journey Timeline](#36-complete-user-journey-timeline)
37. [Edge Cases & Risk Areas](#37-edge-cases--risk-areas)
38. [Entity Relationship Map](#38-entity-relationship-map)
39. [State Transition Reference](#39-state-transition-reference)

---

# 1. System Overview

MAAGI is a multi-tenant property management SaaS platform. Each **tenant** (called an "agency" or "organization") gets an isolated workspace with its own owners, properties, renters, leases, and financial records.

The frontend is a Vue 3 + TypeScript SPA using:
- **Pinia** for state management (auth, featureFlags, leaseStore, engagementStore, accountStore, etc.)
- **Vue Router** with role/permission/feature-flag guards
- **Tailwind CSS** for UI (shadcn/vue component library)
- **Axios** (`apiClient`) hitting a Go REST API at `/api/v1/*`
- **WebSocket** for real-time dashboard KPIs and bulk-import progress
- **i18next-vue** for English/French localization
- **ApexCharts** for revenue/occupancy charts
- **FullCalendar v6** for schedule calendar views
- **Leaflet** for property map views in sales listings

### Application Shell

`AppLayout.vue` wraps all authenticated pages. It renders:
- **SidebarLayout** — collapsible left sidebar (260 px expanded, 64 px collapsed) with role-aware navigation groups
- **AppHeader** — top bar with breadcrumbs, language switcher (EN/FR), notification bell, user avatar/menu
- **Main content area** — `<RouterView>` for the active page
- **Toast container** — global success/error notifications (sonner)

The sidebar navigation is **entirely dynamic** based on the user's role:
- **Agency roles** see: Overview, Property Management, People, Finance, Leasing, Operations, Administration
- **System admins** see: Organizations, Users, Roles, Permissions, Security
- **Owners** see: Dashboard, Properties, Financial, Tax, Documents, Messages
- **Renters** see: Dashboard, Payments, Maintenance, Lease, Documents, Messages

Feature-flagged modules (Tax, Sales, Prospects, Scheduling, Communication) are hidden from the sidebar when disabled.

---

# 2. Role Architecture & Permissions

The system defines **canonical roles** that determine UI access:

| Canonical Role | Category | Sidebar Profile | Home Route |
|---|---|---|---|
| `platform_admin` / `system_admin` | system | Admin navigation | `/admin/overview` (or `/audit-trail`) |
| `agency_admin` | agency | Full agency navigation | `/` (HomePage) |
| `agency_manager` | agency | Full agency navigation | `/` |
| `property_manager` | agency | Agency navigation | `/` |
| `finance_manager` | agency | Agency navigation | `/` |
| `leasing_agent` | agency | Agency navigation | `/` |
| `property_owner` | external | Owner portal navigation | `/owner-dashboard` |
| `renter` | external | Renter portal navigation | `/renter-dashboard` |

### Permission Model

**Domain-based access control** with 16 domains: DASHBOARD, PROPERTIES, OWNERS, RENTERS, PROSPECTS, LEASES, MAINTENANCE, FINANCE, DOCUMENTS, SCHEDULES, SALES, TEAM, SETTINGS, TAX, REPORTS, AGENCY_OPERATIONS_OVERVIEW.

Access levels per domain: **FULL** (read+write), **READ** (read-only), **NONE** (denied), **OWN** (own resources only), **ASSIGNED** (assigned items only).

**Permission checking patterns:**
- `can('permission:slug')` — optimistic UI hint (from role matrix)
- `safeCan('permission:slug')` — authoritative (after API 403 check)
- `isDenied('permission:slug')` — true after backend returned 403
- `record403Permission('slug')` — record denial from API call

**Route guards:**
- All non-public routes require authentication (global `beforeEach`)
- System admins are **blocked** from agency-only routes and redirected to admin area
- Owners at `/` redirect to `/owner-dashboard`
- Renters at `/` redirect to `/renter-dashboard`
- Team management routes require `canManageTeam`
- Feature-flagged routes redirect to home when module disabled

---

# 3. Feature Flags

The `featureFlags.ts` config + `featureFlagsStore` controls module availability:

| Flag | Default | Controls |
|---|---|---|
| `salesModuleEnabled` | false | Sales pipeline, listings routes |
| `taxModuleEnabled` | false | Property tax routes |
| `analyticsModuleEnabled` | true | Analytics dashboard |
| `bulkImportEnabled` | true | Bulk import functionality |
| `prospectManagementEnabled` | false | Prospect management routes |
| `schedulingModuleEnabled` | false | Scheduling routes |
| `communicationCenterEnabled` | false | Communication center route |
| `vendorPortalEnabled` | false | Vendor portal |
| `webauthnEnabled` | false | Passkey authentication |
| `twoFactorEnabled` | false | 2FA |
| `oauthEnabled` | false | OAuth login |
| `magicLinkEnabled` | true | Magic link authentication |

Flags can be overridden via `VITE_FEATURE_*` environment variables.

**Router integration:** Routes for tax, sales, prospects, and communication are gated by feature flags. If the flag is off, navigation to those routes redirects to home.

**Sidebar integration:** Navigation items for flagged modules are conditionally rendered.

---

# 4. Navigation Map

```
Login (/login)
 │
 ├── System Admin ──→ /audit-trail (or /admin/overview)
 │   ├── Organizations (/admin/organizations, /admin/organizations/:id)
 │   ├── Platform Users (/admin/users)
 │   ├── Roles (/roles, /roles/:id)
 │   ├── Permissions Matrix (/permissions/matrix)
 │   └── Security (/admin/security)
 │
 ├── Agency Admin / Property Manager ──→ / (HomePage dashboard)
 │   ├── Property Management
 │   │   ├── Properties (/properties → /properties/:id → /properties/create)
 │   │   ├── Property Owners Hub (/property-owners → owners list, /property-owners/groups)
 │   │   ├── Owner Detail (/owner-management/:id → /owner-management/:id/edit)
 │   │   ├── Owner Onboarding (/owner-management/onboard)
 │   │   ├── Owner Financial (/owner-management/:ownerId/financial)
 │   │   ├── Owner Statements (/owner-management/:ownerId/statements/:statementId)
 │   │   ├── Engagements (/engagements → /engagements/:id → /engagements/create)
 │   │   └── Owner Agreements (/agency/owner-agreements)
 │   ├── People
 │   │   ├── Renters (/renter-management → /renter-management/:id)
 │   │   ├── Renter Onboarding (/renter-management/onboard)
 │   │   └── Prospects (/prospect-management → /prospect-management/:id) [flag]
 │   ├── Leasing
 │   │   ├── Lease Dashboard (/lease-management/dashboard)
 │   │   ├── Leases (/lease-management → /lease-management/:id → /lease-management/create)
 │   │   └── Rent Payments (/lease-management/rent-payments)
 │   ├── Finance
 │   │   ├── Payments (/payments)
 │   │   ├── Invoices (/invoices → /invoices/:id)
 │   │   ├── Accounts (/accounts → /accounts/:type/:id)
 │   │   ├── Payment Waves (/owner-management/payment-waves)
 │   │   └── Property Tax (/property-tax/*) [flag]
 │   ├── Operations
 │   │   ├── Maintenance Requests (/maintenance/requests)
 │   │   ├── Work Orders (/maintenance/work-orders)
 │   │   ├── Contractors (/maintenance/contractors)
 │   │   └── Schedules (/schedules, /schedules/calendar) [flag]
 │   ├── Sales (/sales/pipeline, /sales/listings/*) [flag]
 │   ├── Documents
 │   │   ├── Documents (/documents)
 │   │   ├── Generate (/documents/generate → /lease, /invoice, /receipt, /statement, /termination, /renewal)
 │   │   └── Templates (/administration/templates, /documents/templates/create)
 │   ├── Administration
 │   │   ├── Agency Operations (/agency-operations) — team, invitations
 │   │   ├── Roles (/roles)
 │   │   ├── Audit Trail (/audit-trail)
 │   │   ├── Import History (/import-history)
 │   │   ├── Draft Approvals (/draft-approvals)
 │   │   └── Reports (/reports)
 │   ├── Settings (/settings/profile, /settings/branding)
 │   ├── Notifications (/notifications)
 │   └── Communication (/communication) [flag]
 │
 ├── Owner ──→ /owner-dashboard
 │   ├── Properties (/properties — owner view)
 │   ├── Property Detail (/owner-property/:id)
 │   ├── Financial (/owner-financial)
 │   ├── Tax Center (/owner-tax) [flag]
 │   ├── Documents (/documents — owner view → /owner-document/:id)
 │   └── Messages/Announcements (placeholders)
 │
 └── Renter ──→ /renter-dashboard
     ├── Invoices (/renter-invoices)
     ├── Payment (/payment/:id)
     ├── Payment History (/renter-payment-history)
     ├── Maintenance (/renter-maintenance, /renter/maintenance/requests/create)
     ├── Lease (overview, renewal, move-in, move-out — placeholders)
     ├── Documents (statements, receipts — placeholders)
     └── Messages/Notifications (placeholders)
```

---

# 5. Master Walkthrough

This simulates an **agency admin** of a property management company named "Mahi Tech" using MAAGI from the very first login.

### Phase 1: First Login
1. Open app → redirected to `/login`.
2. Enter email + password → Sign in.
3. Land on `/` (HomePage dashboard). Dashboard shows zeros — no data yet.

### Phase 2: Set Up the Business
4. Navigate to `/owner-management/onboard` → 7-step wizard → Create first property owner.
5. Navigate to `/properties/create` → Multi-step form → Create first property with units.
6. Navigate to `/engagements/create` → Create management agreement (owner ↔ agency).

### Phase 3: Tenant Onboarding
7. Navigate to `/renter-management/onboard` → 7-step wizard → Create first renter.
8. Navigate to `/lease-management/create` → 5-step wizard (property → unit → renter → terms → charges → review) → Create lease.
9. System updates unit status to "Occupied", creates renter account.

### Phase 4: Day-to-Day Operations
10. Record rent payments via `/payments` or lease detail page.
11. Handle maintenance requests from `/maintenance/requests`.
12. View financial accounts at `/accounts`.
13. Generate documents (invoices, receipts, statements) from `/documents/generate`.
14. View reports at `/reports`.
15. Manage team at `/agency-operations`.

---

# 6. Authentication & Onboarding

## 6.1 Login Page

| Attribute | Value |
|---|---|
| **Route** | `/login` |
| **Component** | `LoginPage.vue` |
| **Guard** | Redirects to home if already authenticated |

### Visual Layout

Centered card on a light background. Contains:
- MAAGI logo at top
- Email input field with validation
- Password input with show/hide toggle
- "Remember me" checkbox
- "Sign in" button (disabled until valid)
- "Forgot password?" link → `/forgot-password`
- Conditional auth buttons based on feature flags:
  - "Sign in with passkey" (when `webauthnEnabled`)
  - "Sign in with magic link" (when `magicLinkEnabled`)
- Language switcher (EN/FR)

### User Actions
- Enter email → Enter password → Click "Sign in"
- Click "Forgot password?" → navigates to `/forgot-password`
- Toggle password visibility
- Switch language

### API Calls

| Method | Endpoint | When | Why |
|---|---|---|---|
| POST | `/auth/login` | Form submit | Authenticate with email + password |
| GET | `/auth/me` | After login success | Fetch full user profile with roles |

### Sequence Flow

```
USER enters email and password → clicks "Sign in"
→ Frontend validates email format, password non-empty
→ Frontend calls POST /auth/login { email, password }
→ Backend returns { access_token, refresh_token, user, expires_in }
→ Frontend stores tokens in auth store + localStorage
→ Frontend calls GET /auth/me (get full profile with roles)
→ Frontend determines canonical role from primaryRole.slug
→ Frontend redirects based on role:
    - property_owner → /owner-dashboard
    - renter → /renter-dashboard
    - platform_admin/system_admin (no agency role) → /audit-trail
    - agency roles → / (HomePage)
```

### Validation
- Email: required, valid email format
- Password: required, non-empty
- Submit button disabled until both fields valid

### Error Handling
- Invalid credentials → error toast notification
- Network error → error toast with retry suggestion
- Button shows spinner during API call, disabled during loading

---

## 6.2 Forgot Password / Reset Password

| Route | Component | Purpose |
|---|---|---|
| `/forgot-password` | `ForgotPasswordPage.vue` | Request password reset email |
| `/reset-password` | `ResetPasswordPage.vue` | Set new password from email link |

### Flow
```
USER clicks "Forgot password?" on login
→ Enters email on /forgot-password
→ Frontend calls POST /auth/forgot-password
→ User receives email with reset link
→ User clicks link → /reset-password?token=xxx
→ User enters new password + confirmation
→ Frontend calls POST /auth/reset-password { token, password }
→ Success → redirect to /login
```

---

## 6.3 Magic Link & Invitation Accept

| Route | Component | Purpose |
|---|---|---|
| `/auth/verify` | `MagicLinkVerifyPage.vue` | Verify magic link token from email |
| `/invitations/accept` | `InvitationAcceptPage.vue` | Accept team invitation and set up account |

---

## 6.4 Onboarding Setup Wizard

| Route | Component |
|---|---|
| `/onboarding/welcome` | `OnboardingWelcomePage.vue` |
| `/onboarding/setup` | `OnboardingSetupPage.vue` |
| `/onboarding/team` | `OnboardingTeamPage.vue` |

Steps: Welcome → Agency basics → Team invitations → Complete.

---

# 7. Dashboard (HomePage)

| Attribute | Value |
|---|---|
| **Route** | `/` |
| **Component** | `HomePage.vue` (635 lines) |
| **Guard** | `requireAuth` + role-based redirect |
| **Who sees it** | Agency roles only (owners/renters/system admins redirected) |

### Visual Layout

**Page title:** "Overview" with PageTitle component.

**Main KPIs Card (top):** Large card with two primary metrics side by side, separated by a vertical border:
- **Left:** Managed Properties count (large 4xl bold number) with Building2 icon on blue background
- **Right:** Rented Properties count (large 4xl bold number) with Key icon on teal background
- Skeleton loaders shown while loading

**KPI Grid (4 cards):** Below the main card, a responsive grid:
1. **Available Properties** — count with Home icon
2. **Property Owners** — count with Users icon
3. **Prospects** — count with UserPlus icon (blue)
4. **Maintenance Requests** — count with Wrench icon (amber)

**Insights Card:** Revenue trend area chart (ApexCharts) showing monthly revenue over time. Has period selector and shows revenue in XOF/FCFA.

**Revenue & Listings Section:** Two-column layout:
- **Left:** ListingsSection — overdue payments and expiring leases
- **Right:** UpcomingSchedulesWidget — next scheduled events

**Real-time updates:** Dashboard subscribes to `useDashboardRealtime()` for live KPI refreshes via WebSocket/event bus.

### User Actions
- View all KPIs at a glance
- Click any KPI card area to mentally navigate (cards are informational, not clickable links)
- View revenue chart with different time periods
- See overdue payments requiring attention
- See upcoming schedule events

### API Calls

| Method | Endpoint | When | Why |
|---|---|---|---|
| GET | `/owners` (count) | Page load | Property owners KPI (with 403 tracking) |
| GET | `/properties` (count) | Page load | Managed properties KPI (with 403 tracking) |
| GET | `/rental/leases` (count) | Page load | Active leases KPI (with 403 tracking) |
| GET | `/properties?status=rented` (count) | Page load | Rented properties KPI |
| GET | `/properties?status=available` (count) | Page load | Available properties KPI |
| GET | `/maintenance/requests` (count) | Page load | Maintenance requests KPI |
| GET | `/prospects` (count) | Page load | Prospects KPI |
| GET | `/reporting/kpi-dashboard` | Page load | Consolidated KPI data |
| GET | `/revenue/stats` | Page load | Revenue for insights card |
| GET | `/revenue/time-series` | Page load | Revenue chart data |
| GET | `/rental/payments` | Fallback | If revenue stats returns 0, aggregates from payments |
| WS | Real-time subscription | Persistent | Live KPI updates |

### Loading Behavior
- Skeleton loaders on each KPI number while `isLoading = true`
- Skeleton loaders on each label text
- Charts show empty state until data arrives

### Business Logic
The dashboard provides the agency admin with an instant snapshot of their portfolio health:
- **Occupancy** = rented / total managed
- **Revenue** = sum of paid rental payments for period
- **Fallback revenue calculation**: If `/revenue/stats` returns 0, the frontend paginates through ALL rental payments client-side, filters by paid/partial status, and sums amounts

### Permissions
- Each KPI call tracks 403 responses via `record403Permission()`
- If a domain is denied (e.g., owners:read returns 403), the KPI shows "—" instead of a number
- The `deniedOwners`, `deniedProperties`, `deniedLeases` flags track which KPIs the user cannot see

---

# 8. Owner Management

## 8.1 Property Owners Hub

| Attribute | Value |
|---|---|
| **Route** | `/property-owners` |
| **Component** | `PropertyOwnersHubPage.vue` → wraps `OwnerManagementPage.vue` |

The hub is a tab container with a single tab ("Property Owners") that renders the owner list. A second tab route exists for groups: `/property-owners/groups`.

## 8.2 Owner List

| Attribute | Value |
|---|---|
| **Route** | `/property-owners` (nested) or `/owner-management` |
| **Component** | `OwnerManagementPage.vue` |
| **Guard** | `requireAuth` |

### Visual Layout

**Breadcrumb:** Property Owners

**Toolbar:** Search input (fuzzy search by name/email), "Filters" button (opens FilterSheet), "Onboard Owner" button (green, disabled if `isDenied('owners:write')`).

**Import dropdown:** Menu with options:
- Import Owners Only
- Import Owners + Properties
- Import Owners + Renters

**Filter Sheet (slide-in panel):**
- Status dropdown: All, Active, Inactive
- Type dropdown: All, Individual, Company, Trust, Partnership, Joint Tenancy
- Invitation Status: All, Pending, Accepted, None, Expired
- Property filter: PropertySearchPicker component
- Date range filter

**Active Filter Chips:** Below toolbar, showing currently applied filters with X to remove.

**Bulk Selection:** Checkbox per row + "Select All" toggle. When selected, bulk action bar appears with:
- Bulk Activate / Deactivate buttons
- Selected count display

**Table columns:**
| Column | Content |
|---|---|
| Checkbox | Selection toggle |
| Name | Owner name (first + last or company name) |
| Type | Badge (individual/company/trust/partnership/joint_tenancy) |
| Email | Email address |
| Phone | Phone number |
| Properties | Count of associated properties |
| Invitation | Status badge (pending/accepted/none/expired) |
| Status | Badge (Active green / Inactive gray) |
| Actions | ActionsMenu: View, Edit, Send Invitation, Deactivate/Activate, Delete |

**Pagination:** Page controls at bottom.

**Empty state:** "No owners found" message.

**Lock Overlay:** If `isDenied('owners:read')`, entire page shows lock icon with "Ask your manager" message.

### User Actions
- Search owners (fuzzy by name/email, client-side with 200+ fetch limit)
- Filter by status, type, invitation status, property, date range
- Click "Onboard Owner" → `/owner-management/onboard`
- Click row → `/owner-management/:id`
- Actions menu: View, Edit, Send Invitation, Activate/Deactivate, Delete
- Bulk select → Bulk activate/deactivate
- Import owners (3 import types via modals)

### API Calls

| Method | Endpoint | When | Why |
|---|---|---|---|
| GET | `/owners?page=&page_size=&status=&type=&search=` | Page load, filter/search change | List owners |
| POST | `/owners/:id/send-invitation` | Send Invitation action | Email portal invitation to owner |
| PATCH | `/owners/bulk-status` | Bulk action | Activate/deactivate multiple owners |
| DELETE | `/owners/:id` | Delete confirmed | Remove owner (rejects if active properties) |

### Sequence Flow

```
USER navigates to /property-owners
→ Frontend calls GET /owners (with pagination)
→ If 403 → record permission, show lock overlay
→ Table renders with owner data
→ USER types in search box
→ Frontend fetches up to 200 owners, filters client-side (fuzzy match)
→ Table updates with matching results
→ USER clicks "Onboard Owner"
→ Frontend navigates to /owner-management/onboard
```

---

## 8.3 Owner Onboarding (7-Step Wizard)

| Attribute | Value |
|---|---|
| **Route** | `/owner-management/onboard` |
| **Component** | `OwnerOnboardingPage.vue` |

### Visual Layout

**Step progress bar:** 7 numbered circles with labels: Type → Info → Contact → Address → Tax → Banking → Review

**Step 1 — Owner Type:** Radio cards with icons:
- Individual (person icon, description: "A single person owning property")
- Company (building icon, description: "A registered business entity")

**Step 2 — Basic Information (conditional on type):**
- Individual: First name*, last name*, date of birth, national ID number, ID type
- Company: Company name*, registration number*, tax ID, representative name

**Step 3 — Contact Information:**
- Email* (validated), phone* (validated), secondary phone
- Preferred contact method (email/phone/sms)
- Preferred language (en/fr)

**Step 4 — Address:**
- Street address*, city*, region/state*, postal code, country* (default: Côte d'Ivoire)

**Step 5 — Tax Information (optional):**
- Tax ID number, tax regime, VAT registered toggle

**Step 6 — Banking Information (optional):**
- Bank name, account number, account holder name, branch code, SWIFT/BIC

**Step 7 — Review & Submit:**
- Summary of all entered data organized by section
- Edit links back to each step
- "Create Owner" submit button

**Navigation:** Back / Next buttons. Cannot advance until current step validates. Can go back freely.

### Validation
- Step 1: Type required
- Step 2: Name fields required
- Step 3: Email required + format, phone required
- Step 4: Street, city, region, country required
- Steps 5-6: All optional
- Submit disabled until all required steps pass

### API Calls

| Method | Endpoint | When | Why |
|---|---|---|---|
| POST | `/owners` | Final submit | Create owner with all collected data |

### Sequence Flow

```
USER clicks "Onboard Owner" from owner list
→ Wizard opens at Step 1
→ USER selects "Individual"
→ Clicks Next → Step 2
→ USER enters first name "Jean", last name "Kouassi"
→ Clicks Next → Step 3
→ USER enters email, phone
→ Clicks Next → Step 4
→ USER enters address in Abidjan
→ Clicks Next → Step 5 (tax — skips)
→ Clicks Next → Step 6 (banking — fills bank details)
→ Clicks Next → Step 7 (review)
→ USER reviews all data
→ Clicks "Create Owner"
→ Frontend calls POST /owners
→ Backend creates owner, returns owner object
→ Frontend shows success toast
→ Frontend emits owner:created event
→ Frontend navigates to /owner-management/:id
```

### Business Logic
Creating an owner establishes a property owner entity in the system. Owners are the people or companies whose properties the agency manages. They receive financial statements, payouts from rent collection, and can access the Owner Portal.

---

## 8.4 Owner Detail

| Attribute | Value |
|---|---|
| **Route** | `/owner-management/:id` |
| **Component** | `OwnerDetailPage.vue` |

### Visual Layout

**Breadcrumb:** Property Owners > {Owner Name}

**Header:** Owner name, type badge, status badge, "Send Invitation" button, Edit/Delete actions.

**Info Cards:** Personal info, contact details, address, banking info.

**Tabs:** Properties, Agreements, Financial, Documents, Activity.

### User Actions
- Edit → `/owner-management/:id/edit`
- Delete → confirmation dialog → DELETE `/owners/:id`
- Send invitation → POST `/owners/:id/send-invitation`
- Navigate to properties, financial detail
- View/download statements from Financial tab

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/owners/:id` | Page load |
| DELETE | `/owners/:id` | Delete confirmed |
| POST | `/owners/:id/send-invitation` | Send invitation click |

---

## 8.5 Owner Financial

| Attribute | Value |
|---|---|
| **Route** | `/owner-management/:ownerId/financial` or `/owner-financial` (portal) |
| **Component** | `OwnerFinancialPage.vue` |

### Visual Layout

**Owner header:** Name, profile info resolved from route param or portal context.

**Statements list:** Table of financial statements with:
- Statement period (start/end dates)
- Statement type
- Status
- Actions: View, Download

**Pagination.**

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/owners/:id/statements` | Page load |
| GET | `/owners/:id/statements/:statementId` | View statement |

---

## 8.6 Owner Statement Detail

| Attribute | Value |
|---|---|
| **Route** | `/owner-management/:ownerId/statements/:statementId` |
| **Component** | `OwnerStatementDetailPage.vue` |

### Visual Layout

**Tabs:** Income, Expenses, Adjustments

Each tab shows:
- Entry list (date, description, amount, status, approval status)
- "Add Entry" button
- Approval buttons for pending entries

**Add Entry Modal:** Type-specific form:
- Income: property, amount, description, payment date, reference
- Expense: category, amount, description, expense date, invoice number, vendor, requires_approval
- Adjustment: type, amount, description, adjustment date, reference

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/owners/:ownerId/statements/:statementId` | Page load |
| POST | `/owners/:ownerId/statements/:statementId/income` | Add income |
| POST | `/owners/:ownerId/statements/:statementId/expenses` | Add expense |
| POST | `/owners/:ownerId/statements/:statementId/adjustments` | Add adjustment |
| POST | `/owners/expenses/:expenseId/approve` | Approve expense |
| POST | `/owners/adjustments/:adjustmentId/approve` | Approve adjustment |

---

## 8.7 Owner Groups

| Attribute | Value |
|---|---|
| **Route** | `/property-owners/groups` |
| **Component** | `OwnerGroupsPage.vue` |

### Visual Layout

**Search input.** **"Create Group" button.**

**Group list:** Cards showing group name, type (manual/rule_based/hybrid), member count.

**Create/Edit Group Modal:**
- Group name*, description
- Group type (manual, rule_based, hybrid)
- For manual: owner search + multi-select to add members
- For rule_based: rule configuration

**Group Detail Modal:** Member list with remove option.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/owners/groups` | Page load |
| POST | `/owners/groups` | Create group |
| PUT | `/owners/groups/:id` | Update group |
| DELETE | `/owners/groups/:id` | Delete group |
| POST | `/owners/groups/:id/members` | Add members |
| DELETE | `/owners/groups/:id/members/:ownerId` | Remove member |

---

# 9. Property Management

## 9.1 Property List

| Attribute | Value |
|---|---|
| **Route** | `/properties` |
| **Component** | `PropertiesPage.vue` |

### Visual Layout

**Breadcrumb:** Properties

**Toolbar:** Search input, "Filters" button, Refresh button, View toggle (Table/Map), Import dropdown, "Create Property" button.

**View Toggle:** Two views:
- **Table view:** Standard data table
- **Map view:** `PropertyMapView` component with Leaflet markers

**Filter Sheet:** Status (all/available/rented/under_maintenance/sold/terminated), Type (apartment/house/commercial/villa/land/studio/duplex/other), City text input, Price range (min/max), Owner filter.

**Active Filter Chips.**

**Table columns:**
| Column | Content |
|---|---|
| Image | Property thumbnail (or ImagePlaceholder) |
| Property Code | Auto-generated code (e.g. "PROP-001") |
| Name | Property name |
| Type | Badge |
| City | Location |
| Units | Count |
| Monthly Rent | Amount in XOF |
| Status | Badge (Available green / Rented blue / Under Maintenance amber) |
| Actions | ActionsMenu: View, Edit, Change Status, Delete |

**Status Change Dialog:** `PropertyStatusChangeDialog` component for changing property status with reason.

**Pagination.**

**Owner-specific behavior:** If user is an owner (property_owner role), the page calls `ownerApi.getMyHome()` to resolve owner ID, then fetches only that owner's properties via `GET /properties/owner/:ownerId`.

### User Actions
- Search properties
- Filter by status, type, city, price range, owner
- Toggle table/map view
- Click "Create Property" → `/properties/create`
- Click row → `/properties/:id` (owners redirect to `/owner-property/:id`)
- Change status via dialog
- Delete with confirmation
- Bulk import

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/properties?page=&page_size=&status=&type=&city=&...` | Page load, filter change |
| GET | `/properties/owner/:ownerId` | Owner portal view |
| DELETE | `/properties/:id` | Delete confirmed |
| PATCH | `/properties/:id/status` | Status change |

---

## 9.2 Create Property

| Attribute | Value |
|---|---|
| **Route** | `/properties/create` (also `/properties/:id/edit` for editing) |
| **Component** | `CreatePropertyPage.vue` |

### Visual Layout

Multi-section form (not a strict wizard — single page with sections):

**Sections:**

1. **Owner Selection:** Owner dropdown (searchable). Required.

2. **Property Details:** Name*, type* (dropdown), description (textarea), year built.

3. **Location:** Street address*, city*, region*, postal code, country*, GPS coordinates (lat/lng optional).

4. **Units:** Managed via `ManageUnitsSheet` component (slide-in sheet):
   - Individual unit form: type, code, bedrooms (0-9), bathrooms (0-8), area, description
   - Bulk creation: count, type, name prefix, start number
   - Unit types: whole_property, apartment, studio, office, retail, warehouse, parking, storage

5. **Media:** Image upload area.

**Footer:** Cancel, "Save Property" button.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/owners` | Page load (populate owner dropdown) |
| POST | `/properties` | Create submit |
| PUT | `/properties/:id` | Edit submit |
| POST | `/properties/:id/units/bulk` | Create units |

### Sequence Flow

```
USER clicks "Create Property" from property list
→ Frontend navigates to /properties/create
→ Frontend loads owners (GET /owners) for dropdown
→ USER selects owner "Jean Kouassi"
→ USER enters name "Résidence Riviera", type "Apartment"
→ USER fills address: "12 Blvd de la République, Cocody, Abidjan"
→ USER opens unit sheet → adds 5 studios and 5 2-bedrooms via bulk creation
→ USER clicks "Save Property"
→ Frontend calls POST /properties with all data including units
→ Backend creates property + units
→ Frontend shows success toast
→ Frontend navigates to /properties/:id
```

---

## 9.3 Property Detail

| Attribute | Value |
|---|---|
| **Route** | `/properties/:id` |
| **Component** | `PropertyDetailPage.vue` |
| **Guard** | Owners redirected to `/owner-property/:id` |

### Visual Layout

**Breadcrumb:** Properties > {Property Name}

**Header:** Property name, code badge, status badge, Edit / Delete buttons.

**Tabs:**
| Tab | Content |
|---|---|
| **Overview** | Property details, location card, features, stats (total units, occupancy, monthly revenue) |
| **Engagements** | Management agreements for this property |
| **Units** | Unit list with add/edit/delete, bulk creation |
| **Leases** | Active/historical leases for this property's units |
| **Expenses** | `ExpenseList` component + "Record Expense" button |
| **Financials** | Financial summary, revenue, expenses |
| **Renters** | Current renters in this property |
| **Maintenance** | Maintenance requests for this property |
| **Documents** | Property documents |

### Record Expense

Available from Expenses tab or via route `/properties/:propertyId/expenses/record`.

**RecordExpenseModal fields:**
- Property (pre-filled from context)
- Expense type dropdown
- Category
- Description*
- Amount*, currency (XOF/EUR/USD)
- Expense date
- Payment method (cash, bank_transfer, mobile_money, check, other)
- Vendor name, vendor contact
- Invoice number
- Recurring toggle (if yes: frequency — monthly/quarterly/yearly)
- Notes
- File upload (multiple: PDF, JPG, PNG)

---

# 10. Unit Management

Units are managed **within a property's detail page** (Units tab) via the `ManageUnitsSheet` component — there is no standalone units page.

### Visual Layout (ManageUnitsSheet)

**Slide-in sheet** from the right side of the screen.

**Mode toggle:** Individual unit form vs. Bulk creation form.

**Individual Unit Form:**
- Type* (whole_property, apartment, studio, office, retail, warehouse, parking, storage)
- Unit code* (auto-generated from property code + number)
- Bedrooms (0-9), Bathrooms (0-8)
- Area (sq meters)
- Description
- Status (active/inactive)

**Bulk Creation Form:**
- Count* (how many units)
- Type*
- Name prefix (e.g. "APT")
- Start number (e.g. 1)
→ Generates: APT-001, APT-002, etc.

**Existing Units List:** Search/filter, each unit shows type, code, bedrooms, bathrooms, area. Edit/delete per unit.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| POST | `/properties/:id/units/bulk` | Adding units (individual or bulk) |
| PUT | `/units/:id` | Editing a unit |
| DELETE | `/units/:id` | Deleting a unit |

### State Transitions

```
Available → Occupied (lease created)
Occupied → Available (lease terminated/expired)
Available → Under Maintenance
Under Maintenance → Available
```

---

# 11. Renter Management

## 11.1 Renter List

| Attribute | Value |
|---|---|
| **Route** | `/renter-management` |
| **Component** | `RenterManagementPage.vue` |

### Visual Layout

**Breadcrumb:** Renters

**Toolbar:** Search input, "Filters" button, "Onboard Renter" button (disabled if `isDenied('renters:write')`), Import button.

**Filter Sheet:**
- Status: All, Active, Inactive, Pending
- Type: All, Individual, Company, Association, Government
- Verification: All, Verified, Pending Verification, Rejected, Verified List, Pending List

**Table columns:**
| Column | Content |
|---|---|
| Name | Renter name |
| Type | Badge |
| Email | With Mail icon |
| Phone | With Phone icon |
| Status | Badge (Active/Inactive/Pending) |
| Verification | Badge |
| Actions | View, Edit, Delete, Approve Identity, Reject Identity |

**Identity Verification:** Special actions for reviewing renter identity:
- View masked identity (default)
- View full identity (elevated permission)
- Approve identity → POST `/rental/renters/:id/identity/approve`
- Reject identity → opens reject reason modal → POST `/rental/renters/:id/identity/reject`

**Lock Overlay:** Shows when `isDenied('renters:read')`.

### User Actions
- Search renters
- Filter by status, type, verification status
- Click "Onboard Renter" → `/renter-management/onboard`
- Click row → `/renter-management/:id`
- Edit, Delete, Approve/Reject identity
- Bulk import via CSV

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/rental/renters?page=&page_size=&status=&renter_type=&verification_status=&search=` | Page load, filter change |
| GET | `/rental/renters/pending-verification` | Verification filter = pending_list |
| GET | `/rental/renters/verified` | Verification filter = verified_list |
| POST | `/rental/renters/:id/identity/approve` | Approve identity |
| POST | `/rental/renters/:id/identity/reject` | Reject identity |
| DELETE | `/rental/renters/:id` | Delete confirmed |

---

## 11.2 Renter Onboarding (7-Step Wizard)

| Attribute | Value |
|---|---|
| **Route** | `/renter-management/onboard` |
| **Component** | `RenterOnboardingPage.vue` |

### Visual Layout

**Step progress bar:** 7 steps: Type → Personal → Contact → Address → Employment → Preferences → Review

**Step 1 — Renter Type & Property/Lease:**
- Renter type radio: Individual, Company
- Property selection dropdown
- Lease selection (if applicable)

**Step 2 — Personal Information:**
- First name*, last name*
- Date of birth
- National ID number, ID type

**Step 3 — Contact:**
- Email*, phone*
- Secondary phone
- Preferred contact method, preferred language

**Step 4 — Address:**
- Street, city, region, postal code, country

**Step 5 — Employment:**
- Employment status, employer name
- Position, monthly income
- Employment start date

**Step 6 — Emergency Contact & Preferences:**
- Emergency contact: name, phone, relationship
- Property type preferences
- Maximum budget
- Preferred locations
- Desired move-in date
- Lease duration preference
- Number of occupants
- Pet information

**Step 7 — Review & Submit:**
- Summary of all data
- "Create Renter" button

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/properties` | Step 1 (populate dropdown) |
| POST | `/rental/renters` | Final submit |
| POST | `/rental/leases/:leaseId/parties` | After creation (attach to lease) |

### Sequence Flow

```
USER clicks "Onboard Renter"
→ Wizard opens at Step 1
→ USER selects "Individual", optionally selects property/lease
→ Steps 2-6: USER fills personal, contact, address, employment, preferences
→ Step 7: USER reviews all data
→ Clicks "Create Renter"
→ Frontend calls POST /rental/renters
→ If lease selected: Frontend calls POST /rental/leases/:id/parties to attach renter
→ Success toast
→ Navigate to /renter-management/:id
```

---

## 11.3 Renter Detail

| Attribute | Value |
|---|---|
| **Route** | `/renter-management/:id` |
| **Component** | `RenterDetailPage.vue` |

**Header:** Renter name, type badge, status badge, renter code.

**Info sections:** Personal, contact, employment, emergency contact, identity verification status.

**Actions:** Edit, Delete, Send Invitation, View Invoices, View Payments.

---

# 12. Prospect Management

> **Feature-flagged:** Only available when `prospectManagementEnabled = true`

## 12.1 Prospect List

| Attribute | Value |
|---|---|
| **Route** | `/prospect-management` |
| **Component** | `ProspectManagementPage.vue` |
| **Guard** | `requireAuth` + feature flag check |

### Visual Layout

**Breadcrumb:** Prospect Management

**Toolbar:** Search input, Status filter dropdown (all/new/contacted/visited/applied/approved/rejected/converted), "Create Prospect" button (disabled if `isDenied('prospects:write')`), Import button.

**Table columns:**
| Column | Content |
|---|---|
| Name | Prospect full name |
| Email | Email address |
| Phone | Phone number |
| Status | Colored badge (new=gray, contacted=blue, visited=yellow, applied=purple, approved=green, rejected=red, converted=teal) |
| Source | How they found the listing |
| Created | Date created |
| Actions | View, Approve, Promote to Renter, Email, Call, Delete |

**Pagination.**

**Bulk Import Modal:** CSV import for prospects.

**Lock Overlay:** If `isDenied('prospects:read')`.

### User Actions
- Search prospects
- Filter by status
- Create prospect → `/prospect-management/create`
- View detail → `/prospect-management/:id`
- Approve prospect → `ProspectApproveModal` (with notes)
- Promote to renter → `PromoteToRenterModal`
- Delete → confirmation
- Bulk import via CSV

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/prospects?page=&page_size=&status=&search=` | Page load, filter change |
| DELETE | `/prospects/:id` | Delete confirmed |
| POST | `/prospects/:id/approve` | Approve action |

---

## 12.2 Create Prospect

| Attribute | Value |
|---|---|
| **Route** | `/prospect-management/create` |
| **Component** | `CreateProspectPage.vue` |

### Visual Layout

5-step wizard: Basic Info → Properties → Budget → Additional → Review

**Step 1 — Basic Info:** First name*, last name*, email*, phone*, source (referral/website/walk-in/social_media/advertisement/other).

**Step 2 — Properties of Interest:** Property search/select (multi-select), preferred unit types, desired move-in date.

**Step 3 — Budget:** Minimum budget, maximum budget, currency.

**Step 4 — Additional:** Tags (multi-select), notes (textarea), employment info.

**Step 5 — Review:** Summary of all data with edit links.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/properties` | Step 2 (property selection) |
| POST | `/prospects` | Final submit |

---

## 12.3 Prospect Detail (13-Step Workflow)

| Attribute | Value |
|---|---|
| **Route** | `/prospect-management/:id` |
| **Component** | `ProspectDetailPage.vue` |

### Visual Layout

**Header:** Prospect name, status badge, contact buttons (email, call).

**Workflow Progress** (`ProspectWorkflowProgress` component): Vertical timeline showing 13 steps with status icons:

| Step | Status Logic |
|---|---|
| 1. Prospect Created | Always completed (green check) |
| 2. Visit Scheduled | Completed if visit exists |
| 3. Visit Completed | Completed if visit result captured |
| 4. Application Submitted | Completed if application on file |
| 5. Interview Scheduled | Completed if interview scheduled |
| 6. Interview Completed | Completed if interview done |
| 7. Approved | Green if approved, red X if rejected |
| 8. Lease Created | Completed when lease generated |
| 9. Payment Received | Completed when deposit/first rent paid |
| 10. Converted to Renter | Completed when promoted |
| 11. Delivery Scheduled | Completed when key delivery scheduled |
| 12. Pre-Delivery Visit | Completed when inspection done |
| 13. Utilities Transitioned | Completed when utilities transferred |

Visual states: Completed (green check), Current (blue pulsing), Skipped (red X), Pending (gray circle).

**Tabs:** Overview, Visits, Schedules, Vetting

**Key Modals:**
- `ScheduleVisitModal` — schedule property visit (date, time, property, meeting point, duration 15-120 min, notes)
- `CaptureVisitResultModal` — record visit outcome
- `ProspectApproveModal` — approve with notes
- `PromoteToRenterModal` — convert to renter (select property, move-in date)
- `PreDeliveryVisitModal` — schedule pre-delivery inspection
- `UtilityTransitionModal` — manage utility transfers
- `ScheduleActivityModal` — schedule follow-up activities
- `CalendarScheduleModal` — calendar-based scheduling
- `GoogleCalendarEventModal` — create Google Calendar event
- `GenerateReportModal` — generate prospect report
- `CaptureRejectionReasonModal` — capture rejection reason

**Activity Timeline:** `ProspectActivityTimeline` showing chronological history.

**Financial Tracking:** `ProspectFinancialTracking` for deposit/payment tracking.

### Promote to Renter Flow

```
USER clicks "Promote to Renter" from prospect detail
→ PromoteToRenterModal opens
→ Frontend loads available properties (GET /properties)
→ If 403 on properties:read → shows "Ask your manager" lock message
→ USER selects property, sets move-in date
→ USER clicks "Promote"
→ Frontend fetches current prospect data
→ If prospect status ≠ 'approved' → auto-approves first (POST /prospects/:id/approve)
→ Frontend calls POST /rental/renters with prospect's name, email, phone
→ If 403 on renters:write → shows "No permission" toast
→ Frontend emits success event
→ Modal closes, prospect status updated to "converted"
```

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/prospects/:id` | Page load |
| GET | `/prospects/:id/visits` | Visits tab |
| POST | `/prospects/:id/visits` | Schedule visit |
| POST | `/prospects/:id/approve` | Approve |
| POST | `/rental/renters` | Promote to renter |
| GET | `/properties` | Property selection in modals |

---

# 13. Lease Management

## 13.1 Lease Dashboard

| Attribute | Value |
|---|---|
| **Route** | `/lease-management/dashboard` |
| **Component** | `LeaseDashboardPage.vue` |

**Overview widgets:** Total active, pending, expired. Occupancy rate.

**Expiring Leases:** `ExpiringLeasesSection` — leases expiring within 30/60/90 days.

**Overdue Payments:** `OverduePaymentsSection` — payments past due.

---

## 13.2 Lease List

| Attribute | Value |
|---|---|
| **Route** | `/lease-management` |
| **Component** | `LeaseManagementPage.vue` |

### Visual Layout

**Breadcrumb:** Lease Management

**Toolbar:** Search input, Filters button, "Create Lease" button.

**Filter Sheet:**
- Status: all, active, draft, expired, terminated, cancelled, pending, renewed
- Initial status from query param supported (e.g. linked from dashboard)

**Bulk selection:** Checkboxes per row, select-all toggle. Bulk actions bar when selected.

**Table columns:**
| Column | Content |
|---|---|
| Checkbox | Selection |
| Lease ID | Shortened UUID or lease reference |
| Property + Unit | Property name, unit code |
| Renter | Renter name (fetched separately via rentersMap) |
| Start Date | DateTimeDisplay component |
| End Date | DateTimeDisplay component |
| Monthly Rent | Amount formatted |
| Status | Badge (active=green, draft=gray, expired=red, terminated=orange, etc.) |
| Actions | View, Edit, Generate Lease Doc, Terminate, Send Reminder |

**Renter Resolution:** After fetching leases, frontend fetches renter data for each unique `renter_id` to display renter names.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/rental/leases?page=&page_size=&status=&search=` | Page load, filter/search |
| GET | `/rental/renters/:id` | For each unique renter_id in lease list |

---

## 13.3 Create Lease (5-Step Wizard)

| Attribute | Value |
|---|---|
| **Route** | `/lease-management/create` |
| **Component** | `CreateLeasePage.vue` |

### Visual Layout

**Step progress bar:** 5 steps.

**Step 1 — Renter & Property:**
- Renter selection (searchable dropdown)
- Property selection (searchable dropdown)
- Unit selection (filtered to available units of selected property)

**Step 2 — Lease Financial Terms:**
- Monthly rent amount* (XOF)
- Security deposit amount
- Start date*, end date*
- Payment frequency (monthly/quarterly/annually)

**Step 3 — Lease Terms:**
- Payment due day (1-28)
- Grace period (days)
- Late fee percentage
- Notice period (days)
- Auto-renewal toggle
- Pet policy toggle → pet deposit amount
- Utilities included checkboxes: water, electricity, gas, internet

**Step 4 — Rental Condition Fees:**
- Agent fee
- Registration fee
- Contract preparation fee
- Other custom fees

**Step 5 — Review & Confirm:**
- Complete summary of all lease terms
- "Create Lease" button

### Validation
- Renter required
- Property and unit required (unit must be available)
- Start date required, end date required, end > start
- Monthly rent required, positive number
- Cannot proceed to next step until current validates

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/rental/renters` | Step 1 load |
| GET | `/properties` | Step 1 load |
| GET | `/properties/:id` | After property selected (get units) |
| POST | `/rental/leases` | Final submit |

### Sequence Flow

```
USER clicks "Create Lease"
→ Wizard opens at Step 1
→ Frontend loads renters and properties
→ USER selects renter "Aminata Diallo"
→ USER selects property "Résidence Riviera" → Unit "Studio A1"
→ Next → Step 2
→ USER enters rent: 150,000 XOF, deposit: 300,000 XOF
→ Start: Apr 1, End: Mar 31 next year
→ Next → Step 3
→ Payment day: 1st, grace period: 5 days, late fee: 5%
→ Utilities: water + electricity included
→ Next → Step 4
→ Agent fee: 150,000 XOF (1 month rent)
→ Next → Step 5 (Review)
→ USER clicks "Create Lease"
→ POST /rental/leases
→ Backend creates lease, updates unit status to "Occupied"
→ Success toast → navigate to /lease-management/:id
```

### Business Logic
Creating a lease is the core transaction. It represents a legal agreement between a renter and property owner. This triggers:
- Unit status: Available → Occupied
- Renter account creation (for ledger tracking)
- Rent schedule begins based on payment frequency
- Lease visible in owner's portal

---

## 13.4 Lease Detail

| Attribute | Value |
|---|---|
| **Route** | `/lease-management/:id` |
| **Component** | `LeaseDetailPage.vue` |
| **Guard** | UUID validation (non-UUID IDs redirect to lease list) |

**Header:** Status badge, Renew/Terminate buttons.

**Quick cards:** Property, Unit, Renter — each clickable to navigate.

**Tabs:** Overview (terms, charges), Payments, Documents, History.

**Payments tab:** Payment history + "Record Payment" button → `RecordPaymentWizard`.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/rental/leases/:id` | Page load |
| GET | `/rental/leases/:id/payments` | Payments tab |
| POST | `/rental/leases/:id/payments` | Record payment |
| POST | `/rental/leases/:id/renew` | Renew |
| POST | `/rental/leases/:id/terminate` | Terminate |

---

## 13.5 Rent Payments

| Attribute | Value |
|---|---|
| **Route** | `/lease-management/rent-payments` |
| **Component** | `RentPaymentsPage.vue` |

### Visual Layout

**Tabs:** Due in Range, Overdue, Pending

**"Due in Range" tab:**
- Date range selector (from/to)
- Financial summary metrics
- Payment list for period

**"Overdue" tab:**
- List of overdue payments
- Overdue processing actions

**"Pending" tab:**
- Pending payment tracking

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/rental/payments?status=due&from=&to=` | Due tab |
| GET | `/rental/payments?status=overdue` | Overdue tab |
| GET | `/rental/payments?status=pending` | Pending tab |

---

# 14. Engagement Management

| Attribute | Value |
|---|---|
| **Route** | `/engagements` |
| **Component** | `EngagementListView.vue` |

### Purpose
Engagements represent **management agreements** between the agency and property owners. They define services provided, commission rates, and agreement duration.

### Visual Layout

**Stats cards:** Active, pending, expired, total.

**Table columns:** Owner, property, type, commission rate, start/end dates, status badge, actions.

**Create:** `/engagements/create` — Form: owner*, property*, type*, commission rate*, start date*, end date, terms, auto-renew toggle.

**Detail:** `/engagements/:id` — Full agreement view with activate/pause/close actions.

**Edit:** `/engagements/:id/edit`.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/engagements?page=&limit=&status=` | Page load |
| POST | `/engagements` | Create |
| PATCH | `/engagements/:id` | Update |
| POST | `/engagements/:id/activate` | Activate |
| POST | `/engagements/:id/pause` | Pause |
| POST | `/engagements/:id/close` | Close |

### State Transitions

```
Draft → Active (activate)
Active → Paused (pause)
Paused → Active (resume)
Active → Closed (close)
Active → Expired (auto, past end date)
```

---

# 15. Financial & Accounting

## 15.1 Accounts List

| Attribute | Value |
|---|---|
| **Route** | `/accounts` |
| **Component** | `AccountsListView.vue` |

### Visual Layout

**Tabs:** Renter Accounts | Owner Accounts | Agency Account

**Per tab:**
- Stats cards showing totals and summaries
- Search input
- Status filter
- Table of accounts with balance, status, last activity
- Click → `/accounts/:type/:id` for full ledger

**Renter Account columns:** Renter name, lease reference, balance, total charges, total payments, status.

**Owner Account columns:** Owner name, balance, total credits, total debits, pending payout, status.

**Agency Account:** Single account showing commission income, expense totals, net balance.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/accounts/renters` | Renter tab |
| GET | `/accounts/renters/stats` | Renter tab |
| GET | `/accounts/owners` | Owner tab |
| GET | `/accounts/owners/stats` | Owner tab |
| GET | `/accounts/agency` | Agency tab |
| GET | `/accounts/agency/stats` | Agency tab |

---

## 15.2 Account Detail (Ledger View)

| Attribute | Value |
|---|---|
| **Route** | `/accounts/:type/:id` |
| **Component** | `AccountDetailView.vue` |
| **Guard** | Validates type is "renter" or "owner", validates UUID format |

### Visual Layout

**Header:** Account holder name, type badge, balance summary.

**Summary cards:** Total charges/credits, total payments/debits, current balance, pending items.

**Ledger table:** Date, description, reference, debit amount, credit amount, running balance. Sorted by date descending.

**Actions:** Post new entry, export ledger, filter by date range.

### Business Logic
**Triple-entry accounting:**
- **Renter accounts:** Charges (rent due) vs payments (rent paid). Positive balance = renter owes money.
- **Owner accounts:** Credits (rent collected minus commission) vs debits (expenses, tax) vs payouts (money sent to owner). Positive balance = agency owes owner.
- **Agency account:** Commission income vs operating expenses.

When a rent payment is recorded via **double-entry payment**, the system simultaneously:
1. Credits the renter account (payment received)
2. Credits the owner account (rent share after commission)
3. Credits the agency account (commission portion)

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/accounts/:type/:id` | Page load |
| GET | `/accounts/:type/:id/ledger` | Ledger data |
| POST | `/accounts/renters/:id/ledger/charges` | Post charge |
| POST | `/accounts/renters/:id/ledger/payments` | Post payment |
| POST | `/accounts/owners/:id/ledger/credits` | Post credit |
| POST | `/accounts/owners/:id/ledger/debits` | Post debit |
| POST | `/accounts/owners/:id/ledger/payouts` | Post payout |

---

# 16. Payment Processing

## 16.1 Manager Payment Processing

| Attribute | Value |
|---|---|
| **Route** | `/payments` |
| **Component** | `ManagerPaymentProcessingPage.vue` |

### Visual Layout

**Toolbar:** Search (by payment ID, reference, invoice ID), Status filter, Provider filter.

**Status filter:** All, Pending, Completed, Failed, Refunded, Cancelled, Processing, Expired.

**Provider filter:** All, Stripe, Orange Money, MTN Money, Wave, Bank Transfer, Manual/Cash.

**Table columns:**
| Column | Content |
|---|---|
| Payment ID | Reference number |
| Amount | Formatted with currency |
| Status | Colored badge with icon |
| Provider | Payment provider name |
| Date | Payment date |
| Actions | View details |

**Pagination.**

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/payments?status=&provider=&search=&page=` | Page load, filter change |

---

## 16.2 Record Payment Wizard

| Component | `RecordPaymentWizard.vue` |
|---|---|

4-step wizard accessible from lease detail page and other contexts:

**Step 1 — Payment Type:** Radio selection:
- Rent payment (select lease)
- Invoice payment (select invoice)
- Owner payout (select owner)

**Step 2 — Selection:** Based on type:
- Rent: Lease search/dropdown
- Invoice: Invoice search/dropdown
- Owner payout: Owner selection + wave (1 or 2) + dry-run option

**Step 3 — Payment Details:**
- Amount* (pre-filled based on selection)
- Payment method*: cash, bank_transfer, mobile_money, check
- Payment date*
- Reference number
- Notes

**Step 4 — Confirmation:**
- Summary of payment
- "Submit Payment" button

### API Calls

| Method | Endpoint | When |
|---|---|---|
| POST | `/rental/leases/:id/payments` | Rent payment |
| POST | `/invoices/:id/payments` | Invoice payment |
| POST | `/owners/:id/payouts` | Owner payout |

---

# 17. Payment Waves (Owner Payouts)

| Attribute | Value |
|---|---|
| **Route** | `/owner-management/payment-waves` |
| **Component** | `PaymentWavesPage.vue` |

### Purpose
Batch processing of owner payouts. Agencies collect rent, deduct commission, and pay owners periodically. Payment waves manage this process.

### Visual Layout

**Month/Year selector:** Choose the billing period.

**Wave selection:** Wave 1 / Wave 2 toggle (agencies may process payouts in two waves per month).

**Actions:**
- "Dry Run" button — simulate the payment wave without processing
- "Process Wave" button — execute the payment wave
- "Create Transfer Orders" button — generate bank transfer files

**Transfer order options:**
- Grouping method: By bank, Single transfers
- Export format: CSV, Excel

**Results display:** After processing:
- Total processed, successful, failed counts
- Per-owner payout details
- Error list for failed payouts

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/owners/payment-waves/schedule?month=&year=` | Page load |
| POST | `/owners/payment-waves/process` | Process wave |
| POST | `/owners/payment-waves/transfer-orders` | Create transfer orders |

### Business Logic
Payment waves represent the agency's monthly disbursement cycle to property owners. The flow:
1. Agency collects rent throughout the month
2. At wave time, system calculates: rent collected - commission - expenses = owner payout
3. Dry run shows what would happen
4. Processing creates the actual payouts
5. Transfer orders generate bank-compatible files for bulk transfers

---

# 18. Invoice Management

| Attribute | Value |
|---|---|
| **Route** | `/invoices` (agency) or `/renter-invoices` (renter portal) |
| **Component** | `InvoiceManagementPage.vue` / `RenterInvoicePage.vue` |
| **Guard** | Renters auto-redirected to `/renter-invoices` |

### Visual Layout

**Toolbar:** Search (by invoice number, renter name, property code/title), Status filter, Property filter.

**Status filter:** All, Draft, Generated, Sent, Viewed, Unpaid, Paid, Overdue, Cancelled — each with icon and color.

**Table columns:**
| Column | Content |
|---|---|
| Invoice # | Invoice number |
| Renter | Renter name |
| Property | Property name + code |
| Amount | Total amount |
| Due Date | Payment due date |
| Status | Colored badge |
| Actions | View, Send Receipt, Send Document, Download |

**Permission overlay:** LockOverlay when `isDenied('financial:read')`.

### Invoice Detail (`/invoices/:id`)

**Header:** Invoice number, status badge, download/print buttons.

**Line items table:** Description, quantity, unit price, total per line.

**Summary:** Subtotal, tax, total due.

**Payment history:** Payments applied to this invoice.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/invoices?status=&property_id=&search=&page=` | Page load |
| GET | `/invoices/:id` | Detail page |
| POST | `/invoices/:id/send` | Send invoice |
| POST | `/invoices/:id/send-receipt` | Send receipt |

---

# 19. Maintenance

## 19.1 Maintenance Request List

| Attribute | Value |
|---|---|
| **Route** | `/maintenance/requests` |
| **Component** | `MaintenanceRequestsPage.vue` |

### Visual Layout

**Toolbar:** Search, Filters button, "Create Request" button.

**Filters:** Status (submitted/approved/in_progress/completed/cancelled), category (plumbing/electrical/HVAC/appliance/structural/other), priority (low/medium/high/critical).

**Table columns:** ID, property + unit, category, priority badge, status badge, reported by, date, assigned to, actions.

### State Transitions

```
Submitted → Approved (agency approves)
Approved → In Progress (work started)
In Progress → Completed (work done)
Any → Cancelled
```

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/maintenance/requests?status=&category=&priority=&search=&page=` | Page load |
| POST | `/maintenance/requests` | Create |
| PATCH | `/maintenance/requests/:id/approve` | Approve |
| PATCH | `/maintenance/requests/:id/status` | Update status |

---

## 19.2 Maintenance Request Detail (`/maintenance/requests/:id`)

Full request view with status timeline, assignment, notes, photos, work order link.

---

## 19.3 Work Orders

| Attribute | Value |
|---|---|
| **Route** | `/maintenance/work-orders` |
| **Component** | `WorkOrdersPage.vue` |

### Visual Layout

**Filters:** Status (pending/scheduled/in_progress/completed/cancelled/on_hold/suspended), Priority, Property.

**Active filter chips** showing applied filters.

**Table:** Work order ID, title, property, status badge, priority badge, assigned contractor, dates, actions.

**Pagination.**

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/maintenance/work-orders?status=&priority=&property_id=&search=&page=` | Page load |

---

## 19.4 Contractors

| Attribute | Value |
|---|---|
| **Route** | `/maintenance/contractors` |
| **Component** | `ContractorsPage.vue` |
| **Status** | **Placeholder** — shows "Coming soon..." message |

---

# 20. Sales & Listings

> **Feature-flagged:** Only available when `salesModuleEnabled = true`

| Attribute | Value |
|---|---|
| **Route** | `/sales/pipeline` or `/sales/leads` |
| **Component** | `SalesManagementPage.vue` |

### Visual Layout

**Toolbar:** Search (by title, code, description, city), Status filter, View toggle (List/Map).

**Status filter:** All, Draft, Active, Paused, Sold, Rented, Expired, Withdrawn.

**List View:** Cards or table showing listing details, price, status.

**Map View:** Full Leaflet.js map with property markers. Click marker → popup with listing info and link to detail.

**Actions:** Create listing, view detail, edit.

### Sub-Routes

| Route | Component | Purpose |
|---|---|---|
| `/sales/listings/create` | `CreateSalesListingPage.vue` | Create new listing |
| `/sales/listings/:id` | `SalesListingDetailPage.vue` | Listing detail |
| `/sales/listings/:id/edit` | `EditSalesListingPage.vue` | Edit listing |

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/sales/listings?status=&search=&page=` | Page load |
| POST | `/sales/listings` | Create |
| GET | `/sales/listings/:id` | Detail |
| PUT | `/sales/listings/:id` | Update |

---

# 21. Scheduling

> **Feature-flagged:** Only available when `schedulingModuleEnabled = true`

## 21.1 Schedule List

| Attribute | Value |
|---|---|
| **Route** | `/schedules` |
| **Component** | `SchedulesManagementPage.vue` |

**Table:** Name, type, frequency, next execution, status (active/paused), actions.

**Create:** `/schedules/create` — schedule definition, cron expression builder, notification settings.

## 21.2 Schedule Calendar

| Attribute | Value |
|---|---|
| **Route** | `/schedules/calendar` |
| **Component** | `SchedulesCalendarPage.vue` |

### Visual Layout

**FullCalendar v6** integration with multiple views:
- Month grid (default on desktop)
- Week time grid
- Day time grid
- List view (default on mobile — responsive)

**Features:**
- Color-coded events per schedule definition
- Click event → `ScheduleEventDetailsModal`
- Click date → create new event
- Responsive: auto-switches to list view on mobile
- Locale support (auto from i18n)

**Google Calendar integration:** `GoogleCalendarEventModal` for creating events in Google Calendar.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/schedules/definitions` | Load available definitions |
| GET | `/schedules?from=&to=` | Fetch events for visible range |
| POST | `/schedules` | Create schedule |
| PUT | `/schedules/:id` | Update |
| POST | `/schedules/:id/pause` | Pause |
| POST | `/schedules/:id/resume` | Resume |
| POST | `/schedules/:id/trigger` | Manual trigger |

---

# 22. Property Tax

> **Feature-flagged:** Only available when `taxModuleEnabled = true`

## 22.1 Property Tax Center

| Attribute | Value |
|---|---|
| **Route** | `/property-tax` |
| **Component** | `PropertyTaxCenterPage.vue` |

**Overview cards:** Total tax accounts, upcoming due, overdue, total paid YTD.

**Navigation links:** Tax Notices, Tax Payments, Declarations, Reports, Legal Proceedings.

## 22.2 Tax Payments

| Route | `/property-tax/payments` |
|---|---|
| **Component** | `TaxPaymentsPage.vue` |

Tax payment recording and tracking by tax account.

## 22.3 Tax Declarations

| Route | `/property-tax/declarations` |
|---|---|
| **Component** | `TaxDeclarationsPage.vue` |

List of tax declarations by year with installment tracking.

**Detail:** `/property-tax/declarations/:id` — `TaxDeclarationDetailPage.vue`.

## 22.4 Tax Reports

| Route | `/property-tax/reports` |
|---|---|
| **Component** | `TaxReportsPage.vue` |

## 22.5 Tax Legal

| Route | `/property-tax/legal` |
|---|---|
| **Component** | `TaxLegalPage.vue` |

Tax-related legal proceedings tracking.

## 22.6 Tax Notices

Routes exist but point to `PlaceholderPage.vue` — not yet implemented:
- `/property-tax/notices`
- `/property-tax/notices/create`
- `/property-tax/notices/:id`
- `/property-tax/notices/:id/edit`

---

# 23. Documents & Templates

## 23.1 Documents List

| Attribute | Value |
|---|---|
| **Route** | `/documents` |
| **Component** | `DocumentsManagementPage.vue` |

Central document management hub for all generated and uploaded documents.

## 23.2 Document Detail

| Route | `/documents/:id` |
|---|---|
| **Guard** | UUID validation, owners redirected to `/owner-document/:id` |

View, download, print documents. PdfViewer component for inline PDF display.

## 23.3 Template Administration

| Route | `/administration/templates` |
|---|---|
| **Component** | `DocumentTemplatesAdminPage.vue` |
| **Guard** | Renters blocked (redirect to `/renter-dashboard`) |

Template management with:
- Template gallery (`TemplateGallery`)
- Preset manager (`TemplatePresetManager`)
- Template preview

## 23.4 Create/Edit Template

| Route | `/documents/templates/create` or `/documents/templates/:id/edit` |
|---|---|
| **Component** | `CreateTemplatePage.vue` |

Template editor with multiple editor modes:
- `BasicTemplateEditor` — simple text/HTML editor
- `DragDropTemplateBuilder` — visual drag-and-drop builder
- `PdfFabricEditor` — canvas-based PDF overlay editor
- `PdfOverlayEditor` — PDF template with field overlays
- `RichTextEditor` — rich text editing
- `VariablePicker` — merge field insertion (property, owner, renter, lease, agency variables)
- `VisualStylePanel` — styling controls

## 23.5 Template Onboarding

| Route | `/administration/templates/setup` |
|---|---|
| **Component** | `TemplateOnboardingPage.vue` |

Guided setup for first-time template configuration.

---

# 24. Document Generation

| Attribute | Value |
|---|---|
| **Route** | `/documents/generate` |
| **Component** | `GenerateDocumentPage.vue` |
| **Guard** | Renters blocked |

### Visual Layout

Hub page displaying **13 document type cards** in a grid:

| Document Type | Icon | Route |
|---|---|---|
| Invoice | FileText | `/documents/generate/invoice` |
| Lease Agreement | ScrollText | `/documents/generate/lease` |
| Rent Receipt | Receipt | `/documents/generate/receipt` |
| Service Contract | Briefcase | (placeholder) |
| Inspection Report | ClipboardCheck | (placeholder) |
| Business Letter | Mail | (placeholder) |
| Official Notice | AlertTriangle | (placeholder) |
| Financial Statement | BarChart3 | `/documents/generate/statement` |
| Proposal & Invoice | FileSpreadsheet | (placeholder) |
| Business Report | PieChart | (placeholder) |
| Work Order | Wrench | (placeholder) |
| Lease Termination | XCircle | `/documents/generate/termination` |
| Lease Renewal | RefreshCcw | `/documents/generate/renewal` |

Each card shows: icon, title, description, "Generate" link.

### Generation Pages (Common Pattern)

Each generation page follows a similar wizard pattern:

1. **Entity Selection:** Select the relevant entities (lease, renter, property, owner)
2. **Template Selection:** Choose from available templates (with favorites support)
3. **Field Customization:** Auto-filled fields from entity data + editable custom fields from template
4. **Preview:** PDF/HTML preview of generated document
5. **Generate:** Create the document

### 24.1 Generate Invoice (`/documents/generate/invoice`)

**Component:** `GenerateInvoicePage.vue`

**Fields:** Renter selection, lease selection, billing period, line items (auto-populated from lease charges), template selection.

### 24.2 Generate Lease Agreement (`/documents/generate/lease`)

**Component:** `GenerateLeasePage.vue`

**Fields:** Property, renter, lease dates, rent amount, deposit, template selection with favorites.

### 24.3 Generate Receipt (`/documents/generate/receipt`)

**Component:** `GenerateReceiptPage.vue`

**Fields:** Payment selection, receipt details, template.

### 24.4 Generate Statement (`/documents/generate/statement`)

**Component:** `GenerateStatementPage.vue`

**Fields:** Owner selection, property selection, statement type, period (start/end dates), template selection.

### 24.5 Generate Termination (`/documents/generate/termination`)

**Component:** `GenerateTerminationPage.vue`

**Fields:** Lease selection, termination date, reason, notice period, template.

### 24.6 Generate Renewal (`/documents/generate/renewal`)

**Component:** `GenerateRenewalPage.vue`

**Fields:** Lease selection, new terms, new end date, template.

### API Calls (Common)

| Method | Endpoint | When |
|---|---|---|
| GET | `/documents/templates?type=` | Template selection step |
| POST | `/documents/generate` | Generate document |
| GET | `/documents/:id/preview` | Preview |
| GET | `/documents/:id/download` | Download PDF |

---

# 25. Data Import

## 25.1 Import History

| Attribute | Value |
|---|---|
| **Route** | `/import-history` |
| **Component** | `ImportHistoryPage.vue` |

**Table:** Job ID, entity type, status, records total/success/failed, created date, actions.

## 25.2 Bulk Import (General)

| Route | `/bulk-import` |
|---|---|
| **Component** | `BulkImportPage.vue` |

## 25.3 Bulk Import Wizard (Reusable Component)

`BulkImportWithEditModal.vue` — used from owner, property, and renter list pages.

**Steps:**
1. **Upload:** CSV file upload with validation
2. **Preview:** Headers display, row-by-row validation, error highlighting per field/row, summary (total/valid/invalid), progress bar
3. **Importing:** Job ID tracking, status polling (pending/processing/completed/failed), real-time progress bar, processed/successful/failed counts
4. **Complete:** Success message, download error report (if failures), retry/close

**Import Types (from Owner Management):**
- Owners Only — `BulkImportWithEditModal`
- Owners + Properties — `OwnersPropertiesImportModal`
- Owners + Renters — `OwnersRentersImportModal`

**WebSocket integration:** Real-time import progress via `useBulkImportRealtime` composable.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| POST | `/imports/jobs` | Upload and start import |
| GET | `/imports/jobs/:id` | Poll for status |
| GET | `/imports/jobs` | Import history |

---

# 26. Reports & Analytics

| Attribute | Value |
|---|---|
| **Route** | `/reports` |
| **Component** | `ReportsPage.vue` |

### Visual Layout

**Header:** "Analytics & Reports", period selector, export button.

**Metric Cards (4):** Total revenue, total properties, occupancy rate, avg rent.

**Charts:**
- Revenue Trend: Line/area chart over selected period (ApexCharts)
- Occupancy Trend: Area chart

**Property Performance Table:** Property name, units, occupancy %, revenue, avg rent, maintenance cost, net income.

**Maintenance Metrics:** Requests by category, avg resolution time.

**Financial Summary:** Income vs expenses breakdown.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/reporting/kpi-dashboard` | Page load |
| GET | `/revenue/stats` | Revenue card |
| GET | `/revenue/time-series?interval=month` | Revenue chart |

---

# 27. User & Role Administration

## 27.1 Users

**Note:** `/users` redirects to `/agency-operations?tab=team-members`. User management is integrated into Agency Operations (see Section 28).

Individual user pages:
- `/users/:id` — `UserDetailPage.vue`
- `/users/:id/edit` — `UserEditPage.vue`
- `/users/create` — redirects to `/agency-operations?tab=team&invite=1`

## 27.2 Role Management

| Route | Component | Purpose |
|---|---|---|
| `/roles` | `RolesListPage.vue` | List all roles |
| `/roles/create` | `RoleCreatePage.vue` | Create role |
| `/roles/:id` | `RoleDetailPage.vue` | Role detail |
| `/roles/:id/edit` | `RoleEditPage.vue` | Edit role |
| `/permissions/matrix` | `PermissionsMatrixPage.vue` | Permission matrix grid |

**Role form:** Name, description, category (system/agency/external/service), UI profile, permissions multi-select.

**Permission Matrix:** Grid of resources × actions showing which roles have which permissions.

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/roles` | List |
| POST | `/roles` | Create |
| PATCH | `/roles/:id` | Update |
| DELETE | `/roles/:id` | Delete |
| GET | `/permissions` | Matrix load |

---

# 28. Agency Operations & Team Management

| Attribute | Value |
|---|---|
| **Route** | `/agency-operations` |
| **Component** | `AgencyOperationsPage.vue` |
| **Guard** | Agency roles only (owners/renters redirected to their dashboards) |

### Visual Layout

**3 Tabs:** Overview | Team | Team Members

**Overview Tab:**
- Stats cards: Properties, Owners, Renters, Revenue, Pending Approvals, Team Members
- Quick action links
- 403 permission recording for denied stats

**Team Tab (requires canManageTeam):**
- Team invitation form
- Pending invitations list with resend/cancel
- Role assignment per invitation

**Team Members Tab:**
- Table: Name, email, role, status badge (active/pending/inactive/suspended), last login
- Actions: View detail, edit role, deactivate
- Status badges with color coding

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/team/members` | Team Members tab |
| POST | `/team/invitations` | Send invitation |
| GET | `/team/invitations` | Pending invitations |
| DELETE | `/team/invitations/:id` | Cancel invitation |
| POST | `/team/invitations/:id/resend` | Resend |

---

# 29. Settings & Configuration

| Attribute | Value |
|---|---|
| **Route** | `/settings` (redirects to `/settings/profile`) |
| **Layout** | `SettingsLayout.vue` — nested layout with sidebar navigation |

### Settings Routes

| Route | Component | Purpose |
|---|---|---|
| `/settings/profile` | `ProfilePage.vue` | User profile management |
| `/settings/branding` | `BrandSettingsPage.vue` | Agency branding customization |
| `/settings/agency` | Redirects to profile | Agency config (disabled — backend context issue) |

### Profile Page

**Fields:** First name, last name, email, phone, preferred language, avatar upload.

**Security section:** Change password form.

### Brand Settings

**Agency branding:** Logo upload, primary/secondary colors, custom CSS.

---

# 30. Admin Panel (System Administrators)

Available only to **platform_admin** / **system_admin** roles. These users belong to the system tenant (`00000000-0000-0000-0000-000000000001`) and are **blocked from all agency routes**.

### Routes

| Route | Component | Purpose |
|---|---|---|
| `/admin/overview` | `SystemOverviewPage.vue` | System-wide overview |
| `/admin/organizations` | `OrganizationsPage.vue` | List all tenants/organizations |
| `/admin/organizations/create` | `OrganizationCreatePage.vue` | Create new organization |
| `/admin/organizations/:id` | `OrganizationDetailPage.vue` | Organization detail |
| `/admin/organizations/:id/edit` | `OrganizationEditPage.vue` | Edit organization |
| `/admin/users` | `PlatformUsersPage.vue` | All platform users |
| `/admin/security` | `SecurityPage.vue` | Security settings |
| `/audit-trail` | `AuditTrailPage.vue` | Audit log (placeholder) |

### API Calls

| Method | Endpoint | When |
|---|---|---|
| GET | `/tenants` | Organizations list |
| POST | `/tenants` | Create organization |
| GET | `/tenants/:id` | Organization detail |
| PATCH | `/tenants/:id` | Update |
| POST | `/tenants/:id/suspend` | Suspend |
| POST | `/tenants/:id/activate` | Reactivate |

---

# 31. Renter Self-Service Portal

All routes accessible only to users with `renter` role. Renter accessing `/` is auto-redirected to `/renter-dashboard`.

## 31.1 Renter Dashboard

| Route | `/renter-dashboard` |
|---|---|
| **Component** | `RenterDashboardPage.vue` |

Welcome message, rent due summary, quick actions (Pay Rent, Submit Maintenance Request, View Lease).

## 31.2 Invoices & Payments

| Route | Component | Purpose |
|---|---|---|
| `/renter-invoices` | `RenterInvoicePage.vue` | View invoices |
| `/payment/:id` | `RenterPaymentPage.vue` | Make payment |
| `/renter-payment-history` | `RenterPaymentHistoryPage.vue` | Payment history |

## 31.3 Maintenance

| Route | Component | Purpose |
|---|---|---|
| `/renter-maintenance` | `RenterMaintenanceHistoryPage.vue` | List maintenance requests |
| `/renter/maintenance/requests/create` | `RenterCreateMaintenanceRequestPage.vue` | Submit request |

## 31.4 Placeholder Routes (Not Yet Implemented)

These routes exist but render `PlaceholderPage.vue` with title/subtitle:

| Route | Title |
|---|---|
| `/renter-payment-methods` | Payment methods |
| `/renter-maintenance/:id` | Maintenance request detail |
| `/renter-notifications` | Notifications |
| `/renter-preferences` | Preferences |
| `/renter-messages` | Messages |
| `/renter-announcements` | Announcements |
| `/renter-documents` | Documents |
| `/renter-statements` | Statements |
| `/renter-receipts` | Receipts |
| `/renter-lease` | Lease overview |
| `/renter-lease/renewal` | Renewal options |
| `/renter-lease/move-in` | Move-in checklist |
| `/renter-lease/move-out` | Move-out process |
| `/renter-lease/modifications` | Lease modifications |

---

# 32. Owner Self-Service Portal

Routes accessible to users with `property_owner` role. Owner accessing `/` is auto-redirected to `/owner-dashboard`.

## 32.1 Owner Dashboard

| Route | `/owner-dashboard` |
|---|---|
| **Component** | `OwnerDashboardPage.vue` |

Properties count, active leases, income summary, recent activity.

## 32.2 Properties

Owners see the same `/properties` page but it auto-detects owner role, resolves owner ID via `ownerApi.getMyHome()`, and fetches only their properties.

Property detail at `/owner-property/:id` uses `OwnerPropertyDetailPage.vue` (read-only view).

## 32.3 Financial

| Route | `/owner-financial` |
|---|---|
| **Component** | `OwnerFinancialPage.vue` |

Statements list, view/download documents.

## 32.4 Tax Center

| Route | `/owner-tax` |
|---|---|
| **Component** | `OwnerTaxCenterPage.vue` |
| **Flag** | `taxModuleEnabled` |

## 32.5 Documents

Owner viewing `/documents/:id` is auto-redirected to `/owner-document/:id` which uses `OwnerDocumentDetailPage.vue` (view + print only, no edit).

## 32.6 Placeholder Routes

| Route | Title |
|---|---|
| `/owner-messages` | Messages |
| `/owner-announcements` | Announcements |

---

# 33. Communication & Notifications

## 33.1 Notification Center

| Route | `/notifications` |
|---|---|
| **Component** | `NotificationCenterPage.vue` |

Notification list grouped by date. Each: icon, title, message, timestamp, read/unread. Mark all as read. Filter by type.

## 33.2 Communication Center

| Route | `/communication` |
|---|---|
| **Component** | `CommunicationCenterPage.vue` |
| **Flag** | `communicationCenterEnabled` |

---

# 34. Draft Approvals

| Attribute | Value |
|---|---|
| **Route** | `/draft-approvals` |
| **Component** | `DraftApprovalsPage.vue` |
| **Guard** | `requiresAdmin: true` in route meta |

### Visual Layout

**Tabs:** Properties | Owners

**Per tab:**
- List of items pending approval
- Selection checkboxes for batch operations
- Required documents checklist (e.g., identity_card, title_deed, bank_statement for owners)
- Document verification status per item
- "Approve Selected" bulk action

### Purpose
Before properties or owners go live, admin can review and approve them. Documents must be verified before approval.

---

# 35. Reality Simulation Scenario

**Company:** Mahi Tech LLC — a property management agency in Abidjan, Côte d'Ivoire.

**Setup:** 2 properties, 10 units each (20 total), 15 renters.

### Step-by-Step

**Day 1: Initial Setup**

1. Agency admin logs in at `/login` with email + password.
2. Lands on `/` (HomePage). Dashboard shows zeros — no data yet.
3. Navigates to `/owner-management/onboard`. Completes 7-step wizard:
   - Type: Individual → Name: "Jean Kouassi" → Contact → Address in Abidjan → Skip tax → Bank details → Review → Submit
   - Owner created, navigated to `/owner-management/:id`
4. Creates second owner: "SCI Lagunes Invest" (Company type).
5. Navigates to `/properties/create`.

**Day 1: Property Setup**

6. Selects owner "Jean Kouassi", names property "Résidence Riviera", type "Apartment".
7. Address: "12 Boulevard de la République, Cocody, Abidjan".
8. Opens units sheet → Bulk creates 5 studios (A1-A5, 150,000 XOF/mo) and 5 2BR (B1-B5, 250,000 XOF/mo).
9. Saves property. 10 units created as "Available".
10. Repeats for "Immeuble Plateau" (owner: SCI Lagunes Invest), 10 units.

**Day 2: Engagement**

11. `/engagements/create` → Owner "Jean Kouassi", Property "Résidence Riviera", commission 10%, 12-month term. Activates.
12. Same for second property.

**Day 3: Renter Onboarding**

13. `/renter-management/onboard` → 7-step wizard for "Aminata Diallo":
    - Individual → Name, email, phone → Address → Employer: ABC Corp, 350,000 XOF/mo → Emergency contact → Preferences → Submit
14. Creates 14 more renters. Each gets code RNT-0001 to RNT-0015.

**Day 3: Lease Creation**

15. `/lease-management/create` → 5-step wizard:
    - Renter: Aminata Diallo → Property: Résidence Riviera, Unit: Studio A1
    - Rent: 150,000 XOF, Deposit: 300,000 XOF, Apr 1 – Mar 31
    - Payment day: 1st, grace: 5 days, late fee: 5%
    - Agent fee: 150,000 XOF
    - Review → Create
16. Unit A1 status → "Occupied".
17. Repeats for 14 more leases. 15 of 20 units now occupied.

**Dashboard now shows:**
- Managed Properties: 2, Rented: 15
- Available: 5, Owners: 2, Prospects: 0
- Maintenance: 0

**Day 30: First Rent Collection**

18. `/lease-management/:id` → Payments tab → RecordPaymentWizard
    - Type: Rent → Select Aminata's lease → Amount: 150,000 XOF → Mobile Money → Submit
19. Payment recorded. Renter account credited, owner account credited (135,000 = rent - 10%), agency account credited (15,000 commission).
20. Repeats for 12 paying renters. 3 have outstanding balances.

**Day 30: Payment Wave**

21. `/owner-management/payment-waves` → Month: April, Wave 1
22. Dry run → shows Jean Kouassi: 675,000 XOF (5 studios × 135,000), SCI Lagunes: similar
23. Process wave → creates payouts
24. Create transfer orders → CSV export for bank

**Day 30: Financial Review**

25. `/accounts` → Renter tab: 12 accounts at zero (paid), 3 with outstanding
26. Owner tab: Jean Kouassi balance: 675,000 XOF
27. Agency tab: Commission income displayed

**Day 30: Reports**

28. `/reports` → Revenue chart shows first month. Occupancy: 75%.

**Ongoing: Prospect Pipeline**

29. Prospect "Kofi Mensah" created at `/prospect-management/create`
30. Visit scheduled via `ScheduleVisitModal` → Visit completed → Application submitted → Approved → Promoted to renter via `PromoteToRenterModal`
31. 13-step workflow tracks entire journey

**Ongoing: Maintenance**

32. Renter submits request at `/renter/maintenance/requests/create`: "Leaking faucet", Plumbing, Medium
33. Agency sees at `/maintenance/requests` → Approves → Assigns contractor → Marks complete

**Ongoing: Document Generation**

34. `/documents/generate` → Select "Rent Receipt" → Choose payment → Select template → Preview → Generate → Download PDF

---

# 36. Complete User Journey Timeline

```
1.  Login (/login) — enter email + password
2.  Dashboard (/) — see KPIs, zero state initially
3.  Onboard Owner (/owner-management/onboard) — 7-step wizard
4.  Create Property (/properties/create) — form with unit sheet
5.  Create Engagement (/engagements/create) — link owner-property-agency
6.  Onboard Renter (/renter-management/onboard) — 7-step wizard
7.  Create Lease (/lease-management/create) — 5-step wizard
8.  View Lease (/lease-management/:id) — check terms, unit, renter
9.  Record Payment (RecordPaymentWizard) — 4-step wizard
10. View Accounts (/accounts) — check renter/owner/agency balances
11. Process Payment Wave (/owner-management/payment-waves) — batch owner payouts
12. Manage Prospects (/prospect-management) — 13-step pipeline [flag]
13. Handle Maintenance (/maintenance/requests) — approve, assign, complete
14. Generate Documents (/documents/generate) — invoices, receipts, statements
15. View Reports (/reports) — revenue, occupancy, performance
16. Manage Team (/agency-operations) — invitations, roles
17. Configure Settings (/settings/profile, /settings/branding)
```

---

# 37. Edge Cases & Risk Areas

| Area | Risk | Impact |
|---|---|---|
| **Route paths** | Document generation routes don't validate entity existence | Could show empty form or crash on invalid entity |
| **Lease creation** | No frontend check that unit is not already leased | Could create duplicate leases for same unit |
| **Payment recording** | Amount not validated against expected rent | Overpayment/underpayment recorded without warning |
| **Owner deletion** | Backend rejects if active properties, but frontend must handle gracefully | Could show confusing error |
| **Bulk operations** | Bulk delete with no undo | Irreversible data loss |
| **Revenue fallback** | Frontend paginates ALL payments when stats endpoint returns 0 | Performance issue on large datasets |
| **403 tracking** | Permission denials stored in-memory only | Lost on page refresh; user may see flash of content then lock |
| **Feature flags** | Client-side only — no server validation | Savvy user could bypass by manipulating flags |
| **Prospect promote** | Auto-approves prospect if not already approved before creating renter | Could bypass approval workflow |
| **System admin blocking** | System admins blocked from ALL agency routes | Admin cannot troubleshoot agency-specific issues |
| **Renter portal placeholders** | 15+ routes render PlaceholderPage | Users may find "coming soon" frustrating |
| **Agency config** | Settings route disabled (redirects to profile) | Agency configuration not available |
| **Contractors page** | Placeholder only | Cannot assign contractors to work orders |
| **Audit trail** | Placeholder only | No actual audit logging visible |
| **Owner agreements** | Route exists but backend endpoint not enabled | Shows error/placeholder |
| **Offline handling** | No offline or retry-on-reconnect logic | Actions fail silently on network drop |
| **WebSocket reconnect** | Dashboard real-time may not reconnect after network interruption | KPIs stop updating |

---

# 38. Entity Relationship Map

```
Tenant (Organization)
 └── Users (staff with roles)
 └── Owners
      └── Owner Groups
      └── Properties
           └── Units
                └── Leases
                     └── Renter
                     └── Payments
                     └── Documents
           └── Expenses
      └── Engagements (owner ↔ agency)
      └── Owner Accounts (financial)
      └── Statements (income, expenses, adjustments)
      └── Bank Accounts
      └── Tax Accounts
 └── Renters
      └── Renter Accounts (financial)
      └── Maintenance Requests
      └── Identity Verification
 └── Prospects
      └── Visits
      └── Applications
      └── Workflow (13 steps)
 └── Invoices
 └── Sales Listings
 └── Schedules
 └── Notifications
 └── Agency Account (financial)
 └── Documents & Templates
```

**Key dependencies:**
- Lease requires: Property + Unit + Renter
- Unit requires: Property
- Property requires: Owner
- Engagement requires: Owner + Property
- Payment requires: Lease (or Invoice)
- Renter Account: auto-created with lease
- Owner Account: auto-created or manual
- Prospect → Renter: promotion workflow
- Document: requires Template + entity data

---

# 39. State Transition Reference

### Lease
```
Draft → Active → Renewed (new lease created)
Active → Terminated (early termination)
Active → Expired (past end date)
Active → Cancelled
```

### Unit
```
Available → Occupied (lease created)
Occupied → Available (lease terminated/expired)
Available → Under Maintenance
Under Maintenance → Available
```

### Prospect
```
New → Contacted → Visited → Applied → Approved → Converted (to renter)
Any → Rejected
```

### Maintenance Request
```
Submitted → Approved → In Progress → Completed
Submitted → Cancelled
Approved → Cancelled
```

### Work Order
```
Pending → Scheduled → In Progress → Completed
Any → Cancelled
Any → On Hold / Suspended
```

### Engagement
```
Draft → Active → Expired
Active → Paused → Active
Active → Closed
```

### Sales Listing
```
Draft → Active → Sold/Rented
Active → Paused → Active
Active → Expired
Active → Withdrawn
```

### Renter Account
```
Active → Settlement Initiated → Settlement Completed
Active → Written Off
Active → Escalated to Collections
```

### Owner Account
```
Active (ongoing credits/debits/payouts)
```

### Tenant (Organization)
```
Active → Suspended → Active
Active → Deactivated
```

### User
```
Pending (activation required) → Active
Active → Inactive (deactivated)
Active → Suspended
```

### Invoice
```
Draft → Generated → Sent → Viewed → Paid
Sent → Overdue
Any → Cancelled
```

---

*End of MAAGI Product Walkthrough. This document is derived entirely from the `frontend/maagi-ui-final/` Vue 3 frontend codebase and represents the complete product as it exists in code.*
