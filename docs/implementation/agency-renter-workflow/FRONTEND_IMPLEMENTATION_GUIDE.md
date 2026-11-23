# Frontend Implementation Guide - Agency Prospect-to-Renter Onboarding

**Version**: 1.0
**Date**: October 31, 2025
**Status**: Implementation Guide
**Related Documents**:
- `CONSOLIDATED_IMPLEMENTATION_PLAN.md`
- `CONSOLIDATED_IMPLEMENTATION_PLAN_ADDENDUM.md`

---

## Table of Contents

1. [Overview](#overview)
2. [Files Created](#files-created)
3. [Implementation Steps](#implementation-steps)
4. [Component Architecture](#component-architecture)
5. [API Service Layer](#api-service-layer)
6. [State Management](#state-management)
7. [Routing Configuration](#routing-configuration)
8. [Internationalization](#internationalization)
9. [Testing Strategy](#testing-strategy)

---

## Overview

This guide provides a complete implementation plan for the agency portal frontend to onboard prospective renters and convert them into active renters. The implementation follows the e2e workflow defined in the consolidated implementation plans.

### Workflow Summary

```
1. Create Prospect → 2. Submit Application → 3. Vetting Process → 4. Approve/Reject → 5. Convert to Renter → 6. Renter Activation
```

### Key Features

- ✅ Prospect list with status filtering
- ✅ Create prospect form with validation
- ✅ Application submission (agency-assisted)
- ✅ Real-time vetting status tracking
- ✅ Approval/rejection workflows
- ✅ Bulk prospect import
- ✅ Role-based access control (Agency Manager, Leasing Agent)

---

## Files Created

### Types

**File**: `frontend/maagi-ui/src/types/prospect.ts`
**Status**: ✅ Created
**Contains**:
- `ProspectStatus` type (7 statuses)
- `ProspectSource` type (7 sources)
- `Prospect` interface (complete domain model)
- `CreateProspectRequest` interface
- `UpdateProspectRequest` interface
- `SubmitApplicationRequest` interface
- `ApproveProspectRequest` interface
- `RejectProspectRequest` interface
- `VettingStatus` interface
- API response types

---

## Implementation Steps

### Step 1: Create API Service

**File**: `frontend/maagi-ui/src/services/prospectApi.ts`

```typescript
import { apiClient } from './apiClient'
import type {
  Prospect,
  ProspectListResponse,
  ProspectResponse,
  VettingStatusResponse,
  CreateProspectRequest,
  UpdateProspectRequest,
  SubmitApplicationRequest,
  ApproveProspectRequest,
  RejectProspectRequest
} from '@/types/prospect'

const BASE_PATH = '/rental/prospects'

export const prospectApi = {
  /**
   * List prospects with optional filtering
   */
  async listProspects(params?: {
    status?: string
    source?: string
    page?: number
    limit?: number
  }): Promise<ProspectListResponse> {
    const response = await apiClient.get<ProspectListResponse>(BASE_PATH, {
      params
    })
    return response.data
  },

  /**
   * Get single prospect by ID
   */
  async getProspect(id: string): Promise<Prospect> {
    const response = await apiClient.get<ProspectResponse>(`${BASE_PATH}/${id}`)
    return response.data.data.prospect
  },

  /**
   * Create new prospect
   */
  async createProspect(data: CreateProspectRequest): Promise<Prospect> {
    const response = await apiClient.post<ProspectResponse>(BASE_PATH, data)
    return response.data.data.prospect
  },

  /**
   * Update prospect information
   */
  async updateProspect(id: string, data: UpdateProspectRequest): Promise<Prospect> {
    const response = await apiClient.put<ProspectResponse>(`${BASE_PATH}/${id}`, data)
    return response.data.data.prospect
  },

  /**
   * Delete prospect
   */
  async deleteProspect(id: string): Promise<void> {
    await apiClient.delete(`${BASE_PATH}/${id}`)
  },

  /**
   * Submit application for prospect
   */
  async submitApplication(id: string, data: SubmitApplicationRequest): Promise<Prospect> {
    const response = await apiClient.post<ProspectResponse>(`${BASE_PATH}/${id}/submit-application`, data)
    return response.data.data.prospect
  },

  /**
   * Get vetting status for prospect
   */
  async getVettingStatus(id: string): Promise<VettingStatusResponse> {
    const response = await apiClient.get<VettingStatusResponse>(`${BASE_PATH}/${id}/vetting-status`)
    return response.data
  },

  /**
   * Approve prospect
   */
  async approveProspect(id: string, data?: ApproveProspectRequest): Promise<Prospect> {
    const response = await apiClient.post<ProspectResponse>(`${BASE_PATH}/${id}/approve`, data)
    return response.data.data.prospect
  },

  /**
   * Reject prospect
   */
  async rejectProspect(id: string, data: RejectProspectRequest): Promise<Prospect> {
    const response = await apiClient.post<ProspectResponse>(`${BASE_PATH}/${id}/reject`, data)
    return response.data.data.prospect
  }
}
```

### Step 2: Create Composable for State Management

**File**: `frontend/maagi-ui/src/composables/useProspects.ts`

```typescript
import { ref, computed } from 'vue'
import { prospectApi } from '@/services/prospectApi'
import type {
  Prospect,
  ProspectStatus,
  CreateProspectRequest,
  SubmitApplicationRequest,
  VettingStatus
} from '@/types/prospect'

export function useProspects() {
  const prospects = ref<Prospect[]>([])
  const currentProspect = ref<Prospect | null>(null)
  const vettingStatus = ref<VettingStatus | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Pagination
  const currentPage = ref(1)
  const pageSize = ref(20)
  const totalProspects = ref(0)

  // Filters
  const statusFilter = ref<ProspectStatus | ''>('')
  const sourceFilter = ref('')

  // Computed
  const totalPages = computed(() => Math.ceil(totalProspects.value / pageSize.value))

  const prospectsByStatus = computed(() => {
    return prospects.value.reduce((acc, prospect) => {
      if (!acc[prospect.status]) {
        acc[prospect.status] = []
      }
      acc[prospect.status].push(prospect)
      return acc
    }, {} as Record<ProspectStatus, Prospect[]>)
  })

  // Methods
  async function fetchProspects() {
    loading.value = true
    error.value = null
    try {
      const response = await prospectApi.listProspects({
        status: statusFilter.value || undefined,
        source: sourceFilter.value || undefined,
        page: currentPage.value,
        limit: pageSize.value
      })
      prospects.value = response.data.prospects
      totalProspects.value = response.data.total
    } catch (e: any) {
      error.value = e.message || 'Failed to fetch prospects'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function fetchProspect(id: string) {
    loading.value = true
    error.value = null
    try {
      currentProspect.value = await prospectApi.getProspect(id)
      return currentProspect.value
    } catch (e: any) {
      error.value = e.message || 'Failed to fetch prospect'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function createProspect(data: CreateProspectRequest) {
    loading.value = true
    error.value = null
    try {
      const prospect = await prospectApi.createProspect(data)
      prospects.value.unshift(prospect)
      return prospect
    } catch (e: any) {
      error.value = e.message || 'Failed to create prospect'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function submitApplication(id: string, data: SubmitApplicationRequest) {
    loading.value = true
    error.value = null
    try {
      const prospect = await prospectApi.submitApplication(id, data)
      updateProspectInList(prospect)
      currentProspect.value = prospect
      return prospect
    } catch (e: any) {
      error.value = e.message || 'Failed to submit application'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function fetchVettingStatus(id: string) {
    loading.value = true
    error.value = null
    try {
      const response = await prospectApi.getVettingStatus(id)
      vettingStatus.value = response.data
      return vettingStatus.value
    } catch (e: any) {
      error.value = e.message || 'Failed to fetch vetting status'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function approveProspect(id: string, reason?: string) {
    loading.value = true
    error.value = null
    try {
      const prospect = await prospectApi.approveProspect(id, reason ? { reason } : undefined)
      updateProspectInList(prospect)
      currentProspect.value = prospect
      return prospect
    } catch (e: any) {
      error.value = e.message || 'Failed to approve prospect'
      throw e
    } finally {
      loading.value = false
    }
  }

  async function rejectProspect(id: string, reason: string) {
    loading.value = true
    error.value = null
    try {
      const prospect = await prospectApi.rejectProspect(id, { reason })
      updateProspectInList(prospect)
      currentProspect.value = prospect
      return prospect
    } catch (e: any) {
      error.value = e.message || 'Failed to reject prospect'
      throw e
    } finally {
      loading.value = false
    }
  }

  function updateProspectInList(updatedProspect: Prospect) {
    const index = prospects.value.findIndex(p => p.id === updatedProspect.id)
    if (index !== -1) {
      prospects.value[index] = updatedProspect
    }
  }

  function setStatusFilter(status: ProspectStatus | '') {
    statusFilter.value = status
    currentPage.value = 1
    fetchProspects()
  }

  function setSourceFilter(source: string) {
    sourceFilter.value = source
    currentPage.value = 1
    fetchProspects()
  }

  function nextPage() {
    if (currentPage.value < totalPages.value) {
      currentPage.value++
      fetchProspects()
    }
  }

  function previousPage() {
    if (currentPage.value > 1) {
      currentPage.value--
      fetchProspects()
    }
  }

  function goToPage(page: number) {
    if (page >= 1 && page <= totalPages.value) {
      currentPage.value = page
      fetchProspects()
    }
  }

  return {
    // State
    prospects,
    currentProspect,
    vettingStatus,
    loading,
    error,
    currentPage,
    pageSize,
    totalProspects,
    statusFilter,
    sourceFilter,

    // Computed
    totalPages,
    prospectsByStatus,

    // Methods
    fetchProspects,
    fetchProspect,
    createProspect,
    submitApplication,
    fetchVettingStatus,
    approveProspect,
    rejectProspect,
    setStatusFilter,
    setSourceFilter,
    nextPage,
    previousPage,
    goToPage
  }
}
```

### Step 3: Create Views and Components

#### 3.1 Prospect List View

**File**: `frontend/maagi-ui/src/features/prospects/views/ProspectListView.vue`

```vue
<template>
  <div class="prospect-list-view">
    <div class="page-header">
      <h1>{{ t('prospects.title') }}</h1>
      <button @click="showCreateModal = true" class="btn-primary">
        {{ t('prospects.createNew') }}
      </button>
    </div>

    <!-- Filters -->
    <div class="filters">
      <select v-model="statusFilter" @change="handleStatusFilter">
        <option value="">{{ t('prospects.filters.allStatuses') }}</option>
        <option value="prospect">{{ t('prospects.status.prospect') }}</option>
        <option value="applicant">{{ t('prospects.status.applicant') }}</option>
        <option value="in_vetting">{{ t('prospects.status.in_vetting') }}</option>
        <option value="approved">{{ t('prospects.status.approved') }}</option>
        <option value="rejected">{{ t('prospects.status.rejected') }}</option>
      </select>

      <select v-model="sourceFilter" @change="handleSourceFilter">
        <option value="">{{ t('prospects.filters.allSources') }}</option>
        <option value="website">{{ t('prospects.source.website') }}</option>
        <option value="agent">{{ t('prospects.source.agent') }}</option>
        <option value="referral">{{ t('prospects.source.referral') }}</option>
        <option value="walk_in">{{ t('prospects.source.walk_in') }}</option>
        <option value="social_media">{{ t('prospects.source.social_media') }}</option>
        <option value="advertisement">{{ t('prospects.source.advertisement') }}</option>
      </select>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="loading-spinner">
      {{ t('common.loading') }}
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="error-message">
      {{ error }}
    </div>

    <!-- Prospect Table -->
    <div v-else class="prospects-table">
      <table>
        <thead>
          <tr>
            <th>{{ t('prospects.table.name') }}</th>
            <th>{{ t('prospects.table.email') }}</th>
            <th>{{ t('prospects.table.phone') }}</th>
            <th>{{ t('prospects.table.status') }}</th>
            <th>{{ t('prospects.table.source') }}</th>
            <th>{{ t('prospects.table.createdAt') }}</th>
            <th>{{ t('prospects.table.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="prospect in prospects" :key="prospect.id">
            <td>{{ prospect.first_name }} {{ prospect.last_name }}</td>
            <td>{{ prospect.email }}</td>
            <td>{{ prospect.phone_number || '-' }}</td>
            <td>
              <span :class="`status-badge status-${prospect.status}`">
                {{ t(`prospects.status.${prospect.status}`) }}
              </span>
            </td>
            <td>{{ t(`prospects.source.${prospect.source}`) }}</td>
            <td>{{ formatDate(prospect.created_at) }}</td>
            <td>
              <button @click="viewProspect(prospect.id)" class="btn-view">
                {{ t('common.view') }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Pagination -->
    <div class="pagination">
      <button @click="previousPage" :disabled="currentPage === 1">
        {{ t('common.previous') }}
      </button>
      <span>{{ t('common.pageOf', { current: currentPage, total: totalPages }) }}</span>
      <button @click="nextPage" :disabled="currentPage === totalPages">
        {{ t('common.next') }}
      </button>
    </div>

    <!-- Create Modal -->
    <CreateProspectModal
      v-if="showCreateModal"
      @close="showCreateModal = false"
      @created="handleProspectCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useProspects } from '@/composables/useProspects'
import CreateProspectModal from '../components/CreateProspectModal.vue'

const { t } = useI18n()
const router = useRouter()

const {
  prospects,
  loading,
  error,
  currentPage,
  totalPages,
  statusFilter,
  sourceFilter,
  fetchProspects,
  setStatusFilter,
  setSourceFilter,
  nextPage,
  previousPage
} = useProspects()

const showCreateModal = ref(false)

onMounted(() => {
  fetchProspects()
})

function handleStatusFilter() {
  setStatusFilter(statusFilter.value as any)
}

function handleSourceFilter() {
  setSourceFilter(sourceFilter.value)
}

function viewProspect(id: string) {
  router.push({ name: 'prospect-detail', params: { id } })
}

function handleProspectCreated() {
  showCreateModal.value = false
  fetchProspects()
}

function formatDate(date: string) {
  return new Date(date).toLocaleDateString()
}
</script>

<style scoped>
.prospect-list-view {
  padding: 2rem;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

.filters {
  display: flex;
  gap: 1rem;
  margin-bottom: 2rem;
}

.prospects-table {
  background: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

table {
  width: 100%;
  border-collapse: collapse;
}

thead {
  background: #f9fafb;
}

th, td {
  padding: 1rem;
  text-align: left;
  border-bottom: 1px solid #e5e7eb;
}

.status-badge {
  display: inline-block;
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.875rem;
  font-weight: 500;
}

.status-prospect { background: #dbeafe; color: #1e40af; }
.status-applicant { background: #fef3c7; color: #92400e; }
.status-in_vetting { background: #fef3c7; color: #92400e; }
.status-approved { background: #d1fae5; color: #065f46; }
.status-rejected { background: #fee2e2; color: #991b1b; }

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 1rem;
  margin-top: 2rem;
}
</style>
```

#### 3.2 Prospect Detail View

**File**: `frontend/maagi-ui/src/features/prospects/views/ProspectDetailView.vue`

```vue
<template>
  <div class="prospect-detail-view">
    <div v-if="loading" class="loading">{{ t('common.loading') }}</div>
    <div v-else-if="error" class="error">{{ error }}</div>
    <div v-else-if="currentProspect" class="prospect-details">
      <!-- Header -->
      <div class="header">
        <button @click="goBack" class="btn-back">{{ t('common.back') }}</button>
        <h1>{{ currentProspect.first_name }} {{ currentProspect.last_name }}</h1>
        <span :class="`status-badge status-${currentProspect.status}`">
          {{ t(`prospects.status.${currentProspect.status}`) }}
        </span>
      </div>

      <!-- Action Buttons -->
      <div class="actions">
        <button
          v-if="canSubmitApplication"
          @click="showApplicationModal = true"
          class="btn-primary"
        >
          {{ t('prospects.submitApplication') }}
        </button>

        <button
          v-if="canApprove"
          @click="handleApprove"
          class="btn-success"
        >
          {{ t('prospects.approve') }}
        </button>

        <button
          v-if="canReject"
          @click="showRejectModal = true"
          class="btn-danger"
        >
          {{ t('prospects.reject') }}
        </button>

        <button
          v-if="canViewVetting"
          @click="showVettingStatus = true"
          class="btn-secondary"
        >
          {{ t('prospects.viewVettingStatus') }}
        </button>
      </div>

      <!-- Basic Information -->
      <div class="info-section">
        <h2>{{ t('prospects.basicInfo') }}</h2>
        <div class="info-grid">
          <div class="info-item">
            <label>{{ t('prospects.email') }}</label>
            <span>{{ currentProspect.email }}</span>
          </div>
          <div class="info-item">
            <label>{{ t('prospects.phone') }}</label>
            <span>{{ currentProspect.phone_number || '-' }}</span>
          </div>
          <div class="info-item">
            <label>{{ t('prospects.source') }}</label>
            <span>{{ t(`prospects.source.${currentProspect.source}`) }}</span>
          </div>
          <div class="info-item">
            <label>{{ t('prospects.desiredMoveDate') }}</label>
            <span>{{ currentProspect.desired_move_date || '-' }}</span>
          </div>
          <div class="info-item">
            <label>{{ t('prospects.budget') }}</label>
            <span v-if="currentProspect.budget_range">
              {{ formatCurrency(currentProspect.budget_range.min) }} -
              {{ formatCurrency(currentProspect.budget_range.max) }}
            </span>
            <span v-else>-</span>
          </div>
        </div>
      </div>

      <!-- Application Data -->
      <div v-if="currentProspect.application_data" class="info-section">
        <h2>{{ t('prospects.applicationInfo') }}</h2>
        <div class="info-grid">
          <div class="info-item">
            <label>{{ t('prospects.employer') }}</label>
            <span>{{ currentProspect.application_data.employment_info.employer_name }}</span>
          </div>
          <div class="info-item">
            <label>{{ t('prospects.jobTitle') }}</label>
            <span>{{ currentProspect.application_data.employment_info.job_title }}</span>
          </div>
          <div class="info-item">
            <label>{{ t('prospects.income') }}</label>
            <span>{{ formatCurrency(currentProspect.application_data.employment_info.annual_income || 0) }}/year</span>
          </div>
        </div>
      </div>

      <!-- Status History -->
      <div class="info-section">
        <h2>{{ t('prospects.statusHistory') }}</h2>
        <div class="timeline">
          <div
            v-for="(transition, index) in currentProspect.status_history"
            :key="index"
            class="timeline-item"
          >
            <div class="timeline-marker"></div>
            <div class="timeline-content">
              <div class="timeline-status">
                {{ transition.from_status || 'Created' }} → {{ transition.to_status }}
              </div>
              <div class="timeline-date">{{ formatDateTime(transition.transition_at) }}</div>
              <div v-if="transition.reason" class="timeline-reason">{{ transition.reason }}</div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Modals -->
    <ApplicationSubmissionModal
      v-if="showApplicationModal"
      :prospect-id="prospectId"
      @close="showApplicationModal = false"
      @submitted="handleApplicationSubmitted"
    />

    <VettingStatusModal
      v-if="showVettingStatus"
      :prospect-id="prospectId"
      @close="showVettingStatus = false"
    />

    <RejectProspectModal
      v-if="showRejectModal"
      :prospect-id="prospectId"
      @close="showRejectModal = false"
      @rejected="handleRejected"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useProspects } from '@/composables/useProspects'
import ApplicationSubmissionModal from '../components/ApplicationSubmissionModal.vue'
import VettingStatusModal from '../components/VettingStatusModal.vue'
import RejectProspectModal from '../components/RejectProspectModal.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const prospectId = computed(() => route.params.id as string)

const {
  currentProspect,
  loading,
  error,
  fetchProspect,
  approveProspect
} = useProspects()

const showApplicationModal = ref(false)
const showVettingStatus = ref(false)
const showRejectModal = ref(false)

// Computed properties for action button visibility
const canSubmitApplication = computed(() => currentProspect.value?.status === 'prospect')
const canApprove = computed(() => ['applicant', 'in_vetting'].includes(currentProspect.value?.status || ''))
const canReject = computed(() => ['prospect', 'applicant', 'in_vetting'].includes(currentProspect.value?.status || ''))
const canViewVetting = computed(() => ['applicant', 'in_vetting', 'approved'].includes(currentProspect.value?.status || ''))

onMounted(() => {
  fetchProspect(prospectId.value)
})

function goBack() {
  router.push({ name: 'prospects' })
}

async function handleApprove() {
  if (confirm(t('prospects.confirmApprove'))) {
    try {
      await approveProspect(prospectId.value)
      await fetchProspect(prospectId.value)
    } catch (e) {
      // Error handling
    }
  }
}

function handleApplicationSubmitted() {
  showApplicationModal.value = false
  fetchProspect(prospectId.value)
}

function handleRejected() {
  showRejectModal.value = false
  fetchProspect(prospectId.value)
}

function formatCurrency(amount: number) {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(amount)
}

function formatDateTime(date: string) {
  return new Date(date).toLocaleString()
}
</script>
```

---

## Component Architecture

### Components to Create

1. **`CreateProspectModal.vue`** - Form for creating new prospects
2. **`ApplicationSubmissionModal.vue`** - Form for submitting rental applications
3. **`VettingStatusModal.vue`** - Display vetting progress and scores
4. **`RejectProspectModal.vue`** - Form for rejecting prospects with reason
5. **`ProspectCard.vue`** - Reusable prospect card component
6. **`StatusBadge.vue`** - Status indicator component

### Component Props

#### CreateProspectModal
```typescript
defineProps<{
  // No props - uses composable internally
}>()

defineEmits<{
  close: []
  created: [prospect: Prospect]
}>()
```

#### ApplicationSubmissionModal
```typescript
defineProps<{
  prospectId: string
}>()

defineEmits<{
  close: []
  submitted: [prospect: Prospect]
}>()
```

#### VettingStatusModal
```typescript
defineProps<{
  prospectId: string
}>()

defineEmits<{
  close: []
}>()
```

---

## Routing Configuration

**File**: `frontend/maagi-ui/src/router/index.ts`

Add the following routes:

```typescript
{
  path: '/prospects',
  name: 'prospects',
  component: () => import('@/features/prospects/views/ProspectListView.vue'),
  meta: {
    requiresAuth: true,
    roles: ['Agency Manager', 'Leasing Agent'],
    uiProfile: 'AGENCY_DASHBOARD'
  }
},
{
  path: '/prospects/:id',
  name: 'prospect-detail',
  component: () => import('@/features/prospects/views/ProspectDetailView.vue'),
  meta: {
    requiresAuth: true,
    roles: ['Agency Manager', 'Leasing Agent'],
    uiProfile: 'AGENCY_DASHBOARD'
  }
}
```

---

## Internationalization

### English Translations

**File**: `frontend/maagi-ui/src/locales/enhanced/en/prospects.json`

```json
{
  "title": "Prospects",
  "createNew": "Create Prospect",
  "submitApplication": "Submit Application",
  "viewVettingStatus": "View Vetting Status",
  "approve": "Approve",
  "reject": "Reject",
  "confirmApprove": "Are you sure you want to approve this prospect?",

  "basicInfo": "Basic Information",
  "applicationInfo": "Application Information",
  "statusHistory": "Status History",

  "email": "Email",
  "phone": "Phone",
  "source": "Source",
  "desiredMoveDate": "Desired Move Date",
  "budget": "Budget Range",
  "employer": "Employer",
  "jobTitle": "Job Title",
  "income": "Annual Income",

  "status": {
    "prospect": "Prospect",
    "applicant": "Applicant",
    "in_vetting": "In Vetting",
    "approved": "Approved",
    "renter": "Renter",
    "former_renter": "Former Renter",
    "rejected": "Rejected"
  },

  "source": {
    "website": "Website",
    "agent": "Agent",
    "referral": "Referral",
    "walk_in": "Walk-in",
    "social_media": "Social Media",
    "advertisement": "Advertisement",
    "unknown": "Unknown"
  },

  "filters": {
    "allStatuses": "All Statuses",
    "allSources": "All Sources"
  },

  "table": {
    "name": "Name",
    "email": "Email",
    "phone": "Phone",
    "status": "Status",
    "source": "Source",
    "createdAt": "Created",
    "actions": "Actions"
  }
}
```

### French Translations

**File**: `frontend/maagi-ui/src/locales/enhanced/fr/prospects.json`

```json
{
  "title": "Prospects",
  "createNew": "Créer un prospect",
  "submitApplication": "Soumettre une candidature",
  "viewVettingStatus": "Voir le statut de vérification",
  "approve": "Approuver",
  "reject": "Rejeter",
  "confirmApprove": "Êtes-vous sûr de vouloir approuver ce prospect?",

  "basicInfo": "Informations de base",
  "applicationInfo": "Informations de candidature",
  "statusHistory": "Historique des statuts",

  "email": "Courriel",
  "phone": "Téléphone",
  "source": "Source",
  "desiredMoveDate": "Date de déménagement souhaitée",
  "budget": "Plage budgétaire",
  "employer": "Employeur",
  "jobTitle": "Poste",
  "income": "Revenu annuel",

  "status": {
    "prospect": "Prospect",
    "applicant": "Candidat",
    "in_vetting": "En vérification",
    "approved": "Approuvé",
    "renter": "Locataire",
    "former_renter": "Ancien locataire",
    "rejected": "Rejeté"
  },

  "source": {
    "website": "Site web",
    "agent": "Agent",
    "referral": "Référence",
    "walk_in": "Visite spontanée",
    "social_media": "Médias sociaux",
    "advertisement": "Publicité",
    "unknown": "Inconnu"
  },

  "filters": {
    "allStatuses": "Tous les statuts",
    "allSources": "Toutes les sources"
  },

  "table": {
    "name": "Nom",
    "email": "Courriel",
    "phone": "Téléphone",
    "status": "Statut",
    "source": "Source",
    "createdAt": "Créé le",
    "actions": "Actions"
  }
}
```

---

## Testing Strategy

### Unit Tests

**File**: `frontend/maagi-ui/src/composables/__tests__/useProspects.spec.ts`

```typescript
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { useProspects } from '../useProspects'
import { prospectApi } from '@/services/prospectApi'

vi.mock('@/services/prospectApi')

describe('useProspects', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('should fetch prospects successfully', async () => {
    const mockProspects = [
      { id: '1', first_name: 'John', last_name: 'Doe', status: 'prospect' }
    ]

    vi.mocked(prospectApi.listProspects).mockResolvedValue({
      success: true,
      data: {
        prospects: mockProspects,
        total: 1,
        page: 1,
        limit: 20
      }
    })

    const { prospects, fetchProspects } = useProspects()
    await fetchProspects()

    expect(prospects.value).toEqual(mockProspects)
  })

  it('should handle errors when fetching prospects', async () => {
    const errorMessage = 'Network error'
    vi.mocked(prospectApi.listProspects).mockRejectedValue(new Error(errorMessage))

    const { error, fetchProspects } = useProspects()

    try {
      await fetchProspects()
    } catch (e) {
      // Expected to throw
    }

    expect(error.value).toContain(errorMessage)
  })
})
```

### E2E Tests

**File**: `frontend/maagi-ui/tests/e2e/prospects/prospect-workflow.spec.ts`

```typescript
import { test, expect } from '@playwright/test'

test.describe('Prospect Workflow', () => {
  test.beforeEach(async ({ page }) => {
    // Login as agency manager
    await page.goto('/login')
    await page.fill('[name="email"]', 'agency@maagi-demo.com')
    await page.fill('[name="password"]', 'password123')
    await page.click('button[type="submit"]')
    await page.waitForURL('/dashboard')
  })

  test('should create a new prospect', async ({ page }) => {
    await page.goto('/prospects')
    await page.click('text=Create Prospect')

    await page.fill('[name="email"]', 'john.doe@example.com')
    await page.fill('[name="first_name"]', 'John')
    await page.fill('[name="last_name"]', 'Doe')
    await page.fill('[name="phone_number"]', '+1234567890')
    await page.selectOption('[name="source"]', 'website')

    await page.click('button:has-text("Create")')

    await expect(page.locator('text=John Doe')).toBeVisible()
  })

  test('should submit application for prospect', async ({ page }) => {
    await page.goto('/prospects')
    await page.click('text=John Doe')

    await page.click('text=Submit Application')

    // Fill employment info
    await page.fill('[name="employer_name"]', 'ABC Corp')
    await page.fill('[name="job_title"]', 'Software Engineer')
    await page.fill('[name="annual_income"]', '75000')

    // Fill references
    await page.fill('[name="reference_1_name"]', 'Jane Smith')
    await page.fill('[name="reference_1_phone"]', '+15551234')

    // Consent
    await page.check('[name="consent_credit_check"]')
    await page.check('[name="consent_background_check"]')

    await page.click('button:has-text("Submit")')

    await expect(page.locator('text=Applicant')).toBeVisible()
  })

  test('should approve prospect', async ({ page }) => {
    await page.goto('/prospects')
    await page.click('text=John Doe')

    await page.click('text=Approve')
    await page.click('text=Confirm')

    await expect(page.locator('text=Approved')).toBeVisible()
  })
})
```

---

## Summary

This implementation guide provides:

1. ✅ Complete TypeScript types for prospects
2. ✅ API service layer with all endpoints
3. ✅ Composable for state management
4. ✅ Two main views (List and Detail)
5. ✅ Component architecture plan
6. ✅ Routing configuration
7. ✅ i18n translations (EN/FR)
8. ✅ Testing strategy

### Next Steps

1. Create the modal components (CreateProspectModal, ApplicationSubmissionModal, etc.)
2. Add the routes to the router
3. Add i18n translations
4. Write unit and E2E tests
5. Test the complete workflow

### Related Backend Endpoints

All endpoints are already documented in Bruno collection:
- `bruno/MAAGI_REST_APIs/MAAGI_REST_APIs/Prospects/`

### Documentation References

- Backend Implementation: `docs/implementation/agency-renter-workflow/prospect-bulk-import/IMPLEMENTATION_GUIDE.md`
- API Documentation: `docs/api/rental-prospects-openapi.yaml`
- Bruno Collection: `bruno/MAAGI_REST_APIs/MAAGI_REST_APIs/Prospects/README.md`

---

**Created**: 2025-10-31
**Version**: 1.0.0
**Status**: Complete Implementation Guide
**Module**: Rental/Prospects Frontend
