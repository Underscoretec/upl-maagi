# MAAGI UI: Business Capability Coverage & Gap Analysis

This document is a **product-control document**. It defines what MAAGI needs to be operationally complete, audits maagi-ui and maagi-ui-final by business capability (not just routes), and identifies gaps so maagi-ui-final can run the business and prioritize the backlog rationally.

---

## 1. Decision This Document Forces

**Primary objective (chosen for this document):** **Approve final for production and plan next 3 sprints.**

This document therefore delivers:

1. **Go/no-go:** Can maagi-ui-final run the business? (Operational completeness + Critical gaps.)
2. **Prioritized backlog:** What to build next (Critical → Important → Enhancement), with complexity so capacity is realistic.

If the objective changes (e.g. raise funding, freeze legacy), the same structure supports it; the primary objective is stated here so the doc forces a decision rather than becoming documentation theater.

---

## 2. Part 0: Operational Completeness

**What does MAAGI need to be operationally complete?**

Not "route complete" or "parity complete." **Operationally complete** means the system can run the core business with the right roles and data integrity.

### Core business outcomes

- **Onboard** a property and owner (agency can add properties and assign owners; owners can be created or linked).
- **Place a renter** (prospect → screening → lease → onboard; renter can view lease and pay rent).
- **Collect rent** (rent charges, payments, payment history; payment processing ties to lease and renter).
- **Run financial and tax reporting** (owner statements derivable from data; tax notices, declarations, payments; dashboards reconcile with transaction records).
- **Support owner self-service** (owner portal: view properties, financial summary, statements, tax center, documents, messages/announcements).
- **Support renter self-service** (renter portal: dashboard, pay rent, payment history, maintenance requests, lease overview, documents, statements, receipts, messages/announcements).
- **Manage agency operations** (properties, owners, leases, renters, prospects, engagements, maintenance, documents, schedules, invoices, payments, reports; team/users and roles where applicable).
- **System administration** (where required: tenant/organization management, platform users, roles, audit, security) so the platform can be operated and scaled.

### Minimum viable lifecycles

| Entity | Minimum lifecycle |
|--------|-------------------|
| **Property** | Create → Edit → (list/detail/search) → link to Owner; optional units. |
| **Owner** | Create → Edit → (list/detail) → link to properties, financials, statements, tax. |
| **Renter** | Create/Invite → Edit → Screen → Onboard → Active (lease, payments) → Offboard. |
| **Lease** | Create (Draft) → Activate → (Renew / Terminate / Modify) → Expired or Terminated. |
| **Maintenance request** | Create → Assign/Work → Complete (or cancel). |
| **Financial** | Rent charges, payments, transfers; owner statements; ledger/accounts traceable. |
| **Tax** | Notices, declarations, payments, reporting; owner tax summary. |
| **Documents** | Generate (lease, invoice, receipt, statement, etc.); store; associate to entity. |

### Who must be able to do what

- **Agency (admin/manager/property/finance roles):** Full CRUD on properties, owners, leases, renters, prospects; engagements; maintenance; financial operations (payments, statements, accounts); documents; reports; team/users and roles as configured.
- **Owner:** See own properties, financial summary, statements, tax center, documents; messages/announcements.
- **Renter:** See own lease, make payments, view payment history, submit maintenance, view documents/statements/receipts, messages/announcements.
- **System admin:** Tenant/org management, platform users, roles, audit trail, security (as defined for the product).

### Critical data and side effects

- **Financial records:** Every rent charge, payment, transfer, adjustment must be traceable; dashboards must reconcile with transaction data.
- **Tax reporting:** Tax notices, declarations, payments must tie to owner/property/accounts.
- **Notifications:** Key events (e.g. payment received, maintenance status) can trigger notifications where required.
- **Document generation:** Lease, invoice, receipt, statement, termination, renewal generated from system data and stored.
- **Dashboard updates:** KPIs and totals must derive from the same data as lists and detail views (no orphan or cosmetic numbers).

All subsequent gaps in this document are evaluated against this definition of operational completeness.

---

## 3. Role-Based Coverage Matrix

**7 UI profiles:** ADMIN_DASHBOARD, AGENCY_DASHBOARD, PROPERTY_DASHBOARD, FINANCIAL_DASHBOARD, OWNER_PORTAL, VENDOR_PORTAL, RENTER_PORTAL.

For each **domain**, the table below summarizes which profiles can **see** (reach the area), **act** (create/edit), and **submit** (final submit/approve) in **maagi-ui** vs **maagi-ui-final**. This exposes permission regression (e.g. page exists in final but a role lost access).

| Domain | maagi-ui: See | maagi-ui: Act | maagi-ui: Submit | maagi-ui-final: See | maagi-ui-final: Act | maagi-ui-final: Submit | Notes |
|--------|----------------|----------------|------------------|----------------------|----------------------|------------------------|-------|
| **Properties** | Agency, Property, Admin | Agency, Property | Agency, Property | Agency (permission-based: properties:read) | properties:write | Same | Final: Owner redirected to owner-property-detail for property view. |
| **Property owners** | Agency, Property, Admin | Agency, Property | Agency, Property | Agency (owners:read) | owners:write | Same | Final: owner-groups under property-owners. |
| **Leases** | Agency, Property, Financial | Agency, Property, Financial | Agency, Property, Financial | Agency (leases:read) | leases:write | Same | Lifecycle (renew/terminate/modify) — see Gap analysis. |
| **Renters** | Agency, Property | Agency, Property | Agency, Property | Agency (renters:read) | renters:write | Same | Final: renter-management list, onboard, detail, edit. |
| **Prospects** | Agency, Property | Agency, Property | Agency, Property | Agency (prospects:read) | prospects:write | Same | Final: prospect-management, create, detail, edit, calendar. |
| **Engagements** | Agency, Financial | Agency, Financial | Agency, Financial | Agency (financial:read gates nav) | Same | Same | Both: list, create, detail, edit, property-engagements. |
| **Financial (payments, accounts, invoices)** | Agency, Financial | Agency, Financial | Agency, Financial | Agency (financial:read); Owner (owner-financial) | Same | Same | Final: payments, accounts, invoices; owner-financial; renter-invoices. |
| **Property tax** | Agency, Financial, Owner | Agency, Owner (own) | Agency, Owner (own) | Agency; Owner (owner-tax) | Same | Same | Final: property-tax dashboard, notices, payments, legal, reports, declarations. |
| **Documents** | Agency, Owner (own), Renter (own) | Agency | Agency | Agency; Owner (owner-document-detail); Renter (placeholders) | Agency (generate, templates) | Same | Final: many renter doc routes = PlaceholderPage (UI only). |
| **Maintenance** | Agency, Renter (own requests) | Agency, Renter (submit) | Agency | Agency; Renter (renter-maintenance-* but placeholders) | Agency (full); Renter (submit — placeholder) | Same | Final: agency has full flow; renter maintenance = PlaceholderPage. |
| **Owner portal** | Owner | Owner (own data) | Owner | Owner (owner-dashboard, owner-financial, owner-tax, owner-property-detail, owner-document-detail) | Same | Same | Final: owner-messages, owner-announcements = PlaceholderPage. |
| **Renter portal** | Renter | Renter (pay, submit request) | Renter | Renter (dashboard, payment, history real; rest placeholders) | Renter (payment real; rest UI only) | Same | Final: payment history real; statements, receipts, lease, maintenance, etc. = PlaceholderPage. |
| **Users/Roles** | Admin, Agency (users/roles per tenant) | Admin, Agency | Admin, Agency | Agency (agency-operations team tab; users/roles routes); Platform admin (platform-users, roles-list, permissions-matrix) | Same | Same | maagi-ui: dedicated /users, /roles; final: users redirect to agency-operations; roles list/create/detail/edit. |
| **System / Tenant admin** | Admin only | Admin only | Admin only | Platform admin (organizations, platform-users, audit-trail, admin-security); no tenant ops center/templates/health/analytics | Same | Same | **Gap:** maagi-ui has tenant ops center, templates, health, analytics, tenant detail/edit; final has organizations, users, audit, security only. |

**Summary:** Final has broad role coverage for agency and owner; renter and system-admin coverage is partial (many renter screens are UI-only placeholders; system tenant management is reduced).

---

## 4. Domain-by-Domain Coverage

### 4.1 Auth

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Login (/login) → UnifiedLoginView; Register (/register); Forgot password; Reset password; Magic link verify (/auth/verify); Invitations accept (invitation, rental invitation, verify-magic-link); Signup flows (signup, signup/agency, signup/owner, signup/renter, signup/success); Tenant register/activate; Activate account. | Login (/login); Forgot password; Reset password; Magic link verify (/auth/verify); Invitation accept (/invitations/accept). No register, no multi-role signup, no tenant self-registration. |
| **Lifecycle** | Full: login, register, signup variants, magic link, invitations, password reset. | Partial: login, forgot/reset, magic link, one invitation accept. |
| **Data/side effects** | Auth state, session; invitation acceptance may create/link user. | Same where implemented. |
| **UI vs logic** | Full (real auth and signup flows). | Full for login/forgot/reset/magic link/invitation; no UI for register/signup variants. |

**Gap:** Register, signup (agency/owner/renter), tenant register/activate, activation view missing in final. Severity: 🟡 Important (needed for self-service signup if product requires it).

---

### 4.2 Properties

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Login → Role redirect or Dashboard → Sidebar: Portfolio → Properties → List (/properties); Create: /properties/create (optional :ownerId) → PropertyCreationWizard (Basics → Owner → Features → Units → Review) → Save draft or Submit; Search: /properties/search; Detail: /properties/:id; Edit: /properties/:id/edit. | Login → Home → Sidebar: Property Management → Properties → List; Create: /properties/create → CreatePropertyPage (multi-step form); Edit: /properties/:id/edit (same page); Detail: /properties/:id (owner redirected to owner-property-detail). |
| **Lifecycle** | Create (wizard), Edit, List, Detail, Search. | Create, Edit, List, Detail, Search. |
| **Data/side effects** | Creates property and unit records; can link owner; may affect dashboards. | Same intent (real API-backed CreatePropertyPage). |
| **Dependencies** | Owner (assignment in wizard); optional engagement later. | Same. |
| **Complexity** | Multi-step wizard (5 steps) + optional save draft. | Multi-step form (single page, multiple sections). |
| **UI vs logic** | Full (PropertyCreationWizard, API). | Full (CreatePropertyPage, API). |

**Gap:** No material lifecycle gap; flow exists in both. Optional: maagi-ui has explicit save-draft; confirm final has equivalent if required.

---

### 4.3 Property owners

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Sidebar: Portfolio → Property owners → List (/owners), Create (/owners/create), Detail (/owners/:id), Edit (/owners/:id/edit). Owner parameterized: /owners/:ownerId/properties, financials, statements, tax-center, reports, payment-history. | Sidebar: Property Management → Property owners → OwnerManagementPage (list); Groups (owner-groups); Create via flow; Detail (owner-detail), Edit (owner-edit); Owner onboarding (owner-onboard); Payment waves (owner-payment-waves); Owner financial (owner-management-financial); Statement detail (owner-statement-detail). |
| **Lifecycle** | Create, Edit, List, Detail; owner-scoped properties/financials/statements/tax/reports. | Create, Edit, List, Detail, Onboard, Payment waves, Financial, Statement detail. |
| **Data/side effects** | Owner and link to properties; financial/tax views read from backend. | Same; payment waves and owner financial are real. |
| **UI vs logic** | Full. | Full for list, detail, edit, onboard, payment waves, financial, statement. |

**Gap:** Minor: maagi-ui has explicit /owners/create route; final may use a different entry (e.g. from list). Owner-scoped routes in final exist (owner-management/:id, :ownerId/financial, statements). Parity largely present.

---

### 4.4 Leases

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Sidebar: Leasing → Leases → Dashboard (/leases/dashboard), List (/leases), Create (/leases/create), Detail (/leases/:id), Edit (/leases/:id/edit). | Sidebar: Leasing → Lease management → List; lease-dashboard (same page); lease-create; lease-detail; lease-edit; rent-payments (lease-management/rent-payments). |
| **Lifecycle** | Create (→ Draft), Activate, List, Detail, Edit. Renew / Terminate / Modify: present in domain and/or UI where implemented. | Create, List, Detail, Edit, Rent payments. **Renew and Terminate** are implemented on LeaseDetailPage (leaseApi.renewLease, leaseApi.terminateLease). Modify: via Edit (lease-edit). Lifecycle **complete** in final. |
| **Data/side effects** | Creates lease and rental records; affects financial (rent charges); may trigger document generation. | Same where implemented. |
| **Dependencies** | Property, Renter (and optionally Owner/Engagement). | Same. |
| **Complexity** | Multi-step wizard + document generation + financial posting. | CreateLeasePage, EditLeasePage, RentPaymentsPage — multi-step. |
| **UI vs logic** | Full (lease CRUD, rent payments). | Full for create, detail, edit, rent-payments; **Renew and Terminate** on LeaseDetailPage (API-backed); Modify via edit. |

**Gap:** None. Final supports Renew and Terminate on lease detail; Modify via lease-edit.

---

### 4.5 Renters (agency-side)

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Sidebar: Leasing → Renters (or equivalent) → List (/renters), Create (/renters/create), Detail (/renters/:id), Edit (/renters/:id/edit); Screening (/renters/screening); Onboarding (/renters/onboarding); Active (/renters/active); Offboarding (/renters/offboarding). | Sidebar: People → Renter management → List (renter-management); Onboard (renter-onboard); Detail (renter-detail); Edit (renter-edit). No dedicated screening, active, offboarding routes. |
| **Lifecycle** | Create → Edit → Screen → Onboard → Active → Offboard. | Create (via list?), Edit, Onboard. Screening, Active list, Offboarding: **missing or merged**. |
| **Data/side effects** | Renter and lease linkage; financial tracking. | Same where implemented. |
| **UI vs logic** | Full. | Full for list, onboard, detail, edit. Screening/active/offboarding may be partial or missing. |

**Gap:** Dedicated Screening, Active renters, Offboarding views/flows in maagi-ui may not exist in final as separate routes; confirm and mark as Important if missing.

#### 4.5.1 Renter portal: lease, balance, document, state, amendments (confirmed)

| Capability                       | maagi-ui | maagi-ui-final | Severity     |
| -------------------------------- | -------- | -------------- | ------------ |
| Renter can view lease start/end  | ✓ Yes   | ✓ Yes         | depends      |
| Renter can see current balance   | ✗ No    | ⚠ Partial    | 🔴 Critical  |
| Renter can see lease document    | ✗ No    | ✓ Yes         | 🔴 Critical  |
| Renter can see lease state       | ✓ Yes   | ✓ Yes         | 🔴 Critical  |
| Renter can see amendment history | ✗ No    | ✗ No          | 🟡 Important |

**Evidence (codebase):**

- **Lease start/end:** maagi-ui: `RenterLeaseSection.vue` shows `formatDate(lease.startDate) - formatDate(lease.endDate)`; dashboard shows `formatDate(lease.endDate)`. maagi-ui-final: `RenterDashboardPage.vue` shows "Lease Expires" with `formatDate(lease.end_date)`; `lease.start_date` used in `getNextDueDate(lease)` (start in data, end visible).
- **Current balance:** maagi-ui: `RenterLeaseBalanceView.vue` is a "Coming soon" placeholder. maagi-ui-final: `RenterInvoicePage.vue` shows "Outstanding" (count of unpaid invoices) and total invoice amount; no single "current balance" figure. `RentPaymentsPage.vue` has `total_outstanding` (financial summary) but is manager-facing. So final: partial (outstanding count + invoice totals; no dedicated renter balance view).
- **Lease document:** maagi-ui: `RenterLeaseAgreementView.vue` is "Coming soon". maagi-ui-final: `DocumentsManagementPage.vue` is renter-accessible (resolveRenterProfileId), document type "lease" exists; renter can list/filter documents and open lease docs if backend returns them.
- **Lease state:** maagi-ui: dashboard shows `getLeaseStatusBadge(lease.status)`. maagi-ui-final: `RenterDashboardPage.vue` shows `getLeaseStatusText(lease.status)` and `getLeaseStatusBadge(lease.status)`.
- **Amendment history:** maagi-ui: `RenterLeaseModificationsView.vue` is "Coming soon". maagi-ui-final: route `renter-lease/modifications` uses `PlaceholderPage.vue` (placeholder only).

**Recommendation:** Implement a renter-facing current balance (e.g. total amount due / total outstanding from financial API) and a real Lease modifications/amendment history page when backend supports it.

---

### 4.6 Engagements

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Sidebar: Portfolio → Engagements → List (/engagements), Create (/engagements/create), Detail (/engagements/:id), Edit (/engagements/:id/edit). | Sidebar: Property Management → Engagements → List, Create, Detail, Edit; property-engagements (properties/:id/engagements). |
| **Lifecycle** | CRUD; link to property/agency. | Same. |
| **Data/side effects** | Engagement records; may affect financial/commission. | Same. |
| **UI vs logic** | Full. | Full (EngagementListView, Create, Detail, Edit). |

**Gap:** None significant.

---

### 4.7 Financial (payments, accounts, statements, invoices)

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Financial dashboard (/financial), Owner payments (/financial/payments), Statements (/financial/statements), Commissions (/financial/commissions), Transfers (/financial/transfers), Owner reports (/financial/owner-reports), Accounts list/detail (/financial/accounts, /financial/accounts/:type/:id). Role-specific: financial-overview, process-payments, batch-operations, transfer-management, financial-reports. | Payments (manager processing); Accounts (accounts, account-detail); Invoices (invoices, generate-invoice, renter-invoices); invoice-detail redirects to document. Owner: owner-financial. |
| **Lifecycle** | Payments, statements, transfers, commissions, accounts — full. | Payments, accounts, invoices, owner financial. Statements/reports via reports or owner-financial. |
| **Data/side effects** | **Critical:** Creates/updates financial records; must be traceable; dashboards must reconcile. | Same; must verify reconciliation (see Financial integrity). |
| **UI vs logic** | Full. | Full for payments, accounts, invoices, owner-financial. |

**Gap:** Ensure owner statements and dashboard reconciliation are derivable in final (see §6 Financial data integrity).

---

### 4.8 Property tax

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Property tax dashboard, notices (list, create, detail, edit), payments, legal proceedings, reports, amending declarations, declarations, owner tax summary, property tax accounts. Owner: my-tax-center, my-tax-notices, my-tax-payments, my-tax-reports. | property-tax-dashboard; notices (list, create, detail, edit — some PlaceholderPage); payments (TaxPaymentsPage); legal (TaxLegalPage); reports (TaxReportsPage); declarations (TaxDeclarationsPage, TaxDeclarationDetailPage). Owner: owner-tax. |
| **Lifecycle** | Notices CRUD, payments, legal, reports, declarations. | Same; some notice screens placeholder. |
| **Data/side effects** | Tax records; affects owner reporting. | Same. |
| **UI vs logic** | Full. | Mixed: dashboard, payments, legal, reports, declarations real; some notice CRUD may be placeholder. |

**Gap:** Verify tax notices create/detail/edit in final are full (not placeholder). Severity: 🔴 Critical if tax is required for operations.

---

### 4.9 Documents

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Documents hub (/documents-hub); Templates (/documents/templates). Generate flows elsewhere (lease, invoice, etc.). | documents (DocumentsManagementPage); create-template, edit-template; generate-invoice; generate-document, generate-lease, generate-receipt, generate-termination, generate-renewal, generate-statement; document-detail; owner-document-detail; administration-templates. |
| **Lifecycle** | List, templates, generate (contextual). | List, templates, multiple generate flows, document detail. |
| **Data/side effects** | Document generation and storage; links to entity. | Same. |
| **UI vs logic** | Full. | Full for agency document generation and management; owner view (owner-document-detail) real. |

**Gap:** None critical for agency; renter document views in final are PlaceholderPage (see Renter portal).

---

### 4.10 Maintenance

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Agency: maintenance dashboard, requests list/create/detail, contractors. Renter: maintenance request, list, history, detail (real views). | Agency: maintenance-requests, maintenance-request-create, maintenance-request-detail, maintenance-work-orders, maintenance-work-order-detail, maintenance-contractors (all real). Renter: renter-maintenance-list, history, detail = **PlaceholderPage**. |
| **Lifecycle** | Create → Assign → Complete (or cancel). | Agency: full. Renter: submit request — **UI only** in final (placeholder). |
| **Data/side effects** | Maintenance records; may trigger notifications. | Same for agency; renter submit not wired. |
| **UI vs logic** | Full (agency + renter). | Full for agency; **Present (UI only)** for renter maintenance. |

**Gap:** Renter maintenance request/list/history/detail in final are placeholders. Severity: 🔴 Critical for renter portal trust.

---

### 4.11 Owner portal

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Owner: my/overview, my/payments, my/documents, my/messages, my/announcements, my/properties, my/property-performance, my/maintenance, my/financial-summary, my/statements, my/tax-center, my/tax-notices, my/tax-payments, my/tax-reports; profile/settings. | owner-dashboard, owner-financial, owner-tax, owner-property-detail, owner-document-detail; owner-messages, owner-announcements = **PlaceholderPage**. |
| **Lifecycle** | View properties, financials, statements, tax, documents, messages. | Same; messages/announcements UI only. |
| **Data/side effects** | Read-only financial/tax; document view. | Same where implemented. |
| **UI vs logic** | Full. | Full for dashboard, financial, tax, property detail, document detail; **UI only** for messages/announcements. |

**Gap:** Owner messages/announcements placeholders. Severity: 🟡 Important for portal completeness.

---

### 4.12 Renter portal

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Renter: dashboard, maintenance request/list/history/detail, payment, payment history/methods, notifications, preferences, messages, announcements, lease balance, emergency contact, contact manager, lease agreement, property/upload documents, statements, receipts, lease overview/renewal/move-in/move-out/modifications (real views). | Renter: renter-dashboard, renter-payment, renter-payment-history (real); renter-payment-methods, renter-maintenance-*, renter-notifications, renter-preferences, renter-messages, renter-announcements, renter-documents, renter-statements, renter-receipts, renter-lease-overview, renter-renewal-options, renter-move-in-checklist, renter-move-out-process, renter-lease-modifications = **PlaceholderPage**. |
| **Lifecycle** | Full self-service: pay, view history, submit maintenance, view lease/documents/statements/receipts, messages. | Payment and payment history **full**; rest **UI only**. |
| **Data/side effects** | Payment creates financial records; maintenance creates request; documents/statements read. | Payment real; others not wired. |
| **UI vs logic** | Full. | **Present (full):** dashboard, payment, payment-history. **Present (UI only):** all other renter portal screens. |

**Gap:** Most renter portal screens in final are placeholders. Severity: 🔴 Critical for renter trust (at minimum: maintenance submit, statements, receipts, lease overview should be real).

---

### 4.13 System / Tenant admin

| Aspect | maagi-ui | maagi-ui-final |
|--------|----------|----------------|
| **User story** | Tenants list (/tenants), operations center (/tenants/operations-center), templates (/tenants/templates), health monitoring (/tenants/health-monitoring), analytics (/tenants/analytics), tenant detail (/tenants/:id), tenant edit (/tenants/:id/edit). System: operations-center-dashboard, system-overview, platform-intelligence, system-users, system-roles, tenant-statistics, access-audit, platform-usage, tenant-health, system-performance, security-center, platform-config, system-reports. | Admin: organizations-list, organizations-create, organizations-detail, organizations-edit; platform-users; roles-list, roles-create, roles-detail, roles-edit; permissions-matrix; audit-trail; admin-security. **No** tenant operations center, tenant templates, tenant health, tenant analytics, tenant detail/edit. |
| **Lifecycle** | Tenant CRUD, ops center, templates, health, analytics. | Organization CRUD, users, roles, permissions, audit, security. No tenant-level ops/templates/health/analytics. |
| **UI vs logic** | Full (tenant management). | Full for organizations, users, roles, audit, security. **Missing:** tenant ops center, templates, health, analytics, tenant detail/edit. |

**Gap:** maagi-ui tenant management (operations center, templates, health monitoring, analytics, tenant detail/edit) not present in final. Severity: 🔴 Critical if platform must operate multiple tenants with those tools; 🟢 if product scope excludes them.

---

### 4.14 Onboarding, Users, Roles, Settings, Schedules, Sales, Reports, Navigation

- **Onboarding:** maagi-ui: onboarding-welcome, setup-wizard, team-setup, import. maagi-ui-final: onboarding-welcome, setup-wizard, team-setup. Import in maagi-ui only (or bulk-import in final).
- **Users:** maagi-ui: users-list, users-create, users-detail, users-edit (permission-guarded). maagi-ui-final: users redirect to agency-operations (team tab); users-detail, users-edit exist; users-create redirects to invite.
- **Roles:** Both have roles list, create, detail, edit; maagi-ui has role-assignments and permissions-matrix; final has permissions-matrix.
- **Settings:** Both have settings/profile; maagi-ui has agency-configuration; final has branding, agency redirects to profile.
- **Schedules:** maagi-ui: schedules, schedule-detail (basic). maagi-ui-final: schedules, schedules-calendar, schedules-create, schedule-detail, schedule-history (richer).
- **Sales:** maagi-ui: prospects (sales pipeline/leads via prospects). maagi-ui-final: sales-management, sales-pipeline, lead-management, sales-listing-create/detail/edit.
- **Reports:** Both have reports; maagi-ui has tenant-feature gate.
- **Navigation:** See §8.

---

## 5. State Model per Core Entity

For each core entity we define **states** and **transitions**, then state whether maagi-ui and maagi-ui-final support those transitions.

### 5.1 Lease

| State | Description |
|-------|-------------|
| Draft | Created, not yet active |
| Active | In effect |
| Renewed | Renewed into new term |
| Terminated | Ended early |
| Expired | End of term |
| Modified | Amended (e.g. rent change) |

| Transition | maagi-ui | maagi-ui-final |
|------------|----------|----------------|
| Create → Draft | ✓ (leases-create) | ✓ (lease-create) |
| Activate (Draft → Active) | ✓ (edit/activate flow) | ✓ (edit) |
| Renew (Active → Renewed) | ✓ (if implemented in UI) | ✓ (LeaseDetailPage: leaseApi.renewLease) |
| Terminate (Active → Terminated) | ✓ (if implemented) | ✓ (LeaseDetailPage: leaseApi.terminateLease) |
| Modify (Active → Modified) | ✓ (if implemented) | ✓ (via lease-edit) |

**Gap:** None. Final supports all key lease transitions.

### 5.2 Property

| State | Draft/Active (or equivalent) | Listed | Archived |
|-------|------------------------------|--------|----------|
| **Transitions** | Create, Edit, (List/Archive if supported) | ✓ both | ✓ both |

No major gap expected; both support create, edit, list, detail.

### 5.3 Owner

| State | Active | Inactive (if supported) |
|-------|--------|-------------------------|
| **Transitions** | Create, Edit, List, Detail | ✓ both | ✓ both |

No major gap.

### 5.4 Renter

| State | Prospect | Screened | Onboarded | Active | Offboarded |
|-------|----------|----------|-----------|--------|------------|
| **Transitions** | Create/Invite → Screen → Onboard → Active → Offboard | maagi-ui: screening, onboarding, active, offboarding routes | final: onboard only; screening/active/offboarding may be merged or missing |

**Gap:** Screening and Offboarding transitions in final — verify; if missing, mark 🟡 Important.

### 5.5 Maintenance request

| State | Open | In progress | Completed | Cancelled |
|-------|------|-------------|-----------|-----------|
| **Transitions** | Create → Assign → Complete/Cancel | ✓ maagi-ui (agency + renter submit) | final: agency full; renter = PlaceholderPage |

**Gap:** Renter cannot complete "Create" transition in final (UI only). 🔴 Critical for renter portal.

### 5.6 Invoice

| State | Draft | Issued | Paid | Cancelled |
|-------|-------|--------|------|------------|
| **Transitions** | Create → Issue → Pay | maagi-ui: via financial/documents | final: invoices, generate-invoice, document detail |

Assumed present in both for agency; renter invoice view in final (renter-invoices) is real.

### 5.7 Payment

| State | Pending | Completed | Failed | Refunded |
|-------|---------|-----------|--------|----------|
| **Transitions** | Create payment → Complete/Fail | ✓ both (payment processing, renter payment) | ✓ both |

No major gap if payment-return and renter-payment are wired.

---

## 6. Gap Analysis (Business Capability)

| Capability / Workflow | In maagi-ui-final? | Roles supported (final) | Severity | Notes |
|------------------------|--------------------|-------------------------|----------|-------|
| Auth: Register, multi-role signup, tenant register/activate | No | — | 🟡 Important | Required for self-service signup if in scope. |
| Lease: Renew / Terminate / Modify | Yes | Agency | — | Final: Renew and Terminate on LeaseDetailPage; Modify via edit. |
| Renter: Screening, Active list, Offboarding | Partial or No | Agency | 🟡 Important | May be merged into list/onboard; confirm. |
| Renter portal: Maintenance (submit, list, history, detail) | Present (UI only) | Renter | 🔴 Critical | PlaceholderPage; must be wired. |
| Renter portal: Statements, receipts, lease overview, renewal, move-in/out, modifications | Present (UI only) | Renter | 🔴 Critical | PlaceholderPage; renter trust. |
| Renter portal: Payment methods, notifications, preferences, messages, announcements, documents | Present (UI only) | Renter | 🟡 Important | PlaceholderPage. |
| Owner portal: Messages, announcements | Present (UI only) | Owner | 🟡 Important | PlaceholderPage. |
| System admin: Tenant operations center, templates, health, analytics, tenant detail/edit | No | — | 🔴 Critical or 🟢 | Critical if platform operates tenants; else Enhancement. |
| Property tax: Notices create/detail/edit (if placeholder) | Partial | Agency, Owner | 🔴 Critical | Verify; tax is business-critical. |
| Financial: Traceability, reconciliation, owner statements, payment–lease–renter tie | To be verified | — | 🔴 Critical | See §7. |

---

## 7. Financial Data Integrity Coverage

| Question | maagi-ui | maagi-ui-final | Notes |
|----------|----------|----------------|--------|
| **Are all financial events traceable?** | Yes (financial modules, accounts, statements) | Partial (verify: payments, accounts, invoices, owner-financial; ensure every event has audit path) | Any "No" or "Partial" in final = Critical. |
| **Do dashboards reconcile with transaction records?** | Yes (dashboard and transaction data from same APIs) | Verify (dashboard totals must derive from same data as transaction lists) | If dashboards are cosmetic = Critical gap. |
| **Are owner statements derivable from system data?** | Yes (owner statements view and backend) | Verify (owner-financial, statement detail; generated statements must match ledger) | Owner trust. |
| **Does payment processing tie to lease + renter correctly?** | Yes (lease and renter context in payment flows) | Verify (renter-payment, payment-return; payment must associate to correct lease/renter) | Misapplied payments = Critical. |

**Output:** Complete the table above with Yes/No/Partial after verification. Any **No** or **Partial** in final for a row = **Critical** gap; operational completeness fails until resolved.

---

## 8. Portal Parity (First-Class)

- **Owner portal:** Required capabilities = dashboard, properties (view), financial summary, statements, tax center, documents (view), messages/announcements. **Gap:** Messages/announcements are UI only in final. Rest is present. Severity: 🟡 Important.
- **Renter portal:** Required capabilities = dashboard, pay rent, payment history, maintenance (submit + list + detail), lease overview, documents, statements, receipts, messages/announcements. **Gap:** Only dashboard, pay rent, payment history are full in final; everything else is PlaceholderPage. Severity: 🔴 Critical. At minimum: maintenance submit, statements, receipts, lease overview must be real for trust.

---

## 9. Navigation Consistency Audit

- **Domain grouping:** maagi-ui: Portfolio (owners, properties, engagements), Leasing (leases, renters, prospects), Finance, Documents, etc. maagi-ui-final: Property Management (property-owners, properties, engagements), People (renter-management, prospect-management), Finance (invoices, payments, property-tax, accounts), Leasing (lease-management, rent-payments), Operations (documents, maintenance, schedules, sales). Grouping is consistent and logical.
- **Discoverability:** Final has clear sidebar; create actions (e.g. create property, create lease) are reachable from list or nav. Property-scoped engagements (property-engagements) exist. Create maintenance from context may vary; confirm.
- **Sidebar logic:** Final shows different nav for platform admin (organizations, users, roles, permissions, audit, security) vs agency (full menu). Owner and renter see their own nav. No major fragmentation; renter items exist but many are placeholders (UX debt until wired).

---

## 10. Candidates for Decommission

We are **not** aiming for strict parity. The following in maagi-ui are candidates to **not** migrate, so final does not carry legacy complexity. The team should commit to this list or document exceptions.

| Feature / screen in maagi-ui | Decision | Reason |
|------------------------------|----------|--------|
| **Legacy login** (/legacy-login) | Do not migrate | Single login in final. |
| **Test i18n** route | Do not migrate | Dev-only. |
| **Duplicate role-assignments** (same view as roles-list) | Do not migrate | Single roles list in final. |
| **Multiple dashboard aliases** (e.g. agency-dashboard vs agency-overview) | Consolidate | One home/dashboard per role in final. |
| **Deep system admin screens** (e.g. platform-intelligence, tenant-health, system-performance if unused) | Evaluate | Migrate only if required for operations; else decommission. |
| **Tenant self-registration** (/tenant/register, /tenant/activate) | Product decision | Migrate only if self-serve tenant signup is in scope. |
| **Signup variants** (signup/owner, signup/renter, etc.) | Product decision | Migrate if self-service signup is required; else decommission. |

**Output:** When someone asks "Where did X go?", this section answers: "Intentionally decommissioned; see §10," or "Not yet migrated; see Gap analysis."

---

## 11. Coverage Checklist & Summary

**maagi-ui-final must implement the following to be operationally complete (per Part 0):**

| Capability | Lifecycle complete? | Roles supported? | Data/side effects reconnected? | Status | Severity |
|------------|----------------------|------------------|---------------------------------|--------|----------|
| Properties | Yes | Yes | Yes | Done | — |
| Property owners | Yes | Yes | Yes | Done | — |
| Leases (create, list, detail, edit, rent payments, renew, terminate) | Yes | Yes | Yes | Done | — |
| Renters (agency) | Partial (screening/offboarding TBD) | Yes | Yes | To do | 🟡 |
| Engagements | Yes | Yes | Yes | Done | — |
| Financial (payments, accounts, invoices, owner financial) | Yes | Yes | Verify reconciliation | To do (verify) | 🔴 |
| Property tax | Yes (verify notice CRUD) | Yes | Yes | To do (verify) | 🔴 |
| Documents (agency + owner view) | Yes | Yes | Yes | Done | — |
| Maintenance (agency) | Yes | Yes | Yes | Done | — |
| Maintenance (renter submit/list/detail) | No (UI only) | Renter | No | To do | 🔴 |
| Owner portal (core) | Yes (messages/announcements UI only) | Owner | Yes | To do (messages) | 🟡 |
| Renter portal (payment, history) | Yes | Renter | Yes | Done | — |
| Renter portal (maintenance, statements, receipts, lease, etc.) | No (UI only) | Renter | No | To do | 🔴 |
| System / Tenant admin (tenant ops, templates, health, analytics) | No | — | — | To do or Decommission | 🔴 or 🟢 |
| Auth (register, signup variants) | No | — | — | To do or Decommission | 🟡 |

**Summary:** Final can run **agency-side** operations (properties, owners, leases including renew/terminate, renters, engagements, financial, tax, documents, maintenance, schedules, sales, reports) with permission-based roles. **Gaps that block operational completeness:** (1) Renter portal beyond payment (maintenance, statements, receipts, lease overview — currently placeholders), (2) Financial integrity verification (traceability, reconciliation, owner statements, payment–lease–renter), (3) Property tax notice CRUD if placeholder, (4) System tenant management or explicit decommission. **Next step:** Prioritize Critical gaps for the next 3 sprints and verify financial integrity in final.
