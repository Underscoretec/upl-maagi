<template>
  <div
    v-if="isOpen && statement"
    class="fixed inset-0 z-50 overflow-y-auto"
    aria-labelledby="modal-title"
    role="dialog"
    aria-modal="true"
  >
    <div class="flex min-h-screen items-end justify-center px-4 pb-20 pt-4 text-center sm:block sm:p-0">
      <div
        class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity"
        aria-hidden="true"
        @click="closeModal"
      ></div>
      
      <span class="hidden sm:inline-block sm:h-screen sm:align-middle" aria-hidden="true">&#8203;</span>
      
      <div class="inline-block w-full max-w-4xl transform overflow-hidden rounded-lg bg-white px-4 pb-4 pt-5 text-left align-bottom shadow-xl transition-all sm:my-8 sm:p-6 sm:align-middle">
        <div class="flex items-center justify-between mb-6">
          <div>
            <h3 id="modal-title" class="text-lg font-semibold leading-6 text-gray-900">
              Statement Details: {{ statement.statementNumber }}
            </h3>
            <div class="mt-1 flex items-center space-x-4 text-sm text-gray-500">
              <span>{{ getMonthName(statement.month) }} {{ statement.year }}</span>
              <span>•</span>
              <span>Generated {{ formatTimestampLocal(statement.generatedAt) }}</span>
              <span>•</span>
              <span :class="getStatusBadgeClass(statement.status)">
                {{ getStatusLabel(statement.status) }}
              </span>
            </div>
          </div>
          
          <div class="flex items-center space-x-2">
            <button
              v-if="statement.pdfUrl"
              @click="downloadPdf"
              class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
            >
              <svg class="-ml-0.5 mr-1.5 h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
              </svg>
              Download PDF
            </button>
            
            <button
              @click="closeModal"
              class="rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50"
            >
              Close
            </button>
          </div>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <!-- Financial Summary -->
          <div class="lg:col-span-1">
            <div class="bg-gray-50 rounded-lg p-4">
              <h4 class="font-medium text-gray-900 mb-4">Financial Summary</h4>
              
              <div class="space-y-3">
                <div class="flex justify-between items-center">
                  <span class="text-sm text-gray-600">Total Rent Collected</span>
                  <span class="font-medium text-green-600">{{ formatMoney(statement.totalRentCollected) }}</span>
                </div>
                
                <div class="flex justify-between items-center">
                  <span class="text-sm text-gray-600">Management Commission</span>
                  <span class="font-medium text-red-600">-{{ formatMoney(statement.totalCommission) }}</span>
                </div>
                
                <div class="flex justify-between items-center">
                  <span class="text-sm text-gray-600">Property Expenses</span>
                  <span class="font-medium text-red-600">-{{ formatMoney(statement.totalExpenses) }}</span>
                </div>
                
                <hr class="border-gray-300">
                
                <div class="flex justify-between items-center">
                  <span class="font-medium text-gray-900">Net Amount</span>
                  <span class="font-semibold text-lg text-gray-900">{{ formatMoney(statement.netAmount) }}</span>
                </div>
              </div>

              <div class="mt-6 pt-4 border-t border-gray-200">
                <h5 class="font-medium text-gray-900 mb-2">Payment Information</h5>
                <div class="space-y-2 text-sm">
                  <div v-if="statement.paymentScheduleId">
                    <span class="text-gray-600">Schedule ID:</span>
                    <span class="ml-1 font-mono">{{ statement.paymentScheduleId }}</span>
                  </div>
                  <div v-if="statement.paymentProcessedAt">
                    <span class="text-gray-600">Processed:</span>
                    <span class="ml-1">{{ formatTimestampLocal(statement.paymentProcessedAt) }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Detailed Breakdown -->
          <div class="lg:col-span-2 space-y-6">
            <!-- Rent Details -->
            <div>
              <h4 class="font-medium text-gray-900 mb-4">Rent Collection Details</h4>
              <div class="bg-white ring-1 ring-gray-300 rounded-lg overflow-hidden">
                <table class="min-w-full">
                  <thead class="bg-gray-50">
                    <tr>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Property</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Tenant</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Monthly Rent</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Collected</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Status</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-200">
                    <tr v-for="rent in statement.rentDetails" :key="rent.id" class="hover:bg-gray-50">
                      <td class="px-4 py-3">
                        <div class="text-sm font-medium text-gray-900">{{ rent.propertyAddress }}</div>
                      </td>
                      <td class="px-4 py-3">
                        <div class="text-sm text-gray-900">{{ titledName(rent.tenantName, rent.tenantSalutation, t) }}</div>
                      </td>
                      <td class="px-4 py-3 text-sm text-gray-900">
                        {{ formatMoney(rent.monthlyRent) }}
                      </td>
                      <td class="px-4 py-3 text-sm text-gray-900">
                        <div>{{ formatMoney(rent.amountCollected) }}</div>
                        <div v-if="rent.collectionDate" class="text-xs text-gray-500">
                          {{ formatDate(rent.collectionDate) }}
                        </div>
                      </td>
                      <td class="px-4 py-3">
                        <span :class="getRentStatusBadgeClass(rent.status)">
                          {{ getRentStatusLabel(rent.status) }}
                        </span>
                        <div v-if="rent.daysLate && rent.daysLate > 0" class="text-xs text-red-600 mt-1">
                          {{ rent.daysLate }} days late
                        </div>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- Expense Details -->
            <div v-if="statement.expenseDetails.length > 0">
              <h4 class="font-medium text-gray-900 mb-4">Property Expenses</h4>
              <div class="bg-white ring-1 ring-gray-300 rounded-lg overflow-hidden">
                <table class="min-w-full">
                  <thead class="bg-gray-50">
                    <tr>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Description</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Category</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Date</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Amount</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Vendor</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-200">
                    <tr v-for="expense in statement.expenseDetails" :key="expense.id" class="hover:bg-gray-50">
                      <td class="px-4 py-3">
                        <div class="text-sm font-medium text-gray-900">{{ expense.description }}</div>
                        <div v-if="expense.notes" class="text-xs text-gray-500 mt-1">{{ expense.notes }}</div>
                      </td>
                      <td class="px-4 py-3 text-sm text-gray-900">
                        {{ getExpenseCategoryLabel(expense.category) }}
                      </td>
                      <td class="px-4 py-3 text-sm text-gray-900">
                        {{ formatDate(expense.expenseDate) }}
                      </td>
                      <td class="px-4 py-3 text-sm text-gray-900">
                        {{ formatMoney(expense.amount) }}
                      </td>
                      <td class="px-4 py-3 text-sm text-gray-900">
                        {{ expense.vendorName || '-' }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- Commission Details -->
            <div v-if="statement.commissionDetails.length > 0">
              <h4 class="font-medium text-gray-900 mb-4">Commission Breakdown</h4>
              <div class="bg-white ring-1 ring-gray-300 rounded-lg overflow-hidden">
                <table class="min-w-full">
                  <thead class="bg-gray-50">
                    <tr>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Type</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Rate</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Amount</th>
                      <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Description</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-200">
                    <tr v-for="commission in statement.commissionDetails" :key="commission.type + commission.rate" class="hover:bg-gray-50">
                      <td class="px-4 py-3 text-sm text-gray-900">
                        {{ commission.type === 'PERCENTAGE' ? 'Percentage' : 'Fixed' }}
                      </td>
                      <td class="px-4 py-3 text-sm text-gray-900">
                        {{ commission.type === 'PERCENTAGE' ? `${commission.rate}%` : formatMoney({ amount: commission.rate, currency: getDefaultCurrency() }) }}
                      </td>
                      <td class="px-4 py-3 text-sm text-gray-900">
                        {{ formatMoney(commission.amount!) }}
                      </td>
                      <td class="px-4 py-3 text-sm text-gray-900">
                        {{ commission.description || '-' }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- Status Timeline -->
            <div>
              <h4 class="font-medium text-gray-900 mb-4">Status Timeline</h4>
              <div class="bg-gray-50 rounded-lg p-4">
                <div class="space-y-3">
                  <div class="flex items-center space-x-3">
                    <div class="flex-shrink-0">
                      <div class="h-2 w-2 bg-blue-600 rounded-full"></div>
                    </div>
                    <div class="text-sm">
                      <span class="font-medium text-gray-900">Generated</span>
                      <span class="text-gray-500 ml-2">{{ formatTimestampLocal(statement.generatedAt) }}</span>
                    </div>
                  </div>

                  <div v-if="statement.sentAt" class="flex items-center space-x-3">
                    <div class="flex-shrink-0">
                      <div class="h-2 w-2 bg-green-600 rounded-full"></div>
                    </div>
                    <div class="text-sm">
                      <span class="font-medium text-gray-900">Sent to Owner</span>
                      <span class="text-gray-500 ml-2">{{ formatTimestampLocal(statement.sentAt) }}</span>
                    </div>
                  </div>

                  <div v-if="statement.acknowledgedAt" class="flex items-center space-x-3">
                    <div class="flex-shrink-0">
                      <div class="h-2 w-2 bg-emerald-600 rounded-full"></div>
                    </div>
                    <div class="text-sm">
                      <span class="font-medium text-gray-900">Acknowledged by Owner</span>
                      <span class="text-gray-500 ml-2">{{ formatTimestampLocal(statement.acknowledgedAt) }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { formatMoney, getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate, formatTimestamp } from '@/utils/date'
import type { 
  MonthlyStatement, 
  StatementStatus, 
  RentCollectionStatus,
  ExpenseCategory 
} from '@/types/ownerFinancial'

interface Props {
  isOpen: boolean
  statement: MonthlyStatement | null
}

interface Emits {
  (e: 'close'): void
}

defineProps<Props>()
const emit = defineEmits<Emits>()

const { locale, t } = useI18n()

const months = [
  { value: 1, label: 'January' },
  { value: 2, label: 'February' },
  { value: 3, label: 'March' },
  { value: 4, label: 'April' },
  { value: 5, label: 'May' },
  { value: 6, label: 'June' },
  { value: 7, label: 'July' },
  { value: 8, label: 'August' },
  { value: 9, label: 'September' },
  { value: 10, label: 'October' },
  { value: 11, label: 'November' },
  { value: 12, label: 'December' }
]

const getMonthName = (month: number) => {
  return months.find(m => m.value === month)?.label || `Month ${month}`
}

// Calendar dates (rent collection, expense dates — stored as date-only in UTC)
const formatDate = (dateString: string | null | undefined) => {
  return formatCalendarDate(dateString, { locale: locale.value })
}

// Real instants (generated_at, sent_at, etc. — shown in viewer's local time)
const formatTimestampLocal = (dateString: string | null | undefined) => {
  return formatTimestamp(dateString, { locale: locale.value })
}

const getStatusLabel = (status: StatementStatus) => {
  const labels: Record<StatementStatus, string> = {
    DRAFT: 'Draft',
    GENERATED: 'Generated',
    SENT: 'Sent',
    ACKNOWLEDGED: 'Acknowledged',
    DISPUTED: 'Disputed'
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

const getRentStatusLabel = (status: RentCollectionStatus) => {
  const labels: Record<RentCollectionStatus, string> = {
    COLLECTED: 'Collected',
    PARTIAL: 'Partial',
    PENDING: 'Pending',
    OVERDUE: 'Overdue',
    WAIVED: 'Waived'
  }
  return labels[status]
}

const getRentStatusBadgeClass = (status: RentCollectionStatus) => {
  const baseClasses = 'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium'
  
  const statusClasses: Record<RentCollectionStatus, string> = {
    COLLECTED: 'bg-green-100 text-green-800',
    PARTIAL: 'bg-yellow-100 text-yellow-800',
    PENDING: 'bg-blue-100 text-blue-800',
    OVERDUE: 'bg-red-100 text-red-800',
    WAIVED: 'bg-gray-100 text-gray-800'
  }
  
  return `${baseClasses} ${statusClasses[status]}`
}

const getExpenseCategoryLabel = (category: ExpenseCategory) => {
  const labels: Record<ExpenseCategory, string> = {
    MAINTENANCE: 'Maintenance',
    REPAIRS: 'Repairs',
    MANAGEMENT_FEES: 'Management Fees',
    LEGAL_FEES: 'Legal Fees',
    INSURANCE: 'Insurance',
    PROPERTY_TAXES: 'Property Taxes',
    UTILITIES: 'Utilities',
    SECURITY: 'Security',
    CLEANING: 'Cleaning',
    ADVERTISING: 'Advertising',
    OTHER: 'Other'
  }
  return labels[category]
}

const downloadPdf = () => {
  // Implementation would open PDF in new tab or download
  console.log('Downloading PDF...')
}

const closeModal = () => {
  emit('close')
}
</script>