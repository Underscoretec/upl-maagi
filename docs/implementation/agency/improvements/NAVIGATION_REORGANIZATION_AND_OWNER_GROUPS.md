# Implementation Plan: Navigation Reorganization (Proposal A) + Owner Groups

## Status: DONE

## Progress Report

| Step | Description | Status | Notes |
|------|-------------|--------|-------|
| 1 | Implementation plan | DONE | This document |
| 2 | Sidebar navigation reorganization | DONE | Proposal A: 7 groups (Portfolio, Leasing, Finance, Documents, Operations, Settings) in `maagi-ui` |
| 3 | Owner Group domain entity + migration | DONE | `owner_group.go`, tables in `owner` schema |
| 4 | Owner Group repository (GORM) | DONE | Full CRUD with pagination, member enrichment, optimistic locking |
| 5 | Owner Group application service | DONE | Create, update, archive, add/remove members |
| 6 | Owner Group HTTP handler + routes | DONE | 7 endpoints under `/api/v1/owners/groups`, follows API guidelines |
| 7 | Owner Group domain events | DONE | `owner_group.created`, `member_added`, `member_removed` via outbox |
| 8 | Frontend: Owner Groups tab | DONE | Tab in OwnerListView with list, create/edit modal, stats cards |
| 9 | i18n translations (EN + FR) | DONE | Navigation groups + 20+ owner group keys in both languages |
| 10 | Backend tests | DONE | 8 domain tests (all passing) |
| 11 | Backend wiring (bootstrap) | DONE | OwnerGroupRepo, Service, Handler wired in `cmd/api/bootstrap/modules/owner.go` |
| 12 | Routes registered in presentation layer | DONE | Group routes added to `presentation/routes/owner_routes.go` |
| 13 | All tests passing | DONE | Go build clean, domain tests pass |
| 14 | Sidebar restructured in correct component | DONE | `StableEnhancedNavigation.vue` reorganized into collapsible groups (Portfolio, Leasing, Finance, Operations, Settings) |
| 15 | CollapsibleSection enhanced | DONE | Added self-managed mode (`defaultOpen`, `icon` props) with backward-compatible controlled mode |
| 16 | E2E sidebar test | DONE | `tests/e2e/adaptive/sidebar-navigation.spec.ts` — validates all roles' sidebar items and group expand/collapse |

---

## 1. Sidebar Navigation Reorganization

### What changes

Restructure `StableEnhancedNavigation.vue` (the actual sidebar for agency admin and property manager roles) from the flat item list to Proposal A's grouped structure using `CollapsibleSection`:

```
Dashboard
PORTFOLIO: Property Owners, Properties, Sales Listings
LEASING: Leases (RESTORED), Renters, Prospects & Screening
FINANCE: Financial Overview, Payment Center, Tax Center, Schedules
DOCUMENTS: Contracts & Leases, Invoices & Receipts, Statements, Tax Documents, Correspondence
OPERATIONS: Maintenance, Communication Center, Agency Operations
SETTINGS: Configuration
```

### Files changed

- `frontend/maagi-ui/src/components/navigation/StableEnhancedNavigation.vue` — restructured into collapsible groups
- `frontend/maagi-ui/src/shared/components/CollapsibleSection.vue` — enhanced with self-managed mode
- `frontend/maagi-ui/src/locales/enhanced/en/navigation.json` — new group/item keys
- `frontend/maagi-ui/src/locales/enhanced/fr/navigation.json` — French translations
- `frontend/maagi-ui/tests/e2e/adaptive/sidebar-navigation.spec.ts` — E2E tests for sidebar

### Design decisions

- Group headers are collapsible sections (not separate routes)
- Leases route already exists (`/leases`) — just adding sidebar entry
- Documents sub-items link to existing module views initially (no new backend)
- Owner Groups placed as a tab within the owners list, not a sidebar entry

---

## 2. Owner Groups

### Domain Model

File: `internal/modules/owner/domain/owner_group.go`

```go
OwnerGroup {
    ID, TenantID, Name, Description string
    GroupType: "manual" | "rule_based" | "hybrid"
    Rules: JSONB (criteria for auto-membership)
    IsSystem: bool (built-in groups like "All Active Owners")
    Status: "active" | "archived"
    CreatedBy, UpdatedBy: UserID
    Version: int (optimistic locking)
    events: []DomainEvent
}

OwnerGroupMember {
    ID, GroupID, OwnerID, TenantID
    MembershipType: "auto" | "manual" | "excluded"
    AddedBy: UserID
    AddedAt: time.Time
}
```

### Database Migration

File: `internal/infrastructure/database/migrations/20260131100001_create_owner_groups.sql`

Tables in `owner` schema:
- `owner_groups` — group definition
- `owner_group_members` — junction table with membership type

### API Endpoints (minimal set)

Following CLAUDE-API-GUIDELINES.md patterns. All under `/api/v1/owners/groups`:

| Method | Path | Description |
|--------|------|-------------|
| POST | `/owners/groups` | Create group |
| GET | `/owners/groups` | List groups (with pagination) |
| GET | `/owners/groups/:group_id` | Get group with members |
| PUT | `/owners/groups/:group_id` | Update group |
| DELETE | `/owners/groups/:group_id` | Archive group |
| POST | `/owners/groups/:group_id/members` | Add member(s) |
| DELETE | `/owners/groups/:group_id/members/:owner_id` | Remove member |

### Domain Events (outbox pattern)

- `owner_group.created` — when a new group is created
- `owner_group.member_added` — when an owner is added to a group
- `owner_group.member_removed` — when an owner is removed

Events published via existing `OutboxPublisher` infrastructure.

### Frontend

Added a "Groups" tab to `OwnerListView.vue`:
- Tab 1: "Owners" (current list — default)
- Tab 2: "Groups" (new `OwnerGroupsTab.vue` component)

`OwnerGroupsTab.vue` features:
- List of groups with member count
- Create/edit group modal
- Click group to see members
- Add/remove members from group

### Backend Wiring

- `cmd/api/bootstrap/modules/owner.go` — OwnerGroupRepository, OwnerGroupService, and OwnerGroupHandler instantiated and wired
- `internal/modules/owner/presentation/routes/owner_routes.go` — 7 group routes registered under `/api/v1/owners/groups`

### Tests

- `internal/modules/owner/domain/owner_group_test.go` — 8 domain tests (all passing)
