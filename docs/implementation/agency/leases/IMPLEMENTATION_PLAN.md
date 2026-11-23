# Lease UI Implementation Plan - Hybrid Dashboard Widgets (Approach 3)

**Date**: January 13, 2026
**Status**: Planning
**Approach**: Hybrid Dashboard Widgets with Full Entity Navigation
**Estimated Duration**: 10 days

---

## Table of Contents

1. [Overview](#overview)
2. [Architecture Summary](#architecture-summary)
3. [Phase 1: Foundation](#phase-1-foundation)
4. [Phase 2: Dashboard Widgets](#phase-2-dashboard-widgets)
5. [Phase 3: Dedicated Lease Pages](#phase-3-dedicated-lease-pages)
6. [Phase 4: Contextual Integration](#phase-4-contextual-integration)
7. [Phase 5: Navigation & Polish](#phase-5-navigation--polish)
8. [Testing Strategy](#testing-strategy)
9. [Rollout Plan](#rollout-plan)

---

## Overview

This implementation plan details the development of a comprehensive lease management UI using the **Hybrid Dashboard Widgets approach** (Approach 3 from the proposal). This approach combines:

- **Dashboard widgets** for at-a-glance monitoring and proactive alerts
- **Dedicated lease management pages** for comprehensive filtering and operations
- **Contextual integrations** in property and renter views for seamless navigation
- **Full bidirectional navigation** between Renters ↔ Leases ↔ Units ↔ Properties

### Key Objectives

1. Surface lease information prominently in agency dashboard
2. Enable efficient lease management with filtering and bulk operations
3. Provide seamless navigation between all related entities
4. Support 83+ existing leases with scalability for growth
5. Maintain accessibility (WCAG 2.1 AA) and responsive design
6. Ensure i18n support (English and French)

---

## Architecture Summary

### Technology Stack

- **Framework**: Vue 3 with Composition API and TypeScript
- **State Management**: Pinia stores
- **Routing**: Vue Router with named routes
- **Styling**: Tailwind CSS with role-aware adaptive components
- **i18n**: Vue-i18n with role-based translations
- **Testing**: Vitest (unit) + Playwright (E2E)

### Directory Structure

```
frontend/maagi-ui/src/
├── features/
│   ├── leases/                          # New: Dedicated lease feature
│   │   ├── views/
│   │   │   ├── LeaseListView.vue
│   │   │   ├── LeaseDetailView.vue
│   │   │   └── LeaseCreateView.vue
│   │   ├── components/
│   │   │   ├── LeaseCard.vue
│   │   │   ├── LeaseTable.vue
│   │   │   ├── LeaseFilters.vue
│   │   │   ├── LeaseStatistics.vue
│   │   │   ├── LeaseStatusBadge.vue
│   │   │   ├── LeaseNavigationBreadcrumb.vue
│   │   │   ├── LeaseQuickActions.vue
│   │   │   ├── LeaseQuickDrawer.vue
│   │   │   └── forms/
│   │   │       ├── LeaseBasicInfoForm.vue
│   │   │       ├── LeaseTermsForm.vue
│   │   │       └── LeasePartiesForm.vue
│   │   └── composables/
│   │       ├── useLease.ts
│   │       ├── useLeaseNavigation.ts
│   │       └── useLeaseFilters.ts
│   ├── dashboard/
│   │   └── components/
│   │       └── widgets/                  # New: Dashboard widgets
│   │           ├── LeaseOverviewWidget.vue
│   │           ├── ExpiringLeasesWidget.vue
│   │           └── RecentRenewalsWidget.vue
│   ├── properties/
│   │   └── components/
│   │       └── tabs/
│   │           ├── PropertyUnitsTab.vue       # Enhanced
│   │           └── PropertyRentersTab.vue     # Enhanced
│   └── renters/
│       ├── views/
│       │   └── RenterDetailView.vue          # Enhanced
│       └── components/
│           └── RenterLeaseSection.vue        # New
├── stores/
│   └── leaseStore.ts                         # New: Lease state management
├── services/
│   └── leaseApi.ts                           # Existing (enhance if needed)
├── types/
│   └── lease.ts                              # Existing (enhance if needed)
├── locales/
│   └── enhanced/
│       ├── en/
│       │   └── leases.json                   # Enhanced
│       └── fr/
│           └── leases.json                   # Enhanced
└── router/
    └── index.ts                              # Add lease routes
```

### API Endpoints (Existing)

All endpoints are already available in the backend:

- `GET /api/v1/rental/leases` - List leases with filtering
- `GET /api/v1/rental/leases/active` - Active leases only
- `GET /api/v1/rental/leases/:id` - Single lease detail
- `POST /api/v1/rental/leases` - Create lease
- `PATCH /api/v1/rental/leases/:id` - Update lease
- `DELETE /api/v1/rental/leases/:id` - Delete lease
- `POST /api/v1/rental/leases/:id/renew` - Renew lease
- `POST /api/v1/rental/leases/:id/terminate` - Terminate lease
- `GET /api/v1/rental/leases/statistics` - Lease statistics

---

## Phase 1: Foundation

**Duration**: 2 days
**Goal**: Establish core infrastructure for lease management

### 1.1 Type Definitions Enhancement

**Files**:
- `src/types/lease.ts`

**Tasks**:
- Review and enhance existing `Lease` interface
- Add missing types for navigation (`LeaseNavigationContext`)
- Add widget-specific types (`LeaseStatsSummary`, `ExpiringLease`)
- Add filter types (`LeaseFilters`)

**TypeScript Interfaces**:

```typescript
// Enhanced Lease interface
export interface Lease {
  id: string
  propertyId: string
  propertyName?: string
  propertyAddress?: string
  unitId?: string
  unitNumber?: string
  renterId?: string
  renterName?: string
  renterEmail?: string
  startDate: string
  endDate: string
  rentAmount: number
  securityDeposit: number
  status: LeaseStatus
  type: LeaseType
  terms: LeaseTerms
  // ... rest of existing fields
}

// Navigation context
export interface LeaseNavigationContext {
  propertyId: string
  propertyName?: string
  unitId?: string
  unitNumber?: string
  renterId?: string
  renterName?: string
}

// Widget data types
export interface LeaseStatsSummary {
  total: number
  active: number
  expiring: number
  expired: number
  draft: number
  totalMonthlyRevenue: number
  occupancyRate: number
}

export interface ExpiringLease {
  leaseId: string
  propertyName: string
  unitNumber?: string
  renterName: string
  endDate: string
  daysRemaining: number
  rentAmount: number
}
```

**Acceptance Criteria**:
- [ ] All lease-related types are properly defined
- [ ] TypeScript strict mode compliance
- [ ] No `any` types used
- [ ] JSDoc comments for complex types

**Testing**:
- Type checking: `npm run type-check`

---

### 1.2 Lease Store (Pinia)

**Files**:
- `src/stores/leaseStore.ts` (new)

**Tasks**:
- Create Pinia store for lease state management
- Implement state properties (leases list, statistics, filters)
- Implement actions (fetch, create, update, delete)
- Add caching strategy for performance
- Error handling and loading states

**Store Structure**:

```typescript
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { leaseApi } from '@/services/leaseApi'
import type { Lease, LeaseFilters, LeaseStatistics } from '@/types/lease'

export const useLeaseStore = defineStore('lease', () => {
  // State
  const leases = ref<Lease[]>([])
  const currentLease = ref<Lease | null>(null)
  const statistics = ref<LeaseStatistics | null>(null)
  const filters = ref<LeaseFilters>({})
  const isLoading = ref(false)
  const error = ref<string | null>(null)
  const pagination = ref({
    page: 1,
    limit: 10,
    total: 0,
    hasMore: false
  })

  // Computed
  const activeLeases = computed(() =>
    leases.value.filter(l => l.status === 'active')
  )

  const expiringLeases = computed(() =>
    leases.value.filter(l => l.status === 'expiring_soon')
  )

  // Actions
  async function fetchLeases(newFilters?: LeaseFilters) {
    isLoading.value = true
    error.value = null
    try {
      if (newFilters) {
        filters.value = { ...filters.value, ...newFilters }
      }
      const response = await leaseApi.getLeases(filters.value)
      leases.value = response.leases
      pagination.value = {
        page: response.page,
        limit: response.limit,
        total: response.total,
        hasMore: response.hasMore
      }
    } catch (e: any) {
      error.value = e.message || 'Failed to fetch leases'
      throw e
    } finally {
      isLoading.value = false
    }
  }

  async function fetchLeaseById(id: string) {
    isLoading.value = true
    error.value = null
    try {
      currentLease.value = await leaseApi.getLease(id)
      return currentLease.value
    } catch (e: any) {
      error.value = e.message || 'Failed to fetch lease'
      throw e
    } finally {
      isLoading.value = false
    }
  }

  async function fetchStatistics() {
    try {
      statistics.value = await leaseApi.getLeaseStatistics()
    } catch (e: any) {
      console.error('Failed to fetch lease statistics:', e)
    }
  }

  // ... more actions (create, update, delete, renew, terminate)

  return {
    // State
    leases,
    currentLease,
    statistics,
    filters,
    isLoading,
    error,
    pagination,
    // Computed
    activeLeases,
    expiringLeases,
    // Actions
    fetchLeases,
    fetchLeaseById,
    fetchStatistics
  }
})
```

**Acceptance Criteria**:
- [ ] Store properly exports all state and actions
- [ ] Error handling for all API calls
- [ ] Loading states properly managed
- [ ] Computed properties for common filters (active, expiring)
- [ ] Pagination support

**Testing**:
- Unit tests: `src/stores/__tests__/leaseStore.spec.ts`
- Test all actions with mocked API responses
- Test computed properties
- Test error handling

---

### 1.3 Lease Composable

**Files**:
- `src/features/leases/composables/useLease.ts` (new)

**Tasks**:
- Create composable for lease operations
- Wrap store actions with composable interface
- Add convenience methods for common operations
- Handle toast notifications

**Composable Structure**:

```typescript
import { storeToRefs } from 'pinia'
import { useLeaseStore } from '@/stores/leaseStore'
import { useRouter } from 'vue-router'
import { useToast } from '@/composables/useToast'
import type { CreateLeaseRequest, UpdateLeaseRequest } from '@/types/lease'

export function useLease() {
  const leaseStore = useLeaseStore()
  const router = useRouter()
  const { showSuccess, showError } = useToast()

  const {
    leases,
    currentLease,
    statistics,
    isLoading,
    error,
    activeLeases,
    expiringLeases
  } = storeToRefs(leaseStore)

  const fetchLeases = async (filters?: LeaseFilters) => {
    try {
      await leaseStore.fetchLeases(filters)
    } catch (error: any) {
      showError(error.message || 'Failed to fetch leases')
    }
  }

  const createLease = async (data: CreateLeaseRequest) => {
    try {
      const lease = await leaseStore.createLease(data)
      showSuccess('Lease created successfully')
      router.push({ name: 'lease-detail', params: { id: lease.id } })
      return lease
    } catch (error: any) {
      showError(error.message || 'Failed to create lease')
      throw error
    }
  }

  // ... more methods

  return {
    // State
    leases,
    currentLease,
    statistics,
    isLoading,
    error,
    activeLeases,
    expiringLeases,
    // Actions
    fetchLeases,
    createLease,
    // ... more actions
  }
}
```

**Acceptance Criteria**:
- [ ] Composable exports all necessary state and actions
- [ ] Toast notifications for user feedback
- [ ] Navigation helpers integrated
- [ ] TypeScript types properly exported

**Testing**:
- Unit tests: `src/features/leases/composables/__tests__/useLease.spec.ts`
- Test all methods with mocked store

---

### 1.4 Lease Navigation Composable

**Files**:
- `src/features/leases/composables/useLeaseNavigation.ts` (new)

**Tasks**:
- Create composable for entity navigation
- Implement navigation to property, unit, renter
- Implement navigation to lease from other entities
- Handle query parameters for context

**Composable Structure**:

```typescript
import { useRouter } from 'vue-router'
import type { Lease } from '@/types/lease'

export function useLeaseNavigation() {
  const router = useRouter()

  const navigateToProperty = (lease: Lease) => {
    if (!lease.propertyId) return
    router.push({
      name: 'properties-detail',
      params: { id: lease.propertyId }
    })
  }

  const navigateToUnit = (lease: Lease) => {
    if (!lease.propertyId || !lease.unitId) return
    router.push({
      name: 'properties-detail',
      params: { id: lease.propertyId },
      query: { tab: 'units', unit: lease.unitId }
    })
  }

  const navigateToRenter = (lease: Lease) => {
    if (!lease.renterId) return
    router.push({
      name: 'renters-detail',
      params: { id: lease.renterId }
    })
  }

  const navigateToLease = (leaseId: string) => {
    router.push({
      name: 'lease-detail',
      params: { id: leaseId }
    })
  }

  const navigateToLeaseList = (filters?: LeaseFilters) => {
    router.push({
      name: 'agency-leases',
      query: filters as any
    })
  }

  return {
    navigateToProperty,
    navigateToUnit,
    navigateToRenter,
    navigateToLease,
    navigateToLeaseList
  }
}
```

**Acceptance Criteria**:
- [ ] All navigation methods implemented
- [ ] Proper handling of optional fields (unitId, renterId)
- [ ] Query parameters preserved for context
- [ ] TypeScript types properly defined

**Testing**:
- Unit tests: `src/features/leases/composables/__tests__/useLeaseNavigation.spec.ts`
- Test all navigation methods
- Test with missing optional fields

---

### 1.5 i18n Translations

**Files**:
- `src/locales/enhanced/en/leases.json`
- `src/locales/enhanced/fr/leases.json`

**Tasks**:
- Review existing translation keys
- Add missing keys for widgets, navigation, actions
- Ensure French translations are complete
- Add role-aware translation support if needed

**Translation Keys (English)**:

```json
{
  "leases": {
    "title": "Leases",
    "lease": "Lease",
    "viewAll": "View All Leases",
    "createNew": "Create New Lease",
    "noLeases": "No leases found",
    "statistics": {
      "total": "Total Leases",
      "active": "Active",
      "expiring": "Expiring Soon",
      "expired": "Expired",
      "draft": "Draft",
      "totalRevenue": "Total Monthly Revenue",
      "occupancyRate": "Occupancy Rate"
    },
    "status": {
      "draft": "Draft",
      "pending_approval": "Pending Approval",
      "active": "Active",
      "expiring_soon": "Expiring Soon",
      "expired": "Expired",
      "terminated": "Terminated"
    },
    "type": {
      "fixed_term": "Fixed Term",
      "month_to_month": "Month to Month",
      "short_term": "Short Term"
    },
    "navigation": {
      "viewProperty": "View Property",
      "viewUnit": "View Unit",
      "viewRenter": "View Renter",
      "viewFullDetails": "View Full Details",
      "backToList": "Back to Leases"
    },
    "actions": {
      "renew": "Renew Lease",
      "terminate": "Terminate",
      "edit": "Edit Lease",
      "sendReminder": "Send Reminder",
      "exportPdf": "Export PDF",
      "delete": "Delete Lease"
    },
    "widgets": {
      "overview": "Lease Overview",
      "expiring": "Expiring Soon",
      "renewals": "Recent Renewals",
      "recentActivity": "Recent Activity",
      "daysRemaining": "{count} days remaining",
      "renewed": "Renewed",
      "viewAllExpiring": "View All Expiring",
      "viewAllRenewals": "View All Renewals"
    },
    "filters": {
      "status": "Status",
      "type": "Type",
      "property": "Property",
      "renter": "Renter",
      "dateRange": "Date Range",
      "clearAll": "Clear All Filters"
    },
    "form": {
      "basicInfo": "Basic Information",
      "terms": "Lease Terms",
      "parties": "Parties",
      "documents": "Documents",
      "selectProperty": "Select Property",
      "selectUnit": "Select Unit",
      "selectRenter": "Select Renter",
      "startDate": "Start Date",
      "endDate": "End Date",
      "rentAmount": "Monthly Rent",
      "securityDeposit": "Security Deposit",
      "paymentDay": "Payment Day of Month"
    },
    "messages": {
      "createSuccess": "Lease created successfully",
      "updateSuccess": "Lease updated successfully",
      "deleteSuccess": "Lease deleted successfully",
      "renewSuccess": "Lease renewed successfully",
      "terminateSuccess": "Lease terminated successfully",
      "reminderSent": "Renewal reminder sent",
      "deleteConfirm": "Are you sure you want to delete this lease?",
      "terminateConfirm": "Are you sure you want to terminate this lease?"
    }
  }
}
```

**French Translations** (Mirror structure):

```json
{
  "leases": {
    "title": "Baux",
    "lease": "Bail",
    "viewAll": "Voir tous les baux",
    "createNew": "Créer un nouveau bail",
    "noLeases": "Aucun bail trouvé",
    "statistics": {
      "total": "Total des baux",
      "active": "Actif",
      "expiring": "Expire bientôt",
      "expired": "Expiré",
      "draft": "Brouillon",
      "totalRevenue": "Revenu mensuel total",
      "occupancyRate": "Taux d'occupation"
    },
    // ... complete French translations
  }
}
```

**Acceptance Criteria**:
- [ ] All English keys complete
- [ ] All French translations provided
- [ ] Keys organized logically by category
- [ ] Role-aware translations added if needed

**Testing**:
- Manual: Switch between EN/FR in UI and verify all labels
- E2E tests will cover i18n validation

---

## Phase 2: Dashboard Widgets

**Duration**: 3 days
**Goal**: Add lease widgets to agency dashboard for monitoring

### 2.1 Lease Overview Widget

**Files**:
- `src/features/dashboard/components/widgets/LeaseOverviewWidget.vue` (new)

**Tasks**:
- Create widget showing lease statistics
- Display counts: total, active, expiring, expired, draft
- Show total monthly revenue
- Show occupancy rate
- Add "View All Leases" navigation button
- Implement loading and error states
- Responsive design for mobile

**Component Structure**:

```vue
<template>
  <div class="card p-6">
    <div class="flex items-center justify-between mb-4">
      <h3 class="text-lg font-semibold text-gray-900">
        {{ $t('leases.widgets.overview') }}
      </h3>
      <button
        @click="navigateToLeases"
        class="text-sm text-primary-600 hover:text-primary-700 font-medium"
      >
        {{ $t('leases.viewAll') }} →
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex justify-center py-8">
      <LoadingSpinner />
    </div>

    <!-- Statistics Grid -->
    <div v-else-if="statistics" class="grid grid-cols-2 md:grid-cols-4 gap-4">
      <!-- Active Leases -->
      <div class="text-center p-4 bg-green-50 rounded-lg">
        <p class="text-2xl font-bold text-green-900">{{ statistics.active }}</p>
        <p class="text-sm text-green-600">{{ $t('leases.statistics.active') }}</p>
      </div>

      <!-- Expiring Soon -->
      <div class="text-center p-4 bg-yellow-50 rounded-lg">
        <p class="text-2xl font-bold text-yellow-900">{{ statistics.expiring }}</p>
        <p class="text-sm text-yellow-600">{{ $t('leases.statistics.expiring') }}</p>
      </div>

      <!-- Expired -->
      <div class="text-center p-4 bg-red-50 rounded-lg">
        <p class="text-2xl font-bold text-red-900">{{ statistics.expired }}</p>
        <p class="text-sm text-red-600">{{ $t('leases.statistics.expired') }}</p>
      </div>

      <!-- Draft -->
      <div class="text-center p-4 bg-gray-50 rounded-lg">
        <p class="text-2xl font-bold text-gray-900">{{ statistics.draft }}</p>
        <p class="text-sm text-gray-600">{{ $t('leases.statistics.draft') }}</p>
      </div>
    </div>

    <!-- Revenue & Occupancy -->
    <div v-if="statistics" class="mt-4 pt-4 border-t border-gray-200 flex justify-between text-sm">
      <div>
        <span class="text-gray-600">{{ $t('leases.statistics.totalRevenue') }}:</span>
        <span class="ml-2 font-semibold text-gray-900">
          {{ formatCurrency(statistics.totalMonthlyRevenue) }}
        </span>
      </div>
      <div>
        <span class="text-gray-600">{{ $t('leases.statistics.occupancyRate') }}:</span>
        <span class="ml-2 font-semibold text-gray-900">
          {{ statistics.occupancyRate.toFixed(1) }}%
        </span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useLeaseStore } from '@/stores/leaseStore'
import { useRouter } from 'vue-router'

const leaseStore = useLeaseStore()
const router = useRouter()
const { statistics, isLoading } = storeToRefs(leaseStore)

onMounted(async () => {
  await leaseStore.fetchStatistics()
})

const navigateToLeases = () => {
  router.push({ name: 'agency-leases' })
}

const formatCurrency = (amount: number) => {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'XOF'
  }).format(amount)
}
</script>
```

**Acceptance Criteria**:
- [ ] Widget displays all statistics correctly
- [ ] Loading state shown while fetching data
- [ ] Error state handled gracefully
- [ ] Responsive design (stacks on mobile)
- [ ] Navigation to lease list works
- [ ] Currency formatting correct
- [ ] Accessibility: proper ARIA labels, keyboard navigation

**Testing**:
- Unit tests: `src/features/dashboard/components/widgets/__tests__/LeaseOverviewWidget.spec.ts`
- Test with various statistics values
- Test loading and error states
- E2E tests: Dashboard navigation to leases

---

### 2.2 Expiring Leases Widget

**Files**:
- `src/features/dashboard/components/widgets/ExpiringLeasesWidget.vue` (new)

**Tasks**:
- Display leases expiring in next 30 days
- Show lease info: property, unit, renter, days remaining
- Action buttons: "Renew", "View", "Send Reminder"
- Limit to top 5 with "View All" link
- Implement loading and error states
- Urgent styling for leases < 7 days

**Component Structure**:

```vue
<template>
  <div class="card p-6">
    <div class="flex items-center justify-between mb-4">
      <h3 class="text-lg font-semibold text-gray-900 flex items-center">
        <ExclamationTriangleIcon class="h-5 w-5 text-yellow-500 mr-2" />
        {{ $t('leases.widgets.expiring') }}
        <span v-if="expiringLeases.length > 0" class="ml-2 text-sm font-normal text-gray-600">
          ({{ expiringLeases.length }})
        </span>
      </h3>
      <button
        v-if="expiringLeases.length > 0"
        @click="viewAllExpiring"
        class="text-sm text-primary-600 hover:text-primary-700 font-medium"
      >
        {{ $t('leases.widgets.viewAllExpiring') }} →
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex justify-center py-8">
      <LoadingSpinner />
    </div>

    <!-- Empty State -->
    <div v-else-if="expiringLeases.length === 0" class="text-center py-8">
      <CheckCircleIcon class="h-12 w-12 text-green-500 mx-auto mb-2" />
      <p class="text-gray-600">{{ $t('leases.widgets.noExpiringLeases') }}</p>
    </div>

    <!-- Expiring Leases List -->
    <div v-else class="space-y-3">
      <div
        v-for="lease in displayLeases"
        :key="lease.id"
        :class="[
          'p-4 border rounded-lg transition-colors',
          getDaysUrgencyClass(lease)
        ]"
      >
        <div class="flex items-start justify-between">
          <div class="flex-1">
            <h4 class="font-medium text-gray-900">{{ lease.propertyName }}</h4>
            <p v-if="lease.unitNumber" class="text-sm text-gray-600">
              {{ $t('properties.units.unitNumber') }}: {{ lease.unitNumber }}
            </p>
            <p class="text-sm text-gray-600">{{ lease.renterName }}</p>
            <p class="text-xs text-gray-500 mt-1">
              {{ $t('leases.widgets.daysRemaining', { count: daysUntilExpiry(lease) }) }}
            </p>
          </div>
          <div class="flex flex-col space-y-2">
            <button
              @click="renewLease(lease)"
              class="btn-sm btn-primary"
            >
              {{ $t('leases.actions.renew') }}
            </button>
            <button
              @click="viewLease(lease)"
              class="btn-sm btn-outline"
            >
              {{ $t('leases.navigation.viewFullDetails') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useLeaseStore } from '@/stores/leaseStore'
import { useLeaseNavigation } from '@/features/leases/composables/useLeaseNavigation'
import { ExclamationTriangleIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import type { Lease } from '@/types/lease'

const leaseStore = useLeaseStore()
const { navigateToLease, navigateToLeaseList } = useLeaseNavigation()
const { expiringLeases, isLoading } = storeToRefs(leaseStore)

// Show max 5 leases
const displayLeases = computed(() => expiringLeases.value.slice(0, 5))

onMounted(async () => {
  await leaseStore.fetchLeases({ status: 'expiring_soon' })
})

const daysUntilExpiry = (lease: Lease): number => {
  const today = new Date()
  const endDate = new Date(lease.endDate)
  const diff = endDate.getTime() - today.getTime()
  return Math.ceil(diff / (1000 * 60 * 60 * 24))
}

const getDaysUrgencyClass = (lease: Lease): string => {
  const days = daysUntilExpiry(lease)
  if (days < 7) return 'border-red-300 bg-red-50'
  if (days < 30) return 'border-yellow-300 bg-yellow-50'
  return 'border-gray-300 bg-white'
}

const viewLease = (lease: Lease) => {
  navigateToLease(lease.id)
}

const renewLease = (lease: Lease) => {
  // Navigate to lease detail with renewal action
  navigateToLease(lease.id)
  // TODO: Open renewal modal
}

const viewAllExpiring = () => {
  navigateToLeaseList({ status: 'expiring_soon' })
}
</script>
```

**Acceptance Criteria**:
- [ ] Shows leases expiring within 30 days
- [ ] Urgent styling for leases < 7 days
- [ ] Action buttons functional
- [ ] Limited to 5 leases with "View All" option
- [ ] Empty state when no expiring leases
- [ ] Loading state during fetch
- [ ] Accessibility: keyboard navigation, screen reader support

**Testing**:
- Unit tests: `src/features/dashboard/components/widgets/__tests__/ExpiringLeasesWidget.spec.ts`
- Test with various expiry dates
- Test urgency styling
- E2E tests: Dashboard expiring leases interaction

---

### 2.3 Recent Renewals Widget

**Files**:
- `src/features/dashboard/components/widgets/RecentRenewalsWidget.vue` (new)

**Tasks**:
- Display recently renewed leases (last 30 days)
- Show lease info: property, unit, renter, renewal date
- "View" button for each lease
- Limit to 5 with "View All" link
- Empty state when no renewals

**Component Structure** (similar to ExpiringLeasesWidget):

```vue
<template>
  <div class="card p-6">
    <div class="flex items-center justify-between mb-4">
      <h3 class="text-lg font-semibold text-gray-900">
        {{ $t('leases.widgets.renewals') }}
      </h3>
      <button
        v-if="renewedLeases.length > 0"
        @click="viewAllRenewals"
        class="text-sm text-primary-600 hover:text-primary-700 font-medium"
      >
        {{ $t('leases.widgets.viewAllRenewals') }} →
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex justify-center py-8">
      <LoadingSpinner />
    </div>

    <!-- Empty State -->
    <div v-else-if="renewedLeases.length === 0" class="text-center py-8">
      <InformationCircleIcon class="h-12 w-12 text-gray-400 mx-auto mb-2" />
      <p class="text-gray-600">{{ $t('leases.widgets.noRecentRenewals') }}</p>
    </div>

    <!-- Renewals List -->
    <div v-else class="space-y-3">
      <div
        v-for="lease in displayLeases"
        :key="lease.id"
        class="p-4 border border-gray-200 rounded-lg hover:border-primary-300 transition-colors"
      >
        <div class="flex items-start justify-between">
          <div class="flex-1">
            <h4 class="font-medium text-gray-900">{{ lease.propertyName }}</h4>
            <p v-if="lease.unitNumber" class="text-sm text-gray-600">
              {{ $t('properties.units.unitNumber') }}: {{ lease.unitNumber }}
            </p>
            <p class="text-sm text-gray-600">{{ lease.renterName }}</p>
            <p class="text-xs text-green-600 mt-1">
              {{ $t('leases.widgets.renewed') }}: {{ formatDate(lease.updatedAt) }}
            </p>
          </div>
          <button
            @click="viewLease(lease)"
            class="btn-sm btn-outline"
          >
            {{ $t('common.view') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useLeaseStore } from '@/stores/leaseStore'
import { useLeaseNavigation } from '@/features/leases/composables/useLeaseNavigation'
import { InformationCircleIcon } from '@heroicons/vue/24/outline'

const leaseStore = useLeaseStore()
const { navigateToLease, navigateToLeaseList } = useLeaseNavigation()

// Assuming we add a `renewedLeases` computed in the store
const { leases, isLoading } = storeToRefs(leaseStore)
const renewedLeases = computed(() => {
  // Filter leases renewed in last 30 days
  const thirtyDaysAgo = new Date()
  thirtyDaysAgo.setDate(thirtyDaysAgo.getDate() - 30)
  return leases.value.filter(l => {
    const updated = new Date(l.updatedAt)
    return updated >= thirtyDaysAgo && l.status === 'active'
  })
})

const displayLeases = computed(() => renewedLeases.value.slice(0, 5))

onMounted(async () => {
  await leaseStore.fetchLeases({ status: 'active' })
})

const formatDate = (dateString: string): string => {
  return new Date(dateString).toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric'
  })
}

const viewLease = (lease: Lease) => {
  navigateToLease(lease.id)
}

const viewAllRenewals = () => {
  navigateToLeaseList({ status: 'active' })
}
</script>
```

**Acceptance Criteria**:
- [ ] Shows renewals from last 30 days
- [ ] Displays renewal date
- [ ] "View" button functional
- [ ] Limited to 5 leases
- [ ] Empty state when no renewals
- [ ] Loading state during fetch

**Testing**:
- Unit tests: `src/features/dashboard/components/widgets/__tests__/RecentRenewalsWidget.spec.ts`
- E2E tests: Dashboard renewals widget interaction

---

### 2.4 Integrate Widgets into Dashboard

**Files**:
- `src/features/dashboard/views/DashboardView.vue` (modify)

**Tasks**:
- Add lease widgets to agency dashboard layout
- Position widgets appropriately (after main KPIs)
- Ensure responsive layout
- Add permission guards if needed

**Integration**:

```vue
<template>
  <div class="dashboard-view">
    <!-- Existing dashboard content -->
    <div class="mb-6 grid grid-cols-1 md:grid-cols-4 gap-4">
      <!-- Existing KPI cards -->
    </div>

    <!-- NEW: Lease Overview Widget -->
    <div class="mb-6">
      <LeaseOverviewWidget />
    </div>

    <!-- NEW: Expiring and Renewals Widgets -->
    <div class="mb-6 grid grid-cols-1 lg:grid-cols-2 gap-6">
      <ExpiringLeasesWidget />
      <RecentRenewalsWidget />
    </div>

    <!-- Existing dashboard widgets -->
  </div>
</template>

<script setup lang="ts">
import LeaseOverviewWidget from '@/features/dashboard/components/widgets/LeaseOverviewWidget.vue'
import ExpiringLeasesWidget from '@/features/dashboard/components/widgets/ExpiringLeasesWidget.vue'
import RecentRenewalsWidget from '@/features/dashboard/components/widgets/RecentRenewalsWidget.vue'
</script>
```

**Acceptance Criteria**:
- [ ] Widgets integrated into dashboard
- [ ] Responsive layout maintained
- [ ] No layout shifts or overlaps
- [ ] Performance not degraded

**Testing**:
- E2E tests: `tests/e2e/profiles/agency-dashboard.spec.ts`
- Verify widgets load and display correctly
- Test responsive behavior at various breakpoints

---

## Phase 3: Dedicated Lease Pages

**Duration**: 3 days
**Goal**: Create full-featured lease management pages

### 3.1 Lease List View

**Files**:
- `src/features/leases/views/LeaseListView.vue` (new)
- `src/features/leases/components/LeaseTable.vue` (new)
- `src/features/leases/components/LeaseFilters.vue` (new)
- `src/features/leases/components/LeaseCard.vue` (new)

**Tasks**:
- Create list view with table and card toggle
- Implement comprehensive filtering (status, type, property, renter)
- Add pagination
- Add search functionality
- Action buttons: "View", "Renew", "Terminate"
- Empty state when no leases

**LeaseListView Structure**:

```vue
<template>
  <div class="lease-list-view">
    <!-- Header -->
    <div class="mb-6 flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ $t('leases.title') }}</h1>
        <p class="text-gray-600 mt-1">{{ $t('leases.subtitle') }}</p>
      </div>
      <button @click="createLease" class="btn-primary">
        <PlusIcon class="h-5 w-5 mr-2" />
        {{ $t('leases.createNew') }}
      </button>
    </div>

    <!-- Statistics Summary -->
    <LeaseStatistics :statistics="statistics" class="mb-6" />

    <!-- Filters -->
    <LeaseFilters
      v-model="filters"
      @apply="applyFilters"
      @clear="clearFilters"
      class="mb-6"
    />

    <!-- View Toggle -->
    <div class="mb-4 flex items-center justify-between">
      <p class="text-sm text-gray-600">
        {{ $t('common.showing') }} {{ leases.length }} {{ $t('common.of') }} {{ pagination.total }}
      </p>
      <div class="flex items-center space-x-2">
        <button
          @click="viewMode = 'table'"
          :class="{ 'btn-primary': viewMode === 'table', 'btn-outline': viewMode !== 'table' }"
          class="btn-sm"
        >
          <TableCellsIcon class="h-4 w-4" />
        </button>
        <button
          @click="viewMode = 'card'"
          :class="{ 'btn-primary': viewMode === 'card', 'btn-outline': viewMode !== 'card' }"
          class="btn-sm"
        >
          <Squares2X2Icon class="h-4 w-4" />
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex justify-center py-12">
      <LoadingSpinner />
    </div>

    <!-- Empty State -->
    <div v-else-if="leases.length === 0" class="text-center py-12">
      <DocumentIcon class="h-16 w-16 text-gray-400 mx-auto mb-4" />
      <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ $t('leases.noLeases') }}</h3>
      <p class="text-gray-600 mb-4">{{ $t('leases.noLeasesDescription') }}</p>
      <button @click="createLease" class="btn-primary">
        {{ $t('leases.createNew') }}
      </button>
    </div>

    <!-- Lease Table -->
    <LeaseTable
      v-else-if="viewMode === 'table'"
      :leases="leases"
      @view="viewLease"
      @renew="renewLease"
      @terminate="terminateLease"
    />

    <!-- Lease Cards -->
    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <LeaseCard
        v-for="lease in leases"
        :key="lease.id"
        :lease="lease"
        @view="viewLease"
        @renew="renewLease"
        @terminate="terminateLease"
      />
    </div>

    <!-- Pagination -->
    <div v-if="pagination.total > pagination.limit" class="mt-6">
      <Pagination
        :current-page="pagination.page"
        :total-pages="Math.ceil(pagination.total / pagination.limit)"
        @change="changePage"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useLeaseStore } from '@/stores/leaseStore'
import { useRouter } from 'vue-router'
import { PlusIcon, TableCellsIcon, Squares2X2Icon, DocumentIcon } from '@heroicons/vue/24/outline'
import LeaseStatistics from '@/features/leases/components/LeaseStatistics.vue'
import LeaseFilters from '@/features/leases/components/LeaseFilters.vue'
import LeaseTable from '@/features/leases/components/LeaseTable.vue'
import LeaseCard from '@/features/leases/components/LeaseCard.vue'
import type { LeaseFilters as ILeaseFilters } from '@/types/lease'

const leaseStore = useLeaseStore()
const router = useRouter()
const { leases, statistics, isLoading, pagination } = storeToRefs(leaseStore)

const viewMode = ref<'table' | 'card'>('table')
const filters = ref<ILeaseFilters>({})

onMounted(async () => {
  await leaseStore.fetchLeases()
  await leaseStore.fetchStatistics()
})

const applyFilters = () => {
  leaseStore.fetchLeases(filters.value)
}

const clearFilters = () => {
  filters.value = {}
  leaseStore.fetchLeases()
}

const changePage = (page: number) => {
  leaseStore.fetchLeases({ ...filters.value, page })
}

const createLease = () => {
  router.push({ name: 'lease-create' })
}

const viewLease = (leaseId: string) => {
  router.push({ name: 'lease-detail', params: { id: leaseId } })
}

const renewLease = (leaseId: string) => {
  // TODO: Open renewal modal or navigate to renewal flow
  router.push({ name: 'lease-detail', params: { id: leaseId }, query: { action: 'renew' } })
}

const terminateLease = (leaseId: string) => {
  // TODO: Open termination modal
}
</script>
```

**LeaseTable Component**:

```vue
<template>
  <div class="overflow-x-auto">
    <table class="min-w-full divide-y divide-gray-200">
      <thead class="bg-gray-50">
        <tr>
          <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
            {{ $t('leases.lease') }}
          </th>
          <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
            {{ $t('properties.property') }}
          </th>
          <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
            {{ $t('renters.renter') }}
          </th>
          <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
            {{ $t('leases.form.rentAmount') }}
          </th>
          <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
            {{ $t('common.dates') }}
          </th>
          <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
            {{ $t('common.status') }}
          </th>
          <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
            {{ $t('common.actions') }}
          </th>
        </tr>
      </thead>
      <tbody class="bg-white divide-y divide-gray-200">
        <tr v-for="lease in leases" :key="lease.id" class="hover:bg-gray-50">
          <td class="px-6 py-4 whitespace-nowrap">
            <div class="text-sm font-medium text-gray-900">{{ lease.leaseNumber || lease.id.slice(0, 8) }}</div>
            <div class="text-xs text-gray-500">{{ $t(`leases.type.${lease.type}`) }}</div>
          </td>
          <td class="px-6 py-4 whitespace-nowrap">
            <div class="text-sm text-gray-900">{{ lease.propertyName }}</div>
            <div v-if="lease.unitNumber" class="text-xs text-gray-500">Unit {{ lease.unitNumber }}</div>
          </td>
          <td class="px-6 py-4 whitespace-nowrap">
            <div class="text-sm text-gray-900">{{ lease.renterName }}</div>
            <div class="text-xs text-gray-500">{{ lease.renterEmail }}</div>
          </td>
          <td class="px-6 py-4 whitespace-nowrap">
            <div class="text-sm font-medium text-gray-900">{{ formatCurrency(lease.rentAmount) }}</div>
          </td>
          <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
            <div>{{ formatDate(lease.startDate) }}</div>
            <div>{{ formatDate(lease.endDate) }}</div>
          </td>
          <td class="px-6 py-4 whitespace-nowrap">
            <LeaseStatusBadge :status="lease.status" />
          </td>
          <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
            <div class="flex justify-end space-x-2">
              <button @click="$emit('view', lease.id)" class="text-primary-600 hover:text-primary-900">
                {{ $t('common.view') }}
              </button>
              <button
                v-if="lease.status === 'expiring_soon'"
                @click="$emit('renew', lease.id)"
                class="text-green-600 hover:text-green-900"
              >
                {{ $t('leases.actions.renew') }}
              </button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import LeaseStatusBadge from './LeaseStatusBadge.vue'
import type { Lease } from '@/types/lease'

defineProps<{
  leases: Lease[]
}>()

defineEmits<{
  (e: 'view', leaseId: string): void
  (e: 'renew', leaseId: string): void
  (e: 'terminate', leaseId: string): void
}>()

const formatCurrency = (amount: number) => {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'XOF' }).format(amount)
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}
</script>
```

**LeaseFilters Component**:

```vue
<template>
  <div class="card p-4">
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
      <!-- Status Filter -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ $t('leases.filters.status') }}
        </label>
        <select
          v-model="localFilters.status"
          class="form-select w-full"
        >
          <option value="">{{ $t('common.all') }}</option>
          <option value="active">{{ $t('leases.status.active') }}</option>
          <option value="expiring_soon">{{ $t('leases.status.expiring_soon') }}</option>
          <option value="expired">{{ $t('leases.status.expired') }}</option>
          <option value="draft">{{ $t('leases.status.draft') }}</option>
        </select>
      </div>

      <!-- Type Filter -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ $t('leases.filters.type') }}
        </label>
        <select
          v-model="localFilters.type"
          class="form-select w-full"
        >
          <option value="">{{ $t('common.all') }}</option>
          <option value="fixed_term">{{ $t('leases.type.fixed_term') }}</option>
          <option value="month_to_month">{{ $t('leases.type.month_to_month') }}</option>
          <option value="short_term">{{ $t('leases.type.short_term') }}</option>
        </select>
      </div>

      <!-- Property Filter -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ $t('leases.filters.property') }}
        </label>
        <select
          v-model="localFilters.propertyId"
          class="form-select w-full"
        >
          <option value="">{{ $t('common.all') }}</option>
          <!-- TODO: Fetch and display property options -->
        </select>
      </div>

      <!-- Search -->
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          {{ $t('common.search') }}
        </label>
        <input
          v-model="localFilters.search"
          type="text"
          :placeholder="$t('common.searchPlaceholder')"
          class="form-input w-full"
        />
      </div>
    </div>

    <!-- Action Buttons -->
    <div class="mt-4 flex justify-end space-x-2">
      <button @click="clearFilters" class="btn-outline btn-sm">
        {{ $t('leases.filters.clearAll') }}
      </button>
      <button @click="applyFilters" class="btn-primary btn-sm">
        {{ $t('common.apply') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import type { LeaseFilters } from '@/types/lease'

const props = defineProps<{
  modelValue: LeaseFilters
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: LeaseFilters): void
  (e: 'apply'): void
  (e: 'clear'): void
}>()

const localFilters = ref<LeaseFilters>({ ...props.modelValue })

watch(localFilters, (newValue) => {
  emit('update:modelValue', newValue)
}, { deep: true })

const applyFilters = () => {
  emit('apply')
}

const clearFilters = () => {
  localFilters.value = {}
  emit('clear')
}
</script>
```

**Acceptance Criteria**:
- [ ] List view displays leases in table and card formats
- [ ] Filters work correctly (status, type, property, search)
- [ ] Pagination functional
- [ ] View toggle works
- [ ] Actions (view, renew, terminate) functional
- [ ] Empty state when no leases
- [ ] Responsive design
- [ ] Accessibility: keyboard navigation, ARIA labels

**Testing**:
- Unit tests for LeaseTable, LeaseFilters, LeaseCard components
- E2E tests: `tests/e2e/leases/lease-list.spec.ts`
- Test filtering, pagination, view toggle
- Test navigation from list to detail

---

### 3.2 Lease Detail View

**Files**:
- `src/features/leases/views/LeaseDetailView.vue` (new)
- `src/features/leases/components/LeaseNavigationBreadcrumb.vue` (new)
- `src/features/leases/components/LeaseQuickActions.vue` (new)

**Tasks**:
- Create detailed lease view with tabs
- Tabs: Overview, Payments, Documents, History
- Navigation breadcrumb to property/unit/renter
- Quick action buttons: Edit, Renew, Terminate, Export PDF
- Display all lease information
- Loading and error states

**LeaseDetailView Structure**:

```vue
<template>
  <div class="lease-detail-view">
    <!-- Header -->
    <div class="mb-6">
      <button @click="goBack" class="text-primary-600 hover:text-primary-700 mb-2 flex items-center">
        <ArrowLeftIcon class="h-4 w-4 mr-1" />
        {{ $t('leases.navigation.backToList') }}
      </button>
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">
            {{ $t('leases.lease') }}: {{ lease?.leaseNumber || lease?.id.slice(0, 8) }}
          </h1>
          <LeaseStatusBadge v-if="lease" :status="lease.status" class="mt-2" />
        </div>
        <div class="flex space-x-2">
          <button @click="editLease" class="btn-outline">
            <PencilIcon class="h-4 w-4 mr-2" />
            {{ $t('common.edit') }}
          </button>
          <button class="btn-outline">
            <EllipsisVerticalIcon class="h-5 w-5" />
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex justify-center py-12">
      <LoadingSpinner />
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-lg p-6 text-center">
      <XCircleIcon class="h-12 w-12 text-red-600 mx-auto mb-4" />
      <h3 class="text-lg font-semibold text-red-900 mb-2">{{ $t('common.error') }}</h3>
      <p class="text-red-700">{{ error }}</p>
    </div>

    <!-- Lease Details -->
    <div v-else-if="lease">
      <!-- Navigation Breadcrumb -->
      <LeaseNavigationBreadcrumb :lease="lease" class="mb-6" />

      <!-- Quick Actions -->
      <LeaseQuickActions :lease="lease" class="mb-6" />

      <!-- Tabs -->
      <div class="card">
        <div class="border-b border-gray-200">
          <nav class="-mb-px flex space-x-8 px-6" aria-label="Tabs">
            <button
              v-for="tab in tabs"
              :key="tab.id"
              @click="currentTab = tab.id"
              :class="[
                currentTab === tab.id
                  ? 'border-primary-500 text-primary-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
                'whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm'
              ]"
            >
              {{ tab.label }}
            </button>
          </nav>
        </div>

        <!-- Tab Content -->
        <div class="p-6">
          <!-- Overview Tab -->
          <div v-if="currentTab === 'overview'">
            <LeaseOverviewTab :lease="lease" />
          </div>

          <!-- Payments Tab -->
          <div v-if="currentTab === 'payments'">
            <LeasePaymentsTab :lease="lease" />
          </div>

          <!-- Documents Tab -->
          <div v-if="currentTab === 'documents'">
            <LeaseDocumentsTab :lease="lease" />
          </div>

          <!-- History Tab -->
          <div v-if="currentTab === 'history'">
            <LeaseHistoryTab :lease="lease" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useLeaseStore } from '@/stores/leaseStore'
import { useI18n } from 'vue-i18n'
import { ArrowLeftIcon, PencilIcon, EllipsisVerticalIcon, XCircleIcon } from '@heroicons/vue/24/outline'
import LeaseStatusBadge from '@/features/leases/components/LeaseStatusBadge.vue'
import LeaseNavigationBreadcrumb from '@/features/leases/components/LeaseNavigationBreadcrumb.vue'
import LeaseQuickActions from '@/features/leases/components/LeaseQuickActions.vue'
import LeaseOverviewTab from '@/features/leases/components/tabs/LeaseOverviewTab.vue'
import LeasePaymentsTab from '@/features/leases/components/tabs/LeasePaymentsTab.vue'
import LeaseDocumentsTab from '@/features/leases/components/tabs/LeaseDocumentsTab.vue'
import LeaseHistoryTab from '@/features/leases/components/tabs/LeaseHistoryTab.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const leaseStore = useLeaseStore()
const { currentLease: lease, isLoading, error } = storeToRefs(leaseStore)

const currentTab = ref('overview')
const tabs = computed(() => [
  { id: 'overview', label: t('leases.tabs.overview') },
  { id: 'payments', label: t('leases.tabs.payments') },
  { id: 'documents', label: t('leases.tabs.documents') },
  { id: 'history', label: t('leases.tabs.history') }
])

onMounted(async () => {
  const leaseId = route.params.id as string
  await leaseStore.fetchLeaseById(leaseId)
})

const goBack = () => {
  router.push({ name: 'agency-leases' })
}

const editLease = () => {
  // TODO: Navigate to edit view or open edit modal
}
</script>
```

**LeaseNavigationBreadcrumb Component**:

```vue
<template>
  <div class="card p-4">
    <div class="flex items-center justify-between">
      <div class="flex items-center space-x-2 text-sm">
        <button
          @click="navigateToProperty"
          class="flex items-center text-primary-600 hover:text-primary-700"
        >
          <BuildingOffice2Icon class="h-4 w-4 mr-1" />
          {{ lease.propertyName }}
        </button>
        <ChevronRightIcon class="h-4 w-4 text-gray-400" />
        <button
          v-if="lease.unitNumber"
          @click="navigateToUnit"
          class="flex items-center text-primary-600 hover:text-primary-700"
        >
          <HomeIcon class="h-4 w-4 mr-1" />
          {{ $t('properties.units.unitNumber') }}: {{ lease.unitNumber }}
        </button>
        <template v-if="lease.unitNumber">
          <ChevronRightIcon class="h-4 w-4 text-gray-400" />
        </template>
        <button
          @click="navigateToRenter"
          class="flex items-center text-primary-600 hover:text-primary-700"
        >
          <UserIcon class="h-4 w-4 mr-1" />
          {{ lease.renterName }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useLeaseNavigation } from '@/features/leases/composables/useLeaseNavigation'
import { BuildingOffice2Icon, HomeIcon, UserIcon, ChevronRightIcon } from '@heroicons/vue/24/outline'
import type { Lease } from '@/types/lease'

const props = defineProps<{
  lease: Lease
}>()

const { navigateToProperty, navigateToUnit, navigateToRenter } = useLeaseNavigation()

// Navigation methods bound to current lease
const handleNavigateToProperty = () => navigateToProperty(props.lease)
const handleNavigateToUnit = () => navigateToUnit(props.lease)
const handleNavigateToRenter = () => navigateToRenter(props.lease)
</script>
```

**Acceptance Criteria**:
- [ ] Detail view displays all lease information
- [ ] Tabs functional (Overview, Payments, Documents, History)
- [ ] Navigation breadcrumb works
- [ ] Quick actions functional
- [ ] Loading and error states
- [ ] Responsive design
- [ ] Accessibility: keyboard navigation, focus management

**Testing**:
- Unit tests for detail view and child components
- E2E tests: `tests/e2e/leases/lease-detail.spec.ts`
- Test navigation from detail to property/unit/renter
- Test tab switching

---

### 3.3 Lease Create/Edit View

**Files**:
- `src/features/leases/views/LeaseCreateView.vue` (new)
- `src/features/leases/components/forms/LeaseBasicInfoForm.vue` (new)
- `src/features/leases/components/forms/LeaseTermsForm.vue` (new)
- `src/features/leases/components/forms/LeasePartiesForm.vue` (new)

**Tasks**:
- Create multi-step form for lease creation
- Steps: Basic Info, Terms, Parties
- Form validation
- Property/unit/renter selection
- Save draft functionality
- Submit and create lease

**LeaseCreateView Structure** (simplified for brevity):

```vue
<template>
  <div class="lease-create-view">
    <h1 class="text-2xl font-bold text-gray-900 mb-6">{{ $t('leases.createNew') }}</h1>

    <!-- Progress Steps -->
    <div class="mb-8">
      <ProgressSteps :steps="steps" :current-step="currentStep" />
    </div>

    <!-- Form Steps -->
    <div class="card p-6">
      <LeaseBasicInfoForm
        v-if="currentStep === 1"
        v-model="formData"
        @next="nextStep"
      />
      <LeaseTermsForm
        v-if="currentStep === 2"
        v-model="formData"
        @back="prevStep"
        @next="nextStep"
      />
      <LeasePartiesForm
        v-if="currentStep === 3"
        v-model="formData"
        @back="prevStep"
        @submit="createLease"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useLease } from '@/features/leases/composables/useLease'
import type { CreateLeaseRequest } from '@/types/lease'

const { createLease: submitLease } = useLease()

const currentStep = ref(1)
const steps = [
  { id: 1, name: 'Basic Info' },
  { id: 2, name: 'Terms' },
  { id: 3, name: 'Parties' }
]

const formData = ref<CreateLeaseRequest>({
  // Initial form data
})

const nextStep = () => {
  currentStep.value++
}

const prevStep = () => {
  currentStep.value--
}

const createLease = async () => {
  await submitLease(formData.value)
}
</script>
```

**Acceptance Criteria**:
- [ ] Multi-step form functional
- [ ] Form validation on each step
- [ ] Property/unit/renter selection dropdowns
- [ ] Save draft functionality
- [ ] Successful lease creation
- [ ] Error handling

**Testing**:
- Unit tests for form components
- E2E tests: `tests/e2e/leases/lease-create.spec.ts`
- Test form validation
- Test lease creation flow

---

## Phase 4: Contextual Integration

**Duration**: 2 days
**Goal**: Enhance property and renter views with lease information

### 4.1 Enhance PropertyUnitsTab

**Files**:
- `src/features/properties/components/tabs/PropertyUnitsTab.vue` (modify)

**Tasks**:
- Add lease information to unit cards
- Show current lease status badge
- Display renter name if occupied
- Add "View Lease" button
- Show rent amount
- Highlight expiring leases

**Enhancement**:

```vue
<!-- Add to unit card in PropertyUnitsTab.vue -->
<div class="unit-card">
  <!-- Existing unit info -->

  <!-- NEW: Lease Information -->
  <div v-if="unit.currentLeaseId" class="mt-3 pt-3 border-t border-gray-200">
    <div class="flex items-center justify-between mb-2">
      <div class="flex items-center">
        <LeaseStatusBadge :status="unit.leaseStatus" class="mr-2" />
        <span class="text-sm text-gray-600">{{ formatCurrency(unit.rentAmount) }}/mo</span>
      </div>
    </div>
    <p class="text-sm text-gray-700">
      <UserIcon class="h-4 w-4 inline mr-1" />
      {{ unit.renterName }}
    </p>
    <button
      @click="viewLease(unit.currentLeaseId)"
      class="mt-2 text-sm text-primary-600 hover:text-primary-700"
    >
      {{ $t('leases.navigation.viewFullDetails') }} →
    </button>
  </div>
  <div v-else class="mt-3 pt-3 border-t border-gray-200">
    <p class="text-sm text-gray-500">{{ $t('properties.units.vacant') }}</p>
    <button
      @click="createLeaseForUnit(unit)"
      class="mt-2 text-sm text-primary-600 hover:text-primary-700"
    >
      {{ $t('leases.createNew') }} →
    </button>
  </div>
</div>
```

**Acceptance Criteria**:
- [ ] Lease info displayed on unit cards
- [ ] Status badge shows lease status
- [ ] Renter name and rent amount visible
- [ ] "View Lease" button functional
- [ ] Vacant units show "Create Lease" option
- [ ] Expiring leases highlighted

**Testing**:
- Unit tests for updated PropertyUnitsTab
- E2E tests: Property detail → Units tab → View lease

---

### 4.2 Enhance PropertyRentersTab

**Files**:
- `src/features/properties/components/tabs/PropertyRentersTab.vue` (modify or create)

**Tasks**:
- Create or enhance renters tab
- Show all renters with leases on property
- Display lease info for each renter
- Group by active/past leases
- Navigation to lease and renter detail

**Enhancement** (if tab doesn't exist, create it):

```vue
<template>
  <div class="property-renters-tab">
    <!-- Active Leases -->
    <div class="mb-6">
      <h3 class="text-lg font-semibold text-gray-900 mb-4">
        {{ $t('leases.statistics.active') }} ({{ activeLeases.length }})
      </h3>
      <div class="space-y-4">
        <div
          v-for="lease in activeLeases"
          :key="lease.id"
          class="card p-4"
        >
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <div class="flex items-center mb-2">
                <h4 class="text-base font-semibold text-gray-900 mr-2">{{ lease.renterName }}</h4>
                <LeaseStatusBadge :status="lease.status" />
              </div>
              <p v-if="lease.unitNumber" class="text-sm text-gray-600 mb-1">
                {{ $t('properties.units.unitNumber') }}: {{ lease.unitNumber }}
              </p>
              <p class="text-sm text-gray-700 mb-1">
                💰 {{ formatCurrency(lease.rentAmount) }}/month
              </p>
              <p class="text-sm text-gray-600">
                📅 {{ formatDate(lease.startDate) }} - {{ formatDate(lease.endDate) }}
              </p>
            </div>
            <div class="flex flex-col space-y-2">
              <button
                @click="viewLease(lease.id)"
                class="btn-sm btn-outline"
              >
                {{ $t('leases.navigation.viewFullDetails') }}
              </button>
              <button
                @click="viewRenter(lease.renterId)"
                class="btn-sm btn-outline"
              >
                {{ $t('leases.navigation.viewRenter') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Past Leases -->
    <div v-if="pastLeases.length > 0">
      <h3 class="text-lg font-semibold text-gray-900 mb-4">
        {{ $t('leases.history') }} ({{ pastLeases.length }})
      </h3>
      <div class="space-y-4">
        <!-- Similar structure for past leases -->
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useLeaseStore } from '@/stores/leaseStore'
import { useLeaseNavigation } from '@/features/leases/composables/useLeaseNavigation'
import { storeToRefs } from 'pinia'

const props = defineProps<{
  propertyId: string
}>()

const leaseStore = useLeaseStore()
const { navigateToLease, navigateToRenter } = useLeaseNavigation()
const { leases, isLoading } = storeToRefs(leaseStore)

const activeLeases = computed(() =>
  leases.value.filter(l => l.propertyId === props.propertyId && l.status === 'active')
)

const pastLeases = computed(() =>
  leases.value.filter(l => l.propertyId === props.propertyId && ['expired', 'terminated'].includes(l.status))
)

onMounted(async () => {
  await leaseStore.fetchLeases({ propertyId: props.propertyId })
})

const viewLease = (leaseId: string) => {
  navigateToLease(leaseId)
}

const viewRenter = (renterId: string) => {
  navigateToRenter({ renterId } as any)
}

const formatCurrency = (amount: number) => {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'XOF' }).format(amount)
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}
</script>
```

**Acceptance Criteria**:
- [ ] Tab shows all leases for property
- [ ] Grouped by active/past
- [ ] Lease and renter info displayed
- [ ] Navigation buttons functional
- [ ] Loading state during fetch

**Testing**:
- Unit tests for PropertyRentersTab
- E2E tests: Property detail → Renters tab → View lease/renter

---

### 4.3 Enhance RenterDetailView

**Files**:
- `src/features/renters/views/RenterDetailView.vue` (modify)
- `src/features/renters/components/RenterLeaseSection.vue` (new)

**Tasks**:
- Add lease section to renter detail view
- Show current active lease
- Show lease history
- Navigation to lease detail
- Show property and unit info

**Enhancement**:

```vue
<!-- Add to RenterDetailView.vue -->
<template>
  <div class="renter-detail-view">
    <!-- Existing renter info -->

    <!-- NEW: Lease Section -->
    <div class="mt-6">
      <RenterLeaseSection :renter-id="renterId" />
    </div>
  </div>
</template>

<script setup lang="ts">
import RenterLeaseSection from '@/features/renters/components/RenterLeaseSection.vue'
</script>
```

**RenterLeaseSection Component**:

```vue
<template>
  <div class="card p-6">
    <h3 class="text-lg font-semibold text-gray-900 mb-4">{{ $t('leases.title') }}</h3>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex justify-center py-8">
      <LoadingSpinner />
    </div>

    <!-- Current Lease -->
    <div v-else-if="currentLease" class="mb-6">
      <h4 class="text-sm font-medium text-gray-700 mb-3">{{ $t('leases.currentLease') }}</h4>
      <div class="border border-gray-200 rounded-lg p-4 bg-green-50">
        <div class="flex items-start justify-between">
          <div class="flex-1">
            <div class="flex items-center mb-2">
              <LeaseStatusBadge :status="currentLease.status" class="mr-2" />
              <span class="text-sm font-semibold text-gray-900">{{ currentLease.propertyName }}</span>
            </div>
            <p v-if="currentLease.unitNumber" class="text-sm text-gray-700 mb-1">
              {{ $t('properties.units.unitNumber') }}: {{ currentLease.unitNumber }}
            </p>
            <p class="text-sm text-gray-700 mb-1">
              💰 {{ formatCurrency(currentLease.rentAmount) }}/month
            </p>
            <p class="text-sm text-gray-600">
              📅 {{ formatDate(currentLease.startDate) }} - {{ formatDate(currentLease.endDate) }}
            </p>
          </div>
          <div class="flex flex-col space-y-2">
            <button
              @click="viewLease(currentLease.id)"
              class="btn-sm btn-primary"
            >
              {{ $t('leases.navigation.viewFullDetails') }}
            </button>
            <button
              @click="viewProperty(currentLease.propertyId)"
              class="btn-sm btn-outline"
            >
              {{ $t('leases.navigation.viewProperty') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Lease History -->
    <div v-if="pastLeases.length > 0">
      <h4 class="text-sm font-medium text-gray-700 mb-3">
        {{ $t('leases.history') }} ({{ pastLeases.length }})
      </h4>
      <div class="space-y-2">
        <div
          v-for="lease in pastLeases"
          :key="lease.id"
          class="border border-gray-200 rounded-lg p-3"
        >
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <p class="text-sm font-medium text-gray-900">{{ lease.propertyName }}</p>
              <p class="text-xs text-gray-600">
                {{ formatDate(lease.startDate) }} - {{ formatDate(lease.endDate) }}
              </p>
              <LeaseStatusBadge :status="lease.status" class="mt-1" />
            </div>
            <button
              @click="viewLease(lease.id)"
              class="btn-sm btn-outline text-xs"
            >
              {{ $t('common.view') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-if="!currentLease && pastLeases.length === 0 && !isLoading" class="text-center py-8">
      <p class="text-gray-600">{{ $t('leases.noLeases') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useLeaseStore } from '@/stores/leaseStore'
import { useLeaseNavigation } from '@/features/leases/composables/useLeaseNavigation'
import { storeToRefs } from 'pinia'
import LeaseStatusBadge from '@/features/leases/components/LeaseStatusBadge.vue'

const props = defineProps<{
  renterId: string
}>()

const leaseStore = useLeaseStore()
const { navigateToLease, navigateToProperty } = useLeaseNavigation()
const { leases, isLoading } = storeToRefs(leaseStore)

const currentLease = computed(() =>
  leases.value.find(l => l.renterId === props.renterId && l.status === 'active')
)

const pastLeases = computed(() =>
  leases.value.filter(l => l.renterId === props.renterId && ['expired', 'terminated'].includes(l.status))
)

onMounted(async () => {
  await leaseStore.fetchLeases({ renterId: props.renterId })
})

const viewLease = (leaseId: string) => {
  navigateToLease(leaseId)
}

const viewProperty = (propertyId: string) => {
  navigateToProperty({ propertyId } as any)
}

const formatCurrency = (amount: number) => {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'XOF' }).format(amount)
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}
</script>
```

**Acceptance Criteria**:
- [ ] Lease section displays current lease
- [ ] Lease history shown
- [ ] Navigation to lease and property works
- [ ] Empty state when no leases
- [ ] Loading state during fetch

**Testing**:
- Unit tests for RenterLeaseSection
- E2E tests: Renter detail → View lease → Navigate to property

---

## Phase 5: Navigation & Polish

**Duration**: 2 days
**Goal**: Final navigation polish, testing, and optimization

### 5.1 Routes Configuration

**Files**:
- `src/router/index.ts` (modify)

**Tasks**:
- Add lease routes
- Configure route guards
- Set up meta fields for permissions and UI profiles

**Route Configuration**:

```typescript
// Add to router/index.ts
{
  path: '/agency/leases',
  name: 'agency-leases',
  component: () => import('@/features/leases/views/LeaseListView.vue'),
  meta: {
    title: 'Lease Management',
    requiresAuth: true,
    uiProfile: 'AGENCY_DASHBOARD',
    permission: 'leases:read'
  }
},
{
  path: '/agency/leases/:id',
  name: 'lease-detail',
  component: () => import('@/features/leases/views/LeaseDetailView.vue'),
  meta: {
    title: 'Lease Details',
    requiresAuth: true,
    permission: 'leases:read'
  }
},
{
  path: '/agency/leases/create',
  name: 'lease-create',
  component: () => import('@/features/leases/views/LeaseCreateView.vue'),
  meta: {
    title: 'Create Lease',
    requiresAuth: true,
    uiProfile: 'AGENCY_DASHBOARD',
    permission: 'leases:write'
  }
}
```

**Acceptance Criteria**:
- [ ] All lease routes configured
- [ ] Route guards applied
- [ ] Meta fields correct
- [ ] Deep linking works

**Testing**:
- Manual navigation testing
- E2E tests for route guards

---

### 5.2 Navigation Menu

**Files**:
- `src/locales/enhanced/en/navigation.json` (modify)
- `src/locales/enhanced/fr/navigation.json` (modify)

**Tasks**:
- Add "Leases" navigation item to agency dashboard menu
- Update i18n navigation keys
- Ensure proper permission guards

**Navigation Entry**:

```json
// en/navigation.json
{
  "agency": {
    "dashboard": "Dashboard",
    "properties": "Properties",
    "leases": "Leases",  // NEW
    "renters": "Renters",
    "financial": "Financial",
    "operations": "Operations"
  }
}

// fr/navigation.json
{
  "agency": {
    "dashboard": "Tableau de bord",
    "properties": "Propriétés",
    "leases": "Baux",  // NEW
    "renters": "Locataires",
    "financial": "Finances",
    "operations": "Opérations"
  }
}
```

**Acceptance Criteria**:
- [ ] Leases menu item visible in agency dashboard
- [ ] Both EN and FR translations
- [ ] Navigation functional
- [ ] Active state highlighting works

---

### 5.3 Performance Optimization

**Files**:
- Various components

**Tasks**:
- Implement lazy loading for components
- Add pagination/infinite scroll for large lists
- Optimize API calls with caching
- Memoize computed properties
- Debounce search inputs

**Optimizations**:

```typescript
// Lazy load lease components
const LeaseListView = defineAsyncComponent(() =>
  import('@/features/leases/views/LeaseListView.vue')
)

// Cache lease list for 5 minutes
const { data: leases, isLoading } = useQuery({
  queryKey: ['leases', filters],
  queryFn: () => leaseApi.getLeases(filters),
  staleTime: 5 * 60 * 1000
})

// Debounce search input
const debouncedSearch = useDebounceFn((value: string) => {
  filters.value.search = value
  applyFilters()
}, 300)
```

**Acceptance Criteria**:
- [ ] Components lazy loaded
- [ ] API responses cached
- [ ] Search input debounced
- [ ] No unnecessary re-renders
- [ ] Performance metrics meet targets (<3s dashboard load)

**Testing**:
- Performance testing with Lighthouse
- Network tab analysis for API calls

---

### 5.4 Accessibility Audit

**Files**:
- All lease components

**Tasks**:
- Audit all components for WCAG 2.1 AA compliance
- Add missing ARIA labels
- Ensure keyboard navigation
- Test with screen reader
- Verify color contrast
- Add focus indicators

**Accessibility Checklist**:
- [ ] All interactive elements keyboard accessible
- [ ] ARIA labels for icon buttons
- [ ] Focus indicators visible
- [ ] Color contrast meets 4.5:1 ratio
- [ ] Screen reader announcements for dynamic content
- [ ] Skip links for long lists
- [ ] Form labels properly associated

**Testing**:
- Automated: `@axe-core/playwright` in E2E tests
- Manual: Screen reader testing (NVDA/JAWS)
- Keyboard navigation testing

---

### 5.5 Responsive Design Polish

**Files**:
- All lease components

**Tasks**:
- Test at all breakpoints (mobile, tablet, desktop)
- Optimize for touch interactions
- Ensure readable font sizes on mobile
- Stack layouts appropriately
- Test on actual devices

**Breakpoints**:
- Mobile: < 768px
- Tablet: 768px - 1024px
- Desktop: > 1024px

**Acceptance Criteria**:
- [ ] All components responsive
- [ ] Touch-friendly targets (min 44x44px)
- [ ] Readable text on mobile (min 16px)
- [ ] No horizontal scrolling
- [ ] Tested on iOS and Android

**Testing**:
- Browser DevTools responsive mode
- Actual device testing
- E2E tests at various viewports

---

## Testing Strategy

### Unit Tests (Vitest)

**Coverage Target**: 80%

**Test Files**:
- `src/stores/__tests__/leaseStore.spec.ts`
- `src/features/leases/composables/__tests__/useLease.spec.ts`
- `src/features/leases/composables/__tests__/useLeaseNavigation.spec.ts`
- `src/features/leases/components/__tests__/LeaseCard.spec.ts`
- `src/features/leases/components/__tests__/LeaseTable.spec.ts`
- `src/features/leases/components/__tests__/LeaseFilters.spec.ts`
- `src/features/dashboard/components/widgets/__tests__/LeaseOverviewWidget.spec.ts`
- `src/features/dashboard/components/widgets/__tests__/ExpiringLeasesWidget.spec.ts`

**Test Scenarios**:
- Store actions (fetch, create, update, delete)
- Composable methods
- Component rendering with various props
- Event emissions
- Computed properties
- Error handling

**Run Command**:
```bash
npm run test:unit
```

---

### E2E Tests (Playwright)

**Coverage**: All critical user journeys

**Test Files**:
- `tests/e2e/leases/lease-list.spec.ts`
- `tests/e2e/leases/lease-detail.spec.ts`
- `tests/e2e/leases/lease-create.spec.ts`
- `tests/e2e/leases/lease-navigation.spec.ts`
- `tests/e2e/profiles/agency-dashboard.spec.ts` (update)
- `tests/e2e/properties/property-detail.spec.ts` (update)
- `tests/e2e/renters/renter-detail.spec.ts` (update)

**Test Scenarios**:

1. **Dashboard Widgets**
   - [ ] Lease overview widget displays statistics
   - [ ] Expiring leases widget shows leases
   - [ ] Click "View All Leases" navigates to list
   - [ ] Click "Renew" on expiring lease navigates to detail

2. **Lease List**
   - [ ] List displays leases in table and card view
   - [ ] Filters work correctly (status, type, property)
   - [ ] Pagination works
   - [ ] Search functionality
   - [ ] Click "View" navigates to detail
   - [ ] Empty state when no leases

3. **Lease Detail**
   - [ ] Detail view displays all lease information
   - [ ] Tabs switch correctly
   - [ ] Navigation breadcrumb works
   - [ ] Navigate to property
   - [ ] Navigate to unit (in property detail)
   - [ ] Navigate to renter
   - [ ] Back button returns to list

4. **Lease Create**
   - [ ] Multi-step form progresses
   - [ ] Form validation works
   - [ ] Lease created successfully
   - [ ] Redirects to detail view after creation

5. **Property Integration**
   - [ ] Property detail shows units with lease info
   - [ ] Click "View Lease" from unit card navigates to lease detail
   - [ ] Renters tab shows all leases for property
   - [ ] Navigate to renter from lease

6. **Renter Integration**
   - [ ] Renter detail shows current lease
   - [ ] Renter detail shows lease history
   - [ ] Click "View Lease" navigates to lease detail
   - [ ] Navigate to property from lease

7. **Navigation Flow**
   - [ ] Renter → Lease → Property → Unit → back to Lease
   - [ ] Property → Unit → Lease → Renter → back to Lease
   - [ ] Dashboard → Expiring Lease → Renter → Property

**Run Commands**:
```bash
# All E2E tests
npm run test:e2e

# Specific test file
npx playwright test tests/e2e/leases/lease-list.spec.ts

# UI mode for debugging
npm run test:e2e:ui
```

---

### Accessibility Tests

**Tool**: @axe-core/playwright

**Test Coverage**:
- All lease views (list, detail, create)
- Dashboard widgets
- Property and renter integrations

**Example**:
```typescript
import { test, expect } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'

test('Lease list view is accessible', async ({ page }) => {
  await page.goto('/agency/leases')
  const accessibilityScanResults = await new AxeBuilder({ page }).analyze()
  expect(accessibilityScanResults.violations).toEqual([])
})
```

---

## Rollout Plan

### Phase 1: Internal Testing (Day 1)
- Deploy to staging environment
- Internal QA testing
- Bug fixes

### Phase 2: Beta Testing (Days 2-3)
- Release to selected beta users (agency managers)
- Gather feedback
- Monitor performance metrics

### Phase 3: Production Rollout (Days 4-5)
- Deploy to production
- Monitor error rates and performance
- Provide user training/documentation

### Phase 4: Post-Launch (Ongoing)
- Monitor user adoption
- Gather feedback for improvements
- Plan future enhancements

---

## Success Metrics

### Technical Metrics
- [ ] Unit test coverage > 80%
- [ ] E2E test pass rate > 95%
- [ ] Zero critical accessibility violations
- [ ] Dashboard load time < 3s
- [ ] Lease list load time < 2s
- [ ] Zero console errors in production

### User Metrics
- [ ] User adoption rate > 80% (agency dashboard users)
- [ ] Lease renewal rate improvement
- [ ] Reduced support tickets related to lease management
- [ ] Positive user feedback (survey score > 4/5)

### Business Metrics
- [ ] Time to create lease reduced by 50%
- [ ] Time to find lease information reduced by 70%
- [ ] Improved visibility into expiring leases
- [ ] Reduced lease renewal delays

---

## Dependencies

### External
- Backend APIs functional (`/api/v1/rental/leases/*`)
- Property, unit, and renter APIs available
- Authentication and authorization working

### Internal
- Existing composables: `useUserContext`, `useRolePermissions`, `useToast`
- Existing components: Pagination, LoadingSpinner, Badge
- i18n infrastructure
- Tailwind CSS setup

---

## Risks and Mitigations

### Risk 1: API Response Mismatches
**Mitigation**: Verify API responses early, add transformation layer in services

### Risk 2: Performance Issues with Large Lease Lists
**Mitigation**: Implement pagination, virtual scrolling if needed, caching

### Risk 3: Accessibility Gaps
**Mitigation**: Accessibility audit at each phase, automated testing

### Risk 4: Cross-Browser Compatibility
**Mitigation**: Test on Chrome, Firefox, Safari, Edge

### Risk 5: Mobile Responsiveness
**Mitigation**: Mobile-first design, test on actual devices

---

## Future Enhancements

Beyond the initial implementation, consider:

1. **Lease Templates**: Reusable templates for common lease types
2. **E-Signatures**: Integrated electronic signature workflow
3. **Automated Renewals**: Auto-renewal processing based on terms
4. **Rent Escalation**: Automatic rent increase calculations
5. **Lease Comparison**: Side-by-side lease comparison tool
6. **Advanced Analytics**: Lease metrics dashboard with charts
7. **Calendar View**: Visual timeline of lease start/end dates
8. **Bulk Operations**: Bulk renewal, bulk termination
9. **Export**: Export lease data to CSV/Excel
10. **Notifications**: Automated email reminders for expiring leases

---

## Conclusion

This implementation plan provides a comprehensive roadmap for implementing the Hybrid Dashboard Widgets approach for lease management. By following the phased approach, we ensure incremental delivery, thorough testing, and a high-quality user experience.

The plan prioritizes:
- **User experience**: Intuitive navigation and contextual information
- **Performance**: Optimized loading times and responsive interactions
- **Accessibility**: WCAG 2.1 AA compliance throughout
- **Maintainability**: Clean code structure and comprehensive testing

**Estimated Total Duration**: 10 days
**Team Size**: 1-2 frontend developers
**Next Steps**: Review and approve plan, begin Phase 1 implementation

---

**Document Version**: 1.0
**Last Updated**: January 13, 2026
**Author**: Claude Code
