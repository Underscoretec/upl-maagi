<script setup lang="ts">
/**
 * Entry grid of a DGI account statement: one row per notice, the columns of the paper statement, then the
 * total row as printed, typed separately. Under the grid the rows are checked against the total.
 */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PlusIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { DsButton, DsIconButton } from '@/shared/components/ds'
import { formatMoney, fromMinorUnits, toMinorUnits } from '@/utils/currency'
import type { TaxAuthorityPost } from '@/services/propertyTaxApi'
import {
  AMOUNT_COLUMNS,
  emptyGridRow,
  parseMinor,
  totalGaps,
  type AmountColumn,
  type GridRow,
  type StatementAmounts
} from '../utils/taxStatements'

const props = defineProps<{
  rows: GridRow[]
  total: StatementAmounts
  currency: string
  posts?: TaxAuthorityPost[]
  readonly?: boolean
}>()
const emit = defineEmits<{
  (e: 'update:rows', v: GridRow[]): void
  (e: 'update:total', v: StatementAmounts): void
}>()

const { t } = useI18n()
const datalistId = `statement-posts-${Math.random().toString(36).slice(2, 8)}`

const gaps = computed(() => totalGaps(props.rows, props.total))
const hasRows = computed(() => props.rows.length > 0)

function fmt(minor: number): string {
  return formatMoney(fromMinorUnits(minor, props.currency), props.currency)
}
function display(minor: number): string {
  return minor ? String(fromMinorUnits(minor, props.currency)) : ''
}
function setAmount(row: GridRow, column: AmountColumn, text: string): void {
  row[column] = parseMinor(text, (n) => toMinorUnits(n, props.currency))
  emit('update:rows', props.rows)
}
function setTotal(column: AmountColumn, text: string): void {
  emit('update:total', { ...props.total, [column]: parseMinor(text, (n) => toMinorUnits(n, props.currency)) })
}
function setYear(row: GridRow, text: string): void {
  const n = parseInt(text, 10)
  row.fiscal_year = Number.isFinite(n) ? n : null
  emit('update:rows', props.rows)
}
function onPost(row: GridRow, code: string): void {
  row.accounting_post = code
  const known = props.posts?.find((p) => p.code === code.trim())
  if (known?.name && !row.accounting_post_name) row.accounting_post_name = known.name
  emit('update:rows', props.rows)
}
function addRow(): void {
  emit('update:rows', [...props.rows, emptyGridRow()])
}
function removeRow(key: number): void {
  emit('update:rows', props.rows.filter((r) => r.key !== key))
}

const cellInput = 'h-9 w-full rounded-md border border-line bg-white px-2 text-sm text-ink focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500/30 disabled:bg-secondary-50'
</script>

<template>
  <div class="space-y-3" data-testid="statement-grid">
    <div class="overflow-x-auto rounded-lg border border-line">
      <table class="min-w-[90rem] text-sm">
        <thead class="bg-secondary-50">
          <tr class="text-left text-xs font-medium uppercase tracking-wider text-secondary-600">
            <th class="px-2 py-2">{{ t('tax.statements.grid.position') }}</th>
            <th class="px-2 py-2">{{ t('tax.statements.grid.article') }}</th>
            <th class="px-2 py-2">{{ t('tax.statements.grid.cadastral') }}</th>
            <th class="px-2 py-2">{{ t('tax.statements.grid.post') }}</th>
            <th class="px-2 py-2">{{ t('tax.statements.grid.postName') }}</th>
            <th class="px-2 py-2">{{ t('tax.statements.grid.year') }}</th>
            <th v-for="c in AMOUNT_COLUMNS" :key="c" class="px-2 py-2 text-right">{{ t(`tax.statements.columns.${c}`) }}</th>
            <th v-if="!readonly" class="px-2 py-2"><span class="sr-only">{{ t('tax.statements.grid.remove') }}</span></th>
          </tr>
        </thead>
        <tbody class="divide-y divide-line">
          <tr v-if="!hasRows">
            <td :colspan="AMOUNT_COLUMNS.length + 7" class="px-3 py-6 text-center text-secondary-500" data-testid="statement-grid-empty">
              {{ t('tax.statements.grid.empty') }}
            </td>
          </tr>
          <tr v-for="(row, i) in rows" :key="row.key" class="align-top" :data-testid="`statement-row-${i}`">
            <td class="w-10 px-2 py-1 text-secondary-500">{{ i + 1 }}</td>
            <td class="w-44 px-2 py-1">
              <input v-model="row.article_number" :class="cellInput" :disabled="readonly" inputmode="numeric" autocomplete="off" :aria-label="t('tax.statements.grid.article')" :data-testid="`statement-article-${i}`" />
            </td>
            <td class="w-36 px-2 py-1">
              <input v-model="row.cadastral_reference" :class="cellInput" :disabled="readonly" autocomplete="off" :aria-label="t('tax.statements.grid.cadastral')" :data-testid="`statement-cadastral-${i}`" />
            </td>
            <td class="w-24 px-2 py-1">
              <input :value="row.accounting_post" :list="datalistId" :class="cellInput" :disabled="readonly" autocomplete="off" :aria-label="t('tax.statements.grid.post')" :data-testid="`statement-post-${i}`" @input="onPost(row, ($event.target as HTMLInputElement).value)" />
            </td>
            <td class="w-44 px-2 py-1">
              <input v-model="row.accounting_post_name" :class="cellInput" :disabled="readonly" autocomplete="off" :aria-label="t('tax.statements.grid.postName')" :data-testid="`statement-post-name-${i}`" />
            </td>
            <td class="w-20 px-2 py-1">
              <input :value="row.fiscal_year ?? ''" :class="cellInput" :disabled="readonly" inputmode="numeric" maxlength="4" autocomplete="off" :aria-label="t('tax.statements.grid.year')" :data-testid="`statement-year-${i}`" @change="setYear(row, ($event.target as HTMLInputElement).value)" />
            </td>
            <td v-for="c in AMOUNT_COLUMNS" :key="c" class="w-28 px-2 py-1">
              <input :value="display(row[c])" :class="[cellInput, 'text-right tabular-nums']" :disabled="readonly" inputmode="decimal" autocomplete="off" :aria-label="t(`tax.statements.columns.${c}`)" :data-testid="`statement-${c}-${i}`" @change="setAmount(row, c, ($event.target as HTMLInputElement).value)" />
            </td>
            <td v-if="!readonly" class="px-2 py-1">
              <DsIconButton :label="t('tax.statements.grid.remove')" size="sm" :data-testid="`statement-remove-${i}`" @click="removeRow(row.key)"><TrashIcon class="h-4 w-4" /></DsIconButton>
            </td>
          </tr>
        </tbody>
        <tfoot class="bg-secondary-50">
          <tr class="align-top font-medium" data-testid="statement-total-row">
            <td :colspan="6" class="px-2 py-2 text-right text-xs uppercase tracking-wider text-secondary-600">{{ t('tax.statements.grid.totalPrinted') }}</td>
            <td v-for="c in AMOUNT_COLUMNS" :key="c" class="px-2 py-1">
              <input :value="display(total[c])" :class="[cellInput, 'text-right tabular-nums']" :disabled="readonly" inputmode="decimal" autocomplete="off" :aria-label="t('tax.statements.grid.totalOf', { column: t(`tax.statements.columns.${c}`) })" :data-testid="`statement-total-${c}`" @change="setTotal(c, ($event.target as HTMLInputElement).value)" />
            </td>
            <td v-if="!readonly"></td>
          </tr>
        </tfoot>
      </table>
    </div>
    <datalist :id="datalistId">
      <option v-for="p in posts ?? []" :key="p.code" :value="p.code">{{ p.name }}</option>
    </datalist>

    <div class="flex flex-wrap items-center justify-between gap-3">
      <DsButton v-if="!readonly" variant="secondary" size="sm" data-testid="statement-add-row" @click="addRow">
        <template #icon><PlusIcon class="h-4 w-4" aria-hidden="true" /></template>
        {{ t('tax.statements.grid.addRow') }}
      </DsButton>
      <p v-if="hasRows" class="text-sm" :class="gaps.length ? 'text-warning-700' : 'text-success-700'" role="status" data-testid="statement-total-check">
        <template v-if="gaps.length === 0">{{ t('tax.statements.grid.addsUp') }}</template>
        <template v-else>
          {{ t('tax.statements.grid.differs') }}
          <span v-for="(g, i) in gaps" :key="g.column" :data-testid="`statement-gap-${g.column}`">
            {{ i > 0 ? '; ' : '' }}{{ t('tax.statements.grid.gap', { amount: fmt(Math.abs(g.difference)), column: t(`tax.statements.columns.${g.column}`), direction: g.difference > 0 ? t('tax.statements.grid.more') : t('tax.statements.grid.less') }) }}
          </span>
        </template>
      </p>
    </div>
  </div>
</template>
