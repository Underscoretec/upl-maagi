# Agency Dashboard Navigation Reorganization

## Problem Statement

The agency dashboard sidebar has grown organically and now presents several usability issues:

1. **Lease Management is inaccessible** — Routes exist (`/leases`, `/leases/create`, `/leases/:id`) but no sidebar entry points them. This is a critical business function with no navigation path.
2. **Flat structure** — 12 top-level items make the sidebar long and hard to scan. Users must scroll to reach items like Tax Center, Schedules, and Configuration.
3. **Inconsistent grouping** — "Renters" and "Renter Management" are separate top-level items. "Agency Operations" is vague. Tax Center has 6 sub-items taking significant vertical space.
4. **Feature discoverability** — New features (Sales, Communication Center) are flagged with "NEW" badges but lack logical grouping with related functions.

## Current Sidebar Structure (12 top-level items)

```
Dashboard
Property Owners                 ← Client management
Properties                      ← Property management
Renters                         ← List view
Renter Management (NEW)         ← Prospects, Screening
  ├── Prospects
  └── Applicant Screening
Sales Management (NEW)          ← Sales pipeline
Agency Operations (Enhanced)    ← Staff management
Maintenance                     ← Requests & dashboard
  ├── Dashboard
  └── Requests
Tax Center                      ← 6 sub-items
  ├── Dashboard
  ├── Tax Records
  ├── Tax Accounts
  ├── Tax Notices
  ├── Tax Payments
  └── Legal Proceedings
Schedules
Communication Center (NEW)
Configuration
```

**Missing:** Lease Management, Financial Overview, Reports/Analytics

---

## Proposal A: Functional Grouping (Recommended)

Organize the sidebar into **5 logical groups** based on business function, with collapsible sections. Each group maps to a core agency workflow.

```
Dashboard                           ← Home / KPI overview

PORTFOLIO
  Property Owners                   ← Owner list + management (primary entity)
  Properties                        ← Property list + management
  Sales Listings                    ← Properties for sale (pipeline, listings, offers)

LEASING
  Leases                            ← Lease list, create, manage (RESTORED)
  Renters                           ← Active + former renters
  Prospects & Screening             ← Prospect pipeline + applicant verification (unified workflow)

FINANCE
  Financial Overview                ← Revenue, payments summary
  Payment Center                    ← Process payments
  Tax Center                        ← Dashboard + records (collapsed)
  Schedules                         ← Invoice schedules

DOCUMENTS
  Contracts & Leases                ← Signed lease agreements, management contracts
  Invoices & Receipts               ← Rent invoices, payment receipts, fee invoices
  Statements                        ← Owner statements, tenant statements, financial reports
  Tax Documents                     ← Tax declarations, notices, certificates
  Correspondence                    ← Letters, notices to tenants/owners, legal notices

OPERATIONS
  Maintenance                       ← Dashboard + requests
  Communication Center              ← Messaging
  Agency Operations                 ← Staff, team management

SETTINGS
  Configuration                     ← Agency settings
```

### Design Decisions

**Owners ranked first in Portfolio:** Owners are the agency's primary clients — the relationship starts with onboarding an owner, then managing their properties. The natural workflow is Owner → Properties → Leases, so the sidebar reflects this top-down hierarchy.

**No standalone Units entry:** Units are always viewed in the context of their parent property (property detail → units tab). A standalone units list would lack context — users would see "Unit A3" without knowing which building it belongs to. Units remain accessible via the property detail view.

**Prospects & Screening combined:** Screening is a step within the prospect-to-tenant pipeline, not a separate workflow. Combining them into one entry reduces sidebar items and reflects the actual user journey: discover prospect → screen → approve → create lease.

**Sales Listings as a top-level Portfolio item:** Property sales are a core agency revenue stream alongside rentals. Giving sales its own prominent entry in Portfolio (rather than burying it under Operations) ensures agents can quickly access the sales pipeline, create listings, and manage offers.

**Documents as a dedicated group:** Agencies generate and store a high volume of documents across all modules — lease contracts, payment receipts, owner statements, tax declarations, legal notices. Rather than scattering document access across each module, a centralized Documents section provides:
- A single place to search/filter all documents by type, date, owner, or property
- Quick access to generate common documents (monthly statements, rent receipts)
- Audit trail and compliance visibility
- Each sub-item acts as a filtered view of the document repository

**Pros:**
- Owner-first hierarchy matches agency business model
- Lease Management gets proper visibility under its own group
- Sales gets prominent placement matching its business importance
- Documents group centralizes a critical cross-cutting concern
- Collapsible groups reduce visible items to 6 group headers + Dashboard
- Scales well as new features are added to existing groups

**Cons:**
- Requires an extra click to reach items within collapsed groups
- Documents group needs backend document repository (may require phased rollout)
- Users accustomed to current layout need to re-learn item locations

---

## Proposal B: Two-Tier Priority Navigation

Keep a flat sidebar but organize by **usage frequency**: primary actions always visible at the top, secondary actions collapsed under a "More" section.

```
Dashboard
Property Owners                     ← Primary client entity
Properties
Leases                              ← RESTORED - high priority
Renters
Sales Listings                      ← Prominent sales access
Maintenance
  ├── Dashboard
  └── Requests

── More ──                          (expandable divider)

Prospects & Screening
Financial Overview
Documents                           ← All generated/stored documents
Tax Center
  ├── Dashboard
  └── Tax Records
Schedules
Communication Center
Agency Operations
Configuration
```

**Pros:**
- Minimal disruption to existing layout — mostly additive
- Most-used items (Owners, Properties, Leases, Renters, Sales, Maintenance) always visible
- "More" section collapses less-used items without removing them
- Easy to implement — reorder existing items + add Leases + Sales entries

**Cons:**
- Still a long list when "More" is expanded
- No logical grouping — items are ordered by frequency, not function
- Documents are a single flat entry rather than a categorized group
- Doesn't scale well as new features are added

---

## Proposal C: Tab-Based Module Switcher

Replace the single sidebar with a **module selector** (top-level tabs or icon rail) + **contextual sidebar** that changes based on the selected module.

```
Module Rail (left icon strip):
  [Dashboard] [Portfolio] [Leasing] [Finance] [Documents] [Operations] [Settings]

When "Portfolio" selected:
  Property Owners                   ← Primary client entity
  Properties
  Sales Listings                    ← Sales pipeline, listings, offers

When "Leasing" selected:
  Leases                            ← RESTORED
  Renters
  Prospects & Screening             ← Unified pipeline

When "Finance" selected:
  Financial Overview
  Payment Center
  Tax Center
    ├── Dashboard
    ├── Tax Records
    ├── Tax Accounts
    ├── Tax Notices
    ├── Tax Payments
    └── Legal Proceedings
  Schedules

When "Documents" selected:
  Contracts & Leases                ← Signed agreements, management contracts
  Invoices & Receipts               ← Rent invoices, payment receipts
  Statements                        ← Owner/tenant statements, financial reports
  Tax Documents                     ← Declarations, notices, certificates
  Correspondence                    ← Letters, legal notices

When "Operations" selected:
  Maintenance
    ├── Dashboard
    └── Requests
  Communication Center
  Agency Operations

When "Settings" selected:
  Configuration
  Agency Profile
```

**Pros:**
- Maximum screen real estate — sidebar only shows relevant items per module
- Cleanest organization with zero clutter
- Each module's sidebar is short (3-6 items)
- Scales indefinitely — new modules or items don't affect other sections
- Professional SaaS feel (similar to HubSpot, Salesforce)
- Dedicated Documents module gives full document management visibility

**Cons:**
- Most complex to implement — requires new layout component + state management
- Cross-module navigation requires two actions (switch module + select item)
- Users lose global overview of all available features
- May confuse users who need to access items across modules quickly (e.g., jump from a lease to its property)
- Documents module adds a 7th top-level tab, increasing rail complexity

---

## Comparison Matrix

| Criteria                     | A: Functional Groups | B: Priority Flat | C: Module Switcher |
|------------------------------|:--------------------:|:----------------:|:------------------:|
| Implementation effort        | Medium               | Low              | High               |
| Lease Management visibility  | High                 | High             | High               |
| Document management          | Full (categorized)   | Basic (flat)     | Full (dedicated)   |
| Sales visibility             | High                 | High             | High               |
| Scalability                  | Good                 | Poor             | Excellent          |
| Learning curve               | Low                  | Minimal          | Medium             |
| Sidebar clutter reduction    | High                 | Medium           | Very High          |
| Cross-module navigation      | Good                 | Good             | Poor               |
| Mobile-friendliness          | Good                 | Fair             | Good               |
| Disruption to existing users | Medium               | Low              | High               |

## Recommendation

**Proposal A (Functional Grouping)** provides the best balance of usability improvement, implementation effort, and user familiarity. It solves all identified problems:
- Lease Management gets a dedicated group with proper visibility
- Owner-first hierarchy reflects the agency's primary business relationship
- Sales Listings get prominent placement in Portfolio
- Centralized Documents group covers all generated/stored documents (contracts, invoices, statements, tax docs, correspondence)
- Collapsible sections reduce visible items to 6 group headers + Dashboard
- Moderate implementation effort (reorder + add collapsible group headers)

**Note:** The Documents group may require a phased rollout — the navigation entries can be added immediately with links to existing document views within each module, while a unified document repository backend can be built incrementally.

If a more ambitious overhaul is desired later, Proposal C can be pursued as a Phase 2, with Proposal A serving as an interim improvement.

---

## Document Generation Flow (Proposal A)

### How an agency generates a receipt or statement

The Documents group in Proposal A is not just a file browser — it's the **entry point for generating and retrieving** documents. The existing backend already has a centralized `DocumentGenerationService`, owner statement service, invoice/PDF generation, and template system. The navigation ties these together.

#### Flow 1: Generate a rent receipt for a renter

```
DOCUMENTS → Invoices & Receipts → [Generate] button

Step 1: Select document type         → "Rent Receipt"
Step 2: Select renter                → Search/pick from renter list
         (auto-populates: property, unit, lease, rent amount)
Step 3: Select period                → Month/custom date range
Step 4: Review & confirm             → Preview rendered PDF
Step 5: Deliver                      → Download / Email / Both

Result: PDF stored in document repository, linked to renter + property + lease
```

#### Flow 2: Generate an owner statement

```
DOCUMENTS → Statements → [Generate] button

Step 1: Select statement type        → "Monthly Owner Statement" / "Quarterly" / "Annual"
Step 2: Select owner(s)              → Individual owner OR Owner Group (see below)
Step 3: Select period                → Month / Quarter / Year / Custom
Step 4: Review summary               → Rental income, expenses, commissions, net payout
Step 5: Approve & deliver            → Download / Email / Both

Result: One PDF per owner, stored and linked to owner + properties
```

#### Flow 3: Generate from context (shortcut)

Users can also trigger document generation **from the entity they're already viewing**:

```
PORTFOLIO → Property Owners → [Owner Detail] → Documents tab → [Generate Statement]
LEASING → Renters → [Renter Detail] → Documents tab → [Generate Receipt]
LEASING → Leases → [Lease Detail] → Documents tab → [Generate Contract Copy]
```

These contextual shortcuts pre-fill the owner/renter/lease and jump directly to step 3 (period selection). The Documents group in the sidebar serves as the **global entry point** when the user isn't already in a specific entity context.

#### Flow 4: Bulk generation via Owner Groups

```
DOCUMENTS → Statements → [Bulk Generate] button

Step 1: Select Owner Group           → "All Active Owners" / "Building A Owners" / custom group
Step 2: Select statement type        → Monthly / Quarterly / Annual
Step 3: Select period                → January 2026
Step 4: Preview batch                → 47 owners, estimated 47 PDFs
Step 5: Confirm & process            → Background job generates all statements
Step 6: Review results               → 45 succeeded, 2 failed (missing bank info)

Result: Batch stored as a job; individual PDFs linked to each owner
```

---

## Owner Groups: A Flexible Grouping Construct

### Problem

Agencies manage dozens to hundreds of owners. Common operations — generating monthly statements, processing owner payouts, sending tax summaries — need to target **subsets of owners** efficiently. Today, bulk operations either target all owners or require manual selection each time.

### Concept: Owner Group

An **Owner Group** is a named, reusable collection of owners that the agency defines and manages. It serves as the grouping construct for any bulk operation: document generation, payment batches, reporting, and communication.

```
┌─────────────────────────────────────────────────┐
│ Owner Group                                      │
│                                                   │
│  Name: "Résidences du Lac - Owners"              │
│  Type: manual | rule-based | hybrid              │
│  Members: Owner A, Owner B, Owner C              │
│  Used for: Statements, Payouts, Tax Summaries    │
│                                                   │
│  Rules (if rule-based):                          │
│    - Property located in: Geneva                 │
│    - Management agreement: Active                │
│    - Owner type: Individual                      │
│  Auto-refreshes membership on each use           │
└─────────────────────────────────────────────────┘
```

### Group Types

| Type | Description | Use Case |
|------|-------------|----------|
| **Manual** | Agency explicitly adds/removes owners | "VIP Owners", "Problem Accounts" |
| **Rule-based** | Membership auto-computed from criteria | "All owners with active agreements", "Corporate owners in Lausanne" |
| **Hybrid** | Rule-based baseline + manual overrides | "Geneva owners except Owner X" (excluded manually) |

### Available Rules (for rule-based groups)

- **Owner type**: Individual, Company, Trust, Partnership
- **Agreement status**: Active, Expired, Pending
- **Property location**: City, Canton, Postal code
- **Property count**: Owners with 1 property, 2-5, 6+
- **Revenue tier**: Monthly revenue brackets
- **Onboarding date**: Owners joined before/after a date
- **Custom tags**: Agency-defined labels on owners

### Where Owner Groups Are Used

| Operation | Without Groups | With Groups |
|-----------|---------------|-------------|
| Monthly statements | Select 47 owners manually each month | Select "All Active Owners" group → done |
| Owner payouts | Payment batch processes all; no subset control | Create batch for "Building A Owners" only |
| Tax summaries | Generate one-by-one or all at once | Generate for "Individual Owners" group (excludes companies with different tax rules) |
| Communication | Send email to all or pick individually | Send to "New Owners (< 6 months)" group |
| Reporting | Agency-wide only | Revenue report for "Geneva Portfolio" group |

### Navigation Placement

Owner Groups live under **PORTFOLIO** as a management function:

```
PORTFOLIO
  Property Owners
    └── Owner Groups                   ← Manage groups (create, edit, view members)
  Properties
  Sales Listings
```

Alternatively, groups can be accessed as a sub-tab within the Property Owners list view — a "Groups" tab alongside the owner list, keeping the sidebar clean while making groups easily discoverable.

### Domain Model (sketch)

```
OwnerGroup
  ├── id: UUID
  ├── tenant_id: UUID
  ├── name: string                     ("Geneva Individual Owners")
  ├── description: string
  ├── group_type: manual | rule_based | hybrid
  ├── rules: JSON                      (criteria for auto-membership)
  ├── manual_members: []OwnerID        (explicitly added owners)
  ├── manual_exclusions: []OwnerID     (explicitly excluded from rules)
  ├── tags: []string                   (agency-defined labels)
  ├── created_by: UserID
  ├── created_at / updated_at
  └── is_system: bool                  (for built-in groups like "All Active Owners")

Built-in system groups (auto-created per agency):
  - "All Active Owners"     → rule: agreement_status = active
  - "Individual Owners"     → rule: owner_type = individual
  - "Corporate Owners"      → rule: owner_type = company
```

### Integration with Existing Infrastructure

The codebase already has the pieces this builds on:

- **`PaymentBatchService`** already processes multiple owners — extend it to accept an `OwnerGroupID` instead of manual owner lists
- **`OwnerStatementService.GenerateBulkStatements()`** already supports bulk generation — add group resolution as an input
- **`ManagementAgreement.PropertyScope`** already has a `portfolio` enum value — Owner Groups formalize this concept
- **`BulkImportJob`** framework provides the background job pattern for batch processing with progress tracking

---

## Next Steps

1. Approve one proposal (A, B, or C)
2. Decide on Owner Groups scope: manual-only for Phase 1, or include rule-based from the start
3. Create detailed implementation plan with component changes
4. Update navigation component, routes, and i18n keys
5. Implement Owner Groups domain model and CRUD
6. Wire document generation flows into the Documents navigation group
7. Test across all agency user roles (admin, manager, agent)
8. Gather user feedback after deployment
