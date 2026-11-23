# MAAGI Application – QA Overview

**Audience:** QA Manager / QA Engineers  
**Purpose:** Single reference for all pages, flows, brief, summary, and logic for test planning and coverage.

---

## 1. Brief & Summary

### Product

**MAAGI** is a production-grade **real estate / property management** system with:

- **Backend:** Go (Gin), Domain-Driven Design, PostgreSQL, NATS, JWT auth.
- **Frontend:** Vue 3 (Composition API), TypeScript, Tailwind, Pinia, i18n (EN/FR).
- **Architecture:** Multi-tenant, role-based. **7 UI profiles** (Admin, Agency, Property, Financial, Owner, Vendor, Renter) with adaptive navigation and permissions.

### Core Capabilities

- **Properties:** Create, edit, list, detail; units; expenses; documents/images.
- **Owners:** List, detail, edit, onboard; assign properties; financial/statements.
- **Renters:** List, detail, edit, onboard; payments; leases.
- **Leases:** Create, edit, list, detail; terms, status, documents.
- **Prospects:** List, detail, create, edit; calendar; visit scheduling.
- **Maintenance:** Requests, work orders, contractors.
- **Finance:** Invoices, payments, owner statements, payment processing.
- **Documents:** Management, templates, generation (invoice, lease, receipt, termination, renewal, statement).
- **Schedules:** List, calendar, create, detail, history.
- **Team & settings:** Agency operations, team management (agency_admin), branding, draft approvals.

### Default Test Password

All test users: **`password123`**.

---

## 2. All Pages (Routes)

Routes are under `AppLayout` (authenticated) unless noted. Paths are relative to app base (e.g. `/` = home).

| #                     | Path                                                 | Route Name                      | Component (View)                         | Description                                                                                                              |
| --------------------- | ---------------------------------------------------- | ------------------------------- | ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| **Public (no auth)**  |
| 1                     | `/login`                                             | `login`                         | LoginPage                                | Login form                                                                                                               |
| 2                     | `/invitations/accept`                                | `invitation-accept`             | InvitationAcceptPage                     | Accept team invitation                                                                                                   |
| **Main app (layout)** |
| 3                     | `/`                                                  | `home`                          | HomePage                                 | Dashboard (agency); redirects by role (owner→owner-dashboard, renter→renter-dashboard, system admin→first allowed route) |
| 4                     | `/payments`                                          | `payments`                      | ManagerPaymentProcessingPage             | Payment processing (finance)                                                                                             |
| 5                     | `/property-owners`                                   | `property-owners`               | OwnerManagementPage                      | Owner list (alias)                                                                                                       |
| 6                     | `/properties`                                        | `properties`                    | PropertiesPage                           | Property list, filters, bulk import entry                                                                                |
| 7                     | `/properties/create`                                 | `create-property`               | CreatePropertyPage                       | Create property wizard (steps: basic, address, details, legal, value, units, review)                                     |
| 8                     | `/properties/:id/edit`                               | `property-edit`                 | CreatePropertyPage                       | Edit property (same wizard, pre-filled)                                                                                  |
| 9                     | `/properties/:id`                                    | `property-detail`               | PropertyDetailPage                       | Property detail, tabs (units, expenses, documents, etc.)                                                                 |
| 10                    | `/properties/:propertyId/expenses/record`            | `record-expense`                | RecordExpensePage                        | Record expense for a property                                                                                            |
| 11                    | `/renter-management`                                 | `renter-management`             | RenterManagementPage                     | Renter list                                                                                                              |
| 12                    | `/renter-management/onboard`                         | `renter-onboard`                | RenterOnboardingPage                     | Onboard new renter                                                                                                       |
| 13                    | `/renter-management/:id`                             | `renter-detail`                 | RenterDetailPage                         | Renter detail                                                                                                            |
| 14                    | `/renter-management/:id/edit`                        | `renter-edit`                   | RenterEditPage                           | Edit renter                                                                                                              |
| 15                    | `/renter-dashboard`                                  | `renter-dashboard`              | RenterDashboardPage                      | Renter self-service dashboard                                                                                            |
| 16                    | `/payment/return`                                    | `payment-return`                | PaymentReturnPage                        | Payment return/callback                                                                                                  |
| 17                    | `/payment/:id`                                       | `renter-payment`                | RenterPaymentPage                        | Renter payment page                                                                                                      |
| 18                    | `/owner-dashboard`                                   | `owner-dashboard`               | OwnerDashboardPage                       | Owner portal dashboard                                                                                                   |
| 19                    | `/owner-financial`                                   | `owner-financial`               | OwnerFinancialPage                       | Owner financial (standalone)                                                                                             |
| 20                    | `/prospect-management`                               | `prospect-management`           | ProspectManagementPage                   | Prospect list                                                                                                            |
| 21                    | `/prospect-management/create`                        | `prospect-create`               | CreateProspectPage                       | Create prospect                                                                                                          |
| 22                    | `/prospect-management/:id`                           | `prospect-detail`               | ProspectDetailPage                       | Prospect detail                                                                                                          |
| 23                    | `/prospect-management/:id/edit`                      | `prospect-edit`                 | EditProspectPage                         | Edit prospect                                                                                                            |
| 24                    | `/prospect-management/:id/calendar`                  | `prospect-calendar`             | ProspectCalendarPage                     | Prospect calendar                                                                                                        |
| 25                    | `/schedules`                                         | `schedules`                     | SchedulesManagementPage                  | Schedules list                                                                                                           |
| 26                    | `/schedules/calendar`                                | `schedules-calendar`            | SchedulesCalendarPage                    | Schedules calendar view                                                                                                  |
| 27                    | `/schedules/create`                                  | `schedules-create`              | CreateSchedulePage                       | Create schedule                                                                                                          |
| 28                    | `/schedules/:id`                                     | `schedule-detail`               | ScheduleDetailPage                       | Schedule detail                                                                                                          |
| 29                    | `/schedules/:id/history`                             | `schedule-history`              | ScheduleHistoryPage                      | Schedule history                                                                                                         |
| 30                    | `/owner-management`                                  | `owner-management`              | OwnerManagementPage                      | Owner list                                                                                                               |
| 31                    | `/owner-management/onboard`                          | `owner-onboard`                 | OwnerOnboardingPage                      | Onboard new owner                                                                                                        |
| 32                    | `/owner-management/:id`                              | `owner-detail`                  | OwnerDetailPage                          | Owner detail; property listings; add property (modal: list + “Create new property” link)                                 |
| 33                    | `/owner-management/:id/edit`                         | `owner-edit`                    | OwnerEditPage                            | Edit owner                                                                                                               |
| 34                    | `/owner-management/:ownerId/financial`               | `owner-management-financial`    | OwnerFinancialPage                       | Owner financial                                                                                                          |
| 35                    | `/owner-management/:ownerId/statements/:statementId` | `owner-statement-detail`        | OwnerStatementDetailPage                 | Owner statement detail                                                                                                   |
| 36                    | `/draft-approvals`                                   | `draft-approvals`               | DraftApprovalsPage                       | Draft approvals (meta: requiresAdmin)                                                                                    |
| 37                    | `/sales-management`                                  | `sales-management`              | SalesManagementPage                      | Sales listings                                                                                                           |
| 38                    | `/agency-operations`                                 | `agency-operations`             | AgencyOperationsPage                     | Agency ops (overview, team tab); beforeEnter: agency roles only                                                          |
| 39                    | `/maintenance/requests`                              | `maintenance-requests`          | MaintenanceRequestsPage                  | Maintenance requests list                                                                                                |
| 40                    | `/maintenance/requests/create`                       | `maintenance-request-create`    | CreateMaintenanceRequestPage             | Create maintenance request                                                                                               |
| 41                    | `/maintenance/requests/:id`                          | `maintenance-request-detail`    | MaintenanceRequestDetailPage             | Maintenance request detail                                                                                               |
| 42                    | `/maintenance/work-orders`                           | `maintenance-work-orders`       | WorkOrdersPage                           | Work orders list                                                                                                         |
| 43                    | `/maintenance/work-orders/:id`                       | `maintenance-work-order-detail` | WorkOrderDetailPage                      | Work order detail                                                                                                        |
| 44                    | `/maintenance/contractors`                           | `maintenance-contractors`       | ContractorsPage                          | Contractors list                                                                                                         |
| 45                    | `/invoices`                                          | `invoices`                      | InvoiceManagementPage                    | Invoice list                                                                                                             |
| 46                    | `/documents/generate/invoice`                        | `generate-invoice`              | InvoiceGenerationPage                    | Generate invoice                                                                                                         |
| 47                    | `/invoices/generate`                                 | `invoice-generation`            | redirect → `/documents/generate/invoice` | —                                                                                                                        |
| 48                    | `/invoices/:id`                                      | `invoice-detail`                | redirect → `/documents/:id`              | —                                                                                                                        |
| 49                    | `/lease-management`                                  | `lease-management`              | LeaseManagementPage                      | Lease list                                                                                                               |
| 50                    | `/lease-management/create`                           | `lease-create`                  | CreateLeasePage                          | Create lease                                                                                                             |
| 51                    | `/lease-management/:id`                              | `lease-detail`                  | LeaseDetailPage                          | Lease detail; beforeEnter: UUID + reserved path check                                                                    |
| 52                    | `/lease-management/:id/edit`                         | `lease-edit`                    | EditLeasePage                            | Edit lease                                                                                                               |
| 53                    | `/documents`                                         | `documents`                     | DocumentsManagementPage                  | Documents list                                                                                                           |
| 54                    | `/bulk-import`                                       | `bulk-import`                   | BulkImportPage                           | Bulk import (owners, properties, renters, etc.)                                                                          |
| 55                    | `/documents/templates/create`                        | `create-template`               | CreateTemplatePage                       | Create document template                                                                                                 |
| 56                    | `/documents/templates/:id/edit`                      | `edit-template`                 | CreateTemplatePage                       | Edit template                                                                                                            |
| 57                    | `/settings/branding`                                 | `company-branding`              | CompanyBrandingSettingsPage              | Company branding                                                                                                         |
| 58                    | `/settings/document-branding`                        | `document-branding`             | DocumentBrandSettingsPage                | Document branding                                                                                                        |
| 59                    | `/documents/generate`                                | `generate-document`             | GenerateDocumentPage                     | Generate document (renter blocked → renter-dashboard)                                                                    |
| 60                    | `/documents/generate/lease`                          | `generate-lease`                | GenerateLeasePage                        | Generate lease                                                                                                           |
| 61                    | `/documents/generate/receipt`                        | `generate-receipt`              | GenerateReceiptPage                      | Generate receipt                                                                                                         |
| 62                    | `/documents/generate/termination`                    | `generate-termination`          | GenerateTerminationPage                  | Generate termination                                                                                                     |
| 63                    | `/documents/generate/renewal`                        | `generate-renewal`              | GenerateRenewalPage                      | Generate renewal                                                                                                         |
| 64                    | `/documents/generate/statement`                      | `generate-statement`            | GenerateStatementPage                    | Generate statement                                                                                                       |
| 65                    | `/documents/:id`                                     | `document-detail`               | DocumentDetailPage                       | Document detail; beforeEnter: invalid IDs + UUID check                                                                   |
| 66                    | `/profile`                                           | `profile`                       | ProfilePage                              | User profile                                                                                                             |
| 67                    | `/permission-denied`                                 | `permission-denied`             | PermissionDeniedPage                     | 403 permission denied                                                                                                    |
| 68                    | `*` (under layout)                                   | `not-found`                     | NotFoundPage                             | 404 inside app                                                                                                           |
| 69                    | `*` (root)                                           | `not-found-root`                | NotFoundPage                             | 404 at root                                                                                                              |

---

## 3. Main User Flows

### 3.1 Authentication

- **Login:** `/login` → submit credentials → JWT stored → redirect to `redirect` query or home.
- **Post-login redirect by role:**
  - Property owner → `owner-dashboard`.
  - Renter → `renter-dashboard`.
  - Platform/System admin → first allowed route (no agency dashboard).
  - Agency roles → `home` (dashboard).
- **Invitation:** `/invitations/accept` (public) → accept invite → then login/redirect.
- **Logout:** Clears auth; redirect to login.

### 3.2 Property

- **List:** `properties` → filters, search, pagination → open `property-detail` (by id).
- **Create:** `properties` → “Create” → `create-property` → wizard (basic info, address, details, legal, value, units, review) → submit → property created → redirect to detail or list.
- **Edit:** `property-detail` → “Edit” → `property-edit` (same wizard, pre-filled) → save.
- **Units:** On create/edit (wizard step); on `property-detail` in Units tab (list, add, bulk add).
- **Expenses:** `property-detail` or link → `record-expense` for `:propertyId` → submit.
- **Assign property to owner:** `owner-detail` → “Add Property” → modal with list of available properties + “Create a new property” link → select property → “Add” → PATCH `/properties/:id/transfer` (assign to owner) → modal closes, list refreshes.

### 3.3 Owner

- **List:** `owner-management` (or `property-owners`) → list, filters → open `owner-detail`.
- **Onboard:** `owner-management` → “Onboard” → `owner-onboard` → form → submit.
- **Detail:** `owner-detail` → profile, bank accounts, **property listings** (grid/map), financial summary, statements.
- **Add property to owner:** See “Assign property to owner” under Property.
- **Edit:** `owner-detail` → “Edit” → `owner-edit` → save.
- **Financial:** `owner-detail` or `owner-management/:ownerId/financial`; statement detail `owner-statement-detail`.

### 3.4 Renter

- **List:** `renter-management` → list → `renter-detail` or `renter-edit`.
- **Onboard:** `renter-management` → onboard → `renter-onboard`.
- **Detail/Edit:** `renter-detail` → view/edit; payments, leases, documents from detail.
- **Renter self-service:** `renter-dashboard`, `renter-payment`, `payment-return`.

### 3.5 Lease

- **List:** `lease-management` → filters, search → `lease-detail` (by id).
- **Create:** `lease-management` → “Create” → `lease-create` → form (property, unit, renter, terms) → submit.
- **Detail:** `lease-detail` → view; “Edit” → `lease-edit`.
- **Edit:** `lease-edit` → edit status, contract URL, terms (payment day, grace, late fee %, notice, auto-renewal, pets, occupants, maintenance responsibilities) → save → back to detail.

### 3.6 Prospect

- **List:** `prospect-management` → create/edit/detail/calendar.
- **Create:** `prospect-create`; **Edit:** `prospect-edit`; **Detail:** `prospect-detail`; **Calendar:** `prospect-calendar`.

### 3.7 Maintenance

- **Requests:** `maintenance-requests` → list → `maintenance-request-create` or `maintenance-request-detail`.
- **Work orders:** `maintenance-work-orders` → list → `maintenance-work-order-detail`.
- **Contractors:** `maintenance-contractors`.

### 3.8 Finance & Documents

- **Invoices:** `invoices` (list); generate via `generate-invoice` (modal or page).
- **Payments:** `payments` (ManagerPaymentProcessingPage).
- **Documents:** `documents` → list; `document-detail` for `:id`; generation routes: invoice, lease, receipt, termination, renewal, statement.
- **Templates:** `create-template`, `edit-template` (CreateTemplatePage); renter blocked from `generate-document`.

### 3.9 Schedules

- **List/calendar:** `schedules`, `schedules-calendar` → `schedules-create` or `schedule-detail` → `schedule-history`.

### 3.10 Agency & Settings

- **Agency operations:** `agency-operations` (agency roles only); tab “team” guarded by `canManageTeam` (agency_admin).
- **Draft approvals:** `draft-approvals` (requiresAdmin).
- **Branding:** `company-branding`, `document-branding` (settings access = agency_admin, not system admin).
- **Profile:** `profile`.

---

## 4. Logic & Rules

### 4.1 Route Guards (router)

- **Public (no auth):** `login`, `invitation-accept`. All other routes require auth.
- **Post-login redirect:**
  - `/` (home): property_owner → owner-dashboard; renter → renter-dashboard; platform_admin/system_admin → `systemAdminFirstRoute`; else home.
- **Agency-only:** `agency-operations` (beforeEnter: non-agency → owner-dashboard / renter-dashboard / home).
- **Admin-only:** `draft-approvals` (meta requiresAdmin).
- **Team tab:** `agency-operations?tab=team` → redirect to `?tab=overview` if not `canManageTeam`.
- **Settings:** `company-branding`, `document-branding` → redirect home if not `canAccessSettings`.
- **Renter blocked:** `generate-document`, `create-template`, `edit-template` → redirect to renter-dashboard.
- **Lease/document IDs:** `lease-management/:id` and `documents/:id` validate UUID and reserved path segments; invalid → redirect to list.

### 4.2 Role & Domain Access (useRolePermissions)

- **Canonical roles:** agency_admin, agency_manager, property_manager, finance_manager, maintenance_coordinator, leasing_agent, property_agent, property_owner, renter, platform_admin, system_admin.
- **Domains (for canAccess):** dashboard, properties, owners, renters, prospects, leases, maintenance, finance, documents, schedules, sales, team, settings, agency-operations-overview.
- **Team & Settings:** Only agency_admin (and not system admin) → `canManageTeam`, `canAccessSettings`.
- **System admin:** Platform/System admin or system tenant → no agency dashboard, no draft-approvals/agency-operations/settings.
- **403 handling:** API client uses `urlToDomain()` + `canAccess(domain, 'READ')`; no access → redirect to `permission-denied`.

### 4.3 Property–Owner Assignment

- **Backend:** No PATCH `/properties/:id` for owner. Use **PATCH `/properties/:id/transfer`** with `new_owner_id` (and optional `reason`).
- **Frontend:** “Add property to owner” uses `transferPropertyOwnership` (same endpoint); `updatePropertyOwner` in API service delegates to it.

### 4.4 Test Users (from CLAUDE)

- **Password:** `password123` for all.
- **System:** `sysadmin@maagi.com` (Platform Administrator).
- **Agency (MAAGI Demo):**
  - `admin@maagi-demo.com` (Agency Administrator),
  - `agency@maagi-demo.com`, `finance@maagi-demo.com`, `property@maagi-demo.com`,
  - `owner@maagi-demo.com`, `vendor@maagi-demo.com`, `renter@maagi-demo.com`.
- **Renter (if used):** `renter01@maagi-demo.com` (tenant01 may exist via migration).

---

## 5. File Reference (Frontend)

- **Router:** `frontend/maagi-ui-final/src/router/index.ts`
- **Role/permissions:** `frontend/maagi-ui-final/src/composables/useRolePermissions.ts`
- **Views:** `frontend/maagi-ui-final/src/views/*.vue`
- **API services:** `frontend/maagi-ui-final/src/services/*.ts`
- **Auth store:** `frontend/maagi-ui-final/src/stores/auth.ts`

---

## 6. QA Checklist Hints

- **Coverage:** For each row in §2, confirm page loads (with at least one role that has access), and main actions (submit, navigate) work.
- **Flows:** Walk §3 end-to-end (e.g. create property → add units → assign to owner; create lease → edit lease).
- **Guards:** Test redirects for unauthenticated, wrong role (e.g. renter on agency-operations, non-admin on draft-approvals/settings).
- **403:** Trigger API call in a domain user cannot read → expect permission-denied or no data per product behavior.
- **i18n:** Switch EN/FR and spot-check labels and messages on critical pages.
- **Ids:** Use invalid UUIDs or reserved path segments on `lease-management/:id` and `documents/:id` → expect redirect, no server error.

---

_Document generated for QA. Update when routes or flows change._
