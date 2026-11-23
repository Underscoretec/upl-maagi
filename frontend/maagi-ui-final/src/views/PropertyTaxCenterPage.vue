<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { taxApi } from '@/services/taxApi'
import { useFeatureFlagsStore } from '@/stores/featureFlags'
import type {
  TaxDashboardSummary,
  TaxDeclarationWithInstallments,
  Money,
} from '@/types/tax'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import { FileBarChart, CircleCheck, AlertTriangle, FileSpreadsheet, Scale } from 'lucide-vue-next'
import { useRolePermissions } from '@/composables/useRolePermissions'

const { t } = useTranslation()
const router = useRouter()
const { record403Permission } = useRolePermissions()
const featureFlags = useFeatureFlagsStore()

const dashboard = ref<TaxDashboardSummary | null>(null)
const declarations = ref<TaxDeclarationWithInstallments[]>([])
const declarationsTotal = ref(0)
const selectedYear = ref(new Date().getFullYear())
const loading = ref(true)
const error = ref('')

const breadcrumbItems = computed(() => [
  { label: t('tax.propertyTax', 'Property tax'), to: { name: 'property-tax-dashboard' } },
])

const taxCenterTitle = computed(
  () => `${t('tax.propertyTaxManagement', 'Property Tax Management')} - ${selectedYear.value}`,
)

const taxCenterSubtitle = computed(() =>
  t(
    'tax.propertyTaxManagementSubtitle',
    'Monitor and manage property tax payments across all properties',
  ),
)

function formatMoney(amount: number | undefined, currency: string = 'XOF'): string {
  if (amount == null) return '—'
  return String(Math.round(amount)).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

function formatMoneyFromObj(m?: Money): string {
  if (!m) return '—'
  return formatMoney(m.amount, m.currency)
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [dashboardRes, declRes] = await Promise.all([
      taxApi.getTaxDashboard(selectedYear.value),
      taxApi.listDeclarations({
        year: selectedYear.value,
        limit: 20,
        offset: 0,
      }),
    ])
    dashboard.value = dashboardRes
    declarations.value = declRes.declarations ?? []
    declarationsTotal.value = declRes.total ?? 0
  } catch (e: unknown) {
    const err = e as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('tax:read')
    error.value = e instanceof Error ? (e as Error).message : 'Failed to load tax data'
    dashboard.value = null
    declarations.value = []
    declarationsTotal.value = 0
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(selectedYear, load)

const statusBadgeClass = (status: string): string => {
  const map: Record<string, string> = {
    draft: 'bg-zinc-100 text-zinc-500',
    filed: 'bg-sky-100 text-sky-700',
    partial: 'bg-amber-100 text-amber-700',
    paid: 'bg-green-50 text-primary',
    overdue: 'bg-red-100 text-red-700',
  }
  return map[status?.toLowerCase()] ?? 'bg-zinc-100 text-zinc-500'
}

const collectionRate = computed(() => {
  const assessed = dashboard.value?.total_assessed ?? 0
  const collected = dashboard.value?.total_collected ?? 0
  if (!assessed) return 0
  return Math.min(100, Math.round((collected / assessed) * 100))
})

const quarterCards = computed(() => {
  const labels = ['Q1 - MAR 15', 'Q2 - JUN 15', 'Q3 - SEP 15', 'Q4 - DEC 15']
  const fallbackDueDates = [
    `${selectedYear.value}-03-15T00:00:00Z`,
    `${selectedYear.value}-06-15T00:00:00Z`,
    `${selectedYear.value}-09-15T00:00:00Z`,
    `${selectedYear.value}-12-15T00:00:00Z`,
  ]
  const source = dashboard.value?.quarterly_status ?? []
  return labels.map((label, idx) => {
    const q = source.find((row) => Number(row.quarter) === idx + 1)
    const total = (q?.paid ?? 0) + (q?.partial ?? 0) + (q?.overdue ?? 0) + (q?.pending ?? 0)
    return {
      label,
      due_date: q?.due_date ?? fallbackDueDates[idx],
      paid: q?.paid ?? 0,
      partial: q?.partial ?? 0,
      overdue: q?.overdue ?? 0,
      pending: q?.pending ?? 0,
      collection_rate: q?.collection_rate ?? 0,
      total,
    }
  })
})

const statusRows = computed(() => {
  const rows = [
    { status: 'paid', label: t('tax.statusPaid', 'Paid'), color: 'bg-primary-500' },
    { status: 'partial', label: t('tax.statusPartial', 'Partially paid'), color: 'bg-amber-500' },
    { status: 'overdue', label: t('tax.statusOverdue', 'Overdue'), color: 'bg-rose-500' },
    { status: 'pending', label: t('tax.statusPending', 'Pending'), color: 'bg-yellow-500' },
  ]
  const list = declarations.value
  return rows.map((row) => {
    const matches = list.filter((d) => String(d.status).toLowerCase() === row.status)
    const totalDue = matches.reduce((sum, d) => sum + (d.total_due?.amount ?? 0), 0)
    const totalPaid = matches.reduce((sum, d) => sum + (d.total_paid?.amount ?? 0), 0)
    const remaining = Math.max(0, totalDue - totalPaid)
    return {
      ...row,
      count: matches.length,
      totalDue,
      totalPaid,
      remaining,
    }
  })
})

const urgentCount = computed(
  () => statusRows.value.find((r) => r.status === 'overdue')?.count ?? 0,
)

</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <LockOverlay permission="tax:read" />
    <Breadcrumb :items="breadcrumbItems" />
    <div class="mt-2 mb-6 flex flex-wrap items-center justify-between gap-4">
      <PageTitle
        :title="taxCenterTitle"
        :subtitle="taxCenterSubtitle"
      />
      <div class="flex items-center gap-3">
        <label for="tax-year" class="text-sm font-medium text-zinc-600">{{ t('tax.year', 'Year') }}:</label>
        <select
          id="tax-year"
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
      <div
        class="h-12 w-12 animate-spin rounded-full border-4 border-zinc-200 border-t-primary"
        aria-hidden="true"
      />
    </div>

    <template v-else-if="error">
      <div
        class="rounded-xl border border-red-200 bg-red-50 p-6 text-center"
      >
        <p class="text-sm font-medium text-red-700">{{ error }}</p>
        <button
          type="button"
          @click="load"
          class="mt-3 inline-flex items-center justify-center rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white hover:bg-primary-700"
        >
          {{ t('common.retry', 'Retry') }}
        </button>
      </div>
    </template>

    <template v-else>
      <div class="space-y-6">
        <section class="overflow-hidden rounded-2xl border border-[#DDE7E5] bg-gradient-to-r from-[#2563EB] to-[#1D4ED8] p-5 sm:p-6 text-white shadow-sm">
          <div class="flex flex-wrap items-start justify-between gap-4">
            <div>
              <p class="text-sm/6 text-white/80">{{ t('tax.annualSummary', 'Annual Summary') }}</p>
              <h2 class="text-2xl font-semibold tracking-tight">{{ selectedYear }}</h2>
            </div>
            <router-link
              :to="{ name: 'property-tax-reports' }"
              class="inline-flex items-center gap-2 rounded-lg border border-white/30 bg-white/10 px-3 py-2 text-sm font-medium text-white hover:bg-white/20"
            >
              <FileBarChart class="h-4 w-4" />
              {{ t('tax.generateReport', 'Generate report') }}
            </router-link>
          </div>
          <div class="mt-5 grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
            <div class="rounded-xl bg-white/10 p-3 text-white">
              <p class="text-[11px] text-white/80">{{ t('tax.totalTaxDue', 'Total tax due') }}</p>
              <p class="mt-1 text-lg font-semibold tabular-nums text-white">{{ formatMoney(dashboard?.total_assessed) }}</p>
            </div>
            <div class="rounded-xl bg-white/10 p-3 text-white">
              <p class="text-[11px] text-white/80">{{ t('tax.totalCollected', 'Total collected') }}</p>
              <p class="mt-1 text-lg font-semibold tabular-nums text-white">{{ formatMoney(dashboard?.total_collected) }}</p>
            </div>
            <div class="rounded-xl bg-white/10 p-3 text-white">
              <p class="text-[11px] text-white/80">{{ t('tax.outstanding', 'Outstanding') }}</p>
              <p class="mt-1 text-lg font-semibold tabular-nums text-white">{{ formatMoney(dashboard?.outstanding) }}</p>
            </div>
            <div class="rounded-xl bg-white/10 p-3 text-white">
              <p class="text-[11px] text-white/80">{{ t('tax.penaltiesApplied', 'Penalties applied') }}</p>
              <p class="mt-1 text-lg font-semibold tabular-nums text-white">{{ formatMoney(dashboard?.penalties_applied) }}</p>
            </div>
            <div class="rounded-xl bg-white/10 p-3 text-white">
              <p class="text-[11px] text-white/80">{{ t('tax.collectionRate', 'Collection rate') }}</p>
              <p class="mt-1 text-lg font-semibold tabular-nums text-white">{{ collectionRate }}%</p>
            </div>
            <div class="rounded-xl bg-white/10 p-3 text-white">
              <p class="text-[11px] text-white/80">{{ t('tax.propertiesTracked', 'Properties tracked') }}</p>
              <p class="mt-1 text-lg font-semibold tabular-nums text-white">{{ dashboard?.properties_tracked ?? 0 }}</p>
            </div>
          </div>
        </section>

        <section class="rounded-xl border border-zinc-200 bg-white p-4 shadow-sm sm:p-6">
          <div class="mb-4">
            <h2 class="text-lg font-semibold text-zinc-900">{{ t('tax.quarterlyPaymentStatus', 'Quarterly Payment Status') }}</h2>
          </div>
          <div class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
            <div
              v-for="q in quarterCards"
              :key="q.label"
              class="rounded-xl border border-zinc-200 bg-[#FCFDFE] p-4"
            >
              <div class="flex items-start justify-between gap-2">
                <p class="text-sm font-semibold text-zinc-900">{{ q.label }}</p>
                <span class="rounded-full bg-zinc-700 px-2 py-0.5 text-[11px] font-medium text-white">
                  {{ q.overdue > 0 ? t('tax.statusOverdue', 'Overdue') : q.pending > 0 ? t('tax.statusPending', 'Upcoming') : t('tax.statusPaid', 'Current') }}
                </span>
              </div>
              <p class="mt-3 text-xs text-zinc-500">{{ q.paid }} {{ t('tax.paidCount', 'paid') }}</p>
              <div class="mt-2 h-2 overflow-hidden rounded-full bg-zinc-200">
                <div class="h-full bg-primary" :style="{ width: `${Math.max(0, Math.min(100, q.collection_rate))}%` }" />
              </div>
              <p class="mt-1 text-[11px] text-zinc-500">{{ t('tax.collectionRate', 'Collection rate') }} {{ q.collection_rate }}%</p>
            </div>
          </div>
        </section>

        <div class="grid grid-cols-1 gap-6 xl:grid-cols-12">
          <div class="space-y-6 xl:col-span-9">
            <section class="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
              <div class="flex items-center justify-between border-b border-zinc-100 px-6 py-4">
                <h2 class="text-lg font-semibold text-zinc-900">{{ t('tax.propertiesByStatus', 'Properties by Payment Status') }}</h2>
                <router-link :to="{ name: 'property-tax-declarations' }" class="text-sm font-medium text-primary hover:underline">
                  {{ t('common.viewAll', 'View all') }}
                </router-link>
              </div>
              <div class="overflow-x-auto">
                <table class="w-full text-sm">
                  <thead>
                    <tr class="border-b border-zinc-100 bg-zinc-700 text-left">
                      <th class="px-6 py-3 font-medium text-white">{{ t('common.status', 'Status') }}</th>
                      <th class="px-6 py-3 font-medium text-white">{{ t('common.count', 'Count') }}</th>
                      <th class="px-6 py-3 font-medium text-white">{{ t('tax.totalDue', 'Amount due') }}</th>
                      <th class="px-6 py-3 font-medium text-white">{{ t('tax.totalPaid', 'Amount paid') }}</th>
                      <th class="px-6 py-3 font-medium text-white">{{ t('tax.remaining', 'Remaining') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="row in statusRows" :key="row.status" class="border-b border-zinc-100">
                      <td class="px-6 py-3">
                        <div class="flex items-center gap-2">
                          <span class="h-2.5 w-2.5 rounded-full" :class="row.color" />
                          <span class="font-medium text-zinc-900">{{ row.label }}</span>
                        </div>
                      </td>
                      <td class="px-6 py-3 tabular-nums text-zinc-900">{{ row.count }}</td>
                      <td class="px-6 py-3 tabular-nums text-zinc-900">{{ formatMoney(row.totalDue) }}</td>
                      <td class="px-6 py-3 tabular-nums text-primary">{{ formatMoney(row.totalPaid) }}</td>
                      <td class="px-6 py-3 tabular-nums text-red-700">{{ formatMoney(row.remaining) }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </section>

            <section class="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
              <div class="flex items-center justify-between border-b border-zinc-100 px-6 py-4">
                <h2 class="text-lg font-semibold text-zinc-900">{{ t('tax.recentTaxRecords', 'Recent Tax Records') }}</h2>
                <router-link :to="{ name: 'property-tax-declarations' }" class="text-sm font-medium text-primary hover:underline">
                  {{ t('common.viewAll', 'View all') }}
                </router-link>
              </div>
              <div class="overflow-x-auto">
                <table class="w-full text-sm">
                  <thead>
                    <tr class="border-b border-zinc-100 bg-zinc-700 text-left">
                      <th class="px-6 py-3 font-medium text-white">{{ t('tax.owner', 'Owner') }}</th>
                      <th class="px-6 py-3 font-medium text-white">{{ t('tax.annualTax', 'Annual tax') }}</th>
                      <th class="px-6 py-3 font-medium text-white">Q1</th>
                      <th class="px-6 py-3 font-medium text-white">Q2</th>
                      <th class="px-6 py-3 font-medium text-white">Q3</th>
                      <th class="px-6 py-3 font-medium text-white">Q4</th>
                      <th class="px-6 py-3 font-medium text-white">{{ t('common.status', 'Status') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-if="declarations.length === 0">
                      <td colspan="7" class="px-6 py-10 text-center text-sm text-zinc-500">
                        {{ t('tax.noDeclarations', 'No declarations for this year') }}
                      </td>
                    </tr>
                    <tr v-for="d in declarations.slice(0, 8)" :key="d.id" class="border-b border-zinc-100">
                      <td class="px-6 py-3 text-zinc-900">{{ d.owner_name || d.owner_code || '—' }}</td>
                      <td class="px-6 py-3 tabular-nums">{{ formatMoneyFromObj(d.total_due) }}</td>
                      <td class="px-6 py-3 text-zinc-500">{{ d.installments?.find(i => i.quarter === 1)?.status || '—' }}</td>
                      <td class="px-6 py-3 text-zinc-500">{{ d.installments?.find(i => i.quarter === 2)?.status || '—' }}</td>
                      <td class="px-6 py-3 text-zinc-500">{{ d.installments?.find(i => i.quarter === 3)?.status || '—' }}</td>
                      <td class="px-6 py-3 text-zinc-500">{{ d.installments?.find(i => i.quarter === 4)?.status || '—' }}</td>
                      <td class="px-6 py-3">
                        <span :class="['rounded-full px-2 py-0.5 text-xs font-medium', statusBadgeClass(d.status as string)]">
                          {{ d.status }}
                        </span>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </section>
          </div>

          <aside class="space-y-6 xl:col-span-3">
            <section class="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
              <h3 class="mb-4 text-base font-semibold text-zinc-900">{{ t('tax.urgentAttention', 'Urgent Attention Required') }}</h3>
              <div v-if="urgentCount === 0" class="rounded-lg border border-[#334155] bg-zinc-700 p-4 text-center">
                <CircleCheck class="mx-auto mb-2 h-8 w-8 text-white" />
                <p class="text-sm text-white">{{ t('tax.noUrgentItems', 'No urgent items requiring attention') }}</p>
              </div>
              <div v-else class="rounded-lg border border-[#B91C1C] bg-[#B91C1C] p-4">
                <div class="flex items-start gap-2">
                  <AlertTriangle class="mt-0.5 h-4 w-4 text-white" />
                  <p class="text-sm text-white">
                    {{ t('tax.overdueItemsMessage', '{count} overdue declarations need action', { count: urgentCount }) }}
                  </p>
                </div>
              </div>
            </section>

            <section class="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
              <h3 class="mb-4 text-base font-semibold text-zinc-900">{{ t('tax.quickActions', 'Quick Actions') }}</h3>
              <div class="space-y-2">
                <router-link :to="{ name: 'property-tax-declarations' }" class="inline-flex w-full items-center gap-2 rounded-lg border border-zinc-200 px-3 py-2 text-sm hover:bg-zinc-50">
                  <FileSpreadsheet class="h-4 w-4 text-primary" />
                  {{ t('tax.importTaxRecords', 'Import tax records') }}
                </router-link>
                <router-link :to="{ name: 'property-tax-reports' }" class="inline-flex w-full items-center gap-2 rounded-lg border border-zinc-200 px-3 py-2 text-sm hover:bg-zinc-50">
                  <FileBarChart class="h-4 w-4 text-primary" />
                  {{ t('tax.generateReports', 'Generate reports') }}
                </router-link>
                <router-link v-if="featureFlags.taxLegalEnabled" :to="{ name: 'property-tax-legal' }" class="inline-flex w-full items-center gap-2 rounded-lg border border-zinc-200 px-3 py-2 text-sm hover:bg-zinc-50">
                  <Scale class="h-4 w-4 text-primary" />
                  {{ t('tax.legalProceedings', 'Legal proceedings') }}
                </router-link>
              </div>
            </section>
          </aside>
        </div>
      </div>
    </template>
  </div>
</template>
