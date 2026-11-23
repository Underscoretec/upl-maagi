<template>
  <div class="p-6">
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">{{ t('invoices.renter.title') }}</h1>
      <p class="mt-1 text-sm text-gray-500">{{ t('invoices.renter.subtitle') }}</p>
    </div>

    <!-- Loading -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="text-center py-12 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
      <p class="text-gray-600 mb-4">{{ error }}</p>
      <button class="btn-outline" @click="load">{{ t('common.retry') }}</button>
    </div>

    <!-- Content -->
    <div v-else>
      <div class="bg-white rounded-lg border overflow-hidden overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200" :aria-label="t('invoices.list.ariaLabel')">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.table.number') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.table.issueDate') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.table.dueDate') }}</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.table.total') }}</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.table.status') }}</th>
              <th v-if="mobileMoneyEnabled" class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                <span class="sr-only">{{ t('actions.payMobileMoney.RENTER_PORTAL') }}</span>
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-if="invoices.length === 0">
              <td :colspan="mobileMoneyEnabled ? 6 : 5">
                <div class="text-center py-16">
                  <DocumentTextIcon class="h-16 w-16 text-gray-300 mx-auto mb-4" aria-hidden="true" />
                  <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('invoices.list.empty') }}</h3>
                  <p class="text-gray-500">{{ t('invoices.list.emptyHint') }}</p>
                </div>
              </td>
            </tr>
            <tr v-for="invoice in invoices" :key="invoice.id" class="hover:bg-gray-50">
              <td class="px-4 py-3 text-sm font-medium text-gray-900 whitespace-nowrap">{{ invoice.invoice_number }}</td>
              <td class="px-4 py-3 text-sm text-gray-600 whitespace-nowrap">{{ formatDate(invoice.issue_date) }}</td>
              <td class="px-4 py-3 text-sm text-gray-600 whitespace-nowrap">{{ formatDate(invoice.due_date) }}</td>
              <td class="px-4 py-3 text-sm font-medium text-gray-900 text-right whitespace-nowrap">
                {{ formatMoney(fromMinorUnits(invoice.total_amount, invoice.currency), invoice.currency) }}
              </td>
              <td class="px-4 py-3 whitespace-nowrap">
                <InvoiceStatusBadge :status="invoice.status" />
              </td>
              <td v-if="mobileMoneyEnabled" class="px-4 py-3 whitespace-nowrap text-right">
                <button
                  v-if="isPayableInvoice(invoice.status)"
                  type="button"
                  class="inline-flex items-center px-3 py-1.5 border border-transparent text-xs font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
                  @click="openMobileMoneyModal(invoice)"
                >
                  <DevicePhoneMobileIcon class="h-4 w-4 mr-1.5" aria-hidden="true" />
                  {{ t('actions.payMobileMoney.RENTER_PORTAL') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div
        v-if="invoices.length > 0 && totalPages > 1"
        class="mt-6 px-6 py-4 border-t border-gray-200 flex items-center justify-between bg-gray-50 rounded-b-lg"
      >
        <span class="text-sm font-medium text-gray-700">
          {{ t('common.pageOf', { current: currentPage, total: totalPages }) }}
        </span>
        <div class="flex items-center space-x-2">
          <button
            :disabled="currentPage === 1"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            @click="goToPage(currentPage - 1)"
          >
            <ChevronLeftIcon class="h-4 w-4" aria-hidden="true" />
          </button>
          <button
            :disabled="currentPage >= totalPages"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
            @click="goToPage(currentPage + 1)"
          >
            <ChevronRightIcon class="h-4 w-4" aria-hidden="true" />
          </button>
        </div>
      </div>
    </div>

    <!-- Pay with mobile money modal -->
    <MobileMoneyPaymentModal
      v-if="payingInvoice"
      :visible="!!payingInvoice"
      :invoice-id="payingInvoice.id"
      :invoice-number="payingInvoice.invoice_number"
      :amount="payingInvoice.total_amount"
      :currency="payingInvoice.currency"
      :providers="mobileMoneyGateways.providers.value"
      @close="closeMobileMoneyModal"
      @initiated="handlePaymentInitiated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  ExclamationTriangleIcon,
  DocumentTextIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  DevicePhoneMobileIcon,
} from '@heroicons/vue/24/outline'
import { financialApi, type InvoiceDTO } from '@/services/financialApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import InvoiceStatusBadge from '@/features/financial/components/InvoiceStatusBadge.vue'
import MobileMoneyPaymentModal from '@/features/renters/components/payment/MobileMoneyPaymentModal.vue'
import { useMobileMoneyGateways } from '@/features/renters/composables/useMobileMoneyGateways'
import type { PaymentResponse } from '@/types/payments'

const { t, locale } = useI18n()
const router = useRouter()

const invoices = ref<InvoiceDTO[]>([])
const isLoading = ref(false)
const error = ref('')
const currentPage = ref(1)
const totalPages = ref(0)
const pageSize = 20

// Statuses for which the invoice still has money outstanding and can be paid.
const PAYABLE_INVOICE_STATUSES = ['sent', 'viewed', 'partial', 'overdue']

function isPayableInvoice(status: string): boolean {
  return PAYABLE_INVOICE_STATUSES.includes(status)
}

function formatDate(iso: string | null | undefined): string {
  return formatCalendarDate(iso, { locale: locale.value })
}

async function load() {
  isLoading.value = true
  error.value = ''
  try {
    // Self-scoped renter-portal endpoint — resolves the renter from the JWT, so
    // no need to fetch the profile id first. GET /invoices (agency) is blocked
    // for renters by the data-access middleware; this is the /me equivalent.
    const page = await financialApi.getMyInvoices(currentPage.value, pageSize)
    invoices.value = page.items
    totalPages.value = page.totalPages
    currentPage.value = page.page
  } catch (err: any) {
    console.error('Failed to load renter invoices', err)
    error.value = err?.message || t('invoices.errors.loadFailed')
    invoices.value = []
  } finally {
    isLoading.value = false
  }
}

function goToPage(page: number) {
  if (page >= 1 && page <= totalPages.value && page !== currentPage.value) {
    currentPage.value = page
    load()
  }
}

// ---------------------------------------------------------------------------
// Pay with mobile money — gated purely on the tenant having >= 1 enabled
// mobile-money provider (no separate feature flag).
// ---------------------------------------------------------------------------
const mobileMoneyGateways = useMobileMoneyGateways()
const mobileMoneyEnabled = computed(() => mobileMoneyGateways.isEnabled.value)
const payingInvoice = ref<InvoiceDTO | null>(null)

function openMobileMoneyModal(invoice: InvoiceDTO) {
  payingInvoice.value = invoice
}

function closeMobileMoneyModal() {
  payingInvoice.value = null
}

function handlePaymentInitiated(payment: PaymentResponse) {
  payingInvoice.value = null
  // No redirect_url (push-model provider) — go to the in-app status/poll page.
  router.push({ name: 'renter-payment-status', params: { id: payment.id } })
}

onMounted(() => {
  load()
  mobileMoneyGateways.load()
})
</script>
