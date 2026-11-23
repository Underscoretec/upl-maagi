<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import i18next from 'i18next'
import { ArrowLeft, Minus, Plus, Building2, User, Calendar, Banknote, Droplets, Zap, Flame, Wifi, Tv, Trash2 } from 'lucide-vue-next'
import { leaseApi, type Lease, type UpdateLeaseRequest, type LeaseTerms } from '@/services/leaseApi'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import FormFixedFooter from '@/components/ui/FormFixedFooter.vue'
import { useRolePermissions } from '@/composables/useRolePermissions'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()
const { can } = useRolePermissions()

const leaseId = computed(() => route.params.id as string)
const lease = ref<Lease | null>(null)
const isLoading = ref(true)
const isSubmitting = ref(false)
const error = ref<string | null>(null)

/**
 * Recurring monthly fees (maintenance, utilities, etc.) entered as
 * free-form rows. Mirrors CreateLeasePage's structure so the UX is the
 * same. On submit we shape these into backend RentalFee records and
 * attach them under rental_conditions.fees.recurring_fees.
 */
type RecurringFeeRow = { name: string; amount: string }

const formData = reactive<{
  status: UpdateLeaseRequest['status']
  contract_url: string
  lease_terms: {
    payment_day: number | undefined
    grace_period_days: number | undefined
    late_fee_percentage: number | undefined
    termination_notice_days: number | undefined
    auto_renewal: boolean | undefined
    pets_allowed: boolean | undefined
    max_occupants: number
    tenant_responsibilities: string
    utilities_included: string[]
  }
  recurring_fees: RecurringFeeRow[]
}>({
  status: undefined,
  contract_url: '',
  lease_terms: {
    payment_day: undefined,
    grace_period_days: undefined,
    late_fee_percentage: undefined,
    termination_notice_days: undefined,
    auto_renewal: undefined,
    pets_allowed: undefined,
    max_occupants: 1,
    tenant_responsibilities: '',
    utilities_included: [],
  },
  recurring_fees: [],
})

function addRecurringFee(): void {
  formData.recurring_fees.push({ name: '', amount: '' })
}

function removeRecurringFee(index: number): void {
  formData.recurring_fees.splice(index, 1)
}

/** Strip non-numeric chars so values like "10 000" or "10,000" still parse. */
function cleanAmount(s: string): number {
  const n = Number((s ?? '').toString().replace(/[\s,_-]/g, ''))
  return Number.isFinite(n) ? n : 0
}

const breadcrumbItems = computed(() => [
  { label: t('leases.title', 'Lease Management'), path: '/lease-management' },
  { label: lease.value?.property_name ? `${lease.value.property_name} · ${lease.value.unit_number || t('leases.form.unit', 'Unit')}` : t('leases.detail.title', 'Lease Details'), path: `/lease-management/${leaseId.value}` },
  { label: t('leases.settings.breadcrumb', 'Settings') },
])

const UTILITY_OPTIONS = [
  { value: 'water', icon: Droplets, label: 'Water' },
  { value: 'electricity', icon: Zap, label: 'Electricity' },
  { value: 'gas', icon: Flame, label: 'Gas' },
  { value: 'internet', icon: Wifi, label: 'Internet' },
  { value: 'cable_tv', icon: Tv, label: 'Cable TV' },
  { value: 'waste_collection', icon: Trash2, label: 'Waste collection' },
] as const

function toggleUtility(value: string) {
  const arr = formData.lease_terms.utilities_included
  const idx = arr.indexOf(value)
  if (idx >= 0) arr.splice(idx, 1)
  else arr.push(value)
}

const PAYMENT_DAY_MIN = 1
const PAYMENT_DAY_MAX = 31
const GRACE_MAX = 90
const LATE_FEE_MAX = 50
const NOTICE_MAX = 365
const MAX_OCCUPANTS_MIN = 1
const MAX_OCCUPANTS_MAX = 20
const MAINTENANCE_CHAR_LIMIT = 500

function stepPaymentDay(delta: number) {
  const v = formData.lease_terms.payment_day ?? 1
  formData.lease_terms.payment_day = Math.max(PAYMENT_DAY_MIN, Math.min(PAYMENT_DAY_MAX, v + delta))
}
function stepGraceDays(delta: number) {
  const v = formData.lease_terms.grace_period_days ?? 0
  formData.lease_terms.grace_period_days = Math.max(0, Math.min(GRACE_MAX, v + delta))
}
function stepLateFee(delta: number) {
  const v = Math.round(formData.lease_terms.late_fee_percentage ?? 0)
  formData.lease_terms.late_fee_percentage = Math.max(0, Math.min(LATE_FEE_MAX, v + delta))
}
function stepNoticeDays(delta: number) {
  const v = formData.lease_terms.termination_notice_days ?? 0
  formData.lease_terms.termination_notice_days = Math.max(0, Math.min(NOTICE_MAX, v + delta))
}
function stepMaxOccupants(delta: number) {
  const v = formData.lease_terms.max_occupants
  formData.lease_terms.max_occupants = Math.max(MAX_OCCUPANTS_MIN, Math.min(MAX_OCCUPANTS_MAX, v + delta))
}

const maintenanceCharCount = computed(() => formData.lease_terms.tenant_responsibilities.length)

/** Format rent amount for display */
function formatRent(amount?: number, currency?: string): string {
  if (!amount) return '—'
  const c = currency || 'XOF'; const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' '); return (c === 'XOF' || c === 'XAF') ? f + ' FCFA' : f + ' ' + c
}

/** Format date for display — locale-aware based on current i18next language */
function formatDate(dateStr?: string): string {
  if (!dateStr) return '—'
  const d = new Date(dateStr)
  const locale = (i18next.language || 'en').toLowerCase().startsWith('fr') ? 'fr-FR' : 'en-GB'
  return d.toLocaleDateString(locale, { day: '2-digit', month: 'short', year: 'numeric' })
}

/** Status badge color */
function statusBadgeClass(status?: string): string {
  switch (status) {
    case 'active': return 'bg-primary-100 text-primary-700'
    case 'draft': return 'bg-zinc-100 text-zinc-600'
    case 'pending': return 'bg-amber-100 text-amber-700'
    case 'expired': return 'bg-red-100 text-red-700'
    case 'terminated': return 'bg-rose-100 text-rose-700'
    case 'cancelled': return 'bg-zinc-100 text-zinc-500'
    default: return 'bg-zinc-100 text-zinc-600'
  }
}

onMounted(async () => {
  await fetchLease()
})

async function fetchLease() {
  if (!leaseId.value || leaseId.value.length < 36) {
    error.value = t('leases.detail.invalidLeaseId', 'Invalid lease ID format')
    isLoading.value = false
    return
  }
  isLoading.value = true
  error.value = null
  try {
    lease.value = await leaseApi.getLeaseById(leaseId.value)
    formData.status = lease.value.status
    formData.contract_url = lease.value.contract_url || ''
    const terms = lease.value.lease_terms
    if (terms) {
      formData.lease_terms.payment_day = terms.payment_day
      formData.lease_terms.grace_period_days = terms.grace_period_days
      formData.lease_terms.late_fee_percentage = terms.late_fee_percentage
      formData.lease_terms.termination_notice_days = terms.termination_notice_days
      formData.lease_terms.auto_renewal = terms.auto_renewal
      formData.lease_terms.pets_allowed = terms.pets_allowed
      formData.lease_terms.max_occupants = terms.max_occupants ?? 1
      formData.lease_terms.tenant_responsibilities = Array.isArray(terms.tenant_responsibilities)
        ? terms.tenant_responsibilities.join(', ')
        : ''
      formData.lease_terms.utilities_included = Array.isArray(terms.utilities_included) ? [...terms.utilities_included] : []
    }
    // Pre-populate existing recurring monthly fees from rental_conditions
    // so the user can see/edit/remove them. Only monthly-frequency fees
    // are loaded into the editor; other frequencies (quarterly/annually)
    // are preserved on submit but not editable here for now.
    const rc = lease.value.rental_conditions as
      | { fees?: { recurring_fees?: Array<{ name?: string; amount?: { amount?: number; currency?: string }; frequency?: string }> } }
      | undefined
    const monthlyFees = (rc?.fees?.recurring_fees ?? []).filter(
      (f) => (f?.frequency ?? 'monthly') === 'monthly',
    )
    formData.recurring_fees = monthlyFees.map((f) => ({
      name: f.name ?? '',
      amount: f.amount?.amount != null ? String(f.amount.amount) : '',
    }))
  } catch (err: unknown) {
    console.error('Failed to fetch lease:', err)
    const e = err as { response?: { status?: number; data?: { message?: string } }; message?: string }
    error.value = e?.response?.data?.message || e?.message || t('leases.detail.fetchError', 'Failed to load lease')
    if (e?.response?.status === 404) {
      error.value = t('leases.detail.leaseNotFound', 'Lease not found.')
    }
  } finally {
    isLoading.value = false
  }
}

const statusOptions = computed(() => [
  { value: 'draft', label: t('leases.status.draft', 'Draft') },
  { value: 'pending', label: t('leases.status.pending', 'Pending') },
  { value: 'active', label: t('leases.status.active', 'Active') },
  { value: 'expired', label: t('leases.status.expired', 'Expired') },
  { value: 'terminated', label: t('leases.status.terminated', 'Terminated') },
  { value: 'cancelled', label: t('leases.status.cancelled', 'Cancelled') },
])

function buildUpdatePayload(): UpdateLeaseRequest {
  const payload: UpdateLeaseRequest = {}
  if (formData.status !== undefined) payload.status = formData.status
  if (formData.contract_url.trim()) payload.contract_url = formData.contract_url.trim()
  const terms: LeaseTerms = {}
  if (formData.lease_terms.payment_day != null && formData.lease_terms.payment_day >= 1) terms.payment_day = formData.lease_terms.payment_day
  if (formData.lease_terms.grace_period_days != null && formData.lease_terms.grace_period_days >= 0) terms.grace_period_days = formData.lease_terms.grace_period_days
  if (formData.lease_terms.late_fee_percentage != null && formData.lease_terms.late_fee_percentage >= 0) terms.late_fee_percentage = Math.round(formData.lease_terms.late_fee_percentage)
  if (formData.lease_terms.termination_notice_days != null && formData.lease_terms.termination_notice_days >= 0) terms.termination_notice_days = formData.lease_terms.termination_notice_days
  if (formData.lease_terms.auto_renewal !== undefined) terms.auto_renewal = formData.lease_terms.auto_renewal
  if (formData.lease_terms.pets_allowed !== undefined) terms.pets_allowed = formData.lease_terms.pets_allowed
  if (formData.lease_terms.max_occupants >= 1) terms.max_occupants = formData.lease_terms.max_occupants
  if (formData.lease_terms.tenant_responsibilities.trim()) {
    terms.tenant_responsibilities = formData.lease_terms.tenant_responsibilities
      .split(/[\n,]+/g)
      .map((s) => s.trim())
      .filter(Boolean)
  }
  terms.utilities_included = formData.lease_terms.utilities_included
  if (Object.keys(terms).length > 0) payload.lease_terms = terms

  // Recurring fees handling. Backend's UpdateLease *replaces* rental_conditions
  // wholesale, so we have to preserve any sibling fields (parking, utilities,
  // hours, non-monthly fees, etc.) when sending only the edited monthly fees.
  // Strategy: spread the existing rental_conditions, then override
  // fees.recurring_fees with [non-monthly preserved] + [editor's monthly rows].
  const existingRc = (lease.value?.rental_conditions ?? {}) as Record<string, unknown> & {
    fees?: { one_time_fees?: unknown[]; recurring_fees?: Array<{ frequency?: string }> }
  }
  const existingRecurring = (existingRc.fees?.recurring_fees ?? []) as Array<{
    frequency?: string
    [k: string]: unknown
  }>
  const preservedNonMonthly = existingRecurring.filter((f) => (f?.frequency ?? 'monthly') !== 'monthly')

  const currency = lease.value?.monthly_rent?.currency ?? 'XOF'
  const editedMonthly = formData.recurring_fees
    .map((row) => ({ name: row.name.trim(), amountValue: cleanAmount(row.amount) }))
    .filter((row) => row.name && row.amountValue > 0)
    .map((row) => ({
      name: row.name,
      amount: { amount: row.amountValue, currency },
      fee_type: 'recurring' as const,
      frequency: 'monthly' as const,
    }))

  const editorTouchedFees = formData.recurring_fees.length > 0 || existingRecurring.some((f) => (f?.frequency ?? 'monthly') === 'monthly')
  if (editorTouchedFees) {
    payload.rental_conditions = {
      ...(existingRc as object),
      fees: {
        ...(existingRc.fees ?? {}),
        recurring_fees: [...preservedNonMonthly, ...editedMonthly],
      },
    } as UpdateLeaseRequest['rental_conditions']
  }

  return payload
}

async function handleSubmit() {
  if (!leaseId.value) return
  isSubmitting.value = true
  try {
    const payload = buildUpdatePayload()
    await leaseApi.updateLease(leaseId.value, payload)
    router.push(`/lease-management/${leaseId.value}`)
  } catch {
    // toast handled in leaseApi
  } finally {
    isSubmitting.value = false
  }
}

function handleBack() {
  router.push(`/lease-management/${leaseId.value}`)
}
</script>

<template>
  <div class="flex flex-col pb-24">
    <div class="max-w-3xl mx-auto w-full">
      <PageHeader
        :title="t('leases.settings.title', 'Lease Settings')"
        :description="t('leases.settings.description', 'Manage payment terms, policies, and lease options.')"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <button
            type="button"
            class="inline-flex items-center gap-2 text-sm text-zinc-500 hover:text-zinc-900 transition-colors"
            @click="handleBack"
          >
            <ArrowLeft class="w-4 h-4" />
            {{ t('common.buttons.back', 'Back') }}
          </button>
        </template>
      </PageHeader>

      <div v-if="isLoading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-10 w-10 border-b-2 border-primary"></div>
      </div>

      <div v-else-if="error" class="rounded-xl border border-red-200 bg-red-50 p-5 text-red-800 text-sm">
        {{ error }}
        <button
          type="button"
          class="mt-3 text-primary hover:underline font-medium"
          @click="router.push('/lease-management')"
        >
          {{ t('common.backToList', 'Back to list') }}
        </button>
      </div>

      <template v-else-if="lease">

        <!-- Lease context card -->
        <div class="bg-white rounded-3xl border border-zinc-100 shadow-sm px-8 py-6 mb-8">
          <div class="flex items-center divide-x divide-zinc-200">
            <!-- Property -->
            <div class="flex-1 pr-8">
              <p class="text-xs text-zinc-400 font-medium mb-1">{{ t('leases.form.property', 'Property') }}</p>
              <p class="text-sm text-zinc-900 truncate">{{ lease.property_name || t('leases.form.property', 'Property') }}</p>
              <p v-if="lease.unit_number" class="text-xs text-zinc-400 mt-0.5">{{ t('leases.form.unit', 'Unit') }} {{ lease.unit_number }}</p>
            </div>
            <!-- Renter -->
            <div class="flex-1 px-8">
              <p class="text-xs text-zinc-400 font-medium mb-1">{{ t('leases.form.renter', 'Renter') }}</p>
              <p class="text-sm text-zinc-900 truncate">{{ lease.renter_name || '—' }}</p>
            </div>
            <!-- Monthly Rent -->
            <div class="flex-1 px-8">
              <p class="text-xs text-zinc-400 font-medium mb-1">{{ t('leases.form.monthlyRent', 'Monthly rent') }}</p>
              <p class="text-sm text-zinc-900 tabular-nums">{{ formatRent(lease.monthly_rent?.amount, lease.monthly_rent?.currency) }}</p>
            </div>
            <!-- Period & Status -->
            <div class="flex-1 pl-8">
              <p class="text-xs text-zinc-400 font-medium mb-1">{{ t('leases.form.period', 'Period') }}</p>
              <p class="text-sm text-zinc-900">{{ formatDate(lease.start_date) }} — {{ formatDate(lease.end_date) }}</p>
              <span :class="['inline-block mt-1.5 px-2 py-0.5 rounded-lg text-[10px] font-medium uppercase tracking-wide', statusBadgeClass(lease.status)]">
                {{ lease.status ? t(`leases.status.${lease.status}`, lease.status) : '—' }}
              </span>
            </div>
          </div>
        </div>

        <form class="space-y-0" @submit.prevent="handleSubmit">
          <!-- Single unified card with section dividers -->
          <div class="bg-white border border-zinc-100 rounded-xl shadow-[0_1px_3px_0_rgba(0,0,0,0.06)] overflow-hidden">
            <!-- Basic info -->
            <div class="px-6 py-5 border-b border-zinc-100">
              <h2 class="text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-4">
                {{ t('leases.edit.basicInfo', 'Basic info') }}
              </h2>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-5">
                <div>
                  <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                    {{ t('common.status') }}
                  </label>
                  <select
                    v-model="formData.status"
                    class="w-full h-10 px-3 py-2 border border-zinc-200 rounded-lg text-sm text-zinc-900 bg-white focus:ring-2 focus:ring-primary/20 focus:border-primary transition-colors"
                  >
                    <option v-for="opt in statusOptions" :key="opt.value" :value="opt.value">
                      {{ t(`leases.status.${opt.value}`, opt.label) }}
                    </option>
                  </select>
                </div>
                <div class="sm:col-span-2">
                  <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                    {{ t('leases.edit.contractUrl', 'Contract URL') }}
                  </label>
                  <input
                    v-model="formData.contract_url"
                    type="url"
                    :placeholder="t('leases.edit.contractUrlPlaceholder', 'Optional contract document URL')"
                    class="w-full h-10 px-3 py-2 border border-zinc-200 rounded-lg text-sm text-zinc-900 bg-white placeholder:text-zinc-400 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-colors"
                  />
                </div>
              </div>
            </div>

            <!-- Payment & timing (3-column compact) -->
            <div class="px-6 py-5 border-b border-zinc-100 bg-zinc-50/30">
              <h2 class="text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                {{ t('leases.edit.sectionTiming', 'Payment & timing') }}
              </h2>
              <p class="text-xs text-zinc-400 mb-4">
                {{ t('leases.edit.sectionTimingHelp', 'When rent is due and grace period before late fees.') }}
              </p>
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
                <div>
                  <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                    {{ t('leases.form.paymentDay', 'Payment day') }}
                  </label>
                  <div class="flex rounded-lg border border-zinc-200 bg-white overflow-hidden focus-within:ring-2 focus-within:ring-primary-500 focus-within:border-primary">
                    <button
                      type="button"
                      class="flex h-10 w-11 items-center justify-center text-zinc-600 hover:bg-primary-50 hover:text-primary-700 active:bg-primary-100 disabled:opacity-30 transition-colors"
                      :disabled="(formData.lease_terms.payment_day ?? 1) <= PAYMENT_DAY_MIN"
                      @click="stepPaymentDay(-1)"
                    >
                      <Minus class="w-4 h-4" />
                    </button>
                    <span class="flex h-10 min-w-14 items-center justify-center border-x border-zinc-200 bg-white px-3 text-base font-bold tabular-nums text-zinc-900">
                      {{ formData.lease_terms.payment_day ?? 1 }}
                    </span>
                    <button
                      type="button"
                      class="flex h-10 w-11 items-center justify-center text-zinc-600 hover:bg-primary-50 hover:text-primary-700 active:bg-primary-100 disabled:opacity-30 transition-colors"
                      :disabled="(formData.lease_terms.payment_day ?? 1) >= PAYMENT_DAY_MAX"
                      @click="stepPaymentDay(1)"
                    >
                      <Plus class="w-4 h-4" />
                    </button>
                  </div>
                  <p class="mt-1 text-xs text-zinc-400">{{ t('leases.edit.paymentDayHelp', 'Day of month (1–31)') }}</p>
                </div>
                <div>
                  <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                    {{ t('leases.form.gracePeriodDays', 'Grace period') }}
                  </label>
                  <div class="flex rounded-lg border border-zinc-200 bg-white overflow-hidden focus-within:ring-2 focus-within:ring-primary-500 focus-within:border-primary">
                    <button
                      type="button"
                      class="flex h-10 w-11 items-center justify-center text-zinc-600 hover:bg-primary-50 hover:text-primary-700 active:bg-primary-100 disabled:opacity-30 transition-colors"
                      :disabled="(formData.lease_terms.grace_period_days ?? 0) <= 0"
                      @click="stepGraceDays(-1)"
                    >
                      <Minus class="w-4 h-4" />
                    </button>
                    <span class="flex h-10 min-w-14 items-center justify-center border-x border-zinc-200 bg-white px-3 text-base font-bold tabular-nums text-zinc-900">
                      {{ formData.lease_terms.grace_period_days ?? 0 }}
                    </span>
                    <button
                      type="button"
                      class="flex h-10 w-11 items-center justify-center text-zinc-600 hover:bg-primary-50 hover:text-primary-700 active:bg-primary-100 disabled:opacity-30 transition-colors"
                      :disabled="(formData.lease_terms.grace_period_days ?? 0) >= GRACE_MAX"
                      @click="stepGraceDays(1)"
                    >
                      <Plus class="w-4 h-4" />
                    </button>
                    <span class="flex h-10 items-center px-2.5 text-xs text-zinc-400 bg-zinc-50 border-l border-zinc-200">days</span>
                  </div>
                  <p class="mt-1 text-xs text-zinc-400">{{ t('leases.edit.gracePeriodHelp', 'Days before a late fee is applied.') }}</p>
                </div>
                <div>
                  <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                    {{ t('leases.form.noticePeriodDays', 'Notice period') }}
                  </label>
                  <div class="flex rounded-lg border border-zinc-200 bg-white overflow-hidden focus-within:ring-2 focus-within:ring-primary-500 focus-within:border-primary">
                    <button
                      type="button"
                      class="flex h-10 w-11 items-center justify-center text-zinc-600 hover:bg-primary-50 hover:text-primary-700 active:bg-primary-100 disabled:opacity-30 transition-colors"
                      :disabled="(formData.lease_terms.termination_notice_days ?? 0) <= 0"
                      @click="stepNoticeDays(-1)"
                    >
                      <Minus class="w-4 h-4" />
                    </button>
                    <span class="flex h-10 min-w-14 items-center justify-center border-x border-zinc-200 bg-white px-3 text-base font-bold tabular-nums text-zinc-900">
                      {{ formData.lease_terms.termination_notice_days ?? 0 }}
                    </span>
                    <button
                      type="button"
                      class="flex h-10 w-11 items-center justify-center text-zinc-600 hover:bg-primary-50 hover:text-primary-700 active:bg-primary-100 disabled:opacity-30 transition-colors"
                      :disabled="(formData.lease_terms.termination_notice_days ?? 0) >= NOTICE_MAX"
                      @click="stepNoticeDays(1)"
                    >
                      <Plus class="w-4 h-4" />
                    </button>
                    <span class="flex h-10 items-center px-2.5 text-xs text-zinc-400 bg-zinc-50 border-l border-zinc-200">days</span>
                  </div>
                  <p class="mt-1 text-xs text-zinc-400">{{ t('leases.edit.noticePeriodHelp', 'Days required for termination notice.') }}</p>
                </div>
              </div>
            </div>

            <!-- Policy (late fee, max occupants) -->
            <div class="px-6 py-5 border-b border-zinc-100 bg-zinc-50/20">
              <h2 class="text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                {{ t('leases.edit.sectionPolicy', 'Policy') }}
              </h2>
              <p class="text-xs text-zinc-400 mb-4">
                {{ t('leases.edit.sectionPolicyHelp', 'Late fees and occupancy limits.') }}
              </p>
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
                <div>
                  <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                    {{ t('leases.form.lateFeePercentage', 'Late fee') }}
                  </label>
                  <div class="flex rounded-lg border border-zinc-200 bg-white overflow-hidden focus-within:ring-2 focus-within:ring-primary-500 focus-within:border-primary">
                    <span class="flex h-10 items-center pl-3 text-xs text-zinc-400 bg-zinc-50 border-r border-zinc-200">%</span>
                    <button
                      type="button"
                      class="flex h-10 w-11 items-center justify-center text-zinc-600 hover:bg-primary-50 hover:text-primary-700 active:bg-primary-100 disabled:opacity-30 transition-colors"
                      :disabled="(formData.lease_terms.late_fee_percentage ?? 0) <= 0"
                      @click="stepLateFee(-1)"
                    >
                      <Minus class="w-4 h-4" />
                    </button>
                    <span class="flex h-10 min-w-14 items-center justify-center border-x border-zinc-200 bg-white px-3 text-base font-bold tabular-nums text-zinc-900">
                      {{ Math.round(formData.lease_terms.late_fee_percentage ?? 0) }}
                    </span>
                    <button
                      type="button"
                      class="flex h-10 w-11 items-center justify-center text-zinc-600 hover:bg-primary-50 hover:text-primary-700 active:bg-primary-100 disabled:opacity-30 transition-colors"
                      :disabled="(formData.lease_terms.late_fee_percentage ?? 0) >= LATE_FEE_MAX"
                      @click="stepLateFee(1)"
                    >
                      <Plus class="w-4 h-4" />
                    </button>
                  </div>
                  <p class="mt-1 text-xs text-zinc-400">{{ t('leases.edit.lateFeeHelp', 'Of monthly rent.') }}</p>
                </div>
                <div>
                  <label class="block text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                    {{ t('leases.form.maxOccupants', 'Max occupants') }}
                  </label>
                  <div class="flex rounded-lg border border-zinc-200 bg-white overflow-hidden focus-within:ring-2 focus-within:ring-primary-500 focus-within:border-primary">
                    <button
                      type="button"
                      class="flex h-10 w-11 items-center justify-center text-zinc-600 hover:bg-primary-50 hover:text-primary-700 active:bg-primary-100 disabled:opacity-30 transition-colors"
                      :disabled="formData.lease_terms.max_occupants <= MAX_OCCUPANTS_MIN"
                      @click="stepMaxOccupants(-1)"
                    >
                      <Minus class="w-4 h-4" />
                    </button>
                    <span class="flex h-10 min-w-14 items-center justify-center border-x border-zinc-200 bg-white px-3 text-base font-bold tabular-nums text-zinc-900">
                      {{ formData.lease_terms.max_occupants }}
                    </span>
                    <button
                      type="button"
                      class="flex h-10 w-11 items-center justify-center text-zinc-600 hover:bg-primary-50 hover:text-primary-700 active:bg-primary-100 disabled:opacity-30 transition-colors"
                      :disabled="formData.lease_terms.max_occupants >= MAX_OCCUPANTS_MAX"
                      @click="stepMaxOccupants(1)"
                    >
                      <Plus class="w-4 h-4" />
                    </button>
                  </div>
                  <p class="mt-1 text-xs text-zinc-400">{{ t('leases.form.maxOccupantsHelp', 'Maximum number of occupants.') }}</p>
                </div>
              </div>
            </div>

            <!-- Options (checkboxes – teal) -->
            <div class="px-6 py-5 border-b border-zinc-100">
              <h2 class="text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-4">
                {{ t('leases.edit.sectionOptions', 'Options') }}
              </h2>
              <div class="flex flex-wrap gap-6">
                <label class="inline-flex items-center gap-3 cursor-pointer group">
                  <input
                    v-model="formData.lease_terms.auto_renewal"
                    type="checkbox"
                    class="h-4 w-4 rounded border-zinc-300 text-primary focus:ring-primary/20 focus:ring-offset-0"
                  />
                  <span class="text-sm font-medium text-zinc-700 group-hover:text-zinc-900">{{ t('leases.form.autoRenewal', 'Auto renewal') }}</span>
                </label>
                <label class="inline-flex items-center gap-3 cursor-pointer group">
                  <input
                    v-model="formData.lease_terms.pets_allowed"
                    type="checkbox"
                    class="h-4 w-4 rounded border-zinc-300 text-primary focus:ring-primary/20 focus:ring-offset-0"
                  />
                  <span class="text-sm font-medium text-zinc-700 group-hover:text-zinc-900">{{ t('leases.form.petAllowed', 'Pets allowed') }}</span>
                </label>
              </div>
            </div>

            <!-- Utilities included -->
            <div class="px-6 py-5 border-b border-zinc-100 bg-zinc-50/30">
              <h2 class="text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                {{ t('leases.form.utilitiesIncluded', 'Utilities included') }}
              </h2>
              <p class="text-xs text-zinc-400 mb-4">
                {{ t('leases.settings.utilitiesHelp', 'Select utilities covered by the lease.') }}
              </p>
              <div class="grid grid-cols-2 sm:grid-cols-3 gap-3">
                <button
                  v-for="opt in UTILITY_OPTIONS"
                  :key="opt.value"
                  type="button"
                  :class="[
                    'flex items-center gap-3 px-4 py-3 rounded-xl border-2 text-sm font-medium transition-all text-left',
                    formData.lease_terms.utilities_included.includes(opt.value)
                      ? 'border-primary bg-primary-50 text-primary-700'
                      : 'border-zinc-200 bg-white text-zinc-600 hover:border-zinc-300 hover:bg-zinc-50',
                  ]"
                  @click="toggleUtility(opt.value)"
                >
                  <component
                    :is="opt.icon"
                    :class="[
                      'w-5 h-5 shrink-0',
                      formData.lease_terms.utilities_included.includes(opt.value) ? 'text-primary' : 'text-zinc-400',
                    ]"
                  />
                  {{ t(`leases.form.${opt.value}`, opt.label) }}
                </button>
              </div>
            </div>

            <!-- Maintenance (textarea, growing / char limit) -->
            <div class="px-6 py-5">
              <h2 class="text-xs font-semibold text-zinc-500 uppercase tracking-wider mb-1.5">
                {{ t('leases.form.maintenanceResponsibilities', 'Maintenance responsibilities') }}
              </h2>
              <p class="text-xs text-zinc-400 mb-2">
                {{ t('leases.edit.maintenanceHelp', 'Who handles repairs, utilities, etc.') }}
              </p>
              <textarea
                v-model="formData.lease_terms.tenant_responsibilities"
                :maxlength="MAINTENANCE_CHAR_LIMIT"
                rows="3"
                class="w-full px-3 py-2.5 border border-zinc-200 rounded-lg text-sm text-zinc-900 bg-white placeholder:text-zinc-400 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-colors resize-y min-h-[80px]"
                :placeholder="t('leases.form.maintenancePlaceholder', 'e.g. Landlord handles structural; tenant handles minor repairs.')"
              />
              <p class="mt-1 text-xs text-zinc-400">
                {{ maintenanceCharCount }} / {{ MAINTENANCE_CHAR_LIMIT }}
              </p>
            </div>

            <!--
              Recurring monthly charges (maintenance fee, utilities, parking,
              etc.). Pre-populated from rental_conditions.fees.recurring_fees
              with frequency=monthly. On save we merge any non-monthly fees
              back into the payload so they aren't lost (UpdateLease replaces
              rental_conditions wholesale).
            -->
            <div class="px-6 py-5 border-t border-zinc-100">
              <div class="flex items-center justify-between mb-2">
                <div>
                  <h2 class="text-xs font-semibold text-zinc-500 uppercase tracking-wider">
                    {{ t('leases.form.recurringChargesTitle', 'Recurring monthly charges') }}
                  </h2>
                  <p class="text-xs text-zinc-400">
                    {{ t('leases.form.recurringChargesHelp', 'Optional. Maintenance, utilities, parking, etc. — added to monthly rent.') }}
                  </p>
                </div>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 h-8 px-3 rounded-md border border-zinc-200 text-xs font-medium text-zinc-700 hover:bg-zinc-50 transition"
                  @click="addRecurringFee"
                >
                  + {{ t('leases.form.addCharge', 'Add charge') }}
                </button>
              </div>

              <div
                v-if="formData.recurring_fees.length === 0"
                class="rounded-md border border-dashed border-zinc-200 bg-zinc-50/50 px-4 py-3 text-xs text-zinc-500"
              >
                {{ t('leases.form.noRecurringCharges', 'No recurring charges. Click "Add charge" to include maintenance, utilities, etc.') }}
              </div>

              <div class="space-y-2">
                <div
                  v-for="(fee, idx) in formData.recurring_fees"
                  :key="idx"
                  class="grid grid-cols-12 gap-2 items-end"
                >
                  <div class="col-span-6">
                    <label class="block text-[11px] font-medium text-zinc-600 mb-1">
                      {{ t('leases.form.chargeName', 'Charge name') }}
                    </label>
                    <input
                      v-model="fee.name"
                      type="text"
                      :placeholder="t('leases.form.chargeNamePlaceholder', 'e.g. Maintenance')"
                      class="w-full px-3 py-2 border border-zinc-200 rounded-lg text-sm text-zinc-900 bg-white placeholder:text-zinc-400 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-colors"
                    />
                  </div>
                  <div class="col-span-5">
                    <label class="block text-[11px] font-medium text-zinc-600 mb-1">
                      {{ t('leases.form.amountPerMonth', 'Amount / month') }}
                    </label>
                    <input
                      v-model="fee.amount"
                      type="text"
                      :placeholder="t('leases.form.enterAmount', 'Enter amount')"
                      class="w-full px-3 py-2 border border-zinc-200 rounded-lg text-sm text-zinc-900 bg-white placeholder:text-zinc-400 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-colors tabular-nums"
                    />
                  </div>
                  <div class="col-span-1 flex justify-end">
                    <button
                      type="button"
                      class="inline-flex items-center justify-center h-9 w-9 rounded-md text-zinc-400 hover:bg-red-50 hover:text-red-600 transition"
                      :aria-label="t('leases.form.removeCharge', 'Remove charge')"
                      @click="removeRecurringFee(idx)"
                    >
                      ×
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </form>
      </template>
    </div>

    <FormFixedFooter
      v-if="lease && !isLoading && !error"
      :left-label="t('common.buttons.cancel', 'Cancel')"
      :right-label="isSubmitting ? t('common.labels.loading', 'Saving...') : t('common.buttons.save', 'Save changes')"
      :right-loading="isSubmitting"
      :right-disabled="isSubmitting"
      content-class="max-w-3xl mx-auto flex items-center justify-end gap-3"
      @left-click="handleBack"
      @right-click="handleSubmit"
    />
  </div>
</template>
