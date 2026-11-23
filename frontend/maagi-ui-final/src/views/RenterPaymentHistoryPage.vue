<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import i18next from 'i18next'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { eventBus } from '@/utils/event-bus'
import {
  CreditCard,
  CheckCircle,
  XCircle,
  Clock,
  AlertCircle,
  Eye,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import SearchInput from '@/components/ui/SearchInput.vue'
import { type RentPayment } from '@/services/rentalPaymentApi'
import { leaseApi, type Lease } from '@/services/leaseApi'
import { renterApi } from '@/services/renterApi'

const { t } = useTranslation()
const router = useRouter()
const toast = useToast()
const authStore = useAuthStore()

const payments = ref<RentPayment[]>([])
const myLeases = ref<Lease[]>([])
const selectedLeaseId = ref<string | null>(null)
const isLoading = ref(true)
const isLoadingLeases = ref(true)
const searchQuery = ref('')
const selectedStatus = ref<string>('all')
const showPaymentModal = ref(false)
const selectedPayment = ref<RentPayment | null>(null)

const statusOptions = computed(() => [
  { value: 'all', label: t('renters.paymentHistory.statusAll', 'All Statuses') },
  { value: 'paid', label: t('renters.paymentHistory.statusCompleted', 'Completed') },
  { value: 'pending', label: t('renters.paymentHistory.statusPending', 'Pending') },
  { value: 'partial', label: t('renters.paymentHistory.statusPartial', 'Partial') },
  { value: 'overdue', label: t('renters.paymentHistory.statusOverdue', 'Overdue') },
  { value: 'cancelled', label: t('renters.paymentHistory.statusCancelled', 'Cancelled') },
  { value: 'refunded', label: t('renters.paymentHistory.statusRefunded', 'Refunded') },
])

const statusIcons: Record<string, typeof CheckCircle> = {
  paid: CheckCircle,
  pending: Clock,
  partial: Clock,
  overdue: AlertCircle,
  cancelled: XCircle,
  refunded: AlertCircle,
}

const statusColors: Record<string, string> = {
  paid: 'text-green-600 bg-green-50 dark:bg-green-950 dark:text-green-300',
  pending: 'text-yellow-600 bg-yellow-50 dark:bg-yellow-950 dark:text-yellow-300',
  partial: 'text-primary bg-primary-50 dark:bg-primary-700 dark:text-primary-300',
  overdue: 'text-red-600 bg-red-50 dark:bg-red-950 dark:text-red-300',
  cancelled: 'text-zinc-600 bg-zinc-50 dark:bg-zinc-800 dark:text-zinc-400',
  refunded: 'text-amber-600 bg-amber-50 dark:bg-amber-950 dark:text-amber-300',
}

const statusDisplayLabel = (status: string) => {
  const map: Record<string, string> = {
    paid: t('renters.paymentHistory.statusCompleted', 'Completed'),
    pending: t('renters.paymentHistory.statusPending', 'Pending'),
    partial: t('renters.paymentHistory.statusPartial', 'Partial'),
    overdue: t('renters.paymentHistory.statusOverdue', 'Overdue'),
    cancelled: t('renters.paymentHistory.statusCancelled', 'Cancelled'),
    refunded: t('renters.paymentHistory.statusRefunded', 'Refunded'),
  }
  return map[status] || status
}

const filteredPayments = computed(() => {
  let filtered = payments.value
  if (searchQuery.value) {
    const q = searchQuery.value.toLowerCase()
    filtered = filtered.filter(
      (p) =>
        p.id?.toLowerCase().includes(q) ||
        p.external_transaction_id?.toLowerCase().includes(q) ||
        p.payment_notes?.toLowerCase().includes(q),
    )
  }
  if (selectedStatus.value !== 'all') {
    filtered = filtered.filter((p) => p.status === selectedStatus.value)
  }
  return filtered
})

/**
 * Build a human-readable label for the lease picker.
 *
 * Renters do not know what a lease number like "LSE-20260330-4ab0d1eb"
 * means — surface the property name + unit + a short date range so they
 * can pick the right lease at a glance. The lease_number is kept as a
 * trailing parenthetical for support/debugging recognition.
 */
const leaseSelectorLabel = (lease: Lease) => {
  const locale = (i18next.language || 'en').toLowerCase().startsWith('fr') ? 'fr-FR' : 'en-US'
  const formatMonthYear = (iso?: string) => {
    if (!iso) return ''
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return ''
    return d.toLocaleDateString(locale, { month: 'short', year: 'numeric' })
  }

  const propertyLabel =
    lease.property_name?.trim() ||
    lease.property?.title?.trim() ||
    lease.property?.address?.street?.trim() ||
    t('renters.paymentHistory.unknownProperty', 'Property')

  const unitToken = lease.unit_number?.trim()
    ? ` · ${t('leases.form.unit', 'Unit')} ${lease.unit_number.trim()}`
    : ''

  const startStr = formatMonthYear(lease.start_date)
  const endStr = formatMonthYear(lease.end_date)
  const period = startStr && endStr ? ` · ${startStr} – ${endStr}` : startStr ? ` · ${startStr}` : ''

  return `${propertyLabel}${unitToken}${period}`
}

async function loadMyLeases() {
  isLoadingLeases.value = true
  try {
    if (!authStore.user?.id) return
    let all: Lease[] = []

    // Caller-scoped renter portal endpoint — backend resolves the renter
    // from the JWT, no client-side identity lookup required. Falls back to
    // the agency endpoint with email matching only if /me fails (e.g. user
    // not yet onboarded as a renter; the email path lets agency staff
    // impersonating a renter see their own data in dev).
    try {
      const meLeases = await renterApi.getMyLeases({ status: 'active', page: 1, limit: 100 })
      all = (meLeases.leases || []) as unknown as Lease[]
    } catch (meError: any) {
      const status = meError?.response?.status
      if (status === 401 || status === 403 || status === 404) {
        try {
          const leaseRes = await leaseApi.listLeases({ page: 1, page_size: 100 })
          const authEmail = (authStore.user?.email || '').trim().toLowerCase()
          all = (leaseRes.leases || []).filter((lease) => {
            const leaseEmail = (lease.renter_email || '').trim().toLowerCase()
            return !!authEmail && leaseEmail === authEmail
          })
        } catch {
          all = []
        }
      } else {
        throw meError
      }
    }
    myLeases.value = all
    const first = all[0]
    if (first && !selectedLeaseId.value) {
      selectedLeaseId.value = first.id
    }
  } catch (e) {
    console.error('Failed to load leases:', e)
    toast.error(t('renters.paymentHistory.errors.loadLeases', 'Failed to load leases'))
  } finally {
    isLoadingLeases.value = false
  }
}

async function loadPayments() {
  isLoading.value = true
  try {
    // Caller-scoped renter portal endpoint — backend filters payments by the
    // JWT-derived renter. Calling without a lease_id returns the renter's
    // full payment history across all of their leases; selectedLeaseId is a
    // narrowing hint, not a security boundary. Replaces the old
    // rentalPaymentApi.getPaymentsByLease which was an agency endpoint.
    const res = await renterApi.getMyPayments({
      ...(selectedLeaseId.value ? { lease_id: selectedLeaseId.value } : {}),
      page: 1,
      limit: 100,
    })
    const sorted = (res.payments as unknown as RentPayment[]).slice().sort((a, b) => {
      const da = a.paid_date || a.due_date || a.created_at || ''
      const db = b.paid_date || b.due_date || b.created_at || ''
      return new Date(db).getTime() - new Date(da).getTime()
    })
    payments.value = sorted
  } catch (err: unknown) {
    const status = (err as { response?: { status?: number } })?.response?.status
    if (status === 401 || status === 403 || status === 404) {
      // Renter not yet linked to a /me profile, or no payments — render empty.
      payments.value = []
    } else {
      console.error('Failed to load payments:', err)
      toast.error(err instanceof Error ? err.message : t('renters.paymentHistory.errors.loadPayments', 'Failed to load payment history'))
      payments.value = []
    }
  } finally {
    isLoading.value = false
  }
}

const formatDate = (dateString: string | undefined) => {
  if (!dateString) return 'N/A'
  return new Date(dateString).toLocaleString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const formatCurrency = (amount: number, currency: string = 'XOF') => {
  const f = String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (currency === 'XOF' || currency === 'XAF') ? f + ' FCFA' : f + ' ' + currency
}

const formatAmountOnly = (amount: number) => {
  return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

const displayAmount = (p: RentPayment) => {
  const paid = p.amount_paid?.amount ?? 0
  const due = p.amount_due?.amount ?? 0
  const amt = paid > 0 ? paid : due
  const cur = (p.amount_paid?.currency || p.amount_due?.currency || 'XOF').trim() || 'XOF'
  return { amount: amt, currency: cur }
}

const getStatusIcon = (status: string) => statusIcons[status] || Clock
const getStatusColor = (status: string) => statusColors[status] || 'text-zinc-600 bg-zinc-50'

function handlePaymentClick(payment: RentPayment) {
  selectedPayment.value = payment
  showPaymentModal.value = true
}

const handlePaymentEvent = () => {
  loadPayments()
}

watch(selectedLeaseId, () => {
  loadPayments()
})

watch([selectedStatus, searchQuery], () => {
  // Client-side filter only; no API re-fetch
})

onMounted(async () => {
  // Load leases and payments in parallel — payments are caller-scoped on the
  // backend, so we don't need to wait for lease resolution before fetching.
  // The user sees their full payment history immediately; the lease selector
  // becomes a refinement that triggers a re-fetch via the watcher.
  await Promise.allSettled([loadMyLeases(), loadPayments()])
  eventBus.on('payment:received', handlePaymentEvent)
  eventBus.on('rental:payment:processed', handlePaymentEvent)
  eventBus.on('data:refresh:rental-payments', handlePaymentEvent)
})

onUnmounted(() => {
  eventBus.off('payment:received', handlePaymentEvent)
  eventBus.off('rental:payment:processed', handlePaymentEvent)
  eventBus.off('data:refresh:rental-payments', handlePaymentEvent)
})
</script>

<template>
  <div class="bg-zinc-50 text-zinc-900">
    <div class="max-w-[1920px] mx-auto space-y-8">
      <!-- Page header: normal design -->
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 class="text-2xl font-semibold tracking-tight text-zinc-900">{{ t('renters.paymentHistory.title', 'Payment History') }}</h1>
          <p class="text-sm text-zinc-500 mt-1">{{ t('renters.paymentHistory.description', 'View rent payments for your lease') }}</p>
        </div>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2 rounded-2xl border border-zinc-200 bg-white text-sm font-medium text-zinc-700 hover:bg-zinc-50 transition-colors"
          @click="router.push('/renter-dashboard')"
        >
          {{ t('renters.dashboard.title', 'My Dashboard') }}
        </button>
      </div>

      <!-- Lease selector -->
      <div v-if="myLeases.length > 1" class="bg-card border border-slate-100 rounded-3xl p-6">
        <label class="block text-[10px] font-bold text-slate-500 uppercase tracking-[0.2em] mb-2">
          {{ t('renters.paymentHistory.selectLease', 'Select lease') }}
        </label>
        <select
          v-model="selectedLeaseId"
          class="w-full max-w-md px-4 py-2.5 border border-slate-200 rounded-2xl focus:ring-2 focus:ring-primary/20 focus:border-primary bg-background text-foreground"
        >
          <option v-for="lease in myLeases" :key="lease.id" :value="lease.id">
            {{ leaseSelectorLabel(lease) }}
          </option>
        </select>
      </div>

      <!-- No lease -->
      <div v-else-if="!isLoadingLeases && myLeases.length === 0" class="bg-amber-50 border border-amber-200 rounded-3xl p-6">
        <p class="text-amber-800 font-medium">
          {{ t('renters.paymentHistory.noLease', 'No active lease found for your account. Payment history will appear here once you have a lease.') }}
        </p>
      </div>

      <!-- Filters -->
      <div v-if="selectedLeaseId" class="bg-card border border-slate-100 rounded-3xl overflow-hidden">
        <div class="px-6 py-4 border-b border-slate-100 bg-slate-50/50">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-[10px] font-bold text-slate-500 uppercase tracking-wider mb-2">{{ t('common.search', 'Search') }}</label>
              <SearchInput
                v-model="searchQuery"
                :placeholder="t('renters.paymentHistory.searchPlaceholder', 'Reference, transaction ID...')"
                class="w-full"
              />
            </div>
            <div>
              <label class="block text-[10px] font-bold text-slate-500 uppercase tracking-wider mb-2">{{ t('renters.paymentHistory.status', 'Status') }}</label>
              <select
                v-model="selectedStatus"
                class="w-full px-4 py-2.5 border border-slate-200 rounded-2xl focus:ring-2 focus:ring-primary/20 bg-background text-foreground"
              >
                <option v-for="opt in statusOptions" :key="opt.value" :value="opt.value">
                  {{ opt.label }}
                </option>
              </select>
            </div>
          </div>
        </div>

      <!-- Payments list -->
      <div v-if="selectedLeaseId">
        <div v-if="isLoading" class="p-12 text-center">
          <Clock class="w-12 h-12 text-slate-400 mx-auto mb-4 animate-spin" />
          <p class="text-slate-600">{{ t('renters.paymentHistory.loading', 'Loading payment history...') }}</p>
        </div>

        <div v-else-if="filteredPayments.length === 0" class="p-12 text-center">
          <CreditCard class="w-16 h-16 text-slate-300 mx-auto mb-4" />
          <p class="text-slate-600 mb-2">{{ t('renters.paymentHistory.noPayments', 'No payments found') }}</p>
          <p class="text-sm text-slate-500">
            {{ searchQuery || selectedStatus !== 'all' ? t('renters.paymentHistory.tryFilters', 'Try adjusting your filters') : t('renters.paymentHistory.emptyHint', 'Your rent payment history will appear here') }}
          </p>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-slate-100">
            <thead class="bg-slate-50/50">
              <tr>
                <th class="px-6 py-3 text-left text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('renters.paymentHistory.date', 'Date') }}</th>
                <th class="px-6 py-3 text-left text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('renters.paymentHistory.reference', 'Reference') }}</th>
                <th class="px-6 py-3 text-right text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('renters.paymentHistory.amount', 'Amount') }} <span class="text-zinc-400 font-normal normal-case">({{ payments[0] ? displayAmount(payments[0]).currency : 'XOF' }})</span></th>
                <th class="px-6 py-3 text-left text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('renters.paymentHistory.status', 'Status') }}</th>
                <th class="px-6 py-3 text-left text-[10px] font-bold text-slate-500 uppercase tracking-wider">{{ t('common.actions', 'Actions') }}</th>
              </tr>
            </thead>
            <tbody class="bg-card divide-y divide-slate-100">
              <tr
                v-for="payment in filteredPayments"
                :key="payment.id"
                class="hover:bg-slate-50/50 cursor-pointer transition-colors"
                @click="handlePaymentClick(payment)"
              >
                <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-slate-900">
                  {{ formatDate(payment.paid_date || payment.due_date || payment.created_at) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="text-sm font-mono text-slate-700">{{ payment.external_transaction_id || (payment.id || '').slice(0, 8) }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm font-bold text-slate-900 text-right tabular-nums">
                  {{ formatAmountOnly(displayAmount(payment).amount) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="['inline-flex items-center px-2.5 py-0.5 rounded-full text-[10px] font-bold uppercase', getStatusColor(payment.status)]">
                    <component :is="getStatusIcon(payment.status)" class="w-3 h-3 mr-1" />
                    {{ statusDisplayLabel(payment.status) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <button type="button" class="p-2 text-slate-500 hover:text-primary transition-colors" @click.stop="handlePaymentClick(payment)">
                    <Eye class="w-4 h-4" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      </div>
    </div>

    <!-- Payment detail modal -->
    <div
      v-if="showPaymentModal"
      class="fixed inset-0 bg-zinc-900/30 flex items-center justify-center z-50"
      @click.self="showPaymentModal = false"
    >
      <div class="bg-card border border-slate-200 rounded-3xl shadow-xl max-w-md w-full mx-4 max-h-[90vh] overflow-y-auto">
        <div class="p-8">
          <div class="flex items-center justify-between mb-6">
            <h3 class="text-xl font-bold text-slate-900">{{ t('renters.paymentHistory.details', 'Payment details') }}</h3>
            <button type="button" class="p-2 text-slate-500 hover:text-slate-700" @click="showPaymentModal = false">
              <XCircle class="w-5 h-5" />
            </button>
          </div>
          <template v-if="selectedPayment">
            <div class="space-y-4 text-sm">
              <div>
                <span class="text-[10px] font-bold text-slate-500 uppercase">{{ t('renters.paymentHistory.date', 'Date') }}</span>
                <p class="font-bold text-slate-900 mt-0.5">{{ formatDate(selectedPayment.paid_date || selectedPayment.due_date || selectedPayment.created_at) }}</p>
              </div>
              <div>
                <span class="text-[10px] font-bold text-slate-500 uppercase">{{ t('renters.paymentHistory.amount', 'Amount') }}</span>
                <p class="font-bold text-slate-900 mt-0.5">{{ formatCurrency(displayAmount(selectedPayment).amount, displayAmount(selectedPayment).currency) }}</p>
              </div>
              <div>
                <span class="text-[10px] font-bold text-slate-500 uppercase">{{ t('renters.paymentHistory.status', 'Status') }}</span>
                <p class="mt-0.5">
                  <span :class="['inline-flex items-center px-2.5 py-0.5 rounded-full text-[10px] font-bold', getStatusColor(selectedPayment.status)]">
                    {{ statusDisplayLabel(selectedPayment.status) }}
                  </span>
                </p>
              </div>
              <div v-if="selectedPayment.external_transaction_id">
                <span class="text-[10px] font-bold text-slate-500 uppercase">{{ t('renters.paymentHistory.reference', 'Reference') }}</span>
                <p class="font-mono text-slate-900 mt-0.5">{{ selectedPayment.external_transaction_id }}</p>
              </div>
              <div v-if="selectedPayment.payment_method">
                <span class="text-[10px] font-bold text-slate-500 uppercase">{{ t('renters.paymentHistory.method', 'Method') }}</span>
                <p class="capitalize text-slate-900 mt-0.5">{{ (selectedPayment.payment_method || '').replace(/_/g, ' ') }}</p>
              </div>
              <!--
                Refund details (Issue #379) — surface the refunded amount,
                reason, and date when the payment has been refunded so the
                original amount_paid (now preserved by the backend fix) is
                still visible alongside.
              -->
              <div
                v-if="selectedPayment.refund_amount?.amount || selectedPayment.refunded_at"
                class="bg-amber-50/80 border border-amber-200 rounded-2xl p-4 space-y-2"
              >
                <p class="text-[10px] font-bold text-amber-700 uppercase tracking-wider">
                  {{ t('renters.paymentHistory.refundDetails', 'Refund details') }}
                </p>
                <div v-if="selectedPayment.refund_amount?.amount" class="flex items-baseline justify-between">
                  <span class="text-xs text-amber-700">{{ t('renters.paymentHistory.refundedAmount', 'Refunded') }}</span>
                  <span class="font-bold text-amber-900 tabular-nums">
                    {{ formatCurrency(selectedPayment.refund_amount.amount, selectedPayment.refund_amount.currency) }}
                  </span>
                </div>
                <div v-if="selectedPayment.refunded_at" class="flex items-baseline justify-between">
                  <span class="text-xs text-amber-700">{{ t('renters.paymentHistory.refundedOn', 'Refunded on') }}</span>
                  <span class="text-amber-900">{{ formatDate(selectedPayment.refunded_at) }}</span>
                </div>
                <div v-if="selectedPayment.refund_reason" class="pt-1 border-t border-amber-100">
                  <span class="text-xs text-amber-700">{{ t('renters.paymentHistory.refundReason', 'Reason') }}</span>
                  <p class="text-amber-900 mt-0.5">{{ selectedPayment.refund_reason }}</p>
                </div>
              </div>
            </div>
          </template>
          <div class="flex justify-end mt-8 pt-6 border-t border-slate-100">
            <button
              type="button"
              class="px-5 py-2.5 rounded-2xl border border-slate-200 text-sm font-bold text-slate-700 hover:bg-slate-50"
              @click="showPaymentModal = false"
            >
              {{ t('common.close', 'Close') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
