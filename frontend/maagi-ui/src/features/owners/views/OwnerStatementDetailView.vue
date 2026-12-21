<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              :to="{ name: 'owner-statements', params: { id: ownerId } }"
              class="text-gray-400 hover:text-gray-600"
            >
              <ArrowLeftIcon class="h-6 w-6" />
            </router-link>
            <div>
              <h1 class="text-3xl font-bold text-gray-900">
                {{ statement ? statement.statement_number : t('owner.financial.statementDetails') }}
              </h1>
              <p class="mt-2 text-gray-600">
                {{ statement ? formatPeriod(statement) : '' }}
              </p>
            </div>
          </div>

          <!-- Action Buttons -->
          <div v-if="statement" class="flex space-x-3">
            <button
              v-if="['issued', 'finalized', 'sent'].includes((statement.status as string))"
              @click="downloadStatement"
              class="btn-secondary"
              data-testid="download-statement-button"
            >
              <ArrowDownTrayIcon class="h-5 w-5 mr-2" />
              {{ t('common.download') }}
            </button>
            <button
              v-if="statement.status === 'finalized' || statement.status === 'sent'"
              @click="showSendDialog = true"
              class="btn-primary"
              data-testid="send-statement-button"
            >
              <PaperAirplaneIcon class="h-5 w-5 mr-2" />
              {{ t('owner.financial.send') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center items-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="card p-6">
        <div class="text-center py-12">
          <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('common.error') }}</h3>
          <p class="mt-2 text-gray-500">{{ error }}</p>
          <div class="mt-6">
            <button @click="loadStatement" class="btn-primary">
              {{ t('common.retry') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Statement Not Found -->
      <div v-else-if="!statement" class="card p-6">
        <div class="text-center py-12">
          <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('owner.financial.statementNotFound') }}</h3>
          <p class="mt-2 text-gray-500">{{ t('owner.financial.statementNotFoundMessage') }}</p>
          <div class="mt-6">
            <router-link :to="{ name: 'owner-statements', params: { id: ownerId } }" class="btn-primary">
              {{ t('owner.financial.backToStatements') }}
            </router-link>
          </div>
        </div>
      </div>

      <!-- Statement Details -->
      <div v-else class="space-y-6">
        <!-- Summary Card -->
        <div class="card p-6">
          <div class="flex items-center justify-between mb-6">
            <h2 class="text-xl font-semibold text-gray-900">
              {{ t('owner.financial.summary') }}
            </h2>
            <span :class="getStatusClass(statement.status)">
              {{ formatStatus(statement.status) }}
            </span>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ t('owner.financial.grossRentalIncome') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-gray-900">
                {{ formatMoney(statement.gross_rental_income) }}
              </dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ t('owner.financial.totalExpenses') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-red-600">
                {{ formatMoney(statement.total_expenses) }}
              </dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ t('owner.financial.totalCommission') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-orange-600">
                {{ formatMoney(statement.total_commission) }}
              </dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ t('owner.financial.netAmount') }}</dt>
              <dd class="mt-1 text-2xl font-semibold text-green-600">
                {{ formatMoney(statement.net_amount) }}
              </dd>
            </div>
          </div>

          <div class="mt-6 grid grid-cols-1 md:grid-cols-3 gap-4 pt-6 border-t border-gray-200">
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ t('owner.financial.statementType') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ t(`owner.financial.${statement.statement_type}`) }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-gray-500">{{ t('owner.financial.generatedAt') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ formatDateTimestamp(statement.generated_at) }}</dd>
            </div>
            <div v-if="statement.sent_at">
              <dt class="text-sm font-medium text-gray-500">{{ t('owner.financial.sentAt') }}</dt>
              <dd class="mt-1 text-sm text-gray-900">{{ formatDateTimestamp(statement.sent_at) }}</dd>
            </div>
          </div>
        </div>

        <!-- Rental Income Section -->
        <div class="card p-6">
          <h3 class="text-lg font-semibold text-gray-900 mb-4">
            {{ t('owner.financial.rentalIncome') }}
          </h3>

          <div v-if="statement.rental_incomes && statement.rental_incomes.length > 0" class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.property') }}
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.renter') }}
                  </th>
                  <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.monthlyRent') }}
                  </th>
                  <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.rentReceived') }}
                  </th>
                  <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.commission') }}
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr v-for="income in statement.rental_incomes" :key="income.id">
                  <td class="px-4 py-3 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">{{ income.property_address }}</div>
                    <div v-if="income.property_reference" class="text-xs text-gray-500">{{ income.property_reference }}</div>
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap">
                    <div class="text-sm text-gray-900">{{ titledName(income.renter_name ?? income.tenant_name, income.renter_salutation, t) || '-' }}</div>
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap text-right text-sm text-gray-900">
                    {{ formatMoney(income.monthly_rent) }}
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap text-right text-sm font-semibold text-gray-900">
                    {{ formatMoney(income.rent_received) }}
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap text-right text-sm text-orange-600">
                    {{ formatMoney(income.commission_amount) }}
                    <span class="text-xs text-gray-500">({{ income.commission_rate }}%)</span>
                  </td>
                </tr>
              </tbody>
              <tfoot class="bg-gray-50">
                <tr>
                  <td colspan="3" class="px-4 py-3 text-right text-sm font-semibold text-gray-900">
                    {{ t('owner.financial.totalRentalIncome') }}
                  </td>
                  <td class="px-4 py-3 text-right text-sm font-bold text-gray-900">
                    {{ formatMoney(statement.gross_rental_income) }}
                  </td>
                  <td class="px-4 py-3 text-right text-sm font-bold text-orange-600">
                    {{ formatMoney(statement.total_commission) }}
                  </td>
                </tr>
              </tfoot>
            </table>
          </div>
          <div v-else class="text-center py-8 text-gray-500">
            {{ t('owner.financial.noRentalIncome') }}
          </div>
        </div>

        <!-- Expenses Section -->
        <div class="card p-6">
          <h3 class="text-lg font-semibold text-gray-900 mb-4">
            {{ t('owner.financial.expenses') }}
          </h3>

          <div v-if="statement.expenses && statement.expenses.length > 0" class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.category') }}
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.description') }}
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.property') }}
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.date') }}
                  </th>
                  <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.amount') }}
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr v-for="expense in statement.expenses" :key="expense.id">
                  <td class="px-4 py-3 whitespace-nowrap">
                    <span class="inline-flex px-2 py-1 text-xs font-semibold rounded-full bg-blue-100 text-blue-800">
                      {{ expense.category }}
                    </span>
                  </td>
                  <td class="px-4 py-3">
                    <div class="text-sm text-gray-900">{{ expense.description }}</div>
                    <div v-if="expense.vendor_name" class="text-xs text-gray-500">{{ expense.vendor_name }}</div>
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap text-sm text-gray-900">
                    {{ expense.property_address || '-' }}
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap text-sm text-gray-500">
                    {{ formatDate(expense.expense_date) }}
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap text-right text-sm font-semibold text-red-600">
                    {{ formatMoney(expense.amount) }}
                  </td>
                </tr>
              </tbody>
              <tfoot class="bg-gray-50">
                <tr>
                  <td colspan="4" class="px-4 py-3 text-right text-sm font-semibold text-gray-900">
                    {{ t('owner.financial.totalExpenses') }}
                  </td>
                  <td class="px-4 py-3 text-right text-sm font-bold text-red-600">
                    {{ formatMoney(statement.total_expenses) }}
                  </td>
                </tr>
              </tfoot>
            </table>
          </div>
          <div v-else class="text-center py-8 text-gray-500">
            {{ t('owner.financial.noExpenses') }}
          </div>
        </div>

        <!-- Adjustments Section -->
        <div v-if="statement.adjustments && statement.adjustments.length > 0" class="card p-6">
          <h3 class="text-lg font-semibold text-gray-900 mb-4">
            {{ t('owner.financial.adjustments') }}
          </h3>

          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200">
              <thead class="bg-gray-50">
                <tr>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.type') }}
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.description') }}
                  </th>
                  <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.reason') }}
                  </th>
                  <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    {{ t('owner.financial.amount') }}
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr v-for="adjustment in statement.adjustments" :key="adjustment.id">
                  <td class="px-4 py-3 whitespace-nowrap">
                    <span :class="adjustment.is_credit ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'" class="inline-flex px-2 py-1 text-xs font-semibold rounded-full">
                      {{ adjustment.is_credit ? t('owner.financial.credit') : t('owner.financial.debit') }}
                    </span>
                  </td>
                  <td class="px-4 py-3 text-sm text-gray-900">
                    {{ adjustment.description }}
                  </td>
                  <td class="px-4 py-3 text-sm text-gray-500">
                    {{ adjustment.reason }}
                  </td>
                  <td class="px-4 py-3 whitespace-nowrap text-right text-sm font-semibold" :class="adjustment.is_credit ? 'text-green-600' : 'text-red-600'">
                    {{ adjustment.is_credit ? '+' : '-' }}{{ formatMoney(adjustment.amount) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Final Calculation -->
        <div class="card p-6 bg-gradient-to-r from-primary-50 to-primary-100">
          <div class="space-y-3">
            <div class="flex justify-between items-center text-gray-700">
              <span>{{ t('owner.financial.grossRentalIncome') }}</span>
              <span class="font-semibold">{{ formatMoney(statement.gross_rental_income) }}</span>
            </div>
            <div class="flex justify-between items-center text-red-600">
              <span>{{ t('owner.financial.totalExpenses') }}</span>
              <span class="font-semibold">-{{ formatMoney(statement.total_expenses) }}</span>
            </div>
            <div class="flex justify-between items-center text-orange-600">
              <span>{{ t('owner.financial.totalCommission') }}</span>
              <span class="font-semibold">-{{ formatMoney(statement.total_commission) }}</span>
            </div>
            <div v-if="statement.total_tax_withheld && statement.total_tax_withheld.amount > 0" class="flex justify-between items-center text-purple-600">
              <span>{{ t('owner.financial.taxWithheld') }}</span>
              <span class="font-semibold">-{{ formatMoney(statement.total_tax_withheld) }}</span>
            </div>
            <div class="pt-3 border-t-2 border-primary-300 flex justify-between items-center text-xl font-bold text-gray-900">
              <span>{{ t('owner.financial.netAmount') }}</span>
              <span class="text-green-600">{{ formatMoney(statement.net_amount) }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Send Statement Dialog -->
    <div
      v-if="showSendDialog"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="showSendDialog = false"
    >
      <div class="bg-white rounded-lg shadow-xl max-w-md w-full p-6" @click.stop>
        <h3 class="text-lg font-medium text-gray-900 mb-4">
          {{ t('owner.financial.sendStatement') }}
        </h3>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ t('owner.financial.deliveryMethod') }}
            </label>
            <select
              v-model="sendMethod"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
            >
              <option value="email">{{ t('owner.financial.sendByEmail') }}</option>
              <option value="whatsapp">{{ t('owner.financial.sendByWhatsApp') }}</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ t('owner.financial.format') }}
            </label>
            <select
              v-model="sendFormat"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
            >
              <option value="pdf">PDF</option>
              <option value="html">HTML</option>
            </select>
          </div>
        </div>
        <div class="mt-6 flex justify-end space-x-3">
          <button
            @click="showSendDialog = false"
            class="px-4 py-2 text-gray-700 hover:text-gray-900 font-medium"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            @click="handleSendStatement"
            :disabled="sendingInProgress"
            class="px-4 py-2 bg-primary-600 text-white rounded-md hover:bg-primary-700 disabled:opacity-50 font-medium"
          >
            {{ sendingInProgress ? t('common.sending') : t('common.send') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import {
  ArrowLeftIcon,
  ArrowDownTrayIcon,
  PaperAirplaneIcon,
  DocumentTextIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { ownerFinancialService } from '@/services/ownerFinancialService'
import { apiClient } from '@/services/apiClient'
import { loadPreparedDocument } from '@/utils/preparedDocument'
import type { MonthlyStatement } from '@/types/ownerFinancial'
import type { Money } from '@/types/payments'
import { subscribe, connect, type UnsubscribeFunction } from '@/services/websocket.service'
import { useToast } from '@/composables/useToast'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate, formatTimestamp } from '@/utils/date'

const route = useRoute()
const { t, locale } = useI18n()

// Props
const ownerId = computed(() => route.params.ownerId as string)
const statementId = computed(() => route.params.statementId as string)

// State
const statement = ref<MonthlyStatement | null>(null)
const loading = ref(false)
const error = ref<string>('')
const showSendDialog = ref(false)
const sendMethod = ref<'email' | 'whatsapp' | 'sms'>('email')
const sendFormat = ref<'pdf' | 'html'>('pdf')
const sendingInProgress = ref(false)

// Methods
// formatMoney imported from @/utils/currency

// generated_at, sent_at are real instants — shown in viewer's local time
const formatDateTimestamp = (dateString: string | undefined): string => {
  return formatTimestamp(dateString, { locale: locale.value })
}

// expense.expense_date is a calendar date stored as date-only UTC
const formatDate = (dateString: string | undefined): string => {
  return formatCalendarDate(dateString, { locale: locale.value })
}

const formatPeriod = (stmt: any): string => {
  const period = stmt.period
  if (period?.start_date && period?.end_date) {
    const start = formatCalendarDate(period.start_date, { locale: locale.value })
    const end = formatCalendarDate(period.end_date, { locale: locale.value })
    if (start !== '-' && end !== '-') {
      return `${start} - ${end}`
    }
  }
  if (period?.month && period?.year) {
    const date = new Date(period.year, period.month - 1)
    return formatCalendarDate(date, {
      locale: locale.value,
      format: { month: 'long', year: 'numeric', day: undefined },
    })
  }
  return '-'
}

const statusLabels: Record<string, string> = {
  draft: 'Draft',
  issued: 'Issued',
  sent: 'Sent',
  viewed: 'Viewed',
  paid: 'Paid',
  disputed: 'Disputed',
  cancelled: 'Cancelled',
  finalized: 'Finalized',
}

const formatStatus = (status: string): string => {
  return statusLabels[status] || status
}

const getStatusClass = (status: string): string => {
  const baseClasses = 'inline-flex px-3 py-1 text-sm font-semibold rounded-full'
  const statusColor = ownerFinancialService.getStatusColor(status)

  switch (statusColor) {
    case 'green':
      return `${baseClasses} bg-green-100 text-green-800`
    case 'blue':
      return `${baseClasses} bg-blue-100 text-blue-800`
    case 'yellow':
      return `${baseClasses} bg-yellow-100 text-yellow-800`
    default:
      return `${baseClasses} bg-gray-100 text-gray-800`
  }
}

const loadStatement = async () => {
  loading.value = true
  error.value = ''

  try {
    statement.value = await ownerFinancialService.getStatement(ownerId.value, statementId.value)
  } catch (err: any) {
    error.value = err.message || t('owner.financial.loadStatementFailed')
  } finally {
    loading.value = false
  }
}

const downloadStatement = async () => {
  if (!statement.value) return
  try {
    const url = `/owners/${ownerId.value}/statements/${statement.value.id}/pdf`
    const response = await loadPreparedDocument(() => apiClient.get(url, { responseType: 'blob' }))
    const blobUrl = URL.createObjectURL(response.data)
    const a = document.createElement('a')
    a.href = blobUrl
    a.download = `${statement.value.statement_number || statement.value.id}.pdf`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(blobUrl)
  } catch (err: any) {
    error.value = err?.message || t('common.error')
  }
}

const handleSendStatement = async () => {
  if (!statement.value) return

  sendingInProgress.value = true

  try {
    await ownerFinancialService.sendStatement(
      ownerId.value,
      statement.value.id,
      {
        delivery_method: sendMethod.value,
        format: sendFormat.value
      }
    )

    showSendDialog.value = false
    loadStatement() // Refresh to get updated status
  } catch (err: any) {
    error.value = err.message || t('owner.financial.sendStatementFailed')
  } finally {
    sendingInProgress.value = false
  }
}

// WebSocket: Real-time PDF notification
const toast = useToast()
let unsubscribeWs: UnsubscribeFunction | null = null

onMounted(() => {
  loadStatement()

  // Subscribe to document.generated events for real-time PDF readiness
  connect()
  unsubscribeWs = subscribe<{
    related_entity?: string
    download_url?: string
    document_type?: string
    document_number?: string
  }>('document.generated', (_topic, data) => {
    // Only handle this specific statement
    if (data.related_entity !== `owner_statement:${statementId.value}`) return

    // Update the statement's document_path directly so download button appears
    if (statement.value && data.download_url) {
      statement.value = { ...statement.value, document_path: data.download_url }
    }
    toast.success(t('owner.financial.pdfReady'))
  })
})

onUnmounted(() => {
  unsubscribeWs?.()
})
</script>
