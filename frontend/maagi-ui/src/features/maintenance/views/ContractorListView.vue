<template>
  <div class="contractor-list min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="py-4">
          <div class="flex items-center justify-between">
            <div class="flex items-center">
              <router-link
                :to="{ name: 'agency-maintenance-dashboard' }"
                class="mr-4 text-gray-500 hover:text-gray-700"
              >
                <ArrowLeftIcon class="h-5 w-5" />
              </router-link>
              <div>
                <h1 class="text-2xl font-bold text-gray-900">
                  {{ $t('maintenance.agency.contractor.title') }}
                </h1>
                <p class="mt-1 text-sm text-gray-500">
                  {{ $t('maintenance.agency.contractor.subtitle2') }}
                </p>
              </div>
            </div>
            <div class="flex items-center space-x-3">
              <button
                @click="refreshData"
                :disabled="loading"
                class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
              >
                <ArrowPathIcon class="h-4 w-4 mr-2" :class="{ 'animate-spin': loading }" />
                {{ $t('common.refresh') }}
              </button>
              <button
                @click="openAddContractorModal"
                class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                <PlusIcon class="h-4 w-4 mr-2" />
                {{ $t('maintenance.agency.contractor.add') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Stats Cards -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-6">
      <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div class="bg-white overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0 bg-blue-100 rounded-md p-3">
                <UserGroupIcon class="h-6 w-6 text-blue-600" />
              </div>
              <div class="ml-5">
                <p class="text-sm font-medium text-gray-500">{{ $t('maintenance.agency.contractor.totalContractors') }}</p>
                <p class="text-2xl font-semibold text-gray-900">{{ stats.total }}</p>
              </div>
            </div>
          </div>
        </div>
        <div class="bg-white overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0 bg-green-100 rounded-md p-3">
                <CheckCircleIcon class="h-6 w-6 text-green-600" />
              </div>
              <div class="ml-5">
                <p class="text-sm font-medium text-gray-500">{{ $t('maintenance.agency.contractor.active') }}</p>
                <p class="text-2xl font-semibold text-gray-900">{{ stats.active }}</p>
              </div>
            </div>
          </div>
        </div>
        <div class="bg-white overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0 bg-yellow-100 rounded-md p-3">
                <ClockIcon class="h-6 w-6 text-yellow-600" />
              </div>
              <div class="ml-5">
                <p class="text-sm font-medium text-gray-500">{{ $t('maintenance.agency.contractor.pendingApproval') }}</p>
                <p class="text-2xl font-semibold text-gray-900">{{ stats.pending }}</p>
              </div>
            </div>
          </div>
        </div>
        <div class="bg-white overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0 bg-purple-100 rounded-md p-3">
                <StarIcon class="h-6 w-6 text-purple-600" />
              </div>
              <div class="ml-5">
                <p class="text-sm font-medium text-gray-500">{{ $t('maintenance.agency.contractor.avgRating') }}</p>
                <p class="text-2xl font-semibold text-gray-900">{{ stats.averageRating.toFixed(1) }}</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Filters -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="bg-white shadow rounded-lg p-4 mb-6">
        <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
          <!-- Search -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('common.search') }}</label>
            <div class="relative">
              <MagnifyingGlassIcon class="h-5 w-5 absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" />
              <input
                v-model="filters.search"
                type="text"
                :placeholder="$t('maintenance.agency.contractor.searchPlaceholder')"
                class="pl-10 w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                @input="debouncedSearch"
              />
            </div>
          </div>
          <!-- Status Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('common.status') }}</label>
            <select
              v-model="filters.status"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              @change="fetchContractors"
            >
              <option value="">{{ $t('maintenance.agency.contractor.allStatuses') }}</option>
              <option value="active">{{ $t('maintenance.agency.contractor.statuses.active') }}</option>
              <option value="inactive">{{ $t('maintenance.agency.contractor.statuses.inactive') }}</option>
              <option value="suspended">{{ $t('maintenance.agency.contractor.statuses.suspended') }}</option>
              <option value="pending_approval">{{ $t('maintenance.agency.contractor.statuses.pending_approval') }}</option>
            </select>
          </div>
          <!-- Specialty Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ $t('maintenance.agency.contractor.specialties') }}</label>
            <select
              v-model="filters.specialty"
              class="w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
              @change="fetchContractors"
            >
              <option value="">{{ $t('maintenance.agency.contractor.allSpecialties') }}</option>
              <option v-for="specialty in specialties" :key="specialty" :value="specialty">
                {{ formatSpecialty(specialty) }}
              </option>
            </select>
          </div>
          <!-- Emergency Available Filter -->
          <div class="flex items-end">
            <label class="flex items-center">
              <input
                v-model="filters.emergencyAvailable"
                type="checkbox"
                class="rounded border-gray-300 text-blue-600 shadow-sm focus:border-blue-500 focus:ring-blue-500"
                @change="fetchContractors"
              />
              <span class="ml-2 text-sm text-gray-700">{{ $t('maintenance.agency.contractor.emergencyOnly') }}</span>
            </label>
          </div>
        </div>
      </div>
    </div>

    <!-- Contractors List -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pb-8">
      <!-- Loading State -->
      <div v-if="loading && !contractors.length" class="flex items-center justify-center py-12">
        <div class="flex items-center space-x-2">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600"></div>
          <span class="text-gray-600">{{ $t('maintenance.agency.contractor.loadingContractors') }}</span>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="!loading && !contractors.length" class="bg-white shadow rounded-lg p-12 text-center">
        <UserGroupIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('maintenance.agency.contractor.noContractorsFound') }}</h3>
        <p class="mt-2 text-sm text-gray-500">
          {{ filters.search || filters.status || filters.specialty ? $t('maintenance.agency.contractor.adjustFilters') : $t('maintenance.agency.contractor.getStarted') }}
        </p>
        <div class="mt-6">
          <button
            @click="openAddContractorModal"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
          >
            <PlusIcon class="h-4 w-4 mr-2" />
            {{ $t('maintenance.agency.contractor.add') }}
          </button>
        </div>
      </div>

      <!-- Contractors Table -->
      <div v-else class="bg-white shadow overflow-hidden rounded-lg">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('maintenance.contractor') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('maintenance.agency.contractor.specialties') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('common.status') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('maintenance.agency.contractor.rating') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ $t('maintenance.agency.contractor.completedJobs') }}
              </th>
              <th scope="col" class="relative px-6 py-3">
                <span class="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="contractor in contractors" :key="contractor.id" class="hover:bg-gray-50">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div class="flex-shrink-0 h-10 w-10">
                    <div class="h-10 w-10 rounded-full bg-blue-100 flex items-center justify-center">
                      <span class="text-blue-600 font-medium text-sm">
                        {{ getInitials(contractor.name) }}
                      </span>
                    </div>
                  </div>
                  <div class="ml-4">
                    <div class="text-sm font-medium text-gray-900">{{ contractor.name }}</div>
                    <div v-if="contractor.company" class="text-sm text-gray-500">{{ contractor.company }}</div>
                  </div>
                  <span
                    v-if="contractor.emergencyAvailable"
                    class="ml-2 inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-red-100 text-red-800"
                  >
                    24/7
                  </span>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex flex-wrap gap-1">
                  <span
                    v-for="specialty in contractor.specialties.slice(0, 3)"
                    :key="specialty"
                    class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-800"
                  >
                    {{ formatSpecialty(specialty) }}
                  </span>
                  <span
                    v-if="contractor.specialties.length > 3"
                    class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-600"
                  >
                    +{{ contractor.specialties.length - 3 }}
                  </span>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getStatusClasses(contractor.status)"
                >
                  {{ formatStatus(contractor.status) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <StarIcon class="h-4 w-4 text-yellow-400 mr-1" />
                  <span class="text-sm text-gray-900">
                    {{ contractor.averageRating ? contractor.averageRating.toFixed(1) : 'N/A' }}
                  </span>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ contractor.completedJobs }} / {{ contractor.totalJobs }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <div class="flex items-center justify-end space-x-2">
                  <button
                    @click="viewContractor(contractor)"
                    class="text-blue-600 hover:text-blue-900"
                    :title="$t('maintenance.agency.contractor.viewDetails')"
                  >
                    <EyeIcon class="h-5 w-5" />
                  </button>
                  <button
                    @click="editContractor(contractor)"
                    class="text-gray-600 hover:text-gray-900"
                    :title="$t('common.edit')"
                  >
                    <PencilIcon class="h-5 w-5" />
                  </button>
                  <button
                    v-if="contractor.status === 'active'"
                    @click="openDeactivateModal(contractor)"
                    class="text-yellow-600 hover:text-yellow-900"
                    :title="$t('maintenance.agency.contractor.deactivate')"
                  >
                    <PauseIcon class="h-5 w-5" />
                  </button>
                  <button
                    v-if="contractor.status === 'inactive' || contractor.status === 'pending_approval' || contractor.status === 'pending' || contractor.status === 'suspended'"
                    @click="activateContractor(contractor)"
                    class="text-green-600 hover:text-green-900"
                    :title="$t('maintenance.agency.contractor.activate')"
                  >
                    <PlayIcon class="h-5 w-5" />
                  </button>
                  <button
                    v-if="contractor.status === 'active' || contractor.status === 'pending'"
                    @click="openDeactivateModal(contractor)"
                    class="text-red-600 hover:text-red-900"
                    :title="$t('maintenance.agency.contractor.suspend') || $t('maintenance.agency.contractor.deactivate')"
                  >
                    <NoSymbolIcon class="h-5 w-5" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Pagination -->
        <div class="bg-white px-4 py-3 flex items-center justify-between border-t border-gray-200 sm:px-6">
          <div class="flex-1 flex justify-between sm:hidden">
            <button
              @click="prevPage"
              :disabled="currentPage === 1"
              class="relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
            >
              {{ $t('common.previous') }}
            </button>
            <button
              @click="nextPage"
              :disabled="!hasMore"
              class="ml-3 relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
            >
              {{ $t('common.next') }}
            </button>
          </div>
          <div class="hidden sm:flex-1 sm:flex sm:items-center sm:justify-between">
            <div>
              <p class="text-sm text-gray-700">
                {{ $t('common.showing') }}
                <span class="font-medium">{{ (currentPage - 1) * pageSize + 1 }}</span>
                {{ $t('common.to') }}
                <span class="font-medium">{{ Math.min(currentPage * pageSize, total) }}</span>
                {{ $t('common.of') }}
                <span class="font-medium">{{ total }}</span>
                {{ $t('common.results') }}
              </p>
            </div>
            <div>
              <nav class="relative z-0 inline-flex rounded-md shadow-sm -space-x-px" aria-label="Pagination">
                <button
                  @click="prevPage"
                  :disabled="currentPage === 1"
                  class="relative inline-flex items-center px-2 py-2 rounded-l-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50"
                >
                  <span class="sr-only">{{ $t('common.previous') }}</span>
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
                <button
                  @click="nextPage"
                  :disabled="!hasMore"
                  class="relative inline-flex items-center px-2 py-2 rounded-r-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50"
                >
                  <span class="sr-only">{{ $t('common.next') }}</span>
                  <ChevronRightIcon class="h-5 w-5" />
                </button>
              </nav>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Contractor Detail Modal -->
    <ContractorDetailModal
      v-if="selectedContractor"
      :contractor="selectedContractor"
      :show="showDetailModal"
      @close="closeDetailModal"
      @edit="editContractor"
    />

    <!-- Add/Edit Contractor Modal -->
    <ContractorFormModal
      :show="showFormModal"
      :contractor="editingContractor"
      @close="closeFormModal"
      @save="handleSaveContractor"
    />

    <!-- Deactivate Confirmation Modal -->
    <ConfirmationModal
      :show="showDeactivateModal"
      :title="$t('maintenance.agency.contractor.deactivate') || 'Deactivate Contractor'"
      :message="deactivatingContractor ? $t('maintenance.agency.contractor.deactivateConfirmMessage', { name: deactivatingContractor.name }) : ''"
      :confirmButtonText="$t('maintenance.agency.contractor.deactivate')"
      confirmButtonClass="bg-yellow-600 hover:bg-yellow-700"
      :showReasonInput="true"
      :reasonPlaceholder="$t('maintenance.agency.contractor.deactivateReasonPlaceholder') || 'Please provide a reason for deactivation (optional)'"
      v-model:reason="deactivateReason"
      @close="closeDeactivateModal"
      @confirm="confirmDeactivate"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useToast } from '@/composables/useToast'
import { contractorApi, type ContractorFilters, type ContractorListResponse } from '@/services/contractorApi'
import type { Contractor, ContractorStatus, MaintenanceCategory } from '@/types/maintenance'
import {
  ArrowLeftIcon,
  ArrowPathIcon,
  PlusIcon,
  UserGroupIcon,
  CheckCircleIcon,
  ClockIcon,
  StarIcon,
  MagnifyingGlassIcon,
  EyeIcon,
  PencilIcon,
  PauseIcon,
  PlayIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  NoSymbolIcon
} from '@heroicons/vue/24/outline'
import ContractorDetailModal from '../components/ContractorDetailModal.vue'
import ContractorFormModal from '../components/ContractorFormModal.vue'
import ConfirmationModal from '../components/ConfirmationModal.vue'
import type { CreateContractorRequest, UpdateContractorRequest } from '@/types/maintenance'
import { getDefaultCurrency } from '@/utils/currency'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const toast = useToast()

// State
const loading = ref(false)
const contractors = ref<Contractor[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const hasMore = ref(false)
const selectedContractor = ref<Contractor | null>(null)
const showDetailModal = ref(false)
const showFormModal = ref(false)
const editingContractor = ref<Contractor | null>(null)
const showDeactivateModal = ref(false)
const deactivatingContractor = ref<Contractor | null>(null)
const deactivateReason = ref('')
const savingContractor = ref(false)

// Filters
const filters = ref<{
  search: string
  status: ContractorStatus | ''
  specialty: MaintenanceCategory | ''
  emergencyAvailable: boolean
}>({
  search: '',
  status: '',
  specialty: '',
  emergencyAvailable: false
})

// Stats
const stats = ref({
  total: 0,
  active: 0,
  pending: 0,
  averageRating: 0
})

// Specialties list - matches MaintenanceCategory type
const specialties: MaintenanceCategory[] = [
  'plumbing',
  'electrical',
  'hvac',
  'appliance',
  'carpentry',
  'painting',
  'flooring',
  'roofing',
  'landscaping',
  'security',
  'cleaning',
  'general',
  'emergency'
]

// Debounce helper
let searchTimeout: ReturnType<typeof setTimeout> | null = null
const debouncedSearch = () => {
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    fetchContractors()
  }, 300)
}

// Fetch contractors
async function fetchContractors() {
  loading.value = true
  try {
    const filterParams: ContractorFilters = {
      page: currentPage.value,
      limit: pageSize.value
    }

    if (filters.value.search) {
      filterParams.search = filters.value.search
    }
    if (filters.value.status) {
      filterParams.status = filters.value.status
    }
    if (filters.value.specialty) {
      filterParams.specialties = filters.value.specialty
    }
    if (filters.value.emergencyAvailable) {
      filterParams.emergencyAvailable = true
    }

    const response: ContractorListResponse = await contractorApi.getContractors(filterParams)
    contractors.value = response.contractors
    total.value = response.total
    hasMore.value = response.hasMore

    // Update stats
    updateStats(response.contractors)
  } catch (error) {
    console.error('Failed to fetch contractors:', error)
  } finally {
    loading.value = false
  }
}

// Update stats from contractors list
function updateStats(contractorList: Contractor[]) {
  stats.value.total = total.value
  stats.value.active = contractorList.filter(c => c.status === 'active').length
  stats.value.pending = contractorList.filter(c => c.status === 'pending_approval' || c.status === 'pending').length

  const ratingsSum = contractorList.reduce((sum, c) => sum + (c.averageRating || 0), 0)
  const ratingsCount = contractorList.filter(c => c.averageRating > 0).length
  stats.value.averageRating = ratingsCount > 0 ? ratingsSum / ratingsCount : 0
}

// Refresh data
async function refreshData() {
  await fetchContractors()
}

// Pagination
function prevPage() {
  if (currentPage.value > 1) {
    currentPage.value--
    fetchContractors()
  }
}

function nextPage() {
  if (hasMore.value) {
    currentPage.value++
    fetchContractors()
  }
}

// Contractor actions
function viewContractor(contractor: Contractor) {
  selectedContractor.value = contractor
  showDetailModal.value = true
}

function closeDetailModal() {
  showDetailModal.value = false
  selectedContractor.value = null
}

function openAddContractorModal() {
  editingContractor.value = null
  showFormModal.value = true
}

function editContractor(contractor: Contractor) {
  editingContractor.value = contractor
  showDetailModal.value = false
  showFormModal.value = true
}

function closeFormModal() {
  showFormModal.value = false
  editingContractor.value = null
}

async function handleSaveContractor(data: CreateContractorRequest | UpdateContractorRequest) {
  savingContractor.value = true
  try {
    if (editingContractor.value) {
      // Update existing contractor
      await contractorApi.updateContractor(editingContractor.value.id, data as UpdateContractorRequest)
      toast.success(t('maintenance.agency.messages.updateSuccess') || 'Contractor updated successfully')
    } else {
      // Create new contractor
      await contractorApi.createContractor(data as CreateContractorRequest)
      toast.success(t('maintenance.agency.messages.createSuccess') || 'Contractor created successfully')
    }
    showFormModal.value = false
    editingContractor.value = null
    await fetchContractors()
  } catch (error: any) {
    console.error('Failed to save contractor:', error)
    const errorMessage = error?.response?.data?.details || error?.response?.data?.message || error?.message || 'An error occurred'
    toast.error(errorMessage, t('maintenance.agency.messages.error') || 'Error')
  } finally {
    savingContractor.value = false
  }
}

async function activateContractor(contractor: Contractor) {
  try {
    await contractorApi.activateContractor(contractor.id)
    await fetchContractors()
  } catch (error) {
    console.error('Failed to activate contractor:', error)
  }
}

function openDeactivateModal(contractor: Contractor) {
  deactivatingContractor.value = contractor
  deactivateReason.value = ''
  showDeactivateModal.value = true
}

function closeDeactivateModal() {
  showDeactivateModal.value = false
  deactivatingContractor.value = null
  deactivateReason.value = ''
}

async function confirmDeactivate() {
  if (!deactivatingContractor.value) return

  try {
    await contractorApi.deactivateContractor(deactivatingContractor.value.id, deactivateReason.value || 'No reason provided')
    showDeactivateModal.value = false
    deactivatingContractor.value = null
    deactivateReason.value = ''
    await fetchContractors()
  } catch (error) {
    console.error('Failed to deactivate contractor:', error)
  }
}

// Format helpers
function getInitials(name: string): string {
  return name
    .split(' ')
    .map(n => n[0])
    .join('')
    .toUpperCase()
    .slice(0, 2)
}

function formatSpecialty(specialty: string): string {
  // Use i18n translation for specialty categories
  const translationKey = `maintenance.${specialty}`
  const translated = t(translationKey)
  // Fall back to formatted string if translation not found
  if (translated === translationKey) {
    return specialty
      .split('_')
      .map(word => word.charAt(0).toUpperCase() + word.slice(1))
      .join(' ')
  }
  return translated
}

function formatStatus(status: ContractorStatus): string {
  const key = `maintenance.agency.contractor.statuses.${status}`
  const translated = t(key)
  return translated !== key ? translated : status
}

function getStatusClasses(status: ContractorStatus): string {
  const classMap: Record<ContractorStatus, string> = {
    active: 'bg-green-100 text-green-800',
    inactive: 'bg-gray-100 text-gray-800',
    suspended: 'bg-red-100 text-red-800',
    pending_approval: 'bg-yellow-100 text-yellow-800',
    pending: 'bg-yellow-100 text-yellow-800',
    declined: 'bg-red-100 text-red-800',
    blacklisted: 'bg-black text-white'
  }
  return classMap[status] || 'bg-gray-100 text-gray-800'
}

function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

// Lifecycle
onMounted(() => {
  fetchContractors()
  // Auto-open add modal when navigated with ?action=add
  if (route.query.action === 'add') {
    openAddContractorModal()
  }
})

// Watch for filter changes
watch(
  () => filters.value,
  () => {
    currentPage.value = 1 // Reset to first page when filters change
  },
  { deep: true }
)
</script>
