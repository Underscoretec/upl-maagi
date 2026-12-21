<template>
  <div class="p-6 max-w-5xl mx-auto">
    <!-- Back link -->
    <router-link
      :to="{ name: 'financial-invoices' }"
      class="inline-flex items-center gap-1 text-sm text-gray-500 hover:text-gray-700 mb-4"
    >
      <ArrowLeftIcon class="h-4 w-4" aria-hidden="true" />
      {{ t('invoices.detail.backToList') }}
    </router-link>

    <!-- Loading -->
    <div v-if="isLoading" class="text-center py-16">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="text-center py-16 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
      <p class="text-gray-600 mb-4">{{ error }}</p>
      <button class="btn-outline" @click="loadInvoice">{{ t('common.retry') }}</button>
    </div>

    <!-- Content -->
    <div v-else-if="invoice">
      <!-- Header -->
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between mb-6">
        <div>
          <div class="flex items-center gap-3">
            <h1 class="text-2xl font-bold text-gray-900">{{ t('invoices.detail.title', { number: invoice.invoice_number }) }}</h1>
            <InvoiceStatusBadge :status="invoice.status" />
          </div>
          <p class="mt-1 text-sm text-gray-500">{{ invoice.title }}</p>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <!-- Preview dropdown: the avis d'échéance (renter statement) today; a
               dedicated invoice document is a future option (disabled for now). -->
          <div class="relative">
            <button
              type="button"
              class="btn-outline inline-flex items-center gap-1.5"
              :disabled="previewLoading"
              @click="showPreviewMenu = !showPreviewMenu"
            >
              <EyeIcon class="h-4 w-4" aria-hidden="true" />
              {{ t('invoices.actions.preview') }}
              <ChevronDownIcon class="h-3.5 w-3.5" aria-hidden="true" />
            </button>
            <template v-if="showPreviewMenu">
              <div class="fixed inset-0 z-10" @click="showPreviewMenu = false" />
              <div class="absolute right-0 z-20 mt-1 w-64 rounded-md border border-gray-200 bg-white py-1 shadow-lg">
                <button
                  type="button"
                  class="flex w-full flex-col items-start px-4 py-2 text-left text-sm hover:bg-gray-50"
                  @click="selectPreviewAvis"
                >
                  <span class="font-medium text-gray-900">{{ t('invoices.actions.previewAvis') }}</span>
                  <span class="text-xs text-gray-500">{{ t('invoices.actions.previewAvisHint') }}</span>
                </button>
                <button
                  type="button"
                  class="flex w-full cursor-not-allowed flex-col items-start px-4 py-2 text-left text-sm opacity-50"
                  disabled
                  :title="t('invoices.actions.previewInvoiceSoon')"
                >
                  <span class="font-medium text-gray-900">{{ t('invoices.actions.previewInvoice') }}</span>
                  <span class="text-xs text-gray-500">{{ t('invoices.actions.previewInvoiceSoon') }}</span>
                </button>
              </div>
            </template>
          </div>

          <PermissionGuard requires-permission="financial:update">
            <button
              v-if="invoice.status !== 'cancelled'"
              type="button"
              class="btn-outline inline-flex items-center gap-1.5"
              @click="showSendDialog = true"
            >
              <PaperAirplaneIcon class="h-4 w-4" aria-hidden="true" />
              {{ t('invoices.actions.send') }}
            </button>
          </PermissionGuard>

          <PermissionGuard requires-permission="financial:update">
            <button
              v-if="!['paid', 'cancelled', 'refunded'].includes(invoice.status)"
              type="button"
              class="btn-outline inline-flex items-center gap-1.5"
              @click="showMarkPaidDialog = true"
            >
              <CheckCircleIcon class="h-4 w-4" aria-hidden="true" />
              {{ t('invoices.actions.markPaid') }}
            </button>
          </PermissionGuard>

          <PermissionGuard requires-permission="financial:update">
            <button
              v-if="!['cancelled', 'paid', 'refunded'].includes(invoice.status)"
              type="button"
              class="inline-flex items-center gap-1.5 px-3 py-2 text-sm font-medium rounded-md border border-red-300 text-red-700 hover:bg-red-50"
              @click="showCancelDialog = true"
            >
              <NoSymbolIcon class="h-4 w-4" aria-hidden="true" />
              {{ t('invoices.actions.cancel') }}
            </button>
          </PermissionGuard>
        </div>
      </div>

      <!-- Action feedback -->
      <div v-if="actionMessage" class="mb-4 rounded-md bg-green-50 border border-green-200 px-4 py-3 text-sm text-green-800">
        {{ actionMessage }}
      </div>
      <div v-if="actionError" class="mb-4 rounded-md bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-800">
        {{ actionError }}
      </div>

      <!-- Summary card -->
      <div class="bg-white rounded-lg border p-6 mb-6">
        <dl class="grid grid-cols-1 gap-4 sm:grid-cols-2 md:grid-cols-3">
          <div>
            <dt class="text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.client') }}</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ titledName(invoice.client_name, invoice.client_salutation, t) }}</dd>
          </div>
          <div v-if="invoice.client_email">
            <dt class="text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.clientEmail') }}</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ invoice.client_email }}</dd>
          </div>
          <div>
            <dt class="text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.issueDate') }}</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ formatDate(invoice.issue_date) }}</dd>
          </div>
          <div>
            <dt class="text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.dueDate') }}</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ formatDate(invoice.due_date) }}</dd>
          </div>
          <div v-if="invoice.sent_date">
            <dt class="text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.sentDate') }}</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ formatDate(invoice.sent_date) }}</dd>
          </div>
          <div v-if="invoice.paid_date">
            <dt class="text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.paidDate') }}</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ formatDate(invoice.paid_date) }}</dd>
          </div>
          <div v-if="externalId">
            <dt class="text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.externalId') }}</dt>
            <dd class="mt-1 text-sm text-gray-900 font-mono">{{ externalId }}</dd>
          </div>
        </dl>
      </div>

      <!-- The official rent notice issued for this invoice's period -->
      <RentNoticeCard :invoice-id="invoice.id" @open-pdf="showPdf" />

      <!-- Line items -->
      <div class="bg-white rounded-lg border overflow-hidden mb-6">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-sm font-semibold text-gray-900">{{ t('invoices.detail.lineItems') }}</h2>
        </div>
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.itemDescription') }}</th>
              <th class="px-4 py-2 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.itemQuantity') }}</th>
              <th class="px-4 py-2 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.itemUnitPrice') }}</th>
              <th v-if="showTaxLine" class="px-4 py-2 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.itemTaxRate') }}</th>
              <th class="px-4 py-2 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.itemTotal') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            <tr v-if="!invoice.items || invoice.items.length === 0">
              <td :colspan="showTaxLine ? 5 : 4" class="px-4 py-6 text-center text-sm text-gray-500">{{ t('invoices.detail.noItems') }}</td>
            </tr>
            <tr v-for="item in invoice.items" :key="item.id">
              <td class="px-4 py-2 text-sm text-gray-900">{{ item.description }}</td>
              <td class="px-4 py-2 text-sm text-gray-600 text-right">{{ item.quantity }}</td>
              <td class="px-4 py-2 text-sm text-gray-600 text-right whitespace-nowrap">{{ money(item.unit_price) }}</td>
              <td v-if="showTaxLine" class="px-4 py-2 text-sm text-gray-600 text-right">{{ item.tax_rate ? `${item.tax_rate}%` : '-' }}</td>
              <td class="px-4 py-2 text-sm font-medium text-gray-900 text-right whitespace-nowrap">{{ money(item.total_price) }}</td>
            </tr>
          </tbody>
        </table>

        <!-- Totals -->
        <div class="border-t border-gray-200 bg-gray-50 px-6 py-4">
          <div class="ml-auto max-w-xs space-y-1">
            <div class="flex justify-between text-sm text-gray-600">
              <span>{{ t('invoices.detail.subtotal') }}</span>
              <span>{{ money(invoice.subtotal_amount) }}</span>
            </div>
            <div v-if="showTaxLine" class="flex justify-between text-sm text-gray-600">
              <span>{{ t('invoices.detail.tax') }} <template v-if="invoice.tax_rate">({{ invoice.tax_rate }}%)</template></span>
              <span>{{ money(invoice.tax_amount) }}</span>
            </div>
            <div class="flex justify-between text-base font-semibold text-gray-900 pt-1 border-t border-gray-200">
              <span>{{ t('invoices.detail.total') }}</span>
              <span>{{ money(invoice.total_amount) }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Payments applied (allocations) -->
      <div class="bg-white rounded-lg border overflow-hidden mb-6">
        <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
          <h2 class="text-sm font-semibold text-gray-900">{{ t('invoices.detail.payments') }}</h2>
          <span class="text-xs text-gray-500">{{ t('invoices.detail.paymentsCount', { count: allocations.length }) }}</span>
        </div>
        <table v-if="allocations.length" class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.paymentDate') }}</th>
              <th class="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.paymentMethod') }}</th>
              <th class="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.paymentReference') }}</th>
              <th class="px-4 py-2 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">{{ t('invoices.detail.paymentAmount') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100">
            <tr v-for="a in allocations" :key="a.id">
              <td class="px-4 py-2 text-sm text-gray-900 whitespace-nowrap">{{ formatDate(a.applied_at) }}</td>
              <td class="px-4 py-2 text-sm text-gray-600">{{ a.method ? t(`invoices.method.${a.method}`, a.method) : '-' }}</td>
              <td class="px-4 py-2 text-sm text-gray-600">{{ a.receipt_ref || '-' }}</td>
              <td class="px-4 py-2 text-sm font-medium text-gray-900 text-right whitespace-nowrap">{{ formatMoney(fromMinorUnits(a.amount, a.currency), a.currency) }}</td>
            </tr>
          </tbody>
        </table>
        <div v-else class="px-6 py-6 text-center text-sm text-gray-500">{{ t('invoices.detail.noPayments') }}</div>

        <!-- Paid / balance summary -->
        <div class="border-t border-gray-200 bg-gray-50 px-6 py-4">
          <div class="ml-auto max-w-xs space-y-1">
            <div class="flex justify-between text-sm text-gray-600">
              <span>{{ t('invoices.detail.amountPaid') }}</span>
              <span>{{ money(totalPaid) }}</span>
            </div>
            <div class="flex justify-between text-base font-semibold pt-1 border-t border-gray-200" :class="balance > 0 ? 'text-red-700' : 'text-gray-900'">
              <span>{{ t('invoices.detail.balanceDue') }}</span>
              <span>{{ money(balance) }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Notes / terms -->
      <div v-if="invoice.notes || invoice.terms" class="bg-white rounded-lg border p-6 grid grid-cols-1 sm:grid-cols-2 gap-6">
        <div v-if="invoice.notes">
          <h3 class="text-xs font-medium text-gray-500 uppercase tracking-wider mb-1">{{ t('invoices.detail.notes') }}</h3>
          <p class="text-sm text-gray-700 whitespace-pre-line">{{ invoice.notes }}</p>
        </div>
        <div v-if="invoice.terms">
          <h3 class="text-xs font-medium text-gray-500 uppercase tracking-wider mb-1">{{ t('invoices.detail.terms') }}</h3>
          <p class="text-sm text-gray-700 whitespace-pre-line">{{ invoice.terms }}</p>
        </div>
      </div>
    </div>

    <!-- Preview Modal -->
    <div
      v-if="showPreview && previewUrl"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="closePreview"
    >
      <div class="bg-white rounded-lg w-full max-w-4xl h-[85vh] flex flex-col">
        <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-medium text-gray-900">{{ t('invoices.dialogs.previewTitle') }}</h3>
          <button class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100" @click="closePreview">
            <XMarkIcon class="h-5 w-5" />
          </button>
        </div>
        <div class="flex-1 overflow-hidden">
          <iframe :src="previewUrl" class="w-full h-full border-0" />
        </div>
      </div>
    </div>

    <!-- Send Dialog -->
    <div
      v-if="showSendDialog"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="showSendDialog = false"
    >
      <div class="bg-white rounded-lg max-w-md w-full p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('invoices.dialogs.sendTitle') }}</h3>
        <div class="space-y-3">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('invoices.dialogs.sendRecipient') }}</label>
            <input
              v-model="sendForm.recipientEmail"
              type="email"
              class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('invoices.dialogs.sendMessage') }}</label>
            <textarea
              v-model="sendForm.message"
              rows="3"
              class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>
        </div>
        <div class="mt-6 flex justify-end gap-3">
          <button class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50" @click="showSendDialog = false">
            {{ t('common.cancel') }}
          </button>
          <button
            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 border border-transparent rounded-md hover:bg-primary-700 disabled:opacity-50"
            :disabled="sendLoading || !sendForm.recipientEmail"
            @click="submitSend"
          >
            {{ sendLoading ? t('common.loading') : t('invoices.dialogs.sendConfirm') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Mark Paid Dialog -->
    <div
      v-if="showMarkPaidDialog"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="showMarkPaidDialog = false"
    >
      <div class="bg-white rounded-lg max-w-md w-full p-6">
        <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('invoices.dialogs.markPaidTitle') }}</h3>
        <div class="space-y-3">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('invoices.dialogs.markPaidMethod') }}</label>
            <select
              v-model="markPaidForm.paymentMethod"
              class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
            >
              <option v-for="m in paymentMethods" :key="m" :value="m">{{ t(`invoices.paymentMethod.${m}`) }}</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('invoices.dialogs.markPaidReference') }}</label>
            <input
              v-model="markPaidForm.reference"
              type="text"
              class="w-full rounded-md border-gray-300 text-sm shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
          </div>
        </div>
        <div class="mt-6 flex justify-end gap-3">
          <button class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50" @click="showMarkPaidDialog = false">
            {{ t('common.cancel') }}
          </button>
          <button
            class="px-4 py-2 text-sm font-medium text-white bg-primary-600 border border-transparent rounded-md hover:bg-primary-700 disabled:opacity-50"
            :disabled="markPaidLoading"
            @click="submitMarkPaid"
          >
            {{ markPaidLoading ? t('common.loading') : t('invoices.dialogs.markPaidConfirm') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Cancel Dialog -->
    <div
      v-if="showCancelDialog"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="showCancelDialog = false"
    >
      <div class="bg-white rounded-lg max-w-md w-full p-6">
        <div class="flex items-start gap-4">
          <div class="flex-shrink-0 w-10 h-10 rounded-full bg-red-100 flex items-center justify-center">
            <ExclamationTriangleIcon class="h-5 w-5 text-red-600" />
          </div>
          <div class="flex-1">
            <h3 class="text-lg font-medium text-gray-900">{{ t('invoices.dialogs.cancelTitle') }}</h3>
            <p class="mt-2 text-sm text-gray-500">{{ t('invoices.dialogs.cancelConfirm') }}</p>
          </div>
        </div>
        <div class="mt-6 flex justify-end gap-3">
          <button class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50" @click="showCancelDialog = false">
            {{ t('common.cancel') }}
          </button>
          <button
            class="px-4 py-2 text-sm font-medium text-white bg-red-600 border border-transparent rounded-md hover:bg-red-700 disabled:opacity-50"
            :disabled="cancelLoading"
            @click="submitCancel"
          >
            {{ cancelLoading ? t('common.loading') : t('invoices.dialogs.cancelConfirmButton') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onBeforeUnmount, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useRoute } from 'vue-router'
import {
  ArrowLeftIcon,
  ExclamationTriangleIcon,
  EyeIcon,
  ChevronDownIcon,
  PaperAirplaneIcon,
  CheckCircleIcon,
  NoSymbolIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'
import { financialApi, type InvoiceDTO } from '@/services/financialApi'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import PermissionGuard from '@/components/adaptive/PermissionGuard.vue'
import InvoiceStatusBadge from '../components/InvoiceStatusBadge.vue'
import RentNoticeCard from '../components/RentNoticeCard.vue'

const { t, locale } = useI18n()
const route = useRoute()

const invoiceId = computed(() => route.params.id as string)

const invoice = ref<InvoiceDTO | null>(null)
const isLoading = ref(false)
const error = ref('')

const actionMessage = ref('')
const actionError = ref('')

function money(amountMinor: number): string {
  if (!invoice.value) return '-'
  return formatMoney(fromMinorUnits(amountMinor, invoice.value.currency), invoice.value.currency)
}

function formatDate(iso: string | null | undefined): string {
  return formatCalendarDate(iso, { locale: locale.value })
}

/** Best-effort lookup of an external/legacy identifier inside invoice.metadata. */
const externalId = computed<string | undefined>(() => {
  const metadata = invoice.value?.metadata
  if (!metadata || typeof metadata !== 'object') return undefined
  for (const key of Object.keys(metadata)) {
    if (/legacy|external/i.test(key)) {
      const value = (metadata as Record<string, unknown>)[key]
      if (value !== null && value !== undefined && value !== '') return String(value)
    }
  }
  return undefined
})

/**
 * Whether to render the Tax row + Tax-Rate column (#499). Prefer the backend's
 * computed show_tax_line; fall back to the automatic rule (any tax amount/rate)
 * for older responses. Jurisdictions with no invoice tax (e.g. Côte d'Ivoire)
 * resolve to false, so no "Tax 0" line is shown.
 */
const showTaxLine = computed(() => {
  const flag = invoice.value?.show_tax_line
  if (typeof flag === 'boolean') return flag
  return (invoice.value?.tax_amount ?? 0) !== 0 || (invoice.value?.tax_rate ?? 0) !== 0
})

/** Payment allocations settling this invoice (empty until the detail loads). */
const allocations = computed(() => invoice.value?.allocations ?? [])
/**
 * Amount paid (minor units). Prefer the invoice's authoritative stored
 * paid_amount (= SUM of allocations incl. credit settlements and admin
 * mark-paid); fall back to summing the allocation list for older responses that
 * don't carry it. Using the stored value fixes "0 paid / full balance" shown for
 * credit- or admin-settled invoices whose "Payments applied" list was cash-only.
 */
const totalPaid = computed(() => {
  const stored = invoice.value?.paid_amount
  if (typeof stored === 'number') return stored
  return allocations.value.reduce((sum, a) => sum + (a.amount || 0), 0)
})
/** Outstanding = stored outstanding_amount when present, else total minus paid (minor units); clamped at 0. */
const balance = computed(() => {
  const stored = invoice.value?.outstanding_amount
  if (typeof stored === 'number') return Math.max(0, stored)
  return Math.max(0, (invoice.value?.total_amount ?? 0) - totalPaid.value)
})

async function loadInvoice() {
  isLoading.value = true
  error.value = ''
  try {
    invoice.value = await financialApi.getInvoice(invoiceId.value)
  } catch (err: any) {
    console.error('Failed to load invoice', err)
    error.value = err?.message || t('invoices.errors.loadDetailFailed')
    invoice.value = null
  } finally {
    isLoading.value = false
  }
}

function showActionResult(success: boolean, message: string) {
  actionMessage.value = success ? message : ''
  actionError.value = success ? '' : message
  setTimeout(() => {
    actionMessage.value = ''
    actionError.value = ''
  }, 6000)
}

// ---- Preview ----
const showPreview = ref(false)
const showPreviewMenu = ref(false)
const previewLoading = ref(false)
const previewUrl = ref<string | null>(null)

function selectPreviewAvis() {
  showPreviewMenu.value = false
  openPreview()
}

async function openPreview() {
  previewLoading.value = true
  try {
    const blob = await financialApi.previewInvoice(invoiceId.value)
    if (previewUrl.value) URL.revokeObjectURL(previewUrl.value)
    previewUrl.value = URL.createObjectURL(blob)
    showPreview.value = true
  } catch (err: any) {
    showActionResult(false, err?.message || t('invoices.errors.previewFailed'))
  } finally {
    previewLoading.value = false
  }
}

/** Shows a PDF (the issued rent notice) in the preview modal. */
function showPdf(pdf: Blob) {
  if (previewUrl.value) URL.revokeObjectURL(previewUrl.value)
  previewUrl.value = URL.createObjectURL(pdf)
  showPreview.value = true
}

function closePreview() {
  showPreview.value = false
  if (previewUrl.value) {
    URL.revokeObjectURL(previewUrl.value)
    previewUrl.value = null
  }
}

onBeforeUnmount(() => {
  if (previewUrl.value) URL.revokeObjectURL(previewUrl.value)
})

// ---- Send ----
const showSendDialog = ref(false)
const sendLoading = ref(false)
const sendForm = ref({ recipientEmail: '', message: '' })

async function submitSend() {
  if (!invoice.value) return
  sendLoading.value = true
  try {
    invoice.value = await financialApi.sendInvoiceEmail(invoiceId.value, sendForm.value.recipientEmail, sendForm.value.message || undefined)
    showSendDialog.value = false
    showActionResult(true, t('invoices.dialogs.sendSuccess'))
  } catch (err: any) {
    showActionResult(false, err?.message || t('invoices.errors.sendFailed'))
  } finally {
    sendLoading.value = false
  }
}

// ---- Mark Paid ----
const paymentMethods = ['bank_transfer', 'cash', 'check', 'mobile_money', 'card', 'other']
const showMarkPaidDialog = ref(false)
const markPaidLoading = ref(false)
const markPaidForm = ref({ paymentMethod: 'bank_transfer', reference: '' })

async function submitMarkPaid() {
  if (!invoice.value) return
  markPaidLoading.value = true
  try {
    invoice.value = await financialApi.markInvoicePaid(invoiceId.value, markPaidForm.value.paymentMethod, markPaidForm.value.reference || undefined)
    showMarkPaidDialog.value = false
    showActionResult(true, t('invoices.dialogs.markPaidSuccess'))
  } catch (err: any) {
    showActionResult(false, err?.message || t('invoices.errors.markPaidFailed'))
  } finally {
    markPaidLoading.value = false
  }
}

// ---- Cancel ----
const showCancelDialog = ref(false)
const cancelLoading = ref(false)

async function submitCancel() {
  if (!invoice.value) return
  cancelLoading.value = true
  try {
    invoice.value = await financialApi.cancelInvoice(invoiceId.value)
    showCancelDialog.value = false
    showActionResult(true, t('invoices.dialogs.cancelSuccess'))
  } catch (err: any) {
    showActionResult(false, err?.message || t('invoices.errors.cancelFailed'))
  } finally {
    cancelLoading.value = false
  }
}

onMounted(async () => {
  await loadInvoice()
  if (invoice.value?.client_email) {
    sendForm.value.recipientEmail = invoice.value.client_email
  }
})
</script>
