<script setup lang="ts">
/**
 * The payments a receipt proves: the payments without a receipt at its accounting post (sent Payment Center
 * payments and payments by the owner), the receipt's own payments, a checkbox and an amount for each. Typing an
 * article number ticks the matching payment.
 */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsInput } from '@/shared/components/ds'
import SelectMenu from '@/shared/components/ui/SelectMenu.vue'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { titledName } from '@/utils/partyName'
import { candidateKey, candidatesForArticle, lineKey, tickByArticle, type ReceiptCandidate, type ReceiptLine } from '../utils/taxReceipts'

const props = defineProps<{
  candidates: ReceiptCandidate[]
  /** The payments the receipt already proves, still ticked unless the agent unticks them. */
  kept: ReceiptLine[]
  ticked: Set<string>
  /** Amounts as typed (major units), by payment key; empty means the payment's own. */
  amounts: Record<string, string>
  days: number
  currency: string
  loading?: boolean
  readonly?: boolean
}>()
const emit = defineEmits<{
  (e: 'update:ticked', v: Set<string>): void
  (e: 'update:amounts', v: Record<string, string>): void
  (e: 'update:days', v: number): void
}>()
const { t } = useI18n()

const article = ref('')
const matches = computed(() => candidatesForArticle(props.candidates, article.value))
const dayOptions = computed(() => [
  { value: 30, label: t('tax.receipts.picker.days.30') },
  { value: 90, label: t('tax.receipts.picker.days.90') },
  { value: 365, label: t('tax.receipts.picker.days.365') },
  { value: 0, label: t('tax.receipts.picker.days.any') }
])
const keptOnly = computed(() => props.kept.filter((l) => !props.candidates.some((c) => candidateKey(c) === lineKey(l))))

function fmt(minor: number, currency: string = props.currency): string {
  return formatMoney(fromMinorUnits(minor, currency), currency)
}

function toggle(key: string, on: boolean): void {
  const next = new Set(props.ticked)
  if (on) next.add(key)
  else next.delete(key)
  emit('update:ticked', next)
}

function setAmount(key: string, v: string): void {
  emit('update:amounts', { ...props.amounts, [key]: v })
}

function onArticle(v: string): void {
  article.value = v
  emit('update:ticked', tickByArticle(props.candidates, props.ticked, v))
}
</script>

<template>
  <div class="space-y-3" data-testid="receipt-picker">
    <div v-if="!readonly" class="flex flex-wrap items-end gap-3">
      <label class="min-w-[12rem] text-xs text-secondary-600">
        {{ t('tax.receipts.picker.article') }}
        <DsInput :model-value="article" size="sm" autocomplete="off" :placeholder="t('tax.receipts.picker.articlePlaceholder')" data-testid="receipt-picker-article" @update:model-value="onArticle" />
      </label>
      <div class="w-52">
        <SelectMenu :model-value="days" :options="dayOptions" :aria-label="t('tax.receipts.picker.window')" data-testid="receipt-picker-days" @update:model-value="(v: number) => emit('update:days', Number(v))" />
      </div>
      <p v-if="article && matches.length === 0" class="text-xs text-warning-700" role="status">{{ t('tax.receipts.picker.noArticle') }}</p>
    </div>

    <p v-if="loading" class="text-sm text-secondary-600">{{ t('tax.receipts.picker.loading') }}</p>
    <p v-else-if="candidates.length === 0 && keptOnly.length === 0" class="text-sm text-secondary-600" data-testid="receipt-picker-empty">{{ t('tax.receipts.picker.none') }}</p>

    <ul v-if="candidates.length || keptOnly.length" class="divide-y divide-line rounded-lg border border-line">
      <li v-for="l in keptOnly" :key="lineKey(l)" class="flex flex-wrap items-center gap-3 px-3 py-2 text-sm" :data-testid="`receipt-picker-kept-${lineKey(l)}`">
        <input type="checkbox" class="h-4 w-4" :checked="ticked.has(lineKey(l))" :disabled="readonly" :aria-label="t('tax.receipts.picker.tick')" @change="toggle(lineKey(l), ($event.target as HTMLInputElement).checked)" />
        <div class="min-w-0 flex-1">
          <router-link :to="{ name: 'property-tax-file', params: { id: l.dossier_id } }" class="font-medium text-primary-700 hover:underline">{{ t('tax.receipts.picker.taxFile') }}</router-link>
          <span class="ml-2 text-xs text-secondary-600">{{ l.allocation_id ? t('tax.receipts.picker.paymentCenter') : t('tax.receipts.picker.byOwner') }}<template v-if="l.article_number"> · {{ t('tax.receipts.picker.articleShort', { number: l.article_number }) }}</template></span>
        </div>
        <template v-if="ticked.has(lineKey(l))">
          <DsInput v-if="!readonly" :model-value="amounts[lineKey(l)] ?? String(fromMinorUnits(l.amount, currency))" size="sm" class="!w-32 text-right" inputmode="decimal" :aria-label="t('tax.receipts.picker.lineAmount')" @update:model-value="(v: string) => setAmount(lineKey(l), v)" />
          <span v-else class="tabular-nums">{{ fmt(l.amount) }}</span>
        </template>
      </li>

      <li v-for="c in candidates" :key="candidateKey(c)" class="flex flex-wrap items-center gap-3 px-3 py-2 text-sm" :class="{ 'bg-primary-50/40': ticked.has(candidateKey(c)) }" :data-testid="`receipt-picker-${candidateKey(c)}`">
        <input type="checkbox" class="h-4 w-4" :checked="ticked.has(candidateKey(c))" :disabled="readonly" :aria-label="t('tax.receipts.picker.tick')" @change="toggle(candidateKey(c), ($event.target as HTMLInputElement).checked)" />
        <div class="min-w-0 flex-1">
          <p class="font-medium text-ink">
            {{ titledName(c.owner_name, c.owner_salutation, t) }}
            <router-link :to="{ name: 'property-tax-file', params: { id: c.dossier_id } }" class="ml-1 text-xs font-normal text-primary-700 hover:underline">{{ c.asset_label }}</router-link>
          </p>
          <p class="text-xs text-secondary-600">
            <template v-if="c.instalment_number">{{ t('tax.receipts.picker.instalment', { number: c.instalment_number, year: c.fiscal_year }) }}</template>
            <template v-else>{{ t('tax.files.payments.ofYear', { year: c.fiscal_year }) }}</template>
            · {{ c.kind === 'allocation' ? t('tax.receipts.picker.paymentCenter') : t('tax.receipts.picker.byOwner') }}
            · {{ formatCalendarDate(c.paid_on) }}
            <template v-if="c.accounting_post"> · {{ c.accounting_post }}</template>
            <template v-if="c.article_number"> · {{ t('tax.receipts.picker.articleShort', { number: c.article_number }) }}</template>
          </p>
        </div>
        <template v-if="ticked.has(candidateKey(c))">
          <DsInput v-if="!readonly" :model-value="amounts[candidateKey(c)] ?? String(fromMinorUnits(c.amount, c.currency))" size="sm" class="!w-32 text-right" inputmode="decimal" :aria-label="t('tax.receipts.picker.lineAmount')" :data-testid="`receipt-picker-amount-${candidateKey(c)}`" @update:model-value="(v: string) => setAmount(candidateKey(c), v)" />
          <span v-else class="tabular-nums">{{ fmt(c.amount, c.currency) }}</span>
        </template>
        <span v-else class="tabular-nums text-secondary-600">{{ fmt(c.amount, c.currency) }}</span>
      </li>
    </ul>
  </div>
</template>
