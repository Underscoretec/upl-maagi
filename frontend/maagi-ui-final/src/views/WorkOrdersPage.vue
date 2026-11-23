<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { maintenanceApi, type WorkOrder } from '@/services/maintenanceApi'
import { propertyApi } from '@/services/propertyApi'
import { useAuthStore } from '@/stores/auth'
import type { Property } from '@/types/property'
import { Wrench, Filter, Eye, Calendar, User, MapPin, AlertCircle, RefreshCw } from 'lucide-vue-next'
import DateTimeDisplay from '@/components/ui/DateTimeDisplay.vue'
import Icon from '@/components/ui/Icon.vue'
import FilterSheet from '@/components/ui/FilterSheet.vue'
import FilterSelect from '@/components/ui/FilterSelect.vue'
import type { FilterSelectOption } from '@/components/ui/FilterSelect.vue'
import ActiveFilterChips from '@/components/ui/ActiveFilterChips.vue'
import type { ActiveChip } from '@/components/ui/ActiveFilterChips.vue'
import SearchInput from '@/components/ui/SearchInput.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { toast } from '@/utils/toast'

const { t } = useTranslation()
const router = useRouter()

// State
const workOrders = ref<WorkOrder[]>([])
const properties = ref<Property[]>([])
const totalWorkOrders = ref(0)
const isLoading = ref(true)
const currentPage = ref(1)
const pageSize = ref(10)
const searchQuery = ref('')
const selectedStatus = ref('all')
const selectedPriority = ref('all')
const selectedPropertyId = ref<string | 'all'>('all')
const showFilterSheet = ref(false)

// Computed
const breadcrumbItems = computed(() => [
  { label: t('features.navigation.maintenance', 'Maintenance'), path: '/maintenance' },
  { label: t('maintenance.workOrders.title', 'Work Orders') },
])

// Status counts
const statusCounts = computed(() => {
  const counts: Record<string, number> = {
    all: workOrders.value.length,
    pending: 0,
    scheduled: 0,
    in_progress: 0,
    completed: 0,
    cancelled: 0,
    suspended: 0,
  }

  workOrders.value.forEach((order) => {
    const status = order.status
    if (counts[status] !== undefined) {
      counts[status] = (counts[status] || 0) + 1
    }
  })

  return counts
})

const filteredWorkOrders = computed(() => {
  let filtered = workOrders.value

  // Search filter
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(
      (order) =>
        order.title.toLowerCase().includes(query) ||
        order.description.toLowerCase().includes(query),
    )
  }

  // Status filter
  if (selectedStatus.value !== 'all') {
    filtered = filtered.filter((order) => order.status === selectedStatus.value)
  }

  // Priority filter
  if (selectedPriority.value !== 'all') {
    filtered = filtered.filter((order) => order.priority === selectedPriority.value)
  }

  // Property filter
  if (selectedPropertyId.value !== 'all') {
    filtered = filtered.filter((order) => order.property_id === selectedPropertyId.value)
  }

  return filtered
})

const paginatedWorkOrders = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return filteredWorkOrders.value.slice(start, end)
})

const totalPages = computed(() => Math.ceil(filteredWorkOrders.value.length / pageSize.value))

// Methods
const loadWorkOrders = async () => {
  isLoading.value = true
  try {
    const filters: any = {
      page: currentPage.value,
      page_size: pageSize.value,
    }

    if (selectedStatus.value !== 'all') {
      filters.status = selectedStatus.value
    }

    if (selectedPropertyId.value !== 'all') {
      filters.property_id = selectedPropertyId.value
    }

    const response = await maintenanceApi.listWorkOrders(filters)
    workOrders.value = response.work_orders || []
    totalWorkOrders.value = response.total || 0
  } catch (error) {
    console.error('Failed to load work orders:', error)
    workOrders.value = []
    toast.error({
      key: 'toasts.maintenance.loadWorkOrdersFailed',
      fallback: 'Failed to load work orders',
    })
  } finally {
    isLoading.value = false
  }
}

const loadProperties = async () => {
  try {
    const response = await propertyApi.getProperties({ page_size: 100 })
    properties.value = response.data.properties || []
  } catch (error) {
    console.error('Failed to load properties:', error)
    properties.value = []
  }
}

const formatCurrency = (amount?: number) => {
  if (!amount) return 'N/A'
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return `${f} FCFA`
}

const getStatusBadgeClass = (status: string) => {
  const statusClasses = {
    pending: 'bg-muted text-muted-foreground',
    scheduled: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    in_progress: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    completed: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    cancelled: 'bg-destructive/10 text-destructive',
    suspended: 'bg-orange-100 text-orange-700 dark:bg-orange-900 dark:text-orange-300',
  }
  return statusClasses[status as keyof typeof statusClasses] || statusClasses.pending
}

const getStatusLabel = (status: string) => {
  const labels: Record<string, string> = {
    pending: t('maintenance.workOrders.status.pending', 'Pending'),
    scheduled: t('maintenance.workOrders.status.scheduled', 'Scheduled'),
    in_progress: t('maintenance.workOrders.status.inProgress', 'In Progress'),
    completed: t('maintenance.workOrders.status.completed', 'Completed'),
    cancelled: t('maintenance.workOrders.status.cancelled', 'Cancelled'),
    suspended: t('maintenance.workOrders.status.suspended', 'Suspended'),
  }
  return labels[status] || status
}

const getPriorityBadgeClass = (priority: string) => {
  const priorityClasses = {
    low: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    medium: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    high: 'bg-orange-100 text-orange-700 dark:bg-orange-900 dark:text-orange-300',
    emergency: 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300',
  }
  return priorityClasses[priority as keyof typeof priorityClasses] || priorityClasses.medium
}

const getPriorityLabel = (priority: string) => {
  const labels: Record<string, string> = {
    low: t('maintenance.workOrders.priority.low', 'Low'),
    medium: t('maintenance.workOrders.priority.medium', 'Medium'),
    high: t('maintenance.workOrders.priority.high', 'High'),
    emergency: t('maintenance.workOrders.priority.emergency', 'Emergency'),
  }
  return labels[priority] || priority
}

const getPropertyName = (propertyId: string) => {
  const property = properties.value.find((p) => p.id === propertyId)
  return property?.title || propertyId.substring(0, 8)
}

const clearFilters = () => {
  selectedStatus.value = 'all'
  selectedPriority.value = 'all'
  selectedPropertyId.value = 'all'
  searchQuery.value = ''
  showFilterSheet.value = false
}

const workOrderStatusOptions: FilterSelectOption[] = [
  { value: 'all', label: t('common.all', 'All') },
  { value: 'pending', label: t('maintenance.workOrders.status.pending', 'Pending') },
  { value: 'scheduled', label: t('maintenance.workOrders.status.scheduled', 'Scheduled') },
  { value: 'in_progress', label: t('maintenance.workOrders.status.inProgress', 'In Progress') },
  { value: 'completed', label: t('maintenance.workOrders.status.completed', 'Completed') },
  { value: 'cancelled', label: t('maintenance.workOrders.status.cancelled', 'Cancelled') },
  { value: 'suspended', label: t('maintenance.workOrders.status.suspended', 'Suspended') },
]
const workOrderPriorityOptions: FilterSelectOption[] = [
  { value: 'all', label: t('common.all', 'All') },
  { value: 'low', label: t('maintenance.workOrders.priority.low', 'Low') },
  { value: 'medium', label: t('maintenance.workOrders.priority.medium', 'Medium') },
  { value: 'high', label: t('maintenance.workOrders.priority.high', 'High') },
  { value: 'emergency', label: t('maintenance.workOrders.priority.emergency', 'Emergency') },
]
const activeFilterChips = computed<ActiveChip[]>(() => {
  const chips: ActiveChip[] = []
  if (selectedStatus.value !== 'all') {
    const label = workOrderStatusOptions.find((o) => o.value === selectedStatus.value)?.label ?? selectedStatus.value
    chips.push({ id: 'status', label: 'Status', summary: `Status: ${label}` })
  }
  if (selectedPriority.value !== 'all') {
    const label = workOrderPriorityOptions.find((o) => o.value === selectedPriority.value)?.label ?? selectedPriority.value
    chips.push({ id: 'priority', label: 'Priority', summary: `Priority: ${label}` })
  }
  if (selectedPropertyId.value !== 'all') chips.push({ id: 'property', label: 'Property', summary: 'Property selected' })
  return chips
})
const removeFilterChip = (id: string) => {
  if (id === 'status') selectedStatus.value = 'all'
  else if (id === 'priority') selectedPriority.value = 'all'
  else if (id === 'property') selectedPropertyId.value = 'all'
}

const viewWorkOrder = (id: string) => {
  router.push(`/maintenance/work-orders/${id}`)
}

const viewMaintenanceRequest = (requestId: string) => {
  router.push(`/maintenance/requests/${requestId}`)
}

onMounted(async () => {
  await Promise.all([loadWorkOrders(), loadProperties()])
})
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <PageHeader
      :title="t('maintenance.workOrders.title', 'Work Orders')"
      :description="`${totalWorkOrders} ${totalWorkOrders === 1 ? t('maintenance.workOrders.singular', 'Work Order') : t('maintenance.workOrders.plural', 'Work Orders')}`"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <button
          @click="showFilterSheet = true"
          class="inline-flex items-center justify-center whitespace-nowrap rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 border border-input bg-background hover:bg-accent hover:text-accent-foreground h-10 px-4 py-2 gap-2"
        >
          <Filter class="h-4 w-4" />
          {{ t('common.buttons.filter', 'Filter') }}
        </button>
      </template>
    </PageHeader>

    <!-- Status Summary Cards -->
    <div class="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-7 gap-3 mb-6">
      <button
        @click="selectedStatus = 'all'"
        :class="[
          'p-3 rounded-lg border transition-colors text-left',
          selectedStatus === 'all'
            ? 'bg-primary/10 border-primary text-primary'
            : 'bg-card border-border hover:bg-accent/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.all }}</div>
        <div class="text-xs text-muted-foreground">{{ t('common.all', 'All') }}</div>
      </button>
      <button
        @click="selectedStatus = 'pending'"
        :class="[
          'p-3 rounded-lg border transition-colors text-left',
          selectedStatus === 'pending'
            ? 'bg-yellow-100 dark:bg-yellow-900/20 border-yellow-500 text-yellow-700 dark:text-yellow-400'
            : 'bg-card border-border hover:bg-accent/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.pending }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.workOrders.status.pending', 'Pending') }}</div>
      </button>
      <button
        @click="selectedStatus = 'scheduled'"
        :class="[
          'p-3 rounded-lg border transition-colors text-left',
          selectedStatus === 'scheduled'
            ? 'bg-primary-100 dark:bg-primary-700/20 border-primary-500 text-primary-700 dark:text-primary-400'
            : 'bg-card border-border hover:bg-accent/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.scheduled }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.workOrders.status.scheduled', 'Scheduled') }}</div>
      </button>
      <button
        @click="selectedStatus = 'in_progress'"
        :class="[
          'p-3 rounded-lg border transition-colors text-left',
          selectedStatus === 'in_progress'
            ? 'bg-orange-100 dark:bg-orange-900/20 border-orange-500 text-orange-700 dark:text-orange-400'
            : 'bg-card border-border hover:bg-accent/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.in_progress }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.workOrders.status.inProgress', 'In Progress') }}</div>
      </button>
      <button
        @click="selectedStatus = 'completed'"
        :class="[
          'p-3 rounded-lg border transition-colors text-left',
          selectedStatus === 'completed'
            ? 'bg-green-100 dark:bg-green-900/20 border-green-500 text-green-700 dark:text-green-400'
            : 'bg-card border-border hover:bg-accent/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.completed }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.workOrders.status.completed', 'Completed') }}</div>
      </button>
      <button
        @click="selectedStatus = 'cancelled'"
        :class="[
          'p-3 rounded-lg border transition-colors text-left',
          selectedStatus === 'cancelled'
            ? 'bg-red-100 dark:bg-red-900/20 border-red-500 text-red-700 dark:text-red-400'
            : 'bg-card border-border hover:bg-accent/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.cancelled }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.workOrders.status.cancelled', 'Cancelled') }}</div>
      </button>
      <button
        @click="selectedStatus = 'suspended'"
        :class="[
          'p-3 rounded-lg border transition-colors text-left',
          selectedStatus === 'suspended'
            ? 'bg-orange-100 dark:bg-orange-900/20 border-orange-500 text-orange-700 dark:text-orange-400'
            : 'bg-card border-border hover:bg-accent/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.suspended }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.workOrders.status.suspended', 'Suspended') }}</div>
      </button>
    </div>

    <!-- Search and Filters -->
    <div class="bg-card border border-zinc-200/60 rounded-lg p-4 mb-6">
      <div class="flex flex-col sm:flex-row gap-4">
        <div class="flex-1">
          <SearchInput
            v-model="searchQuery"
            :placeholder="t('maintenance.workOrders.searchPlaceholder', 'Search work orders...')"
          />
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-4 border-zinc-300 border-t-primary"></div>
    </div>

    <!-- Empty State -->
    <div
      v-else-if="!isLoading && filteredWorkOrders.length === 0"
      class="text-center py-12 bg-card border border-zinc-200/60 rounded-lg"
    >
      <Wrench class="w-16 h-16 text-muted-foreground mx-auto mb-4" />
      <h3 class="text-lg font-semibold text-foreground mb-2">
        {{ t('maintenance.workOrders.empty', 'No Work Orders') }}
      </h3>
      <p class="text-muted-foreground mb-4">
        {{ t('maintenance.workOrders.emptyDescription', 'No work orders found matching your filters.') }}
      </p>
      <button
        v-if="selectedStatus !== 'all' || selectedPriority !== 'all' || selectedPropertyId !== 'all' || searchQuery"
        @click="clearFilters"
        class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md border border-zinc-200/60 hover:bg-accent transition-colors"
      >
        {{ t('features.properties.filters.clearFilters', 'Clear Filters') }}
      </button>
    </div>

    <!-- Work Orders List -->
    <div v-else class="space-y-4">
      <div
        v-for="order in paginatedWorkOrders"
        :key="order.id"
        class="bg-card border border-zinc-200/60 rounded-lg p-6 transition-shadow"
      >
        <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
          <!-- Left: Order Info -->
          <div class="flex-1">
            <div class="flex items-start gap-4 mb-3">
              <div class="flex-1">
                <div class="flex items-center gap-3 mb-2">
                  <h3 class="text-lg font-semibold text-foreground">{{ order.title }}</h3>
                  <span
                    :class="[
                      'px-2 py-1 rounded-full text-xs font-medium',
                      getStatusBadgeClass(order.status),
                    ]"
                  >
                    {{ getStatusLabel(order.status) }}
                  </span>
                  <span
                    :class="[
                      'px-2 py-1 rounded-full text-xs font-medium',
                      getPriorityBadgeClass(order.priority),
                    ]"
                  >
                    {{ getPriorityLabel(order.priority) }}
                  </span>
                </div>
                <p class="text-sm text-muted-foreground mb-3 truncate max-w-full" :title="order.description">
                  {{ order.description }}
                </p>
                <div class="flex flex-wrap items-center gap-4 text-sm text-muted-foreground">
                  <div class="flex items-center gap-2">
                    <MapPin class="w-4 h-4" />
                    <span>{{ getPropertyName(order.property_id) }}</span>
                  </div>
                  <div v-if="order.contractor_id" class="flex items-center gap-2">
                    <User class="w-4 h-4" />
                    <span>{{ t('maintenance.workOrders.contractor', 'Contractor') }}: {{ order.contractor_id.substring(0, 8) }}...</span>
                  </div>
                  <div v-if="order.scheduled_date" class="flex flex-wrap items-center gap-2">
                    <span class="text-zinc-500 text-sm">{{ t('maintenance.workOrders.scheduled', 'Scheduled') }}:</span>
                    <DateTimeDisplay :value="order.scheduled_date" />
                  </div>
                  <div v-if="order.budget" class="flex items-center gap-2">
                    <Icon icon="mdi:currency-usd" :size="16" />
                    <span>{{ t('maintenance.workOrders.budget', 'Budget') }}: {{ formatCurrency(order.budget) }}</span>
                  </div>
                  <div v-if="order.actual_cost" class="flex items-center gap-2">
                    <Icon icon="mdi:receipt" :size="16" />
                    <span>{{ t('maintenance.workOrders.actualCost', 'Actual Cost') }}: {{ formatCurrency(order.actual_cost) }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Right: Actions -->
          <div class="flex items-center gap-2">
            <button
              v-if="order.request_id"
              @click="viewMaintenanceRequest(order.request_id)"
              class="inline-flex items-center gap-2 px-3 py-2 text-sm font-medium rounded-md border border-zinc-200/60 hover:bg-accent transition-colors"
              :title="t('maintenance.workOrders.viewRequest', 'View Maintenance Request')"
            >
              <AlertCircle class="w-4 h-4" />
              <span class="hidden sm:inline">{{ t('maintenance.workOrders.viewRequest', 'View Request') }}</span>
            </button>
            <button
              @click="viewWorkOrder(order.id)"
              class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
            >
              <Eye class="w-4 h-4" />
              <span>{{ t('common.view', 'View') }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="flex items-center justify-between pt-4">
        <div class="text-sm text-muted-foreground">
          <span class="hidden sm:inline">{{ t('common.pagination.showing', 'Showing') }} {{ (currentPage - 1) * pageSize + 1 }} - {{ Math.min(currentPage * pageSize, filteredWorkOrders.length) }} {{ t('common.pagination.of', 'of') }} {{ filteredWorkOrders.length }}</span>
          <span class="sm:hidden">{{ filteredWorkOrders.length }} total</span>
        </div>
        <div class="flex items-center gap-2">
          <button
            @click="currentPage = Math.max(1, currentPage - 1)"
            :disabled="currentPage === 1"
            class="px-3 py-2 text-sm font-medium rounded-md border border-zinc-200/60 hover:bg-accent transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ t('common.pagination.previous', 'Previous') }}
          </button>
          <span class="sm:hidden text-xs text-zinc-500 font-mono">{{ currentPage }}/{{ totalPages }}</span>
          <button
            @click="currentPage = Math.min(totalPages, currentPage + 1)"
            :disabled="currentPage === totalPages"
            class="px-3 py-2 text-sm font-medium rounded-md border border-zinc-200/60 hover:bg-accent transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ t('common.pagination.next', 'Next') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Filter Sheet - Premium: active summary, chips, footer Clear + Apply -->
    <FilterSheet
      :is-open="showFilterSheet"
      :result-count="filteredWorkOrders.length"
      :show-clear-in-footer="true"
      @close="showFilterSheet = false"
      @apply="showFilterSheet = false"
      @clear="clearFilters"
    >
      <template #summary>
        <ActiveFilterChips :chips="activeFilterChips" @remove="removeFilterChip" />
      </template>
      <div class="grid grid-cols-1 gap-5 sm:grid-cols-2">
        <FilterSelect
          v-model="selectedStatus"
          :options="workOrderStatusOptions"
          :label="t('maintenance.workOrders.filters.status', 'Status')"
          all-value="all"
          :placeholder="$t('common.all')"
        />
        <FilterSelect
          v-model="selectedPriority"
          :options="workOrderPriorityOptions"
          :label="t('maintenance.workOrders.filters.priority', 'Priority')"
          all-value="all"
          :placeholder="$t('common.all')"
        />
      </div>
      <div class="mt-5">
        <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('maintenance.workOrders.filters.property', 'Property') }}</label>
        <select
          v-model="selectedPropertyId"
          class="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary/20"
        >
          <option value="all">{{ t('common.all', 'All') }}</option>
          <option v-for="property in properties" :key="property.id" :value="property.id">
            {{ property.title }}
          </option>
        </select>
      </div>
    </FilterSheet>
  </div>
</template>
