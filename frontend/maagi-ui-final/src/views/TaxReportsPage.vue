<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { taxApi } from '@/services/taxApi'
import type {
  CollectionSummaryReport,
  DelinquencyReport,
  PaymentTrendsReport,
  OwnerStatusReport,
  Money,
} from '@/types/tax'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import { FileBarChart, AlertTriangle, TrendingUp, Users } from 'lucide-vue-next'
import { useRolePermissions } from '@/composables/useRolePermissions'

const { t } = useTranslation()
const { record403Permission } = useRolePermissions()

type TabKey = 'collection' | 'delinquency' | 'trends' | 'owner-status'
const tabs = computed<{ key: TabKey; label: string }[]>(() => [
  { key: 'collection', label: t('tax.reports.tabs.collection', 'Collection summary') },
  { key: 'delinquency', label: t('tax.reports.tabs.delinquency', 'Delinquency') },
  { key: 'trends', label: t('tax.reports.tabs.trends', 'Payment trends') },
  { key: 'owner-status', label: t('tax.reports.tabs.ownerStatus', 'Owner status') },
])

const activeTab = ref<TabKey>('collection')
const selectedYear = ref(new Date().getFullYear())
const loading = ref(true)
const error = ref('')

const collectionReport = ref<CollectionSummaryReport | null>(null)
const delinquencyReport = ref<DelinquencyReport | null>(null)
const delinquencyError = ref('')
const trendsReport = ref<PaymentTrendsReport | null>(null)
const ownerReport = ref<OwnerStatusReport | null>(null)

const breadcrumbItems = computed(() => [
  { label: t('tax.propertyTax', 'Property tax'), to: { name: 'property-tax-dashboard' } },
  { label: t('tax.reports.title', 'Tax reports') },
])

function formatMoneyFromObj(m?: Money): string {
  if (!m) return '—'
  const cur = m.currency === 'XAF' ? 'XAF' : 'XOF'
  const f = String(Math.round(m.amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
  return (cur === 'XOF' || cur === 'XAF') ? `${f} FCFA` : `${f} ${cur}`
}

function formatAmountFromObj(m?: Money): string {
  if (!m) return '—'
  return String(Math.round(m.amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

const taxCurrency = computed(() => {
  const c = collectionReport.value?.total_assessed?.currency
  return c === 'XAF' ? 'XAF' : c || 'XOF'
})

function formatGeneratedAt(iso?: string): string {
  if (!iso) return ''
  try {
    return new Date(iso).toLocaleString(undefined, {
      dateStyle: 'medium',
      timeStyle: 'short',
    })
  } catch {
    return iso
  }
}

function formatDateOnly(iso?: string): string {
  if (!iso) return '—'
  try {
    return new Date(iso).toLocaleDateString(undefined, { dateStyle: 'short' })
  } catch {
    return iso
  }
}

async function loadCollection() {
  try {
    collectionReport.value = await taxApi.getCollectionSummary(selectedYear.value)
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('tax:read')
    collectionReport.value = null
  }
}

async function loadDelinquency() {
  delinquencyError.value = ''
  try {
    delinquencyReport.value = await taxApi.getDelinquencyReport(selectedYear.value)
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('tax:read')
    delinquencyReport.value = null
    delinquencyError.value = e instanceof Error ? (e as Error).message : t('tax.reports.reportUnavailable', 'Report temporarily unavailable')
  }
}

async function loadTrends() {
  try {
    trendsReport.value = await taxApi.getPaymentTrends(selectedYear.value)
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('tax:read')
    trendsReport.value = null
  }
}

async function loadOwnerStatus() {
  try {
    ownerReport.value = await taxApi.getOwnerStatusReport(selectedYear.value, { limit: 100, offset: 0 })
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('tax:read')
    ownerReport.value = null
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    await Promise.all([
      loadCollection(),
      loadDelinquency(),
      loadTrends(),
      loadOwnerStatus(),
    ])
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(selectedYear, load)
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <LockOverlay permission="tax:read" />
    <Breadcrumb :items="breadcrumbItems" />
    <div class="mt-2 mb-6 flex flex-wrap items-center justify-between gap-4">
      <PageTitle
        :title="t('tax.reports.title', 'Tax reports')"
        :subtitle="t('tax.reports.subtitle', 'Collection summary, delinquency, payment trends, and owner status.')"
      />
      <div class="flex items-center gap-3">
        <label class="text-sm font-medium text-zinc-600">{{ t('tax.reports.year', 'Year') }}:</label>
        <select
          v-model.number="selectedYear"
          class="rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
        >
          <option
            v-for="y in [new Date().getFullYear(), new Date().getFullYear() - 1, new Date().getFullYear() - 2]"
            :key="y"
            :value="y"
          >
            {{ y }}
          </option>
        </select>
      </div>
    </div>

    <div v-if="loading" class="flex items-center justify-center min-h-[280px]">
      <div class="h-10 w-10 animate-spin rounded-full border-4 border-zinc-200 border-t-primary" />
    </div>
    <div v-else-if="error" class="rounded-xl border border-red-200 bg-red-50 p-6 text-center">
      <p class="text-sm font-medium text-red-700">{{ error }}</p>
      <button type="button" class="mt-3 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-700" @click="load">
        {{ t('common.retry', 'Retry') }}
      </button>
    </div>
    <template v-else>
      <div class="flex gap-1 border-b border-zinc-200 mb-6 overflow-x-auto">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          :class="[
            'whitespace-nowrap px-4 py-2 text-sm font-medium rounded-t-lg transition-colors',
            activeTab === tab.key
              ? 'bg-white border border-zinc-200 border-b-0 -mb-px text-primary'
              : 'text-zinc-500 hover:text-zinc-900',
          ]"
          @click="activeTab = tab.key"
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- Collection summary -->
      <div v-show="activeTab === 'collection'" class="space-y-6">
        <div v-if="collectionReport" class="rounded-xl border border-zinc-100 bg-white p-6 shadow-sm">
          <h3 class="text-lg font-semibold text-zinc-900 mb-4 flex items-center gap-2">
            <FileBarChart class="h-5 w-5 text-primary" />
            {{ t('tax.reports.collectionSummary', 'Collection summary') }} ({{ selectedYear }})
          </h3>
          <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4 mb-6">
            <div>
              <p class="text-sm text-zinc-500">{{ t('tax.reports.totalAssessed', 'Total assessed') }}</p>
              <p class="text-xl font-semibold tabular-nums">{{ formatMoneyFromObj(collectionReport.total_assessed) }}</p>
            </div>
            <div>
              <p class="text-sm text-zinc-500">{{ t('tax.reports.totalCollected', 'Total collected') }}</p>
              <p class="text-xl font-semibold tabular-nums text-primary">{{ formatMoneyFromObj(collectionReport.total_collected) }}</p>
            </div>
            <div>
              <p class="text-sm text-zinc-500">{{ t('tax.reports.outstanding', 'Outstanding') }}</p>
              <p class="text-xl font-semibold tabular-nums text-amber-700">{{ formatMoneyFromObj(collectionReport.total_outstanding) }}</p>
            </div>
            <div>
              <p class="text-sm text-zinc-500">{{ t('tax.reports.collectionRate', 'Collection rate') }}</p>
              <p class="text-xl font-semibold tabular-nums">{{ (collectionReport.collection_rate ?? 0).toFixed(1) }}%</p>
            </div>
          </div>
          <p class="text-sm text-zinc-500 mb-4">
            {{ t('tax.reports.propertiesCount', { count: collectionReport.property_count, defaultValue: `${collectionReport.property_count} properties` }) }} · {{ t('tax.reports.ownersCount', { count: collectionReport.owner_count, defaultValue: `${collectionReport.owner_count} owners` }) }}
            <span v-if="collectionReport.generated_at" class="ml-2">
              · {{ t('tax.reports.generated', 'Generated') }} {{ formatGeneratedAt(collectionReport.generated_at) }}
            </span>
          </p>
          <div v-if="collectionReport.quarterly_summary?.length" class="mt-6 border-t border-zinc-100 pt-6">
            <h4 class="text-sm font-semibold text-zinc-600 mb-3">{{ t('tax.reports.byQuarter', 'By quarter') }}</h4>
            <div class="overflow-x-auto">
              <table class="w-full text-sm">
                <thead>
                  <tr class="border-b border-zinc-200 bg-zinc-50 text-left">
                    <th class="px-4 py-2 font-medium text-zinc-600">{{ t('tax.reports.quarter', 'Quarter') }}</th>
                    <th class="px-4 py-2 font-medium text-zinc-600">{{ t('tax.reports.dueDate', 'Due date') }}</th>
                    <th class="px-4 py-2 font-medium text-zinc-600 text-right">{{ t('tax.reports.assessed', 'Assessed') }} <span class="text-zinc-400 font-normal normal-case">({{ taxCurrency }})</span></th>
                    <th class="px-4 py-2 font-medium text-zinc-600 text-right">{{ t('tax.reports.collected', 'Collected') }}</th>
                    <th class="px-4 py-2 font-medium text-zinc-600 text-right">{{ t('tax.reports.outstanding', 'Outstanding') }}</th>
                    <th class="px-4 py-2 font-medium text-zinc-600 text-right">{{ t('tax.reports.rate', 'Rate') }}</th>
                    <th class="px-4 py-2 font-medium text-zinc-600 text-center">{{ t('tax.reports.paid', 'Paid') }}</th>
                    <th class="px-4 py-2 font-medium text-zinc-600 text-center">{{ t('tax.reports.partial', 'Partial') }}</th>
                    <th class="px-4 py-2 font-medium text-zinc-600 text-center">{{ t('tax.reports.overdue', 'Overdue') }}</th>
                    <th class="px-4 py-2 font-medium text-zinc-600 text-center">{{ t('tax.reports.pending', 'Pending') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="q in collectionReport.quarterly_summary"
                    :key="q.quarter"
                    class="border-b border-zinc-100 hover:bg-zinc-50"
                  >
                    <td class="px-4 py-3 font-medium">{{ q.quarter_name }}</td>
                    <td class="px-4 py-3 text-zinc-500">{{ formatDateOnly(q.due_date) }}</td>
                    <td class="px-4 py-3 text-right tabular-nums">{{ formatAmountFromObj(q.assessed) }}</td>
                    <td class="px-4 py-3 text-right tabular-nums text-primary">{{ formatAmountFromObj(q.collected) }}</td>
                    <td class="px-4 py-3 text-right tabular-nums text-amber-700">{{ formatAmountFromObj(q.outstanding) }}</td>
                    <td class="px-4 py-3 text-right tabular-nums">{{ (q.rate ?? 0).toFixed(1) }}%</td>
                    <td class="px-4 py-3 text-center">{{ q.paid_count }}</td>
                    <td class="px-4 py-3 text-center">{{ q.partial_count }}</td>
                    <td class="px-4 py-3 text-center text-red-700">{{ q.overdue_count }}</td>
                    <td class="px-4 py-3 text-center text-zinc-500">{{ q.pending_count }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
        <div v-else class="rounded-xl border border-zinc-100 bg-white p-8 text-center text-zinc-500">
          {{ t('tax.reports.noCollectionData', 'No collection data for this year.') }}
        </div>
      </div>

      <!-- Delinquency -->
      <div v-show="activeTab === 'delinquency'" class="space-y-6">
        <div v-if="delinquencyReport" class="rounded-xl border border-zinc-100 bg-white shadow-sm overflow-hidden">
          <div class="p-6 border-b border-zinc-100 flex items-center gap-2">
            <AlertTriangle class="h-5 w-5 text-amber-700" />
            <h3 class="text-lg font-semibold text-zinc-900">{{ t('tax.reports.delinquencyReport', 'Delinquency report') }}</h3>
          </div>
          <div class="p-6 flex gap-6 flex-wrap">
            <div>
              <p class="text-sm text-zinc-500">{{ t('tax.reports.totalOverdue', 'Total overdue') }}</p>
              <p class="text-xl font-semibold tabular-nums text-red-700">{{ formatMoneyFromObj(delinquencyReport.total_overdue) }}</p>
            </div>
            <div>
              <p class="text-sm text-zinc-500">{{ t('tax.reports.accountsOverdue', 'Accounts overdue') }}</p>
              <p class="text-xl font-semibold tabular-nums">{{ delinquencyReport.account_count }}</p>
            </div>
          </div>
          <div v-if="delinquencyReport.accounts?.length" class="overflow-x-auto">
            <table class="w-full text-sm">
              <thead>
                <tr class="border-b border-zinc-100 bg-zinc-50 text-left">
                  <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.reports.owner', 'Owner') }}</th>
                  <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.reports.property', 'Property') }}</th>
                  <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.reports.balance', 'Balance') }}</th>
                  <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.reports.daysPastDue', 'Days past due') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="(acc, i) in delinquencyReport.accounts"
                  :key="i"
                  class="border-b border-zinc-100 hover:bg-zinc-50"
                >
                  <td class="px-6 py-3">{{ acc.owner_name || acc.owner_code }}</td>
                  <td class="px-6 py-3">{{ acc.property_name || acc.property_code || '—' }}</td>
                  <td class="px-6 py-3 tabular-nums font-medium">{{ formatAmountFromObj(acc.balance) }}</td>
                  <td class="px-6 py-3">{{ acc.days_past_due }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-else class="p-6 text-center text-zinc-500 text-sm">{{ t('tax.reports.noDelinquentAccounts', 'No delinquent accounts.') }}</div>
        </div>
        <div v-else class="rounded-xl border border-zinc-100 bg-white p-8 text-center">
          <div v-if="delinquencyError" class="space-y-3">
            <p class="text-amber-700 font-medium">{{ t('tax.reports.reportUnavailable', 'Report temporarily unavailable') }}</p>
            <p class="text-sm text-zinc-500">{{ delinquencyError }}</p>
            <button
              type="button"
              class="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary/90"
              @click="loadDelinquency"
            >
              {{ t('common.retry', 'Retry') }}
            </button>
          </div>
          <p v-else class="text-zinc-500">{{ t('tax.reports.noDelinquencyData', 'No delinquency data for this year.') }}</p>
        </div>
      </div>

      <!-- Payment trends -->
      <div v-show="activeTab === 'trends'" class="space-y-6">
        <div v-if="trendsReport" class="rounded-xl border border-zinc-100 bg-white p-6 shadow-sm">
          <h3 class="text-lg font-semibold text-zinc-900 mb-4 flex items-center gap-2">
            <TrendingUp class="h-5 w-5 text-primary" />
            {{ t('tax.reports.paymentTrends', 'Payment trends') }} ({{ selectedYear }})
          </h3>
          <div class="grid gap-4 sm:grid-cols-2 mb-6">
            <div>
              <p class="text-sm text-zinc-500">{{ t('tax.reports.totalPayments', 'Total payments') }}</p>
              <p class="text-xl font-semibold tabular-nums">{{ formatMoneyFromObj(trendsReport.total_payments) }}</p>
            </div>
            <div>
              <p class="text-sm text-zinc-500">{{ t('tax.reports.paymentCount', 'Payment count') }}</p>
              <p class="text-xl font-semibold tabular-nums">{{ trendsReport.payment_count }}</p>
            </div>
          </div>
          <div v-if="trendsReport.quarterly_totals?.length" class="space-y-2">
            <p class="text-sm font-medium text-zinc-600">{{ t('tax.reports.byQuarter', 'By quarter') }}</p>
            <div class="flex flex-wrap gap-4">
              <div
                v-for="q in trendsReport.quarterly_totals"
                :key="q.quarter"
                class="rounded-lg border border-zinc-100 px-4 py-2"
              >
                <span class="text-xs text-zinc-500">{{ q.quarter_name }}</span>
                <p class="font-medium tabular-nums">{{ formatMoneyFromObj(q.amount) }} ({{ q.count }})</p>
              </div>
            </div>
          </div>
        </div>
        <div v-else class="rounded-xl border border-zinc-100 bg-white p-8 text-center text-zinc-500">
          {{ t('tax.reports.noPaymentTrends', 'No payment trends for this year.') }}
        </div>
      </div>

      <!-- Owner status -->
      <div v-show="activeTab === 'owner-status'" class="space-y-6">
        <div v-if="ownerReport" class="rounded-xl border border-zinc-100 bg-white shadow-sm overflow-hidden">
          <div class="p-6 border-b border-zinc-100 flex items-center gap-2">
            <Users class="h-5 w-5 text-primary" />
            <h3 class="text-lg font-semibold text-zinc-900">{{ t('tax.reports.ownerStatus', 'Owner status') }} ({{ ownerReport.total_owners }} {{ t('tax.reports.owners', 'owners') }})</h3>
          </div>
          <div v-if="ownerReport.owners?.length" class="overflow-x-auto">
            <table class="w-full text-sm">
              <thead>
                <tr class="border-b border-zinc-100 bg-zinc-50 text-left">
                  <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.reports.owner', 'Owner') }}</th>
                  <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.reports.properties', 'Properties') }}</th>
                  <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.reports.totalPaid', 'Total paid') }}</th>
                  <th class="px-6 py-3 font-medium text-zinc-600">{{ t('tax.reports.balance', 'Balance') }}</th>
                  <th class="px-6 py-3 font-medium text-zinc-600">{{ t('common.status', 'Status') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="(o, i) in ownerReport.owners"
                  :key="i"
                  class="border-b border-zinc-100 hover:bg-zinc-50"
                >
                  <td class="px-6 py-3 font-medium">{{ o.owner_name || o.owner_code }}</td>
                  <td class="px-6 py-3">{{ o.property_count }}</td>
                  <td class="px-6 py-3 tabular-nums text-primary">{{ formatAmountFromObj(o.total_paid) }}</td>
                  <td class="px-6 py-3 tabular-nums">{{ formatAmountFromObj(o.balance) }}</td>
                  <td class="px-6 py-3">
                    <span
                      :class="[
                        'rounded-full px-2 py-0.5 text-xs font-medium',
                        o.status === 'paid' ? 'bg-green-50 text-primary' : o.status === 'overdue' ? 'bg-red-100 text-red-700' : 'bg-zinc-100 text-zinc-500',
                      ]"
                    >
                      {{ o.status }}
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-else class="p-6 text-center text-zinc-500 text-sm">{{ t('tax.reports.noOwnerData', 'No owner data for this year.') }}</div>
        </div>
        <div v-else class="rounded-xl border border-zinc-100 bg-white p-8 text-center text-zinc-500">
          {{ t('tax.reports.noOwnerStatusData', 'No owner status data for this year.') }}
        </div>
      </div>
    </template>
  </div>
</template>
