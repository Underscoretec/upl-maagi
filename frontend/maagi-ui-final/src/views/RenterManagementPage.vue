<script setup lang="ts">
import { ref, onMounted, watch, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  Eye,
  Edit,
  Trash2,
  Users,
  Upload,
  Filter,
  X,
  Mail,
  Phone,
  Download,
  ShieldX,
  Link,
  Unlink,
} from 'lucide-vue-next'
import { renterApi } from '@/services/renterApi'
import type { Renter } from '@/types/renter'
import BulkImportModal from '@/components/renters/BulkImportModal.vue'
import DateTimeDisplay from '@/components/ui/DateTimeDisplay.vue'
import FilterSheet from '@/components/ui/FilterSheet.vue'
import FilterSelect from '@/components/ui/FilterSelect.vue'
import type { FilterSelectOption } from '@/components/ui/FilterSelect.vue'
import ActiveFilterChips from '@/components/ui/ActiveFilterChips.vue'
import type { ActiveChip } from '@/components/ui/ActiveFilterChips.vue'
import Button from '@/components/ui/Button.vue'
import ActionsMenu from '@/components/ui/ActionsMenu.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type { ActionItem } from '@/components/ui/ActionsMenu.vue'
import { customConfirm } from '@/utils/confirm'
import { toast } from '@/utils/toast'
import { useRolePermissions } from '@/composables/useRolePermissions'
import LockOverlay from '@/components/ui/LockOverlay.vue'

const router = useRouter()
const { t } = useTranslation()
const { can, record403Permission, isDenied } = useRolePermissions()
/** Disable create/onboard actions after backend 403 (authoritative). */
const createRenterDisabled = computed(() => isDenied('renters:write'))
const canEditRenter = computed(() => can('renters:*') || can('renters:write'))

const showBulkImportModal = ref(false)
const showFilterSheet = ref(false)
const showRejectModal = ref(false)
const rejectRenterTarget = ref<Renter | null>(null)
const rejectReason = ref('')
const isSubmittingReject = ref(false)

const renters = ref<Renter[]>([])
const isLoading = ref(true)
const totalRenters = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const searchQuery = ref('')

// Filters
const selectedStatus = ref<string>('all')
const selectedType = ref<string>('all')
const selectedVerification = ref<string>('all')

onMounted(async () => {
  await fetchRenters()
})

const fetchRenters = async () => {
  isLoading.value = true
  try {
    if (selectedVerification.value === 'pending_list') {
      const response = await renterApi.getPendingVerificationRenters()
      renters.value = response.data.renters || []
      totalRenters.value = response.data.total || 0
      return
    }
    if (selectedVerification.value === 'verified_list') {
      const response = await renterApi.getVerifiedRenters()
      renters.value = response.data.renters || []
      totalRenters.value = response.data.total || 0
      return
    }

    const filters: Record<string, string | number> = {
      page: currentPage.value,
      page_size: pageSize.value,
    }

    if (selectedStatus.value !== 'all') {
      filters.status = selectedStatus.value
    }

    if (selectedType.value !== 'all') {
      filters.renter_type = selectedType.value
    }

    if (selectedVerification.value !== 'all') {
      filters.verification_status = selectedVerification.value
    }

    if (searchQuery.value) {
      filters.search = searchQuery.value
    }

    const response = await renterApi.getRenters(filters)
    renters.value = response.data.renters || []
    totalRenters.value = response.data.total || 0
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('renters:read')
    else console.error('Failed to fetch renters:', error)
    renters.value = []
  } finally {
    isLoading.value = false
  }
}

// Watch for filter changes (excluding searchQuery to prevent focus loss)
watch([selectedStatus, selectedType, selectedVerification], () => {
  currentPage.value = 1
  fetchRenters()
})

// Watch searchQuery separately
watch(searchQuery, () => {
  currentPage.value = 1
  fetchRenters()
})

// Handle search from SearchInput component
const handleSearch = (value: string) => {
  searchQuery.value = value
}

// Handle clear from SearchInput component
const handleClearSearch = () => {
  searchQuery.value = ''
}

const totalPages = computed(() => Math.ceil(totalRenters.value / pageSize.value))

const breadcrumbItems = computed(() => [{ label: t('features.navigation.renterManagement', 'Renter Management') }])

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
    fetchRenters()
  }
}

const handleOnboardRenter = () => {
  router.push({ name: 'renter-onboard' })
}

const handleViewRenter = (id: string) => {
  router.push(`/renter-management/${id}`)
}

const handleEditRenter = (id: string) => {
  router.push(`/renter-management/${id}/edit`)
}

const handleDeleteRenter = async (renter: Renter) => {
  const confirmed = await customConfirm(
    t('renters.messages.deleteConfirm', 'Are you sure you want to delete this renter?'),
    {
      title: t('renters.messages.deleteTitle', 'Delete Renter'),
      type: 'danger',
      confirmText: t('common.buttons.delete', 'Delete'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )
  if (confirmed) {
    try {
      await renterApi.deleteRenter(renter.id)
      await fetchRenters()
    } catch (error) {
      console.error('Failed to delete renter:', error)
    }
  }
}

const openRejectModal = (r: Renter) => {
  rejectRenterTarget.value = r
  rejectReason.value = ''
  showRejectModal.value = true
}

const closeRejectModal = () => {
  showRejectModal.value = false
  rejectRenterTarget.value = null
  rejectReason.value = ''
}

const submitRejectProfile = async () => {
  const target = rejectRenterTarget.value
  const reason = rejectReason.value?.trim()
  if (!target || !reason) return
  isSubmittingReject.value = true
  try {
    await renterApi.rejectRenterProfile(target.id, reason)
    closeRejectModal()
    await fetchRenters()
  } catch (error) {
    console.error('Failed to reject renter:', error)
  } finally {
    isSubmittingReject.value = false
  }
}

const handleExportCSV = async () => {
  try {
    const blob = await renterApi.exportRentersCSV()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `renters_export_${new Date().toISOString().slice(0, 10)}.csv`
    a.click()
    URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to export renters:', error)
  }
}

const getRenterActions = (renter: Renter): ActionItem[] => {
  const actions: ActionItem[] = [
    {
      id: 'view',
      label: t('renters.viewDetails') || 'View Details',
      icon: Eye,
      onClick: () => handleViewRenter(renter.id),
    },
    {
      id: 'edit',
      label: t('renters.editRenter') || 'Edit',
      icon: Edit,
      onClick: () => handleEditRenter(renter.id),
    },
  ]

  if (canSendInvitation(renter)) {
    actions.push({
      id: 'send-invitation',
      label: isInvitationResend(renter)
        ? t('renters.detail.resendPortalInvitation', 'Resend portal invitation')
        : t('renters.detail.sendPortalInvitation', 'Send portal invitation'),
      icon: Mail,
      onClick: () => handleSendRenterInvitation(renter),
    })
  }

  actions.push({
    id: 'delete',
    label: t('renters.deleteRenter') || 'Delete',
    icon: Trash2,
    onClick: () => handleDeleteRenter(renter),
    variant: 'destructive',
  })

  return actions
}


const clearFilters = () => {
  selectedStatus.value = 'all'
  selectedType.value = 'all'
  selectedVerification.value = 'all'
  searchQuery.value = ''
  showFilterSheet.value = false
  currentPage.value = 1
  fetchRenters()
}

const renterStatusOptions: FilterSelectOption[] = [
  { value: 'all', label: t('renters.filters.all') },
  { value: 'active', label: t('renters.status.active') },
  { value: 'pending', label: t('renters.status.pending') },
  { value: 'inactive', label: t('renters.status.inactive') },
  { value: 'former', label: t('renters.status.former') },
  { value: 'suspended', label: t('renters.status.suspended') },
  { value: 'blacklisted', label: t('renters.status.blacklisted') },
]
const renterTypeOptions: FilterSelectOption[] = [
  { value: 'all', label: t('renters.filters.all') },
  { value: 'individual', label: t('renters.renterType.individual') },
  { value: 'corporate', label: t('renters.renterType.corporate') },
]
const renterVerificationOptions: FilterSelectOption[] = [
  { value: 'all', label: t('renters.filters.all') },
  { value: 'pending_list', label: t('renters.filters.pendingVerification', 'Pending verification') },
  { value: 'verified_list', label: t('renters.filters.verified', 'Verified') },
  { value: 'verified', label: t('renters.verificationStatus.verified') },
  { value: 'pending', label: t('renters.verificationStatus.pending') },
  { value: 'expired', label: t('renters.verificationStatus.expired') },
  { value: 'incomplete', label: t('renters.verificationStatus.incomplete') },
]
const activeFilterChips = computed<ActiveChip[]>(() => {
  const chips: ActiveChip[] = []
  if (selectedStatus.value !== 'all') {
    const label = renterStatusOptions.find((o) => o.value === selectedStatus.value)?.label ?? selectedStatus.value
    chips.push({ id: 'status', label: t('common.labels.status', 'Status'), summary: `${t('common.labels.status', 'Status')}: ${label}` })
  }
  if (selectedType.value !== 'all') {
    const label = renterTypeOptions.find((o) => o.value === selectedType.value)?.label ?? selectedType.value
    chips.push({ id: 'type', label: t('common.labels.type', 'Type'), summary: `${t('common.labels.type', 'Type')}: ${label}` })
  }
  if (selectedVerification.value !== 'all') {
    const label = renterVerificationOptions.find((o) => o.value === selectedVerification.value)?.label ?? selectedVerification.value
    chips.push({ id: 'verification', label: t('renters.filters.verification', 'Verification'), summary: `${t('renters.filters.verification', 'Verification')}: ${label}` })
  }
  return chips
})
const removeFilterChip = (id: string) => {
  if (id === 'status') selectedStatus.value = 'all'
  else if (id === 'type') selectedType.value = 'all'
  else if (id === 'verification') selectedVerification.value = 'all'
  currentPage.value = 1
  fetchRenters()
}

const getStatusBadgeClass = (status: string) => {
  const statusMap: Record<string, string> = {
    active: 'bg-zinc-50 text-primary border-primary/20', // teal
    pending: 'bg-amber-50 text-amber-500 border-amber-500/20', // Amber
    inactive: 'bg-zinc-50 text-zinc-500 border-zinc-200', // Grey
    former: 'bg-zinc-50 text-zinc-500 border-zinc-200', // Grey (past tenant)
    suspended: 'bg-red-50 text-red-600 border-red-600/20', // Red
    blacklisted: 'bg-red-50 text-red-600 border-red-600/20', // Red
  }
  return statusMap[status.toLowerCase()] || 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

const getVerificationBadgeClass = (status: string) => {
  const statusMap: Record<string, string> = {
    verified: 'bg-blue-50 text-blue-800 border-[#1E40AF]/20', // Blue
    pending: 'bg-amber-50 text-amber-500 border-amber-500/20', // Amber
    rejected: 'bg-red-50 text-red-600 border-red-600/20', // Red
    expired: 'bg-zinc-50 text-zinc-500 border-zinc-200', // Grey
    incomplete: 'bg-amber-100 text-amber-700 border-amber-500/30', // Amber (matches backend enum)
  }
  return statusMap[status?.toLowerCase()] || 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

const hasLinkedUser = (r: Renter) => r.has_linked_user ?? !!(r as { user_id?: string }).user_id

// After sending invitation via team-invitation API, renter.invitation_status is not updated by backend; show Pending optimistically.
const recentlyInvitedRenterIds = ref<Set<string>>(new Set())

const getInvitationStatusLabel = (r: Renter) => {
  if (recentlyInvitedRenterIds.value.has(r.id)) return t('renters.invitationStatus.pending', 'Pending')
  const status = (r.invitation_status ?? 'none').toLowerCase()
  if (status === 'pending') return t('renters.invitationStatus.pending', 'Pending')
  if (status === 'accepted') return t('renters.invitationStatus.accepted', 'Accepted')
  if (status === 'expired') return t('renters.invitationStatus.expired', 'Expired')
  if (status === 'cancelled') return t('renters.invitationStatus.cancelled', 'Cancelled')
  return t('renters.invitationStatus.none', 'Not sent')
}

const getInvitationStatusBadgeClass = (r: Renter) => {
  if (recentlyInvitedRenterIds.value.has(r.id)) return 'bg-amber-100 text-amber-700 border-amber-500/30'
  const status = (r.invitation_status ?? 'none').toLowerCase()
  if (status === 'accepted') return 'bg-zinc-50 text-primary border-primary/20'
  if (status === 'pending') return 'bg-amber-100 text-amber-700 border-amber-500/30'
  if (status === 'expired' || status === 'cancelled') return 'bg-red-50 text-red-600 border-red-600/20'
  return 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

function handleBulkImportSuccess() {
  showBulkImportModal.value = false
  fetchRenters()
}

const handleEmailRenter = (renter: Renter) => {
  if (renter.email) {
    window.location.href = `mailto:${renter.email}`
  }
}

const handleCallRenter = (renter: Renter) => {
  if (renter.phone) {
    window.location.href = `tel:${renter.phone}`
  }
}

const isSendingInvitationId = ref<string | null>(null)
const canSendInvitation = (r: Renter) => {
  if (!r.email?.trim()) return false
  const status = (r.invitation_status ?? 'none').toLowerCase()
  return status !== 'accepted'
}
const isInvitationResend = (r: Renter) => {
  if (recentlyInvitedRenterIds.value.has(r.id)) return true
  const status = (r.invitation_status ?? 'none').toLowerCase()
  return status === 'pending' || status === 'expired'
}
const handleSendRenterInvitation = async (renter: Renter) => {
  if (isSendingInvitationId.value) return
  if (!renter.email?.trim()) {
    toast.error(t('renters.invitationNoEmail', 'Renter has no email. Add an email to send an invitation.'), { timeout: 4000 })
    return
  }
  isSendingInvitationId.value = renter.id
  try {
    if (isInvitationResend(renter)) {
      await renterApi.resendRenterInvitation(renter.id, renter.email)
      toast.success(t('renters.invitationResent', 'Invitation resent successfully'), { timeout: 3000 })
    } else {
      await renterApi.sendRenterInvitation(renter.id, renter.email)
      recentlyInvitedRenterIds.value = new Set([...recentlyInvitedRenterIds.value, renter.id])
      toast.success(t('renters.detail.sendPortalInvitation', 'Invitation sent successfully'), { timeout: 3000 })
    }
    await fetchRenters()
  } catch (error: unknown) {
    const err = error as { response?: { status?: number; data?: { message?: string; details?: string } }; message?: string }
    if (err?.response?.status === 404) {
      toast.warning(t('renters.invitationNotConfigured', 'Team invitation endpoint is not available. Contact your administrator.'), { timeout: 5000 })
    } else {
      toast.error(err?.response?.data?.details || err?.response?.data?.message || err?.message || t('renters.invitationSendFailed', t('renters.errors.sendInvitationFailed', 'Failed to send invitation')), { timeout: 5000 })
    }
  } finally {
    isSendingInvitationId.value = null
  }
}
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <LockOverlay permission="renters:read" />
    <PageHeader
      :title="t('renters.title')"
      :count="totalRenters"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <Button
          variant="outline"
          @click="handleExportCSV"
        >
          <Download class="h-4 w-4" />
          <span class="hidden sm:inline">{{ t('renters.export.csv', 'Export CSV') }}</span>
          <span class="sm:hidden">{{ t('common.buttons.export', 'Export') }}</span>
        </Button>
        <!-- Bulk Import: always show; disable after 403 -->
        <button
          class="inline-flex items-center gap-2 bg-white text-zinc-900 font-medium px-6 py-3 rounded-lg hover:bg-zinc-50 transition-colors disabled:opacity-50 disabled:pointer-events-none"
          :disabled="createRenterDisabled"
          @click="showBulkImportModal = true"
        >
          <Upload class="h-4 w-4" />
          <span class="hidden sm:inline">{{ t('renters.bulkImport.button') }}</span>
          <span class="sm:hidden text-zinc-900">{{ t('common.buttons.import', 'Import') }}</span>
        </button>
        <!-- Legacy Bulk Import Center – hidden/commented out -->
        <!-- <Button
          variant="secondary"
          @click="router.push('/bulk-import')"
        >
          <Upload class="h-4 w-4" />
          <span class="hidden sm:inline">{{ t('renters.actions.bulkImportCenter', 'Bulk Import Center') }}</span>
        </Button> -->
        <button
          class="inline-flex items-center gap-2 bg-primary text-white font-medium px-6 py-3 rounded-lg hover:bg-primary/90 transition-colors disabled:opacity-50 disabled:pointer-events-none"
          :disabled="createRenterDisabled"
          @click="handleOnboardRenter"
        >
          <Users class="h-4 w-4" />
          <span class="hidden sm:inline text-white">{{ t('renters.actions.addRenter', 'Add renter') }}</span>
          <span class="sm:hidden text-white">{{ t('renters.actions.addRenterShort', 'Add') }}</span>
        </button>
      </template>
    </PageHeader>

    <!-- Search and Filters - Unified Control Group -->
    <div class="bg-card border border-slate-200 dark:border-slate-700 rounded-xl p-4 mb-6 shadow-sm">
      <div class="flex items-center gap-3">
        <!-- Integrated Search Bar -->
        <div class="relative flex-1">
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="t('renters.searchRenters') || 'Search by name, email, or phone...'"
            @keydown.enter="handleSearch(searchQuery)"
            class="w-full pl-10 pr-4 py-2.5 rounded-lg border border-zinc-200 bg-zinc-50 text-sm text-zinc-900 placeholder:text-zinc-400 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
          />
          <button
            v-if="searchQuery"
            @click="handleClearSearch"
            class="absolute right-3 top-1/2 -translate-y-1/2 text-zinc-500 hover:text-zinc-900"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

        <!-- Filter Button - Grouped with Search -->
        <Button
          variant="outline"
          size="sm"
          @click="showFilterSheet = true"
          class="shrink-0"
        >
          <Filter class="w-4 h-4" />
          {{ t('common.buttons.filter', 'Filters') }}
        </Button>
      </div>
    </div>

    <!-- Filter Sheet - Premium: active summary, chips, footer Clear + Apply -->
    <FilterSheet
      :is-open="showFilterSheet"
      :result-count="totalRenters"
      :is-loading="isLoading"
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
          :options="renterStatusOptions"
          :label="t('renters.filters.filterByStatus')"
          all-value="all"
          :placeholder="$t('common.all')"
        />
        <FilterSelect
          v-model="selectedType"
          :options="renterTypeOptions"
          :label="t('renters.filters.filterByType')"
          all-value="all"
          :placeholder="$t('common.all')"
        />
      </div>
      <div class="mt-5">
        <FilterSelect
          v-model="selectedVerification"
          :options="renterVerificationOptions"
          :label="t('renters.filters.filterByVerification')"
          all-value="all"
          :placeholder="$t('common.all')"
        />
      </div>
    </FilterSheet>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-zinc-900"></div>
    </div>

    <!-- Empty State -->
    <div
      v-else-if="
        totalRenters === 0 && selectedStatus === 'all' && selectedType === 'all' && !searchQuery
      "
      class="flex items-center justify-center min-h-[400px]"
    >
      <div class="max-w-md text-center">
        <div class="mb-6">
          <div
            class="w-20 h-20 bg-zinc-100 rounded-full flex items-center justify-center mx-auto mb-4"
          >
            <Users class="w-10 h-10 text-zinc-400" />
          </div>
        </div>
        <h2 class="text-2xl font-bold text-zinc-900 mb-3">
          {{ t('renters.emptyState.title') }}
        </h2>
        <p class="text-zinc-600 mb-6">
          {{ t('renters.emptyState.description') }}
        </p>
        <button
          @click="handleOnboardRenter"
          :disabled="createRenterDisabled"
          class="inline-flex items-center gap-2 bg-primary text-white font-medium px-6 py-3 rounded-lg hover:bg-primary/90 transition-colors disabled:opacity-50 disabled:pointer-events-none"
        >
          <Users class="h-5 w-5" />
          <span class="text-white">{{ t('renters.actions.addRenter', 'Add renter') }}</span>
        </button>
      </div>
    </div>

    <!-- Renters Table – desktop and tablets -->
    <div
      v-if="!isLoading && renters.length > 0"
      class="hidden md:block bg-card rounded-xl border border-slate-200 dark:border-slate-700 shadow-sm overflow-hidden"
    >
      <div class="overflow-x-auto">
        <table class="w-full table-fixed text-sm">
          <!-- Table Header: column widths balanced so Status stays compact and Portal has room -->
          <thead class="bg-slate-50 dark:bg-slate-800/50 border-b border-slate-200 dark:border-slate-700">
            <tr>
              <th
                class="w-[20%] min-w-[140px] px-4 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                {{ t('renters.table.name') }}
              </th>
              <th
                class="w-[18%] min-w-[120px] px-4 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                {{ t('renters.table.email') }}
              </th>
              <th
                class="hidden md:table-cell w-[11%] min-w-[90px] px-4 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                {{ t('renters.table.phone') }}
              </th>
              <th
                class="hidden sm:table-cell w-[8%] min-w-[72px] px-4 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                {{ t('renters.table.type') }}
              </th>
              <th
                class="w-[8%] min-w-[72px] px-4 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                {{ t('renters.table.status') }}
              </th>
              <th
                class="w-[14%] min-w-[120px] px-4 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                {{ t('renters.table.portal') }}
              </th>
              <th
                class="w-[10%] min-w-[88px] px-4 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                {{ t('renters.table.joinedDate') }}
              </th>
              <th
                class="w-[9%] min-w-[80px] max-w-[100px] px-4 py-3 text-right text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
              >
                <!-- Actions column -->
              </th>
            </tr>
          </thead>

          <!-- Table Body -->
          <tbody class="divide-y divide-slate-200 dark:divide-slate-700">
            <tr
              v-for="renter in renters"
              :key="renter.id"
              class="hover:bg-slate-50 dark:hover:bg-slate-800/30 transition-colors group"
              style="height: 48px;"
            >
              <!-- Name -->
              <td class="px-4 py-2.5 min-w-0">
                <div class="flex items-center gap-3 min-w-0">
                  <div
                    class="w-8 h-8 bg-zinc-50 rounded-full flex items-center justify-center shrink-0"
                  >
                    <span class="text-primary font-semibold text-xs">
                      {{ (renter.first_name ?? '').charAt(0) }}{{ (renter.last_name ?? '').charAt(0) }}
                    </span>
                  </div>
                  <div class="min-w-0 flex-1">
                    <a
                      @click.prevent="handleViewRenter(renter.id)"
                      class="text-[13px] font-semibold text-zinc-900 hover:text-primary hover:underline cursor-pointer leading-tight block truncate"
                    >
                      {{ renter.first_name }} {{ renter.last_name }}
                    </a>
                    <p v-if="renter.company_name" class="text-xs text-zinc-500 truncate leading-tight mt-0.5">
                      {{ renter.company_name }}
                    </p>
                  </div>
                </div>
              </td>

              <!-- Email -->
              <td class="px-4 py-2.5 min-w-0">
                <p class="text-[13px] text-zinc-500 leading-tight truncate">{{ renter.email || '—' }}</p>
              </td>

              <!-- Phone -->
              <td class="hidden md:table-cell px-4 py-2.5">
                <p class="text-[13px] text-zinc-500 leading-tight font-mono">{{ renter.phone || '—' }}</p>
              </td>

              <!-- Type -->
              <td class="hidden sm:table-cell px-4 py-2.5">
                <span
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-zinc-50 text-zinc-500 border border-zinc-200 capitalize"
                >
                  {{ t(`renters.renterType.${renter.renter_type}`) }}
                </span>
              </td>

              <!-- Status -->
              <td class="px-4 py-2.5">
                <span
                  :class="getStatusBadgeClass(renter.status)"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border whitespace-nowrap"
                >
                  {{ t(`renters.status.${renter.status}`) }}
                </span>
              </td>

              <!-- Portal / Invitation -->
              <td class="px-4 py-2.5 min-w-0">
                <div class="flex items-center gap-1.5">
                  <span
                    :class="getInvitationStatusBadgeClass(renter)"
                    class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border leading-tight"
                  >
                    {{ getInvitationStatusLabel(renter) }}
                  </span>
                  <span :class="hasLinkedUser(renter) ? 'text-primary' : 'text-slate-300'" :title="hasLinkedUser(renter) ? t('renters.portalLinked') : t('renters.portalNotLinked')">
                    <Link v-if="hasLinkedUser(renter)" class="w-3.5 h-3.5" />
                    <Unlink v-else class="w-3.5 h-3.5" />
                  </span>
                </div>
              </td>

              <!-- Verification: prefer identity (id_verification_status), fallback to profile (verification_status) -->
              <!-- <td class="px-6 py-2.5">
                <span
                  :class="getVerificationBadgeClass(renter.id_verification_status ?? renter.verification_status)"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border"
                >
                  {{ t(`renters.verificationStatus.${renter.id_verification_status ?? renter.verification_status}`) }}
                </span>
              </td> -->

              <!-- Joined Date -->
              <td class="px-4 py-2.5 whitespace-nowrap">
                <DateTimeDisplay :value="renter.created_at" />
              </td>

              <!-- Actions -->
              <td class="px-4 py-2.5 text-right">
                <div class="flex items-center justify-end gap-2">
                  <!-- Quick Actions (visible on hover) -->
                  <button
                    v-if="renter.email"
                    @click.stop="handleEmailRenter(renter)"
                    class="sm:opacity-0 sm:group-hover:opacity-100 p-1.5 rounded hover:bg-zinc-100 text-zinc-500 hover:text-primary transition-all"
                    :aria-label="$t('common.email')"
                  >
                    <Mail class="h-4 w-4" />
                  </button>
                  <button
                    v-if="renter.phone"
                    @click.stop="handleCallRenter(renter)"
                    class="sm:opacity-0 sm:group-hover:opacity-100 p-1.5 rounded hover:bg-zinc-100 text-zinc-500 hover:text-primary transition-all"
                    :aria-label="$t('common.call')"
                  >
                    <Phone class="h-4 w-4" />
                  </button>
                  <button
                    v-if="canEditRenter"
                    @click.stop="handleEditRenter(renter.id)"
                    class="sm:opacity-0 sm:group-hover:opacity-100 p-1.5 rounded hover:bg-zinc-100 text-zinc-500 hover:text-primary transition-all"
                    :aria-label="$t('common.edit')"
                  >
                    <Edit class="h-4 w-4" />
                  </button>
                  <ActionsMenu
                    :actions="getRenterActions(renter)"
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
        class="px-6 py-4 border-t border-zinc-100 flex items-center justify-between"
      >
        <div class="text-sm text-zinc-500 font-mono">
          <span class="hidden sm:inline">
            {{ t('features.properties.pagination.showing') }}
            <span class="font-medium"
              >{{ (currentPage - 1) * pageSize + 1 }} -
              {{ Math.min(currentPage * pageSize, totalRenters) }}</span
            >
            {{ t('features.properties.pagination.of') }}
            <span class="font-medium">{{ totalRenters }}</span>
          </span>
          <span class="sm:hidden font-medium">{{ totalRenters }} total</span>
        </div>

        <div class="flex items-center gap-2">
          <button
            @click="goToPage(currentPage - 1)"
            :disabled="currentPage === 1"
            class="px-3 py-1.5 text-sm border border-zinc-200 rounded-lg hover:bg-zinc-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-zinc-500 hover:text-zinc-900"
          >
            {{ t('common.buttons.previous') }}
          </button>
          <span class="sm:hidden text-xs text-zinc-500 font-mono">{{ currentPage }}/{{ totalPages }}</span>
          <button
            @click="goToPage(currentPage + 1)"
            :disabled="currentPage === totalPages"
            class="px-3 py-1.5 text-sm border border-zinc-200 rounded-lg hover:bg-zinc-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-zinc-500 hover:text-zinc-900"
          >
            {{ t('common.buttons.next') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Renters List – mobile card layout -->
    <div
      v-if="!isLoading && renters.length > 0"
      class="md:hidden space-y-3"
    >
      <div
        v-for="renter in renters"
        :key="renter.id"
        class="bg-card border border-slate-200 dark:border-slate-700 rounded-2xl px-4 py-3 shadow-sm flex flex-col gap-2.5"
      >
        <!-- Top: name + status + portal -->
        <div class="flex items-start justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-9 h-9 bg-zinc-50 rounded-full flex items-center justify-center shrink-0">
              <span class="text-primary font-semibold text-xs">
                {{ (renter.first_name ?? '').charAt(0) }}{{ (renter.last_name ?? '').charAt(0) }}
              </span>
            </div>
            <div class="flex flex-col min-w-0">
              <button
                type="button"
                class="text-[13px] font-semibold text-zinc-900 text-left leading-tight truncate"
                @click="handleViewRenter(renter.id)"
              >
                {{ renter.first_name }} {{ renter.last_name }}
              </button>
              <p v-if="renter.company_name" class="text-[11px] text-zinc-500 truncate mt-0.5">
                {{ renter.company_name }}
              </p>
            </div>
          </div>
          <div class="flex flex-col items-end gap-1.5">
            <span
              :class="getStatusBadgeClass(renter.status)"
              class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-semibold border leading-tight"
            >
              {{ t(`renters.status.${renter.status}`) }}
            </span>
            <span
              :class="getInvitationStatusBadgeClass(renter)"
              class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-medium border leading-tight"
            >
              {{ getInvitationStatusLabel(renter) }}
            </span>
          </div>
        </div>

        <!-- Middle: contact + portal meta -->
        <div class="flex flex-col gap-1 text-[11px] text-zinc-500 mt-1">
          <p v-if="renter.email" class="truncate">
            {{ renter.email }}
          </p>
          <p v-if="renter.phone" class="truncate font-mono">
            {{ renter.phone }}
          </p>
          <div class="flex items-center justify-between pt-1">
            <span class="capitalize">
              {{ t('renters.renterType.label', 'Type') }}:
              <span class="font-semibold text-zinc-900">
                {{ t(`renters.renterType.${renter.renter_type}`) }}
              </span>
            </span>
            <span class="inline-flex items-center gap-1 text-[11px]" :class="hasLinkedUser(renter) ? 'text-primary' : 'text-slate-400'" :title="hasLinkedUser(renter) ? t('renters.portalLinked') : t('renters.portalNotLinked')">
              <Link v-if="hasLinkedUser(renter)" class="w-3 h-3" />
              <Unlink v-else class="w-3 h-3" />
              {{ hasLinkedUser(renter) ? t('renters.portalLinked') : '' }}
            </span>
          </div>
          <div class="flex items-center justify-between text-[11px]">
            <span>
              {{ t('renters.table.joinedDate') }}:
            </span>
            <DateTimeDisplay :value="renter.created_at" />
          </div>
        </div>

        <!-- Bottom: actions -->
        <div class="flex items-center justify-end gap-1.5 pt-1.5">
          <button
            v-if="renter.email"
            type="button"
            class="px-3 py-1.5 text-[11px] rounded-full border border-zinc-200 text-primary bg-white hover:bg-zinc-50 font-medium flex items-center gap-1"
            @click="handleEmailRenter(renter)"
          >
            <Mail class="w-3.5 h-3.5" />
            {{ t('renters.actions.email', 'Email') }}
          </button>
          <button
            v-if="renter.phone"
            type="button"
            class="px-3 py-1.5 text-[11px] rounded-full border border-zinc-200 text-primary bg-white hover:bg-zinc-50 font-medium flex items-center gap-1"
            @click="handleCallRenter(renter)"
          >
            <Phone class="w-3.5 h-3.5" />
            {{ t('renters.actions.call', 'Call') }}
          </button>
          <button
            v-if="canEditRenter"
            type="button"
            class="px-3 py-1.5 text-[11px] rounded-full border border-zinc-200 text-primary bg-white hover:bg-zinc-50 font-medium"
            @click="handleEditRenter(renter.id)"
          >
            {{ t('renters.editRenter', 'Edit') }}
          </button>
          <ActionsMenu
            :actions="getRenterActions(renter)"
            align="right"
          />
        </div>
      </div>
      <!-- Simple pager for mobile -->
      <div
        v-if="totalPages > 1"
        class="pt-2 flex items-center justify-between text-[11px] text-zinc-500"
      >
        <span>
          {{ t('common.pagination.showing', 'Showing') }}
          {{ (currentPage - 1) * pageSize + 1 }} -
          {{ Math.min(currentPage * pageSize, totalRenters) }}
          {{ t('common.pagination.of', 'of') }}
          {{ totalRenters }}
        </span>
        <div class="flex items-center gap-1.5">
          <button
            @click="goToPage(currentPage - 1)"
            :disabled="currentPage === 1"
            class="px-2.5 py-1 rounded-full border border-zinc-200 bg-white text-[11px] disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ t('common.buttons.previous') }}
          </button>
          <button
            @click="goToPage(currentPage + 1)"
            :disabled="currentPage === totalPages"
            class="px-2.5 py-1 rounded-full border border-zinc-200 bg-white text-[11px] disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ t('common.buttons.next') }}
          </button>
        </div>
      </div>
    </div>

    <!-- No Results (only when filters are applied — skip if true-empty already shown) -->
    <div
      v-if="!isLoading && renters.length === 0 && !(totalRenters === 0 && selectedStatus === 'all' && selectedType === 'all' && !searchQuery)"
      class="bg-white rounded-lg shadow-sm border border-zinc-200 p-12 text-center"
    >
      <Users class="w-12 h-12 text-zinc-400 mx-auto mb-4" />
      <h3 class="text-lg font-medium text-zinc-900 mb-2">{{ t('renters.noRenters') }}</h3>
      <p class="text-sm text-zinc-600 mb-6">
        {{ t('features.properties.filters.tryDifferentFilters') }}
      </p>
      <button
        @click="clearFilters"
        class="px-4 py-2 text-sm font-medium text-zinc-700 bg-white border border-zinc-300 rounded-lg hover:bg-zinc-50 transition-colors"
      >
        {{ t('renters.filters.clearFilters') }}
      </button>
    </div>

    <!-- Bulk Import Modal -->
    <BulkImportModal
      :is-open="showBulkImportModal"
      @close="showBulkImportModal = false"
      @success="handleBulkImportSuccess"
    />

    <!-- Reject profile modal -->
    <div
      v-if="showRejectModal && rejectRenterTarget"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-zinc-900/30"
      role="dialog"
      aria-modal="true"
      aria-labelledby="reject-profile-list-title"
    >
      <div class="bg-white dark:bg-card border border-border rounded-lg shadow-xl max-w-md w-full">
        <div class="p-4 border-b border-border">
          <h2 id="reject-profile-list-title" class="font-semibold text-foreground">
            {{ t('renters.profile.rejectTitle', 'Reject renter profile') }}
          </h2>
          <p class="text-sm text-muted-foreground mt-1">
            {{ rejectRenterTarget.first_name }} {{ rejectRenterTarget.last_name }}
          </p>
        </div>
        <div class="p-4 space-y-4">
          <p class="text-sm text-muted-foreground">
            {{ t('renters.profile.rejectDescription', 'Provide a reason for rejecting this renter profile.') }}
          </p>
          <div>
            <label for="reject-profile-reason-list" class="block text-sm font-medium text-foreground mb-1">{{ t('renters.profile.rejectReason', 'Reason') }} (required)</label>
            <textarea
              id="reject-profile-reason-list"
              v-model="rejectReason"
              rows="3"
              class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              :placeholder="t('renters.profile.rejectReasonPlaceholder', 'e.g. Incomplete documentation...')"
            />
          </div>
        </div>
        <div class="p-4 border-t border-border flex justify-end gap-2">
          <Button variant="outline" @click="closeRejectModal">
            {{ t('common.buttons.cancel', 'Cancel') }}
          </Button>
          <Button
            variant="destructive"
            :disabled="!rejectReason.trim() || isSubmittingReject"
            @click="submitRejectProfile"
          >
            {{ isSubmittingReject ? t('common.loading', 'Saving...') : t('renters.profile.rejectSubmit', 'Reject profile') }}
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>
