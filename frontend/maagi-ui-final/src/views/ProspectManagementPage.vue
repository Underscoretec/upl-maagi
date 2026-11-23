<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  Plus,
  Eye,
  Edit,
  Trash2,
  CheckCircle,
  ShieldCheck,
  Upload,
  Filter,
  UserPlus,
  X,
  Mail,
  Phone,
} from 'lucide-vue-next'
import { prospectApi } from '@/services/prospectApi'
import type { Prospect } from '@/services/prospectApi'
import BulkImportModal from '@/components/prospects/BulkImportModal.vue'
import ProspectApproveModal from '@/components/prospects/ProspectApproveModal.vue'
import StartVettingModal from '@/components/prospects/StartVettingModal.vue'
import DateTimeDisplay from '@/components/ui/DateTimeDisplay.vue'
import FilterSheet from '@/components/ui/FilterSheet.vue'
import ActionsMenu from '@/components/ui/ActionsMenu.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type { ActionItem } from '@/components/ui/ActionsMenu.vue'
import { toast } from '@/utils/toast'
import { customConfirm } from '@/utils/confirm'
import { useRolePermissions } from '@/composables/useRolePermissions'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import SearchInput from '@/components/ui/SearchInput.vue'

const router = useRouter()
const { t } = useTranslation()
const { can, record403Permission, isDenied } = useRolePermissions()
const canCreateProspect = computed(() => can('prospects:*') || can('prospects:write'))
/** Disable create after backend 403 (authoritative). */
const createProspectDisabled = computed(() => isDenied('prospects:write'))
const canEditProspect = computed(() => can('prospects:*') || can('prospects:write'))

const showBulkImportModal = ref(false)
const showFilterSheet = ref(false)
const showApproveModal = ref(false)
const selectedProspectForApproval = ref<Prospect | null>(null)
const showStartVettingModal = ref(false)
const selectedProspectForVetting = ref<Prospect | null>(null)
const isStartingVetting = ref(false)

const prospects = ref<Prospect[]>([])
const isLoading = ref(true)
const totalProspects = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const searchQuery = ref('')

// Filters
const selectedStatus = ref<string>('all')

onMounted(async () => {
  await fetchProspects()
})

const fetchProspects = async () => {
  isLoading.value = true
  try {
    const filters: Record<string, string | number> = {
      page: currentPage.value,
      page_size: pageSize.value,
    }

    if (selectedStatus.value !== 'all') {
      filters.status = selectedStatus.value
    }

    if (searchQuery.value) {
      filters.search = searchQuery.value
    }

    const response = await prospectApi.getProspects(filters)
    let results = response.data.prospects || []

    // Client-side search fallback if backend doesn't filter by search param
    if (searchQuery.value && results.length > 0) {
      const q = searchQuery.value.toLowerCase()
      const filtered = results.filter((p: Record<string, unknown>) => {
        const name = `${p.first_name || ''} ${p.last_name || ''}`.toLowerCase()
        const email = String(p.email || '').toLowerCase()
        const phone = String(p.phone || '').toLowerCase()
        return name.includes(q) || email.includes(q) || phone.includes(q)
      })
      // Only use client-side if it reduced results (meaning backend didn't filter)
      if (filtered.length < results.length) results = filtered
    }

    prospects.value = results
    totalProspects.value = response.data.total || results.length
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('prospects:read')
    else {
      const errorMessage = error instanceof Error ? error.message : 'Failed to fetch prospects'
      toast.error({
        key: 'prospects.fetchFailed',
        fallback: errorMessage,
      }, { timeout: 5000 })
    }
    prospects.value = []
  } finally {
    isLoading.value = false
  }
}

// Watch for filter changes (excluding searchQuery to prevent focus loss)
watch([selectedStatus], () => {
  currentPage.value = 1
  fetchProspects()
})

// Watch searchQuery with debounce
let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null
watch(searchQuery, () => {
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
  searchDebounceTimer = setTimeout(() => {
    currentPage.value = 1
    fetchProspects()
  }, 400)
})

// Handle search from SearchInput component
const handleSearch = (value: string) => {
  searchQuery.value = value
}

// Handle clear from SearchInput component
const handleClearSearch = () => {
  searchQuery.value = ''
}

const totalPages = computed(() => Math.ceil(totalProspects.value / pageSize.value))

const breadcrumbItems = computed(() => [{ label: t('prospects.list.title', 'Prospect Management') }])

const paginationText = computed(() => {
  const from = (currentPage.value - 1) * pageSize.value + 1
  const to = Math.min(currentPage.value * pageSize.value, totalProspects.value)
  const total = totalProspects.value
  return t('common.pagination.showing', 'Showing {{from}} to {{to}} of {{total}}', { from, to, total })
})

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
    fetchProspects()
  }
}

const handleViewProspect = (id: string) => {
  router.push(`/prospect-management/${id}`)
}

const handleEditProspect = (id: string) => {
  router.push(`/prospect-management/${id}/edit`)
}

const handleDeleteProspect = async (prospect: Prospect) => {
  const confirmed = await customConfirm(
    t(
      'prospects.messages.deleteConfirm',
      'Are you sure you want to delete this prospect? This action cannot be undone.',
    ),
    {
      title: t('prospects.messages.deleteTitle', 'Delete Prospect'),
      type: 'danger',
      confirmText: t('common.buttons.delete', 'Delete'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )

  if (!confirmed) {
    return
  }

  try {
    await prospectApi.deleteProspect(prospect.id)
    await fetchProspects()
  } catch {
    // Error is already handled by prospectApi with toast notification
  }
}

// Promote-to-Renter list-row action removed: that step is workflow-gated and
// the prospect detail page is the only place it should surface, where the
// state machine gates it correctly.

// Per the backend's `/transitions` set: `approve` is only exposed once
// vetting has begun (status === 'in_vetting'). On `applicant` /
// `application_submitted` the next step is Start Vetting, NOT Approve —
// trying to approve from there 409s. Mirrors the same predicate split now
// used on the prospect detail page.
const canStartVetting = (prospect: Prospect) => {
  const s = prospect.status
  return s === 'applicant' || s === 'application_submitted'
}
const canApprove = (prospect: Prospect) => prospect.status === 'in_vetting'

const handleOpenApproveModal = (prospect: Prospect) => {
  selectedProspectForApproval.value = prospect
  showApproveModal.value = true
}

const handleApproveModalClose = () => {
  showApproveModal.value = false
  selectedProspectForApproval.value = null
}

const handleApproveSuccess = () => {
  fetchProspects()
  handleApproveModalClose()
}

const handleOpenStartVetting = (prospect: Prospect) => {
  selectedProspectForVetting.value = prospect
  showStartVettingModal.value = true
}
const handleStartVettingClose = () => {
  showStartVettingModal.value = false
  selectedProspectForVetting.value = null
  isStartingVetting.value = false
}
async function handleStartVettingSubmit(payload: {
  workflow_type: 'standard' | 'expedited'
  auto_approve: boolean
}) {
  const target = selectedProspectForVetting.value
  if (!target) return
  isStartingVetting.value = true
  try {
    await prospectApi.startVetting(target.id, payload)
    toast.success(
      t('prospects.vetting.startSuccess', 'Vetting started. Status updated to In Vetting.'),
      { timeout: 4000 },
    )
    handleStartVettingClose()
    await fetchProspects()
  } catch (err: unknown) {
    const axiosErr = err as {
      response?: { data?: { details?: string; message?: string } }
      message?: string
    }
    const msg =
      axiosErr?.response?.data?.details ||
      axiosErr?.response?.data?.message ||
      axiosErr?.message ||
      t('prospects.vetting.startFailed', 'Failed to start vetting')
    toast.error(msg, { timeout: 5000 })
  } finally {
    isStartingVetting.value = false
  }
}

function prospectDisplayName(p: Prospect | null): string {
  if (!p) return ''
  return [p.first_name, p.last_name].filter(Boolean).join(' ').trim() || p.email || ''
}

const getProspectActions = (prospect: Prospect): ActionItem[] => {
  const actions: ActionItem[] = [
    {
      id: 'view',
      label: t('common.buttons.view', 'View') || 'View',
      icon: Eye,
      onClick: () => handleViewProspect(prospect.id),
    },
    {
      id: 'edit',
      label: t('common.buttons.edit', 'Edit') || 'Edit',
      icon: Edit,
      onClick: () => handleEditProspect(prospect.id),
    },
  ]

  if (canStartVetting(prospect)) {
    actions.push({
      id: 'start-vetting',
      label: t('prospects.vetting.startVetting', 'Start Vetting') || 'Start Vetting',
      icon: ShieldCheck,
      onClick: () => handleOpenStartVetting(prospect),
    })
  }

  if (canApprove(prospect)) {
    actions.push({
      id: 'approve',
      label: t('prospects.detail.approve', 'Approve') || 'Approve',
      icon: CheckCircle,
      onClick: () => handleOpenApproveModal(prospect),
    })
  }

  // "Promote to Renter" intentionally removed from the row menu (Serge): the
  // canonical flow requires walking the prospect through Record Payment →
  // Schedule Inspection → Start Delivery → Hand Over Keys before promotion
  // is even valid. Surfacing it as a one-click on the list misleads operators
  // into trying it too early. The CTA still lives on the prospect detail page
  // where the workflow gates it correctly.

  actions.push({
    id: 'delete',
    label: t('common.buttons.delete', 'Delete') || 'Delete',
    icon: Trash2,
    onClick: () => handleDeleteProspect(prospect),
    variant: 'destructive',
  })

  return actions
}

const handleBulkImportSuccess = () => {
  fetchProspects()
  showBulkImportModal.value = false
}

const handleEmailProspect = (prospect: Prospect) => {
  if (prospect.email) {
    window.location.href = `mailto:${prospect.email}`
  }
}

const handleCallProspect = (prospect: Prospect) => {
  if (prospect.phone) {
    window.location.href = `tel:${prospect.phone}`
  }
}

const getStatusBadgeClass = (status: string) => {
  // Status palette covers every prospect lifecycle stage emitted by the
  // backend's `prospect_to_renter` workflow — including the post-approval
  // stages (lease_created, payment_received, pre_delivery, …) which
  // previously fell through to the default grey "prospect" style.
  const statusClasses: Record<string, string> = {
    prospect: 'bg-zinc-50 text-zinc-600 border-zinc-200',
    applicant: 'bg-blue-50 text-blue-800 border-blue-300',
    application_submitted: 'bg-blue-50 text-blue-800 border-blue-300',
    in_vetting: 'bg-amber-50 text-amber-700 border-amber-300',
    approved: 'bg-emerald-50 text-emerald-700 border-emerald-300',
    rejected: 'bg-rose-50 text-rose-700 border-rose-300',
    lease_created: 'bg-violet-50 text-violet-700 border-violet-300',
    payment_received: 'bg-emerald-50 text-emerald-700 border-emerald-300',
    pre_delivery: 'bg-indigo-50 text-indigo-700 border-indigo-300',
    delivering: 'bg-indigo-50 text-indigo-700 border-indigo-300',
    keys_handed_over: 'bg-emerald-50 text-emerald-800 border-emerald-300',
    renter: 'bg-primary-50 text-primary-700 border-primary-300',
    former_renter: 'bg-zinc-100 text-zinc-600 border-zinc-200',
    closed: 'bg-zinc-100 text-zinc-500 border-zinc-200',
  }
  return statusClasses[status] || statusClasses.prospect
}

/** Human-friendly label for a prospect status, falling back to a humanised
 *  form of the raw key ("payment_received" → "Payment received") if no
 *  i18n entry exists yet. */
const statusLabel = (status: string): string => {
  const key = `prospects.status.${status}`
  const translated = t(key, '')
  if (translated && translated !== key) return translated
  return status.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())
}
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <LockOverlay permission="prospects:read" />
    <PageHeader
      :title="t('prospects.list.title', 'Prospect Management')"
      :description="`${totalProspects} ${totalProspects === 1 ? t('prospects.singular', 'Prospect') : t('prospects.plural', 'Prospects')}`"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <button
          @click="showBulkImportModal = true"
          :disabled="createProspectDisabled"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-md border border-zinc-200/60 hover:bg-accent transition-colors text-sm font-medium disabled:opacity-50 disabled:pointer-events-none"
        >
          <Upload class="w-4 h-4" />
          {{ t('prospects.list.bulkImportButton', 'Bulk Import') }}
        </button>
        <button
          @click="router.push('/prospect-management/create')"
          :disabled="createProspectDisabled"
          class="inline-flex items-center gap-2 px-5 py-2.5 rounded-md bg-primary text-white hover:bg-primary/90 transition-colors text-sm font-medium shadow-sm disabled:opacity-50 disabled:pointer-events-none"
        >
          <Plus class="w-5 h-5" />
          {{ t('prospects.list.createButton', 'Create Prospect') }}
        </button>
      </template>
    </PageHeader>

    <!-- Search and Filters - Unified Control Group -->
    <div class="bg-card border border-slate-200 dark:border-slate-700 rounded-xl p-4 mb-6 shadow-sm">
      <div class="flex items-center gap-3">
        <!-- Integrated Search Bar -->
        <SearchInput
          v-model="searchQuery"
          :placeholder="t('prospects.searchPlaceholder', 'Search by name, email, or phone...')"
          class="flex-1"
          @search="handleSearch"
          @clear="handleClearSearch"
        />

        <!-- Filter Button - Grouped with Search -->
        <button
          @click="showFilterSheet = true"
          class="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg border border-zinc-200 hover:bg-zinc-50 transition-colors text-sm font-medium shrink-0"
          type="button"
        >
          <Filter class="w-4 h-4" />
          {{ t('common.buttons.filter', 'Filters') }}
        </button>
      </div>
    </div>

    <!-- Filter Sheet -->
    <FilterSheet
      :isOpen="showFilterSheet"
      @close="showFilterSheet = false"
      @apply="showFilterSheet = false"
    >
      <!-- Status Filter -->
      <div class="mb-6">
        <label class="block text-sm font-medium text-foreground mb-2">
          {{ t('common.status', 'Status') }}
        </label>
        <select
          v-model="selectedStatus"
          class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background"
        >
          <option value="all">{{ t('prospects.filters.allStatuses', 'All Statuses') }}</option>
          <option value="prospect">{{ t('prospects.status.prospect', 'Prospect') }}</option>
          <option value="applicant">{{ t('prospects.status.applicant', 'Applicant') }}</option>
          <option value="application_submitted">
            {{ t('prospects.status.application_submitted', 'Application Submitted') }}
          </option>
          <option value="in_vetting">{{ t('prospects.status.in_vetting', 'In vetting') }}</option>
          <option value="approved">{{ t('prospects.status.approved', 'Approved') }}</option>
          <option value="lease_created">{{ t('prospects.status.lease_created', 'Lease created') }}</option>
          <option value="payment_received">
            {{ t('prospects.status.payment_received', 'Payment received') }}
          </option>
          <option value="pre_delivery">{{ t('prospects.status.pre_delivery', 'Pre-delivery') }}</option>
          <option value="delivering">{{ t('prospects.status.delivering', 'Delivering') }}</option>
          <option value="keys_handed_over">
            {{ t('prospects.status.keys_handed_over', 'Keys handed over') }}
          </option>
          <option value="renter">{{ t('prospects.status.renter', 'Renter') }}</option>
          <option value="rejected">{{ t('prospects.status.rejected', 'Rejected') }}</option>
          <option value="closed">{{ t('prospects.status.closed', 'Closed') }}</option>
        </select>
      </div>
    </FilterSheet>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
      <div
        class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary"
      ></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="prospects.length === 0" class="text-center py-16">
      <div class="max-w-md mx-auto">
        <div class="relative mb-8">
          <div class="absolute inset-0 flex items-center justify-center">
            <div class="w-32 h-32 bg-primary/10 rounded-full"></div>
          </div>
          <UserPlus class="relative w-24 h-24 text-primary mx-auto" />
        </div>
        <h3 class="text-2xl font-bold text-foreground mb-3">
          {{ t('prospects.list.empty', 'No Prospects Yet') }}
        </h3>
        <p class="text-muted-foreground mb-6 text-lg">
          {{ t('prospects.list.emptyDescription', 'Get started by creating your first prospect or importing multiple prospects from CSV') }}
        </p>
        <div class="flex flex-col sm:flex-row gap-3 justify-center">
          <button
            @click="router.push('/prospect-management/create')"
            :disabled="createProspectDisabled"
            class="inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors shadow-md hover:shadow-lg disabled:opacity-50 disabled:pointer-events-none"
          >
            <Plus class="w-5 h-5" />
            {{ t('prospects.list.createButton', 'Create Prospect') }}
          </button>
          <button
            @click="showBulkImportModal = true"
            :disabled="createProspectDisabled"
            class="inline-flex items-center justify-center gap-2 px-6 py-3 text-base font-medium rounded-md border-2 border-primary text-primary hover:bg-primary/5 transition-colors disabled:opacity-50 disabled:pointer-events-none"
          >
            <Upload class="w-5 h-5" />
            {{ t('prospects.list.bulkImportButton', 'Bulk Import') }}
          </button>
        </div>
        <p class="text-sm text-muted-foreground mt-6">
          <span class="font-medium">{{ t('prospects.list.quickTipLabel', 'Quick tip:') }}</span>
          {{ t('prospects.list.quickTip', 'Use bulk import to add multiple prospects at once using our CSV template') }}
        </p>
      </div>
    </div>

    <!-- Prospects Table -->
    <div v-else class="bg-card rounded-xl border border-slate-200 dark:border-slate-700 shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full sm:table-fixed text-sm">
          <thead class="bg-slate-50 dark:bg-slate-800/50 border-b border-slate-200 dark:border-slate-700">
            <tr>
              <th
                class="w-[22%] min-w-[100px] px-3 sm:px-4 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                {{ t('prospects.table.name', 'Name') }}
              </th>
              <th
                class="hidden sm:table-cell w-[30%] min-w-[140px] px-4 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                {{ t('prospects.table.contact', 'Contact') }}
              </th>
              <th
                class="w-[14%] min-w-[72px] px-3 sm:px-4 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                {{ t('prospects.table.status', 'Status') }}
              </th>
              <th
                class="hidden md:table-cell w-[14%] min-w-[88px] px-4 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                {{ t('prospects.table.created', 'Created') }}
              </th>
              <th
                class="w-[18%] min-w-[80px] max-w-[180px] px-3 sm:px-4 py-3 text-right text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                <!-- Actions -->
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-200 dark:divide-slate-700">
            <tr
              v-for="prospect in prospects"
              :key="prospect.id"
              class="hover:bg-slate-50 dark:hover:bg-slate-800/30 transition-colors group"
              style="height: 48px;"
            >
              <td class="px-3 sm:px-4 py-2.5 min-w-0">
                <a
                  @click.prevent="handleViewProspect(prospect.id)"
                  class="text-[13px] font-semibold text-zinc-900 hover:text-primary hover:underline cursor-pointer leading-tight block truncate"
                >
                  {{ prospect.first_name }} {{ prospect.last_name }}
                </a>
              </td>
              <td class="hidden sm:table-cell px-4 py-2.5 min-w-0">
                <p class="text-[13px] text-zinc-500 leading-tight truncate">{{ prospect.email || '—' }}</p>
                <p class="text-xs text-zinc-500 leading-tight font-mono mt-0.5 truncate">{{ prospect.phone_number || '—' }}</p>
              </td>
              <td class="px-3 sm:px-4 py-2.5">
                <span
                  :class="getStatusBadgeClass(prospect.status)"
                  class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium border whitespace-nowrap"
                >
                  {{ statusLabel(prospect.status) }}
                </span>
              </td>
              <td class="hidden md:table-cell px-4 py-2.5 whitespace-nowrap">
                <DateTimeDisplay :value="prospect.created_at" />
              </td>
              <td class="px-3 sm:px-4 py-2.5 text-right">
                <div class="flex items-center justify-end gap-2">
                  <!-- Start Vetting (visible on applicant) — must precede
                       Approve per the backend's `/transitions` set. -->
                  <button
                    v-if="canStartVetting(prospect)"
                    @click.stop="handleOpenStartVetting(prospect)"
                    class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md bg-primary text-white hover:bg-primary/90 text-xs font-medium transition-colors"
                    :title="t('prospects.vetting.startVetting', 'Start Vetting')"
                  >
                    <ShieldCheck class="h-3.5 w-3.5" />
                    {{ t('prospects.vetting.startVetting', 'Start Vetting') }}
                  </button>
                  <!-- Approve (visible only on in_vetting now; was applicant
                       too which 409'd against the backend transition set). -->
                  <button
                    v-if="canApprove(prospect)"
                    @click.stop="handleOpenApproveModal(prospect)"
                    class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md bg-green-600 text-white hover:bg-green-700 text-xs font-medium transition-colors"
                    :title="t('prospects.detail.approve', 'Approve')"
                  >
                    <CheckCircle class="h-3.5 w-3.5" />
                    {{ t('prospects.detail.approve', 'Approve') }}
                  </button>
                  <!-- Quick Actions (visible on hover) -->
                  <button
                    v-if="prospect.email"
                    @click.stop="handleEmailProspect(prospect)"
                    class="sm:opacity-0 sm:group-hover:opacity-100 p-1.5 rounded hover:bg-zinc-100 text-zinc-500 hover:text-primary transition-all"
                    :aria-label="$t('common.email')"
                  >
                    <Mail class="h-4 w-4" />
                  </button>
                  <button
                    v-if="prospect.phone"
                    @click.stop="handleCallProspect(prospect)"
                    class="sm:opacity-0 sm:group-hover:opacity-100 p-1.5 rounded hover:bg-zinc-100 text-zinc-500 hover:text-primary transition-all"
                    :aria-label="$t('common.call')"
                  >
                    <Phone class="h-4 w-4" />
                  </button>
                  <button
                    @click.stop="handleEditProspect(prospect.id)"
                    :disabled="createProspectDisabled"
                    class="sm:opacity-0 sm:group-hover:opacity-100 p-1.5 rounded hover:bg-zinc-100 text-zinc-500 hover:text-primary transition-all disabled:opacity-50 disabled:pointer-events-none"
                    :aria-label="$t('common.edit')"
                  >
                    <Edit class="h-4 w-4" />
                  </button>
                  <ActionsMenu
                    :actions="getProspectActions(prospect)"
                    align="right"
                  />
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div
        v-if="totalPages > 1"
        class="px-4 sm:px-6 py-4 border-t border-border flex items-center justify-between"
      >
        <div class="text-sm text-muted-foreground">
          <span class="hidden sm:inline">{{ paginationText }}</span>
          <span class="sm:hidden">{{ totalProspects }} total</span>
        </div>
        <div class="flex items-center gap-2">
          <button
            @click="goToPage(currentPage - 1)"
            :disabled="currentPage === 1"
            class="px-3 py-1 text-sm border border-zinc-200/60 rounded-md hover:bg-accent hover:text-accent-foreground disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {{ t('common.buttons.previous', 'Previous') }}
          </button>
          <span class="sm:hidden text-xs text-zinc-500 font-mono">{{ currentPage }}/{{ totalPages }}</span>
          <button
            @click="goToPage(currentPage + 1)"
            :disabled="currentPage >= totalPages"
            class="px-3 py-1 text-sm border border-zinc-200/60 rounded-md hover:bg-accent hover:text-accent-foreground disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {{ t('common.buttons.next', 'Next') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Bulk Import Modal -->
    <BulkImportModal
      :isOpen="showBulkImportModal"
      @close="showBulkImportModal = false"
      @success="handleBulkImportSuccess"
    />

    <!-- Approve Prospect Modal -->
    <ProspectApproveModal
      v-if="selectedProspectForApproval"
      :is-open="showApproveModal"
      :prospect="selectedProspectForApproval"
      @close="handleApproveModalClose"
      @success="handleApproveSuccess"
    />

    <!-- Start Vetting Modal — opens from per-row action on applicant -->
    <StartVettingModal
      :is-open="showStartVettingModal"
      :prospect-name="prospectDisplayName(selectedProspectForVetting)"
      :is-submitting="isStartingVetting"
      @close="handleStartVettingClose"
      @submit="handleStartVettingSubmit"
    />
  </div>
</template>

