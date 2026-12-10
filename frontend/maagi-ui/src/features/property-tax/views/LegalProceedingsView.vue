<template>
  <div class="p-6">
    <!-- Header -->
    <div class="mb-6 flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('propertyTax.legalProceedings') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          Track and manage tax-related legal proceedings against property owners
        </p>
      </div>
      <button @click="showNewProceedingModal = true" class="btn-primary">
        <PlusIcon class="h-4 w-4 mr-2" />
        New Proceeding
      </button>
    </div>

    <!-- Filters -->
    <div class="mb-6 bg-white shadow rounded-lg p-4">
      <div class="flex flex-wrap items-center gap-4">
        <!-- Year -->
        <select v-model="filters.year" class="input w-32" @change="fetchProceedings">
          <option v-for="year in availableYears" :key="year" :value="year">
            {{ year }}
          </option>
        </select>

        <!-- Type -->
        <select v-model="filters.type" class="input w-48" @change="fetchProceedings">
          <option value="">All Types</option>
          <option v-for="pType in proceedingTypes" :key="pType.value" :value="pType.value">
            {{ pType.label }}
          </option>
        </select>

        <!-- Status -->
        <select v-model="filters.status" class="input w-36" @change="fetchProceedings">
          <option value="">All Status</option>
          <option value="active">Active</option>
          <option value="appeal">Appeal</option>
          <option value="resolved">Resolved</option>
          <option value="dismissed">Dismissed</option>
        </select>

        <!-- Search -->
        <div class="flex-1 min-w-[200px]">
          <div class="relative">
            <input
              v-model="filters.search"
              type="text"
              placeholder="Search by owner or property..."
              class="input pl-10 w-full"
              @input="debouncedSearch"
            >
            <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400" />
          </div>
        </div>
      </div>
    </div>

    <!-- Summary Stats -->
    <div class="mb-6 grid grid-cols-1 md:grid-cols-4 gap-4">
      <div class="bg-white shadow rounded-lg p-4">
        <div class="flex items-center">
          <div class="flex-shrink-0 p-2 rounded-lg bg-red-100">
            <ScaleIcon class="h-6 w-6 text-red-600" />
          </div>
          <div class="ml-4">
            <div class="text-sm font-medium text-gray-500">Active Proceedings</div>
            <div class="text-2xl font-semibold text-gray-900">{{ stats.active }}</div>
          </div>
        </div>
      </div>
      <div class="bg-white shadow rounded-lg p-4">
        <div class="flex items-center">
          <div class="flex-shrink-0 p-2 rounded-lg bg-yellow-100">
            <ClockIcon class="h-6 w-6 text-yellow-600" />
          </div>
          <div class="ml-4">
            <div class="text-sm font-medium text-gray-500">Under Appeal</div>
            <div class="text-2xl font-semibold text-gray-900">{{ stats.appeal }}</div>
          </div>
        </div>
      </div>
      <div class="bg-white shadow rounded-lg p-4">
        <div class="flex items-center">
          <div class="flex-shrink-0 p-2 rounded-lg bg-green-100">
            <CheckCircleIcon class="h-6 w-6 text-green-600" />
          </div>
          <div class="ml-4">
            <div class="text-sm font-medium text-gray-500">Resolved</div>
            <div class="text-2xl font-semibold text-gray-900">{{ stats.resolved }}</div>
          </div>
        </div>
      </div>
      <div class="bg-white shadow rounded-lg p-4">
        <div class="flex items-center">
          <div class="flex-shrink-0 p-2 rounded-lg bg-gray-100">
            <CurrencyDollarIcon class="h-6 w-6 text-gray-600" />
          </div>
          <div class="ml-4">
            <div class="text-sm font-medium text-gray-500">Total Amount at Stake</div>
            <div class="text-2xl font-semibold text-gray-900">{{ formatMoney(stats.totalAmount) }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Proceedings Table -->
    <div class="bg-white shadow rounded-lg overflow-hidden">
      <div class="px-6 py-4 border-b border-gray-200">
        <h2 class="text-lg font-medium text-gray-900">
          {{ filters.status === 'active' ? 'Active' : 'All' }} Proceedings ({{ filteredProceedings.length }})
        </h2>
      </div>
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider w-12">
                #
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Type
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Owner
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Property
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                Amount
              </th>
              <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                Status
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Date
              </th>
              <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider w-20">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="(proceeding, index) in paginatedProceedings"
              :key="proceeding.id"
              class="hover:bg-gray-50"
            >
              <td class="px-4 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ (currentPage - 1) * pageSize + index + 1 }}
              </td>
              <td class="px-4 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <span :class="getProceedingIcon(proceeding.type).class" class="mr-2">
                    {{ getProceedingIcon(proceeding.type).icon }}
                  </span>
                  <div>
                    <div class="text-sm font-medium text-gray-900">{{ getProceedingLabel(proceeding.type) }}</div>
                    <div class="text-xs text-gray-500">{{ getProceedingFrench(proceeding.type) }}</div>
                  </div>
                </div>
              </td>
              <td class="px-4 py-4 whitespace-nowrap">
                <div class="text-sm font-medium text-gray-900">{{ proceeding.ownerName }}</div>
                <div class="text-xs text-gray-500">{{ proceeding.ownerCode }}</div>
              </td>
              <td class="px-4 py-4 whitespace-nowrap">
                <div class="text-sm text-gray-900">{{ proceeding.propertyName }}</div>
                <div class="text-xs text-gray-500">{{ proceeding.taxCenter }}</div>
              </td>
              <td class="px-4 py-4 whitespace-nowrap text-sm text-gray-900 text-right font-medium">
                {{ formatMoney(proceeding.amount) }}
              </td>
              <td class="px-4 py-4 whitespace-nowrap text-center">
                <span
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                  :class="getStatusClass(proceeding.status)"
                >
                  {{ getStatusLabel(proceeding.status) }}
                </span>
              </td>
              <td class="px-4 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ formatDate(proceeding.initiatedDate) }}
              </td>
              <td class="px-4 py-4 whitespace-nowrap text-center">
                <div class="flex items-center justify-center space-x-1">
                  <button
                    @click="viewProceeding(proceeding)"
                    class="p-1.5 text-gray-500 hover:text-blue-600 hover:bg-blue-50 rounded"
                    title="View Details"
                  >
                    <EyeIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click="editProceeding(proceeding)"
                    class="p-1.5 text-gray-500 hover:text-green-600 hover:bg-green-50 rounded"
                    title="Edit"
                  >
                    <PencilIcon class="h-4 w-4" />
                  </button>
                </div>
              </td>
            </tr>

            <!-- Empty State -->
            <tr v-if="filteredProceedings.length === 0">
              <td colspan="8" class="px-6 py-12 text-center">
                <ScaleIcon class="mx-auto h-12 w-12 text-gray-400" />
                <h3 class="mt-2 text-sm font-medium text-gray-900">No legal proceedings found</h3>
                <p class="mt-1 text-sm text-gray-500">No proceedings match your current filters.</p>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="filteredProceedings.length > 0" class="bg-white px-4 py-3 border-t border-gray-200 sm:px-6">
        <div class="flex items-center justify-between">
          <div class="text-sm text-gray-700">
            Showing {{ (currentPage - 1) * pageSize + 1 }} to {{ Math.min(currentPage * pageSize, filteredProceedings.length) }} of {{ filteredProceedings.length }}
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="currentPage--"
              :disabled="currentPage === 1"
              class="btn-outline px-3 py-1.5 text-sm"
            >
              Previous
            </button>
            <button
              @click="currentPage++"
              :disabled="currentPage >= totalPages"
              class="btn-outline px-3 py-1.5 text-sm"
            >
              Next
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Proceeding Types Legend -->
    <div class="mt-6 bg-gray-50 rounded-lg p-4">
      <h4 class="text-xs font-medium text-gray-500 uppercase tracking-wider mb-3">Proceeding Types</h4>
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
        <div v-for="pType in proceedingTypes" :key="pType.value" class="flex items-start">
          <span :class="pType.iconClass" class="mr-2 text-lg">{{ pType.icon }}</span>
          <div>
            <div class="text-sm font-medium text-gray-900">{{ pType.label }}</div>
            <div class="text-xs text-gray-500">{{ pType.french }} - {{ pType.description }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- New Proceeding Modal -->
    <NewLegalProceedingModal
      :is-open="showNewProceedingModal"
      @close="showNewProceedingModal = false"
      @success="handleProceedingCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import {
  PlusIcon,
  MagnifyingGlassIcon,
  ScaleIcon,
  ClockIcon,
  CheckCircleIcon,
  CurrencyDollarIcon,
  EyeIcon,
  PencilIcon
} from '@heroicons/vue/24/outline'
import NewLegalProceedingModal from '../components/NewLegalProceedingModal.vue'
import { propertyTaxApi, type LegalProceeding as ApiLegalProceeding, type LegalProceedingStats } from '@/services/propertyTaxApi'
import { formatMoney } from '@/utils/currency'

const { t } = useI18n()

// State
const loading = ref(false)
const currentPage = ref(1)
const pageSize = ref(10)
const showNewProceedingModal = ref(false)
const proceedings = ref<LegalProceeding[]>([])
const apiStats = ref<LegalProceedingStats | null>(null)

interface LegalProceeding {
  id: string
  type: string
  ownerName: string
  ownerCode: string
  propertyName: string
  taxCenter: string
  amount: number
  status: string
  initiatedDate: string
  closedDate?: string
  description?: string
  notes?: string
}

// Filters
const filters = ref({
  year: new Date().getFullYear(),
  type: '',
  status: 'active',
  search: ''
})

// Proceeding types
const proceedingTypes = [
  { value: 'summons', label: 'Summons', french: 'Sommation', icon: '📋', iconClass: 'text-amber-600', description: 'Initial tax authority notice' },
  { value: 'free_summons', label: 'Free Summons', french: 'Sommation libre', icon: '📋', iconClass: 'text-amber-500', description: 'Informal notice' },
  { value: 'opposition', label: 'Opposition to Rent', french: 'Opposition au loyer', icon: '🚫', iconClass: 'text-red-600', description: 'Rent seizure order' },
  { value: 'closure', label: 'Closure Notice', french: 'Avis de fermeture', icon: '🔒', iconClass: 'text-red-700', description: 'Property closure threat' },
  { value: 'seizure', label: 'Seizure', french: 'Saisie', icon: '⚖️', iconClass: 'text-red-800', description: 'Asset seizure' }
]

// Available years
const availableYears = computed(() => {
  const currentYear = new Date().getFullYear()
  return Array.from({ length: 5 }, (_, i) => currentYear - i)
})

// Computed
const filteredProceedings = computed(() => {
  let result = proceedings.value

  if (filters.value.type) {
    result = result.filter(p => p.type === filters.value.type)
  }

  if (filters.value.status) {
    result = result.filter(p => p.status === filters.value.status)
  }

  if (filters.value.search) {
    const search = filters.value.search.toLowerCase()
    result = result.filter(p =>
      matchesSearch(p.ownerName, search) ||
      matchesSearch(p.propertyName, search)
    )
  }

  return result
})

const paginatedProceedings = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return filteredProceedings.value.slice(start, end)
})

const totalPages = computed(() => {
  return Math.ceil(filteredProceedings.value.length / pageSize.value)
})

const stats = computed(() => {
  if (apiStats.value) {
    return {
      active: apiStats.value.active_proceedings,
      appeal: 0, // API doesn't separate appeal status yet
      resolved: apiStats.value.resolved_proceedings,
      totalAmount: apiStats.value.total_outstanding?.amount || 0
    }
  }
  // Fallback to local calculation
  const active = proceedings.value.filter(p => p.status === 'active').length
  const appeal = proceedings.value.filter(p => p.status === 'appeal' || p.status === 'pending').length
  const resolved = proceedings.value.filter(p => p.status === 'resolved').length
  const totalAmount = proceedings.value
    .filter(p => p.status === 'active' || p.status === 'appeal' || p.status === 'pending')
    .reduce((sum, p) => sum + (p.amount || 0), 0)
  return { active, appeal, resolved, totalAmount }
})

// Methods
// formatMoney imported from @/utils/currency

function formatDate(dateStr: string | undefined): string {
  return formatCalendarDate(dateStr, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

function getProceedingIcon(type: string): { icon: string; class: string } {
  const found = proceedingTypes.find(p => p.value === type)
  return found ? { icon: found.icon, class: found.iconClass } : { icon: '📋', class: 'text-gray-500' }
}

function getProceedingLabel(type: string): string {
  const found = proceedingTypes.find(p => p.value === type)
  return found?.label || type
}

function getProceedingFrench(type: string): string {
  const found = proceedingTypes.find(p => p.value === type)
  return found?.french || ''
}

function getStatusClass(status: string): string {
  const classes: Record<string, string> = {
    active: 'bg-red-100 text-red-800',
    appeal: 'bg-yellow-100 text-yellow-800',
    resolved: 'bg-green-100 text-green-800',
    dismissed: 'bg-gray-100 text-gray-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function getStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    active: 'Active',
    appeal: 'Appeal',
    resolved: 'Resolved',
    dismissed: 'Dismissed'
  }
  return labels[status] || status
}

let searchTimeout: ReturnType<typeof setTimeout> | null = null
function debouncedSearch() {
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    currentPage.value = 1
  }, 300)
}

function viewProceeding(proceeding: LegalProceeding) {
  // TODO: Navigate to detail view or open modal
  console.log('View proceeding:', proceeding.id)
}

function editProceeding(proceeding: LegalProceeding) {
  // TODO: Open edit modal
  console.log('Edit proceeding:', proceeding.id)
}

function handleProceedingCreated() {
  showNewProceedingModal.value = false
  fetchProceedings()
}

async function fetchProceedings() {
  loading.value = true
  try {
    // Fetch proceedings from API
    const apiFilters = {
      status: filters.value.status || undefined,
      proceeding_type: filters.value.type || undefined,
      limit: 100,
      offset: 0
    }

    const [proceedingsResponse, statsResponse] = await Promise.allSettled([
      propertyTaxApi.listLegalProceedings(apiFilters),
      propertyTaxApi.getLegalProceedingStats()
    ])

    // Handle proceedings response
    if (proceedingsResponse.status === 'fulfilled') {
      const data = proceedingsResponse.value
      proceedings.value = (data.proceedings || []).map((p: ApiLegalProceeding) => ({
        id: p.id,
        type: p.proceeding_type,
        ownerName: '', // Will be populated by joining with tax account data
        ownerCode: '',
        propertyName: '',
        taxCenter: p.court_name || '',
        amount: p.amount?.amount || 0,
        status: p.status,
        initiatedDate: p.initiated_date,
        closedDate: p.closed_date,
        description: p.description,
        notes: p.notes
      }))
    } else {
      console.warn('Failed to fetch proceedings, using empty list')
      proceedings.value = []
    }

    // Handle stats response
    if (statsResponse.status === 'fulfilled') {
      apiStats.value = statsResponse.value
    }
  } catch (error) {
    console.error('Failed to fetch legal proceedings:', error)
    proceedings.value = []
  } finally {
    loading.value = false
  }
}

// Lifecycle
onMounted(() => {
  fetchProceedings()
})
</script>
