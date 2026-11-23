<template>
  <div class="space-y-4">
    <!-- Advanced Filters -->
    <div v-if="showFilters" class="card p-4">
      <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
        <!-- Owner Type Filter -->
        <div>
          <label class="label">{{ $t('owner.type') }}</label>
          <select v-model="filters.ownerType" @change="applyFilters" class="input">
            <option value="">{{ $t('common.general.all') }}</option>
            <option value="individual">{{ $t('owner.individual') }}</option>
            <option value="corporate">{{ $t('owner.corporate') }}</option>
          </select>
        </div>

        <!-- Payment Status Filter -->
        <div>
          <label class="label">{{ $t('owner.financial.paymentStatus') }}</label>
          <select v-model="filters.paymentStatus" @change="applyFilters" class="input">
            <option value="">{{ $t('common.general.all') }}</option>
            <option value="pending">{{ $t('owner.financial.pending') }}</option>
            <option value="processing">{{ $t('owner.financial.processing') }}</option>
            <option value="completed">{{ $t('owner.financial.completed') }}</option>
            <option value="overdue">{{ $t('owner.financial.overdue') }}</option>
          </select>
        </div>

        <!-- Payment Wave Filter -->
        <div>
          <label class="label">{{ $t('owner.financial.paymentWave') }}</label>
          <select v-model="filters.paymentWave" @change="applyFilters" class="input">
            <option value="">{{ $t('common.general.all') }}</option>
            <option value="1">{{ $t('owner.financial.wave1') }}</option>
            <option value="2">{{ $t('owner.financial.wave2') }}</option>
          </select>
        </div>

        <!-- Min Properties Filter -->
        <div>
          <label class="label">{{ $t('owner.minProperties') }}</label>
          <input
            v-model.number="filters.minProperties"
            type="number"
            min="0"
            class="input"
            :placeholder="$t('common.general.all')"
            @input="debounceFilter"
          />
        </div>
      </div>

      <!-- Clear Filters -->
      <div class="mt-4 flex justify-end">
        <button
          type="button"
          @click="clearFilters"
          class="text-sm text-gray-500 hover:text-gray-700"
        >
          {{ $t('common.clearFilters') }}
        </button>
      </div>
    </div>

    <!-- Table -->
    <div class="card overflow-hidden">
      <!-- Table Header -->
      <div class="px-6 py-4 border-b border-gray-200 bg-gray-50">
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-medium text-gray-900">
            {{ $t('owner.listTitle') }}
            <span v-if="totalOwners > 0" class="text-sm font-normal text-gray-500">
              ({{ totalOwners }} {{ $t('common.items') }})
            </span>
          </h3>

          <button
            @click="$emit('toggle-filters')"
            :class="['p-2 rounded-md', showFilters ? 'bg-primary-100 text-primary-600' : 'text-gray-400 hover:text-gray-600']"
          >
            <FunnelIcon class="h-5 w-5" />
          </button>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="p-8 text-center">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
        <p class="mt-2 text-sm text-gray-500">{{ $t('common.loading') }}</p>
      </div>

      <!-- Empty State -->
      <div v-else-if="filteredOwners.length === 0" class="p-8 text-center">
        <UsersIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('owner.noOwnersFound') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('owner.noOwnersDescription') }}</p>
      </div>

      <!-- Table Content -->
      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <!-- Checkbox -->
              <th class="table-header w-12">
                <input
                  type="checkbox"
                  :checked="allSelected"
                  @change="toggleSelectAll"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
              </th>

              <!-- Name -->
              <th class="table-header cursor-pointer" @click="handleSort('name')">
                <div class="flex items-center">
                  {{ $t('owner.name') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>

              <!-- Type -->
              <th class="table-header cursor-pointer" @click="handleSort('type')">
                <div class="flex items-center">
                  {{ $t('owner.type') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>

              <!-- Properties -->
              <th class="table-header cursor-pointer" @click="handleSort('properties')">
                <div class="flex items-center">
                  {{ $t('owner.properties') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>

              <!-- Monthly Revenue -->
              <th class="table-header cursor-pointer" @click="handleSort('revenue')">
                <div class="flex items-center">
                  {{ $t('owner.financial.monthlyRevenue') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>

              <!-- Payment Status -->
              <th class="table-header">
                {{ $t('owner.financial.paymentStatus') }}
              </th>

              <!-- Next Payment -->
              <th class="table-header cursor-pointer" @click="handleSort('nextPayment')">
                <div class="flex items-center">
                  {{ $t('owner.financial.nextPayment') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>

              <!-- Actions -->
              <th class="table-header">{{ $t('common.actions.viewDetails') }}</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="owner in paginatedOwners"
              :key="owner.id"
              :class="[
                'transition-colors cursor-pointer',
                selectedOwnerIds.has(owner.id)
                  ? 'bg-primary-50 hover:bg-primary-100'
                  : 'hover:bg-gray-50'
              ]"
            >
              <!-- Checkbox -->
              <td class="table-cell w-12">
                <input
                  type="checkbox"
                  :checked="selectedOwnerIds.has(owner.id)"
                  @change="toggleOwnerSelection(owner.id)"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
              </td>

              <!-- Name -->
              <td class="table-cell">
                <div class="flex items-center">
                  <div class="h-10 w-10 flex-shrink-0 rounded-full bg-primary-600 flex items-center justify-center">
                    <span class="text-sm font-medium text-white">
                      {{ getOwnerInitials(owner) }}
                    </span>
                  </div>
                  <div class="ml-4">
                    <div class="text-sm font-medium text-gray-900">
                      {{ getOwnerDisplayName(owner) }}
                    </div>
                    <div class="text-sm text-gray-500">
                      {{ owner.email }}
                    </div>
                  </div>
                </div>
              </td>

              <!-- Type -->
              <td class="table-cell">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="owner.ownerType === 'individual'
                    ? 'bg-green-100 text-green-800'
                    : 'bg-blue-100 text-blue-800'"
                >
                  {{ owner.ownerType === 'individual' ? $t('owner.individual') : $t('owner.corporate') }}
                </span>
              </td>

              <!-- Properties Count -->
              <td class="table-cell">
                <div class="text-sm font-medium text-gray-900">
                  {{ owner.properties_count || owner.propertiesCount || 0 }}
                </div>
              </td>

              <!-- Monthly Revenue -->
              <td class="table-cell">
                <div class="text-sm font-medium text-gray-900">
                  {{ formatCurrency(owner.monthlyRevenue || 0) }}
                </div>
              </td>

              <!-- Payment Status -->
              <td class="table-cell">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getPaymentStatusClass(owner.paymentStatus)"
                >
                  {{ getPaymentStatusLabel(owner.paymentStatus) }}
                </span>
              </td>

              <!-- Next Payment -->
              <td class="table-cell">
                <div class="text-sm text-gray-900">
                  {{ formatNextPayment(owner.paymentWave) }}
                </div>
                <div class="text-xs text-gray-500">
                  {{ owner.paymentWave === 1 ? $t('owner.financial.wave1') : $t('owner.financial.wave2') }}
                </div>
              </td>

              <!-- Actions -->
              <td class="table-cell">
                <div class="flex items-center space-x-2">
                  <button
                    @click="$emit('view-owner', owner)"
                    class="p-2 text-primary-600 hover:text-primary-900 hover:bg-primary-50 rounded-full transition-colors"
                    :title="$t('common.actions.viewDetails')"
                  >
                    <EyeIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click="$emit('view-financial', owner)"
                    class="p-2 text-green-600 hover:text-green-900 hover:bg-green-50 rounded-full transition-colors"
                    :title="$t('owner.financial.viewSummary')"
                  >
                    <CurrencyDollarIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click="$emit('generate-statement', owner)"
                    class="p-2 text-blue-600 hover:text-blue-900 hover:bg-blue-50 rounded-full transition-colors"
                    :title="$t('owner.financial.generateStatement')"
                  >
                    <DocumentTextIcon class="h-4 w-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="px-6 py-4 border-t border-gray-200 bg-gray-50">
        <div class="flex items-center justify-between">
          <div class="text-sm text-gray-700">
            {{ $t('common.pagination.showingItems', { start: startItem, end: endItem, total: totalOwners }) }}
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="previousPage"
              :disabled="currentPage === 1"
              class="btn-outline"
              :class="{ 'opacity-50 cursor-not-allowed': currentPage === 1 }"
            >
              {{ $t('common.pagination.previous') }}
            </button>
            <span class="text-sm text-gray-700">
              {{ $t('common.pagination.page') }} {{ currentPage }} {{ $t('common.pagination.of') }} {{ totalPages }}
            </span>
            <button
              @click="nextPage"
              :disabled="currentPage === totalPages"
              class="btn-outline"
              :class="{ 'opacity-50 cursor-not-allowed': currentPage === totalPages }"
            >
              {{ $t('common.pagination.next') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  UsersIcon,
  FunnelIcon,
  ChevronUpDownIcon,
  EyeIcon,
  CurrencyDollarIcon,
  DocumentTextIcon
} from '@heroicons/vue/24/outline'
import type { Owner } from '@/types/owner'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

interface Props {
  owners: Owner[]
  loading?: boolean
  showFilters?: boolean
}

interface Emits {
  (e: 'toggle-filters'): void
  (e: 'view-owner', owner: Owner): void
  (e: 'view-financial', owner: Owner): void
  (e: 'generate-statement', owner: Owner): void
  (e: 'selection-change', selectedIds: string[]): void
}

const props = withDefaults(defineProps<Props>(), {
  owners: () => [],
  loading: false,
  showFilters: false
})

const emit = defineEmits<Emits>()

const { t } = useI18n()

// State
const filters = ref({
  ownerType: '',
  paymentStatus: '',
  paymentWave: '',
  minProperties: undefined as number | undefined
})

const sortBy = ref<string>('name')
const sortOrder = ref<'asc' | 'desc'>('asc')
const selectedOwnerIds = ref<Set<string>>(new Set())
const currentPage = ref(1)
const itemsPerPage = ref(10)

// Filter timeout for debounce
let filterTimeout: ReturnType<typeof setTimeout> | null = null

// Computed
const filteredOwners = computed(() => {
  let result = [...props.owners]

  // Apply filters
  if (filters.value.ownerType) {
    result = result.filter(o => o.ownerType === filters.value.ownerType)
  }
  if (filters.value.paymentStatus) {
    result = result.filter(o => o.paymentStatus === filters.value.paymentStatus)
  }
  if (filters.value.paymentWave) {
    result = result.filter(o => o.paymentWave === parseInt(filters.value.paymentWave))
  }
  if (filters.value.minProperties !== undefined && filters.value.minProperties > 0) {
    result = result.filter(o => ((o.properties_count || o.propertiesCount) || 0) >= (filters.value.minProperties || 0))
  }

  // Apply sorting
  result.sort((a, b) => {
    let aVal: any
    let bVal: any

    switch (sortBy.value) {
      case 'name':
        aVal = getOwnerDisplayName(a).toLowerCase()
        bVal = getOwnerDisplayName(b).toLowerCase()
        break
      case 'type':
        aVal = a.ownerType
        bVal = b.ownerType
        break
      case 'properties':
        aVal = a.properties_count || a.propertiesCount || 0
        bVal = b.properties_count || b.propertiesCount || 0
        break
      case 'revenue':
        aVal = a.monthlyRevenue || 0
        bVal = b.monthlyRevenue || 0
        break
      case 'nextPayment':
        aVal = a.paymentWave || 0
        bVal = b.paymentWave || 0
        break
      default:
        return 0
    }

    if (aVal < bVal) return sortOrder.value === 'asc' ? -1 : 1
    if (aVal > bVal) return sortOrder.value === 'asc' ? 1 : -1
    return 0
  })

  return result
})

const totalOwners = computed(() => filteredOwners.value.length)
const totalPages = computed(() => Math.ceil(totalOwners.value / itemsPerPage.value))

const paginatedOwners = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage.value
  const end = start + itemsPerPage.value
  return filteredOwners.value.slice(start, end)
})

const allSelected = computed(() => {
  if (paginatedOwners.value.length === 0) return false
  return paginatedOwners.value.every(o => selectedOwnerIds.value.has(o.id))
})

const startItem = computed(() => {
  return totalOwners.value === 0 ? 0 : (currentPage.value - 1) * itemsPerPage.value + 1
})

const endItem = computed(() => {
  return Math.min(currentPage.value * itemsPerPage.value, totalOwners.value)
})

// Methods
function handleSort(field: string) {
  if (sortBy.value === field) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortBy.value = field
    sortOrder.value = 'asc'
  }
}

function toggleOwnerSelection(ownerId: string) {
  if (selectedOwnerIds.value.has(ownerId)) {
    selectedOwnerIds.value.delete(ownerId)
  } else {
    selectedOwnerIds.value.add(ownerId)
  }
  emitSelectionChange()
}

function toggleSelectAll() {
  if (allSelected.value) {
    paginatedOwners.value.forEach(o => selectedOwnerIds.value.delete(o.id))
  } else {
    paginatedOwners.value.forEach(o => selectedOwnerIds.value.add(o.id))
  }
  emitSelectionChange()
}

function emitSelectionChange() {
  emit('selection-change', Array.from(selectedOwnerIds.value))
}

function applyFilters() {
  currentPage.value = 1 // Reset to first page when filtering
}

function debounceFilter() {
  if (filterTimeout) {
    clearTimeout(filterTimeout)
  }
  filterTimeout = setTimeout(() => {
    applyFilters()
  }, 500)
}

function clearFilters() {
  filters.value = {
    ownerType: '',
    paymentStatus: '',
    paymentWave: '',
    minProperties: undefined
  }
  applyFilters()
}

function previousPage() {
  if (currentPage.value > 1) {
    currentPage.value--
  }
}

function nextPage() {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
  }
}

// Non-individual owner types that use companyName instead of firstName/lastName
const nonIndividualTypes = ['corporate', 'company', 'trust', 'partnership', 'joint_tenancy']

function getOwnerDisplayName(owner: Owner): string {
  // Handle non-individual types (company, trust, partnership, joint_tenancy)
  if (nonIndividualTypes.includes(owner.ownerType)) {
    return owner.companyName || 'Company Name Not Available'
  }
  if (owner.firstName || owner.lastName) {
    return `${owner.firstName || ''} ${owner.lastName || ''}`.trim()
  }
  return 'Name Not Available'
}

function getOwnerInitials(owner: Owner): string {
  // Handle non-individual types (company, trust, partnership, joint_tenancy)
  if (nonIndividualTypes.includes(owner.ownerType)) {
    const companyName = owner.companyName || ''
    const words = companyName.split(' ')
    if (words.length >= 2) {
      return `${words[0][0] || ''}${words[1][0] || ''}`.toUpperCase()
    }
    return (companyName[0] || owner.email?.[0] || '?').toUpperCase()
  }
  const firstInitial = owner.firstName?.[0] || ''
  const lastInitial = owner.lastName?.[0] || ''
  if (firstInitial || lastInitial) {
    return `${firstInitial}${lastInitial}`.toUpperCase()
  }
  return (owner.email?.[0] || '?').toUpperCase()
}

function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0
  }).format(amount)
}

function getPaymentStatusClass(status: string): string {
  const classes: Record<string, string> = {
    pending: 'bg-yellow-100 text-yellow-800',
    processing: 'bg-blue-100 text-blue-800',
    completed: 'bg-green-100 text-green-800',
    overdue: 'bg-red-100 text-red-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function getPaymentStatusLabel(status: string): string {
  return t(`owner.financial.${status}` as any) || status
}

function formatNextPayment(wave: number): string {
  const today = new Date()
  const year = today.getFullYear()
  const month = today.getMonth()

  // Determine next payment date
  const paymentDay = wave === 1 ? 11 : 20
  let paymentDate = new Date(year, month, paymentDay)

  // If the payment day has passed this month, use next month
  if (paymentDate < today) {
    paymentDate = new Date(year, month + 1, paymentDay)
  }

  return formatCalendarDate(new Date(Date.UTC(paymentDate.getFullYear(), paymentDate.getMonth(), paymentDate.getDate())), { format: { month: 'short', day: 'numeric', year: 'numeric' } })
}
</script>

<style scoped>
.table-header {
  @apply px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider;
}

.table-cell {
  @apply px-6 py-4 whitespace-nowrap;
}
</style>
