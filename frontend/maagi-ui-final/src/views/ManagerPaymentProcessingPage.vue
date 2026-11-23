<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute, RouterLink } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useToast } from '@/composables/useToast'
import { eventBus } from '@/utils/event-bus'
import {
  CreditCard,
  CheckCircle,
  XCircle,
  Clock,
  AlertCircle,
  Receipt,
  TrendingDown,
  Eye,
  Plus,
  SlidersHorizontal,
} from 'lucide-vue-next'
import RecordPaymentWizard from '@/components/payments/RecordPaymentWizard.vue'
import DateTimeDisplay from '@/components/ui/DateTimeDisplay.vue'
import Button from '@/components/ui/Button.vue'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import SearchInput from '@/components/ui/SearchInput.vue'
import { Sheet } from '@/components/ui/sheet'
import { Pagination } from '@/components/ui/pagination'
import { paymentApi } from '@/services/paymentApi'
import type { FinancialPayment } from '@/services/paymentApi'
import { fromMinorUnits } from '@/utils/currency'

const { t } = useTranslation()
const router = useRouter()
const route = useRoute()
const toast = useToast()

const payments = ref<FinancialPayment[]>([])
const isLoading = ref(true)
const currentPage = ref(1)
const pageSize = ref(10)
const totalPayments = ref(0)
const searchQuery = ref('')
const selectedStatus = ref<string>('all')
const selectedProvider = ref<string>('all')
const showPaymentModal = ref(false)
const selectedPayment = ref<FinancialPayment | null>(null)
const isLoadingPayment = ref(false)
const showRecordPaymentWizard = ref(false)
const showFiltersSheet = ref(false)

const statusOptions = computed(() => [
  { value: 'all', label: t('features.payments.filters.allStatuses', 'All Statuses') },
  { value: 'pending', label: t('features.payments.states.pending', 'Pending') },
  { value: 'processing', label: t('features.payments.states.processing', 'Processing') },
  { value: 'completed', label: t('features.payments.states.completed', 'Completed') },
  { value: 'failed', label: t('features.payments.states.failed', 'Failed') },
  { value: 'cancelled', label: t('features.payments.states.cancelled', 'Cancelled') },
  { value: 'refunded', label: t('features.payments.states.refunded', 'Refunded') },
  { value: 'expired', label: t('features.payments.states.expired', 'Expired') },
])

const providerOptions = computed(() => [
  { value: 'all', label: t('features.payments.filters.allProviders', 'All Providers') },
  { value: 'stripe', label: t('features.payments.providers.stripe', 'Stripe') },
  { value: 'orange_money', label: t('features.payments.providers.orange_money', 'Orange Money') },
  { value: 'mtn_money', label: t('features.payments.providers.mtn_money', 'MTN Money') },
  { value: 'wave', label: t('features.payments.providers.wave', 'Wave') },
  { value: 'bank', label: t('features.payments.providers.bank', 'Bank Transfer') },
  { value: 'manual', label: t('features.payments.providers.manual', 'Manual/Cash') },
])

const statusIcons = {
  completed: CheckCircle,
  pending: Clock,
  processing: Clock,
  failed: XCircle,
  cancelled: XCircle,
  refunded: TrendingDown,
  expired: AlertCircle,
}

const statusColors = {
  completed: 'text-green-600 bg-green-50',
  pending: 'text-yellow-600 bg-yellow-50',
  processing: 'text-primary bg-primary-50',
  failed: 'text-red-600 bg-red-50',
  cancelled: 'text-zinc-600 bg-zinc-50',
  refunded: 'text-purple-600 bg-purple-50',
  expired: 'text-orange-600 bg-orange-50',
}


const filteredPayments = computed(() => {
  let filtered = payments.value

  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(
      (p) =>
        p.id.toLowerCase().includes(query) ||
        p.payment_reference?.toLowerCase().includes(query) ||
        p.external_reference?.toLowerCase().includes(query) ||
        p.description?.toLowerCase().includes(query) ||
        p.invoice_id?.toLowerCase().includes(query),
    )
  }

  if (selectedStatus.value !== 'all') {
    filtered = filtered.filter((p) => p.status === selectedStatus.value)
  }

  if (selectedProvider.value !== 'all') {
    filtered = filtered.filter((p) => p.provider === selectedProvider.value)
  }

  return filtered
})

const hasActiveFilters = computed(
  () => selectedStatus.value !== 'all' || selectedProvider.value !== 'all' || searchQuery.value.trim().length > 0,
)

const appliedFiltersCount = computed(() => {
  let count = 0
  if (searchQuery.value.trim()) count += 1
  if (selectedStatus.value !== 'all') count += 1
  if (selectedProvider.value !== 'all') count += 1
  return count
})

const clearFilters = () => {
  searchQuery.value = ''
  selectedStatus.value = 'all'
  selectedProvider.value = 'all'
  currentPage.value = 1
  loadPayments()
}

const loadPayments = async () => {
  isLoading.value = true
  try {
    const filters: {
      status?: 'pending' | 'completed' | 'failed' | 'cancelled' | 'refunded' | 'processing' | 'expired'
      provider?: string
      page?: number
      page_size?: number
    } = {
      page: currentPage.value,
      page_size: pageSize.value,
    }

    if (selectedStatus.value !== 'all') {
      filters.status = selectedStatus.value as any
    }

    if (selectedProvider.value !== 'all') {
      filters.provider = selectedProvider.value
    }

    const response = await paymentApi.listFinancialPayments(filters)
    payments.value = response.data.payments
    totalPayments.value = response.data.total
  } catch (error: any) {
    console.error('Failed to load payments:', error)

    const errorMessage = error?.message || 'Failed to load payments'

    // Show user-friendly error message
    if (errorMessage.includes('timeout') || errorMessage.includes('timed out')) {
      toast.error(t('common.errors.timeout', 'Request timed out. The server may be slow. Please try again.'))
    } else if (errorMessage.includes('Network error') || errorMessage.includes('Unable to connect')) {
      toast.error(t('common.errors.networkUnavailable', 'Unable to connect to the server. Please check your connection and try again.'))
    } else {
      toast.error(errorMessage)
    }

    payments.value = []
    totalPayments.value = 0
  } finally {
    isLoading.value = false
  }
}



const formatCurrency = (amount: number, currency?: string) => {
  // Convert from backend minor units using ISO 4217 currency exponents
  const regularAmount = fromMinorUnits(amount, currency || 'XOF')
  const formatted = String(Math.round(regularAmount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  if (!currency) return formatted
  return `${currency} ${formatted}`
}

/**
 * Translates backend-generated payment descriptions that bake in English phrases
 * and opaque UUIDs. Falls back to the raw description if no pattern matches.
 *
 * Known patterns:
 * - "Payment for document: <uuid>"
 * - "Payment for invoice: <uuid>"
 * - "Payment for lease: <uuid>"
 */
const formatPaymentDescription = (description?: string | null): string => {
  if (!description) return t('features.payments.noDescription', '—')
  const match = description.match(/^Payment for (document|invoice|lease):\s*([A-Za-z0-9-]+)/i)
  if (!match) return description
  const [, kind, id] = match
  if (!kind || !id) return description
  const shortId = id.slice(0, 8).toUpperCase()
  const keyMap: Record<string, string> = {
    document: 'features.payments.descriptions.forDocument',
    invoice: 'features.payments.descriptions.forInvoice',
    lease: 'features.payments.descriptions.forLease',
  }
  const key = keyMap[kind.toLowerCase()]
  return key ? t(key, { shortId }) : description
}

/**
 * Translates the `payment_type` enum from the backend (rent|sale|commission|deposit|fee|document|invoice|other).
 */
const formatPaymentType = (type?: string | null): string => {
  if (!type) return ''
  const key = `features.payments.types.${type.toLowerCase()}`
  const translated = t(key, type)
  // If i18next returns the raw key (no translation), fall back to capitalized raw type
  if (translated === key) return type.charAt(0).toUpperCase() + type.slice(1)
  return translated
}

/**
 * Translates the `provider` enum from the backend (stripe|orange_money|mtn_money|wave|bank|manual).
 */
const formatProvider = (provider?: string | null): string => {
  if (!provider) return 'N/A'
  const key = `features.payments.providers.${provider.toLowerCase()}`
  const translated = t(key, provider)
  if (translated === key) return provider.charAt(0).toUpperCase() + provider.slice(1).replace(/_/g, ' ')
  return translated
}

/**
 * Translates the `payment_method` enum from the backend (cash|bank_transfer|orange_money|mtn_money|wave|card|djamo).
 */
const formatPaymentMethod = (method?: string | null): string => {
  if (!method) return 'N/A'
  const key = `features.payments.methods.${method.toLowerCase()}`
  const translated = t(key, method)
  if (translated === key) return method.charAt(0).toUpperCase() + method.slice(1).replace(/_/g, ' ')
  return translated
}

const getStatusIcon = (status: string) => {
  return statusIcons[status as keyof typeof statusIcons] || Clock
}

const getStatusColor = (status: string) => {
  return statusColors[status as keyof typeof statusColors] || 'text-zinc-600 bg-zinc-50'
}

const handleViewPayment = async (payment: FinancialPayment) => {
  // If payment has invoice_id, navigate to invoice
  if (payment.invoice_id) {
    router.push(`/documents/${payment.invoice_id}`)
    return
  }

  // Otherwise, fetch full payment details and show in modal
  isLoadingPayment.value = true
  showPaymentModal.value = true
  selectedPayment.value = payment

  try {
    // Fetch full payment details using GET /api/v1/payments/:id
    const paymentDetails = await paymentApi.getFinancialPaymentById(payment.id)
    selectedPayment.value = paymentDetails
  } catch (error: any) {
    console.error('Failed to load payment details:', error)
    toast.error(error?.message || 'Failed to load payment details')
    // Keep the payment we already have as fallback
  } finally {
    isLoadingPayment.value = false
  }
}

// Listen for payment events
const handlePaymentEvent = () => {
  loadPayments()
}

const onRecordPaymentSuccess = () => {
  loadPayments()
}

// Watch for filter changes and reset to page 1
watch([selectedStatus, selectedProvider, searchQuery], () => {
  currentPage.value = 1
  loadPayments()
})

// Watch for pagination changes
watch([currentPage, pageSize], () => {
  loadPayments()
})

onMounted(() => {
  loadPayments()
  eventBus.on('payment:received', handlePaymentEvent)
  eventBus.on('payment:initiated', handlePaymentEvent)
  eventBus.on('data:refresh:payments', handlePaymentEvent)
})

onUnmounted(() => {
  eventBus.off('payment:received', handlePaymentEvent)
  eventBus.off('payment:initiated', handlePaymentEvent)
  eventBus.off('data:refresh:payments', handlePaymentEvent)
})
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
      <Breadcrumb
        :items="[
          { label: t('common.labels.home', 'Home'), path: '/' },
          { label: t('features.payments.title', 'Payment Processing'), path: '/manager-payment-processing' },
        ]"
        class="mb-4"
      />
      <!-- Page Header -->
      <div class="mb-4">
        <div class="flex items-center justify-between flex-wrap gap-3">
          <PageTitle
            :title="t('features.payments.title', 'Payment Processing')"
            :description="t('features.payments.subtitle', 'View and manage payment transactions')"
            size="md"
          />
          <Button class="gap-2 rounded-lg" @click="showRecordPaymentWizard = true">
            <Plus class="h-4 w-4" />
            {{ t('features.payments.recordPayment', 'Record payment') }}
          </Button>
        </div>
        <p class="mt-3 text-sm text-zinc-600 max-w-3xl">
          {{
            t(
              'features.payments.renterLedgerPageHint',
              'When recording rent for a lease, you can open a renter financial account under Accounts to keep a formal rent ledger.',
            )
          }}
          <RouterLink :to="{ name: 'accounts' }" class="font-semibold text-primary-700 hover:underline ml-1">
            {{ t('features.payments.wizard.openAccounts', 'Open Accounts') }}
          </RouterLink>
        </p>
      </div>

      <!-- Filters -->
      <div class="bg-white rounded-xl border border-slate-200 p-4 sm:p-5 mb-6">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 class="text-sm font-semibold text-slate-900">{{ t('features.payments.filters.title', 'Filters') }}</h2>
            <p class="text-xs text-slate-500">{{ t('features.payments.filters.sheetHint', 'Open filter panel to refine payment results.') }}</p>
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="inline-flex items-center gap-2 rounded-lg border border-slate-300 bg-white px-3.5 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 transition-colors"
              @click="showFiltersSheet = true"
            >
              <SlidersHorizontal class="w-4 h-4" />
              {{ t('features.payments.filters.open', 'Open filters') }}
              <span
                v-if="appliedFiltersCount > 0"
                class="inline-flex min-w-5 h-5 items-center justify-center rounded-full bg-primary-100 text-primary-700 text-xs font-semibold px-1"
              >
                {{ appliedFiltersCount }}
              </span>
            </button>
            <button
              v-if="hasActiveFilters"
              type="button"
              class="inline-flex items-center rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 transition-colors"
              @click="clearFilters"
            >
              {{ t('features.payments.filters.clear', 'Clear') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Payments List -->
      <div class="bg-white rounded-lg shadow-sm border border-zinc-200">
        <!-- Loading State -->
        <div v-if="isLoading" class="p-8 text-center">
          <Clock class="w-12 h-12 text-zinc-400 mx-auto mb-4 animate-spin" />
          <p class="text-zinc-600">{{ t('features.payments.loading', 'Loading payments...') }}</p>
        </div>

        <!-- Empty State -->
        <div v-else-if="filteredPayments.length === 0" class="p-8 text-center">
          <CreditCard class="w-12 h-12 text-zinc-400 mx-auto mb-4" />
          <p class="text-zinc-600 mb-2">{{ t('features.payments.noPayments', 'No payments found') }}</p>
          <p class="text-sm text-zinc-500">{{ t('features.payments.tryDifferentFilters', 'Try adjusting your filters') }}</p>
        </div>

        <!-- Payments Table -->
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-zinc-200">
            <thead class="bg-zinc-50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('features.payments.reference', 'Reference') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('features.payments.description', 'Description') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('features.payments.amount', 'Amount') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('features.payments.provider', 'Provider') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('features.payments.method', 'Method') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('features.payments.date', 'Date') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('features.payments.status', 'Status') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-zinc-500 uppercase tracking-wider">
                  {{ t('features.payments.actions', 'Actions') }}
                </th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-zinc-200">
              <tr v-for="payment in filteredPayments" :key="payment.id" class="hover:bg-zinc-50">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm font-mono text-zinc-900">
                    {{ payment.payment_reference || payment.external_reference || payment.id.slice(0, 8) }}
                  </div>
                  <div v-if="payment.invoice_id" class="text-xs text-zinc-500">
                    {{ t('common.placeholders.invoiceLabel', 'Invoice:') }} {{ payment.invoice_id.slice(0, 8) }}
                  </div>
                </td>
                <td class="px-6 py-4 max-w-[200px]">
                  <div
                    class="text-sm text-zinc-900 truncate"
                    :title="formatPaymentDescription(payment.description)"
                  >
                    {{ formatPaymentDescription(payment.description) }}
                  </div>
                  <div v-if="payment.payment_type" class="text-xs text-zinc-500 truncate">
                    {{ formatPaymentType(payment.payment_type) }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm font-semibold text-zinc-900">
                    {{ formatCurrency(payment.amount, payment.currency) }}
                  </div>
                  <div v-if="payment.processing_fee" class="text-xs text-zinc-500">
                    {{ t('common.placeholders.feeLabel', 'Fee:') }} {{ formatCurrency(payment.processing_fee, payment.currency) }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm text-zinc-900">{{ formatProvider(payment.provider) }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm text-zinc-900">
                    {{ formatPaymentMethod(payment.payment_method) }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <DateTimeDisplay :value="payment.completed_at || payment.processed_at || payment.initiated_at || payment.created_at" />
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    :class="[
                      'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                      getStatusColor(payment.status),
                    ]"
                  >
                    <component :is="getStatusIcon(payment.status)" class="w-3 h-3 mr-1" />
                    {{ t(`features.payments.states.${payment.status}`, payment.status) }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm">
                  <Button variant="ghost" size="sm" @click="handleViewPayment(payment)">
                    <Eye class="w-4 h-4" />
                  </Button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <Pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :total-items="totalPayments"
        />
      </div>
    </div>

    <!-- Filters Sheet -->
    <Sheet :open="showFiltersSheet" direction="right" @update:open="showFiltersSheet = $event">
      <div class="flex h-full flex-col overflow-hidden bg-white">
        <div class="flex items-center justify-between shrink-0 px-6 py-4 border-b border-slate-200">
          <div>
            <h3 class="text-lg font-semibold text-slate-900">{{ t('features.payments.filters.title', 'Filters') }}</h3>
            <p class="text-xs text-slate-500 mt-0.5">
              {{ t('features.payments.filters.subtitle', 'Refine transactions by search, status, or provider.') }}
            </p>
          </div>
          <Button variant="ghost" size="sm" @click="showFiltersSheet = false">
            <XCircle class="w-5 h-5" />
          </Button>
        </div>

        <div class="flex-1 overflow-y-auto p-6 space-y-5">
          <div>
            <label class="block text-xs font-semibold text-slate-600 uppercase tracking-wide mb-2">
              {{ t('features.payments.search', 'Search') }}
            </label>
            <SearchInput
              v-model="searchQuery"
              :placeholder="t('features.payments.searchPlaceholder', 'Search by payment ID, reference, description...')"
              class="w-full"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-slate-600 uppercase tracking-wide mb-2">
              {{ t('features.payments.filters.status', 'Status') }}
            </label>
            <select
              v-model="selectedStatus"
              class="w-full h-10 px-3 border border-slate-300 rounded-lg bg-white text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-primary/20/30 focus:border-primary transition-colors"
              @change="loadPayments"
            >
              <option v-for="option in statusOptions" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
          </div>

          <div>
            <label class="block text-xs font-semibold text-slate-600 uppercase tracking-wide mb-2">
              {{ t('features.payments.filters.provider', 'Provider') }}
            </label>
            <select
              v-model="selectedProvider"
              class="w-full h-10 px-3 border border-slate-300 rounded-lg bg-white text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-primary/20/30 focus:border-primary transition-colors"
              @change="loadPayments"
            >
              <option v-for="option in providerOptions" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
          </div>
        </div>

        <div class="shrink-0 flex justify-end gap-2 px-6 py-4 border-t border-slate-200 bg-slate-50/70">
          <Button variant="outline" @click="clearFilters">
            {{ t('features.payments.filters.clear', 'Clear') }}
          </Button>
          <Button @click="showFiltersSheet = false">
            {{ t('common.buttons.apply', 'Apply') }}
          </Button>
        </div>
      </div>
    </Sheet>

    <!-- Payment Detail Sheet -->
    <Sheet :open="showPaymentModal" direction="right" @update:open="showPaymentModal = $event">
      <div class="flex flex-col h-full overflow-hidden">
        <!-- Sheet Header -->
        <div class="flex items-center justify-between shrink-0 px-6 py-4 border-b border-zinc-200 bg-zinc-50/80">
          <h3 class="text-lg font-semibold text-zinc-900">{{ t('features.payments.sheet.details', 'Payment Details') }}</h3>
          <Button variant="ghost" size="sm" @click="showPaymentModal = false">
            <XCircle class="w-5 h-5" />
          </Button>
        </div>

        <!-- Sheet Content -->
        <div class="flex-1 overflow-y-auto p-6">
          <!-- Loading State -->
          <div v-if="isLoadingPayment" class="flex flex-col items-center justify-center py-12">
            <Clock class="w-12 h-12 text-zinc-400 mb-4 animate-spin" />
            <p class="text-zinc-600">{{ $t('common.loadingPaymentDetails') }}</p>
          </div>

          <!-- Payment Details -->
          <div v-else-if="selectedPayment" class="divide-y divide-zinc-100">
            <!-- Amount hero -->
            <div class="pb-5">
              <p class="text-2xl font-bold text-zinc-900">
                {{ formatCurrency(selectedPayment.amount, selectedPayment.currency) }}
              </p>
              <div class="flex items-center gap-2 mt-2">
                <span
                  :class="[
                    'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                    getStatusColor(selectedPayment.status),
                  ]"
                >
                  <component :is="getStatusIcon(selectedPayment.status)" class="w-3 h-3 mr-1" />
                  {{ t(`features.payments.states.${selectedPayment.status}`, selectedPayment.status) }}
                </span>
                <span class="text-xs text-zinc-400">{{ selectedPayment.currency }}</span>
              </div>
            </div>

            <!-- Reference -->
            <div class="py-3.5 flex justify-between items-start gap-4">
              <span class="text-xs font-medium text-zinc-500 shrink-0">{{ t('features.payments.reference', 'Reference') }}</span>
              <p class="text-sm text-zinc-900 font-mono text-right break-all">
                {{ selectedPayment.payment_reference || selectedPayment.external_reference || selectedPayment.id }}
              </p>
            </div>

            <!-- Description -->
            <div class="py-3.5 flex justify-between items-start gap-4">
              <span class="text-xs font-medium text-zinc-500 shrink-0">{{ t('features.payments.description', 'Description') }}</span>
              <p class="text-sm text-zinc-900 text-right">{{ formatPaymentDescription(selectedPayment.description) }}</p>
            </div>

            <!-- Method -->
            <div class="py-3.5 flex justify-between items-start gap-4">
              <span class="text-xs font-medium text-zinc-500 shrink-0">{{ t('features.payments.method', 'Method') }}</span>
              <p class="text-sm text-zinc-900 text-right">{{ selectedPayment.payment_method ? formatPaymentMethod(selectedPayment.payment_method) : '—' }}</p>
            </div>

            <!-- Provider -->
            <div class="py-3.5 flex justify-between items-start gap-4">
              <span class="text-xs font-medium text-zinc-500 shrink-0">{{ t('features.payments.provider', 'Provider') }}</span>
              <p class="text-sm text-zinc-900 text-right">{{ selectedPayment.provider ? formatProvider(selectedPayment.provider) : '—' }}</p>
            </div>

            <!-- Payment Type -->
            <div v-if="selectedPayment.payment_type" class="py-3.5 flex justify-between items-start gap-4">
              <span class="text-xs font-medium text-zinc-500 shrink-0">{{ t('features.payments.type', 'Type') }}</span>
              <p class="text-sm text-zinc-900 text-right">{{ formatPaymentType(selectedPayment.payment_type) }}</p>
            </div>

            <!-- Initiated -->
            <div class="py-3.5 flex justify-between items-start gap-4">
              <span class="text-xs font-medium text-zinc-500 shrink-0">{{ t('features.payments.sheet.initiatedAt', 'Initiated') }}</span>
              <DateTimeDisplay :value="selectedPayment.initiated_at || selectedPayment.created_at" class="text-sm text-right" />
            </div>

            <!-- Completed -->
            <div class="py-3.5 flex justify-between items-start gap-4">
              <span class="text-xs font-medium text-zinc-500 shrink-0">{{ t('features.payments.sheet.completedAt', 'Completed') }}</span>
              <DateTimeDisplay :value="selectedPayment.completed_at || selectedPayment.processed_at" class="text-sm text-right" />
            </div>

            <!-- Payer Info -->
            <div v-if="selectedPayment.payer_email" class="py-3.5 flex justify-between items-start gap-4">
              <span class="text-xs font-medium text-zinc-500 shrink-0">{{ t('features.payments.sheet.email', 'Email') }}</span>
              <p class="text-sm text-zinc-900 text-right break-all">{{ selectedPayment.payer_email }}</p>
            </div>
            <div v-if="selectedPayment.payer_phone" class="py-3.5 flex justify-between items-start gap-4">
              <span class="text-xs font-medium text-zinc-500 shrink-0">{{ t('features.payments.sheet.phone', 'Phone') }}</span>
              <p class="text-sm text-zinc-900 text-right">{{ selectedPayment.payer_phone }}</p>
            </div>

            <!-- Transaction ID -->
            <div v-if="selectedPayment.transaction_id" class="py-3.5 flex justify-between items-start gap-4">
              <span class="text-xs font-medium text-zinc-500 shrink-0">{{ t('features.payments.sheet.transactionId', 'Transaction ID') }}</span>
              <p class="text-sm text-zinc-900 font-mono text-right break-all">{{ selectedPayment.transaction_id }}</p>
            </div>

            <!-- Error -->
            <div
              v-if="selectedPayment.error_message || selectedPayment.failure_reason"
              class="py-3.5"
            >
              <p class="text-xs font-medium text-red-600 mb-1">{{ t('features.payments.sheet.errorInfo', 'Error') }}</p>
              <p class="text-sm text-red-700">{{ selectedPayment.error_message || selectedPayment.failure_reason }}</p>
              <p v-if="selectedPayment.error_code" class="text-xs text-red-500 mt-1">
                {{ t('features.payments.sheet.errorCode', 'Code') }}: {{ selectedPayment.error_code }}
              </p>
            </div>

            <!-- Processing Fee -->
            <div v-if="selectedPayment.processing_fee" class="py-3.5 flex justify-between items-start gap-4">
              <span class="text-xs font-medium text-zinc-500 shrink-0">{{ t('features.payments.sheet.processingFee', 'Fee') }}</span>
              <p class="text-sm text-zinc-900 text-right">{{ formatCurrency(selectedPayment.processing_fee, selectedPayment.currency) }}</p>
            </div>

            <!-- Related IDs -->
            <section
              v-if="selectedPayment.invoice_id || selectedPayment.property_id"
              class="rounded-xl border border-zinc-200 bg-white p-4 shadow-sm"
            >
              <h4 class="text-xs font-medium uppercase tracking-wide text-zinc-500 mb-3">{{ t('features.payments.sheet.related', 'Related') }}</h4>
              <div class="grid grid-cols-1 gap-3">
                <div v-if="selectedPayment.invoice_id">
                  <label class="block text-xs font-medium text-zinc-500 mb-0.5">{{ t('features.payments.sheet.invoiceId', 'Invoice ID') }}</label>
                  <p class="text-sm text-zinc-900 font-mono break-all">{{ selectedPayment.invoice_id }}</p>
                </div>
                <div v-if="selectedPayment.property_id">
                  <label class="block text-xs font-medium text-zinc-500 mb-0.5">{{ t('features.payments.sheet.propertyId', 'Property ID') }}</label>
                  <p class="text-sm text-zinc-900 font-mono break-all">{{ selectedPayment.property_id }}</p>
                </div>
              </div>
            </section>
          </div>
        </div>

        <!-- Sheet Footer -->
        <div class="shrink-0 flex justify-end gap-2 px-6 py-4 border-t border-zinc-200 bg-zinc-50/80">
          <Button variant="outline" @click="showPaymentModal = false">{{ t('common.buttons.close', 'Close') }}</Button>
          <Button
            v-if="selectedPayment?.invoice_id"
            @click="router.push(`/documents/${selectedPayment.invoice_id}`); showPaymentModal = false"
          >
            {{ t('features.payments.sheet.viewInvoice', 'View Invoice') }}
          </Button>
        </div>
      </div>
    </Sheet>

    <!-- Record payment wizard (onboarding-style flow for rent & invoice) -->
    <RecordPaymentWizard
      :open="showRecordPaymentWizard"
      @update:open="showRecordPaymentWizard = $event"
      @success="onRecordPaymentSuccess"
    />
  </div>
</template>

