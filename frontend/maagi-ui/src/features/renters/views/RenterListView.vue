<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-8 flex items-start justify-between gap-4">
        <div>
          <h1 class="text-3xl font-bold text-gray-900">{{ t('navigation.renters') }}</h1>
          <p class="mt-2 text-gray-600">{{ t('renters.subtitle') }}</p>
        </div>
        <router-link
          :to="{ name: 'leases-create' }"
          class="btn-primary flex items-center gap-1.5 shrink-0"
          data-testid="workspace-new-lease"
        >
          <PlusIcon class="h-4 w-4" aria-hidden="true" />
          <span>{{ t('leasing.workspace.newLease') }}</span>
        </router-link>
      </div>

      <!-- Stats Cards — portfolio KPIs (proposal mockup): Total (+ inactive note) /
           Active / With Outstanding Balance / Total Monthly Rent. Sourced from the
           tenant-wide summary, with graceful fallback to page-local counts. -->
      <div class="mb-6 grid grid-cols-2 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="bg-gray-50 rounded-lg p-4">
          <p class="text-3xl font-bold text-gray-900 tabular-nums">{{ summary?.total_renters ?? totalRenters }}</p>
          <p class="text-sm text-gray-500">{{ t('renters.stats.allRenters') }}</p>
          <p class="mt-1 text-xs text-gray-400">
            {{ t('renters.stats.inactiveSub', { count: inactiveRenters }) }}
          </p>
        </div>

        <div class="bg-green-50 rounded-lg p-4 cursor-pointer hover:shadow-md transition-all"
          @click="statusFilter = 'active'; currentPage = 1; fetchRenters()">
          <p class="text-3xl font-bold text-green-600 tabular-nums">{{ summary?.active_renters ?? activeCount }}</p>
          <p class="text-sm text-gray-500">{{ t('renter.status.active') }}</p>
        </div>

        <div class="bg-red-50 rounded-lg p-4">
          <p class="text-3xl font-bold text-red-600 tabular-nums">{{ summary?.with_outstanding ?? 0 }}</p>
          <p class="text-sm text-gray-500">{{ t('renters.stats.withOutstanding') }}</p>
          <p v-if="summary?.total_outstanding" class="mt-1 text-xs font-medium text-red-600 tabular-nums">
            {{ money(summary.total_outstanding) }}
          </p>
        </div>

        <div class="bg-emerald-50 rounded-lg p-4">
          <p class="text-2xl font-bold text-gray-900 tabular-nums">
            {{ summary?.total_monthly_rent_active ? money(summary.total_monthly_rent_active) : '—' }}
          </p>
          <p class="text-sm text-gray-500">{{ t('renters.stats.totalMonthlyRent') }}</p>
        </div>
      </div>

      <!-- Leasing sub-nav — sits below the title + KPIs, above the list. -->
      <LeasingTabs :active-count="totalRenters" />

      <!-- Actions Bar -->
      <div class="mb-6 flex items-center justify-between">
        <div class="flex items-center space-x-4">
          <div class="relative">
            <MagnifyingGlassIcon class="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
            <input
              v-model="searchQuery"
              type="text"
              :placeholder="t('renters.searchPlaceholder')"
              class="w-64 rounded-md border-gray-300 pl-10 pr-4 py-2 text-sm focus:border-primary-500 focus:ring-primary-500"
              @input="debouncedSearch"
            />
          </div>

          <!-- Type filter -->
          <select
            v-model="typeFilter"
            class="rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
            @change="currentPage = 1; fetchRenters()"
          >
            <option value="">{{ t('renters.filters.allTypes') }}</option>
            <option value="individual">{{ t('renter.type.individual') }}</option>
            <option value="company">{{ t('renter.type.company') }}</option>
            <option value="association">{{ t('renter.type.association') }}</option>
            <option value="government">{{ t('renter.type.government') }}</option>
          </select>

          <!-- Status filter -->
          <select
            v-model="statusFilter"
            class="rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
            @change="currentPage = 1; fetchRenters()"
          >
            <option value="">{{ t('renters.filters.allStatuses') }}</option>
            <option value="upcoming">{{ t('renter.status.upcoming') }}</option>
            <option value="active">{{ t('renter.status.active') }}</option>
            <option value="former">{{ t('renter.status.former') }}</option>
            <option value="inactive">{{ t('renter.status.inactive') }}</option>
            <option value="suspended">{{ t('renter.status.suspended') }}</option>
            <option value="blacklisted">{{ t('renter.status.blacklisted') }}</option>
          </select>

          <!-- Items per page selector -->
          <select
            v-model="itemsPerPage"
            class="rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
            @change="currentPage = 1; fetchRenters()"
          >
            <option :value="10">10 {{ t('renters.perPage') }}</option>
            <option :value="25">25 {{ t('renters.perPage') }}</option>
            <option :value="50">50 {{ t('renters.perPage') }}</option>
            <option :value="100">100 {{ t('renters.perPage') }}</option>
          </select>
        </div>

        <div class="flex items-center space-x-2">
          <!-- Bulk Operations Dropdown -->
          <div class="relative" ref="bulkMenuRef">
            <button
              @click="showBulkMenu = !showBulkMenu"
              class="btn-secondary flex items-center space-x-2"
            >
              <ArrowsRightLeftIcon class="h-4 w-4" />
              <span>{{ t('renters.bulkOperations') }}</span>
              <ChevronDownIcon class="h-4 w-4" />
            </button>

            <div
              v-if="showBulkMenu"
              class="absolute right-0 mt-2 w-48 rounded-md bg-white shadow-lg ring-1 ring-black ring-opacity-5 z-10"
            >
              <div class="py-1">
                <button
                  @click="showImportWizard = true; showBulkMenu = false"
                  class="flex w-full items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  <ArrowUpTrayIcon class="mr-3 h-4 w-4 text-gray-400" />
                  {{ t('renters.importRenters') }}
                </button>
                <div class="border-t border-gray-100 my-1"></div>
                <button
                  @click="exportRenters(); showBulkMenu = false"
                  class="flex w-full items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                >
                  <ArrowDownTrayIcon class="mr-3 h-4 w-4 text-gray-400" />
                  {{ t('renters.exportCsv') }}
                </button>
              </div>
            </div>
          </div>

        </div>
      </div>

      <!-- Renters Table -->
      <div class="bg-white rounded-lg shadow overflow-hidden">
        <!-- Loading State -->
        <div v-if="isLoading" class="p-8 text-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
          <p class="mt-4 text-gray-600">{{ t('renters.loading') }}</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="filteredRenters.length === 0" class="p-8 text-center">
          <UsersIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('renters.noRentersFound') }}</h3>
          <p class="mt-1 text-sm text-gray-500">
            {{ searchQuery ? t('renters.adjustFilters') : t('renters.importToGetStarted') }}
          </p>
        </div>

        <!-- Table (horizontally scrollable so wide rows never get clipped) -->
        <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('renters.table.renter') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('renters.table.type') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('renters.table.contact') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('renters.table.currentProperty') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('renters.table.leaseDates') }}
              </th>
              <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('renters.table.rentDue') }}
              </th>
              <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('renters.table.balance') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('renters.table.status') }}
              </th>
              <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('renters.table.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="renter in filteredRenters"
              :key="renter.id"
              class="hover:bg-gray-50 cursor-pointer"
              @click="viewRenter(renter)"
            >
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div class="flex-shrink-0 h-10 w-10">
                    <div
                      class="h-10 w-10 rounded-full flex items-center justify-center text-white font-medium"
                      :class="getTypeColor(renter.renter_type)"
                    >
                      {{ getInitials(renter) }}
                    </div>
                  </div>
                  <div class="ml-4 min-w-0 max-w-[12rem]">
                    <div class="text-sm font-medium text-gray-900 truncate" :title="getDisplayName(renter)">
                      {{ getDisplayName(renter) }}
                    </div>
                    <!-- Renter code on its own row to save horizontal space. -->
                    <button
                      v-if="renter.renter_code"
                      @click.stop="copyRenterCode(renter.renter_code)"
                      class="mt-0.5 inline-flex items-center px-2 py-0.5 rounded text-xs font-mono bg-primary-50 text-primary-700 hover:bg-primary-100 transition-colors cursor-pointer"
                      title="Click to copy"
                    >
                      {{ renter.renter_code }}
                    </button>
                    <div v-if="renter.contact_person_name" class="text-xs text-gray-500 truncate">
                      Contact: {{ renter.contact_person_name }}
                    </div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getTypeBadgeClass(renter.renter_type)"
                >
                  {{ t(`renter.type.${renter.renter_type}`) }}
                </span>
              </td>
              <td class="px-6 py-4">
                <div class="max-w-[12rem]">
                  <div class="text-sm text-gray-900 truncate" :title="renter.phone">{{ renter.phone }}</div>
                  <div class="text-xs text-gray-500 truncate" :title="renter.email">{{ renter.email }}</div>
                </div>
              </td>
              <!-- Current Property -->
              <td class="px-6 py-4">
                <div v-if="renter.active_lease" class="max-w-[12rem]">
                  <div class="text-sm text-gray-900 truncate" :title="renter.active_lease.property_name">
                    {{ renter.active_lease.property_name || '—' }}
                  </div>
                  <div v-if="renter.active_lease.unit_label" class="text-xs text-gray-500 truncate">
                    {{ renter.active_lease.unit_label }}
                  </div>
                </div>
                <span v-else class="text-sm text-gray-400">—</span>
              </td>
              <!-- Lease Dates -->
              <td class="px-6 py-4 whitespace-nowrap">
                <template v-if="renter.active_lease">
                  <div class="text-sm text-gray-900 tabular-nums">{{ formatCalendarDate(renter.active_lease.start_date) }}</div>
                  <div class="text-xs text-gray-500 tabular-nums">{{ formatCalendarDate(renter.active_lease.end_date) }}</div>
                </template>
                <span v-else class="text-sm text-gray-400">—</span>
              </td>
              <!-- Monthly Rent -->
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <template v-if="renter.active_lease">
                  <div class="text-sm text-gray-900 tabular-nums">
                    {{ money(renter.active_lease.amount_due_next_cycle || renter.active_lease.monthly_rent) }}
                  </div>
                  <div class="text-xs text-gray-400">{{ cadenceLabel(renter.active_lease.payment_frequency) }}</div>
                </template>
                <span v-else class="text-sm text-gray-400">—</span>
              </td>
              <!-- Balance -->
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium tabular-nums"
                :class="(renter.outstanding_balance?.amount ?? 0) > 0 ? 'text-red-600' : 'text-gray-500'">
                {{ renter.outstanding_balance ? money(renter.outstanding_balance) : '—' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getStatusBadgeClass(renter.status)"
                >
                  {{ t(`renter.status.${renter.status}`) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium" @click.stop>
                <!-- Row click already opens the renter; a single kebab holds the rest. -->
                <div class="relative inline-block text-left">
                  <button
                    @click.stop="openActionMenuId = openActionMenuId === renter.id ? null : renter.id"
                    class="p-1.5 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
                    :title="t('renters.table.actions')"
                    :aria-expanded="openActionMenuId === renter.id"
                  >
                    <EllipsisVerticalIcon class="h-5 w-5" />
                  </button>
                  <div
                    v-if="openActionMenuId === renter.id"
                    class="absolute right-0 mt-1 w-40 rounded-md bg-white shadow-lg ring-1 ring-black ring-opacity-5 z-20"
                  >
                    <div class="py-1">
                      <button
                        @click.stop="openActionMenuId = null; viewRenter(renter)"
                        class="flex w-full items-center gap-2 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                      >
                        <EyeIcon class="h-4 w-4 text-gray-400" />{{ t('common.view') }}
                      </button>
                      <button
                        @click.stop="openActionMenuId = null; editRenter(renter)"
                        class="flex w-full items-center gap-2 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                      >
                        <PencilIcon class="h-4 w-4 text-gray-400" />{{ t('common.edit') }}
                      </button>
                      <button
                        @click.stop="openActionMenuId = null; confirmDelete(renter)"
                        class="flex w-full items-center gap-2 px-4 py-2 text-sm text-red-600 hover:bg-red-50"
                      >
                        <TrashIcon class="h-4 w-4" />{{ t('common.delete') }}
                      </button>
                    </div>
                  </div>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        </div>

        <!-- Pagination -->
        <div v-if="totalPages > 1" class="px-6 py-4 border-t border-gray-200 flex items-center justify-between bg-gray-50">
          <div class="flex items-center space-x-2">
            <span class="text-sm font-medium text-gray-700">
              {{ t('common.pageOf', { current: currentPage, total: totalPages }) }}
            </span>
          </div>

          <div class="flex items-center space-x-2">
            <button
              @click="goToPage(1)"
              :disabled="currentPage === 1"
              class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            >
              {{ t('common.first') }}
            </button>
            <button
              @click="goToPage(currentPage - 1)"
              :disabled="currentPage === 1"
              class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            >
              <ChevronLeftIcon class="h-4 w-4" />
            </button>

            <!-- Page Numbers -->
            <div class="flex items-center space-x-1">
              <button
                v-for="page in visiblePages"
                :key="page"
                @click="goToPage(page)"
                :class="[
                  'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
                  page === currentPage
                    ? 'bg-primary-600 text-white shadow-sm'
                    : 'border border-gray-300 bg-white text-gray-700 shadow-sm hover:bg-gray-100'
                ]"
              >
                {{ page }}
              </button>
            </div>

            <button
              @click="goToPage(currentPage + 1)"
              :disabled="currentPage === totalPages"
              class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            >
              <ChevronRightIcon class="h-4 w-4" />
            </button>
            <button
              @click="goToPage(totalPages)"
              :disabled="currentPage === totalPages"
              class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            >
              {{ t('common.last') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Import Wizard Modal -->
    <BulkImportWizard
      :is-open="showImportWizard"
      initial-type="renters"
      @update:is-open="showImportWizard = $event"
      @import-completed="onImportComplete"
    />

    <!-- Delete Confirmation Modal -->
    <div v-if="showDeleteConfirmation" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex items-center justify-center min-h-screen px-4 py-6 text-center">
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" @click="showDeleteConfirmation = false"></div>
        <div class="relative bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:max-w-lg sm:w-full">
          <div class="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
            <div class="sm:flex sm:items-start">
              <div class="mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-red-100 sm:mx-0 sm:h-10 sm:w-10">
                <ExclamationTriangleIcon class="h-6 w-6 text-red-600" />
              </div>
              <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left">
                <h3 class="text-lg leading-6 font-medium text-gray-900">{{ t('renters.deleteRenter') }}</h3>
                <div class="mt-2">
                  <p class="text-sm text-gray-500">
                    {{ t('renters.deleteConfirmation', { name: renterToDelete ? getDisplayName(renterToDelete) : '' }) }}
                  </p>
                </div>
              </div>
            </div>
          </div>
          <div class="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
            <button
              type="button"
              @click="handleDelete"
              :disabled="isDeleting"
              class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-red-600 text-base font-medium text-white hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50"
            >
              {{ isDeleting ? t('common.deleting') : t('common.delete') }}
            </button>
            <button
              type="button"
              @click="showDeleteConfirmation = false"
              class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 sm:mt-0 sm:ml-3 sm:w-auto sm:text-sm"
            >
              {{ t('common.cancel') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import LeasingTabs from '@/features/leases/components/LeasingTabs.vue'
import {
  MagnifyingGlassIcon,
  UsersIcon,
  UserIcon,
  BuildingOfficeIcon,
  UserGroupIcon,
  BuildingLibraryIcon,
  ArrowsRightLeftIcon,
  ChevronDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ArrowUpTrayIcon,
  ArrowDownTrayIcon,
  PlusIcon,
  EyeIcon,
  PencilIcon,
  TrashIcon,
  EllipsisVerticalIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { renterService, type RenterListSummary, type MoneyAmount } from '@/services/renterService'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import BulkImportWizard from '@/features/import/components/BulkImportWizard.vue'
import { useBulkImportRefresh } from '@/composables/useBulkImportRefresh'
import { useToast } from '@/composables/useToast'

const router = useRouter()
const { t } = useI18n()
const toast = useToast()

// Format a backend Money ({ amount minor units, currency }) for display.
function money(m?: MoneyAmount | null): string {
  if (!m) return '—'
  return formatMoney(fromMinorUnits(m.amount, m.currency), m.currency)
}

// Short per-cycle label for the rent-due column (rent may be monthly/quarterly/etc.).
function cadenceLabel(freq?: string): string {
  return t(`renters.table.cadence.${freq || 'monthly'}`)
}

// Inactive = everyone who isn't currently active (former + other non-active states).
const inactiveRenters = computed(() => {
  const total = summary.value?.total_renters ?? totalRenters.value
  const active = summary.value?.active_renters ?? activeCount.value
  return Math.max(0, total - active)
})

// Simple debounce implementation
function debounce<T extends (...args: any[]) => any>(fn: T, delay: number): (...args: Parameters<T>) => void {
  let timeoutId: ReturnType<typeof setTimeout> | null = null
  return (...args: Parameters<T>) => {
    if (timeoutId) clearTimeout(timeoutId)
    timeoutId = setTimeout(() => fn(...args), delay)
  }
}

// State
const renters = ref<any[]>([])
const summary = ref<RenterListSummary | null>(null)
const isLoading = ref(true)
const searchQuery = ref('')
const typeFilter = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const itemsPerPage = ref(25)
const totalRenters = ref(0)
const showBulkMenu = ref(false)
// Which row's kebab action menu is open (renter id), or null.
const openActionMenuId = ref<string | null>(null)
const showImportWizard = ref(false)
const bulkMenuRef = ref<HTMLElement | null>(null)
const showDeleteConfirmation = ref(false)
const renterToDelete = ref<any>(null)
const isDeleting = ref(false)

// Page-local active count — fallback for the Active KPI / inactive note when the
// tenant-wide summary hasn't loaded yet.
const activeCount = computed(() => renters.value.filter(r => r.status === 'active').length)

// Pagination computed
const totalPages = computed(() => Math.ceil(totalRenters.value / itemsPerPage.value))

const visiblePages = computed(() => {
  const pages: number[] = []
  const total = totalPages.value
  const current = currentPage.value

  // Always show up to 5 page numbers centered around current page
  let start = Math.max(1, current - 2)
  const end = Math.min(total, start + 4)

  // Adjust start if we're near the end
  if (end - start < 4) {
    start = Math.max(1, end - 4)
  }

  for (let i = start; i <= end; i++) {
    pages.push(i)
  }

  return pages
})

function goToPage(page: number) {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
    fetchRenters()
  }
}

// Server-side filtered renters (no client-side filtering needed)
const filteredRenters = computed(() => renters.value)

// Fetch renters from API with server-side search and filters
async function fetchRenters() {
  isLoading.value = true
  try {
    const filters: { search?: string, status?: string, type?: string } = {}
    if (searchQuery.value) filters.search = searchQuery.value
    if (statusFilter.value) filters.status = statusFilter.value
    if (typeFilter.value) filters.type = typeFilter.value

    const response = await renterService.getRenters(currentPage.value, itemsPerPage.value, filters)
    renters.value = response.renters
    totalRenters.value = response.total
    if (response.summary) summary.value = response.summary
  } catch (error) {
    console.error('Failed to fetch renters:', error)
  } finally {
    isLoading.value = false
  }
}

// Debounced search triggers server-side fetch
const debouncedSearch = debounce(() => {
  currentPage.value = 1
  fetchRenters()
}, 300)

// Helper functions
function getDisplayName(renter: any): string {
  if (renter.renter_type === 'individual') {
    return [renter.first_name, renter.last_name].filter(Boolean).join(' ') || 'Unknown'
  }
  return renter.company_name || 'Unknown'
}

function getInitials(renter: any): string {
  const name = getDisplayName(renter)
  return name.split(' ').map(n => n[0]).join('').substring(0, 2).toUpperCase()
}

function getTypeColor(type: string): string {
  const colors: Record<string, string> = {
    individual: 'bg-green-500',
    company: 'bg-blue-500',
    association: 'bg-purple-500',
    government: 'bg-amber-500'
  }
  return colors[type] || 'bg-gray-500'
}

function getTypeBadgeClass(type: string): string {
  const classes: Record<string, string> = {
    individual: 'bg-green-100 text-green-800',
    company: 'bg-blue-100 text-blue-800',
    association: 'bg-purple-100 text-purple-800',
    government: 'bg-amber-100 text-amber-800'
  }
  return classes[type] || 'bg-gray-100 text-gray-800'
}

function getStatusBadgeClass(status: string): string {
  const classes: Record<string, string> = {
    upcoming: 'bg-blue-100 text-blue-800',
    active: 'bg-green-100 text-green-800',
    pending: 'bg-yellow-100 text-yellow-800',
    inactive: 'bg-gray-100 text-gray-800',
    former: 'bg-gray-100 text-gray-600',
    suspended: 'bg-red-100 text-red-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

async function copyRenterCode(code: string) {
  try {
    await navigator.clipboard.writeText(code)
    toast.success('Renter code copied to clipboard')
  } catch (err) {
    console.error('Failed to copy:', err)
  }
}

function viewRenter(renter: any) {
  router.push({ name: 'renters-detail', params: { id: renter.id } })
}

function editRenter(renter: any) {
  router.push({ name: 'renters-edit', params: { id: renter.id } })
}

function confirmDelete(renter: any) {
  renterToDelete.value = renter
  showDeleteConfirmation.value = true
}

async function handleDelete() {
  if (!renterToDelete.value) return

  isDeleting.value = true
  try {
    await renterService.deleteRenter(renterToDelete.value.id)
    // Remove from local list
    renters.value = renters.value.filter(r => r.id !== renterToDelete.value.id)
    totalRenters.value--
    showDeleteConfirmation.value = false
    renterToDelete.value = null
  } catch (error) {
    console.error('Failed to delete renter:', error)
  } finally {
    isDeleting.value = false
  }
}

async function exportRenters() {
  try {
    const blob = await renterService.exportRenters()
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `renters_export_${new Date().toISOString().split('T')[0]}.csv`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to export renters:', error)
  }
}

function onImportComplete() {
  showImportWizard.value = false
  fetchRenters()
}

// Close bulk menu when clicking outside
function handleClickOutside(event: MouseEvent) {
  if (bulkMenuRef.value && !bulkMenuRef.value.contains(event.target as Node)) {
    showBulkMenu.value = false
  }
  // Row kebab menus close on any outside click (the kebab button stops propagation).
  openActionMenuId.value = null
}

// Listen for bulk import refresh
const { onRefresh } = useBulkImportRefresh()
onRefresh(() => {
  console.log('[RenterListView] Bulk import refresh triggered')
  fetchRenters()
})

onMounted(() => {
  fetchRenters()
  document.addEventListener('click', handleClickOutside)
})

// Cleanup
import { onUnmounted } from 'vue'
onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.btn-primary {
  @apply inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500;
}

.btn-secondary {
  @apply inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md shadow-sm text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500;
}

.card {
  @apply bg-white rounded-lg shadow;
}
</style>
