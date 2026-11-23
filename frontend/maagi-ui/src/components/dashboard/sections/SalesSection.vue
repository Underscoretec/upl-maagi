<template>
  <SmartRoleWrapper
    component="section"
    :adaptive-classes="true"
    :adaptive-props="true"
    performance-mode="optimized"
    :requires-ui-profiles="['AGENCY_DASHBOARD', 'PROPERTY_DASHBOARD']"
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
            <div class="p-2 bg-emerald-100 rounded-lg">
              <CurrencyDollarIcon class="h-6 w-6 text-emerald-600" />
            </div>
            <div>
              <h2 class="text-xl font-semibold text-gray-900">
                {{ t('sales.title') }}
              </h2>
              <p class="text-sm text-gray-500">
                {{ t('sales.subtitle') }}
              </p>
            </div>
          </div>

          <div class="flex items-center space-x-3">
            <!-- Sales Pipeline Stats -->
            <div class="hidden md:flex space-x-4 mr-4">
              <div class="text-center">
                <div class="text-lg font-semibold text-blue-600">{{ pipelineStats.leads }}</div>
                <div class="text-xs text-gray-500">{{ t('sales.stats.leads') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-yellow-600">{{ pipelineStats.qualified }}</div>
                <div class="text-xs text-gray-500">{{ t('sales.stats.qualified') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-emerald-600">{{ pipelineStats.inNegotiation }}</div>
                <div class="text-xs text-gray-500">{{ t('sales.stats.inNegotiation') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-green-600">{{ formatCurrency(pipelineStats.totalValue) }}</div>
                <div class="text-xs text-gray-500">{{ t('sales.stats.totalValue') }}</div>
              </div>
            </div>

            <!-- Action Buttons -->
            <button
              @click="showCreateLeadModal = true"
              class="btn btn-primary flex items-center space-x-2"
            >
              <PlusIcon class="h-4 w-4" />
              <span>{{ t('sales.actions.newLead') }}</span>
            </button>

            <button
              @click="toggleViewMode"
              class="btn btn-outline flex items-center space-x-2"
            >
              <component :is="viewMode === 'pipeline' ? ListBulletIcon : ViewBoardsIcon" class="h-4 w-4" />
              <span>{{ t('sales.actions.toggleView') }}</span>
            </button>
          </div>
        </div>
      </template>

      <!-- Pipeline Stage Navigation -->
      <div class="mb-6 border-b border-gray-200">
        <nav class="-mb-px flex space-x-8">
          <button
            v-for="stage in pipelineStages"
            :key="stage.id"
            @click="activeStage = stage.id"
            :class="[
              'py-2 px-1 border-b-2 font-medium text-sm',
              activeStage === stage.id
                ? 'border-emerald-500 text-emerald-600'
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
                :placeholder="t('sales.search.placeholder')"
                class="pl-10 pr-4 py-2 w-full border border-gray-300 rounded-lg focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500"
                @input="debouncedSearch"
              />
            </div>
          </div>

          <!-- Stage-Specific Filters -->
          <div class="flex flex-wrap items-center space-x-3">
            <select
              v-model="filters.leadSource"
              class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500"
              @change="applyFilters"
            >
              <option value="">{{ t('sales.filters.allSources') }}</option>
              <option value="website">{{ t('sales.leadSources.website') }}</option>
              <option value="referral">{{ t('sales.leadSources.referral') }}</option>
              <option value="social">{{ t('sales.leadSources.social') }}</option>
              <option value="advertising">{{ t('sales.leadSources.advertising') }}</option>
              <option value="walk_in">{{ t('sales.leadSources.walkIn') }}</option>
            </select>

            <select
              v-model="filters.priority"
              class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500"
              @change="applyFilters"
            >
              <option value="">{{ t('sales.filters.allPriorities') }}</option>
              <option value="hot">{{ t('sales.priority.hot') }}</option>
              <option value="warm">{{ t('sales.priority.warm') }}</option>
              <option value="cold">{{ t('sales.priority.cold') }}</option>
            </select>

            <div class="flex items-center space-x-2">
              <label for="valueRange" class="text-sm text-gray-700">{{ t('sales.filters.valueRange') }}</label>
              <select
                id="valueRange"
                v-model="valueRangeFilter"
                class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500"
                @change="applyValueFilter"
              >
                <option value="">{{ t('sales.filters.anyValue') }}</option>
                <option value="0-1000000">0 - 1M XOF</option>
                <option value="1000000-5000000">1M - 5M XOF</option>
                <option value="5000000-10000000">5M - 10M XOF</option>
                <option value="10000000+">10M+ XOF</option>
              </select>
            </div>

            <!-- Quick Filter Tags -->
            <div class="flex space-x-2">
              <button
                @click="applyQuickFilter('hot_leads')"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  quickFilters.hot_leads
                    ? 'bg-red-100 text-red-800'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                ]"
              >
                {{ t('sales.quickFilters.hotLeads') }}
              </button>

              <button
                @click="applyQuickFilter('closing_soon')"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  quickFilters.closing_soon
                    ? 'bg-orange-100 text-orange-800'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                ]"
              >
                {{ t('sales.quickFilters.closingSoon') }}
              </button>

              <button
                @click="applyQuickFilter('needs_follow_up')"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  quickFilters.needs_follow_up
                    ? 'bg-blue-100 text-blue-800'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                ]"
              >
                {{ t('sales.quickFilters.needsFollowUp') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Sales Pipeline Board View -->
      <div v-if="viewMode === 'pipeline'" class="overflow-x-auto">
        <div class="flex space-x-6 pb-4" style="min-width: 1400px">
          <div
            v-for="stage in pipelineStages"
            :key="stage.id"
            class="flex-1 min-w-80"
          >
            <div class="bg-gray-50 rounded-lg p-4">
              <!-- Pipeline Column Header -->
              <div class="flex items-center justify-between mb-4">
                <div class="flex items-center space-x-2">
                  <component :is="stage.icon" class="h-5 w-5 text-gray-600" />
                  <h3 class="text-sm font-medium text-gray-900">{{ t(stage.labelKey) }}</h3>
                  <SmartBadge
                    :count="getLeadsByStage(stage.id).length"
                    variant="neutral"
                    size="sm"
                  />
                </div>
                <div class="text-xs text-gray-500">
                  {{ formatCurrency(getStageValue(stage.id)) }}
                </div>
              </div>

              <!-- Lead Cards -->
              <div class="space-y-3">
                <LeadCard
                  v-for="lead in getLeadsByStage(stage.id)"
                  :key="lead.id"
                  :lead="lead"
                  :stage="stage.id"
                  @click="selectLead(lead)"
                  @action="handleLeadAction"
                />
              </div>

              <!-- Add New Lead Button (for leads stage) -->
              <button
                v-if="stage.id === 'leads'"
                @click="showCreateLeadModal = true"
                class="w-full mt-3 p-3 border-2 border-dashed border-gray-300 rounded-lg text-gray-400 hover:border-gray-400 hover:text-gray-500 transition-colors"
              >
                <PlusIcon class="h-5 w-5 mx-auto mb-1" />
                <span class="text-sm">{{ t('sales.actions.addLead') }}</span>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- List View -->
      <div v-else class="space-y-4">
        <div
          v-for="lead in paginatedLeads"
          :key="lead.id"
          class="bg-white border border-gray-200 rounded-lg hover:shadow-md transition-shadow cursor-pointer"
          @click="selectLead(lead)"
        >
          <div class="p-6">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-4">
                <!-- Lead Priority Indicator -->
                <div class="flex-shrink-0">
                  <div
                    :class="[
                      'h-12 w-12 rounded-full flex items-center justify-center',
                      getPriorityColor(lead.priority)
                    ]"
                  >
                    <component :is="getPriorityIcon(lead.priority)" class="h-6 w-6 text-white" />
                  </div>
                </div>

                <!-- Lead Info -->
                <div class="flex-1 min-w-0">
                  <div class="flex items-center space-x-2">
                    <h3 class="text-lg font-medium text-gray-900 truncate">
                      {{ lead.contactName }}
                    </h3>
                    <LeadStageBadge :stage="lead.stage" />
                    <LeadPriorityBadge :priority="lead.priority" />
                  </div>

                  <div class="mt-1 flex items-center space-x-4 text-sm text-gray-500">
                    <span class="flex items-center">
                      <EnvelopeIcon class="h-4 w-4 mr-1" />
                      {{ lead.email }}
                    </span>
                    <span v-if="lead.phone" class="flex items-center">
                      <PhoneIcon class="h-4 w-4 mr-1" />
                      {{ lead.phone }}
                    </span>
                    <span class="flex items-center">
                      <TagIcon class="h-4 w-4 mr-1" />
                      {{ t(`sales.leadSources.${lead.leadSource}`) }}
                    </span>
                  </div>

                  <div v-if="lead.property" class="mt-2 text-sm text-gray-600">
                    <span class="font-medium">{{ t('sales.interestedIn') }}:</span>
                    {{ lead.property.title }}
                  </div>
                </div>
              </div>

              <!-- Lead Value and Actions -->
              <div class="hidden md:flex items-center space-x-6">
                <div class="text-center">
                  <div class="text-xl font-bold text-gray-900">{{ formatCurrency(lead.estimatedValue) }}</div>
                  <div class="text-xs text-gray-500">{{ t('sales.estimatedValue') }}</div>
                </div>

                <div class="text-center">
                  <div class="text-sm font-medium" :class="getStageProgressColor(lead.stage)">
                    {{ getStageProgress(lead.stage) }}%
                  </div>
                  <div class="text-xs text-gray-500">{{ t('sales.progress') }}</div>
                </div>

                <div class="text-center">
                  <div class="text-sm font-medium text-gray-900">{{ daysSinceLastContact(lead) }}</div>
                  <div class="text-xs text-gray-500">{{ t('sales.daysSinceContact') }}</div>
                </div>

                <!-- Quick Actions -->
                <div class="flex space-x-2">
                  <button
                    @click.stop="handleQuickAction(lead, 'call')"
                    class="p-2 text-green-600 hover:bg-green-50 rounded-lg transition-colors"
                    :title="t('sales.actions.call')"
                  >
                    <PhoneIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click.stop="handleQuickAction(lead, 'email')"
                    class="p-2 text-blue-600 hover:bg-blue-50 rounded-lg transition-colors"
                    :title="t('sales.actions.sendEmail')"
                  >
                    <EnvelopeIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click.stop="showLeadMenu(lead, $event)"
                    class="p-2 text-gray-400 hover:text-gray-600 rounded-lg hover:bg-gray-100"
                  >
                    <EllipsisVerticalIcon class="h-5 w-5" />
                  </button>
                </div>
              </div>
            </div>

            <!-- Mobile Info -->
            <div class="md:hidden mt-4 grid grid-cols-2 gap-4 pt-4 border-t border-gray-100">
              <div class="text-center">
                <div class="text-lg font-bold text-gray-900">{{ formatCurrency(lead.estimatedValue) }}</div>
                <div class="text-xs text-gray-500">{{ t('sales.value') }}</div>
              </div>
              <div class="text-center">
                <div class="text-sm font-medium" :class="getStageProgressColor(lead.stage)">
                  {{ getStageProgress(lead.stage) }}%
                </div>
                <div class="text-xs text-gray-500">{{ t('sales.progress') }}</div>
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
                  ? 'bg-emerald-600 text-white'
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
      <div v-if="!isLoading && currentStageLeads.length === 0" class="text-center py-12">
        <component :is="getEmptyStateIcon(activeStage)" class="mx-auto h-12 w-12 text-gray-400 mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">
          {{ t(`sales.emptyState.${activeStage}.title`) }}
        </h3>
        <p class="text-gray-500 mb-4">
          {{ t(`sales.emptyState.${activeStage}.description`) }}
        </p>
        <button
          v-if="activeStage === 'leads'"
          @click="showCreateLeadModal = true"
          class="btn btn-primary"
        >
          {{ t('sales.actions.createFirstLead') }}
        </button>
      </div>

      <!-- Performance Footer -->
      <template #footer>
        <div class="flex justify-between items-center text-xs text-gray-500">
          <div>
            {{ t('common.showing') }} {{ startIndex + 1 }} - {{ endIndex }} {{ t('common.of') }} {{ totalLeads }} {{ t('sales.leads') }}
          </div>
          <div v-if="performanceMetrics?.renderTime">
            {{ t('common.renderTime') }}: {{ performanceMetrics.renderTime }}ms
          </div>
        </div>
      </template>
    </SmartSection>

    <!-- Modals -->
    <CreateLeadModal
      v-if="showCreateLeadModal"
      @close="showCreateLeadModal = false"
      @created="handleLeadCreated"
    />

    <LeadDetailsModal
      v-if="selectedLead"
      :lead="selectedLead"
      @close="selectedLead = null"
      @updated="handleLeadUpdated"
      @stage-changed="handleStageChanged"
    />

    <!-- Context Menu -->
    <LeadContextMenu
      v-if="contextMenu.show"
      :lead="contextMenu.lead"
      :position="contextMenu.position"
      @close="contextMenu.show = false"
      @action="handleContextAction"
    />
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { debounce } from 'lodash-es'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { getDefaultCurrency } from '@/utils/currency'
import { salesService } from '@/services/salesService'
import type { Lead, LeadFilters } from '@/types/sales'

// Icons
import {
  CurrencyDollarIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ListBulletIcon,
  ViewBoardsIcon,
  EnvelopeIcon,
  PhoneIcon,
  TagIcon,
  EllipsisVerticalIcon,
  UserIcon,
  DocumentTextIcon,
  ChatBubbleLeftRightIcon,
  HandshakeIcon,
  DocumentCheckIcon,
  CheckCircleIcon,
  FireIcon,
  ExclamationTriangleIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'

// Components
import SmartRoleWrapper from '../SmartRoleWrapper.vue'
import SmartSection from '../SmartSection.vue'
import SmartBadge from '../SmartBadge.vue'
import LeadCard from './components/LeadCard.vue'
import LeadStageBadge from './components/LeadStageBadge.vue'
import LeadPriorityBadge from './components/LeadPriorityBadge.vue'
import CreateLeadModal from './modals/CreateLeadModal.vue'
import LeadDetailsModal from './modals/LeadDetailsModal.vue'
import LeadContextMenu from './components/LeadContextMenu.vue'

// Composables
const { t } = useRoleAwareI18n()

// State
const isLoading = ref(false)
const error = ref<string | null>(null)
const leads = ref<Lead[]>([])
const selectedLead = ref<Lead | null>(null)
const showCreateLeadModal = ref(false)
const viewMode = ref<'list' | 'pipeline'>('pipeline')
const activeStage = ref('leads')
const searchQuery = ref('')
const currentPage = ref(1)
const itemsPerPage = 20
const valueRangeFilter = ref('')

// Context menu
const contextMenu = reactive({
  show: false,
  lead: null as Lead | null,
  position: { x: 0, y: 0 }
})

// Filters
const filters = reactive<LeadFilters>({
  stage: '',
  leadSource: '',
  priority: '',
  minValue: undefined,
  maxValue: undefined,
  search: ''
})

const quickFilters = reactive({
  hot_leads: false,
  closing_soon: false,
  needs_follow_up: false
})

// Performance tracking
const performanceMetrics = ref({
  renderTime: 0,
  apiTime: 0,
  cacheHits: 0
})

// Pipeline stages configuration
const pipelineStages = ref([
  {
    id: 'leads',
    labelKey: 'sales.stages.leads',
    icon: UserIcon,
    badgeVariant: 'info',
    count: 0
  },
  {
    id: 'qualified',
    labelKey: 'sales.stages.qualified',
    icon: DocumentTextIcon,
    badgeVariant: 'warning',
    count: 0
  },
  {
    id: 'proposal',
    labelKey: 'sales.stages.proposal',
    icon: ChatBubbleLeftRightIcon,
    badgeVariant: 'info',
    count: 0
  },
  {
    id: 'negotiation',
    labelKey: 'sales.stages.negotiation',
    icon: HandshakeIcon,
    badgeVariant: 'warning',
    count: 0
  },
  {
    id: 'contract',
    labelKey: 'sales.stages.contract',
    icon: DocumentCheckIcon,
    badgeVariant: 'success',
    count: 0
  },
  {
    id: 'closed',
    labelKey: 'sales.stages.closed',
    icon: CheckCircleIcon,
    badgeVariant: 'success',
    count: 0
  }
])

// Computed properties
const filteredLeads = computed(() => {
  let result = leads.value

  // Apply search
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(lead =>
      lead.contactName.toLowerCase().includes(query) ||
      lead.email.toLowerCase().includes(query) ||
      (lead.phone && lead.phone.toLowerCase().includes(query)) ||
      (lead.property && lead.property.title.toLowerCase().includes(query))
    )
  }

  // Apply filters
  if (filters.stage) {
    result = result.filter(lead => lead.stage === filters.stage)
  }
  if (filters.leadSource) {
    result = result.filter(lead => lead.leadSource === filters.leadSource)
  }
  if (filters.priority) {
    result = result.filter(lead => lead.priority === filters.priority)
  }
  if (filters.minValue !== undefined) {
    result = result.filter(lead => lead.estimatedValue >= filters.minValue!)
  }
  if (filters.maxValue !== undefined) {
    result = result.filter(lead => lead.estimatedValue <= filters.maxValue!)
  }

  // Apply quick filters
  if (quickFilters.hot_leads) {
    result = result.filter(lead => lead.priority === 'hot')
  }
  if (quickFilters.closing_soon) {
    const thirtyDaysFromNow = new Date()
    thirtyDaysFromNow.setDate(thirtyDaysFromNow.getDate() + 30)
    result = result.filter(lead =>
      lead.expectedCloseDate && new Date(lead.expectedCloseDate) <= thirtyDaysFromNow
    )
  }
  if (quickFilters.needs_follow_up) {
    const threeDaysAgo = new Date()
    threeDaysAgo.setDate(threeDaysAgo.getDate() - 3)
    result = result.filter(lead =>
      new Date(lead.lastContactDate || lead.createdAt) <= threeDaysAgo
    )
  }

  return result
})

const currentStageLeads = computed(() => {
  return filteredLeads.value.filter(lead => lead.stage === activeStage.value)
})

const totalLeads = computed(() => {
  return viewMode.value === 'list' ? currentStageLeads.value.length : filteredLeads.value.length
})

const totalPages = computed(() => Math.ceil(currentStageLeads.value.length / itemsPerPage))

const paginatedLeads = computed(() => {
  if (viewMode.value === 'pipeline') return filteredLeads.value

  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return currentStageLeads.value.slice(start, end)
})

const startIndex = computed(() => (currentPage.value - 1) * itemsPerPage)
const endIndex = computed(() => Math.min(startIndex.value + itemsPerPage, currentStageLeads.value.length))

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

const pipelineStats = computed(() => {
  const stats = {
    leads: 0,
    qualified: 0,
    inNegotiation: 0,
    totalValue: 0
  }

  leads.value.forEach(lead => {
    if (lead.stage === 'leads') stats.leads++
    if (lead.stage === 'qualified') stats.qualified++
    if (['negotiation', 'contract'].includes(lead.stage)) stats.inNegotiation++
    stats.totalValue += lead.estimatedValue
  })

  // Update stage counts
  pipelineStages.value.forEach(stage => {
    stage.count = leads.value.filter(lead => lead.stage === stage.id).length
  })

  return stats
})

// Methods
const loadLeads = async () => {
  const startTime = performance.now()
  isLoading.value = true
  error.value = null

  try {
    const response = await salesService.getLeads(filters)
    leads.value = response.leads
    performanceMetrics.value.apiTime = performance.now() - startTime
  } catch (err) {
    error.value = t('sales.errors.loadFailed')
    console.error('Failed to load leads:', err)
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
  loadLeads()
}

const applyValueFilter = () => {
  if (valueRangeFilter.value) {
    if (valueRangeFilter.value === '10000000+') {
      filters.minValue = 10000000
      filters.maxValue = undefined
    } else {
      const [min, max] = valueRangeFilter.value.split('-').map(Number)
      filters.minValue = min
      filters.maxValue = max
    }
  } else {
    filters.minValue = undefined
    filters.maxValue = undefined
  }
  currentPage.value = 1
}

const applyQuickFilter = (filterType: keyof typeof quickFilters) => {
  quickFilters[filterType] = !quickFilters[filterType]
  currentPage.value = 1
}

const toggleViewMode = () => {
  viewMode.value = viewMode.value === 'list' ? 'pipeline' : 'list'
}

const selectLead = (lead: Lead) => {
  selectedLead.value = lead
}

const getLeadsByStage = (stageId: string) => {
  return filteredLeads.value.filter(lead => lead.stage === stageId)
}

const getStageValue = (stageId: string) => {
  return getLeadsByStage(stageId).reduce((total, lead) => total + lead.estimatedValue, 0)
}

const showLeadMenu = (lead: Lead, event: MouseEvent) => {
  contextMenu.lead = lead
  contextMenu.position = { x: event.clientX, y: event.clientY }
  contextMenu.show = true
}

const handleContextAction = (action: string) => {
  const lead = contextMenu.lead
  if (!lead) return

  switch (action) {
    case 'view':
      selectLead(lead)
      break
    case 'edit':
      selectedLead.value = lead
      break
    case 'advance_stage':
      handleLeadAction({ type: 'advance_stage', leadId: lead.id })
      break
    case 'call':
      handleQuickAction(lead, 'call')
      break
    case 'email':
      handleQuickAction(lead, 'email')
      break
  }

  contextMenu.show = false
}

const handleLeadAction = async (action: any) => {
  console.log('Lead action:', action)
  // Implementation for lead actions
}

const handleQuickAction = (lead: Lead, action: string) => {
  switch (action) {
    case 'call':
      if (lead.phone) {
        window.open(`tel:${lead.phone}`)
      }
      break
    case 'email':
      window.open(`mailto:${lead.email}`)
      break
  }
}

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

const handleRetry = () => {
  loadLeads()
}

const handleLeadCreated = (newLead: Lead) => {
  leads.value.unshift(newLead)
  showCreateLeadModal.value = false
}

const handleLeadUpdated = (updatedLead: Lead) => {
  const index = leads.value.findIndex(l => l.id === updatedLead.id)
  if (index !== -1) {
    leads.value[index] = updatedLead
  }
}

const handleStageChanged = (leadId: string, newStage: string) => {
  const lead = leads.value.find(l => l.id === leadId)
  if (lead) {
    lead.stage = newStage
  }
}

// Utility functions
const formatCurrency = (amount: number): string => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

const getPriorityColor = (priority: string): string => {
  switch (priority) {
    case 'hot': return 'bg-red-500'
    case 'warm': return 'bg-yellow-500'
    case 'cold': return 'bg-blue-500'
    default: return 'bg-gray-500'
  }
}

const getPriorityIcon = (priority: string) => {
  switch (priority) {
    case 'hot': return FireIcon
    case 'warm': return ExclamationTriangleIcon
    case 'cold': return ClockIcon
    default: return UserIcon
  }
}

const getStageProgress = (stage: string): number => {
  const progressMap = {
    leads: 0,
    qualified: 20,
    proposal: 40,
    negotiation: 60,
    contract: 80,
    closed: 100
  }
  return progressMap[stage] || 0
}

const getStageProgressColor = (stage: string): string => {
  const progress = getStageProgress(stage)
  if (progress >= 80) return 'text-green-600'
  if (progress >= 60) return 'text-yellow-600'
  if (progress >= 40) return 'text-blue-600'
  return 'text-gray-600'
}

const daysSinceLastContact = (lead: Lead): string => {
  const lastContact = new Date(lead.lastContactDate || lead.createdAt)
  const now = new Date()
  const diffTime = Math.abs(now.getTime() - lastContact.getTime())
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))
  return `${diffDays}d`
}

const getEmptyStateIcon = (stage: string) => {
  const icons = {
    leads: UserIcon,
    qualified: DocumentTextIcon,
    proposal: ChatBubbleLeftRightIcon,
    negotiation: HandshakeIcon,
    contract: DocumentCheckIcon,
    closed: CheckCircleIcon
  }
  return icons[stage] || UserIcon
}

// Watchers
watch(searchQuery, debouncedSearch)
watch(activeStage, () => {
  currentPage.value = 1
})

// Lifecycle
onMounted(() => {
  loadLeads()
})
</script>

<style scoped>
.btn {
  @apply px-4 py-2 rounded-lg font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2;
}

.btn-primary {
  @apply bg-emerald-600 text-white hover:bg-emerald-700 focus:ring-emerald-500;
}

.btn-outline {
  @apply border border-gray-300 text-gray-700 bg-white hover:bg-gray-50 focus:ring-emerald-500;
}

/* Custom scrollbar for pipeline board */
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