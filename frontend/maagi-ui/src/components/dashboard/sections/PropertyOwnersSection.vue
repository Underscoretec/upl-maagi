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
            <div class="p-2 bg-blue-100 rounded-lg">
              <UsersIcon class="h-6 w-6 text-blue-600" />
            </div>
            <div>
              <h2 class="text-xl font-semibold text-gray-900">
                {{ t('propertyOwners.title') }}
              </h2>
              <p class="text-sm text-gray-500">
                {{ t('propertyOwners.subtitle') }}
              </p>
            </div>
          </div>
          
          <div class="flex items-center space-x-3">
            <!-- Quick Stats -->
            <div class="hidden md:flex space-x-4 mr-4">
              <div class="text-center">
                <div class="text-lg font-semibold text-gray-900">{{ stats.total }}</div>
                <div class="text-xs text-gray-500">{{ t('propertyOwners.stats.total') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-green-600">{{ stats.active }}</div>
                <div class="text-xs text-gray-500">{{ t('propertyOwners.stats.active') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-orange-600">{{ stats.needsAttention }}</div>
                <div class="text-xs text-gray-500">{{ t('propertyOwners.stats.attention') }}</div>
              </div>
            </div>
            
            <!-- Action Buttons -->
            <button
              @click="showCreateOwnerModal = true"
              class="btn btn-primary flex items-center space-x-2"
            >
              <PlusIcon class="h-4 w-4" />
              <span>{{ t('propertyOwners.actions.createOwner') }}</span>
            </button>
            
            <button
              @click="toggleViewMode"
              class="btn btn-outline flex items-center space-x-2"
            >
              <component :is="viewMode === 'grid' ? ListBulletIcon : Squares2X2Icon" class="h-4 w-4" />
              <span>{{ t('propertyOwners.actions.toggleView') }}</span>
            </button>
          </div>
        </div>
      </template>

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
                :placeholder="t('propertyOwners.search.placeholder')"
                class="pl-10 pr-4 py-2 w-full border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                @input="debouncedSearch"
              />
            </div>
          </div>

          <!-- Filters -->
          <div class="flex flex-wrap items-center space-x-3">
            <select
              v-model="filters.owner_type"
              class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              @change="applyFilters"
            >
              <option value="">{{ t('propertyOwners.filters.allTypes') }}</option>
              <option value="individual">{{ t('propertyOwners.filters.individual') }}</option>
              <option value="corporate">{{ t('propertyOwners.filters.corporate') }}</option>
            </select>

            <select
              v-model="filters.status"
              class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              @change="applyFilters"
            >
              <option value="">{{ t('propertyOwners.filters.allStatuses') }}</option>
              <option value="active">{{ t('propertyOwners.filters.active') }}</option>
              <option value="inactive">{{ t('propertyOwners.filters.inactive') }}</option>
              <option value="suspended">{{ t('propertyOwners.filters.suspended') }}</option>
            </select>

            <select
              v-model="filters.verification_status"
              class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              @change="applyFilters"
            >
              <option value="">{{ t('propertyOwners.filters.allVerifications') }}</option>
              <option value="verified">{{ t('propertyOwners.filters.verified') }}</option>
              <option value="pending">{{ t('propertyOwners.filters.pending') }}</option>
              <option value="rejected">{{ t('propertyOwners.filters.rejected') }}</option>
            </select>

            <!-- Quick Filter Tags -->
            <div class="flex space-x-2">
              <button
                @click="applyQuickFilter('high_activity')"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  quickFilters.high_activity 
                    ? 'bg-blue-100 text-blue-800' 
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                ]"
              >
                {{ t('propertyOwners.quickFilters.highActivity') }}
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
                {{ t('propertyOwners.quickFilters.needsAttention') }}
              </button>
              
              <button
                @click="applyQuickFilter('recent')"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  quickFilters.recent 
                    ? 'bg-green-100 text-green-800' 
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                ]"
              >
                {{ t('propertyOwners.quickFilters.recent') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Owners List -->
      <div v-if="viewMode === 'list'" class="space-y-4">
        <div
          v-for="owner in paginatedOwners"
          :key="owner.id"
          class="bg-white border border-gray-200 rounded-lg hover:shadow-md transition-shadow cursor-pointer"
          @click="selectOwner(owner)"
        >
          <div class="p-6">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-4">
                <!-- Owner Avatar -->
                <div class="flex-shrink-0">
                  <div class="h-12 w-12 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full flex items-center justify-center">
                    <span class="text-white font-medium">
                      {{ getOwnerInitials(owner) }}
                    </span>
                  </div>
                </div>

                <!-- Owner Info -->
                <div class="flex-1 min-w-0">
                  <div class="flex items-center space-x-2">
                    <h3 class="text-lg font-medium text-gray-900 truncate">
                      {{ owner.name }}
                    </h3>
                    <OwnerStatusBadge :status="owner.status" />
                    <VerificationBadge :status="owner.verification_status" />
                  </div>
                  
                  <div class="mt-1 flex items-center space-x-4 text-sm text-gray-500">
                    <span class="flex items-center">
                      <EnvelopeIcon class="h-4 w-4 mr-1" />
                      {{ owner.email }}
                    </span>
                    <span v-if="owner.phone" class="flex items-center">
                      <PhoneIcon class="h-4 w-4 mr-1" />
                      {{ owner.phone }}
                    </span>
                    <span class="flex items-center">
                      <BuildingOfficeIcon class="h-4 w-4 mr-1" />
                      {{ owner.owner_type === 'individual' ? t('common.individual') : t('common.corporate') }}
                    </span>
                  </div>
                </div>
              </div>

              <!-- Owner Stats -->
              <div class="hidden md:flex items-center space-x-6">
                <div class="text-center">
                  <div class="text-lg font-semibold text-gray-900">{{ owner.propertyCount }}</div>
                  <div class="text-xs text-gray-500">{{ t('propertyOwners.stats.properties') }}</div>
                </div>
                <div class="text-center">
                  <div class="text-lg font-semibold text-green-600">{{ formatCurrency(owner.monthlyRevenue) }}</div>
                  <div class="text-xs text-gray-500">{{ t('propertyOwners.stats.revenue') }}</div>
                </div>
                <div class="text-center">
                  <div class="text-lg font-semibold text-blue-600">{{ owner.rentedCount }}</div>
                  <div class="text-xs text-gray-500">{{ t('propertyOwners.stats.rented') }}</div>
                </div>
                <div v-if="owner.vacantCount > 0" class="text-center">
                  <div class="text-lg font-semibold text-orange-600">{{ owner.vacantCount }}</div>
                  <div class="text-xs text-gray-500">{{ t('propertyOwners.stats.vacant') }}</div>
                </div>
                
                <!-- Alert Indicators -->
                <div v-if="owner.alertCount > 0 || owner.issueCount > 0" class="flex items-center space-x-2">
                  <SmartBadge
                    v-if="owner.alertCount > 0"
                    :count="owner.alertCount"
                    variant="warning"
                    size="sm"
                    :title="t('propertyOwners.badges.alerts')"
                  />
                  <SmartBadge
                    v-if="owner.issueCount > 0"
                    :count="owner.issueCount"
                    variant="error"
                    size="sm"
                    :title="t('propertyOwners.badges.issues')"
                  />
                </div>
              </div>

              <!-- Actions Menu -->
              <div class="ml-4">
                <button
                  @click.stop="showOwnerMenu(owner, $event)"
                  class="p-2 text-gray-400 hover:text-gray-600 rounded-lg hover:bg-gray-100"
                >
                  <EllipsisVerticalIcon class="h-5 w-5" />
                </button>
              </div>
            </div>

            <!-- Mobile Stats -->
            <div class="md:hidden mt-4 grid grid-cols-3 gap-4 pt-4 border-t border-gray-100">
              <div class="text-center">
                <div class="text-sm font-medium text-gray-900">{{ owner.propertyCount }}</div>
                <div class="text-xs text-gray-500">{{ t('propertyOwners.stats.properties') }}</div>
              </div>
              <div class="text-center">
                <div class="text-sm font-medium text-green-600">{{ formatCurrency(owner.monthlyRevenue) }}</div>
                <div class="text-xs text-gray-500">{{ t('propertyOwners.stats.revenue') }}</div>
              </div>
              <div class="text-center flex items-center justify-center space-x-1">
                <SmartBadge
                  v-if="owner.alertCount > 0"
                  :count="owner.alertCount"
                  variant="warning"
                  size="xs"
                />
                <SmartBadge
                  v-if="owner.issueCount > 0"
                  :count="owner.issueCount"
                  variant="error"
                  size="xs"
                />
                <span v-if="!owner.alertCount && !owner.issueCount" class="text-xs text-gray-400">
                  {{ t('common.noIssues') }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Grid View -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
        <div
          v-for="owner in paginatedOwners"
          :key="owner.id"
          class="bg-white border border-gray-200 rounded-lg hover:shadow-lg transition-all cursor-pointer"
          @click="selectOwner(owner)"
        >
          <div class="p-6">
            <!-- Owner Header -->
            <div class="flex items-center justify-between mb-4">
              <div class="h-10 w-10 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full flex items-center justify-center">
                <span class="text-white font-medium text-sm">
                  {{ getOwnerInitials(owner) }}
                </span>
              </div>
              <div class="flex space-x-1">
                <OwnerStatusBadge :status="owner.status" size="sm" />
                <button
                  @click.stop="showOwnerMenu(owner, $event)"
                  class="p-1 text-gray-400 hover:text-gray-600 rounded hover:bg-gray-100"
                >
                  <EllipsisVerticalIcon class="h-4 w-4" />
                </button>
              </div>
            </div>

            <!-- Owner Name -->
            <h3 class="text-sm font-medium text-gray-900 truncate mb-1">
              {{ owner.name }}
            </h3>
            <p class="text-xs text-gray-500 mb-4">
              {{ owner.owner_type === 'individual' ? t('common.individual') : t('common.corporate') }}
            </p>

            <!-- Stats Grid -->
            <div class="grid grid-cols-2 gap-3 mb-4">
              <div class="text-center p-2 bg-gray-50 rounded">
                <div class="text-sm font-semibold text-gray-900">{{ owner.propertyCount }}</div>
                <div class="text-xs text-gray-500">{{ t('propertyOwners.stats.properties') }}</div>
              </div>
              <div class="text-center p-2 bg-gray-50 rounded">
                <div class="text-sm font-semibold text-green-600">{{ formatCurrency(owner.monthlyRevenue) }}</div>
                <div class="text-xs text-gray-500">{{ t('propertyOwners.stats.revenue') }}</div>
              </div>
            </div>

            <!-- Alert Badges -->
            <div v-if="owner.alertCount > 0 || owner.issueCount > 0" class="flex justify-center space-x-2 mb-2">
              <SmartBadge
                v-if="owner.alertCount > 0"
                :count="owner.alertCount"
                variant="warning"
                size="xs"
                :title="t('propertyOwners.badges.alerts')"
              />
              <SmartBadge
                v-if="owner.issueCount > 0"
                :count="owner.issueCount"
                variant="error"
                size="xs"
                :title="t('propertyOwners.badges.issues')"
              />
            </div>

            <!-- Verification Status -->
            <div class="flex justify-center">
              <VerificationBadge :status="owner.verification_status" size="sm" />
            </div>
          </div>
        </div>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="mt-8 flex justify-center">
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
                  ? 'bg-blue-600 text-white'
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
      <div v-if="!isLoading && paginatedOwners.length === 0" class="text-center py-12">
        <UsersIcon class="mx-auto h-12 w-12 text-gray-400 mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">
          {{ t('propertyOwners.emptyState.title') }}
        </h3>
        <p class="text-gray-500 mb-4">
          {{ t('propertyOwners.emptyState.description') }}
        </p>
        <button
          @click="showCreateOwnerModal = true"
          class="btn btn-primary"
        >
          {{ t('propertyOwners.actions.createFirstOwner') }}
        </button>
      </div>

      <!-- Performance Footer -->
      <template #footer>
        <div class="flex justify-between items-center text-xs text-gray-500">
          <div>
            {{ t('common.showing') }} {{ startIndex + 1 }} - {{ endIndex }} {{ t('common.of') }} {{ totalOwners }} {{ t('propertyOwners.owners') }}
          </div>
          <div v-if="performanceMetrics?.renderTime">
            {{ t('common.renderTime') }}: {{ performanceMetrics.renderTime }}ms
          </div>
        </div>
      </template>
    </SmartSection>

    <!-- Create Owner Modal -->
    <CreateOwnerModal
      v-if="showCreateOwnerModal"
      @close="showCreateOwnerModal = false"
      @created="handleOwnerCreated"
    />

    <!-- Owner Details Modal -->
    <OwnerDetailsModal
      v-if="selectedOwner"
      :owner="selectedOwner"
      @close="selectedOwner = null"
      @updated="handleOwnerUpdated"
    />

    <!-- Context Menu -->
    <OwnerContextMenu
      v-if="contextMenu.show"
      :owner="contextMenu.owner"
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
import { ownerService } from '@/services/ownerService'
import type { OwnerSelectorItem, OwnerFilters } from '@/types/owner'

// Icons
import {
  UsersIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ListBulletIcon,
  Squares2X2Icon,
  EnvelopeIcon,
  PhoneIcon,
  BuildingOfficeIcon,
  EllipsisVerticalIcon
} from '@heroicons/vue/24/outline'

// Components
import SmartRoleWrapper from '../SmartRoleWrapper.vue'
import SmartSection from '../SmartSection.vue'
import SmartBadge from '../SmartBadge.vue'
import OwnerStatusBadge from './components/OwnerStatusBadge.vue'
import VerificationBadge from './components/VerificationBadge.vue'
import CreateOwnerModal from './modals/CreateOwnerModal.vue'
import OwnerDetailsModal from './modals/OwnerDetailsModal.vue'
import OwnerContextMenu from './components/OwnerContextMenu.vue'
import GenerateDocumentModal from '@/components/documents/GenerateDocumentModal.vue'
import { useDocumentGeneration } from '@/composables/useDocumentGeneration'
import type { GenerateDocumentPayload } from '@/services/documentTemplatesApi'

// Composables
const { t } = useRoleAwareI18n()
const docGen = useDocumentGeneration()

// State
const isLoading = ref(false)
const error = ref<string | null>(null)
const owners = ref<OwnerSelectorItem[]>([])
const selectedOwner = ref<OwnerSelectorItem | null>(null)
const showCreateOwnerModal = ref(false)
const viewMode = ref<'list' | 'grid'>('list')
const searchQuery = ref('')
const currentPage = ref(1)
const itemsPerPage = 20

// Context menu
const contextMenu = reactive({
  show: false,
  owner: null as OwnerSelectorItem | null,
  position: { x: 0, y: 0 }
})

// Filters
const filters = reactive<OwnerFilters>({
  owner_type: '',
  status: '',
  verification_status: '',
  sortBy: 'name',
  sortOrder: 'asc'
})

const quickFilters = reactive({
  high_activity: false,
  needs_attention: false,
  recent: false
})

// Performance tracking
const performanceMetrics = ref({
  renderTime: 0,
  apiTime: 0,
  cacheHits: 0
})

// Computed properties
const filteredOwners = computed(() => {
  let result = owners.value

  // Apply search
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(owner =>
      owner.name.toLowerCase().includes(query) ||
      owner.email.toLowerCase().includes(query) ||
      (owner.phone && owner.phone.toLowerCase().includes(query))
    )
  }

  // Apply filters
  if (filters.owner_type) {
    result = result.filter(owner => owner.owner_type === filters.owner_type)
  }
  if (filters.status) {
    result = result.filter(owner => owner.status === filters.status)
  }
  if (filters.verification_status) {
    result = result.filter(owner => owner.verification_status === filters.verification_status)
  }

  // Apply quick filters
  if (quickFilters.high_activity) {
    result = result.filter(owner => owner.isHighActivity)
  }
  if (quickFilters.needs_attention) {
    result = result.filter(owner => owner.needsAttention)
  }
  if (quickFilters.recent) {
    result = result.filter(owner => owner.isRecent)
  }

  // Apply sorting
  result.sort((a, b) => {
    const modifier = filters.sortOrder === 'asc' ? 1 : -1
    switch (filters.sortBy) {
      case 'name':
        return a.name.localeCompare(b.name) * modifier
      case 'created_at':
        return (new Date(a.created_at).getTime() - new Date(b.created_at).getTime()) * modifier
      case 'email':
        return a.email.localeCompare(b.email) * modifier
      default:
        return 0
    }
  })

  return result
})

const totalOwners = computed(() => filteredOwners.value.length)
const totalPages = computed(() => Math.ceil(totalOwners.value / itemsPerPage))

const paginatedOwners = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return filteredOwners.value.slice(start, end)
})

const startIndex = computed(() => (currentPage.value - 1) * itemsPerPage)
const endIndex = computed(() => Math.min(startIndex.value + itemsPerPage, totalOwners.value))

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

const stats = computed(() => {
  return {
    total: owners.value.length,
    active: owners.value.filter(o => o.status === 'active').length,
    needsAttention: owners.value.filter(o => o.needsAttention).length
  }
})

// Methods
const loadOwners = async () => {
  const startTime = performance.now()
  isLoading.value = true
  error.value = null

  try {
    owners.value = await ownerService.getOwnersForSelector(filters)
    performanceMetrics.value.apiTime = performance.now() - startTime
  } catch (err) {
    error.value = t('propertyOwners.errors.loadFailed')
    console.error('Failed to load owners:', err)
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
  loadOwners()
}

const applyQuickFilter = (filterType: keyof typeof quickFilters) => {
  quickFilters[filterType] = !quickFilters[filterType]
  currentPage.value = 1
}

const toggleViewMode = () => {
  viewMode.value = viewMode.value === 'list' ? 'grid' : 'list'
}

const selectOwner = (owner: OwnerSelectorItem) => {
  selectedOwner.value = owner
}

const showOwnerMenu = (owner: OwnerSelectorItem, event: MouseEvent) => {
  contextMenu.owner = owner
  contextMenu.position = { x: event.clientX, y: event.clientY }
  contextMenu.show = true
}

const handleContextAction = (action: string) => {
  const owner = contextMenu.owner
  if (!owner) return

  switch (action) {
    case 'view':
      selectOwner(owner)
      break
    case 'edit':
      selectedOwner.value = owner
      break
    case 'properties':
      // Navigate to properties filtered by this owner
      console.log('View properties for owner:', owner.id)
      break
    case 'financial':
      // Navigate to financial overview for this owner
      console.log('View financial for owner:', owner.id)
      break
    case 'generate_statement':
      docGen.openGenerateDocument({
        entityType: 'owner',
        entityId: owner.id,
        entityLabel: owner.name
      })
      break
  }

  contextMenu.show = false
}

const generateDocModalRef = ref<InstanceType<typeof GenerateDocumentModal> | null>(null)

const handleGenerateDocument = async (payload: GenerateDocumentPayload) => {
  try {
    const result = await docGen.generateDocument(payload)
    generateDocModalRef.value?.setSuccess(result)
  } catch {
    generateDocModalRef.value?.setError(docGen.error.value)
  }
}

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

const handleRetry = () => {
  loadOwners()
}

const handleOwnerCreated = (newOwner: OwnerSelectorItem) => {
  owners.value.unshift(newOwner)
  showCreateOwnerModal.value = false
}

const handleOwnerUpdated = (updatedOwner: OwnerSelectorItem) => {
  const index = owners.value.findIndex(o => o.id === updatedOwner.id)
  if (index !== -1) {
    owners.value[index] = updatedOwner
  }
}

// Utility functions
const getOwnerInitials = (owner: OwnerSelectorItem): string => {
  if (owner.owner_type === 'corporate' && owner.company_name) {
    return owner.company_name.split(' ').map(w => w[0]).join('').toUpperCase().slice(0, 2)
  }
  const firstName = owner.first_name || ''
  const lastName = owner.last_name || ''
  return `${firstName[0] || ''}${lastName[0] || ''}`.toUpperCase() || 'O'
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

// Lifecycle
onMounted(() => {
  loadOwners()
})
</script>

<style scoped>
.btn {
  @apply px-4 py-2 rounded-lg font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2;
}

.btn-primary {
  @apply bg-blue-600 text-white hover:bg-blue-700 focus:ring-blue-500;
}

.btn-outline {
  @apply border border-gray-300 text-gray-700 bg-white hover:bg-gray-50 focus:ring-blue-500;
}
</style>