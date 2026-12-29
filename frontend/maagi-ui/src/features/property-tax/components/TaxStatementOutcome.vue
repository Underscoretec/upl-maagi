<script setup lang="ts">
/** A recorded DGI account statement: each row with what recording did and the differences left to follow up. */
import { useI18n } from 'vue-i18n'
import { DsBadge } from '@/shared/components/ds'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatDateTime } from '@/utils/date'
import { differenceKey, differenceShowsAmounts, hasOpenDifference, recordedEffects, rowDifferences, rowOutcome, type StatementRow } from '../utils/taxStatements'

const props = defineProps<{
  rows: StatementRow[]
  currency: string
  /** The agent may resolve differences (tax:manage). */
  canResolve?: boolean
  /** The statement's file is not attached: resolving waits for it. */
  fileMissing?: boolean
}>()
const emit = defineEmits<{ (e: 'resolve', row: StatementRow): void }>()
const { t, locale } = useI18n()

function fmt(minor: number): string {
  return formatMoney(fromMinorUnits(minor, props.currency), props.currency)
}
</script>

<template>
  <ul class="space-y-3" data-testid="statement-outcome">
    <li v-for="(r, i) in rows" :key="r.id ?? i" class="rounded-lg border border-line bg-white p-4" :data-testid="`statement-outcome-row-${i}`">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="space-y-0.5 text-sm">
          <p class="font-medium text-ink">
            {{ t('tax.statements.outcome.rowTitle', { position: r.position, year: r.fiscal_year }) }}
            <span v-if="r.article_number" class="ml-2 font-normal text-secondary-600">{{ t('tax.files.articleNumberShort', { number: r.article_number }) }}</span>
          </p>
          <p class="text-secondary-600">
            <span v-if="r.cadastral_reference">{{ r.cadastral_reference }}</span>
            <span v-if="r.accounting_post"> · {{ t('tax.statements.outcome.post', { post: r.accounting_post }) }}{{ r.accounting_post_name ? ` – ${r.accounting_post_name}` : '' }}</span>
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <DsBadge v-if="rowOutcome(r.match)" :tone="rowOutcome(r.match)!.tone" :data-testid="`statement-match-${i}`">
            {{ t(`tax.statements.outcome.match.${rowOutcome(r.match)!.key}`) }}
          </DsBadge>
          <router-link
            v-if="r.dossier_id"
            :to="{ name: 'property-tax-file', params: { id: r.dossier_id } }"
            class="text-sm font-medium text-primary-700 hover:underline"
            :data-testid="`statement-file-link-${i}`"
          >
            {{ t('tax.statements.outcome.openFile') }}
          </router-link>
        </div>
      </div>

      <dl class="mt-3 grid grid-cols-2 gap-x-4 gap-y-1 text-sm sm:grid-cols-4">
        <div><dt class="text-xs text-secondary-500">{{ t('tax.statements.columns.amount_issued') }}</dt><dd class="tabular-nums">{{ fmt(r.amount_issued) }}</dd></div>
        <div><dt class="text-xs text-secondary-500">{{ t('tax.statements.columns.paid') }}</dt><dd class="tabular-nums">{{ fmt(r.paid) }}</dd></div>
        <div><dt class="text-xs text-secondary-500">{{ t('tax.statements.columns.payment_in_progress') }}</dt><dd class="tabular-nums">{{ fmt(r.payment_in_progress) }}</dd></div>
        <div><dt class="text-xs text-secondary-500">{{ t('tax.statements.columns.remaining') }}</dt><dd class="tabular-nums">{{ fmt(r.remaining) }}</dd></div>
      </dl>

      <div v-if="recordedEffects(r).length" class="mt-3" :data-testid="`statement-effects-${i}`">
        <p class="text-xs font-medium uppercase tracking-wider text-secondary-500">{{ t('tax.statements.outcome.recorded') }}</p>
        <ul class="mt-1 list-disc space-y-0.5 pl-5 text-sm text-ink">
          <li v-for="e in recordedEffects(r)" :key="e.key">{{ t(`tax.statements.outcome.effect.${e.key}`, { amount: fmt(e.amount) }) }}</li>
        </ul>
      </div>

      <div v-if="rowDifferences(r).length" class="mt-3 rounded-md bg-warning-50 p-3" :data-testid="`statement-differences-${i}`">
        <p class="text-xs font-medium uppercase tracking-wider text-warning-700">{{ t('tax.statements.outcome.differences') }}</p>
        <ul class="mt-1 space-y-1 text-sm text-warning-900">
          <li v-for="d in rowDifferences(r)" :key="d.code">
            {{ t(differenceKey(d.code)) }}
            <span v-if="differenceShowsAmounts(d.code, d)" class="block text-xs text-secondary-700">
              {{ t('tax.statements.outcome.bothAmounts', { dgi: fmt(d.dgi_amount), maagi: fmt(d.maagi_amount) }) }}
            </span>
          </li>
        </ul>
        <div v-if="r.resolution" class="mt-2 rounded border border-success-200 bg-white p-2 text-sm" :data-testid="`statement-resolution-${i}`">
          <p class="font-medium text-success-700">{{ t(`tax.statements.resolve.outcomes.${r.resolution.outcome}`) }}</p>
          <p v-if="r.resolution.note" class="text-secondary-700">{{ r.resolution.note }}</p>
          <p class="text-xs text-secondary-500">{{ t('tax.statements.resolve.resolvedOn', { date: formatDateTime(r.resolution.resolved_at, locale) }) }}</p>
        </div>
        <div v-else-if="canResolve && hasOpenDifference(r)" class="mt-2 flex flex-wrap items-center gap-2">
          <button
            type="button"
            class="rounded-md border border-warning-300 bg-white px-3 py-1 text-sm font-medium text-warning-800 hover:bg-warning-100 disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="fileMissing"
            :data-testid="`statement-resolve-${i}`"
            @click="emit('resolve', r)"
          >{{ t('tax.statements.resolve.action') }}</button>
          <span v-if="fileMissing" class="text-xs text-secondary-600">{{ t('tax.statements.resolve.needsFile') }}</span>
        </div>
      </div>
    </li>
  </ul>
</template>
