<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Breadcrumb -->
    <nav class="bg-white border-b border-gray-200 px-6 py-3">
      <ol class="flex items-center space-x-2 text-sm">
        <li>
          <router-link :to="{ name: 'expenses-list' }" class="text-gray-500 hover:text-gray-700">
            {{ t('expenses.list.title') }}
          </router-link>
        </li>
        <li class="text-gray-400">/</li>
        <li class="text-gray-900 font-medium truncate">
          {{ expense?.description ?? t('common.loading') }}
        </li>
      </ol>
    </nav>

    <!-- Loading -->
    <div v-if="store.isLoading && !expense" class="flex justify-center py-16" aria-live="polite">
      <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
    </div>

    <!-- Error -->
    <div v-else-if="store.error && !expense" class="max-w-3xl mx-auto px-6 py-12">
      <div class="bg-red-50 border border-red-200 rounded-lg p-6 text-center" role="alert">
        <p class="text-red-700">{{ store.error }}</p>
        <router-link :to="{ name: 'expenses-list' }" class="mt-4 inline-block text-sm text-red-600 underline">
          {{ t('common.backToList') }}
        </router-link>
      </div>
    </div>

    <!-- Content -->
    <div v-else-if="expense" class="max-w-3xl mx-auto px-6 py-6 space-y-6">
      <!-- Header card -->
      <div class="bg-white rounded-lg border border-gray-200 p-5">
        <div class="flex items-start justify-between gap-4 flex-wrap">
          <div>
            <h1 class="text-xl font-bold text-gray-900">{{ expense.description }}</h1>
            <p class="text-sm text-gray-500 mt-1">
              {{ t(`expenses.category.${expense.category}`) }}
              <template v-if="expense.vendor_name">
                &mdash; {{ expense.vendor_name }}
              </template>
            </p>
          </div>
          <ExpenseStatusBadge :status="expense.status" />
        </div>

        <dl class="mt-4 grid grid-cols-2 sm:grid-cols-3 gap-4 text-sm">
          <div>
            <dt class="text-gray-500">{{ t('expenses.detail.amount') }}</dt>
            <dd class="font-semibold text-gray-900 text-lg">
              {{ formatMoney(expense.amount.amount_major, expense.amount.currency) }}
            </dd>
          </div>
          <div>
            <dt class="text-gray-500">{{ t('expenses.detail.bearer') }}</dt>
            <dd class="text-gray-800">{{ t(`expenses.bearer.${expense.bearer_type}`) }}</dd>
          </div>
          <div>
            <dt class="text-gray-500">{{ t('expenses.detail.incurredDate') }}</dt>
            <dd class="text-gray-800">{{ formatDate(expense.incurred_date) }}</dd>
          </div>
          <div v-if="expense.due_date">
            <dt class="text-gray-500">{{ t('expenses.detail.dueDate') }}</dt>
            <dd class="text-gray-800">{{ formatDate(expense.due_date) }}</dd>
          </div>
          <div v-if="expense.paid_date">
            <dt class="text-gray-500">{{ t('expenses.detail.paidDate') }}</dt>
            <dd class="text-gray-800">{{ formatDate(expense.paid_date) }}</dd>
          </div>
          <div v-if="expense.reference">
            <dt class="text-gray-500">{{ t('expenses.detail.reference') }}</dt>
            <dd class="text-gray-800">{{ expense.reference }}</dd>
          </div>
          <div v-if="expense.property_id">
            <dt class="text-gray-500">{{ t('expenses.detail.property') }}</dt>
            <dd class="text-gray-800">
              <router-link
                :to="{ name: 'properties-detail', params: { id: expense.property_id } }"
                class="text-primary-600 hover:text-primary-700 hover:underline"
              >
                {{ propertyName || expense.property_id }}
              </router-link>
            </dd>
          </div>
          <div v-if="expense.unit_id">
            <dt class="text-gray-500">{{ t('expenses.detail.unit') }}</dt>
            <dd class="text-gray-800">{{ unitName || expense.unit_id }}</dd>
          </div>
        </dl>

        <!-- How it was paid -->
        <dl
          v-if="hasPaymentInfo"
          class="mt-4 grid grid-cols-2 sm:grid-cols-3 gap-4 border-t border-gray-100 pt-4 text-sm"
          data-testid="expense-payment-info"
        >
          <div v-if="expense.purpose">
            <dt class="text-gray-500">{{ t('expenses.payment.purpose') }}</dt>
            <dd class="text-gray-800">{{ t(`expenses.purpose.${expense.purpose}`) }}</dd>
          </div>
          <div v-if="expense.funded_by">
            <dt class="text-gray-500">{{ t('expenses.payment.fundedBy') }}</dt>
            <dd class="text-gray-800">{{ t(`expenses.fundedBy.${expense.funded_by}`) }}</dd>
          </div>
          <div v-if="expense.channel">
            <dt class="text-gray-500">{{ t('expenses.payment.channelLabel') }}</dt>
            <dd class="text-gray-800">
              {{ channelLabel(expense.channel) }}<template v-if="expense.channel_detail"> &mdash; {{ expense.channel_detail }}</template>
            </dd>
          </div>
          <div v-if="expense.payment_reference">
            <dt class="text-gray-500">{{ t('expenses.payment.paymentReference') }}</dt>
            <dd class="text-gray-800">{{ expense.payment_reference }}</dd>
          </div>
          <div v-if="expense.recipient_type">
            <dt class="text-gray-500">{{ t('expenses.payment.recipient') }}</dt>
            <dd class="text-gray-800">
              {{ t(`expenses.recipientType.${expense.recipient_type}`) }}<template v-if="expense.recipient_name"> &mdash; {{ expense.recipient_name }}</template>
            </dd>
          </div>
        </dl>

        <!-- Action buttons -->
        <div class="mt-5 border-t border-gray-100 pt-4" aria-live="polite">
          <ExpenseApprovalActions
            :expense="expense"
            :busy="store.isSaving"
            @submit="handleSubmit"
            @edit="router.push({ name: 'expenses-detail', params: { id: expense!.id } })"
            @approve="handleApprove"
            @reject="showRejectDialog = true"
            @mark-paid="showPaidDialog = true"
            @void="showVoidDialog = true"
            @delete="handleDelete"
          />
        </div>
      </div>

      <!-- Receipts -->
      <div class="bg-white rounded-lg border border-gray-200 p-5">
        <h2 class="text-base font-semibold text-gray-900 mb-3">{{ t('expenses.receipts.title') }}</h2>
        <ReceiptThumbnailGrid
          :file-ids="expense.receipts"
          :can-remove="permissions.canEdit.value"
          @remove="handleRemoveReceipt"
        />
        <div v-if="permissions.canEdit.value" class="mt-4">
          <ReceiptDropzone @file-uploaded="handleFileUploaded" />
        </div>
      </div>

      <!-- Timeline -->
      <div class="bg-white rounded-lg border border-gray-200 p-5">
        <h2 class="text-base font-semibold text-gray-900 mb-3">{{ t('expenses.timeline.title') }}</h2>
        <ExpenseTimeline :expense="expense" />
      </div>
    </div>

    <!-- Reject dialog -->
    <div
      v-if="showRejectDialog"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/40"
      role="dialog"
      :aria-label="t('expenses.dialogs.rejectTitle')"
      aria-modal="true"
    >
      <div class="bg-white rounded-lg shadow-xl p-6 max-w-sm w-full mx-4">
        <h3 class="text-base font-semibold text-gray-900 mb-3">{{ t('expenses.dialogs.rejectTitle') }}</h3>
        <label for="reject-reason" class="block text-sm text-gray-700 mb-1">
          {{ t('expenses.dialogs.rejectReason') }}
          <span class="text-red-500">*</span>
        </label>
        <textarea
          id="reject-reason"
          v-model="rejectReason"
          rows="3"
          class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
        />
        <div class="mt-4 flex justify-end gap-2">
          <button class="btn-secondary text-sm" @click="showRejectDialog = false">
            {{ t('common.cancel') }}
          </button>
          <button
            :disabled="rejectReason.trim().length < 5"
            class="px-3 py-1.5 bg-red-600 text-white rounded-md text-sm disabled:opacity-50"
            @click="handleReject"
          >
            {{ t('expenses.actions.reject') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Mark Paid dialog -->
    <div
      v-if="showPaidDialog"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/40"
      role="dialog"
      :aria-label="t('expenses.dialogs.paidTitle')"
      aria-modal="true"
    >
      <div class="bg-white rounded-lg shadow-xl p-6 max-w-sm w-full mx-4">
        <h3 class="text-base font-semibold text-gray-900 mb-3">{{ t('expenses.dialogs.paidTitle') }}</h3>
        <label for="paid-at" class="block text-sm text-gray-700 mb-1">
          {{ t('expenses.dialogs.paidAt') }}
          <span class="text-red-500">*</span>
        </label>
        <input
          id="paid-at"
          v-model="paidAt"
          type="date"
          class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
        />
        <div class="mt-3 space-y-3">
          <div>
            <label for="paid-channel" class="block text-sm text-gray-700 mb-1">{{ t('expenses.payment.channel') }}</label>
            <select
              id="paid-channel"
              v-model="paidChannel"
              class="block w-full rounded-md border border-gray-300 text-sm py-2 pl-2 pr-8 focus:outline-none focus:ring-2 focus:ring-primary-500"
              data-testid="paid-channel"
            >
              <option value="">{{ t('expenses.payment.channelNone') }}</option>
              <option v-for="m in channelOptions" :key="m.value" :value="m.value">{{ m.label }}</option>
            </select>
          </div>
          <div>
            <label for="paid-channel-detail" class="block text-sm text-gray-700 mb-1">{{ t('expenses.payment.channelDetail') }}</label>
            <input
              id="paid-channel-detail"
              v-model="paidChannelDetail"
              type="text"
              maxlength="200"
              :placeholder="t('expenses.payment.channelDetailPlaceholder')"
              class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
            />
          </div>
          <div>
            <label for="paid-reference" class="block text-sm text-gray-700 mb-1">{{ t('expenses.payment.paymentReference') }}</label>
            <input
              id="paid-reference"
              v-model="paidReference"
              type="text"
              maxlength="200"
              class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
            />
          </div>
        </div>
        <p v-if="paidError" class="mt-3 text-sm text-red-600" role="alert">{{ paidError }}</p>
        <div class="mt-4 flex justify-end gap-2">
          <button class="btn-secondary text-sm" @click="showPaidDialog = false">
            {{ t('common.cancel') }}
          </button>
          <button
            :disabled="!paidAt"
            class="px-3 py-1.5 bg-blue-600 text-white rounded-md text-sm disabled:opacity-50"
            @click="handleMarkPaid"
          >
            {{ t('expenses.actions.markPaid') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Void dialog -->
    <div
      v-if="showVoidDialog"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/40"
      role="dialog"
      :aria-label="t('expenses.dialogs.voidTitle')"
      aria-modal="true"
    >
      <div class="bg-white rounded-lg shadow-xl p-6 max-w-sm w-full mx-4">
        <h3 class="text-base font-semibold text-gray-900 mb-3">{{ t('expenses.dialogs.voidTitle') }}</h3>
        <label for="void-reason" class="block text-sm text-gray-700 mb-1">
          {{ t('expenses.dialogs.voidReason') }}
          <span class="text-red-500">*</span>
        </label>
        <textarea
          id="void-reason"
          v-model="voidReason"
          rows="3"
          class="block w-full rounded-md border border-gray-300 text-sm px-3 py-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
        />
        <div class="mt-4 flex justify-end gap-2">
          <button class="btn-secondary text-sm" @click="showVoidDialog = false">
            {{ t('common.cancel') }}
          </button>
          <button
            :disabled="voidReason.trim().length < 5"
            class="px-3 py-1.5 bg-gray-700 text-white rounded-md text-sm disabled:opacity-50"
            @click="handleVoid"
          >
            {{ t('expenses.actions.void') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useExpensesStore } from '../stores/expensesStore'
import { useExpensePermissions } from '../composables/useExpensePermissions'
import ExpenseStatusBadge from '../components/ExpenseStatusBadge.vue'
import ExpenseApprovalActions from '../components/ExpenseApprovalActions.vue'
import ExpenseTimeline from '../components/ExpenseTimeline.vue'
import ReceiptDropzone from '../components/ReceiptDropzone.vue'
import ReceiptThumbnailGrid from '../components/ReceiptThumbnailGrid.vue'
import { usePaymentMethodsStore } from '@/stores/paymentMethods'
import { statementLineErrorMessage } from '../utils/statementLine'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { apiClient, handleApiResponse } from '@/services/apiClient'

const route = useRoute()
const router = useRouter()
const { t, locale } = useI18n()
const store = useExpensesStore()

const expense = computed(() => store.currentExpense)
const permissions = useExpensePermissions(expense)

// Property/unit resolution
const propertyName = ref('')
const unitName = ref('')

// Dialog state
const showRejectDialog = ref(false)
const showPaidDialog = ref(false)
const showVoidDialog = ref(false)
const rejectReason = ref('')
const paidAt = ref(new Date().toISOString().split('T')[0])
const voidReason = ref('')
const paidChannel = ref('')
const paidChannelDetail = ref('')
const paidReference = ref('')
const paidError = ref('')

const paymentMethodsStore = usePaymentMethodsStore()
const channelOptions = computed(() => paymentMethodsStore.options(locale.value.startsWith('fr') ? 'fr' : 'en'))

/** Human label for a payment-method code (falls back to the code). */
function channelLabel(code: string): string {
  return channelOptions.value.find((m) => m.value === code)?.label ?? code
}

const hasPaymentInfo = computed(() => {
  const e = expense.value
  return !!e && !!(e.purpose || e.funded_by || e.channel || e.payment_reference || e.recipient_type)
})

onMounted(async () => {
  paymentMethodsStore.load().catch(() => { /* optional; falls back to the raw code */ })
  const id = route.params.id as string
  await store.fetchOne(id)
  // Resolve property and unit names from IDs
  if (expense.value?.property_id) {
    try {
      const res = await apiClient.get(`/properties/${expense.value.property_id}`)
      const data = handleApiResponse(res)
      // The response may wrap the property under a 'property' key or return it directly
      const prop = data?.property ?? data
      propertyName.value = prop?.title || prop?.name || prop?.property_code || ''
    } catch { /* non-critical */ }
  }
  if (expense.value?.unit_id) {
    try {
      const res = await apiClient.get(`/units/${expense.value.unit_id}`)
      const data = handleApiResponse(res)
      const unit = data?.unit ?? data
      unitName.value = unit?.unit_number || unit?.name || unit?.unit_code || ''
    } catch { /* non-critical */ }
  }
})

function formatDate(iso: string | null | undefined): string {
  return formatCalendarDate(iso, { locale: locale.value })
}

// formatMoney is imported from the shared utility — see the import block above.

async function handleSubmit() {
  if (!expense.value) return
  await store.submit(expense.value.id)
}

async function handleApprove() {
  if (!expense.value) return
  await store.approve(expense.value.id)
}

async function handleReject() {
  if (!expense.value) return
  await store.reject(expense.value.id, rejectReason.value)
  showRejectDialog.value = false
  rejectReason.value = ''
}

async function handleMarkPaid() {
  if (!expense.value || !paidAt.value) return
  paidError.value = ''
  const details: { channel?: string; channel_detail?: string; payment_reference?: string } = {}
  if (paidChannel.value) details.channel = paidChannel.value
  if (paidChannelDetail.value.trim()) details.channel_detail = paidChannelDetail.value.trim()
  if (paidReference.value.trim()) details.payment_reference = paidReference.value.trim()
  try {
    await store.markPaid(expense.value.id, `${paidAt.value}T00:00:00Z`, details)
  } catch (err: unknown) {
    paidError.value = statementLineErrorMessage(err, t) ?? store.error ?? t('expenses.errors.generic')
    return
  }
  showPaidDialog.value = false
  paidChannel.value = ''
  paidChannelDetail.value = ''
  paidReference.value = ''
}

async function handleVoid() {
  if (!expense.value) return
  await store.voidExpense(expense.value.id, voidReason.value)
  showVoidDialog.value = false
  voidReason.value = ''
}

async function handleDelete() {
  if (!expense.value) return
  await store.remove(expense.value.id)
  router.push({ name: 'expenses-list' })
}

async function handleFileUploaded(fileId: string) {
  if (!expense.value) return
  await store.attachReceipt(expense.value.id, fileId)
}

async function handleRemoveReceipt(fileId: string) {
  if (!expense.value) return
  await store.removeReceipt(expense.value.id, fileId)
}
</script>
