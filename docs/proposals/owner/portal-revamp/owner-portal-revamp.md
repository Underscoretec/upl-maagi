# Owner Portal Revamp — Proposal

**Decision**: Unified Portal Redesign (Alternative B) with SSE for real-time updates.

---

## Revision History

| Rev | Date | Author | Changes |
|-----|------|--------|---------|
| 1.0 | 2026-03-26 | Claude | Initial proposal with two alternatives (A: incremental fixes, B: unified redesign) |
| 1.1 | 2026-03-26 | Claude | Updated per owner feedback: chose Alternative B, replaced polling with SSE, removed `/my/` prefix in favour of role-aware shared paths |
| 1.2 | 2026-03-27 | Claude | Updated SSE strategy to reuse existing realtime SSE framework (`/api/v1/realtime/sse/*`), removed redundant SSE token endpoint. Added Annual Owner Account Statement report ("Relevé de Compte Annuel") as a live + exportable feature. |

---

## Problem Statement

The current owner portal has critical issues that prevent production use:

### Bugs & Crashes

| # | Issue | Root Cause | Severity |
|---|-------|-----------|----------|
| 1 | **Properties Dashboard fails** — 401 "Owner not found in context" | `GET /owners/me/properties` — the `/me` handler calls `getOwnerIDFromUserContext()` which maps `user_id → owner_id`. The test user `amadou.diop@example.com` has no matching record in `owner.owners` linked to their `user_id`, or the token doesn't carry the correct claims. | Blocker |
| 2 | **Payments view freezes browser** — `store.fetchOwnerPayments is not a function` + missing route `owner-portal-home` | `FinancialDashboardView.vue` calls `store.fetchOwnerPayments()` which doesn't exist on the Pinia store. `OwnerPaymentsView.vue` references a route name `owner-portal-home` that doesn't exist (it's `owner-overview`). Cascading errors freeze the UI. | Blocker |
| 3 | **Tax Overview not owner-scoped** — shows "all properties" with zero data | `PropertyTaxDashboardView.vue` calls `GET /api/v1/tax/dashboard` (global agency endpoint) instead of filtering by the authenticated owner's properties/engagements. Should only render if the owner has an active `tax` engagement. | Major |
| 4 | **Sidebar nav not translated (Advanced view)** — hardcoded English strings | `PropertyOwnerNavigation.vue` lines 110-196 use raw strings like `"My Overview"`, `"My Properties"` instead of `$t()` calls. The i18n keys already exist in `en/owner.json` and `fr/owner.json`. | Major |
| 5 | **Profile & Settings page not translated** | `OwnerPortalSettingsView.vue` has hardcoded English for all labels. Preference toggles (email notifications, language) are non-functional UI-only. | Major |
| 6 | **Dashboard data is mocked/empty** — shows 0 for all KPIs | `OwnerPortalHomeView.vue` calls `GET /owners/me/home` but the response returns empty/default data because the backend home endpoint aggregates from tables that aren't populated or the owner mapping fails (same root cause as #1). | Major |

### Missing Features (per spec)

| Feature | Spec Requirement | Current State |
|---------|-----------------|---------------|
| Real-time property KPIs | Occupancy rate, revenue trends, unit-level metrics | Not implemented |
| Analytics dashboard | Revenue/occupancy charts, property performance table | Exists at `/system/reports` for admins only |
| Tax center conditional visibility | Show only if owner has active `tax` engagement | Always shown with hardcoded badge "2" |
| Bi-monthly payment tracking | Payments on 11th and 20th | Not implemented |
| Maintenance oversight | Tenant-reported issues, work history, photos | Stub route, no content |
| Simple view translations | Several strings still in English | Partial |

---

## Routing Strategy: Role-Aware Shared Paths

### Problem with `/my/` prefix

The current `/my/*` prefix is redundant. The system already knows the user is an owner from their JWT token (`uiProfile: 'OWNER_PORTAL'`). The renter portal uses `/renter/*` which has the same problem. This creates awkward URLs and makes the routing feel like a separate app rather than a role-scoped view of the same system.

### Three routing approaches considered

#### Option 1: Shared paths with role-aware resolution (Recommended)

Use the same top-level paths as the agency dashboard but resolve to different views based on the user's UI profile:

```
/dashboard          → OwnerDashboard.vue        (owner sees their dashboard)
/properties         → OwnerProperties.vue       (owner sees their properties)
/properties/:id     → OwnerPropertyDetail.vue   (owner sees their property detail)
/finances           → OwnerFinances.vue          (owner sees their finances)
/documents          → OwnerDocuments.vue         (owner sees their documents)
/messages           → OwnerMessages.vue          (owner sees their messages)
/tax                → OwnerTax.vue               (conditional on engagement)
/settings           → OwnerSettings.vue          (owner sees their settings)
```

**How it works**: The router already has a `beforeEnter` guard that checks `authStore.user.uiProfile`. Extend this to resolve the same path to different components:

```typescript
{
  path: '/properties',
  name: 'properties',
  component: () => {
    const profile = useAuthStore().user?.uiProfile
    if (profile === 'OWNER_PORTAL') return import('@/features/owners/views/OwnerProperties.vue')
    return import('@/features/properties/views/PropertiesListView.vue')
  },
  beforeEnter: requireAuth,
}
```

Or more cleanly, use a wrapper component or dynamic `<component :is="...">` pattern:

```typescript
// In router — single route entry
{
  path: '/properties',
  name: 'properties',
  beforeEnter: requireAuth,
  component: () => import('@/views/RoleAwareProperties.vue'),
}

// RoleAwareProperties.vue
<script setup>
import { useAuthStore } from '@/stores/auth'
const authStore = useAuthStore()
const isOwner = computed(() => authStore.user?.uiProfile === 'OWNER_PORTAL')
</script>
<template>
  <OwnerProperties v-if="isOwner" />
  <AgencyPropertiesList v-else />
</template>
```

**Pros:**
- Clean URLs: `/properties` instead of `/my/properties`
- Consistent across all roles — same URL structure, different views
- Deep links work naturally (e.g., sharing `/properties/abc-123` shows role-appropriate view)
- No need for role-specific path prefixes

**Cons:**
- More complex router setup
- Existing bookmarks/links to `/my/*` paths break (redirect needed during transition)
- Dynamic imports are slightly harder to tree-shake

#### Option 2: Contextual prefix `/portal/`

```
/portal/dashboard
/portal/properties
/portal/finances
...
```

Shared between owners, renters, and vendors — the `/portal` prefix means "external user" and the content adapts to the role.

**Pros:** Clear distinction between agency-internal and external-user routes.
**Cons:** Still a prefix. Doesn't fully solve the redundancy.

#### Option 3: Keep `/my/` but rename to clean nouns

```
/overview
/properties
/finances
/documents
/messages
/tax
/settings
```

Same as Option 1 but without the role-aware wrapper — just register owner routes at top-level paths and rely on the auth guard to prevent agency users from hitting them.

**Pros:** Simplest implementation.
**Cons:** Route name collisions with agency routes (e.g., both agency and owner have `/properties`). Would require either namespaced route names or a complete router restructure.

### Recommended: Option 1 (Role-Aware Shared Paths)

This is the cleanest for the end user and aligns with how the backend `/owners/me/*` already works — the path doesn't encode the role, the auth context does.

**Migration**: Add redirects from `/my/*` → `/properties`, `/finances`, etc. for any saved bookmarks. These can be removed after a few months.

---

## Prerequisite Fixes (Must Ship First)

These fixes are required regardless of the redesign and should be completed before or in parallel with the new views:

### F1. Fix Owner Context Resolution

**Problem**: The `/owners/me/*` endpoints rely on `getOwnerIDFromUserContext()` which maps `user_id → owner_id`. This fails when the owner record doesn't have a `user_id` link.

**Fix**:
- Backend: Ensure `owner.owners.user_id` is populated when an owner account is created or when a user is invited as an owner. Add a migration or data fix script for existing owners.
- Frontend: Improve error handling — show a clear "Your owner profile is not linked. Contact your agency." message instead of crashing.

### F2. Fix Payments View Crash

**Fix**:
- Remove the call to `store.fetchOwnerPayments()` in `FinancialDashboardView.vue` — use the composable's `fetchPayments()` instead (which calls `/owners/me/payments`).
- Fix the dead route reference: `owner-portal-home` → `owner-dashboard` (new name).

### F3. Translate All Hardcoded Strings

**Scope**:
- `PropertyOwnerNavigation.vue` — Replace all 12+ hardcoded labels with `$t('owner.navigation.*')` keys (keys already exist).
- `OwnerPortalSettingsView.vue` — Replace all labels. Add missing keys to `en/owner.json` and `fr/owner.json`.
- `OwnerPaymentsView.vue` — Replace hardcoded table headers, filter labels, pagination text.
- `ownerPortalService.ts` — Replace `getPaymentStatusLabel()` and `getDocumentTypeLabel()` hardcoded maps with i18n lookups.
- Simple view: audit remaining untranslated strings ("Total Messages", "Unread", "Conversations", "All Messages", "Back to Dashboard").

### F4. Conditional Tax Center Visibility

**Fix**:
- On portal load, fetch `GET /api/v1/engagements?owner_id={id}&engagement_type=tax&status=active`.
- If no active tax engagement exists, hide the "Tax Center" nav item entirely.
- Store as `hasTaxEngagement` flag in the new dashboard store.
- Remove the hardcoded `taxNoticesCount = ref(2)` in `PropertyOwnerNavigation.vue`.

### F5. Wire Dashboard to Real APIs

**Fix**:
- Ensure the backend `GET /owners/me/home` aggregates real data:
  - Property count from `owner.property_owners`
  - Active leases from `rental_management.leases` joined via property
  - Monthly revenue from `rental_management.rent_payments` for current month
  - Unread messages from the messages endpoint
- If the `/me/home` endpoint cannot aggregate (owner context issue F1), compose from individual API calls.

### F6. Owner-Scoped Tax Dashboard

**Fix**:
- Modify the tax view to call `GET /api/v1/tax/accounts/owner/{owner_id}` and `GET /api/v1/tax/assessments/owner/{owner_id}` instead of the global `GET /api/v1/tax/dashboard`.
- Filter declarations and payments by the owner's properties.

---

## Implementation Plan

### Architecture Overview

```
/dashboard              → OwnerDashboard.vue        (unified dashboard + analytics + SSE)
/properties             → OwnerProperties.vue       (property list with search/filter)
/properties/:id         → OwnerPropertyDetail.vue   (tabbed: overview, leases, financials, maintenance, documents)
/finances               → OwnerFinances.vue          (tabbed: payments, statements, expenses)
/documents              → OwnerDocuments.vue         (search, filter, download)
/messages               → OwnerMessages.vue          (conversations with agency)
/tax                    → OwnerTax.vue               (conditional — only if tax engagement active)
/settings               → OwnerSettings.vue          (language, notifications, profile)
```

### 1. Unified Dashboard (`/dashboard`)

Merge `OwnerPortalHomeView` + `AnalyticsDashboard` into a single real-time view.

**Layout:**

```
┌─────────────────────────────────────────────────────────────────┐
│  KPI Cards (real-time via SSE)                                  │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────┐ │
│  │ Total    │ │ Occupancy│ │ Monthly  │ │ Net      │ │Unread│ │
│  │ Biens: 5 │ │ Rate: 87%│ │ Revenue  │ │ Income   │ │Msgs:3│ │
│  │          │ │          │ │ 1.2M CFA │ │ 980K CFA │ │      │ │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────┘ │
├─────────────────────────────┬───────────────────────────────────┤
│  Revenue Trend (6 months)   │  Occupancy Trend (6 months)      │
│  ██ ██ ██ ██ ██ ██         │  ── ── ── ── ── ──               │
│  Bar chart                  │  Line chart                       │
├─────────────────────────────┴───────────────────────────────────┤
│  Property Performance Table (unit-level KPIs)                   │
│  ┌─────────┬───────┬──────────┬──────────┬────────┬──────────┐ │
│  │ Bien    │ Unités│ Occupé   │ Loyer    │Collecté│Rendement │ │
│  ├─────────┼───────┼──────────┼──────────┼────────┼──────────┤ │
│  │ Villa A │ 3     │ 3/3 100% │ 450K     │ 450K   │ 92%      │ │
│  │ Appt B  │ 6     │ 5/6  83% │ 720K     │ 600K   │ 78%      │ │
│  └─────────┴───────┴──────────┴──────────┴────────┴──────────┘ │
├─────────────────────────────┬───────────────────────────────────┤
│  Activity Feed              │  Quick Actions                    │
│  • Payment received 450K    │  ┌─ Voir Relevés ──────────────┐ │
│  • Maintenance req #42      │  ├─ Contacter l'Agence ────────┤ │
│  • Lease renewed Appt B-3   │  ├─ Télécharger Documents ─────┤ │
│  • ...                      │  └─────────────────────────────┘ │
└─────────────────────────────┴───────────────────────────────────┘
```

**Data source**: `GET /owners/me/home` (enhanced) + `GET /owners/me/analytics` (new) + SSE stream.

### 2. Property Detail View (`/properties/:id`)

Single-property deep-dive with tabs:

| Tab | Content | Data Source |
|-----|---------|-------------|
| Apercu | Address, type, units, photos, current status | `GET /owners/me/properties/{id}/detail` |
| Baux | Active leases with privacy-compliant tenant info, payment status per tenant | Included in detail response |
| Finances | Property-level income, expenses, net yield, historical chart | Included in detail response |
| Maintenance | Open/closed requests, cost breakdown, before/after photos | Included in detail response |
| Documents | Property-specific contracts, inspection reports | Included in detail response |

### 3. Consolidated Finances (`/finances`)

Tabbed interface replacing 3 separate views:

| Tab | Content | Replaces |
|-----|---------|----------|
| Paiements | Payment history table with filters, sort, pagination | `OwnerPaymentsView.vue` |
| Relevés | Monthly statements, PDF download, send by email | `StatementsView.vue` |
| Dépenses | Expenses deducted from owner's account, grouped by property/month | **New** |

### 4. Responsive Navigation (No Simple/Advanced Toggle)

Remove the view mode preference. Single sidebar that adapts to screen size:

| Breakpoint | Behavior |
|-----------|----------|
| Desktop (>1024px) | Full sidebar with icons + labels |
| Tablet (768–1024px) | Collapsed icons only, expand on hover |
| Mobile (<768px) | Bottom tab bar: Dashboard, Biens, Finances, Messages, Plus... |

Navigation items (all translated via i18n):
```
📊 Tableau de Bord           /dashboard
🏢 Mes Biens                 /properties
💰 Finances                   /finances
📄 Documents                  /documents
💬 Messages                   /messages
🏛️ Centre Fiscal              /tax              (conditional)
⚙️ Paramètres                /settings
```

### 5. Real-Time Updates via SSE

Server-Sent Events for dashboard KPI live updates. SSE is preferred over WebSocket because:
- One-directional (server→client) — which is all we need for dashboard updates
- Works through HTTP proxies and Nginx without special configuration
- Auto-reconnects natively via the `EventSource` API
- Simpler backend implementation — a standard HTTP handler that holds the connection

#### Existing SSE Framework (reuse, don't reinvent)

MAAGI already has a production-ready SSE infrastructure:

| Layer | Component | Location |
|-------|-----------|----------|
| **Backend handler** | `SSEHandler` with 6 stream types | `internal/modules/realtime/handlers/sse_handler.go` |
| **Route group** | `/api/v1/realtime/sse/*` with auth middleware | `internal/modules/realtime/routes/realtime_routes.go` |
| **Auth** | `RequireAuthWithQueryToken()` — validates JWT from `?token=` query param | `internal/modules/auth/interfaces/http/middleware/` |
| **Event bus** | NATS JetStream `ChanSubscribe` per-user/per-tenant | Same SSE handler |
| **Frontend client** | `communicationApi.ts` with `connectToRealtime*()` methods | `src/features/renters/services/communicationApi.ts` |

**Already connected on the owner portal:**
- `OwnerMessagesView.vue` → `connectToRealtimeMessaging()` (lines 724-733)
- `OwnerAnnouncementsView.vue` → `connectToRealtimeAnnouncements()` (lines 304-309)

**Conclusion**: `GET /api/v1/owners/me/events` is **not needed** as a separate endpoint. Instead, add a new stream handler to the existing `SSEHandler` and register it under the existing SSE route group.

#### Backend: New SSE Stream for Owner Dashboard

Add `StreamOwnerDashboard` to the existing `SSEHandler` (`sse_handler.go`):

```go
// StreamOwnerDashboard streams dashboard KPI updates to property owners
func (h *SSEHandler) StreamOwnerDashboard(c *gin.Context) {
    userClaims := middleware.GetUserClaimsFromContext(c)
    if userClaims == nil {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
        return
    }

    tenantID := userClaims.TenantID
    userID := userClaims.UserID

    c.Header("Content-Type", "text/event-stream")
    c.Header("Cache-Control", "no-cache")
    c.Header("Connection", "keep-alive")
    c.Header("X-Accel-Buffering", "no")

    messageChan := make(chan *nats.Msg, 100)

    // Subscribe to owner-specific financial and property events
    subjects := []string{
        fmt.Sprintf("owner.financial.%s.%s", tenantID, userID),
        fmt.Sprintf("owner.payment.%s.%s", tenantID, userID),
        fmt.Sprintf("notification.%s.%s", tenantID, userID),
    }

    var subs []*nats.Subscription
    for _, subj := range subjects {
        sub, err := h.natsConn.ChanSubscribe(subj, messageChan)
        if err == nil {
            subs = append(subs, sub)
        }
    }
    defer func() {
        for _, sub := range subs {
            sub.Unsubscribe()
        }
    }()

    c.Stream(func(w io.Writer) bool {
        select {
        case msg := <-messageChan:
            var eventData map[string]interface{}
            if err := json.Unmarshal(msg.Data, &eventData); err == nil {
                eventType := "dashboard-update"
                if t, ok := eventData["type"].(string); ok {
                    eventType = t
                }
                responseData, _ := json.Marshal(eventData)
                c.SSEvent(eventType, string(responseData))
                return true
            }
        case <-c.Request.Context().Done():
            return false
        }
        return true
    })
}
```

Register in `realtime_routes.go` under the existing SSE group:

```go
// Inside the sse.Use(sseAuthHandler) block:
sse.GET("/owner-dashboard", r.sseHandler.StreamOwnerDashboard)
```

**Endpoint**: `GET /api/v1/realtime/sse/owner-dashboard?token=<jwt>`

**Event types:**

| Event | Payload | Trigger |
|-------|---------|---------|
| `dashboard-update` | KPI card values (properties, occupancy, revenue, income, unread) | NATS `owner.financial.*` / `owner.payment.*` |
| `payment-received` | `{property_id, amount, tenant_initial, date}` | NATS `owner.payment.*.statement_generated` |
| `maintenance-update` | `{request_id, property_id, status, summary}` | NATS `maintenance.{tenantID}.*` (filtered to owner's properties) |
| `message-received` | `{message_id, subject, sender}` | NATS `notification.{tenantID}.{userID}` |

**No separate SSE token endpoint needed** — the existing `RequireAuthWithQueryToken()` middleware already validates the main JWT from the query param. This is the same pattern used by `OwnerMessagesView.vue` and `OwnerAnnouncementsView.vue` today.

#### Frontend: SSE Client

Follow the same pattern as the existing `communicationApi.ts`:

```typescript
// composables/useOwnerDashboardSSE.ts
export function useOwnerDashboardSSE(onEvent: (event: DashboardEvent) => void) {
  const eventSource = ref<EventSource | null>(null)
  const isConnected = ref(false)

  function connect() {
    // Same auth pattern as OwnerMessagesView.vue and communicationApi.ts
    const token = localStorage.getItem('token') || sessionStorage.getItem('token')
    if (!token) return

    const url = `/api/v1/realtime/sse/owner-dashboard?token=${encodeURIComponent(token)}`
    eventSource.value = new EventSource(url)

    eventSource.value.addEventListener('dashboard-update', (e) => {
      onEvent({ type: 'dashboard-update', data: JSON.parse((e as MessageEvent).data) })
    })

    eventSource.value.addEventListener('payment-received', (e) => {
      onEvent({ type: 'payment-received', data: JSON.parse((e as MessageEvent).data) })
    })

    eventSource.value.addEventListener('maintenance-update', (e) => {
      onEvent({ type: 'maintenance-update', data: JSON.parse((e as MessageEvent).data) })
    })

    eventSource.value.addEventListener('message-received', (e) => {
      onEvent({ type: 'message-received', data: JSON.parse((e as MessageEvent).data) })
    })

    eventSource.value.onopen = () => { isConnected.value = true }
    eventSource.value.onerror = () => { isConnected.value = false }
    // EventSource auto-reconnects on error — no manual retry needed
  }

  function disconnect() {
    eventSource.value?.close()
    eventSource.value = null
    isConnected.value = false
  }

  onMounted(connect)
  onUnmounted(disconnect)

  return { isConnected, disconnect }
}
```

**Nginx config** — already partially configured for existing SSE streams. Ensure the `/api/` location block includes:

```nginx
# SSE support — disable buffering for event streams
proxy_buffering off;
proxy_cache off;
proxy_read_timeout 3600;  # Keep SSE connections alive for up to 1 hour
```

The `X-Accel-Buffering: no` header from the backend also disables Nginx buffering per-response.

### 6. Pinia Store Architecture

Replace the 600-line `useOwnerPortal` composable with focused Pinia stores:

```typescript
// stores/ownerDashboard.ts — Dashboard + analytics + SSE
const useOwnerDashboardStore = defineStore('ownerDashboard', () => {
  // KPIs (updated by SSE)
  const totalProperties = ref(0)
  const occupancyRate = ref(0)
  const monthlyRevenue = ref(0)
  const netIncome = ref(0)
  const unreadMessages = ref(0)
  const hasTaxEngagement = ref(false)

  // Analytics
  const revenueTrend = ref<MonthlyDataPoint[]>([])
  const occupancyTrend = ref<MonthlyDataPoint[]>([])
  const propertyPerformance = ref<PropertyPerformanceRow[]>([])

  // Activity feed
  const recentActivities = ref<OwnerActivity[]>([])

  // Loading
  const isInitialized = ref(false)

  async function initialize() {
    const [home, analytics, engagements] = await Promise.all([
      ownerPortalService.getMyHome(),
      ownerPortalService.getMyAnalytics(),
      ownerPortalService.getMyEngagements(),
    ])
    // ... populate refs
    hasTaxEngagement.value = engagements.some(
      e => e.type === 'tax' && e.status === 'active'
    )
    isInitialized.value = true
  }

  // Called by SSE handler
  function applyDashboardUpdate(data: DashboardKPIs) {
    totalProperties.value = data.totalProperties
    occupancyRate.value = data.occupancyRate
    monthlyRevenue.value = data.monthlyRevenue
    netIncome.value = data.netIncome
    unreadMessages.value = data.unreadMessages
  }

  return { ... }
})
```

Additional focused stores as needed:
- `useOwnerPropertiesStore` — Property list + detail caching
- `useOwnerFinancesStore` — Payments, statements, expenses

### 7. New Backend Endpoints

| Endpoint | Purpose | Status |
|----------|---------|--------|
| `GET /owners/me/analytics` | Revenue/occupancy trends (6 months), property performance table | New |
| `GET /owners/me/properties/{id}/detail` | Deep property view: leases, maintenance, documents, financials | New |
| `GET /owners/me/maintenance` | All maintenance requests across owner's properties | New |
| `GET /owners/me/engagements` | Owner's active engagements (for tax visibility check) | New |
| `GET /realtime/sse/owner-dashboard` | SSE stream for real-time dashboard updates | New (extends existing SSE handler) |
| `GET /owners/me/reports/annual-statement` | Annual account statement data (Relevé de Compte Annuel) | New |
| `GET /owners/me/reports/annual-statement/export` | Export annual statement as PDF | New |

### 8. Functional Settings (`/settings`)

| Setting | Implementation |
|---------|---------------|
| Language | Write to `PUT /api/v1/users/me/preferences` with `preferred_language`. Call `useI18n().locale.value = lang` immediately. |
| Email notifications | Write to user preferences endpoint. |
| Profile info | Read-only display of owner name, email, phone. Edit via "Contact Agency" for now. |

Remove the Simple/Advanced view toggle.

### 9. Annual Owner Account Statement ("Relevé de Compte Annuel")

A powerful live report that gives owners a complete yearly view of all their properties, tenants, rent collections, and deductions — month by month. Inspired by the traditional agency "Relevé de Compte" spreadsheet but redesigned for clarity and interactivity.

#### Reference: Traditional Format

The traditional statement (see `Mme_Kouassi_Marie_Chantale.xlsx-Janvier_2013.pdf`) is an Excel-to-PDF export with:
- Header block: year, city, commune, quarter, owner code, property type, number of rentals
- **Collections grid**: one row per tenant × 12 monthly columns, showing rent collected per month + arrears + deposits
- Special rows for arrears recovered from prior periods
- **Expenses grid**: commission, works (travaux), taxes (impôts), other, special commission on arrears
- **Bottom line**: monthly "Solde à reverser" (balance to remit) and yearly total

**Limitations of the original**: flat layout, no property grouping, no visual cues for late payments, no drill-down, no live data.

#### Improved Design: Live Interactive Report

**Route**: `/finances/annual-statement` (tab within the consolidated Finances view, or accessible from dashboard quick actions)

**Layout** — card-based with collapsible property sections:

```
┌─────────────────────────────────────────────────────────────────────────────┐
│  RELEVÉ DE COMPTE ANNUEL                          [2025 ▾]  [Exporter PDF] │
│  Mandant: KM — 0101 · Abidjan · Cocody / Yopougon                         │
│  Biens: 4 · Unités louées: 9 · Taux d'occupation: 78%                     │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─ ENCAISSEMENTS ─────────────────────────────────────────────────────┐   │
│  │                                                                     │   │
│  │  ▼ Résidence Les Palmiers — Riviera Palmeraie (5 locataires)       │   │
│  │  ┌──────────────────┬────────┬────────┬────────┬───┬───┬─────────┐ │   │
│  │  │ Locataire        │ Loyer  │Caution │Arriérés│Jan│Fév│...│Total│ │   │
│  │  ├──────────────────┼────────┼────────┼────────┼───┼───┼───┼─────┤ │   │
│  │  │ COULIBALY Baba   │300 000 │500 000 │      0 │300│   │   │ 300 │ │   │
│  │  │ KONATE Djibril   │200 000 │400 000 │200 000 │   │200│   │ 200 │ │   │
│  │  │ SARAKA Amani     │ 60 000 │      — │      0 │   │   │   │   0 │ │   │
│  │  │ ░░ (vacant)      │  —     │  —     │  —     │ — │ — │   │   — │ │   │
│  │  ├──────────────────┼────────┼────────┼────────┼───┼───┼───┼─────┤ │   │
│  │  │ Sous-total       │825 000 │        │200 000 │300│200│   │ 500 │ │   │
│  │  └──────────────────┴────────┴────────┴────────┴───┴───┴───┴─────┘ │   │
│  │                                                                     │   │
│  │  ▶ Villa Cocody — Angré 8e Tranche (2 locataires)    [collapsed]   │   │
│  │  ▶ Immeuble Yopougon — Feh Kessé (2 locataires)     [collapsed]   │   │
│  │                                                                     │   │
│  │  ┌ Arriérés récupérés ─────────────────────────────────────────┐   │   │
│  │  │ Konaté Djibril (arriérés 2024)              600 000  │ Jan │   │   │
│  │  └─────────────────────────────────────────────────────────────┘   │   │
│  │                                                                     │   │
│  │  TOTAL ENCAISSEMENTS                                               │   │
│  │  ┌──────┬──────┬──────┬──────┬──────┬──────┬───┬──────┬─────────┐ │   │
│  │  │  Jan │  Fév │  Mar │  Avr │  Mai │ Juin │...│  Déc │  TOTAL  │ │   │
│  │  │1 020 │    0 │    0 │    0 │    0 │    0 │   │    0 │1 020 000│ │   │
│  │  └──────┴──────┴──────┴──────┴──────┴──────┴───┴──────┴─────────┘ │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─ DÉPENSES & DÉDUCTIONS ─────────────────────────────────────────────┐   │
│  │  ┌────────────────────────┬──────┬──────┬──────┬───┬──────┬───────┐ │   │
│  │  │ Catégorie              │  Jan │  Fév │  Mar │...│  Déc │ TOTAL │ │   │
│  │  ├────────────────────────┼──────┼──────┼──────┼───┼──────┼───────┤ │   │
│  │  │ Commission agence (10%)│36 000│    0 │    0 │   │    0 │36 000 │ │   │
│  │  │ Travaux & réparations  │    0 │    0 │    0 │   │    0 │     0 │ │   │
│  │  │ Impôts fonciers        │50 000│    0 │    0 │   │    0 │50 000 │ │   │
│  │  │ Comm. arriérés Konaté  │60 000│    0 │    0 │   │    0 │60 000 │ │   │
│  │  │ Autres frais           │    0 │    0 │    0 │   │    0 │     0 │ │   │
│  │  ├────────────────────────┼──────┼──────┼──────┼───┼──────┼───────┤ │   │
│  │  │ TOTAL DÉPENSES         │146 K │    0 │    0 │   │    0 │146 000│ │   │
│  │  └────────────────────────┴──────┴──────┴──────┴───┴──────┴───────┘ │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─ SOLDE À REVERSER ──────────────────────────────────────────────────┐   │
│  │  ┌──────┬──────┬──────┬──────┬──────┬──────┬───┬──────┬─────────┐  │   │
│  │  │  Jan │  Fév │  Mar │  Avr │  Mai │ Juin │...│  Déc │  TOTAL  │  │   │
│  │  │874 K │    0 │    0 │    0 │    0 │    0 │   │    0 │ 874 000 │  │   │
│  │  └──────┴──────┴──────┴──────┴──────┴──────┴───┴──────┴─────────┘  │   │
│  │                                                                      │   │
│  │  Cumul reversé à ce jour: 874 000 XOF                               │   │
│  │  Solde restant: 0 XOF                                               │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─ INDICATEURS ───────────────────────────────────────────────────────┐   │
│  │  Taux de recouvrement: 83%   Rendement net: 72%                     │   │
│  │  ████████████░░░░             ███████████░░░░░                      │   │
│  │  Mois le plus performant: Janvier (1 020 000)                       │   │
│  │  Locataires en retard: 2/9                                          │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
```

#### Improvements Over the Traditional Format

| Aspect | Traditional (Excel/PDF) | New (Live Interactive) |
|--------|------------------------|----------------------|
| **Grouping** | Flat list, all tenants mixed | Grouped by property with collapsible sections |
| **Vacant units** | Omitted entirely | Shown as greyed-out rows — owner sees vacancy at a glance |
| **Late payments** | No visual indicator | Cell highlighted in amber/red for months where rent was due but not collected |
| **Arrears recovered** | Mixed into the main grid | Separate callout section with origin period and recovery date |
| **Expenses** | Single-line categories | Expandable: click "Travaux" to see individual work orders |
| **KPIs** | None | Recovery rate, net yield, best month, delinquent tenants |
| **Currency** | Euro symbols in CFA context | Proper XOF/CFA formatting via i18n number formatter |
| **Year selection** | One PDF per year | Dropdown to switch years instantly, data loads live |
| **Export** | N/A (already a PDF) | "Exporter PDF" button generates a clean print-ready PDF via backend |
| **Privacy** | Full tenant names | Configurable: full name or initials only (owner preference) |

#### Data Model

```typescript
interface AnnualOwnerStatement {
  year: number
  generatedAt: string
  currency: string

  owner: {
    code: string
    name: string
    city: string
    commune: string
    quarter: string
  }

  properties: PropertyStatement[]

  arrearsRecovered: {
    tenantName: string
    originPeriod: string       // e.g., "2024"
    recoveredMonth: number     // 1-12
    amount: number
  }[]

  collections: MonthlyTotals   // sum of all property collections
  expenses: ExpenseCategory[]
  expenseTotals: MonthlyTotals

  balanceToRemit: MonthlyTotals
  cumulativeRemitted: number
  outstandingBalance: number

  kpis: {
    recoveryRate: number       // % of expected rent actually collected
    netYield: number           // (collections - expenses) / expected rent
    bestMonth: number          // month index with highest collection
    delinquentTenants: number  // tenants with > 1 month arrears
    totalTenants: number
    occupancyRate: number      // occupied units / total units
  }
}

interface PropertyStatement {
  propertyId: string
  propertyName: string         // e.g., "Résidence Les Palmiers — Riviera Palmeraie"
  tenants: TenantRow[]
  subtotal: MonthlyTotals
}

interface TenantRow {
  tenantName: string
  monthlyRent: number
  deposit: number
  arrears: number              // carried from previous year
  months: (number | null)[]    // 12 entries: amount collected or null if no payment due
  total: number
  isVacant: boolean            // greyed-out display
}

interface MonthlyTotals {
  months: number[]             // 12 entries
  total: number
}

interface ExpenseCategory {
  label: string                // "Commission agence", "Travaux", "Impôts", etc.
  months: number[]             // 12 entries
  total: number
  details?: ExpenseDetail[]    // expandable sub-items (e.g., individual work orders)
}

interface ExpenseDetail {
  date: string
  description: string
  amount: number
}
```

#### Backend Endpoint

```
GET /api/v1/owners/me/reports/annual-statement?year=2025
```

Response: `AnnualOwnerStatement` JSON.

**Data aggregation**:
- Tenants and monthly collections from `rental_management.rent_payments` joined via `leases` → `properties` → `owner.property_owners`
- Deposits from `rental_management.leases.deposit_amount`
- Arrears from `financial_management.owner_statements` or computed from expected vs. actual payments
- Expenses from `financial_management.owner_expenses` (commission, works, taxes, other)
- Arrears recovered: payments flagged as `payment_type = 'arrears_recovery'` in `rent_payments`

```
GET /api/v1/owners/me/reports/annual-statement/export?year=2025&format=pdf
```

Returns a generated PDF using the same data, rendered via an HBS template (same template engine as invoices/receipts). The PDF layout preserves the traditional tabular format for printing and archival.

#### Frontend Component

```
src/features/owners/components/reports/AnnualStatement.vue
src/features/owners/components/reports/AnnualStatementPropertySection.vue
src/features/owners/components/reports/AnnualStatementExpenses.vue
src/features/owners/components/reports/AnnualStatementKPIs.vue
```

- Year selector triggers a refetch via `GET /owners/me/reports/annual-statement?year=YYYY`
- Property sections are collapsible (`<Disclosure>` or `<details>`)
- Expense rows are expandable to show detail sub-items
- Late payment cells use conditional styling: `bg-amber-50` for 1 month late, `bg-red-50` for 2+ months
- Vacant rows use `opacity-50` and dashed border
- Export button calls the `/export` endpoint and triggers a browser download
- Fully translated (FR/EN) — column headers, category labels, KPI descriptions
- Responsive: on mobile, the 12-month grid switches to a scrollable horizontal table with sticky first column

#### i18n Keys (added to `en/owner.json` and `fr/owner.json`)

```json
{
  "owner.reports.annualStatement.title": "Annual Account Statement / Relevé de Compte Annuel",
  "owner.reports.annualStatement.export": "Export PDF / Exporter PDF",
  "owner.reports.annualStatement.collections": "Collections / Encaissements",
  "owner.reports.annualStatement.expenses": "Expenses & Deductions / Dépenses & Déductions",
  "owner.reports.annualStatement.balanceToRemit": "Balance to Remit / Solde à Reverser",
  "owner.reports.annualStatement.cumulativeRemitted": "Cumulative Remitted / Cumul Reversé",
  "owner.reports.annualStatement.outstandingBalance": "Outstanding Balance / Solde Restant",
  "owner.reports.annualStatement.arrearsRecovered": "Arrears Recovered / Arriérés Récupérés",
  "owner.reports.annualStatement.vacant": "Vacant / Vacant",
  "owner.reports.annualStatement.subtotal": "Subtotal / Sous-total",
  "owner.reports.annualStatement.kpis.recoveryRate": "Recovery Rate / Taux de Recouvrement",
  "owner.reports.annualStatement.kpis.netYield": "Net Yield / Rendement Net",
  "owner.reports.annualStatement.kpis.bestMonth": "Best Month / Meilleur Mois",
  "owner.reports.annualStatement.kpis.delinquentTenants": "Late Tenants / Locataires en Retard",
  "owner.reports.annualStatement.expenseCategories.commission": "Agency Commission / Commission Agence",
  "owner.reports.annualStatement.expenseCategories.works": "Works & Repairs / Travaux & Réparations",
  "owner.reports.annualStatement.expenseCategories.taxes": "Property Taxes / Impôts Fonciers",
  "owner.reports.annualStatement.expenseCategories.arrearsCommission": "Arrears Commission / Comm. Arriérés",
  "owner.reports.annualStatement.expenseCategories.other": "Other Fees / Autres Frais"
}
```

#### Effort Estimate

| Task | Effort |
|------|--------|
| Backend aggregation endpoint + tests | 3–4 days |
| PDF export (HBS template + generation) | 1–2 days |
| Frontend components (table, expandable sections, KPIs) | 3–4 days |
| Responsive horizontal scroll + mobile adaptation | 1 day |
| i18n (FR/EN) | 0.5 days |
| **Subtotal** | **~8–11 days** |

---

## i18n Coverage

### New keys needed (both `en/owner.json` and `fr/owner.json`)

```json
{
  "owner.dashboard.title": "Dashboard / Tableau de Bord",
  "owner.dashboard.kpi.totalProperties": "Total Properties / Total Biens",
  "owner.dashboard.kpi.occupancyRate": "Occupancy Rate / Taux d'Occupation",
  "owner.dashboard.kpi.monthlyRevenue": "Monthly Revenue / Revenu Mensuel",
  "owner.dashboard.kpi.netIncome": "Net Income / Revenu Net",
  "owner.dashboard.kpi.unreadMessages": "Unread Messages / Messages Non Lus",
  "owner.dashboard.charts.revenueTrend": "Revenue Trend / Tendance des Revenus",
  "owner.dashboard.charts.occupancyTrend": "Occupancy Trend / Tendance d'Occupation",
  "owner.dashboard.propertyPerformance": "Property Performance / Performance des Biens",
  "owner.dashboard.activityFeed": "Recent Activity / Activité Récente",
  "owner.dashboard.quickActions": "Quick Actions / Actions Rapides",
  "owner.propertyDetail.tabs.overview": "Overview / Aperçu",
  "owner.propertyDetail.tabs.leases": "Leases / Baux",
  "owner.propertyDetail.tabs.financials": "Financials / Finances",
  "owner.propertyDetail.tabs.maintenance": "Maintenance / Maintenance",
  "owner.propertyDetail.tabs.documents": "Documents / Documents",
  "owner.finances.tabs.payments": "Payments / Paiements",
  "owner.finances.tabs.statements": "Statements / Relevés",
  "owner.finances.tabs.expenses": "Expenses / Dépenses",
  "owner.settings.title": "Settings / Paramètres",
  "owner.settings.language": "Language / Langue",
  "owner.settings.notifications": "Email Notifications / Notifications par Email",
  "owner.settings.profile": "Profile / Profil"
}
```

Plus: audit and fix all existing hardcoded strings identified in the problem statement.

---

## Estimated Effort

| Task | Effort |
|------|--------|
| F1-F6: Prerequisite fixes (owner context, payments crash, i18n, tax scoping) | 3–4 days |
| Role-aware router setup + `/my/*` redirects | 1–2 days |
| Unified dashboard + Pinia store | 4–5 days |
| SSE owner-dashboard stream (extend existing handler + frontend composable) | 1–2 days |
| Property detail view (tabbed) | 3–4 days |
| Consolidated finances view (tabbed) | 2 days |
| Responsive navigation (replace Simple/Advanced) | 2 days |
| Maintenance view content | 2 days |
| New backend endpoints (analytics, detail, maintenance, engagements) | 3–4 days |
| Annual Account Statement — backend aggregation + PDF export | 4–6 days |
| Annual Account Statement — frontend components (table, KPIs, responsive) | 3–4 days |
| i18n complete coverage (audit + new keys) | 1–2 days |
| Functional settings | 1 day |
| Remove old views + cleanup dead code | 1 day |
| Testing & polish | 3 days |
| **Total** | **~34–42 days** |

---

## Implementation Phases

### Phase 1: Unblock (Days 1–4)

Fix the blockers so the portal is at least usable while the redesign progresses:
- F1: Fix owner context resolution (backend data fix + error handling)
- F2: Fix payments crash
- F3: Translate hardcoded strings (quick wins — nav, settings, payments)
- F4: Conditional tax visibility

### Phase 2: Core Redesign (Days 5–18)

Build the new views and data layer:
- Role-aware router with redirects
- `useOwnerDashboardStore` + unified dashboard view
- Extend `SSEHandler` with `StreamOwnerDashboard` + frontend composable
- Property detail view with tabs
- Consolidated finances view
- Responsive navigation
- Maintenance view

### Phase 3: Backend Enhancements (Days 12–22, overlapping with Phase 2)

- `GET /owners/me/analytics` endpoint
- `GET /owners/me/properties/{id}/detail` endpoint
- `GET /owners/me/maintenance` endpoint
- `GET /owners/me/engagements` endpoint
- `GET /realtime/sse/owner-dashboard` stream (extend existing `SSEHandler`)
- Wire `/owners/me/home` to real aggregated data

### Phase 4: Annual Account Statement (Days 18–28, overlapping with Phase 3)

- Backend: `GET /owners/me/reports/annual-statement` aggregation endpoint
- Backend: `GET /owners/me/reports/annual-statement/export` PDF generation
- Frontend: `AnnualStatement.vue` + sub-components (property sections, expenses, KPIs)
- HBS template for PDF export
- Integration with Finances view as a tab or quick-action link

### Phase 5: Polish (Days 28–34+)

- Complete i18n audit
- Functional settings
- Remove old views and dead code
- E2E tests for owner portal flows
- Performance testing (SSE connection handling, reconnection)

---

## Files to Create

| File | Purpose |
|------|---------|
| `src/features/owners/views/OwnerDashboard.vue` | Unified dashboard |
| `src/features/owners/views/OwnerProperties.vue` | Property list |
| `src/features/owners/views/OwnerPropertyDetail.vue` | Property detail (tabbed) |
| `src/features/owners/views/OwnerFinances.vue` | Finances (tabbed) |
| `src/features/owners/views/OwnerTax.vue` | Tax center (owner-scoped) |
| `src/features/owners/views/OwnerSettings.vue` | Settings (functional) |
| `src/features/owners/views/OwnerMaintenance.vue` | Maintenance requests |
| `src/features/owners/components/reports/AnnualStatement.vue` | Annual statement main component |
| `src/features/owners/components/reports/AnnualStatementPropertySection.vue` | Collapsible property section |
| `src/features/owners/components/reports/AnnualStatementExpenses.vue` | Expandable expenses grid |
| `src/features/owners/components/reports/AnnualStatementKPIs.vue` | KPI indicators section |
| `src/stores/ownerDashboard.ts` | Dashboard Pinia store |
| `src/composables/useOwnerDashboardSSE.ts` | SSE client composable (follows `communicationApi.ts` pattern) |
| `src/shared/components/navigation/OwnerNavigation.vue` | New responsive nav |

## Files to Remove (after migration)

| File | Replaced By |
|------|-------------|
| `src/features/owners/views/OwnerPortalHomeView.vue` | `OwnerDashboard.vue` |
| `src/features/owners/views/OwnerPaymentsView.vue` | `OwnerFinances.vue` (payments tab) |
| `src/features/owners/views/OwnerPortalSettingsView.vue` | `OwnerSettings.vue` |
| `src/features/financial/views/FinancialDashboardView.vue` (owner usage) | `OwnerFinances.vue` |
| `src/features/financial/views/StatementsView.vue` (owner usage) | `OwnerFinances.vue` (statements tab) |
| `src/composables/useOwnerPortal.ts` | `stores/ownerDashboard.ts` + focused stores |
| `src/composables/useOwnerViewPreference.ts` | Removed (no more Simple/Advanced) |
| `src/shared/components/navigation/PropertyOwnerNavigation.vue` | `OwnerNavigation.vue` |

## Backend Files to Create/Modify

| File | Purpose |
|------|---------|
| `internal/modules/realtime/handlers/sse_handler.go` | **Modify** — add `StreamOwnerDashboard` method |
| `internal/modules/realtime/routes/realtime_routes.go` | **Modify** — register `/sse/owner-dashboard` route |
| `internal/modules/owner/interfaces/http/handlers/owner_analytics_handler.go` | Analytics aggregation |
| `internal/modules/owner/interfaces/http/handlers/owner_report_handler.go` | Annual statement aggregation + PDF export |
| `internal/modules/owner/application/services/annual_statement_service.go` | Statement data aggregation logic |
| `docs/proposals/agency/templates/releve_compte_annuel.hbs` | HBS template for PDF export |
| Route registration in `owner_portal_routes.go` | New endpoints |

---

## Appendix: Backend API Availability

| Frontend Need | Backend Endpoint | Status |
|---------------|-----------------|--------|
| Dashboard KPIs | `GET /owners/me/home` | Exists, needs real data |
| Properties list | `GET /owners/me/properties` | Exists |
| Payments | `GET /owners/me/payments` | Exists |
| Overdue payments | `GET /owners/me/payments/overdue` | Exists |
| Documents | `GET /owners/me/documents` | Exists |
| Messages | `GET /owners/me/messages` | Exists |
| Activities | `GET /owners/me/activities` | Exists |
| Agreements | `GET /owners/me/agreements` | Exists |
| Financial balance | `GET /owners/me/financial/balance` | Exists |
| Financial summary | `GET /owners/me/financial/summary` | Exists |
| Statements | `GET /owners/me/financial/statements` | Exists |
| Tax accounts by owner | `GET /tax/accounts/owner/{id}` | Exists |
| Tax assessments by owner | `GET /tax/assessments/owner/{id}` | Exists |
| Engagements by owner | `GET /engagements?owner_id={id}` | Exists (filter param) |
| Owner analytics | `GET /analytics/*?owner_id={id}` | Exists (needs owner filter) |
| Maintenance by property | `GET /maintenance/requests?property_id={id}` | Exists |
| Owner analytics (aggregated) | `GET /owners/me/analytics` | **Needs creation** |
| Property detail (deep) | `GET /owners/me/properties/{id}/detail` | **Needs creation** |
| Owner maintenance (all) | `GET /owners/me/maintenance` | **Needs creation** |
| Owner engagements | `GET /owners/me/engagements` | **Needs creation** |
| SSE owner dashboard stream | `GET /realtime/sse/owner-dashboard` | **Needs creation** (extends existing `SSEHandler`) |
| Annual account statement | `GET /owners/me/reports/annual-statement` | **Needs creation** |
| Annual statement PDF export | `GET /owners/me/reports/annual-statement/export` | **Needs creation** |
