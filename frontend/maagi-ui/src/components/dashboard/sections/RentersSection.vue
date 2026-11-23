<template>
  <SmartRoleWrapper
    component="section"
    :adaptive-classes="true"
    :adaptive-props="true"
    performance-mode="optimized"
    :requires-ui-profiles="['AGENCY_DASHBOARD']"
  >
    <SmartSection
      variant="panel"
      size="xl"
      :loading="isLoading"
      :error="error"
      :performance-metrics="performanceMetrics"
      @retry="handleRetry"
    >
      <template #header>
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-purple-100 rounded-lg">
              <UsersIcon class="h-6 w-6 text-purple-600" />
            </div>
            <div>
              <h2 class="text-xl font-semibold text-gray-900">
                {{ t('renters.title') }}
              </h2>
              <p class="text-sm text-gray-500">
                {{ t('renters.subtitle') }}
              </p>
            </div>
          </div>

          <div class="flex items-center space-x-3">
            <!-- Lifecycle Stats -->
            <div class="hidden md:flex space-x-4 mr-4">
              <div class="text-center">
                <div class="text-lg font-semibold text-yellow-600">{{ lifecycleStats.screening }}</div>
                <div class="text-xs text-gray-500">{{ t('renters.lifecycle.screening') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-blue-600">{{ lifecycleStats.onboarding }}</div>
                <div class="text-xs text-gray-500">{{ t('renters.lifecycle.onboarding') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-green-600">{{ lifecycleStats.active }}</div>
                <div class="text-xs text-gray-500">{{ t('renters.lifecycle.active') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-orange-600">{{ lifecycleStats.offboarding }}</div>
                <div class="text-xs text-gray-500">{{ t('renters.lifecycle.offboarding') }}</div>
              </div>
            </div>

            <!-- Action Buttons -->
            <button
              @click="showNewApplicantModal = true"
              class="btn btn-primary flex items-center space-x-2"
            >
              <PlusIcon class="h-4 w-4" />
              <span>{{ t('renters.actions.newApplicant') }}</span>
            </button>

            <button
              @click="toggleViewMode"
              class="btn btn-outline flex items-center space-x-2"
            >
              <component :is="viewMode === 'board' ? ListBulletIcon : ViewBoardsIcon" class="h-4 w-4" />
              <span>{{ t('renters.actions.toggleView') }}</span>
            </button>
          </div>
        </div>
      </template>

      <!-- Lifecycle Navigation Tabs -->
      <div class="mb-6 border-b border-gray-200">
        <nav class="-mb-px flex space-x-8">
          <button
            v-for="stage in lifecycleStages"
            :key="stage.id"
            @click="activeStage = stage.id"
            :class="[
              'py-2 px-1 border-b-2 font-medium text-sm',
              activeStage === stage.id
                ? 'border-purple-500 text-purple-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            ]"
          >
            <div class="flex items-center space-x-2">
              <component :is="stage.icon" class="h-5 w-5" />
              <span>{{ t(stage.labelKey) }}</span>
              <SmartBadge
                v-if="stage.count > 0"
                :count="stage.count"
                :variant="stage.badgeVariant"
                size="sm"
              />
            </div>
          </button>
        </nav>
      </div>

      <!-- Search and Filters -->
      <div class="mb-6 space-y-4">
        <div class="flex flex-col lg:flex-row lg:items-center lg:justify-between space-y-4 lg:space-y-0">
          <!-- Search -->
          <div class="flex-1 max-w-md">
            <div class="relative">
              <MagnifyingGlassIcon class="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-gray-400" />
              <input
                v-model="searchQuery"
                type="text"
                :placeholder="t('renters.search.placeholder')"
                class="pl-10 pr-4 py-2 w-full border border-gray-300 rounded-lg focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                @input="debouncedSearch"
              />
            </div>
          </div>

          <!-- Stage-Specific Filters -->
          <div class="flex flex-wrap items-center space-x-3">
            <!-- Screening Filters -->
            <template v-if="activeStage === 'screening'">
              <select
                v-model="filters.application_status"
                class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                @change="applyFilters"
              >
                <option value="">{{ t('renters.filters.allStatuses') }}</option>
                <option value="submitted">{{ t('renters.application.submitted') }}</option>
                <option value="under_review">{{ t('renters.application.underReview') }}</option>
                <option value="background_check">{{ t('renters.application.backgroundCheck') }}</option>
                <option value="approved">{{ t('renters.application.approved') }}</option>
                <option value="rejected">{{ t('renters.application.rejected') }}</option>
              </select>

              <select
                v-model="filters.priority"
                class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                @change="applyFilters"
              >
                <option value="">{{ t('renters.filters.allPriorities') }}</option>
                <option value="high">{{ t('common.priority.high') }}</option>
                <option value="medium">{{ t('common.priority.medium') }}</option>
                <option value="low">{{ t('common.priority.low') }}</option>
              </select>
            </template>

            <!-- Active Renters Filters -->
            <template v-if="activeStage === 'active'">
              <select
                v-model="filters.payment_status"
                class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                @change="applyFilters"
              >
                <option value="">{{ t('renters.filters.allPaymentStatuses') }}</option>
                <option value="current">{{ t('renters.payment.current') }}</option>
                <option value="late">{{ t('renters.payment.late') }}</option>
                <option value="overdue">{{ t('renters.payment.overdue') }}</option>
              </select>

              <select
                v-model="filters.lease_status"
                class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-purple-500 focus:border-purple-500"
                @change="applyFilters"
              >
                <option value="">{{ t('renters.filters.allLeases') }}</option>
                <option value="active">{{ t('renters.lease.active') }}</option>
                <option value="expiring_soon">{{ t('renters.lease.expiringSoon') }}</option>
                <option value="month_to_month">{{ t('renters.lease.monthToMonth') }}</option>
              </select>
            </template>

            <!-- Quick Filter Tags -->
            <div class="flex space-x-2">
              <button
                @click="applyQuickFilter('urgent')"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  quickFilters.urgent
                    ? 'bg-red-100 text-red-800'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                ]"
              >
                {{ t('renters.quickFilters.urgent') }}
              </button>

              <button
                @click="applyQuickFilter('needs_attention')"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  quickFilters.needs_attention
                    ? 'bg-orange-100 text-orange-800'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                ]"
              >
                {{ t('renters.quickFilters.needsAttention') }}
              </button>

              <button
                @click="applyQuickFilter('recent')"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  quickFilters.recent
                    ? 'bg-blue-100 text-blue-800'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                ]"
              >
                {{ t('renters.quickFilters.recent') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Kanban Board View -->
      <div v-if="viewMode === 'board'" class="overflow-x-auto">
        <div class="flex space-x-6 pb-4" style="min-width: 1200px">
          <div
            v-for="stage in lifecycleStages"
            :key="stage.id"
            class="flex-1 min-w-80"
          >
            <div class="bg-gray-50 rounded-lg p-4">
              <!-- Board Column Header -->
              <div class="flex items-center justify-between mb-4">
                <div class="flex items-center space-x-2">
                  <component :is="stage.icon" class="h-5 w-5 text-gray-600" />
                  <h3 class="text-sm font-medium text-gray-900">{{ t(stage.labelKey) }}</h3>
                  <SmartBadge
                    :count="getRentersByStage(stage.id).length"
                    variant="neutral"
                    size="sm"
                  />
                </div>
              </div>

              <!-- Renter Cards -->
              <div class="space-y-3">
                <RenterKanbanCard
                  v-for="renter in getRentersByStage(stage.id)"
                  :key="renter.id"
                  :renter="renter"
                  :stage="stage.id"
                  @click="selectRenter(renter)"
                  @action="handleRenterAction"
                />
              </div>

              <!-- Add New Button (for screening stage) -->
              <button
                v-if="stage.id === 'screening'"
                @click="showNewApplicantModal = true"
                class="w-full mt-3 p-3 border-2 border-dashed border-gray-300 rounded-lg text-gray-400 hover:border-gray-400 hover:text-gray-500 transition-colors"
              >
                <PlusIcon class="h-5 w-5 mx-auto mb-1" />
                <span class="text-sm">{{ t('renters.actions.addApplicant') }}</span>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- List View -->
      <div v-else class="space-y-4">
        <div
          v-for="renter in paginatedRenters"
          :key="renter.id"
          class="bg-white border border-gray-200 rounded-lg hover:shadow-md transition-shadow cursor-pointer"
          @click="selectRenter(renter)"
        >
          <div class="p-6">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-4">
                <!-- Renter Avatar -->
                <div class="flex-shrink-0">
                  <div class="h-12 w-12 bg-gradient-to-br from-purple-500 to-pink-600 rounded-full flex items-center justify-center">
                    <span class="text-white font-medium">
                      {{ getRenterInitials(renter) }}
                    </span>
                  </div>
                </div>

                <!-- Renter Info -->
                <div class="flex-1 min-w-0">
                  <div class="flex items-center space-x-2">
                    <h3 class="text-lg font-medium text-gray-900 truncate">
                      {{ renter.name }}
                    </h3>
                    <RenterStageBadge :stage="renter.lifecycle_stage" />
                    <RenterStatusBadge :status="renter.status" />
                  </div>

                  <div class="mt-1 flex items-center space-x-4 text-sm text-gray-500">
                    <span class="flex items-center">
                      <EnvelopeIcon class="h-4 w-4 mr-1" />
                      {{ renter.email }}
                    </span>
                    <span v-if="renter.phone" class="flex items-center">
                      <PhoneIcon class="h-4 w-4 mr-1" />
                      {{ renter.phone }}
                    </span>
                    <span v-if="renter.property" class="flex items-center">
                      <BuildingOfficeIcon class="h-4 w-4 mr-1" />
                      {{ renter.property.title }}
                    </span>
                  </div>
                </div>
              </div>

              <!-- Stage-Specific Info -->
              <div class="hidden md:flex items-center space-x-6">
                <!-- Screening Stage Info -->
                <template v-if="renter.lifecycle_stage === 'screening'">
                  <div class="text-center">
                    <div class="text-sm font-medium text-gray-900">{{ renter.credit_score || 'N/A' }}</div>
                    <div class="text-xs text-gray-500">{{ t('renters.screening.creditScore') }}</div>
                  </div>
                  <div class="text-center">
                    <div class="text-sm font-medium" :class="getApplicationScoreColor(renter.application_score)">
                      {{ renter.application_score }}%
                    </div>
                    <div class="text-xs text-gray-500">{{ t('renters.screening.score') }}</div>
                  </div>
                </template>

                <!-- Active Stage Info -->
                <template v-if="renter.lifecycle_stage === 'active'">
                  <div class="text-center">
                    <div class="text-sm font-medium text-gray-900">{{ formatCurrency(renter.monthly_rent) }}</div>
                    <div class="text-xs text-gray-500">{{ t('renters.active.monthlyRent') }}</div>
                  </div>
                  <div class="text-center">
                    <div class="text-sm font-medium" :class="getPaymentStatusColor(renter.payment_status)">
                      {{ t(`renters.payment.${renter.payment_status}`) }}
                    </div>
                    <div class="text-xs text-gray-500">{{ t('renters.active.paymentStatus') }}</div>
                  </div>
                </template>

                <!-- Alert Indicators -->
                <div v-if="renter.alert_count > 0 || renter.issue_count > 0" class="flex items-center space-x-2">
                  <SmartBadge
                    v-if="renter.alert_count > 0"
                    :count="renter.alert_count"
                    variant="warning"
                    size="sm"
                    :title="t('renters.badges.alerts')"
                  />
                  <SmartBadge
                    v-if="renter.issue_count > 0"
                    :count="renter.issue_count"
                    variant="error"
                    size="sm"
                    :title="t('renters.badges.issues')"
                  />
                </div>
              </div>

              <!-- Actions Menu -->
              <div class="ml-4">
                <button
                  @click.stop="showRenterMenu(renter, $event)"
                  class="p-2 text-gray-400 hover:text-gray-600 rounded-lg hover:bg-gray-100"
                >
                  <EllipsisVerticalIcon class="h-5 w-5" />
                </button>
              </div>
            </div>

            <!-- Mobile Info -->
            <div class="md:hidden mt-4 grid grid-cols-2 gap-4 pt-4 border-t border-gray-100">
              <div class="text-center">
                <div class="text-sm font-medium text-gray-900">
                  {{ renter.lifecycle_stage === 'active' ? formatCurrency(renter.monthly_rent) : (renter.application_score + '%') }}
                </div>
                <div class="text-xs text-gray-500">
                  {{ renter.lifecycle_stage === 'active' ? t('renters.active.rent') : t('renters.screening.score') }}
                </div>
              </div>
              <div class="text-center flex items-center justify-center space-x-1">
                <SmartBadge
                  v-if="renter.alert_count > 0"
                  :count="renter.alert_count"
                  variant="warning"
                  size="xs"
                />
                <SmartBadge
                  v-if="renter.issue_count > 0"
                  :count="renter.issue_count"
                  variant="error"
                  size="xs"
                />
                <span v-if="!renter.alert_count && !renter.issue_count" class="text-xs text-gray-400">
                  {{ t('common.noIssues') }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Pagination -->
      <div v-if="viewMode === 'list' && totalPages > 1" class="mt-8 flex justify-center">
        <nav class="flex items-center space-x-2">
          <button
            @click="goToPage(currentPage - 1)"
            :disabled="currentPage === 1"
            class="px-3 py-2 text-sm font-medium text-gray-500 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ t('common.previous') }}
          </button>

          <template v-for="page in visiblePages" :key="page">
            <button
              v-if="page !== '...'"
              @click="goToPage(page)"
              :class="[
                'px-3 py-2 text-sm font-medium rounded-md',
                currentPage === page
                  ? 'bg-purple-600 text-white'
                  : 'text-gray-500 bg-white border border-gray-300 hover:bg-gray-50'
              ]"
            >
              {{ page }}
            </button>
            <span v-else class="px-3 py-2 text-sm font-medium text-gray-500">...</span>
          </template>

          <button
            @click="goToPage(currentPage + 1)"
            :disabled="currentPage === totalPages"
            class="px-3 py-2 text-sm font-medium text-gray-500 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ t('common.next') }}
          </button>
        </nav>
      </div>

      <!-- Empty State -->
      <div v-if="!isLoading && currentStageRenters.length === 0" class="text-center py-12">
        <component :is="getEmptyStateIcon(activeStage)" class="mx-auto h-12 w-12 text-gray-400 mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">
          {{ t(`renters.emptyState.${activeStage}.title`) }}
        </h3>
        <p class="text-gray-500 mb-4">
          {{ t(`renters.emptyState.${activeStage}.description`) }}
        </p>
        <button
          v-if="activeStage === 'screening'"
          @click="showNewApplicantModal = true"
          class="btn btn-primary"
        >
          {{ t('renters.actions.createFirstApplication') }}
        </button>
      </div>

      <!-- Performance Footer -->
      <template #footer>
        <div class="flex justify-between items-center text-xs text-gray-500">
          <div>
            {{ t('common.showing') }} {{ startIndex + 1 }} - {{ endIndex }} {{ t('common.of') }} {{ totalRenters }} {{ t('renters.renters') }}
          </div>
          <div v-if="performanceMetrics?.renderTime">
            {{ t('common.renderTime') }}: {{ performanceMetrics.renderTime }}ms
          </div>
        </div>
      </template>
    </SmartSection>

    <!-- Modals -->
    <NewApplicantModal
      v-if="showNewApplicantModal"
      @close="showNewApplicantModal = false"
      @created="handleApplicantCreated"
    />

    <RenterDetailsModal
      v-if="selectedRenter"
      :renter="selectedRenter"
      @close="selectedRenter = null"
      @updated="handleRenterUpdated"
      @stage-changed="handleStageChanged"
    />

    <!-- Context Menu -->
    <RenterContextMenu
      v-if="contextMenu.show"
      :renter="contextMenu.renter"
      :position="contextMenu.position"
      @close="contextMenu.show = false"
      @action="handleContextAction"
    />

    <!-- Generate Document Modal -->
    <GenerateDocumentModal
      :visible="docGen.showModal.value"
      :entity-type="docGen.modalProps.value.entityType"
      :entity-id="docGen.modalProps.value.entityId"
      :entity-label="docGen.modalProps.value.entityLabel"
      @close="docGen.closeModal()"
      @generate="handleGenerateDocument"
    />
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { debounce } from 'lodash-es'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { getDefaultCurrency } from '@/utils/currency'
import { renterService } from '@/services/renterService'
import type { Renter, RenterFilters } from '@/types/renter'

// Icons
import {
  UsersIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ListBulletIcon,
  ViewBoardsIcon,
  EnvelopeIcon,
  PhoneIcon,
  BuildingOfficeIcon,
  EllipsisVerticalIcon,
  ClipboardDocumentListIcon,
  UserPlusIcon,
  UserGroupIcon,
  UserMinusIcon
} from '@heroicons/vue/24/outline'

// Components
import SmartRoleWrapper from '../SmartRoleWrapper.vue'
import SmartSection from '../SmartSection.vue'
import SmartBadge from '../SmartBadge.vue'
import RenterStageBadge from './components/RenterStageBadge.vue'
import RenterStatusBadge from './components/RenterStatusBadge.vue'
import RenterKanbanCard from './components/RenterKanbanCard.vue'
import NewApplicantModal from './modals/NewApplicantModal.vue'
import RenterDetailsModal from './modals/RenterDetailsModal.vue'
import RenterContextMenu from './components/RenterContextMenu.vue'
import GenerateDocumentModal from '@/components/documents/GenerateDocumentModal.vue'
import { useDocumentGeneration } from '@/composables/useDocumentGeneration'
import type { GenerateDocumentPayload } from '@/services/documentTemplatesApi'

// Composables
const { t } = useRoleAwareI18n()
const docGen = useDocumentGeneration()

// State
const isLoading = ref(false)
const error = ref<string | null>(null)
const renters = ref<Renter[]>([])
const selectedRenter = ref<Renter | null>(null)
const showNewApplicantModal = ref(false)
const viewMode = ref<'list' | 'board'>('board')
const activeStage = ref('screening')
const searchQuery = ref('')
const currentPage = ref(1)
const itemsPerPage = 20

// Context menu
const contextMenu = reactive({
  show: false,
  renter: null as Renter | null,
  position: { x: 0, y: 0 }
})

// Filters
const filters = reactive<RenterFilters>({
  lifecycle_stage: '',
  application_status: '',
  payment_status: '',
  lease_status: '',
  priority: '',
  search: ''
})

const quickFilters = reactive({
  urgent: false,
  needs_attention: false,
  recent: false
})

// Performance tracking
const performanceMetrics = ref({
  renderTime: 0,
  apiTime: 0,
  cacheHits: 0
})

// Lifecycle stages configuration
const lifecycleStages = ref([
  {
    id: 'screening',
    labelKey: 'renters.lifecycle.screening',
    icon: ClipboardDocumentListIcon,
    badgeVariant: 'warning',
    count: 0
  },
  {
    id: 'onboarding',
    labelKey: 'renters.lifecycle.onboarding',
    icon: UserPlusIcon,
    badgeVariant: 'info',
    count: 0
  },
  {
    id: 'active',
    labelKey: 'renters.lifecycle.active',
    icon: UserGroupIcon,
    badgeVariant: 'success',
    count: 0
  },
  {
    id: 'offboarding',
    labelKey: 'renters.lifecycle.offboarding',
    icon: UserMinusIcon,
    badgeVariant: 'neutral',
    count: 0
  }
])

// Computed properties
const filteredRenters = computed(() => {
  let result = renters.value

  // Apply search
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(renter =>
      renter.name.toLowerCase().includes(query) ||
      renter.email.toLowerCase().includes(query) ||
      (renter.phone && renter.phone.toLowerCase().includes(query)) ||
      (renter.property && renter.property.title.toLowerCase().includes(query))
    )
  }

  // Apply filters
  if (filters.lifecycle_stage) {
    result = result.filter(renter => renter.lifecycle_stage === filters.lifecycle_stage)
  }
  if (filters.application_status) {
    result = result.filter(renter => renter.application_status === filters.application_status)
  }
  if (filters.payment_status) {
    result = result.filter(renter => renter.payment_status === filters.payment_status)
  }
  if (filters.lease_status) {
    result = result.filter(renter => renter.lease_status === filters.lease_status)
  }
  if (filters.priority) {
    result = result.filter(renter => renter.priority === filters.priority)
  }

  // Apply quick filters
  if (quickFilters.urgent) {
    result = result.filter(renter => renter.priority === 'high' || renter.is_urgent)
  }
  if (quickFilters.needs_attention) {
    result = result.filter(renter => renter.needs_attention)
  }
  if (quickFilters.recent) {
    const oneWeekAgo = new Date()
    oneWeekAgo.setDate(oneWeekAgo.getDate() - 7)
    result = result.filter(renter => new Date(renter.created_at) >= oneWeekAgo)
  }

  return result
})

const currentStageRenters = computed(() => {
  return filteredRenters.value.filter(renter => renter.lifecycle_stage === activeStage.value)
})

const totalRenters = computed(() => {
  return viewMode.value === 'list' ? currentStageRenters.value.length : filteredRenters.value.length
})

const totalPages = computed(() => Math.ceil(currentStageRenters.value.length / itemsPerPage))

const paginatedRenters = computed(() => {
  if (viewMode.value === 'board') return filteredRenters.value

  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return currentStageRenters.value.slice(start, end)
})

const startIndex = computed(() => (currentPage.value - 1) * itemsPerPage)
const endIndex = computed(() => Math.min(startIndex.value + itemsPerPage, currentStageRenters.value.length))

const visiblePages = computed(() => {
  const total = totalPages.value
  const current = currentPage.value
  const delta = 2

  const range = []
  const rangeWithDots = []

  for (let i = Math.max(2, current - delta); i <= Math.min(total - 1, current + delta); i++) {
    range.push(i)
  }

  if (current - delta > 2) {
    rangeWithDots.push(1, '...')
  } else {
    rangeWithDots.push(1)
  }

  rangeWithDots.push(...range)

  if (current + delta < total - 1) {
    rangeWithDots.push('...', total)
  } else {
    rangeWithDots.push(total)
  }

  return rangeWithDots.filter((item, index, arr) => arr.indexOf(item) === index)
})

const lifecycleStats = computed(() => {
  const stats = {
    screening: 0,
    onboarding: 0,
    active: 0,
    offboarding: 0
  }

  renters.value.forEach(renter => {
    stats[renter.lifecycle_stage]++
  })

  // Update lifecycle stages counts
  lifecycleStages.value.forEach(stage => {
    stage.count = stats[stage.id] || 0
  })

  return stats
})

// Methods
const loadRenters = async () => {
  const startTime = performance.now()
  isLoading.value = true
  error.value = null

  try {
    const response = await renterService.getRenters(filters)
    renters.value = response.renters
    performanceMetrics.value.apiTime = performance.now() - startTime
  } catch (err) {
    error.value = t('renters.errors.loadFailed')
    console.error('Failed to load renters:', err)
  } finally {
    isLoading.value = false
    performanceMetrics.value.renderTime = performance.now() - startTime
  }
}

const debouncedSearch = debounce(() => {
  currentPage.value = 1
}, 300)

const applyFilters = () => {
  currentPage.value = 1
  loadRenters()
}

const applyQuickFilter = (filterType: keyof typeof quickFilters) => {
  quickFilters[filterType] = !quickFilters[filterType]
  currentPage.value = 1
}

const toggleViewMode = () => {
  viewMode.value = viewMode.value === 'list' ? 'board' : 'list'
}

const selectRenter = (renter: Renter) => {
  selectedRenter.value = renter
}

const getRentersByStage = (stageId: string) => {
  return filteredRenters.value.filter(renter => renter.lifecycle_stage === stageId)
}

const showRenterMenu = (renter: Renter, event: MouseEvent) => {
  contextMenu.renter = renter
  contextMenu.position = { x: event.clientX, y: event.clientY }
  contextMenu.show = true
}

const handleContextAction = (action: string) => {
  const renter = contextMenu.renter
  if (!renter) return

  switch (action) {
    case 'view':
      selectRenter(renter)
      break
    case 'edit':
      selectedRenter.value = renter
      break
    case 'approve':
      handleRenterAction({ type: 'approve', renterId: renter.id })
      break
    case 'reject':
      handleRenterAction({ type: 'reject', renterId: renter.id })
      break
    case 'move_to_onboarding':
      handleRenterAction({ type: 'move_stage', renterId: renter.id, stage: 'onboarding' })
      break
    case 'move_to_active':
      handleRenterAction({ type: 'move_stage', renterId: renter.id, stage: 'active' })
      break
    case 'generate_receipt':
      if (renter.lease) {
        docGen.openGenerateDocument({
          entityType: 'lease',
          entityId: renter.lease.id,
          entityLabel: renter.name
        })
      }
      break
    case 'generate_invoice':
      if (renter.lease) {
        docGen.openGenerateDocument({
          entityType: 'lease',
          entityId: renter.lease.id,
          entityLabel: renter.name
        })
      }
      break
  }

  contextMenu.show = false
}

const handleGenerateDocument = async (payload: GenerateDocumentPayload) => {
  try {
    await docGen.generateDocument(payload)
  } catch {
    // Error handled by composable via toast
  }
}

const handleRenterAction = async (action: any) => {
  // Handle various renter actions
  console.log('Renter action:', action)
  // Implement actual action handling here
}

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

const handleRetry = () => {
  loadRenters()
}

const handleApplicantCreated = (newRenter: Renter) => {
  renters.value.unshift(newRenter)
  showNewApplicantModal.value = false
}

const handleRenterUpdated = (updatedRenter: Renter) => {
  const index = renters.value.findIndex(r => r.id === updatedRenter.id)
  if (index !== -1) {
    renters.value[index] = updatedRenter
  }
}

const handleStageChanged = (renterId: string, newStage: string) => {
  const renter = renters.value.find(r => r.id === renterId)
  if (renter) {
    renter.lifecycle_stage = newStage
  }
}

// Utility functions
const getRenterInitials = (renter: Renter): string => {
  const names = renter.name.split(' ')
  return names.map(name => name[0]).join('').toUpperCase().slice(0, 2)
}

const getApplicationScoreColor = (score: number): string => {
  if (score >= 80) return 'text-green-600'
  if (score >= 60) return 'text-yellow-600'
  return 'text-red-600'
}

const getPaymentStatusColor = (status: string): string => {
  switch (status) {
    case 'current': return 'text-green-600'
    case 'late': return 'text-yellow-600'
    case 'overdue': return 'text-red-600'
    default: return 'text-gray-600'
  }
}

const getEmptyStateIcon = (stage: string) => {
  const icons = {
    screening: ClipboardDocumentListIcon,
    onboarding: UserPlusIcon,
    active: UserGroupIcon,
    offboarding: UserMinusIcon
  }
  return icons[stage] || UsersIcon
}

const formatCurrency = (amount: number): string => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

// Watchers
watch(searchQuery, debouncedSearch)
watch(activeStage, () => {
  currentPage.value = 1
})

// Lifecycle
onMounted(() => {
  loadRenters()
})
</script>

<style scoped>
.btn {
  @apply px-4 py-2 rounded-lg font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2;
}

.btn-primary {
  @apply bg-purple-600 text-white hover:bg-purple-700 focus:ring-purple-500;
}

.btn-outline {
  @apply border border-gray-300 text-gray-700 bg-white hover:bg-gray-50 focus:ring-purple-500;
}

/* Custom scrollbar for kanban board */
.overflow-x-auto::-webkit-scrollbar {
  height: 8px;
}

.overflow-x-auto::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 10px;
}

.overflow-x-auto::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 10px;
}

.overflow-x-auto::-webkit-scrollbar-thumb:hover {
  background: #a1a1a1;
}
</style>