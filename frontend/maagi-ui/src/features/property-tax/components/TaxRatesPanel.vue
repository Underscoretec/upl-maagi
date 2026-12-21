<template>
  <div class="space-y-6" data-testid="tax-rates-panel">
    <div v-if="isLoading" class="flex items-center justify-center h-40">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
    </div>

    <div v-else-if="loadError" class="rounded-md bg-red-50 p-4 text-sm text-red-700" role="alert">
      {{ t('tax.fiscal.rates.loadError') }}
    </div>

    <div v-else-if="!ruleSet" class="bg-white shadow rounded-lg p-8 text-center text-sm text-gray-500" data-testid="rates-empty">
      {{ t('tax.fiscal.rates.none', { year }) }}
    </div>

    <template v-else>
      <div class="flex flex-wrap items-center gap-3">
        <h3 class="text-lg font-medium text-gray-900">{{ t('tax.fiscal.rates.title', { year }) }}</h3>
        <span
          v-if="ruleSet.unverified_rates"
          class="inline-flex items-center rounded-full bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800"
          data-testid="rates-unverified-badge"
        >{{ t('tax.fiscal.unverified') }}</span>
      </div>
      <p v-if="ruleSet.unverified_rates" class="text-sm text-amber-800 bg-amber-50 border border-amber-200 rounded-md p-3">
        {{ t('tax.fiscal.rates.unverifiedNote') }}
      </p>

      <!-- Rates by taxpayer category -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div v-for="group in groups" :key="group.taxpayerType" class="bg-white shadow rounded-lg" :data-testid="`rates-group-${group.taxpayerType}`">
          <div class="px-5 py-3 border-b border-gray-200">
            <h4 class="text-sm font-semibold text-gray-900">{{ taxpayerLabel(group.taxpayerType) }}</h4>
          </div>
          <table class="min-w-full">
            <tbody class="divide-y divide-gray-100">
              <tr v-for="rate in group.rates" :key="rate.category">
                <td class="px-5 py-3 text-sm text-gray-900">
                  {{ categoryLabel(rate.category) }}
                  <span class="block text-xs text-gray-500">{{ t('tax.fiscal.rates.appliedOn', { base: baseLabel(rate.base) }) }}</span>
                </td>
                <td class="px-5 py-3 text-right text-lg font-semibold tabular-nums text-gray-900">
                  {{ formatPercentFromBps(rate.rate_bps, String(locale)) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Calendar -->
      <div v-if="windows.length || splits.length" class="bg-white shadow rounded-lg">
        <div class="px-5 py-3 border-b border-gray-200">
          <h4 class="text-sm font-semibold text-gray-900">{{ t('tax.fiscal.rates.calendarTitle') }}</h4>
        </div>
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 p-5 text-sm">
          <div v-if="windows.length">
            <h5 class="text-xs font-medium text-gray-500 uppercase tracking-wider mb-2">{{ t('tax.fiscal.rates.declarationDates') }}</h5>
            <ul class="space-y-1.5">
              <li v-for="w in windows" :key="w.taxpayer_category" class="flex justify-between gap-3">
                <span class="text-gray-700">{{ calendarLabel(w.taxpayer_category) }}</span>
                <span class="text-gray-900 text-right">{{ windowText(w.start, w.end) }}</span>
              </li>
            </ul>
          </div>
          <div v-if="splits.length">
            <h5 class="text-xs font-medium text-gray-500 uppercase tracking-wider mb-2">{{ t('tax.fiscal.rates.instalmentDates') }}</h5>
            <ul class="space-y-2">
              <li v-for="s in splits" :key="s.taxpayer_category">
                <span class="text-gray-700">{{ calendarLabel(s.taxpayer_category) }}</span>
                <span class="block text-gray-900">{{ splitText(s.percentages, s.dates) }}</span>
              </li>
            </ul>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import propertyTaxApi, { type TaxRuleSet } from '@/services/propertyTaxApi'
import { formatCalendarDate } from '@/utils/date'
import { calendarCategoryLabel, formatPercentFromBps, groupRatesByTaxpayer, packLabel } from '../utils/fiscal'

const props = defineProps<{ year: number }>()

const { t, te, locale } = useI18n()

const ruleSet = ref<TaxRuleSet | null>(null)
const isLoading = ref(false)
const loadError = ref(false)

const taxpayerCategories = computed(() => ruleSet.value?.taxpayer_categories ?? [])
const groups = computed(() =>
  groupRatesByTaxpayer(
    ruleSet.value?.rates,
    taxpayerCategories.value.map((c) => c.code),
    (ruleSet.value?.categories ?? []).map((c) => c.code)
  )
)
const windows = computed(() => ruleSet.value?.calendar?.declaration_windows ?? [])
const splits = computed(() => ruleSet.value?.calendar?.instalment_splits ?? [])

function labelOrFallback(key: string, fallback: string): string {
  return te(key) ? t(key) : fallback
}
// Taxpayer and rate category labels come from the country pack.
const taxpayerLabel = (type: string) => {
  const c = taxpayerCategories.value.find((x) => x.code === type)
  return c ? packLabel(c.labels, locale.value, type) : type
}
// Each tax is named per language by the pack; its short name (code in capitals) otherwise.
const categoryLabel = (c: string) => {
  const tax = (ruleSet.value?.categories ?? []).find((x) => x.code === c)
  return packLabel(tax?.labels, locale.value, tax?.label || c.toUpperCase())
}
const baseLabel = (b: string) => labelOrFallback(`tax.fiscal.rates.base.${b}`, '')
const calendarLabel = (c: string) => calendarCategoryLabel(taxpayerCategories.value, c, locale.value)

const fmt = (d: string) => formatCalendarDate(d, { format: { day: 'numeric', month: 'short', year: 'numeric' } })

function windowText(start: string, end: string): string {
  return start === end ? fmt(start) : t('tax.fiscal.rates.fromTo', { start: fmt(start), end: fmt(end) })
}

function splitText(percentages?: number[] | null, dates?: string[] | null): string {
  return (dates ?? []).map((d, i) => `${percentages?.[i] ?? ''} % - ${fmt(d)}`).join(' / ')
}

async function load() {
  isLoading.value = true
  loadError.value = false
  ruleSet.value = null
  try {
    const sets = await propertyTaxApi.listTaxRuleSets()
    const match = sets.find((s) => s.fiscal_year === props.year)
    ruleSet.value = match ? await propertyTaxApi.getTaxRuleSet(match.id) : null
  } catch {
    loadError.value = true
  } finally {
    isLoading.value = false
  }
}

watch(() => props.year, load)
onMounted(load)
</script>
