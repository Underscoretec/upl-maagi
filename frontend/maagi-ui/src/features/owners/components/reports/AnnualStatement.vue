<template>
  <div class="annual-statement space-y-6 p-6">
    <!-- Header -->
    <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">
          {{ $t('owner.reports.annualStatement.title') }}
        </h1>
        <p v-if="statement && !isLoading" class="mt-1 text-sm text-gray-500">
          {{ $t('owner.reports.annualStatement.generatedAt') }}:
          {{ formatGeneratedAt(statement.generatedAt) }}
        </p>
      </div>

      <div class="flex flex-shrink-0 items-center gap-3">
        <!-- Year selector -->
        <label :for="yearSelectId" class="sr-only">
          {{ $t('owner.reports.annualStatement.selectYear') }}
        </label>
        <select
          :id="yearSelectId"
          v-model="selectedYear"
          class="rounded-md border border-gray-300 bg-white px-3 py-2 text-sm font-medium text-gray-700 shadow-sm focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
          :disabled="isLoading"
          @change="onYearChange"
        >
          <option v-for="year in availableYears" :key="year" :value="year">
            {{ year }}
          </option>
        </select>

        <!-- Export PDF button -->
        <button
          type="button"
          class="inline-flex items-center gap-2 rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 shadow-sm transition-colors hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 disabled:cursor-not-allowed disabled:opacity-50"
          :disabled="isLoading || isExporting || !statement"
          @click="handleExport"
        >
          <ArrowDownTrayIcon class="h-4 w-4" aria-hidden="true" />
          <span v-if="isExporting">{{ $t('owner.reports.annualStatement.exporting') }}</span>
          <span v-else>{{ $t('owner.reports.annualStatement.export') }}</span>
        </button>
      </div>
    </div>

    <!-- Error state -->
    <div
      v-if="error && !isLoading"
      class="rounded-lg border border-red-200 bg-red-50 p-4"
      role="alert"
    >
      <div class="flex items-center gap-3">
        <ExclamationTriangleIcon class="h-5 w-5 flex-shrink-0 text-red-400" aria-hidden="true" />
        <div class="flex-1">
          <p class="text-sm font-medium text-red-800">{{ error }}</p>
        </div>
        <button
          type="button"
          class="text-sm font-medium text-red-600 hover:text-red-800"
          @click="loadStatement"
        >
          {{ $t('owner.portal.retry') }}
        </button>
      </div>
    </div>

    <!-- Loading skeleton -->
    <template v-if="isLoading">
      <div class="rounded-lg border border-gray-200 bg-white p-6" aria-busy="true" aria-label="Loading">
        <!-- Owner header skeleton -->
        <div class="mb-4 space-y-2">
          <div class="h-5 w-1/3 animate-pulse rounded bg-gray-200" />
          <div class="h-4 w-1/2 animate-pulse rounded bg-gray-200" />
          <div class="h-4 w-1/4 animate-pulse rounded bg-gray-200" />
        </div>
      </div>

      <div class="rounded-lg border border-gray-200 bg-white p-6">
        <div class="space-y-3">
          <div class="h-4 w-full animate-pulse rounded bg-gray-200" />
          <div class="h-4 w-full animate-pulse rounded bg-gray-200" />
          <div class="h-4 w-3/4 animate-pulse rounded bg-gray-200" />
        </div>
      </div>

      <div class="rounded-lg border border-gray-200 bg-white p-6">
        <div class="grid grid-cols-2 gap-4 sm:grid-cols-4">
          <div v-for="i in 4" :key="i" class="space-y-2">
            <div class="h-3 w-2/3 animate-pulse rounded bg-gray-200" />
            <div class="h-6 w-full animate-pulse rounded bg-gray-200" />
            <div class="h-2.5 w-full animate-pulse rounded-full bg-gray-200" />
          </div>
        </div>
      </div>
    </template>

    <template v-else-if="statement">
      <!-- Owner info card -->
      <div class="rounded-lg border border-gray-200 bg-white px-6 py-5">
        <div class="flex flex-wrap items-start gap-x-8 gap-y-3">
          <div>
            <p class="text-xs font-medium uppercase tracking-wide text-gray-500">
              {{ $t('owner.reports.annualStatement.owner.mandant') }}
            </p>
            <p class="mt-0.5 text-base font-semibold text-gray-900">
              {{ titledName(statement.owner.name, statement.owner.salutation, t) }}<template v-if="statement.owner.code"> — {{ statement.owner.code }}</template>
            </p>
          </div>
          <div>
            <p class="text-xs font-medium uppercase tracking-wide text-gray-500">
              {{ $t('owner.reports.annualStatement.owner.location') }}
            </p>
            <p class="mt-0.5 text-sm text-gray-700">
              {{ statement.owner.city }}
              <template v-if="statement.owner.commune"> · {{ statement.owner.commune }}</template>
              <template v-if="statement.owner.quarter"> / {{ statement.owner.quarter }}</template>
            </p>
          </div>
          <div>
            <p class="text-xs font-medium uppercase tracking-wide text-gray-500">
              {{ $t('owner.reports.annualStatement.owner.properties') }}
            </p>
            <p class="mt-0.5 text-sm text-gray-700">
              {{ statement.properties.length }}
            </p>
          </div>
          <div>
            <p class="text-xs font-medium uppercase tracking-wide text-gray-500">
              {{ $t('owner.reports.annualStatement.owner.occupancy') }}
            </p>
            <p class="mt-0.5 text-sm text-gray-700">{{ statement.kpis.occupancyRate }}%</p>
          </div>
          <div>
            <p class="text-xs font-medium uppercase tracking-wide text-gray-500">
              {{ $t('owner.reports.annualStatement.currency') }}
            </p>
            <p class="mt-0.5 text-sm font-medium text-gray-700">{{ statement.currency }}</p>
          </div>
        </div>
      </div>

      <!-- Collections section -->
      <section aria-labelledby="collections-heading">
        <div class="mb-3 flex items-center gap-2">
          <h2 id="collections-heading" class="text-lg font-semibold text-gray-900">
            {{ $t('owner.reports.annualStatement.collections') }}
          </h2>
        </div>

        <!-- Property sections -->
        <div class="space-y-3">
          <AnnualStatementPropertySection
            v-for="(property, pIdx) in statement.properties"
            :key="property.propertyId"
            :property="property"
            :currency="statement.currency"
            :arrears-recovered="statement.arrearsRecovered"
            :default-open="pIdx === 0"
          />
        </div>

        <!-- Arrears recovered callout (global — tenants not matched to a single property) -->
        <div
          v-if="globalArrearsRecovered.length > 0"
          class="mt-3 rounded-lg border border-amber-200 bg-amber-50 px-6 py-4"
        >
          <h3 class="mb-3 text-xs font-semibold uppercase tracking-wide text-amber-800">
            {{ $t('owner.reports.annualStatement.arrearsRecovered') }}
          </h3>
          <div class="space-y-2">
            <div
              v-for="(arrear, aIdx) in globalArrearsRecovered"
              :key="aIdx"
              class="flex items-center justify-between text-sm"
            >
              <div>
                <span class="font-medium text-gray-900">{{ titledName(arrear.tenantName, arrear.tenantSalutation, t) }}</span>
                <span class="ml-2 text-gray-500">
                  ({{ $t('owner.reports.annualStatement.arrearsOrigin') }}: {{ arrear.originPeriod }})
                </span>
              </div>
              <div class="text-right">
                <span class="font-semibold text-amber-700">
                  {{ formatMoney(arrear.amount, statement.currency) }}
                </span>
                <span class="ml-2 text-xs text-gray-500">
                  — {{ monthLabel(arrear.recoveredMonth) }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Collections totals grid -->
        <div class="mt-3 overflow-x-auto rounded-lg border border-gray-200 bg-white">
          <table class="min-w-full divide-y divide-gray-200 text-sm">
            <thead class="bg-gray-50">
              <tr>
                <th
                  scope="col"
                  class="sticky left-0 z-10 min-w-[200px] bg-gray-50 px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-600"
                >
                  {{ $t('owner.reports.annualStatement.totalCollections') }}
                </th>
                <th
                  v-for="month in MONTH_KEYS"
                  :key="month"
                  scope="col"
                  class="min-w-[72px] px-2 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-600"
                >
                  {{ $t(`owner.reports.annualStatement.months.${month}`) }}
                </th>
                <th
                  scope="col"
                  class="min-w-[96px] px-4 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-700"
                >
                  {{ $t('owner.reports.annualStatement.total') }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr class="bg-blue-50 font-semibold">
                <td class="sticky left-0 z-10 bg-blue-50 px-4 py-3 text-blue-900">
                  {{ $t('owner.reports.annualStatement.collections') }}
                </td>
                <td
                  v-for="(amount, mIdx) in statement.collections.months"
                  :key="mIdx"
                  class="px-2 py-3 text-right tabular-nums text-blue-900"
                >
                  {{ amount ? compactMoney(amount, statement.currency) : '—' }}
                </td>
                <td class="px-4 py-3 text-right tabular-nums text-blue-900">
                  {{ compactMoney(statement.collections.total, statement.currency) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <!-- Expenses & Deductions -->
      <section aria-labelledby="expenses-heading">
        <div class="mb-3">
          <h2 id="expenses-heading" class="text-lg font-semibold text-gray-900">
            {{ $t('owner.reports.annualStatement.expenses') }}
          </h2>
        </div>
        <AnnualStatementExpenses
          :expenses="statement.expenses"
          :expense-totals="statement.expenseTotals"
          :currency="statement.currency"
        />
      </section>

      <!-- Balance to Remit -->
      <section aria-labelledby="balance-heading">
        <div class="mb-3">
          <h2 id="balance-heading" class="text-lg font-semibold text-gray-900">
            {{ $t('owner.reports.annualStatement.balanceToRemit') }}
          </h2>
        </div>

        <div class="overflow-x-auto rounded-lg border border-gray-200 bg-white">
          <table class="min-w-full divide-y divide-gray-200 text-sm">
            <thead class="bg-gray-50">
              <tr>
                <th
                  scope="col"
                  class="sticky left-0 z-10 min-w-[200px] bg-gray-50 px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-600"
                >
                  {{ $t('owner.reports.annualStatement.balanceToRemit') }}
                </th>
                <th
                  v-for="month in MONTH_KEYS"
                  :key="month"
                  scope="col"
                  class="min-w-[72px] px-2 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-600"
                >
                  {{ $t(`owner.reports.annualStatement.months.${month}`) }}
                </th>
                <th
                  scope="col"
                  class="min-w-[96px] px-4 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-700"
                >
                  {{ $t('owner.reports.annualStatement.total') }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr class="bg-green-50 font-semibold">
                <td class="sticky left-0 z-10 bg-green-50 px-4 py-3 text-green-900">
                  {{ $t('owner.reports.annualStatement.balanceToRemit') }}
                </td>
                <td
                  v-for="(amount, mIdx) in statement.balanceToRemit.months"
                  :key="mIdx"
                  class="px-2 py-3 text-right tabular-nums text-green-900"
                >
                  {{ amount ? compactMoney(amount, statement.currency) : '—' }}
                </td>
                <td class="px-4 py-3 text-right tabular-nums text-green-900">
                  {{ compactMoney(statement.balanceToRemit.total, statement.currency) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Balance summary -->
        <div class="mt-3 grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div class="rounded-lg border border-green-200 bg-green-50 px-5 py-4">
            <p class="text-xs font-medium uppercase tracking-wide text-green-700">
              {{ $t('owner.reports.annualStatement.cumulativeRemitted') }}
            </p>
            <p class="mt-1 text-xl font-bold text-green-900">
              {{ formatMoney(statement.cumulativeRemitted, statement.currency) }}
            </p>
          </div>
          <div
            class="rounded-lg border px-5 py-4"
            :class="statement.outstandingBalance > 0
              ? 'border-amber-200 bg-amber-50'
              : 'border-gray-200 bg-gray-50'"
          >
            <p
              class="text-xs font-medium uppercase tracking-wide"
              :class="statement.outstandingBalance > 0 ? 'text-amber-700' : 'text-gray-500'"
            >
              {{ $t('owner.reports.annualStatement.outstandingBalance') }}
            </p>
            <p
              class="mt-1 text-xl font-bold"
              :class="statement.outstandingBalance > 0 ? 'text-amber-900' : 'text-gray-700'"
            >
              {{ formatMoney(statement.outstandingBalance, statement.currency) }}
            </p>
          </div>
        </div>
      </section>

      <!-- KPIs -->
      <section aria-labelledby="kpis-heading">
        <div class="mb-3">
          <h2 id="kpis-heading" class="sr-only">
            {{ $t('owner.reports.annualStatement.kpis.title') }}
          </h2>
        </div>
        <AnnualStatementKPIs
          :kpis="statement.kpis"
          :collections="statement.collections"
          :currency="statement.currency"
        />
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { ArrowDownTrayIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import type { AnnualOwnerStatement } from '@/types/ownerPortal'
import { ownerPortalService } from '@/services/ownerPortalService'
import { formatMoney } from '@/utils/currency'
import AnnualStatementPropertySection from './AnnualStatementPropertySection.vue'
import AnnualStatementExpenses from './AnnualStatementExpenses.vue'
import AnnualStatementKPIs from './AnnualStatementKPIs.vue'

const { t } = useI18n()

// Unique id for the year select label association
const yearSelectId = useId ? useId() : 'annual-stmt-year'

const CURRENT_YEAR = new Date().getFullYear()
const YEARS_BACK = 5

const availableYears = computed<number[]>(() => {
  const years: number[] = []
  for (let y = CURRENT_YEAR; y >= CURRENT_YEAR - YEARS_BACK; y--) {
    years.push(y)
  }
  return years
})

const selectedYear = ref<number>(CURRENT_YEAR)
const statement = ref<AnnualOwnerStatement | null>(null)
const isLoading = ref(false)
const isExporting = ref(false)
const error = ref<string | null>(null)

const MONTH_KEYS = [
  'jan', 'feb', 'mar', 'apr', 'may', 'jun',
  'jul', 'aug', 'sep', 'oct', 'nov', 'dec'
] as const

async function loadStatement(): Promise<void> {
  isLoading.value = true
  error.value = null
  try {
    statement.value = await ownerPortalService.getAnnualStatement(selectedYear.value)
  } catch (err: unknown) {
    error.value = t('owner.reports.annualStatement.loadError')
    console.error('[AnnualStatement] Failed to load statement:', err)
  } finally {
    isLoading.value = false
  }
}

function onYearChange(): void {
  loadStatement()
}

async function handleExport(): Promise<void> {
  if (!statement.value) return
  isExporting.value = true
  try {
    // Use browser print dialog for PDF export — supports native Save-as-PDF
    window.print()
  } catch (err: unknown) {
    error.value = t('owner.reports.annualStatement.exportError')
    console.error('[AnnualStatement] Failed to export PDF:', err)
  } finally {
    isExporting.value = false
  }
}

function formatGeneratedAt(dateString: string): string {
  try {
    return new Date(dateString).toLocaleString('fr-FR', {
      day: '2-digit',
      month: 'long',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    })
  } catch {
    return dateString
  }
}

function compactMoney(amount: number, currency: string): string {
  if (amount === 0) return '0'
  if (Math.abs(amount) >= 1_000_000) {
    return `${(amount / 1_000_000).toFixed(1)} M`
  }
  if (Math.abs(amount) >= 1_000) {
    return `${Math.round(amount / 1_000)} k`
  }
  return formatMoney(amount, currency)
}

function monthLabel(monthIndex: number): string {
  const idx = monthIndex - 1
  if (idx < 0 || idx > 11) return ''
  return t(`owner.reports.annualStatement.months.${MONTH_KEYS[idx]}`)
}

// Each PropertySection self-filters arrears by its own tenant names.
// This computed provides any leftover arrears not claimed by any property section,
// typed explicitly so vue-tsc can narrow the element type.
const globalArrearsRecovered = computed<AnnualOwnerStatement['arrearsRecovered']>(() => {
  if (!statement.value) return []
  const allTenantNames = new Set(
    statement.value.properties.flatMap((p) => p.tenants.map((ten) => ten.tenantName))
  )
  // Only surface arrears from tenants not attached to any property block.
  // In practice this should be empty but is kept for robustness.
  return statement.value.arrearsRecovered.filter((a) => !allTenantNames.has(a.tenantName))
})

onMounted(() => {
  loadStatement()
})
</script>

<style>
@media print {
  /* Hide everything except the statement */
  body > *:not(#app),
  nav,
  aside,
  header,
  footer,
  .sidebar,
  [role="navigation"],
  [role="banner"] {
    display: none !important;
  }

  /* Hide non-printable controls within the statement */
  .annual-statement button,
  .annual-statement select,
  .annual-statement label.sr-only {
    display: none !important;
  }

  /* Reset layout so the statement fills the page */
  .annual-statement {
    padding: 0 !important;
    margin: 0 !important;
    max-width: 100% !important;
    width: 100% !important;
  }

  /* Ensure tables don't overflow the page */
  table {
    font-size: 9pt !important;
    page-break-inside: auto;
  }
  tr {
    page-break-inside: avoid;
  }
  thead {
    display: table-header-group;
  }

  /* Keep property sections together when possible */
  section {
    page-break-inside: avoid;
  }

  /* Remove shadows and ensure border visibility */
  .rounded-lg {
    box-shadow: none !important;
  }

  /* Force background colors to print */
  * {
    -webkit-print-color-adjust: exact !important;
    print-color-adjust: exact !important;
    color-adjust: exact !important;
  }

  /* Landscape orientation for wide tables */
  @page {
    size: A4 landscape;
    margin: 10mm;
  }
}
</style>
