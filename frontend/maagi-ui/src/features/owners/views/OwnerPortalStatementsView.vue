<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <!-- Header -->
      <div class="mb-8">
        <h1 class="text-3xl font-bold text-gray-900">{{ t('owner.portal.myStatements.title') }}</h1>
        <p class="mt-2 text-gray-600">{{ t('owner.portal.myStatements.subtitle') }}</p>
      </div>

      <!-- Live Preview Section -->
      <section class="mb-8" aria-label="Current month preview">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg font-semibold text-gray-800">
            {{ t('owner.portal.myStatements.preview.sectionTitle') }}
          </h2>
          <div class="flex items-center gap-3">
            <!-- Period selector -->
            <div class="flex items-center gap-2">
              <label for="preview-period" class="text-sm text-gray-600 sr-only">
                {{ t('owner.portal.myStatements.preview.periodLabel') }}
              </label>
              <input
                id="preview-period"
                v-model="previewPeriod"
                type="month"
                class="px-3 py-1.5 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
                :aria-label="t('owner.portal.myStatements.preview.periodLabel')"
                @change="loadPreview"
              />
            </div>
            <button
              @click="loadPreview"
              :disabled="previewLoading"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-primary-600 border border-primary-300 rounded-md hover:bg-primary-50 disabled:opacity-50"
              :aria-label="t('owner.portal.myStatements.preview.refresh')"
            >
              <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': previewLoading }" />
              {{ t('owner.portal.myStatements.preview.refresh') }}
            </button>
          </div>
        </div>

        <!-- Preview error -->
        <div v-if="previewError" class="card p-4 border border-red-200 bg-red-50">
          <div class="flex items-center gap-2 text-red-700">
            <ExclamationTriangleIcon class="h-5 w-5 flex-shrink-0" />
            <p class="text-sm">{{ previewError }}</p>
          </div>
        </div>

        <!-- Preview skeleton -->
        <div v-else-if="previewLoading && !preview" class="card p-6 animate-pulse">
          <div class="h-4 bg-gray-200 rounded w-1/4 mb-4"></div>
          <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
            <div v-for="i in 4" :key="i" class="h-20 bg-gray-100 rounded"></div>
          </div>
        </div>

        <!-- Preview card -->
        <div v-else-if="preview" class="card overflow-hidden">
          <!-- Preview banner — always visible when is_preview is true -->
          <div class="bg-amber-50 border-b border-amber-200 px-6 py-3 flex items-start gap-2">
            <InformationCircleIcon class="h-5 w-5 text-amber-600 flex-shrink-0 mt-0.5" aria-hidden="true" />
            <div>
              <span class="text-sm font-semibold text-amber-800">
                {{ t('owner.portal.myStatements.preview.banner') }}
              </span>
              <span class="ml-2 text-xs text-amber-700">
                {{ t('owner.portal.myStatements.preview.bannerTooltip') }}
              </span>
            </div>
          </div>

          <div class="p-6">
            <div class="flex items-center justify-between mb-6">
              <h3 class="text-base font-semibold text-gray-900">{{ formatPeriodLabel(preview.period.start) }}</h3>
              <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-amber-100 text-amber-800">
                {{ t('owner.portal.myStatements.preview.badge') }}
              </span>
            </div>

            <!-- KPI grid -->
            <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
              <div class="bg-gray-50 rounded-lg p-4">
                <p class="text-xs text-gray-500 mb-1">{{ t('owner.portal.myStatements.preview.grossRentalIncome') }}</p>
                <p class="text-lg font-bold text-gray-900">{{ formatMoney(preview.totals.gross_rental_income) }}</p>
              </div>
              <div class="bg-gray-50 rounded-lg p-4">
                <p class="text-xs text-gray-500 mb-1">{{ t('owner.portal.myStatements.preview.agencyCommission') }}</p>
                <p class="text-lg font-bold text-red-600">{{ formatMoney(preview.totals.agency_commission) }}</p>
              </div>
              <div class="bg-gray-50 rounded-lg p-4">
                <p class="text-xs text-gray-500 mb-1">{{ t('owner.portal.myStatements.preview.totalExpenses') }}</p>
                <p class="text-lg font-bold text-red-600">{{ formatMoney(preview.totals.total_expenses) }}</p>
              </div>
              <div class="bg-blue-50 rounded-lg p-4 border border-blue-100">
                <p class="text-xs text-blue-600 mb-1">{{ t('owner.portal.myStatements.preview.netAmount') }}</p>
                <p class="text-lg font-bold text-blue-700">{{ formatMoney(preview.totals.net_amount) }}</p>
              </div>
            </div>

            <!-- Collapsible details -->
            <div class="border-t border-gray-100 pt-4 space-y-3">
              <!-- Properties + tenants -->
              <details class="group">
                <summary class="flex items-center justify-between cursor-pointer list-none py-2 text-sm font-medium text-gray-700 hover:text-gray-900">
                  <span class="flex items-center gap-2">
                    <BuildingOfficeIcon class="h-4 w-4 text-gray-400" />
                    {{ t('owner.portal.myStatements.preview.propertiesSection') }}
                    <span class="text-xs font-normal text-gray-400">({{ preview.properties.length }})</span>
                  </span>
                  <ChevronDownIcon class="h-4 w-4 text-gray-400 transition-transform group-open:rotate-180" />
                </summary>
                <div class="mt-2 space-y-3">
                  <div v-for="prop in preview.properties" :key="prop.property_id" class="bg-gray-50 rounded-lg p-3">
                    <p class="text-sm font-medium text-gray-800 mb-2">{{ prop.name }}</p>
                    <table class="w-full text-xs text-gray-600" v-if="prop.tenants.length > 0">
                      <thead>
                        <tr class="text-gray-500 border-b border-gray-200">
                          <th class="text-left py-1 font-medium">{{ t('owner.portal.myStatements.preview.tenant') }}</th>
                          <th class="text-right py-1 font-medium">{{ t('owner.portal.myStatements.preview.monthlyRent') }}</th>
                          <th class="text-right py-1 font-medium">{{ t('owner.portal.myStatements.preview.recovered') }}</th>
                          <th class="text-right py-1 font-medium">{{ t('owner.portal.myStatements.preview.arrears') }}</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="tenant in prop.tenants" :key="tenant.name" class="border-b border-gray-100 last:border-0">
                          <td class="py-1">{{ titledName(tenant.name, tenant.salutation, t) }}</td>
                          <td class="py-1 text-right">{{ formatMoney(tenant.monthly_rent) }}</td>
                          <td class="py-1 text-right text-green-700">{{ formatMoney(tenant.amount_recovered) }}</td>
                          <td class="py-1 text-right" :class="tenant.arrears.amount > 0 ? 'text-red-600' : 'text-gray-400'">
                            {{ formatMoney(tenant.arrears) }}
                          </td>
                        </tr>
                      </tbody>
                    </table>
                    <p v-else class="text-xs text-gray-400">{{ t('owner.portal.myStatements.preview.noTenants') }}</p>
                  </div>
                  <p v-if="preview.properties.length === 0" class="text-sm text-gray-400 py-2">
                    {{ t('owner.portal.myStatements.preview.noProperties') }}
                  </p>
                </div>
              </details>

              <!-- Expenses -->
              <details v-if="preview.expenses.length > 0" class="group">
                <summary class="flex items-center justify-between cursor-pointer list-none py-2 text-sm font-medium text-gray-700 hover:text-gray-900">
                  <span class="flex items-center gap-2">
                    <ReceiptPercentIcon class="h-4 w-4 text-gray-400" />
                    {{ t('owner.portal.myStatements.preview.expensesSection') }}
                    <span class="text-xs font-normal text-gray-400">({{ preview.expenses.length }})</span>
                  </span>
                  <ChevronDownIcon class="h-4 w-4 text-gray-400 transition-transform group-open:rotate-180" />
                </summary>
                <div class="mt-2 overflow-x-auto">
                  <table class="w-full text-xs text-gray-600">
                    <thead>
                      <tr class="text-gray-500 border-b border-gray-200">
                        <th class="text-left py-1 font-medium">{{ t('owner.portal.myStatements.preview.vendor') }}</th>
                        <th class="text-left py-1 font-medium">{{ t('owner.portal.myStatements.preview.description') }}</th>
                        <th class="text-left py-1 font-medium">{{ t('owner.portal.myStatements.preview.category') }}</th>
                        <th class="text-left py-1 font-medium">{{ t('owner.portal.myStatements.preview.date') }}</th>
                        <th class="text-right py-1 font-medium">{{ t('owner.portal.myStatements.preview.amount') }}</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="exp in preview.expenses" :key="exp.id" class="border-b border-gray-100 last:border-0">
                        <td class="py-1">{{ exp.vendor_name }}</td>
                        <td class="py-1">{{ exp.description }}</td>
                        <td class="py-1 capitalize">{{ exp.category }}</td>
                        <td class="py-1">{{ exp.incurred_date }}</td>
                        <td class="py-1 text-right text-red-600">{{ formatMoney(exp.amount) }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </details>

              <!-- Scheduled recovery -->
              <details v-if="preview.scheduled_recovery.length > 0" class="group">
                <summary class="flex items-center justify-between cursor-pointer list-none py-2 text-sm font-medium text-gray-700 hover:text-gray-900">
                  <span class="flex items-center gap-2">
                    <ClockIcon class="h-4 w-4 text-gray-400" />
                    {{ t('owner.portal.myStatements.preview.scheduledRecovery') }}
                    <span class="text-xs font-normal text-gray-400">({{ preview.scheduled_recovery.length }})</span>
                  </span>
                  <ChevronDownIcon class="h-4 w-4 text-gray-400 transition-transform group-open:rotate-180" />
                </summary>
                <div class="mt-2 space-y-1">
                  <div
                    v-for="item in preview.scheduled_recovery"
                    :key="item.label"
                    class="flex items-center justify-between py-1 text-sm text-gray-600"
                  >
                    <span>{{ item.label }}</span>
                    <span class="font-medium text-gray-800">{{ formatMoney(item.amount) }}</span>
                  </div>
                </div>
              </details>
            </div>
          </div>
        </div>
      </section>

      <!-- Statements List Section -->
      <section aria-label="Statement history">
        <h2 class="text-lg font-semibold text-gray-800 mb-4">{{ t('owner.portal.myStatements.list.sectionTitle') }}</h2>

        <!-- Filter bar -->
        <div class="card p-6 mb-6">
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ t('owner.portal.myStatements.list.filter.status') }}
              </label>
              <select
                v-model="listFilters.payment_status"
                @change="applyListFilters"
                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option value="">{{ t('common.all') }}</option>
                <option value="issued">{{ t('owner.portal.myStatements.list.status.issued') }}</option>
                <option value="sent">{{ t('owner.portal.myStatements.list.status.sent') }}</option>
                <option value="paid">{{ t('owner.portal.myStatements.list.status.paid') }}</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ t('owner.portal.myStatements.list.filter.periodStart') }}
              </label>
              <input
                v-model="listFilters.period_start"
                type="date"
                @change="applyListFilters"
                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ t('owner.portal.myStatements.list.filter.periodEnd') }}
              </label>
              <input
                v-model="listFilters.period_end"
                type="date"
                @change="applyListFilters"
                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>
          </div>
          <div class="flex items-center justify-between mt-4">
            <button @click="resetListFilters" class="text-sm text-gray-600 hover:text-gray-900">
              {{ t('common.resetFilters') }}
            </button>
            <span class="text-sm text-gray-600">
              {{ t('common.showing') }} {{ statements.length }} {{ t('common.of') }} {{ totalStatements }}
            </span>
          </div>
        </div>

        <!-- Loading -->
        <div v-if="listLoading" class="flex justify-center items-center py-12">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
        </div>

        <!-- Error -->
        <div v-else-if="listError" class="card p-6">
          <div class="text-center py-12">
            <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('common.error') }}</h3>
            <p class="mt-2 text-gray-500">{{ listError }}</p>
            <div class="mt-6">
              <button @click="loadStatements" class="btn-primary">{{ t('common.retry') }}</button>
            </div>
          </div>
        </div>

        <!-- Empty state -->
        <div v-else-if="statements.length === 0" class="card p-6">
          <div class="text-center py-12">
            <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
            <h3 class="mt-4 text-lg font-medium text-gray-900">{{ t('owner.portal.myStatements.list.empty.title') }}</h3>
            <p class="mt-2 text-gray-500">{{ t('owner.portal.myStatements.list.empty.message') }}</p>
          </div>
        </div>

        <!-- Statements table -->
        <div v-else class="card overflow-hidden">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('owner.portal.myStatements.list.columns.number') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('owner.portal.myStatements.list.columns.period') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('owner.portal.myStatements.list.columns.gross') }}
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('owner.portal.myStatements.list.columns.net') }}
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
              <tr v-for="stmt in statements" :key="stmt.id" class="hover:bg-gray-50">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center gap-2">
                    <span class="text-sm font-medium text-gray-900">
                      {{ stmt.statement_number || stmt.id.slice(-8).toUpperCase() }}
                    </span>
                    <span
                      v-if="(stmt.revision_number ?? 1) > 1"
                      class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-700"
                    >
                      R{{ stmt.revision_number }}
                    </span>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                  {{ formatStatementPeriod(stmt) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                  {{ formatMoney(stmt.gross_rental_income) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm font-semibold text-gray-900">
                  {{ formatMoney(stmt.net_amount) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="statusBadgeClass(stmt.status)">{{ formatStatus(stmt.status) }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                  <div class="flex items-center justify-end gap-2">
                    <button
                      @click="viewStatement(stmt)"
                      class="text-primary-600 hover:text-primary-900"
                      :title="t('common.viewDetails')"
                      :disabled="pdfLoading === stmt.id"
                      :aria-label="t('common.viewDetails')"
                    >
                      <EyeIcon class="h-5 w-5" />
                    </button>
                    <button
                      @click="downloadStatement(stmt)"
                      class="text-primary-600 hover:text-primary-900"
                      :title="t('common.download')"
                      :disabled="pdfLoading === stmt.id"
                      :aria-label="t('common.download')"
                    >
                      <ArrowDownTrayIcon class="h-5 w-5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>

          <!-- Pagination -->
          <div class="bg-white px-4 py-3 flex items-center justify-between border-t border-gray-200 sm:px-6">
            <div class="hidden sm:flex-1 sm:flex sm:items-center sm:justify-between">
              <p class="text-sm text-gray-700">
                {{ t('common.showing') }}
                <span class="font-medium">{{ (currentPage - 1) * pageSize + 1 }}</span>
                {{ t('common.to') }}
                <span class="font-medium">{{ Math.min(currentPage * pageSize, totalStatements) }}</span>
                {{ t('common.of') }}
                <span class="font-medium">{{ totalStatements }}</span>
                {{ t('common.results') }}
              </p>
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
      </section>
    </div>

    <!-- PDF Preview Modal -->
    <div
      v-if="showPreview && previewBlobUrl"
      class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center p-4 z-50"
      role="dialog"
      aria-modal="true"
      :aria-label="previewFileName"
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
            <button
              @click="closePreview"
              class="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
              :aria-label="t('common.close')"
            >
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
        </div>
        <div class="flex-1 overflow-hidden">
          <iframe
            :src="previewBlobUrl"
            class="w-full h-full border-0"
            type="application/pdf"
            :title="previewFileName"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import {
  DocumentTextIcon,
  ExclamationTriangleIcon,
  EyeIcon,
  ArrowDownTrayIcon,
  ArrowPathIcon,
  XMarkIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronDownIcon,
  BuildingOfficeIcon,
  InformationCircleIcon,
  ClockIcon,
  ReceiptPercentIcon,
} from '@heroicons/vue/24/outline'
import { ownerPortalService } from '@/services/ownerPortalService'
import { apiClient } from '@/services/apiClient'
import { loadPreparedDocument } from '@/utils/preparedDocument'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { useToast } from '@/composables/useToast'
import type { OwnerPortalStatement, OwnerStatementPreview } from '@/types/ownerPortal'

const { t } = useI18n()
const toast = useToast()

// ---------------------------------------------------------------------------
// Preview state
// ---------------------------------------------------------------------------
const preview = ref<OwnerStatementPreview | null>(null)
const previewLoading = ref(false)
const previewError = ref('')

const currentMonthStr = (): string => {
  const now = new Date()
  const y = now.getUTCFullYear()
  const m = String(now.getUTCMonth() + 1).padStart(2, '0')
  return `${y}-${m}`
}

const previewPeriod = ref(currentMonthStr())

const loadPreview = async () => {
  previewLoading.value = true
  previewError.value = ''
  try {
    const period = previewPeriod.value || undefined
    preview.value = await ownerPortalService.getMyStatementPreview(period)
  } catch (err: any) {
    const code = err?.response?.data?.code || err?.code
    const fallback = t('owner.portal.myStatements.preview.loadFailed')
    previewError.value = code ? t(`owner.portal.myStatements.errors.${code}`, fallback) : fallback
  } finally {
    previewLoading.value = false
  }
}

// ---------------------------------------------------------------------------
// Statements list state
// ---------------------------------------------------------------------------
const statements = ref<OwnerPortalStatement[]>([])
const listLoading = ref(false)
const listError = ref('')
const currentPage = ref(1)
const pageSize = 20
const totalStatements = ref(0)

const listFilters = ref({
  payment_status: '',
  period_start: '',
  period_end: '',
  sort_by: 'period_start_date',
  sort_order: 'desc' as 'asc' | 'desc',
})

const totalPages = computed(() => Math.ceil(totalStatements.value / pageSize))

const visiblePages = computed(() => {
  const pages: number[] = []
  const maxVisible = 5
  let start = Math.max(1, currentPage.value - Math.floor(maxVisible / 2))
  const end = Math.min(totalPages.value, start + maxVisible - 1)
  if (end - start < maxVisible - 1) start = Math.max(1, end - maxVisible + 1)
  for (let i = start; i <= end; i++) pages.push(i)
  return pages
})

const loadStatements = async () => {
  listLoading.value = true
  listError.value = ''
  try {
    const params: Record<string, unknown> = {
      page: currentPage.value,
      limit: pageSize,
      sort_by: listFilters.value.sort_by,
      sort_order: listFilters.value.sort_order,
    }
    if (listFilters.value.payment_status) params.payment_status = listFilters.value.payment_status
    if (listFilters.value.period_start) params.period_start = listFilters.value.period_start
    if (listFilters.value.period_end) params.period_end = listFilters.value.period_end

    const resp = await ownerPortalService.listMyStatements(params)
    statements.value = resp.statements ?? []
    totalStatements.value = resp.total ?? 0
  } catch (err: any) {
    const code = err?.response?.data?.code || err?.code
    const fallback = t('owner.portal.myStatements.list.loadFailed')
    listError.value = code ? t(`owner.portal.myStatements.errors.${code}`, fallback) : fallback
  } finally {
    listLoading.value = false
  }
}

const applyListFilters = () => {
  currentPage.value = 1
  loadStatements()
}

const resetListFilters = () => {
  listFilters.value = { payment_status: '', period_start: '', period_end: '', sort_by: 'period_start_date', sort_order: 'desc' }
  applyListFilters()
}

const previousPage = () => { if (currentPage.value > 1) { currentPage.value--; loadStatements() } }
const nextPage = () => { if (currentPage.value < totalPages.value) { currentPage.value++; loadStatements() } }
const goToPage = (page: number) => { currentPage.value = page; loadStatements() }

// ---------------------------------------------------------------------------
// Formatting helpers
// ---------------------------------------------------------------------------
const formatPeriodLabel = (iso: string): string => {
  const d = new Date(iso)
  if (isNaN(d.getTime())) return ''
  return formatCalendarDate(d, { format: { month: 'long', year: 'numeric' } })
}

const formatStatementPeriod = (stmt: OwnerPortalStatement): string => {
  const p = stmt.period
  if (p?.start_date && p?.end_date) {
    const s = new Date(p.start_date)
    const e = new Date(p.end_date)
    if (!isNaN(s.getTime()) && !isNaN(e.getTime())) {
      return `${formatCalendarDate(s)} - ${formatCalendarDate(e)}`
    }
  }
  if (p?.month && p?.year) {
    return formatCalendarDate(new Date(Date.UTC(p.year, p.month - 1, 1)), { format: { month: 'long', year: 'numeric' } })
  }
  return '-'
}

const statusBadgeClass = (status: string): string => {
  const base = 'inline-flex px-2 py-1 text-xs font-semibold rounded-full'
  const map: Record<string, string> = {
    issued: `${base} bg-blue-100 text-blue-800`,
    sent: `${base} bg-green-100 text-green-800`,
    paid: `${base} bg-green-100 text-green-800`,
    finalized: `${base} bg-blue-100 text-blue-800`,
    viewed: `${base} bg-purple-100 text-purple-800`,
    disputed: `${base} bg-red-100 text-red-800`,
    cancelled: `${base} bg-gray-100 text-gray-500`,
  }
  return map[status?.toLowerCase()] ?? `${base} bg-gray-100 text-gray-800`
}

const statusLabelKeys: Record<string, string> = {
  issued: 'owner.portal.myStatements.list.status.issued',
  sent: 'owner.portal.myStatements.list.status.sent',
  paid: 'owner.portal.myStatements.list.status.paid',
  finalized: 'owner.portal.myStatements.list.status.finalized',
  viewed: 'owner.portal.myStatements.list.status.viewed',
  disputed: 'owner.portal.myStatements.list.status.disputed',
  cancelled: 'owner.portal.myStatements.list.status.cancelled',
}

const formatStatus = (status: string): string =>
  statusLabelKeys[status?.toLowerCase()] ? t(statusLabelKeys[status.toLowerCase()]) : status

const previewBlobUrl = ref<string | null>(null)
const previewFileName = ref('')
const showPreview = ref(false)
const pdfLoading = ref<string | null>(null)

const fetchPdfBlob = async (stmtId: string, inline: boolean): Promise<Blob> => {
  const url = `/owners/me/statements/${stmtId}/pdf${inline ? '?inline=true' : ''}`
  const resp = await loadPreparedDocument(() => apiClient.get(url, { responseType: 'blob' }))
  return resp.data
}

const viewStatement = async (stmt: OwnerPortalStatement) => {
  pdfLoading.value = stmt.id
  try {
    const blob = await fetchPdfBlob(stmt.id, true)
    if (previewBlobUrl.value) URL.revokeObjectURL(previewBlobUrl.value)
    previewBlobUrl.value = URL.createObjectURL(blob)
    previewFileName.value = `${stmt.statement_number || stmt.id}.pdf`
    showPreview.value = true
  } catch (err: any) {
    toast.error(err?.message || t('owner.financial.pdfPreviewFailed'))
  } finally {
    pdfLoading.value = null
  }
}

const downloadStatement = async (stmt: OwnerPortalStatement) => {
  pdfLoading.value = stmt.id
  try {
    const blob = await fetchPdfBlob(stmt.id, false)
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${stmt.statement_number || stmt.id}.pdf`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  } catch (err: any) {
    toast.error(err?.message || t('common.error'))
  } finally {
    pdfLoading.value = null
  }
}

const closePreview = () => {
  showPreview.value = false
  if (previewBlobUrl.value) {
    URL.revokeObjectURL(previewBlobUrl.value)
    previewBlobUrl.value = null
  }
}

// ---------------------------------------------------------------------------
// Lifecycle
// ---------------------------------------------------------------------------
onMounted(() => {
  loadPreview()
  loadStatements()
})

onUnmounted(() => {
  if (previewBlobUrl.value) URL.revokeObjectURL(previewBlobUrl.value)
})
</script>
