<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-6 flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ t('prospects.title') }}</h1>
          <p class="mt-1 text-sm text-gray-500">{{ t('prospects.subtitle', 'Manage prospect pipeline and applications') }}</p>
        </div>
        <div class="flex items-center space-x-2">
          <button
            @click="showBulkImportModal = true"
            class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
          >
            {{ t('prospects.bulkImport') }}
          </button>
          <button
            @click="showCreateModal = true"
            class="btn-primary flex items-center space-x-2"
          >
            <span>{{ t('prospects.createNew') }}</span>
          </button>
        </div>
      </div>

      <!-- KPI Stats Cards -->
      <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
        <div class="bg-white rounded-lg border border-gray-200 p-4">
          <div class="flex items-center gap-3">
            <div class="p-2 bg-blue-50 rounded-lg">
              <UsersIcon class="h-6 w-6 text-blue-500" />
            </div>
            <div>
              <p class="text-2xl font-bold text-gray-900">{{ totalProspects }}</p>
              <p class="text-sm text-gray-500">{{ t('prospects.stats.total', 'Total Prospects') }}</p>
            </div>
          </div>
        </div>
        <div class="bg-white rounded-lg border border-gray-200 p-4">
          <div class="flex items-center gap-3">
            <div class="p-2 bg-amber-50 rounded-lg">
              <DocumentTextIcon class="h-6 w-6 text-amber-500" />
            </div>
            <div>
              <p class="text-2xl font-bold text-amber-600">{{ applicantCount }}</p>
              <p class="text-sm text-gray-500">{{ t('prospects.stats.applicants', 'Applicants') }}</p>
            </div>
          </div>
        </div>
        <div class="bg-white rounded-lg border border-gray-200 p-4">
          <div class="flex items-center gap-3">
            <div class="p-2 bg-green-50 rounded-lg">
              <CheckCircleIcon class="h-6 w-6 text-green-500" />
            </div>
            <div>
              <p class="text-2xl font-bold text-green-600">{{ approvedCount }}</p>
              <p class="text-sm text-gray-500">{{ t('prospects.stats.approved', 'Approved') }}</p>
            </div>
          </div>
        </div>
        <div class="bg-white rounded-lg border border-gray-200 p-4">
          <div class="flex items-center gap-3">
            <div class="p-2 bg-purple-50 rounded-lg">
              <MagnifyingGlassIcon class="h-6 w-6 text-purple-500" />
            </div>
            <div>
              <p class="text-2xl font-bold text-purple-600">{{ inVettingCount }}</p>
              <p class="text-sm text-gray-500">{{ t('prospects.stats.inVetting', 'In Vetting') }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Filters and Search Bar -->
      <div class="bg-white rounded-lg border border-gray-200 p-4 mb-6">
        <!-- Search Bar -->
        <div class="mb-3">
          <div class="relative">
            <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400" />
            <input
              v-model="searchQuery"
              type="text"
              :placeholder="t('prospects.searchPlaceholder', 'Search prospects...')"
              class="w-full pl-10 pr-4 py-2.5 border border-gray-300 rounded-lg text-sm focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
            />
          </div>
        </div>
        <!-- Filter Dropdowns -->
        <div class="flex items-center space-x-4">
          <!-- Status Filter -->
          <select
            v-model="statusFilter"
            @change="handleStatusFilter"
            class="rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
          >
            <option value="">{{ t('prospects.filters.allStatuses') }}</option>
            <option value="prospect">{{ t('prospects.status.prospect') }}</option>
            <option value="applicant">{{ t('prospects.status.applicant') }}</option>
            <option value="in_vetting">{{ t('prospects.status.in_vetting') }}</option>
            <option value="approved">{{ t('prospects.status.approved') }}</option>
            <option value="rejected">{{ t('prospects.status.rejected') }}</option>
          </select>

          <!-- Source Filter -->
          <select
            v-model="sourceFilter"
            @change="handleSourceFilter"
            class="rounded-md border-gray-300 text-sm focus:border-primary-500 focus:ring-primary-500"
          >
            <option value="">{{ t('prospects.filters.allSources') }}</option>
            <option value="website">{{ t('prospects.source.website') }}</option>
            <option value="agent">{{ t('prospects.source.agent') }}</option>
            <option value="referral">{{ t('prospects.source.referral') }}</option>
            <option value="walk_in">{{ t('prospects.source.walk_in') }}</option>
            <option value="social_media">{{ t('prospects.source.social_media') }}</option>
            <option value="advertisement">{{ t('prospects.source.advertisement') }}</option>
          </select>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="flex items-center space-x-2">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600"></div>
          <span class="text-gray-600">{{ t('common.loading') }}</span>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="card p-6 mb-6 bg-red-50 border border-red-200">
        <div class="flex items-center space-x-3">
          <div class="flex-shrink-0">
            <XCircleIcon class="h-5 w-5 text-red-400" />
          </div>
          <p class="text-sm text-red-700">{{ error }}</p>
        </div>
      </div>

      <!-- Prospect Table / Empty state -->
      <div v-else class="card">
        <!-- Empty state — consistent with other list pages (icon + message) -->
        <div v-if="!filteredProspects.length" class="p-12 text-center" data-testid="prospects-empty">
          <UsersIcon class="mx-auto h-12 w-12 text-gray-400" aria-hidden="true" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('prospects.empty.title') }}</h3>
          <p class="mt-2 text-sm text-gray-500">
            {{ hasActiveFilters ? t('prospects.empty.filtered') : t('prospects.empty.subtitle') }}
          </p>
          <div class="mt-5">
            <button
              v-if="hasActiveFilters"
              type="button"
              class="text-sm font-medium text-primary-600 hover:text-primary-700"
              @click="clearFilters"
            >
              {{ t('prospects.empty.clearFilters') }}
            </button>
            <button
              v-else
              type="button"
              class="btn btn-primary inline-flex items-center gap-1.5"
              @click="showCreateModal = true"
            >
              <UserPlusIcon class="h-4 w-4" aria-hidden="true" />
              {{ t('prospects.createNew') }}
            </button>
          </div>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('prospects.table.name') }}</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('prospects.table.email') }}</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('prospects.table.phone') }}</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('prospects.table.status') }}</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('prospects.table.source') }}</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('prospects.table.createdAt') }}</th>
                <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('prospects.table.actions') }}</th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr
                v-for="prospect in filteredProspects"
                :key="prospect.id"
                class="hover:bg-gray-50 transition-colors"
              >
                <td
                  class="px-6 py-4 max-w-[12rem] truncate text-sm font-medium text-gray-900"
                  :title="prospectName(prospect)"
                >
                  {{ prospectName(prospect) }}
                </td>
                <td
                  class="px-6 py-4 max-w-[16rem] truncate text-sm text-gray-900"
                  :title="prospect.email"
                >
                  {{ prospect.email }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                  {{ prospect.phone_number || '-' }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="statusBadgeClass(prospect.status)"
                  >
                    {{ t(`prospects.status.${prospect.status}`) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                  {{ t(`prospects.source.${prospect.source}`) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                  {{ formatDate(prospect.created_at) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right">
                  <div class="flex items-center justify-end gap-1">
                    <!-- Always-visible View button -->
                    <button
                      @click="viewProspect(prospect.id)"
                      class="p-1.5 rounded text-blue-500 hover:text-blue-700 hover:bg-blue-50"
                      :title="t('common.view')"
                    >
                      <EyeIcon class="h-4 w-4" />
                    </button>
                    <!-- Kebab menu for other actions -->
                    <div class="relative inline-block text-left">
                      <button
                        @click.stop="toggleMenu(prospect.id)"
                        class="p-1.5 rounded text-gray-400 hover:text-gray-600 hover:bg-gray-100"
                        :title="t('common.actionsTitle', 'Actions')"
                      >
                        <EllipsisVerticalIcon class="h-5 w-5" />
                      </button>
                      <div
                        v-if="openMenuId === prospect.id"
                        class="absolute right-0 z-50 mt-1 w-48 rounded-md bg-white shadow-lg ring-1 ring-black ring-opacity-5 py-1"
                      >
                        <button
                          @click="editProspect(prospect); closeMenu()"
                          class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 flex items-center gap-2"
                        >
                          <PencilIcon class="h-4 w-4 text-blue-500" />
                          {{ t('common.edit') }}
                        </button>
                        <div v-if="prospect.status === 'prospect'" class="border-t border-gray-100 my-1"></div>
                        <button
                          v-if="prospect.status === 'prospect'"
                          @click="openApplicationModal(prospect); closeMenu()"
                          class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 flex items-center gap-2"
                        >
                          <DocumentTextIcon class="h-4 w-4 text-emerald-500" />
                          {{ t('prospects.submitApplication') }}
                        </button>
                        <button
                          v-if="prospect.status === 'applicant'"
                          @click="startVettingAction(prospect); closeMenu()"
                          class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 flex items-center gap-2"
                        >
                          <MagnifyingGlassIcon class="h-4 w-4 text-violet-500" />
                          {{ t('prospects.startVetting', 'Start Vetting') }}
                        </button>
                        <button
                          v-if="prospect.status === 'applicant' || prospect.status === 'in_vetting'"
                          @click="approveProspectAction(prospect); closeMenu()"
                          class="w-full text-left px-4 py-2 text-sm text-green-700 hover:bg-green-50 flex items-center gap-2"
                        >
                          <CheckCircleIcon class="h-4 w-4 text-green-500" />
                          {{ t('prospects.approve') }}
                        </button>
                        <button
                          v-if="prospect.status === 'approved'"
                          @click="openConvertModal(prospect); closeMenu()"
                          class="w-full text-left px-4 py-2 text-sm text-teal-700 hover:bg-teal-50 flex items-center gap-2"
                        >
                          <UserPlusIcon class="h-4 w-4 text-teal-500" />
                          {{ t('prospects.convertToRenter', 'Convert to Renter') }}
                        </button>
                        <div v-if="prospect.status !== 'rejected' && prospect.status !== 'renter'" class="border-t border-gray-100 my-1"></div>
                        <button
                          v-if="prospect.status !== 'rejected' && prospect.status !== 'approved' && prospect.status !== 'renter'"
                          @click="openRejectModal(prospect); closeMenu()"
                          class="w-full text-left px-4 py-2 text-sm text-red-700 hover:bg-red-50 flex items-center gap-2"
                        >
                          <XCircleIcon class="h-4 w-4 text-red-500" />
                          {{ t('prospects.reject') }}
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
          <span class="text-sm text-gray-700">
            {{ t('common.pageOf', { current: currentPage, total: totalPages }) }}
          </span>
          <div class="flex items-center space-x-2">
            <button
              @click="previousPage"
              :disabled="currentPage === 1"
              class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            >
              {{ t('common.previous') }}
            </button>
            <button
              @click="nextPage"
              :disabled="currentPage === totalPages"
              class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            >
              {{ t('common.next') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Create Modal -->
      <CreateProspectModal
        v-if="showCreateModal"
        @close="showCreateModal = false"
        @created="handleProspectCreated"
      />

      <!-- Edit Modal -->
      <EditProspectModal
        v-if="showEditModal && selectedProspect"
        :prospect="selectedProspect"
        @close="showEditModal = false"
        @updated="handleProspectUpdated"
      />

      <!-- Application Submission Modal -->
      <ApplicationSubmissionModal
        v-if="showApplicationModal && selectedProspect"
        :prospect-id="selectedProspect.id"
        @close="showApplicationModal = false"
        @submitted="handleApplicationSubmitted"
      />

      <!-- Vetting Status Modal -->
      <VettingStatusModal
        v-if="showVettingModal && selectedProspect"
        :prospect-id="selectedProspect.id"
        @close="showVettingModal = false"
      />

      <!-- Start Vetting Modal -->
      <StartVettingModal
        v-if="showStartVettingModal && selectedProspect"
        :prospect-id="selectedProspect.id"
        @close="showStartVettingModal = false"
        @started="handleVettingStarted"
      />

      <!-- Reject Modal -->
      <RejectProspectModal
        v-if="showRejectModal && selectedProspect"
        :prospect-id="selectedProspect.id"
        @close="showRejectModal = false"
        @rejected="handleProspectRejected"
      />

      <!-- Convert to Renter Modal -->
      <ConvertToRenterModal
        v-if="showConvertModal && selectedProspect"
        :prospect-id="selectedProspect.id"
        @close="showConvertModal = false"
        @converted="handleProspectConverted"
      />

      <!-- Bulk Import Modal -->
      <BulkImportProspectsModal
        v-if="showBulkImportModal"
        @close="showBulkImportModal = false"
        @imported="handleBulkImported"
      />

      <!-- Approve Confirmation Modal -->
      <ConfirmationModal
        :visible="showApproveModal"
        :title="t('prospects.approve')"
        :message="t('prospects.confirmApprove')"
        :confirm-text="t('prospects.approve')"
        :cancel-text="t('common.cancel', 'Cancel')"
        variant="success"
        :show-loader="approvingProspect"
        @confirm="confirmApproveProspect"
        @cancel="cancelApproveProspect"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import { useProspects } from '@/composables/useProspects'
import { useBulkImportRefresh } from '@/composables/useBulkImportRefresh'
import type { Prospect } from '@/types/prospect'
import CreateProspectModal from '../components/CreateProspectModal.vue'
import EditProspectModal from '../components/modals/EditProspectModal.vue'
import ApplicationSubmissionModal from '../components/ApplicationSubmissionModal.vue'
import VettingStatusModal from '../components/VettingStatusModal.vue'
import StartVettingModal from '../components/StartVettingModal.vue'
import RejectProspectModal from '../components/RejectProspectModal.vue'
import ConvertToRenterModal from '../components/ConvertToRenterModal.vue'
import BulkImportProspectsModal from '../components/BulkImportProspectsModal.vue'
import ConfirmationModal from '@/components/common/ConfirmationModal.vue'
import { withSalutation } from '@/utils/salutation'
import {
  PencilIcon,
  DocumentTextIcon,
  MagnifyingGlassIcon,
  CheckCircleIcon,
  XCircleIcon,
  EyeIcon,
  ClipboardDocumentCheckIcon,
  UserPlusIcon,
  EllipsisVerticalIcon,
  UsersIcon
} from '@heroicons/vue/24/outline'

const { t } = useI18n()

const router = useRouter()

const {
  prospects,
  loading,
  error,
  currentPage,
  totalPages,
  totalProspects: serverTotalProspects,
  statusFilter,
  sourceFilter,
  fetchProspects,
  setStatusFilter,
  setSourceFilter,
  nextPage,
  previousPage,
  approveProspect,
  startVetting
} = useProspects()

function prospectName(p: { salutation?: string | null; first_name: string; last_name: string }): string {
  return withSalutation(p.salutation, `${p.first_name} ${p.last_name}`, t)
}

// Search
const searchQuery = ref('')

// Client-side text search on top of server-side status/source filters
const filteredProspects = computed(() => {
  if (!searchQuery.value.trim()) return prospects.value
  const q = searchQuery.value.toLowerCase()
  return prospects.value.filter(p =>
    matchesSearch(p.first_name, q) ||
    matchesSearch(p.last_name, q) ||
    matchesSearch(p.email, q) ||
    p.phone_number?.includes(q)
  )
})

// KPI stat counts — total from server, status counts from current page data
const totalProspects = computed(() => serverTotalProspects.value)
const applicantCount = computed(() => prospects.value.filter(p => p.status === 'applicant' || p.status === 'in_vetting').length)
const approvedCount = computed(() => prospects.value.filter(p => p.status === 'approved').length)
const inVettingCount = computed(() => prospects.value.filter(p => p.status === 'in_vetting').length)

const { onRefresh } = useBulkImportRefresh()

const showCreateModal = ref(false)
const showEditModal = ref(false)
const showApplicationModal = ref(false)
const showVettingModal = ref(false)
const showRejectModal = ref(false)
const showStartVettingModal = ref(false)
const showConvertModal = ref(false)
const showBulkImportModal = ref(false)
const selectedProspect = ref<Prospect | null>(null)

const openMenuId = ref<string | null>(null)

function toggleMenu(id: string) {
  openMenuId.value = openMenuId.value === id ? null : id
}

function closeMenu() {
  openMenuId.value = null
}

const handleOutsideClick = () => {
  openMenuId.value = null
}

let unsubscribeRefresh: (() => void) | null = null

onMounted(() => {
  console.log('[ProspectList] Component mounted')
  fetchProspects()

  // Register for bulk import refresh notifications
  unsubscribeRefresh = onRefresh(() => {
    console.log('[ProspectList] Bulk import completed, refreshing prospect list...')
    fetchProspects()
  })
  console.log('[ProspectList] Registered for bulk import refresh callbacks')

  document.addEventListener('click', handleOutsideClick)
})

onBeforeUnmount(() => {
  console.log('[ProspectList] Component unmounting')
  if (unsubscribeRefresh) {
    unsubscribeRefresh()
  }
  document.removeEventListener('click', handleOutsideClick)
})

function statusBadgeClass(status: string): string {
  const classes: Record<string, string> = {
    prospect: 'bg-blue-100 text-blue-800',
    visiting: 'bg-indigo-100 text-indigo-800',
    applicant: 'bg-amber-100 text-amber-800',
    in_vetting: 'bg-purple-100 text-purple-800',
    approved: 'bg-green-100 text-green-800',
    lease_created: 'bg-teal-100 text-teal-800',
    payment_received: 'bg-cyan-100 text-cyan-800',
    pre_delivery: 'bg-orange-100 text-orange-800',
    delivering: 'bg-lime-100 text-lime-800',
    keys_handed_over: 'bg-emerald-100 text-emerald-800',
    renter: 'bg-green-200 text-green-900',
    former_renter: 'bg-gray-100 text-gray-600',
    rejected: 'bg-red-100 text-red-800',
    closed: 'bg-gray-100 text-gray-800',
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function handleStatusFilter() {
  setStatusFilter(statusFilter.value as any)
}

function handleSourceFilter() {
  setSourceFilter(sourceFilter.value)
}

// True when the empty result is the effect of a search/filter (vs a genuinely
// empty pipeline) — drives the empty-state message + "clear filters" affordance.
const hasActiveFilters = computed(
  () => searchQuery.value.trim() !== '' || statusFilter.value !== '' || sourceFilter.value !== ''
)

function clearFilters() {
  searchQuery.value = ''
  statusFilter.value = ''
  sourceFilter.value = ''
  setStatusFilter('' as any)
  setSourceFilter('')
}

function viewProspect(id: string) {
  router.push({ name: 'prospect-detail', params: { id } })
}

function handleProspectCreated() {
  showCreateModal.value = false
  fetchProspects()
}

function editProspect(prospect: Prospect) {
  selectedProspect.value = prospect
  showEditModal.value = true
}

function handleProspectUpdated() {
  showEditModal.value = false
  selectedProspect.value = null
  fetchProspects()
}

function openApplicationModal(prospect: Prospect) {
  selectedProspect.value = prospect
  showApplicationModal.value = true
}

function handleApplicationSubmitted() {
  showApplicationModal.value = false
  selectedProspect.value = null
  fetchProspects()
}

function viewVettingStatus(prospect: Prospect) {
  selectedProspect.value = prospect
  showVettingModal.value = true
}

const showApproveModal = ref(false)
const approvingProspect = ref(false)

function approveProspectAction(prospect: Prospect) {
  selectedProspect.value = prospect
  showApproveModal.value = true
}

async function confirmApproveProspect() {
  if (!selectedProspect.value) return
  approvingProspect.value = true
  try {
    await approveProspect(selectedProspect.value.id)
    showApproveModal.value = false
    selectedProspect.value = null
    fetchProspects()
  } catch (e) {
    console.error('Failed to approve prospect:', e)
  } finally {
    approvingProspect.value = false
  }
}

function cancelApproveProspect() {
  showApproveModal.value = false
  selectedProspect.value = null
}

function openRejectModal(prospect: Prospect) {
  selectedProspect.value = prospect
  showRejectModal.value = true
}

function handleProspectRejected() {
  showRejectModal.value = false
  selectedProspect.value = null
  fetchProspects()
}

function formatDate(date: string) {
  return formatCalendarDate(date)
}

function startVettingAction(prospect: Prospect) {
  selectedProspect.value = prospect
  showStartVettingModal.value = true
}

function handleVettingStarted() {
  showStartVettingModal.value = false
  selectedProspect.value = null
  fetchProspects()
}

function openConvertModal(prospect: Prospect) {
  selectedProspect.value = prospect
  showConvertModal.value = true
}

function handleProspectConverted() {
  showConvertModal.value = false
  selectedProspect.value = null
  fetchProspects()
}

function handleBulkImported() {
  showBulkImportModal.value = false
  fetchProspects()
}
</script>
