<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <router-link
              :to="{ name: 'owners-detail', params: { id: ownerId } }"
              class="text-gray-400 hover:text-gray-600"
            >
              <ArrowLeftIcon class="h-6 w-6" />
            </router-link>
            <div>
              <h1 class="text-3xl font-bold text-gray-900">
                {{ t('owner.financial.statements') }}
              </h1>
              <p class="mt-2 text-gray-600">
                {{ t('owner.financial.statementsSubtitle') }}
              </p>
            </div>
          </div>

          <!-- Action Buttons -->
          <div class="flex space-x-3">
            <button
              @click="showStatementGenerator = true"
              class="btn-primary"
              data-testid="generate-statement-button"
            >
              <PlusIcon class="h-5 w-5 mr-2" />
              {{ t('owner.financial.generateStatement') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Filters -->
      <div class="card p-6 mb-6">
        <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ t('owner.financial.statementType') }}
            </label>
            <select
              v-model="filters.statement_type"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
            >
              <option value="">{{ t('common.all') }}</option>
              <option value="monthly">{{ t('owner.financial.monthly') }}</option>
              <option value="quarterly">{{ t('owner.financial.quarterly') }}</option>
              <option value="annual">{{ t('owner.financial.annual') }}</option>
            </select>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ t('common.status') }}
            </label>
            <select
              v-model="filters.payment_status"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
            >
              <option value="">{{ t('common.all') }}</option>
              <option value="draft">{{ t('owner.financial.draft') }}</option>
              <option value="finalized">{{ t('owner.financial.finalized') }}</option>
              <option value="sent">{{ t('owner.financial.sent') }}</option>
              <option value="paid">{{ t('owner.financial.paid') }}</option>
            </select>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ t('owner.financial.startDate') }}
            </label>
            <input
              v-model="filters.period_start"
              type="date"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ t('owner.financial.endDate') }}
            </label>
            <input
              v-model="filters.period_end"
              type="date"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
            />
          </div>
        </div>

        <div class="flex items-center justify-between mt-4">
          <button
            @click="resetFilters"
            class="text-sm text-gray-600 hover:text-gray-900"
          >
            {{ t('common.resetFilters') }}
          </button>
          <span class="text-sm text-gray-600">
            {{ t('common.showing') }} {{ statements.length }} {{ t('common.of') }} {{ totalStatements }} {{ t('owner.financial.statements') }}
          </span>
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
            <button @click="loadStatements" class="btn-primary">
              {{ t('common.retry') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="statements.length === 0" class="card p-6">
        <div class="text-center py-12">
          <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('owner.financial.noStatements') }}</h3>
          <p class="mt-2 text-gray-500">{{ t('owner.financial.noStatementsMessage') }}</p>
          <div class="mt-6">
            <button @click="showStatementGenerator = true" class="btn-primary">
              {{ t('owner.financial.generateFirstStatement') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Statements Table -->
      <div v-else class="card overflow-hidden">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('owner.financial.statementNumber') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('owner.financial.period') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('owner.financial.type') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('owner.financial.grossAmount') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('owner.financial.netAmount') }}
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('common.status') }}
              </th>
              <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('common.actionsTitle') }}
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <template v-for="statement in statements" :key="statement.id">
            <tr class="hover:bg-gray-50">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center gap-2">
                  <span class="text-sm font-medium text-gray-900">
                    {{ statement.statement_number || statement.id?.slice(-8).toUpperCase() }}
                  </span>
                  <!-- Revision chip — Wave 4 -->
                  <button
                    v-if="(statement.revision_number ?? 1) > 1"
                    type="button"
                    class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-700 hover:bg-blue-200 focus:outline-none focus:ring-2 focus:ring-blue-500"
                    :aria-expanded="expandedRevisionId === statement.id"
                    :aria-controls="`revision-timeline-${statement.id}`"
                    @click="toggleRevisionTimeline(statement.id)"
                  >
                    {{ t('statement.revision.chip', { n: statement.revision_number }) }}
                  </button>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm text-gray-900">{{ formatPeriod(statement) }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm text-gray-900">{{ t(`owner.financial.${statement.statement_type}`) }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm text-gray-900">{{ formatMoney(statement.gross_rental_income) }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm font-semibold text-gray-900">{{ formatMoney(statement.net_amount) }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="getStatusClass(statement.status)">
                  {{ formatStatus(statement.status) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <div class="flex items-center justify-end gap-2">
                  <button
                    @click="viewStatement(statement)"
                    class="text-primary-600 hover:text-primary-900"
                    :title="t('common.viewDetails')"
                  >
                    <EyeIcon class="h-5 w-5" />
                  </button>
                  <router-link
                    v-if="(statement.status as string) === 'draft' || (statement.status as string) === 'pending_review'"
                    :to="{ name: 'owner-statement-review', params: { id: ownerId, statement_id: statement.id } }"
                    class="text-yellow-600 hover:text-yellow-800 text-xs font-medium px-2 py-1 rounded border border-yellow-200 bg-yellow-50"
                    :title="t('statements.review.actions.openReview', 'Review')"
                  >
                    {{ t('statements.review.actions.openReview', 'Review') }}
                  </router-link>
                  <button
                    v-if="(statement.status as string) === 'issued' || (statement.status as string) === 'finalized' || (statement.status as string) === 'sent'"
                    @click="downloadStatement(statement)"
                    class="text-primary-600 hover:text-primary-900"
                    :title="t('common.download')"
                  >
                    <ArrowDownTrayIcon class="h-5 w-5" />
                  </button>
                  <button
                    v-if="statement.status === 'issued' || statement.status === 'finalized'"
                    @click="sendStatement(statement)"
                    class="text-green-600 hover:text-green-900"
                    :title="t('owner.financial.send')"
                  >
                    <PaperAirplaneIcon class="h-5 w-5" />
                  </button>
                </div>
              </td>
            </tr>

            <!-- Revision history timeline row — Wave 4 -->
            <tr
              v-if="expandedRevisionId === statement.id && (statement.revision_number ?? 1) > 1"
              :id="`revision-timeline-${statement.id}`"
            >
              <td colspan="7" class="px-6 py-4 bg-blue-50">
                <p class="text-xs font-semibold text-blue-700 mb-3 uppercase tracking-wide">
                  {{ t('statement.revision.chip', { n: statement.revision_number }) }}
                </p>
                <div class="flow-root">
                  <ul class="space-y-2">
                    <!-- Current revision -->
                    <li class="flex items-start gap-3">
                      <span class="mt-1 flex-shrink-0 h-2 w-2 rounded-full bg-blue-500"></span>
                      <div class="text-sm">
                        <span class="font-medium text-blue-900">
                          {{ t('statement.revision.chip', { n: statement.revision_number }) }}
                        </span>
                        <span class="ml-2 text-blue-600 text-xs">
                          {{ statement.id?.slice(-8).toUpperCase() }}
                        </span>
                      </div>
                    </li>
                    <!-- Original version (when this statement supersedes another) -->
                    <li v-if="statement.supersedes_statement_id" class="flex items-start gap-3">
                      <span class="mt-1 flex-shrink-0 h-2 w-2 rounded-full bg-gray-300"></span>
                      <div class="text-sm">
                        <span class="text-gray-600">{{ t('statement.revision.original') }}</span>
                        <span class="ml-2 text-gray-400 text-xs">
                          {{ statement.supersedes_statement_id?.slice(-8).toUpperCase() }}
                        </span>
                        <span v-if="statement.superseded_at" class="ml-2 text-gray-400 text-xs">
                          · {{ formatRevisionDate(statement.superseded_at) }}
                        </span>
                        <span v-if="statement.supersede_reason" class="ml-2 text-gray-500 text-xs italic">
                          — {{ statement.supersede_reason }}
                        </span>
                      </div>
                    </li>
                  </ul>
                </div>
              </td>
            </tr>
            </template>
          </tbody>
        </table>

        <!-- Pagination -->
        <div class="bg-white px-4 py-3 flex items-center justify-between border-t border-gray-200 sm:px-6">
          <div class="flex-1 flex justify-between sm:hidden">
            <button
              @click="previousPage"
              :disabled="currentPage === 1"
              class="relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
            >
              {{ t('common.previous') }}
            </button>
            <button
              @click="nextPage"
              :disabled="currentPage >= totalPages"
              class="ml-3 relative inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
            >
              {{ t('common.next') }}
            </button>
          </div>
          <div class="hidden sm:flex-1 sm:flex sm:items-center sm:justify-between">
            <div>
              <p class="text-sm text-gray-700">
                {{ t('common.showing') }}
                <span class="font-medium">{{ (currentPage - 1) * pageSize + 1 }}</span>
                {{ t('common.to') }}
                <span class="font-medium">{{ Math.min(currentPage * pageSize, totalStatements) }}</span>
                {{ t('common.of') }}
                <span class="font-medium">{{ totalStatements }}</span>
                {{ t('common.results') }}
              </p>
            </div>
            <div>
              <nav class="relative z-0 inline-flex rounded-md shadow-sm -space-x-px" aria-label="Pagination">
                <button
                  @click="previousPage"
                  :disabled="currentPage === 1"
                  class="relative inline-flex items-center px-2 py-2 rounded-l-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50"
                >
                  <span class="sr-only">{{ t('common.previous') }}</span>
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
                <button
                  v-for="page in visiblePages"
                  :key="page"
                  @click="goToPage(page)"
                  :class="[
                    page === currentPage
                      ? 'z-10 bg-primary-50 border-primary-500 text-primary-600'
                      : 'bg-white border-gray-300 text-gray-500 hover:bg-gray-50',
                    'relative inline-flex items-center px-4 py-2 border text-sm font-medium'
                  ]"
                >
                  {{ page }}
                </button>
                <button
                  @click="nextPage"
                  :disabled="currentPage >= totalPages"
                  class="relative inline-flex items-center px-2 py-2 rounded-r-md border border-gray-300 bg-white text-sm font-medium text-gray-500 hover:bg-gray-50 disabled:opacity-50"
                >
                  <span class="sr-only">{{ t('common.next') }}</span>
                  <ChevronRightIcon class="h-5 w-5" />
                </button>
              </nav>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Statement PDF Preview Modal -->
    <div
      v-if="showPreview && previewBlobUrl"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="closePreview"
    >
      <div class="bg-white rounded-lg w-full max-w-4xl h-[85vh] flex flex-col">
        <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-medium text-gray-900 truncate">{{ previewFileName }}</h3>
          <div class="flex items-center gap-2">
            <a
              :href="previewBlobUrl"
              :download="previewFileName"
              class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
              :title="t('common.download')"
            >
              <ArrowDownTrayIcon class="h-5 w-5" />
            </a>
            <button @click="closePreview" class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
        </div>
        <div class="flex-1 overflow-hidden">
          <iframe
            :src="previewBlobUrl"
            class="w-full h-full border-0"
            type="application/pdf"
          />
        </div>
      </div>
    </div>

    <!-- Statement Generator Modal -->
    <div
      v-if="showStatementGenerator"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="showStatementGenerator = false"
    >
      <div class="max-w-4xl w-full max-h-[90vh] overflow-y-auto rounded-lg" @click.stop>
        <StatementGenerator
          mode="single"
          :owner-id="ownerId"
          :show-close-button="true"
          @close="showStatementGenerator = false"
          @complete="handleStatementGenerated"
          @error="handleStatementError"
        />
      </div>
    </div>

    <!-- Send Statement Modal -->
    <div
      v-if="sendingStatement"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      @click.self="sendingStatement = null"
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
            @click="sendingStatement = null"
            class="px-4 py-2 text-gray-700 hover:text-gray-900 font-medium"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            @click="confirmSendStatement"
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
import { formatCalendarDate } from '@/utils/date'
import {
  ArrowLeftIcon,
  PlusIcon,
  DocumentTextIcon,
  ExclamationTriangleIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  EyeIcon,
  ArrowDownTrayIcon,
  PaperAirplaneIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { ownerFinancialService } from '@/services/ownerFinancialService'
import type { MonthlyStatement } from '@/types/ownerFinancial'
import type { Money } from '@/types/payments'
import StatementGenerator from '../components/statements/StatementGenerator.vue'
import { subscribe, connect, type UnsubscribeFunction } from '@/services/websocket.service'
import { useToast } from '@/composables/useToast'
import { apiClient } from '@/services/apiClient'
import { formatMoney } from '@/utils/currency'

const route = useRoute()
const { t } = useI18n()

// Props
const ownerId = computed(() => route.params.id as string)

// State
const statements = ref<MonthlyStatement[]>([])
const loading = ref(false)
const error = ref<string>('')
const showStatementGenerator = ref(false)
const sendingStatement = ref<MonthlyStatement | null>(null)
const sendMethod = ref<'email' | 'whatsapp' | 'sms'>('email')
const sendFormat = ref<'pdf' | 'html'>('pdf')
const sendingInProgress = ref(false)

// Preview state (blob-based — mirrors StatementsView.vue Finance pattern)
const previewBlobUrl = ref<string | null>(null)
const previewFileName = ref('')
const showPreview = ref(false)

// Pagination
const currentPage = ref(1)
const pageSize = ref(20)
const totalStatements = ref(0)
const totalPages = computed(() => Math.ceil(totalStatements.value / pageSize.value))

// Filters
const filters = ref({
  statement_type: '',
  payment_status: '',
  period_start: '',
  period_end: '',
  sort_by: 'period_start_date',
  sort_order: 'desc' as 'asc' | 'desc'
})

// Computed
const visiblePages = computed(() => {
  const pages: number[] = []
  const maxVisible = 5
  let start = Math.max(1, currentPage.value - Math.floor(maxVisible / 2))
  const end = Math.min(totalPages.value, start + maxVisible - 1)

  if (end - start < maxVisible - 1) {
    start = Math.max(1, end - maxVisible + 1)
  }

  for (let i = start; i <= end; i++) {
    pages.push(i)
  }

  return pages
})

// Methods
// formatMoney imported from @/utils/currency

const formatPeriod = (statement: any): string => {
  // Backend returns period as nested object: { period: { start_date, end_date, month, year } }
  const period = statement.period
  if (period?.start_date && period?.end_date) {
    const start = new Date(period.start_date)
    const end = new Date(period.end_date)
    if (!isNaN(start.getTime()) && !isNaN(end.getTime())) {
      return `${formatCalendarDate(start)} - ${formatCalendarDate(end)}`
    }
  }
  // Fallback to month/year display
  if (period?.month && period?.year) {
    return formatCalendarDate(new Date(Date.UTC(period.year, period.month - 1, 1)), { format: { month: 'long', year: 'numeric' } })
  }
  return '-'
}

const getStatusClass = (status: string): string => {
  const baseClasses = 'inline-flex px-2 py-1 text-xs font-semibold rounded-full'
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

const loadStatements = async () => {
  loading.value = true
  error.value = ''

  try {
    const response = await ownerFinancialService.listStatements(ownerId.value, {
      page: currentPage.value,
      limit: pageSize.value,
      ...filters.value
    })

    // Hide auto-generated draft statements unless the user explicitly filters for them.
    // Drafts are internal transaction containers; users generate statements on demand.
    if (!filters.value.payment_status) {
      statements.value = response.statements.filter(
        (s: any) => (s.status || s.payment_status || '').toLowerCase() !== 'draft'
      )
      totalStatements.value = statements.value.length
    } else {
      statements.value = response.statements
      totalStatements.value = response.total
    }
  } catch (err: any) {
    error.value = err.message || t('owner.financial.loadStatementsFailed')
  } finally {
    loading.value = false
  }
}

const applyFilters = () => {
  currentPage.value = 1
  loadStatements()
}

const resetFilters = () => {
  filters.value = {
    statement_type: '',
    payment_status: '',
    period_start: '',
    period_end: '',
    sort_by: 'period_start_date',
    sort_order: 'desc'
  }
  applyFilters()
}

const previousPage = () => {
  if (currentPage.value > 1) {
    currentPage.value--
    loadStatements()
  }
}

const nextPage = () => {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
    loadStatements()
  }
}

const goToPage = (page: number) => {
  currentPage.value = page
  loadStatements()
}

// Download via the dedicated backend PDF endpoint, mirroring
// StatementsView.vue:769-803. The endpoint re-renders the PDF on demand if the
// stored `document_path` is stale or missing — so this works for statements
// whose generation pre-dates a fix or whose S3 URL has expired. Replaces the
// earlier `window.open(statement.document_path)` which silently failed on
// stale rows. (Follow-up F7 in docs/implementation/agency/owner-statements-unification/follow-ups.md)
async function fetchStatementPdfBlob(statementId: string, inline = false): Promise<Blob> {
  const path = `/owners/${ownerId.value}/statements/${statementId}/pdf${inline ? '?inline=true' : ''}`
  const response = await apiClient.get(path, { responseType: 'blob' })
  return response.data
}

const downloadStatement = async (statement: any) => {
  try {
    const blob = await fetchStatementPdfBlob(statement.id)
    const blobUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = blobUrl
    a.download = `${statement.statement_number || statement.statementNumber || statement.id}.pdf`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(blobUrl)
  } catch (err: any) {
    toast.error(err?.message || t('common.error'))
  }
}

const viewStatement = async (statement: any) => {
  try {
    const blob = await fetchStatementPdfBlob(statement.id, true)
    if (previewBlobUrl.value) URL.revokeObjectURL(previewBlobUrl.value)
    previewBlobUrl.value = URL.createObjectURL(blob)
    previewFileName.value = `${statement.statement_number || statement.statementNumber || statement.id}.pdf`
    showPreview.value = true
  } catch (err: any) {
    toast.error(err?.message || t('common.error'))
  }
}

const closePreview = () => {
  showPreview.value = false
  if (previewBlobUrl.value) {
    URL.revokeObjectURL(previewBlobUrl.value)
    previewBlobUrl.value = null
  }
}

const sendStatement = (statement: MonthlyStatement) => {
  sendingStatement.value = statement
}

const confirmSendStatement = async () => {
  if (!sendingStatement.value) return

  sendingInProgress.value = true

  try {
    await ownerFinancialService.sendStatement(
      ownerId.value,
      sendingStatement.value.id,
      {
        delivery_method: sendMethod.value,
        format: sendFormat.value
      }
    )

    sendingStatement.value = null
    loadStatements() // Refresh to get updated status
  } catch (err: any) {
    error.value = err.message || t('owner.financial.sendStatementFailed')
  } finally {
    sendingInProgress.value = false
  }
}

const handleStatementGenerated = () => {
  showStatementGenerator.value = false
  loadStatements() // Refresh the list
}

const handleStatementError = (message: string) => {
  error.value = message
  showStatementGenerator.value = false
}

// ---------------------------------------------------------------------------
// Revision timeline — Wave 4
// ---------------------------------------------------------------------------
const expandedRevisionId = ref<string | null>(null)

function toggleRevisionTimeline(statementId: string) {
  expandedRevisionId.value = expandedRevisionId.value === statementId ? null : statementId
}

function formatRevisionDate(dateStr: string | null | undefined): string {
  if (!dateStr) return ''
  return formatCalendarDate(dateStr, { format: { day: '2-digit', month: '2-digit', year: 'numeric' } })
}

// WebSocket: Real-time PDF notification
const toast = useToast()
let unsubscribeWs: UnsubscribeFunction | null = null

onMounted(() => {
  loadStatements()

  // Subscribe to document.generated events for real-time PDF readiness
  connect()
  unsubscribeWs = subscribe<{
    related_entity?: string
    download_url?: string
    document_type?: string
    document_number?: string
  }>('document.generated', (_topic, data) => {
    // Only handle owner statement documents for this owner
    if (!data.related_entity?.startsWith(`owner_statement:${ownerId.value}`)) return

    toast.success(t('owner.financial.pdfReady'))
    // Reload to show the download button
    loadStatements()
  })
})

onUnmounted(() => {
  unsubscribeWs?.()
  if (previewBlobUrl.value) {
    URL.revokeObjectURL(previewBlobUrl.value)
    previewBlobUrl.value = null
  }
})
</script>
