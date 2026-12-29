<!--
  TaxServicesView — the expanded tax service (property tax redesign P0.5e): the agency's prices for the work it can
  sell on top of paying the tax (zero until it sets them; an owner is charged only what they signed for), and the
  year's report per owner: the work done, the fees charged and the time spent on tax tasks, to see whether the prices
  cover the work.
-->
<template>
  <div class="space-y-6 p-6" data-testid="tax-services">
    <div>
      <h1 class="text-2xl font-bold text-ink">{{ t('tax.services.title') }}</h1>
      <p class="mt-1 text-sm text-secondary-600">{{ t('tax.services.subtitle') }}</p>
    </div>

    <section class="rounded-lg bg-white p-4 shadow sm:p-6" data-testid="tax-service-prices">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 class="text-lg font-medium text-ink">{{ t('tax.services.prices.title') }}</h2>
          <p class="mt-0.5 text-sm text-secondary-600">{{ t('tax.services.prices.help') }}</p>
        </div>
        <DsButton v-if="canManageTax" size="sm" :loading="saving" :disabled="!dirty" data-testid="tax-service-prices-save" @click="savePrices">
          {{ t('common.save') }}
        </DsButton>
      </div>
      <table class="mt-4 min-w-full divide-y divide-line text-sm">
        <thead>
          <tr class="text-left text-xs font-medium uppercase tracking-wider text-secondary-500">
            <th class="py-2 pr-4">{{ t('tax.services.columns.service') }}</th>
            <th class="py-2 pr-4">{{ t('tax.services.columns.unit') }}</th>
            <th class="py-2 text-right">{{ t('tax.services.columns.price', { currency }) }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-line">
          <tr v-for="p in prices" :key="p.service" :data-testid="`tax-service-price-${p.service}`">
            <td class="py-2 pr-4 font-medium text-ink">{{ t(`tax.services.service.${p.service}`) }}</td>
            <td class="py-2 pr-4 text-secondary-600">{{ t(`tax.services.unit.${p.unit}`) }}</td>
            <td class="py-2 text-right">
              <input
                v-model.number="edits[p.service]"
                type="number"
                min="0"
                step="1"
                :disabled="!canManageTax"
                :aria-label="t(`tax.services.service.${p.service}`)"
                class="w-32 rounded-md border-gray-300 text-right text-sm tabular-nums"
                :data-testid="`tax-service-price-input-${p.service}`"
              />
            </td>
          </tr>
        </tbody>
      </table>
      <p class="mt-3 text-xs text-secondary-500">{{ t('tax.services.prices.included') }}</p>
    </section>

    <section class="rounded-lg bg-white p-4 shadow sm:p-6" data-testid="tax-service-report">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 class="text-lg font-medium text-ink">{{ t('tax.services.report.title') }}</h2>
          <p class="mt-0.5 text-sm text-secondary-600">{{ t('tax.services.report.help') }}</p>
        </div>
        <select v-model.number="year" class="rounded-md border-gray-300 text-sm" :aria-label="t('tax.ownerReport.year')" data-testid="tax-service-report-year">
          <option v-for="y in years" :key="y" :value="y">{{ y }}</option>
        </select>
      </div>
      <p v-if="report && !report.rows.length" class="mt-3 text-sm text-secondary-500">{{ t('tax.services.report.empty', { year }) }}</p>
      <div v-else-if="report" class="mt-4 overflow-x-auto">
        <table class="min-w-full divide-y divide-line text-sm">
          <thead>
            <tr class="text-left text-xs font-medium uppercase tracking-wider text-secondary-500">
              <th class="py-2 pr-4">{{ t('tax.services.report.owner') }}</th>
              <th class="py-2 pr-4">{{ t('tax.services.report.work') }}</th>
              <th class="py-2 pr-4 text-right">{{ t('tax.services.report.fees') }}</th>
              <th class="py-2 pr-4 text-right">{{ t('tax.services.report.time') }}</th>
              <th class="py-2 text-right">{{ t('tax.services.report.perHour') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-line">
            <tr v-for="r in report.rows" :key="r.owner_id ?? 'unassigned'" :data-testid="`tax-service-report-${r.owner_id ?? 'unassigned'}`">
              <td class="py-2 pr-4 font-medium text-ink">{{ r.unassigned ? t('tax.services.report.unassigned') : titledName(r.owner_name, r.owner_salutation, t) }}</td>
              <td class="py-2 pr-4 text-secondary-700">{{ workSummary(r.work) || '—' }}</td>
              <td class="py-2 pr-4 text-right tabular-nums">{{ money(r.fees) }}</td>
              <td class="py-2 pr-4 text-right tabular-nums">{{ hours(r.minutes) }}</td>
              <td class="py-2 text-right tabular-nums">{{ r.minutes ? money(r.fee_per_hour) : '—' }}</td>
            </tr>
          </tbody>
          <tfoot>
            <tr class="font-semibold">
              <td class="py-2 pr-4">{{ t('tax.services.report.total') }}</td>
              <td></td>
              <td class="py-2 pr-4 text-right tabular-nums">{{ money(report.fees) }}</td>
              <td class="py-2 pr-4 text-right tabular-nums">{{ hours(report.minutes) }}</td>
              <td></td>
            </tr>
          </tfoot>
        </table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { DsButton } from '@/shared/components/ds'
import { taxDocumentApi, type TaxServiceCode, type TaxServicePrice, type TaxServiceReport } from '@/services/taxDocumentApi'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits, toMinorUnits } from '@/utils/currency'
import { useTaxPermissions } from '../composables/useTaxPermissions'

const { t } = useI18n()
const toast = useToast()
const { canManageTax } = useTaxPermissions()

const prices = ref<TaxServicePrice[]>([])
const edits = reactive<Record<string, number>>({})
const saving = ref(false)
// 0 until the first answer: the API opens on the latest year with tax files (January still shows the closing year).
const year = ref(0)
const report = ref<TaxServiceReport | null>(null)

const currency = computed(() => prices.value[0]?.currency || report.value?.currency || 'XOF')
const years = computed(() => {
  const to = new Date().getFullYear()
  return [to, to - 1, to - 2]
})
const dirty = computed(() => prices.value.some((p) => toMinorUnits(edits[p.service] ?? 0, currency.value) !== p.amount))
const money = (minor: number) => formatMoney(fromMinorUnits(minor, currency.value), currency.value)
const hours = (minutes: number) => (minutes ? t('tax.services.report.hours', { h: Math.floor(minutes / 60), m: String(minutes % 60).padStart(2, '0') }) : '—')
const workSummary = (work: Partial<Record<TaxServiceCode, number>>) =>
  Object.entries(work)
    .filter(([, n]) => (n ?? 0) > 0)
    .map(([k, n]) => `${t(`tax.services.service.${k}`)} × ${n}`)
    .join(', ')

function setEdits(list: TaxServicePrice[]): void {
  prices.value = list
  for (const p of list) edits[p.service] = fromMinorUnits(p.amount, p.currency || 'XOF')
}

async function loadPrices(): Promise<void> {
  try {
    setEdits(await taxDocumentApi.servicePrices())
  } catch {
    toast.error(t('tax.services.loadError'))
  }
}

async function loadReport(): Promise<void> {
  try {
    report.value = await taxDocumentApi.serviceReport(year.value || undefined)
    if (!year.value) year.value = report.value.fiscal_year
  } catch {
    report.value = null
    toast.error(t('tax.services.loadError'))
  }
}

async function savePrices(): Promise<void> {
  saving.value = true
  try {
    setEdits(
      await taxDocumentApi.setServicePrices(
        prices.value.map((p) => ({ service: p.service, amount: Math.max(0, toMinorUnits(edits[p.service] ?? 0, currency.value)) }))
      )
    )
    toast.success(t('tax.services.prices.saved'))
  } catch {
    toast.error(t('tax.services.saveError'))
  } finally {
    saving.value = false
  }
}

watch(year, (_, old) => {
  if (old) loadReport()
})
onMounted(() => {
  loadPrices()
  loadReport()
})
</script>
