<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-4 py-5 sm:p-6">
      <div class="flex items-center justify-between mb-6">
        <div>
          <h3 class="text-lg font-medium leading-6 text-gray-900">{{ $t('financial.statements.title') }}</h3>
          <p class="mt-1 text-sm text-gray-500">{{ $t('financial.statements.subtitle') }}</p>
        </div>
        <button
          @click="showGenerateModal = true"
          class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
        >
          <svg class="-ml-0.5 mr-1.5 h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
            <path d="M10.75 4.75a.75.75 0 00-1.5 0v4.5h-4.5a.75.75 0 000 1.5h4.5v4.5a.75.75 0 001.5 0v-4.5h4.5a.75.75 0 000-1.5h-4.5v-4.5z" />
          </svg>
          {{ $t('financial.statements.generateStatement') }}
        </button>
      </div>

      <div class="mb-6">
        <div class="flex flex-wrap gap-4">
          <div>
            <label for="month-filter" class="block text-sm font-medium text-gray-700 mb-1">{{ $t('financial.statements.month') }}</label>
            <select
              id="month-filter"
              v-model="filters.month"
              class="block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            >
              <option value="">{{ $t('financial.statements.allMonths') }}</option>
              <option v-for="month in months" :key="month.value" :value="month.value">
                {{ $t(month.label) }}
              </option>
            </select>
          </div>
          
          <div>
            <label for="year-filter" class="block text-sm font-medium text-gray-700 mb-1">{{ $t('financial.statements.year') }}</label>
            <select
              id="year-filter"
              v-model="filters.year"
              class="block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            >
              <option value="">{{ $t('financial.statements.allYears') }}</option>
              <option v-for="year in years" :key="year" :value="year">{{ year }}</option>
            </select>
          </div>
          
          <div>
            <label for="status-filter" class="block text-sm font-medium text-gray-700 mb-1">{{ $t('financial.statements.status') }}</label>
            <select
              id="status-filter"
              v-model="filters.status"
              class="block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-blue-600 sm:text-sm sm:leading-6"
            >
              <option value="">{{ $t('financial.statements.allStatuses') }}</option>
              <option value="DRAFT">{{ $t('financial.statements.draft') }}</option>
              <option value="GENERATED">{{ $t('financial.statements.generated') }}</option>
              <option value="SENT">{{ $t('financial.statements.sent') }}</option>
              <option value="ACKNOWLEDGED">{{ $t('financial.statements.acknowledged') }}</option>
              <option value="DISPUTED">{{ $t('financial.statements.disputed') }}</option>
            </select>
          </div>

          <div class="flex items-end">
            <button
              @click="loadStatements"
              :disabled="loading"
              class="inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50"
            >
              <svg v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-gray-500" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
              </svg>
              {{ $t('financial.statements.refresh') }}
            </button>
          </div>
        </div>
      </div>

      <div v-if="error" class="mb-4 rounded-md bg-red-50 p-4">
        <div class="flex">
          <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
          </svg>
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">{{ $t('financial.statements.error') }}</h3>
            <p class="mt-1 text-sm text-red-700">{{ error }}</p>
          </div>
        </div>
      </div>

      <div v-if="loading && statements.length === 0" class="flex justify-center py-12">
        <div class="text-center">
          <svg class="animate-spin h-8 w-8 text-blue-600 mx-auto mb-2" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
          </svg>
          <p class="text-sm text-gray-500">{{ $t('financial.statements.loadingStatements') }}</p>
        </div>
      </div>

      <div v-else-if="statements.length === 0" class="text-center py-12">
        <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 12h3.75M9 15h3.75M9 18h3.75m3-18v18a2.25 2.25 0 01-2.25 2.25H4.5A2.25 2.25 0 012.25 18V3.75A2.25 2.25 0 014.5 1.5h9.75a.75.75 0 01.53.22L16.06 3.5z" />
        </svg>
        <h3 class="mt-2 text-sm font-semibold text-gray-900">{{ $t('financial.statements.noStatementsFound') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('financial.statements.noStatementsDesc') }}</p>
        <div class="mt-6">
          <button
            @click="showGenerateModal = true"
            class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          >
            <svg class="-ml-0.5 mr-1.5 h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
              <path d="M10.75 4.75a.75.75 0 00-1.5 0v4.5h-4.5a.75.75 0 000 1.5h4.5v4.5a.75.75 0 001.5 0v-4.5h4.5a.75.75 0 000-1.5h-4.5v-4.5z" />
            </svg>
            {{ $t('financial.statements.generateStatement') }}
          </button>
        </div>
      </div>

      <div v-else class="overflow-hidden shadow ring-1 ring-black ring-opacity-5 md:rounded-lg">
        <table class="min-w-full divide-y divide-gray-300">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="py-3.5 pl-4 pr-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500 sm:pl-6">
                {{ $t('financial.statements.statement') }}
              </th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-medium uppercase tracking-wide text-gray-500">
                {{ $t('financial.statements.period') }}
              </th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-medium uppercase tracking-wide text-gray-500">
                {{ $t('financial.statements.owner') }}
              </th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-medium uppercase tracking-wide text-gray-500">
                {{ $t('financial.statements.financialSummary') }}
              </th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-medium uppercase tracking-wide text-gray-500">
                {{ $t('financial.statements.status') }}
              </th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-medium uppercase tracking-wide text-gray-500">
                {{ $t('financial.statements.actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 bg-white">
            <tr v-for="statement in statements" :key="statement.id" class="hover:bg-gray-50">
              <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm sm:pl-6">
                <div class="font-medium text-gray-900">{{ statement.statementNumber }}</div>
                <div class="text-gray-500">{{ formatDate(statement.generatedAt) }}</div>
              </td>
              
              <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-900">
                {{ getMonthName(statement.month) }} {{ statement.year }}
              </td>
              
              <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-900">
                <div class="font-medium">{{ getOwnerName(statement.ownerId) }}</div>
                <div class="text-gray-500">{{ getOwnerPropertiesCount(statement.ownerId) }} {{ $t('financial.statements.properties') }}</div>
              </td>
              
              <td class="px-3 py-4 text-sm">
                <div class="space-y-1">
                  <div class="flex justify-between">
                    <span class="text-gray-600">{{ $t('financial.statements.rent') }}:</span>
                    <span class="font-medium text-green-600">{{ formatMoney(statement.totalRentCollected) }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-600">{{ $t('financial.statements.commission') }}:</span>
                    <span class="text-red-600">-{{ formatMoney(statement.totalCommission) }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-600">{{ $t('financial.statements.expenses') }}:</span>
                    <span class="text-red-600">-{{ formatMoney(statement.totalExpenses) }}</span>
                  </div>
                  <div class="flex justify-between font-semibold border-t pt-1">
                    <span class="text-gray-900">{{ $t('financial.statements.net') }}:</span>
                    <span class="text-gray-900">{{ formatMoney(statement.netAmount) }}</span>
                  </div>
                </div>
              </td>
              
              <td class="whitespace-nowrap px-3 py-4 text-sm">
                <span :class="getStatusBadgeClass(statement.status)">
                  {{ getStatusLabel(statement.status) }}
                </span>
              </td>
              
              <td class="whitespace-nowrap px-3 py-4 text-sm font-medium">
                <div class="flex items-center space-x-2">
                  <button
                    v-if="statement.pdfUrl"
                    @click="downloadPdf(statement)"
                    class="text-blue-600 hover:text-blue-900"
                    title="Download PDF"
                  >
                    <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                    </svg>
                  </button>
                  
                  <button
                    v-if="canResendStatement(statement.status)"
                    @click="resendStatement(statement)"
                    :disabled="processing.includes(statement.id)"
                    class="text-green-600 hover:text-green-900 disabled:opacity-50"
                    title="Resend Statement"
                  >
                    <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 4.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                    </svg>
                  </button>
                  
                  <button
                    @click="viewStatementDetails(statement)"
                    class="text-gray-600 hover:text-gray-900"
                    title="View Details"
                  >
                    <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                    </svg>
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="statements.length > 0" class="mt-6 flex items-center justify-between">
        <div class="text-sm text-gray-700">
          {{ $t('financial.statements.showingStatements', { count: statements.length }) }}
        </div>
        
        <div class="flex items-center space-x-2">
          <button
            class="relative inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          >
            {{ $t('financial.statements.previous') }}
          </button>
          <button
            class="relative ml-3 inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          >
            {{ $t('financial.statements.next') }}
          </button>
        </div>
      </div>
    </div>

    <!-- {{ $t('financial.statements.generateStatement') }} Modal -->
    <GenerateStatementModal
      :isOpen="showGenerateModal"
      @close="showGenerateModal = false"
      @generated="onStatementGenerated"
    />

    <!-- Statement Details Modal -->
    <StatementDetailsModal
      :isOpen="showDetailsModal"
      :statement="selectedStatement"
      @close="showDetailsModal = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import { useOwnerFinancialStore } from '@/stores/ownerFinancial'

const { t } = useI18n()
import { formatMoney } from '@/utils/currency'
import GenerateStatementModal from './GenerateStatementModal.vue'
import StatementDetailsModal from './StatementDetailsModal.vue'
import type { MonthlyStatement, StatementStatus, StatementGenerationResponse } from '@/types/ownerFinancial'

const financialStore = useOwnerFinancialStore()

const loading = ref(false)
const error = ref<string | null>(null)
const processing = ref<string[]>([])
const showGenerateModal = ref(false)
const showDetailsModal = ref(false)
const selectedStatement = ref<MonthlyStatement | null>(null)

const filters = ref({
  month: '',
  year: '',
  status: '' as StatementStatus | ''
})

const statements = computed(() => financialStore.statements)

const months = [
  { value: 1, label: 'months.january' },
  { value: 2, label: 'months.february' },
  { value: 3, label: 'months.march' },
  { value: 4, label: 'months.april' },
  { value: 5, label: 'months.may' },
  { value: 6, label: 'months.june' },
  { value: 7, label: 'months.july' },
  { value: 8, label: 'months.august' },
  { value: 9, label: 'months.september' },
  { value: 10, label: 'months.october' },
  { value: 11, label: 'months.november' },
  { value: 12, label: 'months.december' }
]

const years = computed(() => {
  const currentYear = new Date().getFullYear()
  return Array.from({ length: 5 }, (_, i) => currentYear - i)
})

watch(filters, () => {
  loadStatements()
}, { deep: true })

onMounted(() => {
  loadStatements()
})

const loadStatements = async () => {
  try {
    loading.value = true
    error.value = null
    await financialStore.fetchStatements(filters.value)
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to load statements'
  } finally {
    loading.value = false
  }
}

const getMonthName = (month: number) => {
  const monthData = months.find(m => m.value === month)
  return monthData ? t(monthData.label) : `Month ${month}`
}

const getOwnerName = (ownerId: string) => {
  return 'Jean Dupont'
}

const getOwnerPropertiesCount = (ownerId: string) => {
  return 2
}

const formatDate = (dateString: string) => {
  return formatCalendarDate(dateString)
}

const getStatusLabel = (status: StatementStatus) => {
  const labels: Record<StatementStatus, string> = {
    DRAFT: t('financial.statements.draft'),
    GENERATED: t('financial.statements.generated'),
    SENT: t('financial.statements.sent'),
    ACKNOWLEDGED: t('financial.statements.acknowledged'),
    DISPUTED: t('financial.statements.disputed')
  }
  return labels[status]
}

const getStatusBadgeClass = (status: StatementStatus) => {
  const baseClasses = 'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium'
  
  const statusClasses: Record<StatementStatus, string> = {
    DRAFT: 'bg-gray-100 text-gray-800',
    GENERATED: 'bg-blue-100 text-blue-800',
    SENT: 'bg-green-100 text-green-800',
    ACKNOWLEDGED: 'bg-emerald-100 text-emerald-800',
    DISPUTED: 'bg-red-100 text-red-800'
  }
  
  return `${baseClasses} ${statusClasses[status]}`
}

const canResendStatement = (status: StatementStatus) => {
  return ['GENERATED', 'SENT'].includes(status)
}

const downloadPdf = async (statement: MonthlyStatement) => {
  if (statement.pdfUrl) {
    window.open(statement.pdfUrl, '_blank')
  }
}

const resendStatement = async (statement: MonthlyStatement) => {
  try {
    processing.value.push(statement.id)
    await financialStore.resendStatement(statement.id)
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to resend statement'
  } finally {
    processing.value = processing.value.filter(id => id !== statement.id)
  }
}

const viewStatementDetails = (statement: MonthlyStatement) => {
  selectedStatement.value = statement
  showDetailsModal.value = true
}

const onStatementGenerated = (response: StatementGenerationResponse) => {
  loadStatements()
}
</script>