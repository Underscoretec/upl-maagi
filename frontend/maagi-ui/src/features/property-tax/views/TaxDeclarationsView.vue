<template>
  <div class="p-6">
    <!-- Header -->
    <div class="mb-6 flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ t('propertyTax.records.title') }}</h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ t('propertyTax.records.subtitle', { year: selectedYear }) }}
        </p>
      </div>
      <div class="flex items-center space-x-3">
        <!-- Year Selector -->
        <select
          v-model="selectedYear"
          class="input w-32"
          @change="fetchDeclarations"
        >
          <option v-for="year in availableYears" :key="year" :value="year">
            {{ year }}
          </option>
        </select>

        <!-- Bulk Operations Dropdown -->
        <div class="relative" ref="bulkMenuRef">
          <button
            @click="showBulkMenu = !showBulkMenu"
            class="btn-secondary flex items-center space-x-2"
          >
            <ArrowsRightLeftIcon class="h-4 w-4" />
            <span>{{ $t('common.bulkOperations') }}</span>
            <ChevronDownIcon class="h-4 w-4" />
          </button>

          <div
            v-if="showBulkMenu"
            class="absolute right-0 mt-2 w-48 rounded-md bg-white shadow-lg ring-1 ring-black ring-opacity-5 z-10"
          >
            <div class="py-1">
              <button
                @click="showImportWizard = true; showBulkMenu = false"
                class="w-full flex items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <ArrowUpTrayIcon class="h-4 w-4 mr-3" />
                {{ t('propertyTax.actions.import') }}
              </button>
              <button
                @click="exportRecords(); showBulkMenu = false"
                class="w-full flex items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <ArrowDownTrayIcon class="h-4 w-4 mr-3" />
                {{ t('common.export') }}
              </button>
              <button
                @click="generateReport(); showBulkMenu = false"
                class="w-full flex items-center px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <ChartBarIcon class="h-4 w-4 mr-3" />
                {{ t('common.report') }}
              </button>
            </div>
          </div>
        </div>

        <button @click="showCreateModal = true" class="btn-primary">
          <PlusIcon class="h-4 w-4 mr-2" />
          {{ t('propertyTax.createRecord.title') }}
        </button>
      </div>
    </div>

    <!-- Create Tax Record Modal -->
    <CreateTaxRecordModal
      :is-open="showCreateModal"
      @update:is-open="showCreateModal = $event"
      @created="handleRecordCreated"
    />

    <!-- Import Wizard Modal -->
    <BulkImportWizard
      :is-open="showImportWizard"
      :allowed-types="['tax_records']"
      initial-type="tax_records"
      @update:is-open="showImportWizard = $event"
      @import-completed="handleImportCompleted"
    />

    <!-- Delete Confirmation Modal -->
    <div v-if="showDeleteModal" class="fixed inset-0 z-50 flex items-center justify-center">
      <div class="fixed inset-0 bg-black/50" @click="showDeleteModal = false"></div>
      <div class="relative bg-white rounded-lg shadow-xl p-6 w-full max-w-md mx-4">
        <h3 class="text-lg font-semibold text-gray-900 mb-4">
          {{ t('propertyTax.records.deleteConfirm.title') }}
        </h3>
        <p class="text-sm text-gray-600 mb-6">
          {{ t('propertyTax.records.deleteConfirm.message', { owner: declarationToDelete?.ownerName }) }}
        </p>
        <div class="flex justify-end space-x-3">
          <button
            @click="showDeleteModal = false"
            class="btn-outline"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            @click="deleteDeclaration"
            :disabled="deleting"
            class="btn-danger"
          >
            <span v-if="deleting">{{ t('common.deleting') }}...</span>
            <span v-else>{{ t('common.delete') }}</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Filters -->
    <div class="mb-6 bg-white shadow rounded-lg p-4">
      <div class="flex flex-wrap items-center gap-4">
        <!-- Search -->
        <div class="flex-1 min-w-[200px]">
          <div class="relative">
            <input
              v-model="filters.search"
              type="text"
              :placeholder="t('propertyTax.records.searchPlaceholder')"
              class="input pl-10 w-full"
              @input="debouncedSearch"
            >
            <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400" />
          </div>
        </div>

        <!-- Status Filter -->
        <select v-model="filters.status" class="input w-40" @change="fetchDeclarations">
          <option value="">{{ t('propertyTax.records.filters.allStatuses') }}</option>
          <option value="paid">{{ t('propertyTax.status.paid') }}</option>
          <option value="partial">{{ t('propertyTax.status.partial') }}</option>
          <option value="due">{{ t('propertyTax.status.due') }}</option>
          <option value="overdue">{{ t('propertyTax.status.overdue') }}</option>
        </select>

        <!-- Tax Center Filter -->
        <select v-model="filters.taxCenter" class="input w-44" @change="fetchDeclarations">
          <option value="">{{ t('propertyTax.records.filters.allTaxCenters') }}</option>
          <option v-for="center in taxCenters" :key="center" :value="center">
            {{ center }}
          </option>
        </select>

        <!-- Quarter Filter -->
        <select v-model="filters.quarter" class="input w-40" @change="fetchDeclarations">
          <option value="">{{ t('propertyTax.records.filters.allQuarters') }}</option>
          <option value="1">Q1 - {{ t('propertyTax.quarter.mar15') }}</option>
          <option value="2">Q2 - {{ t('propertyTax.quarter.jun15') }}</option>
          <option value="3">Q3 - {{ t('propertyTax.quarter.sep15') }}</option>
          <option value="4">Q4 - {{ t('propertyTax.quarter.dec15') }}</option>
        </select>

        <!-- Legal Status Filter -->
        <select v-model="filters.legalStatus" class="input w-44" @change="fetchDeclarations">
          <option value="">{{ t('propertyTax.records.filters.allLegalStatus') }}</option>
          <option value="none">{{ t('propertyTax.legalStatus.none') }}</option>
          <option value="summons">{{ t('propertyTax.legalStatus.summons') }}</option>
          <option value="opposition">{{ t('propertyTax.legalStatus.opposition') }}</option>
          <option value="closure">{{ t('propertyTax.legalStatus.closure') }}</option>
        </select>
      </div>

      <!-- Active Filters Summary -->
      <div v-if="hasActiveFilters" class="mt-3 flex items-center gap-2">
        <span class="text-sm text-gray-500">{{ t('common.activeFilters') }}:</span>
        <span
          v-if="filters.status"
          class="inline-flex items-center px-2 py-1 rounded-full text-xs bg-blue-100 text-blue-800"
        >
          {{ t(`propertyTax.status.${filters.status}`) }}
          <button @click="filters.status = ''; fetchDeclarations()" class="ml-1">
            <XMarkIcon class="h-3 w-3" />
          </button>
        </span>
        <span
          v-if="filters.taxCenter"
          class="inline-flex items-center px-2 py-1 rounded-full text-xs bg-blue-100 text-blue-800"
        >
          {{ filters.taxCenter }}
          <button @click="filters.taxCenter = ''; fetchDeclarations()" class="ml-1">
            <XMarkIcon class="h-3 w-3" />
          </button>
        </span>
        <span
          v-if="filters.quarter"
          class="inline-flex items-center px-2 py-1 rounded-full text-xs bg-blue-100 text-blue-800"
        >
          Q{{ filters.quarter }}
          <button @click="filters.quarter = ''; fetchDeclarations()" class="ml-1">
            <XMarkIcon class="h-3 w-3" />
          </button>
        </span>
        <button @click="clearFilters" class="text-sm text-blue-600 hover:underline">
          {{ t('common.clearAll') }}
        </button>
      </div>
    </div>

    <!-- Results Summary -->
    <div class="mb-4 flex items-center justify-between">
      <p class="text-sm text-gray-600">
        {{ t('propertyTax.records.showingRecords', { count: filteredDeclarations.length, year: selectedYear }) }}
      </p>
      <div class="flex items-center gap-4 text-sm font-medium">
        <span class="inline-flex items-center text-green-700">
          <span class="w-3 h-3 rounded-full bg-green-500 mr-2"></span>
          {{ t('propertyTax.status.paid') }}: {{ statusCounts.paid }}
        </span>
        <span class="inline-flex items-center text-yellow-700">
          <span class="w-3 h-3 rounded-full bg-yellow-500 mr-2"></span>
          {{ t('propertyTax.status.partial') }}: {{ statusCounts.partial }}
        </span>
        <span class="inline-flex items-center text-red-700">
          <span class="w-3 h-3 rounded-full bg-red-500 mr-2"></span>
          {{ t('propertyTax.status.overdue') }}: {{ statusCounts.overdue }}
        </span>
      </div>
    </div>

    <!-- Tax Records Table -->
    <div class="bg-white shadow rounded-lg overflow-hidden">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.records.columns.owner') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.records.columns.property') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider min-w-[120px]">
                {{ t('propertyTax.records.columns.accountNumber') }}
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider max-w-[140px]">
                {{ t('propertyTax.records.columns.taxCenter') }}
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.records.columns.arrears') }}
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                {{ t('propertyTax.records.columns.annualTax') }}
              </th>
              <!-- Quarterly Status Columns -->
              <th class="px-3 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider w-24">
                Q1
                <div class="text-xxs font-normal normal-case text-gray-400">{{ t('propertyTax.quarter.mar15') }}</div>
              </th>
              <th class="px-3 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider w-24">
                Q2
                <div class="text-xxs font-normal normal-case text-gray-400">{{ t('propertyTax.quarter.jun15') }}</div>
              </th>
              <th class="px-3 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider w-24">
                Q3
                <div class="text-xxs font-normal normal-case text-gray-400">{{ t('propertyTax.quarter.sep15') }}</div>
              </th>
              <th class="px-3 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider w-24">
                Q4
                <div class="text-xxs font-normal normal-case text-gray-400">{{ t('propertyTax.quarter.dec15') }}</div>
              </th>
              <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider w-20">
                {{ t('common.actionsTitle') }}
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200">
            <tr
              v-for="(declaration, index) in paginatedDeclarations"
              :key="declaration.id"
              :class="[getOwnerGroupClass(declaration), 'hover:bg-gray-100 cursor-pointer', { 'border-t-2 border-t-gray-300': isFirstInOwnerGroup(declaration, index) && index > 0 }]"
              @click="viewDeclaration(declaration)"
            >
              <td class="px-4 py-4 max-w-[220px]">
                <div>
                  <div class="flex items-center">
                    <span class="text-sm font-medium text-gray-900 truncate" :title="declaration.ownerName">
                      {{ truncateText(declaration.ownerName, 25) }}
                    </span>
                    <!-- Property count badge shown on first row of group -->
                    <span
                      v-if="isFirstInOwnerGroup(declaration, index) && getOwnerPropertyCount(declaration.ownerName || declaration.ownerCode || '') > 1"
                      class="ml-2 inline-flex items-center justify-center px-1.5 py-0.5 text-xs font-medium bg-blue-100 text-blue-700 rounded-full"
                      :title="`${getOwnerPropertyCount(declaration.ownerName || declaration.ownerCode || '')} properties for this owner`"
                    >
                      {{ getOwnerPropertyCount(declaration.ownerName || declaration.ownerCode || '') }}
                    </span>
                  </div>
                  <!-- Owner code - clickable to copy -->
                  <button
                    v-if="declaration.ownerCode"
                    @click.stop="copyToClipboard(declaration.ownerCode)"
                    class="text-xs font-mono bg-primary-50 text-primary-700 hover:bg-primary-100 px-1.5 py-0.5 rounded transition-colors cursor-pointer"
                    :title="t('common.clickToCopy')"
                  >
                    {{ declaration.ownerCode }}
                  </button>
                  <span v-else class="text-xs text-gray-500">
                    {{ '***' + (declaration.ownerNcc?.slice(-4) || '----') }}
                  </span>
                </div>
              </td>
              <!-- Property column (moved before Account Number) -->
              <td class="px-4 py-4 max-w-[180px]">
                <div v-if="declaration.propertyCode"
                     class="text-sm text-gray-900 truncate"
                     :title="declaration.propertyName || declaration.propertyCode">
                  {{ truncateText(declaration.propertyName || declaration.propertyCode, 22) }}
                </div>
                <div v-else-if="declaration.propertyName && declaration.propertyName !== declaration.ownerName"
                     class="text-sm text-gray-900 truncate"
                     :title="declaration.propertyName">
                  {{ truncateText(declaration.propertyName, 22) }}
                </div>
                <div v-else class="text-sm text-gray-400 italic">
                  {{ t('propertyTax.records.noProperty') }}
                </div>
                <!-- Property code - clickable to copy -->
                <button
                  v-if="declaration.propertyCode"
                  @click.stop="copyToClipboard(declaration.propertyCode)"
                  class="text-xs font-mono bg-green-50 text-green-700 hover:bg-green-100 px-1.5 py-0.5 rounded transition-colors cursor-pointer"
                  :title="t('common.clickToCopy')"
                >
                  {{ declaration.propertyCode }}
                </button>
              </td>
              <!-- Account Number column (moved after Property) -->
              <td class="px-4 py-4 whitespace-nowrap text-sm text-gray-600 min-w-[120px]">
                <div v-if="formatAccountNumber(declaration).hasNumber" class="flex items-center gap-1.5">
                  <LockClosedIcon class="h-3.5 w-3.5 text-gray-400 flex-shrink-0" :title="t('propertyTax.records.sensitiveInfo')" />
                  <span class="font-mono text-gray-700">{{ formatAccountNumber(declaration).display }}</span>
                </div>
                <span v-else class="text-gray-400">—</span>
              </td>
              <!-- Tax Center column -->
              <td class="px-4 py-4 text-sm text-gray-900 max-w-[140px]" :title="declaration.taxCenter || ''">
                <span v-if="declaration.taxCenter" class="truncate block">{{ truncateText(declaration.taxCenter, 18) }}</span>
                <span v-else class="text-gray-400">—</span>
              </td>
              <td class="px-4 py-4 whitespace-nowrap text-sm text-right"
                  :class="declaration.previousArrears > 0 ? 'text-orange-600 font-medium' : 'text-gray-500'">
                {{ declaration.previousArrears > 0 ? formatMoney(declaration.previousArrears) : '—' }}
              </td>
              <td class="px-4 py-4 whitespace-nowrap text-sm text-gray-900 text-right font-medium">
                {{ formatMoney(declaration.annualTax) }}
              </td>
              <!-- Q1 Status -->
              <td class="px-3 py-4 whitespace-nowrap text-center">
                <InstallmentStatusCell
                  :installment="declaration.installments?.[0]"
                  :quarter="1"
                  :quarterly-amount="declaration.quarterlyAmount"
                />
              </td>
              <!-- Q2 Status -->
              <td class="px-3 py-4 whitespace-nowrap text-center">
                <InstallmentStatusCell
                  :installment="declaration.installments?.[1]"
                  :quarter="2"
                  :quarterly-amount="declaration.quarterlyAmount"
                />
              </td>
              <!-- Q3 Status -->
              <td class="px-3 py-4 whitespace-nowrap text-center">
                <InstallmentStatusCell
                  :installment="declaration.installments?.[2]"
                  :quarter="3"
                  :quarterly-amount="declaration.quarterlyAmount"
                />
              </td>
              <!-- Q4 Status -->
              <td class="px-3 py-4 whitespace-nowrap text-center">
                <InstallmentStatusCell
                  :installment="declaration.installments?.[3]"
                  :quarter="4"
                  :quarterly-amount="declaration.quarterlyAmount"
                />
              </td>
              <td class="px-4 py-4 whitespace-nowrap text-center" @click.stop>
                <div class="flex items-center justify-center space-x-1">
                  <button
                    @click="viewDeclaration(declaration)"
                    class="p-1.5 text-gray-500 hover:text-blue-600 hover:bg-blue-50 rounded"
                    :title="t('common.view')"
                  >
                    <EyeIcon class="h-4 w-4" />
                  </button>
                  <button
                    v-if="declaration.hasLegalProceeding"
                    class="p-1.5 text-amber-600 hover:bg-amber-50 rounded"
                    :title="t('propertyTax.actions.viewLegalProceeding')"
                  >
                    <ScaleIcon class="h-4 w-4" />
                  </button>
                  <button
                    @click="confirmDelete(declaration)"
                    class="p-1.5 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded"
                    :title="t('common.delete')"
                  >
                    <TrashIcon class="h-4 w-4" />
                  </button>
                </div>
              </td>
            </tr>

            <!-- Empty State -->
            <tr v-if="filteredDeclarations.length === 0">
              <td colspan="11" class="px-6 py-12 text-center">
                <DocumentTextIcon class="mx-auto h-12 w-12 text-gray-400" />
                <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('propertyTax.records.noRecords') }}</h3>
                <p class="mt-1 text-sm text-gray-500">{{ t('propertyTax.records.noRecordsHint') }}</p>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="filteredDeclarations.length > 0" class="bg-white px-4 py-3 border-t border-gray-200 sm:px-6">
        <div class="flex items-center justify-between">
          <div class="text-sm text-gray-700">
            {{ t('common.showing') }}
            <span class="font-medium">{{ (currentPage - 1) * pageSize + 1 }}</span>
            {{ t('common.to') }}
            <span class="font-medium">{{ Math.min(currentPage * pageSize, filteredDeclarations.length) }}</span>
            {{ t('common.of') }}
            <span class="font-medium">{{ filteredDeclarations.length }}</span>
            {{ t('common.records') }}
          </div>
          <div class="flex items-center space-x-2">
            <span class="text-sm text-gray-700 mr-2">
              {{ t('common.page') }} {{ currentPage }} {{ t('common.of') }} {{ totalPages }}
            </span>
            <button
              @click="currentPage--"
              :disabled="currentPage === 1"
              class="btn-outline px-3 py-1.5 text-sm"
            >
              {{ t('common.previous') }}
            </button>
            <button
              @click="currentPage++"
              :disabled="currentPage >= totalPages"
              class="btn-outline px-3 py-1.5 text-sm"
            >
              {{ t('common.next') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Status Legend -->
    <div class="mt-4 bg-white border border-gray-200 rounded-lg p-4">
      <h4 class="text-xs font-medium text-gray-700 uppercase tracking-wider mb-3">
        {{ t('propertyTax.records.statusLegend') }}
      </h4>
      <div class="flex flex-wrap gap-6 text-sm">
        <span class="inline-flex items-center text-gray-700">
          <span class="w-5 h-5 rounded bg-green-500 text-white flex items-center justify-center text-xs mr-2">
            <CheckIcon class="h-3 w-3" />
          </span>
          <span><span class="font-medium">{{ t('propertyTax.status.paid') }}</span> - {{ t('propertyTax.statusDescription.paid') }}</span>
        </span>
        <span class="inline-flex items-center text-gray-700">
          <span class="w-5 h-5 rounded bg-yellow-500 text-white flex items-center justify-center text-xs font-bold mr-2">!</span>
          <span><span class="font-medium">{{ t('propertyTax.status.due') }}</span> - {{ t('propertyTax.statusDescription.due') }}</span>
        </span>
        <span class="inline-flex items-center text-gray-700">
          <span class="w-5 h-5 rounded bg-red-500 text-white flex items-center justify-center text-xs font-bold mr-2">!</span>
          <span><span class="font-medium">{{ t('propertyTax.status.overdue') }}</span> - {{ t('propertyTax.statusDescription.overdue') }}</span>
        </span>
        <span class="inline-flex items-center text-gray-700">
          <span class="w-5 h-5 rounded bg-orange-500 text-white flex items-center justify-center text-xs font-bold mr-2">A</span>
          <span><span class="font-medium">{{ t('propertyTax.status.arrears') }}</span> - {{ t('propertyTax.statusDescription.arrears') }}</span>
        </span>
        <span class="inline-flex items-center text-gray-700">
          <ScaleIcon class="h-5 w-5 text-amber-600 mr-2" />
          <span><span class="font-medium">{{ t('propertyTax.status.legal') }}</span> - {{ t('propertyTax.statusDescription.legal') }}</span>
        </span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  MagnifyingGlassIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  ChartBarIcon,
  EyeIcon,
  ScaleIcon,
  XMarkIcon,
  DocumentTextIcon,
  CheckIcon,
  PlusIcon,
  TrashIcon,
  ChevronDownIcon,
  ArrowsRightLeftIcon,
  LockClosedIcon
} from '@heroicons/vue/24/outline'
import InstallmentStatusCell from '../components/InstallmentStatusCell.vue'
import CreateTaxRecordModal from '../components/CreateTaxRecordModal.vue'
import BulkImportWizard from '@/features/import/components/BulkImportWizard.vue'
import propertyTaxApi, { type TaxDeclaration } from '@/services/propertyTaxApi'
import { ownerService } from '@/services/ownerService'
import { useToast } from '@/composables/useToast'
import { formatMoney } from '@/utils/currency'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const toast = useToast()

// Owner name lookup map
const ownerNameMap = ref<Map<string, string>>(new Map())

// State
const loading = ref(false)
const selectedYear = ref(new Date().getFullYear())
const currentPage = ref(1)
const pageSize = ref(20)
const declarations = ref<TaxDeclaration[]>([])
const taxCenters = ref<string[]>([])
const showCreateModal = ref(false)
const showImportWizard = ref(false)
const showDeleteModal = ref(false)
const showBulkMenu = ref(false)
const bulkMenuRef = ref<HTMLElement | null>(null)
const declarationToDelete = ref<TaxDeclaration | null>(null)
const deleting = ref(false)

// Filters
const filters = ref({
  search: '',
  status: '',
  taxCenter: '',
  quarter: '',
  legalStatus: ''
})

// Available years
const availableYears = computed(() => {
  const currentYear = new Date().getFullYear()
  return Array.from({ length: 5 }, (_, i) => currentYear - i)
})

// Computed
const hasActiveFilters = computed(() => {
  return filters.value.status || filters.value.taxCenter || filters.value.quarter || filters.value.legalStatus
})

const filteredDeclarations = computed(() => {
  let result = declarations.value

  // Search filter
  if (filters.value.search) {
    const search = filters.value.search.toLowerCase()
    result = result.filter(d =>
      matchesSearch(d.ownerName, search) ||
      matchesSearch(d.propertyName, search) ||
      matchesSearch(d.propertyCode, search) ||
      matchesSearch(d.taxCenter, search) ||
      matchesSearch(d.accountNumber, search)
    )
  }

  // Status filter
  if (filters.value.status) {
    result = result.filter(d => getOverallStatus(d) === filters.value.status)
  }

  // Tax center filter
  if (filters.value.taxCenter) {
    result = result.filter(d => d.taxCenter === filters.value.taxCenter)
  }

  // Quarter filter - show records where the selected quarter has a specific status
  if (filters.value.quarter) {
    const quarterIndex = parseInt(filters.value.quarter) - 1
    result = result.filter(d => {
      const installment = d.installments?.[quarterIndex]
      return installment && getInstallmentStatus(installment) !== 'future'
    })
  }

  // Legal status filter
  if (filters.value.legalStatus) {
    if (filters.value.legalStatus === 'none') {
      result = result.filter(d => !d.hasLegalProceeding)
    } else {
      result = result.filter(d => d.hasLegalProceeding && d.legalProceedingType === filters.value.legalStatus)
    }
  }

  // Sort alphabetically by owner name to group properties by owner
  result = [...result].sort((a, b) => {
    const nameA = (a.ownerName || a.ownerCode || '').toLowerCase()
    const nameB = (b.ownerName || b.ownerCode || '').toLowerCase()
    return nameA.localeCompare(nameB)
  })

  return result
})

// Map to track owner group colors for visual grouping
const ownerGroupMap = computed(() => {
  const map = new Map<string, number>()
  let currentGroup = 0
  let lastOwnerName = ''

  for (const d of filteredDeclarations.value) {
    const ownerName = d.ownerName || d.ownerCode || d.id
    if (ownerName !== lastOwnerName) {
      currentGroup++
      lastOwnerName = ownerName
    }
    map.set(d.id, currentGroup)
  }
  return map
})

// Get row class for owner grouping visual
function getOwnerGroupClass(declaration: TaxDeclaration): string {
  const groupNum = ownerGroupMap.value.get(declaration.id) || 0
  // Alternate between two subtle background colors
  return groupNum % 2 === 0 ? 'bg-white' : 'bg-blue-50/40'
}

// Check if this row is the first in its owner group
function isFirstInOwnerGroup(declaration: TaxDeclaration, index: number): boolean {
  if (index === 0) return true
  const prevDeclaration = paginatedDeclarations.value[index - 1]
  if (!prevDeclaration) return true
  const currentOwner = declaration.ownerName || declaration.ownerCode
  const prevOwner = prevDeclaration.ownerName || prevDeclaration.ownerCode
  return currentOwner !== prevOwner
}

// Count properties for an owner by name
function getOwnerPropertyCount(ownerName: string): number {
  return filteredDeclarations.value.filter(d =>
    (d.ownerName || d.ownerCode) === ownerName
  ).length
}

const paginatedDeclarations = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return filteredDeclarations.value.slice(start, end)
})

const totalPages = computed(() => {
  return Math.ceil(filteredDeclarations.value.length / pageSize.value)
})

const statusCounts = computed(() => {
  return filteredDeclarations.value.reduce(
    (acc, d) => {
      const status = getOverallStatus(d)
      if (status === 'paid') acc.paid++
      else if (status === 'partial') acc.partial++
      else if (status === 'overdue') acc.overdue++
      return acc
    },
    { paid: 0, partial: 0, overdue: 0 }
  )
})

// Methods
function truncateText(text: string | undefined, maxLength: number): string {
  if (!text) return ''
  if (text.length <= maxLength) return text
  return text.substring(0, maxLength - 1) + '…'
}

// Format account number for masked display
// Uses accountNumberLast4 from backend for proper masked display
function formatAccountNumber(declaration: TaxDeclaration): { display: string; hasNumber: boolean; last4: string } {
  // Check if account has a number
  if (!declaration.hasAccountNumber && !declaration.accountNumber) {
    return { display: '', hasNumber: false, last4: '' }
  }

  // If we have the last 4 digits from the backend, use them
  if (declaration.accountNumberLast4) {
    return {
      display: '****' + declaration.accountNumberLast4,
      hasNumber: true,
      last4: declaration.accountNumberLast4
    }
  }

  // If we have a masked account number from backend (****XXXX format)
  if (declaration.accountNumber) {
    // Extract last 4 if in ****XXXX format
    const match = declaration.accountNumber.match(/\*+(.{1,4})$/)
    if (match) {
      return {
        display: declaration.accountNumber,
        hasNumber: true,
        last4: match[1]
      }
    }
    // If just asterisks, indicate account exists
    if (declaration.accountNumber.match(/^\*+$/)) {
      return {
        display: '****••••',
        hasNumber: true,
        last4: ''
      }
    }
    return {
      display: declaration.accountNumber,
      hasNumber: true,
      last4: declaration.accountNumber.slice(-4)
    }
  }

  return { display: '', hasNumber: false, last4: '' }
}

// Copy text to clipboard
async function copyToClipboard(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    toast.success(t('common.copiedToClipboard'))
  } catch (err) {
    console.error('Failed to copy:', err)
    toast.error(t('common.copyFailed'))
  }
}

// formatMoney imported from @/utils/currency

function getOverallStatus(declaration: TaxDeclaration): string {
  if (!declaration.installments || declaration.installments.length === 0) {
    return 'due'
  }

  const now = new Date()
  let hasPaid = false
  let hasOverdue = false
  let hasDue = false

  for (const inst of declaration.installments) {
    const status = getInstallmentStatus(inst)
    if (status === 'paid') hasPaid = true
    else if (status === 'overdue') hasOverdue = true
    else if (status === 'due') hasDue = true
  }

  if (hasOverdue) return 'overdue'
  if (hasDue) return hasPaid ? 'partial' : 'due'
  if (hasPaid) return 'paid'
  return 'due'
}

function getInstallmentStatus(installment: any): string {
  if (!installment) return 'future'

  const now = new Date()
  const dueDate = new Date(installment.due_date)
  const paidAmount = installment.paid_amount?.amount || installment.paid || 0
  const targetAmount = installment.amount?.amount || installment.target || 0

  if (paidAmount >= targetAmount) return 'paid'
  if (dueDate < now) return 'overdue'
  if (paidAmount > 0) return 'partial'

  // Check if due date is within next 30 days
  const daysUntilDue = Math.ceil((dueDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
  if (daysUntilDue <= 30) return 'due'

  return 'future'
}

async function fetchDeclarations() {
  loading.value = true
  try {
    // Fetch declarations and owners in parallel
    const [declarationsResponse, ownersResponse] = await Promise.all([
      propertyTaxApi.listDeclarations({
        year: selectedYear.value,
        limit: 1000,
        offset: 0
      }),
      ownerService.getOwners({ page: 1, limit: 500 })
    ])

    // Build owner lookup map
    ownerNameMap.value.clear()
    for (const owner of ownersResponse.owners || []) {
      const firstName = owner.first_name || ''
      const lastName = owner.last_name || ''
      const companyName = owner.company_name || ''
      const displayName = companyName || `${lastName} ${firstName}`.trim() || 'Unknown Owner'
      ownerNameMap.value.set(owner.id, displayName)
      // Also map by owner_code if available
      if (owner.owner_code) {
        ownerNameMap.value.set(owner.owner_code, displayName)
      }
    }

    let allDeclarations: TaxDeclaration[] = []

    if (declarationsResponse.data?.declarations) {
      allDeclarations = [...declarationsResponse.data.declarations]
    }

    // Note: PropertyTaxAccounts are NOT included here as they are account registrations,
    // not imported tax records. They should be viewed in the Tax Accounts section.
    // Only actual tax declarations from imports or manual creation are shown here.
    // Enrich declarations with owner names from lookup map
    declarations.value = allDeclarations.map(d => {
      const enriched = { ...d }

      // Use backend-provided owner_name first, then fallback to lookup
      if (d.owner_name) {
        enriched.ownerName = d.owner_name
      } else if (d.ownerCode && ownerNameMap.value.has(d.ownerCode)) {
        enriched.ownerName = ownerNameMap.value.get(d.ownerCode) || d.ownerName
      } else if (d.owner_code && ownerNameMap.value.has(d.owner_code)) {
        enriched.ownerName = ownerNameMap.value.get(d.owner_code) || d.ownerName
        enriched.ownerCode = d.owner_code
      }

      // Ensure ownerCode is set for display
      if (!enriched.ownerCode && d.owner_code) {
        enriched.ownerCode = d.owner_code
      }

      // Set property info from backend if available
      if (d.property_id) {
        enriched.propertyId = d.property_id
      }
      if (d.property_code && !enriched.propertyCode) {
        enriched.propertyCode = d.property_code
      }
      if (d.property_name && !enriched.propertyName) {
        enriched.propertyName = d.property_name
      }

      // Ensure taxCenter is set (handle both snake_case and camelCase)
      if (!enriched.taxCenter) {
        enriched.taxCenter = (d as any).tax_center || (d as any).taxCenter || ''
      }

      // Ensure account number fields are set (handle both snake_case and camelCase)
      if (!enriched.accountNumber) {
        enriched.accountNumber = (d as any).account_number || (d as any).accountNumber || ''
      }
      if (enriched.hasAccountNumber === undefined) {
        enriched.hasAccountNumber = (d as any).has_account_number || (d as any).hasAccountNumber || false
      }
      if (!enriched.accountNumberLast4) {
        enriched.accountNumberLast4 = (d as any).account_number_last4 || (d as any).accountNumberLast4 || ''
      }

      return enriched
    })

    // Extract unique tax centers for filter dropdown
    const centers = new Set<string>()
    declarations.value.forEach(d => {
      if (d.taxCenter) centers.add(d.taxCenter)
    })
    taxCenters.value = Array.from(centers).sort()
  } catch (error) {
    console.error('Failed to fetch declarations:', error)
    declarations.value = []
  } finally {
    loading.value = false
  }
}

let searchTimeout: ReturnType<typeof setTimeout> | null = null
function debouncedSearch() {
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    currentPage.value = 1
  }, 300)
}

function clearFilters() {
  filters.value = {
    search: '',
    status: '',
    taxCenter: '',
    quarter: '',
    legalStatus: ''
  }
  currentPage.value = 1
}

function viewDeclaration(declaration: TaxDeclaration) {
  // Check if this is a PropertyTaxAccount-based record (synthetic ID with acct- prefix)
  if (declaration.id.startsWith('acct-')) {
    // Navigate to tax account detail instead
    const accountId = declaration.id.replace('acct-', '')
    router.push({
      name: 'property-tax-account-detail',
      params: { id: accountId },
      query: { year: selectedYear.value }
    })
  } else {
    // Normal declaration - navigate to declaration detail with year preserved
    router.push({
      name: 'property-tax-declaration-detail',
      params: { id: declaration.id },
      query: { year: selectedYear.value }
    })
  }
}

function exportRecords() {
  // TODO: Implement export functionality
  console.log('Export records for year:', selectedYear.value)
}

function generateReport() {
  // TODO: Navigate to report generation
  console.log('Generate report for year:', selectedYear.value)
}

function handleRecordCreated() {
  // Close modal and refresh the list
  showCreateModal.value = false
  fetchDeclarations()
}

function handleImportCompleted() {
  // Close modal and refresh the list
  showImportWizard.value = false
  fetchDeclarations()
}

// Delete handlers
function confirmDelete(declaration: TaxDeclaration) {
  declarationToDelete.value = declaration
  showDeleteModal.value = true
}

async function deleteDeclaration() {
  if (!declarationToDelete.value) return

  deleting.value = true
  try {
    // Extract the actual ID (might be prefixed with 'acct-' for PropertyTaxAccounts)
    const id = declarationToDelete.value.id
    const actualId = id.startsWith('acct-') ? id.replace('acct-', '') : id

    await propertyTaxApi.deleteTaxDeclaration(actualId)

    // Remove from local list
    declarations.value = declarations.value.filter(d => d.id !== declarationToDelete.value?.id)

    // Close modal
    showDeleteModal.value = false
    declarationToDelete.value = null
  } catch (error) {
    console.error('Failed to delete declaration:', error)
    // Could add toast notification here
  } finally {
    deleting.value = false
  }
}

// Watchers
watch(selectedYear, () => {
  currentPage.value = 1
  fetchDeclarations()
})

// Close bulk menu when clicking outside
function handleClickOutside(event: MouseEvent) {
  if (bulkMenuRef.value && !bulkMenuRef.value.contains(event.target as Node)) {
    showBulkMenu.value = false
  }
}

// Lifecycle
onMounted(() => {
  // Restore year from query param if present
  const yearParam = route.query.year
  if (yearParam) {
    const parsedYear = parseInt(yearParam as string)
    if (!isNaN(parsedYear) && parsedYear >= 2020 && parsedYear <= 2030) {
      selectedYear.value = parsedYear
    }
  }
  fetchDeclarations()
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.text-xxs {
  font-size: 0.65rem;
  line-height: 1rem;
}

.btn-primary {
  @apply inline-flex items-center px-4 py-2 text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2;
}
</style>
