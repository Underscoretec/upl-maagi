<template>
  <div class="p-6">
    <!-- Header with Year Selector -->
    <div class="mb-6 flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">
          {{ t('propertyTax.dashboard.title') }} - {{ selectedYear }}
        </h1>
        <p class="mt-1 text-sm text-gray-500">
          {{ t('propertyTax.dashboard.subtitle') }}
        </p>
      </div>
      <div class="flex items-center space-x-4">
        <!-- Year selector with preset years and custom input -->
        <div class="flex items-center space-x-2">
          <select
            v-model="yearSelectMode"
            class="block rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            @change="handleYearModeChange"
          >
            <option v-for="year in availableYears" :key="year" :value="year">
              {{ year }}
            </option>
            <option value="custom">{{ t('propertyTax.dashboard.customYear') }}</option>
          </select>
          <!-- Custom year input (shown when custom option selected) -->
          <input
            v-if="showCustomYearInput"
            v-model.number="customYearInput"
            type="number"
            min="2000"
            :max="new Date().getFullYear()"
            placeholder="YYYY"
            class="w-24 rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
            @keyup.enter="applyCustomYear"
            @blur="applyCustomYear"
          />
          <button
            v-if="showCustomYearInput"
            @click="applyCustomYear"
            class="inline-flex items-center px-2 py-1 text-xs font-medium text-blue-600 hover:text-blue-800"
          >
            {{ t('common.apply') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Import Wizard Modal -->
    <BulkImportWizard
      :is-open="showImportWizard"
      :allowed-types="['tax_records']"
      initial-type="tax_records"
      @update:is-open="showImportWizard = $event"
      @import-completed="handleImportCompleted"
    />

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center h-64">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
    </div>

    <template v-else>
      <!-- Quarterly Payment Status Cards (PRD: March 15, June 15, Sept 15, Dec 15) -->
      <div class="mb-8">
        <h2 class="text-lg font-medium text-gray-900 mb-4">
          {{ t('propertyTax.dashboard.quarterlyStatus') }}
        </h2>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <div
            v-for="quarter in quarterlyCards"
            :key="quarter.quarter"
            :class="[
              'rounded-lg border-2 p-4',
              quarter.borderClass
            ]"
          >
            <div class="flex items-center justify-between mb-3">
              <h3 class="text-sm font-semibold text-gray-900">
                Q{{ quarter.quarter }} - {{ quarter.label }}
              </h3>
              <span :class="['text-xs font-medium px-2 py-1 rounded-full', quarter.statusClass]">
                {{ quarter.statusLabel }}
              </span>
            </div>

            <div class="space-y-2">
              <div class="flex items-center text-sm">
                <CheckCircleIcon class="h-4 w-4 text-green-500 mr-2" />
                <span class="text-gray-600">{{ quarter.paid }} {{ t('propertyTax.dashboard.paid') }}</span>
              </div>
              <div v-if="quarter.partial > 0" class="flex items-center text-sm">
                <ExclamationTriangleIcon class="h-4 w-4 text-orange-500 mr-2" />
                <span class="text-gray-600">{{ quarter.partial }} {{ t('propertyTax.dashboard.partial') }}</span>
              </div>
              <div v-if="quarter.overdue > 0" class="flex items-center text-sm">
                <XCircleIcon class="h-4 w-4 text-red-500 mr-2" />
                <span class="text-gray-600">{{ quarter.overdue }} {{ t('propertyTax.dashboard.overdue') }}</span>
              </div>
              <div v-if="quarter.pending > 0" class="flex items-center text-sm">
                <ClockIcon class="h-4 w-4 text-yellow-500 mr-2" />
                <span class="text-gray-600">{{ quarter.pending }} {{ t('propertyTax.dashboard.pending') }}</span>
              </div>
            </div>

            <div class="mt-3 pt-3 border-t border-gray-200">
              <div class="flex items-center justify-between">
                <span class="text-xs text-gray-500">{{ t('propertyTax.dashboard.collectionRate') }}</span>
                <span class="text-sm font-semibold" :class="quarter.rateClass">
                  {{ quarter.collectionRate }}%
                </span>
              </div>
              <div class="mt-1 w-full bg-gray-200 rounded-full h-2">
                <div
                  class="h-2 rounded-full transition-all duration-300"
                  :class="quarter.progressClass"
                  :style="{ width: `${quarter.collectionRate}%` }"
                ></div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Main Content Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Left Column: Annual Summary -->
        <div class="lg:col-span-2 space-y-6">
          <!-- Annual Summary Card -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('propertyTax.dashboard.annualSummary') }}
              </h3>
            </div>
            <div class="p-6">
              <div class="grid grid-cols-2 md:grid-cols-3 gap-6">
                <div>
                  <dt class="text-sm font-medium text-gray-500">
                    {{ t('propertyTax.dashboard.totalTaxDue') }}
                  </dt>
                  <dd class="mt-1 text-2xl font-semibold text-gray-900">
                    {{ formatCurrency(summary.totalAssessed) }}
                  </dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">
                    {{ t('propertyTax.dashboard.totalCollected') }}
                  </dt>
                  <dd class="mt-1 text-2xl font-semibold text-green-600">
                    {{ formatCurrency(summary.totalCollected) }}
                  </dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">
                    {{ t('propertyTax.dashboard.outstanding') }}
                  </dt>
                  <dd class="mt-1 text-2xl font-semibold text-red-600">
                    {{ formatCurrency(summary.outstanding) }}
                  </dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">
                    {{ t('propertyTax.dashboard.penaltiesApplied') }}
                  </dt>
                  <dd class="mt-1 text-xl font-semibold text-orange-600">
                    {{ formatCurrency(summary.penaltiesApplied) }}
                  </dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">
                    {{ t('propertyTax.dashboard.collectionRate') }}
                  </dt>
                  <dd class="mt-1 text-xl font-semibold text-blue-600">
                    {{ collectionRate }}%
                  </dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">
                    {{ t('propertyTax.dashboard.propertiesTracked') }}
                  </dt>
                  <dd class="mt-1 text-xl font-semibold text-gray-900">
                    {{ summary.propertiesTracked }}
                  </dd>
                </div>
              </div>

              <div class="mt-6">
                <router-link
                  :to="{ name: 'property-tax-reports' }"
                  class="inline-flex items-center text-sm font-medium text-blue-600 hover:text-blue-500"
                >
                  <DocumentChartBarIcon class="h-4 w-4 mr-1" />
                  {{ t('propertyTax.actions.generateReport') }}
                </router-link>
              </div>
            </div>
          </div>

          <!-- Properties by Payment Status -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('propertyTax.dashboard.propertiesByStatus') }}
              </h3>
              <router-link
                :to="{ name: 'property-tax-declarations' }"
                class="text-sm font-medium text-blue-600 hover:text-blue-500"
              >
                {{ t('common.viewAll') }}
              </router-link>
            </div>
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.dashboard.status') }}
                    </th>
                    <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.dashboard.count') }}
                    </th>
                    <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.dashboard.amountDue') }}
                    </th>
                    <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.dashboard.amountPaid') }}
                    </th>
                    <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.dashboard.remaining') }}
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <tr v-for="row in statusSummaryRows" :key="row.status">
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="flex items-center">
                        <span :class="['w-2 h-2 rounded-full mr-2', row.dotClass]"></span>
                        <span class="text-sm font-medium text-gray-900">{{ row.label }}</span>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm text-gray-900">
                      {{ row.count }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm text-gray-900">
                      {{ formatCurrency(row.amountDue) }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm text-green-600">
                      {{ formatCurrency(row.amountPaid) }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm text-red-600">
                      {{ formatCurrency(row.remaining) }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Recent Tax Records -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200 flex items-center justify-between">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('propertyTax.dashboard.recentRecords') }}
              </h3>
              <router-link
                :to="{ name: 'property-tax-declarations' }"
                class="text-sm font-medium text-blue-600 hover:text-blue-500"
              >
                {{ t('common.viewAll') }}
              </router-link>
            </div>
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.record.owner') }}
                    </th>
                    <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.record.annualTax') }}
                    </th>
                    <th class="px-6 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Q1
                    </th>
                    <th class="px-6 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Q2
                    </th>
                    <th class="px-6 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Q3
                    </th>
                    <th class="px-6 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Q4
                    </th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('common.actionsTitle') }}
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <tr
                    v-for="record in recentRecords"
                    :key="record.id"
                    class="hover:bg-gray-50 cursor-pointer"
                    @click="navigateToRecord(record.id)"
                  >
                    <td class="px-6 py-4 whitespace-nowrap">
                      <div class="text-sm font-medium text-gray-900">{{ titledName(record.ownerName, record.ownerSalutation, t) }}</div>
                      <div class="text-xs text-gray-500">{{ record.filingReference }}</div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-right text-sm text-gray-900">
                      {{ formatCurrency(record.totalDue) }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-center">
                      <InstallmentStatusBadge :status="record.q1Status" :show-icon="true" />
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-center">
                      <InstallmentStatusBadge :status="record.q2Status" :show-icon="true" />
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-center">
                      <InstallmentStatusBadge :status="record.q3Status" :show-icon="true" />
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-center">
                      <InstallmentStatusBadge :status="record.q4Status" :show-icon="true" />
                    </td>
                    <td class="px-4 py-4 whitespace-nowrap text-center" @click.stop>
                      <div class="flex items-center justify-center space-x-1">
                        <button
                          @click="navigateToRecord(record.id)"
                          class="p-1.5 text-gray-500 hover:text-blue-600 hover:bg-blue-50 rounded"
                          :title="t('common.view')"
                        >
                          <EyeIcon class="h-4 w-4" />
                        </button>
                        <button
                          v-if="canManageTax"
                          @click="editRecord(record.id)"
                          class="p-1.5 text-gray-500 hover:text-green-600 hover:bg-green-50 rounded"
                          :title="t('common.edit')"
                        >
                          <PencilSquareIcon class="h-4 w-4" />
                        </button>
                        <button
                          v-if="canManageTax"
                          @click="confirmDeleteRecord(record)"
                          class="p-1.5 text-gray-500 hover:text-red-600 hover:bg-red-50 rounded"
                          :title="t('common.delete')"
                        >
                          <TrashIcon class="h-4 w-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                  <tr v-if="recentRecords.length === 0">
                    <td colspan="7" class="px-6 py-8 text-center text-sm text-gray-500">
                      {{ t('propertyTax.messages.noRecords') }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Right Column: Urgent Attention & Quick Actions -->
        <div class="space-y-6">
          <!-- Urgent Attention Required -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('propertyTax.dashboard.urgentAttention') }}
              </h3>
            </div>
            <div class="p-6 space-y-4">
              <!-- Legal Proceedings Alert -->
              <div
                v-if="urgentAlerts.legalProceedings > 0"
                class="flex items-start p-3 bg-red-50 rounded-lg border border-red-200"
              >
                <ScaleIcon class="h-5 w-5 text-red-500 mt-0.5 mr-3 flex-shrink-0" />
                <div>
                  <p class="text-sm font-medium text-red-800">
                    {{ t('propertyTax.dashboard.legalProceedings') }} ({{ urgentAlerts.legalProceedings }})
                  </p>
                  <p class="text-xs text-red-600 mt-1">
                    {{ t('propertyTax.dashboard.legalProceedingsDesc') }}
                  </p>
                  <router-link
                    :to="{ name: 'property-tax-legal-proceedings' }"
                    class="text-xs font-medium text-red-700 hover:text-red-800 mt-2 inline-block"
                  >
                    {{ t('common.viewAll') }} &rarr;
                  </router-link>
                </div>
              </div>

              <!-- Overdue Payments Alert -->
              <div
                v-if="urgentAlerts.overduePayments > 0"
                class="flex items-start p-3 bg-orange-50 rounded-lg border border-orange-200"
              >
                <ExclamationTriangleIcon class="h-5 w-5 text-orange-500 mt-0.5 mr-3 flex-shrink-0" />
                <div>
                  <p class="text-sm font-medium text-orange-800">
                    {{ t('propertyTax.dashboard.overduePayments') }} ({{ urgentAlerts.overduePayments }})
                  </p>
                  <p class="text-xs text-orange-600 mt-1">
                    {{ t('propertyTax.dashboard.total') }}: {{ formatCurrency(urgentAlerts.overdueAmount) }}
                  </p>
                  <router-link
                    :to="{ name: 'property-tax-declarations', query: { status: 'overdue' } }"
                    class="text-xs font-medium text-orange-700 hover:text-orange-800 mt-2 inline-block"
                  >
                    {{ t('common.viewAll') }} &rarr;
                  </router-link>
                </div>
              </div>

              <!-- Upcoming Deadlines Alert -->
              <div
                v-if="urgentAlerts.upcomingDeadlines > 0"
                class="flex items-start p-3 bg-yellow-50 rounded-lg border border-yellow-200"
              >
                <ClockIcon class="h-5 w-5 text-yellow-500 mt-0.5 mr-3 flex-shrink-0" />
                <div>
                  <p class="text-sm font-medium text-yellow-800">
                    {{ t('propertyTax.dashboard.upcomingDeadlines') }} ({{ urgentAlerts.upcomingDeadlines }})
                  </p>
                  <p class="text-xs text-yellow-600 mt-1">
                    {{ nextDeadlineLabel }}
                  </p>
                </div>
              </div>

              <!-- No Alerts -->
              <div v-if="!hasUrgentAlerts" class="text-center py-4">
                <CheckCircleIcon class="h-12 w-12 text-green-400 mx-auto mb-2" />
                <p class="text-sm text-gray-500">
                  {{ t('propertyTax.dashboard.noUrgentItems') }}
                </p>
              </div>
            </div>
          </div>

          <!-- Quick Actions -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('common.quickActions') }}
              </h3>
            </div>
            <div class="p-6 space-y-3">
              <button
                @click="showImportWizard = true"
                class="w-full flex items-center justify-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700"
              >
                <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
                {{ t('propertyTax.actions.importRecords') }}
              </button>

              <router-link
                :to="{ name: 'property-tax-reports' }"
                class="w-full flex items-center justify-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
              >
                <DocumentChartBarIcon class="h-4 w-4 mr-2" />
                {{ t('propertyTax.actions.generateReports') }}
              </router-link>

              <router-link
                :to="{ name: 'property-tax-legal-proceedings' }"
                class="w-full flex items-center justify-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
              >
                <ScaleIcon class="h-4 w-4 mr-2" />
                {{ t('propertyTax.legalProceedings') }}
              </router-link>

              <router-link
                :to="{ name: 'property-tax-amending-declarations' }"
                class="w-full flex items-center justify-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
              >
                <DocumentTextIcon class="h-4 w-4 mr-2" />
                {{ t('propertyTax.actions.amendments') }}
              </router-link>
            </div>
          </div>

          <!-- Upcoming Deadlines List -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('propertyTax.dashboard.nextDeadlines') }}
              </h3>
            </div>
            <div class="p-6">
              <div v-if="upcomingDeadlines.length > 0" class="space-y-3">
                <div
                  v-for="deadline in upcomingDeadlines"
                  :key="deadline.id"
                  class="flex items-center justify-between p-3 bg-gray-50 rounded-lg"
                >
                  <div>
                    <p class="text-sm font-medium text-gray-900">
                      {{ deadline.propertyName }}
                    </p>
                    <p class="text-xs text-gray-500">
                      {{ formatCurrency(deadline.amount) }}
                    </p>
                  </div>
                  <div class="text-right">
                    <p class="text-sm font-medium" :class="deadline.daysRemaining <= 7 ? 'text-red-600' : 'text-yellow-600'">
                      {{ formatDate(deadline.dueDate) }}
                    </p>
                    <p class="text-xs" :class="deadline.daysRemaining <= 7 ? 'text-red-500' : 'text-yellow-500'">
                      {{ deadline.daysRemaining }} {{ t('propertyTax.dashboard.daysLeft') }}
                    </p>
                  </div>
                </div>
              </div>
              <div v-else class="text-center py-4 text-sm text-gray-500">
                {{ t('propertyTax.dashboard.noUpcomingDeadlines') }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- Delete Confirmation Modal -->
    <div v-if="showDeleteModal" class="fixed inset-0 z-50 flex items-center justify-center">
      <div class="fixed inset-0 bg-black/50" @click="showDeleteModal = false"></div>
      <div class="relative bg-white rounded-lg shadow-xl p-6 w-full max-w-md mx-4">
        <h3 class="text-lg font-semibold text-gray-900 mb-4">
          {{ t('propertyTax.records.deleteConfirm.title') }}
        </h3>
        <p class="text-sm text-gray-600 mb-6">
          {{ t('propertyTax.records.deleteConfirm.message', { owner: recordToDelete?.ownerName }) }}
        </p>
        <div class="flex justify-end space-x-3">
          <button
            @click="showDeleteModal = false"
            class="px-4 py-2 text-sm font-medium text-gray-700 bg-gray-100 hover:bg-gray-200 rounded-md"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            @click="deleteRecord"
            :disabled="deleting"
            class="px-4 py-2 text-sm font-medium text-white bg-red-600 hover:bg-red-700 rounded-md disabled:opacity-50"
          >
            <span v-if="deleting">{{ t('common.deleting') }}...</span>
            <span v-else>{{ t('common.delete') }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTaxPermissions } from '../composables/useTaxPermissions'
import { titledName } from '@/utils/partyName'
import { useRouter } from 'vue-router'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import {
  DocumentTextIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  ClockIcon,
  DocumentChartBarIcon,
  ScaleIcon,
  ArrowDownTrayIcon,
  EyeIcon,
  PencilSquareIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import { propertyTaxApi, type TaxDashboardSummary, type TaxDeclarationWithInstallments } from '@/services/propertyTaxApi'
import InstallmentStatusBadge from '@/components/tax/InstallmentStatusBadge.vue'
import BulkImportWizard from '@/features/import/components/BulkImportWizard.vue'

const { t, locale } = useI18n()
const { canManageTax } = useTaxPermissions()
const router = useRouter()

// State
const selectedYear = ref(new Date().getFullYear())
const isLoading = ref(false)
const dashboardData = ref<TaxDashboardSummary | null>(null)
const declarations = ref<TaxDeclarationWithInstallments[]>([])
const showImportWizard = ref(false)

// Delete modal state
const showDeleteModal = ref(false)
const recordToDelete = ref<{ id: string; ownerName: string } | null>(null)
const deleting = ref(false)

// Available years for selector (last 5 years)
const availableYears = computed(() => {
  const currentYear = new Date().getFullYear()
  return [currentYear, currentYear - 1, currentYear - 2, currentYear - 3, currentYear - 4]
})

// Year selection mode and custom year input
const yearSelectMode = ref<number | 'custom'>(new Date().getFullYear())
const customYearInput = ref<number | null>(null)
const showCustomYearInput = computed(() => yearSelectMode.value === 'custom')

// Handle year mode change
function handleYearModeChange() {
  if (yearSelectMode.value !== 'custom') {
    selectedYear.value = yearSelectMode.value as number
  }
}

// Apply custom year
function applyCustomYear() {
  if (customYearInput.value && customYearInput.value >= 2000 && customYearInput.value <= new Date().getFullYear()) {
    selectedYear.value = customYearInput.value
  }
}

// Summary data
const summary = computed(() => {
  if (!dashboardData.value) {
    return {
      totalAssessed: 0,
      totalCollected: 0,
      outstanding: 0,
      penaltiesApplied: 0,
      propertiesTracked: 0
    }
  }
  return dashboardData.value
})

// Collection rate
const collectionRate = computed(() => {
  if (!summary.value.totalAssessed) return 0
  return Math.round((summary.value.totalCollected / summary.value.totalAssessed) * 100)
})

// Quarterly cards data
const quarterlyCards = computed(() => {
  const quarters = dashboardData.value?.quarterlyStatus || []
  const labels = ['MAR 15', 'JUN 15', 'SEP 15', 'DEC 15']
  const now = new Date()
  const currentQuarter = Math.ceil((now.getMonth() + 1) / 3)

  // If no data, return default empty quarters
  if (quarters.length === 0) {
    return labels.map((label, index) => ({
      quarter: index + 1,
      label,
      paid: 0,
      partial: 0,
      overdue: 0,
      pending: 0,
      total: 0,
      collectionRate: 0,
      statusLabel: index + 1 < currentQuarter ? '' : (index + 1 === currentQuarter ? 'Current' : 'Upcoming'),
      statusClass: 'bg-gray-100 text-gray-600',
      borderClass: 'border-gray-200 bg-gray-50',
      progressClass: 'bg-gray-400',
      rateClass: 'text-gray-500'
    }))
  }

  return quarters.map((q, index) => {
    const quarterNum = index + 1
    const paid = q.paid || 0
    const partial = q.partial || 0
    const overdue = q.overdue || 0
    const pending = q.pending || 0
    const total = paid + partial + overdue + pending
    const collectionRate = q.collectionRate || 0
    const isPast = quarterNum < currentQuarter
    const isCurrent = quarterNum === currentQuarter
    const isFuture = quarterNum > currentQuarter

    let statusLabel = ''
    let statusClass = ''
    let borderClass = ''
    let progressClass = ''
    let rateClass = ''

    if (isPast) {
      if (collectionRate >= 90) {
        statusLabel = t('propertyTax.dashboard.complete')
        statusClass = 'bg-green-100 text-green-800'
        borderClass = 'border-green-200 bg-green-50'
        progressClass = 'bg-green-500'
        rateClass = 'text-green-600'
      } else if (overdue > 0) {
        statusLabel = t('propertyTax.dashboard.hasOverdue')
        statusClass = 'bg-red-100 text-red-800'
        borderClass = 'border-red-200 bg-red-50'
        progressClass = 'bg-red-500'
        rateClass = 'text-red-600'
      } else {
        statusLabel = t('propertyTax.dashboard.inProgress')
        statusClass = 'bg-yellow-100 text-yellow-800'
        borderClass = 'border-yellow-200 bg-yellow-50'
        progressClass = 'bg-yellow-500'
        rateClass = 'text-yellow-600'
      }
    } else if (isCurrent) {
      statusLabel = t('propertyTax.dashboard.current')
      statusClass = 'bg-blue-100 text-blue-800'
      borderClass = 'border-blue-300 bg-blue-50'
      progressClass = 'bg-blue-500'
      rateClass = 'text-blue-600'
    } else {
      statusLabel = t('propertyTax.dashboard.upcoming')
      statusClass = 'bg-gray-100 text-gray-600'
      borderClass = 'border-gray-200 bg-gray-50'
      progressClass = 'bg-gray-400'
      rateClass = 'text-gray-500'
    }

    return {
      quarter: quarterNum,
      label: labels[index],
      paid,
      partial,
      overdue,
      pending,
      total,
      collectionRate,
      statusLabel,
      statusClass,
      borderClass,
      progressClass,
      rateClass
    }
  })
})

// Status summary rows for table
const statusSummaryRows = computed(() => {
  const quarters = dashboardData.value?.quarterlyStatus || []

  const totalPaid = quarters.reduce((sum, q) => sum + q.paid, 0)
  const totalPartial = quarters.reduce((sum, q) => sum + q.partial, 0)
  const totalOverdue = quarters.reduce((sum, q) => sum + q.overdue, 0)
  const totalPending = quarters.reduce((sum, q) => sum + q.pending, 0)

  // These are placeholder calculations - in real app, get from API
  const avgAmount = summary.value.totalAssessed / Math.max(summary.value.propertiesTracked, 1)

  return [
    {
      status: 'paid',
      label: t('propertyTax.status.paid'),
      dotClass: 'bg-green-500',
      count: totalPaid,
      amountDue: avgAmount * totalPaid,
      amountPaid: avgAmount * totalPaid,
      remaining: 0
    },
    {
      status: 'partial',
      label: t('propertyTax.status.partial'),
      dotClass: 'bg-orange-500',
      count: totalPartial,
      amountDue: avgAmount * totalPartial,
      amountPaid: avgAmount * totalPartial * 0.5,
      remaining: avgAmount * totalPartial * 0.5
    },
    {
      status: 'overdue',
      label: t('propertyTax.status.overdue'),
      dotClass: 'bg-red-500',
      count: totalOverdue,
      amountDue: avgAmount * totalOverdue,
      amountPaid: 0,
      remaining: avgAmount * totalOverdue
    },
    {
      status: 'pending',
      label: t('propertyTax.status.pending'),
      dotClass: 'bg-yellow-500',
      count: totalPending,
      amountDue: avgAmount * totalPending,
      amountPaid: 0,
      remaining: avgAmount * totalPending
    }
  ]
})

// Recent records with Q1-Q4 status
const recentRecords = computed(() => {
  return declarations.value.slice(0, 5).map(decl => {
    const installments = decl.installments || []
    const getQuarterStatus = (q: number): 'pending' | 'paid' | 'partial' | 'overdue' => {
      const inst = installments.find(i => (i.installmentNumber || i.installment_number) === q)
      return (inst?.status as 'pending' | 'paid' | 'partial' | 'overdue') || 'pending'
    }

    return {
      id: decl.id,
      ownerName: decl.ownerName || decl.owner_name || 'Unknown Owner',
      ownerSalutation: decl.ownerSalutation || decl.owner_salutation || '',
      filingReference: decl.filingReference || decl.filing_reference,
      totalDue: (decl.totalDue || decl.total_due)?.amount || 0,
      q1Status: getQuarterStatus(1),
      q2Status: getQuarterStatus(2),
      q3Status: getQuarterStatus(3),
      q4Status: getQuarterStatus(4)
    }
  })
})

// Urgent alerts
const urgentAlerts = computed(() => {
  const quarters = dashboardData.value?.quarterlyStatus || []
  const overdueCount = quarters.reduce((sum, q) => sum + q.overdue, 0)
  const pendingCount = quarters.reduce((sum, q) => sum + q.pending, 0)

  return {
    legalProceedings: 0, // TODO: Get from API
    overduePayments: overdueCount,
    overdueAmount: summary.value.outstanding,
    upcomingDeadlines: pendingCount
  }
})

const hasUrgentAlerts = computed(() => {
  return urgentAlerts.value.legalProceedings > 0 ||
         urgentAlerts.value.overduePayments > 0 ||
         urgentAlerts.value.upcomingDeadlines > 0
})

const nextDeadlineLabel = computed(() => {
  const now = new Date()
  const currentMonth = now.getMonth() + 1
  const deadlines = [
    { month: 3, label: 'March 15' },
    { month: 6, label: 'June 15' },
    { month: 9, label: 'September 15' },
    { month: 12, label: 'December 15' }
  ]
  const next = deadlines.find(d => d.month >= currentMonth) || deadlines[0]
  return `${t('propertyTax.dashboard.nextDeadline')}: ${next.label}`
})

// Upcoming deadlines
const upcomingDeadlines = computed(() => {
  const now = new Date()
  const deadlines: { id: string; propertyName: string; amount: number; dueDate: string; daysRemaining: number }[] = []

  declarations.value.forEach(decl => {
    const installments = decl.installments || []
    installments
      .filter(inst => {
        const instDueDate = inst.dueDate || inst.due_date
        return inst.status === 'pending' && instDueDate && new Date(instDueDate) > now
      })
      .forEach(inst => {
        const instDueDate = inst.dueDate || inst.due_date || ''
        const dueDate = new Date(instDueDate)
        const daysRemaining = Math.ceil((dueDate.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))

        deadlines.push({
          id: `${decl.id}-${inst.installmentNumber || inst.installment_number}`,
          propertyName: decl.ownerName || decl.owner_name || decl.filingReference || decl.filing_reference || 'Unknown',
          amount: inst.amount?.amount || 0,
          dueDate: instDueDate,
          daysRemaining
        })
      })
  })

  return deadlines.sort((a, b) => a.daysRemaining - b.daysRemaining).slice(0, 5)
})

// Load data from API
async function loadDashboardData() {
  isLoading.value = true
  try {
    const [dashboardResponse, declarationsResponse] = await Promise.all([
      propertyTaxApi.getTaxDashboardSummary(selectedYear.value),
      propertyTaxApi.getTaxDeclarations(selectedYear.value, 20, 0)
    ])

    dashboardData.value = dashboardResponse
    declarations.value = declarationsResponse?.declarations || []
  } catch (error) {
    console.error('Failed to load tax dashboard data:', error)
  } finally {
    isLoading.value = false
  }
}

// Watch for year changes
watch(selectedYear, () => {
  loadDashboardData()
})

// Navigation
function navigateToRecord(id: string) {
  router.push({ name: 'property-tax-declaration-detail', params: { id } })
}

// Edit record - navigate to edit view or detail view with edit mode
function editRecord(id: string) {
  // Navigate to declaration detail which has edit functionality
  router.push({ name: 'property-tax-declaration-detail', params: { id }, query: { edit: 'true' } })
}

// Confirm delete - show modal
function confirmDeleteRecord(record: { id: string; ownerName: string }) {
  recordToDelete.value = record
  showDeleteModal.value = true
}

// Delete record
async function deleteRecord() {
  if (!recordToDelete.value) return

  deleting.value = true
  try {
    await propertyTaxApi.deleteTaxDeclaration(recordToDelete.value.id)

    // Remove from local declarations list
    declarations.value = declarations.value.filter(d => d.id !== recordToDelete.value?.id)

    // Close modal
    showDeleteModal.value = false
    recordToDelete.value = null
  } catch (error) {
    console.error('Failed to delete record:', error)
  } finally {
    deleting.value = false
  }
}

// Handle import completion - reload dashboard data
function handleImportCompleted() {
  loadDashboardData()
}

// Formatting
function formatCurrency(amount: number | undefined | null): string {
  const safeAmount = amount ?? 0
  if (isNaN(safeAmount)) return formatCurrency(0)
  return new Intl.NumberFormat('fr-CI', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(safeAmount)
}

function formatDate(dateString: string | null | undefined): string {
  if (!dateString) return ''
  return formatCalendarDate(dateString, {
    locale: locale.value,
    format: { month: 'short', day: 'numeric', year: undefined },
  })
}

onMounted(() => {
  loadDashboardData()
})
</script>
