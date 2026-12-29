<script setup lang="ts">
/**
 * Parts 2 to 4 of a statement downloaded from the DGI (property tax redesign P0.5d): each payment the DGI booked per
 * notice (with what recording did once recorded), the tax withheld by renters that the DGI applied to notices, and the
 * withheld tax it has not applied yet.
 */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsBadge } from '@/shared/components/ds'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { differenceKey, type StatementPayment, type StatementWithholding } from '../utils/taxStatements'

const props = defineProps<{ payments: StatementPayment[]; withholdings: StatementWithholding[]; currency: string; recorded: boolean }>()
const { t } = useI18n()

const applied = computed(() => props.withholdings.filter((w) => w.part === 3))
const unapplied = computed(() => props.withholdings.filter((w) => w.part === 4))
const paymentsTotal = computed(() => props.payments.reduce((s, p) => s + p.amount, 0))

function fmt(minor: number): string {
  return formatMoney(fromMinorUnits(minor, props.currency), props.currency)
}
const tone = (m?: string) => (m === 'recorded' ? 'success' : m === 'unmatched' ? 'warning' : 'neutral')
</script>

<template>
  <div class="space-y-6" data-testid="statement-parts">
    <section v-if="payments.length" data-testid="statement-payments">
      <h3 class="text-base font-medium text-ink">{{ t('tax.statements.parts.paymentsTitle') }}</h3>
      <p class="mb-2 text-sm text-secondary-600">{{ t(recorded ? 'tax.statements.parts.paymentsRecordedHelp' : 'tax.statements.parts.paymentsHelp') }}</p>
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-line text-sm">
          <thead>
            <tr class="text-left text-xs font-medium uppercase tracking-wider text-secondary-500">
              <th class="py-2 pr-3">#</th>
              <th class="py-2 pr-3">{{ t('tax.statements.parts.article') }}</th>
              <th class="py-2 pr-3">{{ t('tax.statements.parts.mode') }}</th>
              <th class="py-2 pr-3">{{ t('tax.statements.parts.settledOn') }}</th>
              <th class="py-2 pr-3">{{ t('tax.statements.parts.receipt') }}</th>
              <th class="py-2 pr-3 text-right">{{ t('tax.statements.parts.amount') }}</th>
              <th v-if="recorded" class="py-2 pr-3">{{ t('tax.statements.parts.outcome') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-line">
            <tr v-for="(p, i) in payments" :key="p.id" class="align-top" :data-testid="`statement-payment-${i}`">
              <td class="py-2 pr-3 tabular-nums">{{ p.position }}</td>
              <td class="py-2 pr-3 tabular-nums">{{ p.article_number }}</td>
              <td class="py-2 pr-3">{{ p.payment_mode }}<span v-if="p.payment_reference" class="block text-xs text-secondary-500">{{ p.payment_reference }}</span></td>
              <td class="py-2 pr-3">{{ p.settled_on ? formatCalendarDate(p.settled_on) : p.ordered_on ? formatCalendarDate(p.ordered_on) : '-' }}</td>
              <td class="py-2 pr-3">{{ p.receipt_number || '-' }}</td>
              <td class="py-2 pr-3 text-right tabular-nums">
                {{ fmt(p.amount) }}
                <span v-if="p.in_progress" class="block text-xs text-secondary-500">{{ t('tax.statements.parts.inProgress', { amount: fmt(p.in_progress) }) }}</span>
              </td>
              <td v-if="recorded" class="py-2 pr-3">
                <DsBadge v-if="p.match" :tone="tone(p.match)" :data-testid="`statement-payment-match-${i}`">{{ t(`tax.statements.parts.match.${p.match}`) }}</DsBadge>
                <span v-for="d in p.differences ?? []" :key="d.code" class="mt-1 block text-xs text-warning-800">
                  {{ t(differenceKey(d.code)) }} {{ t('tax.statements.outcome.bothAmounts', { dgi: fmt(d.dgi_amount), maagi: fmt(d.maagi_amount) }) }}
                </span>
              </td>
            </tr>
          </tbody>
          <tfoot>
            <tr class="font-medium">
              <td colspan="5" class="py-2 pr-3">{{ t('tax.statements.parts.total') }}</td>
              <td class="py-2 pr-3 text-right tabular-nums">{{ fmt(paymentsTotal) }}</td>
              <td v-if="recorded"></td>
            </tr>
          </tfoot>
        </table>
      </div>
    </section>

    <section v-if="applied.length" data-testid="statement-withholdings-applied">
      <h3 class="text-base font-medium text-ink">{{ t('tax.statements.parts.appliedTitle') }}</h3>
      <p class="mb-2 text-sm text-secondary-600">{{ t('tax.statements.parts.appliedHelp') }}</p>
      <ul class="divide-y divide-line text-sm">
        <li v-for="w in applied" :key="w.id" class="flex flex-wrap justify-between gap-2 py-2">
          <span>
            <span class="font-medium text-ink">{{ w.payer_name || w.payer_account_number }}</span>
            <span class="ml-1 text-secondary-500">{{ w.payer_account_number }}</span>
            <span class="block text-xs text-secondary-500">
              {{ t('tax.files.articleNumberShort', { number: w.article_number }) }} · {{ w.receipt_number }}
              <template v-if="w.dated_on"> · {{ formatCalendarDate(w.dated_on) }}</template>
            </span>
          </span>
          <span class="tabular-nums">{{ fmt(w.applied_amount) }}</span>
        </li>
      </ul>
    </section>

    <section v-if="unapplied.length" data-testid="statement-withholdings-unapplied">
      <h3 class="text-base font-medium text-ink">{{ t('tax.statements.parts.unappliedTitle') }}</h3>
      <p class="mb-2 text-sm text-secondary-600">{{ t('tax.statements.parts.unappliedHelp') }}</p>
      <ul class="divide-y divide-line text-sm">
        <li v-for="w in unapplied" :key="w.id" class="flex flex-wrap justify-between gap-2 py-2">
          <span>
            <span class="font-medium text-ink">{{ w.payer_name || w.payer_account_number }}</span>
            <span class="ml-1 text-secondary-500">{{ w.payer_account_number }}</span>
            <span class="block text-xs text-secondary-500">{{ w.receipt_number }}<template v-if="w.accounting_post"> · {{ t('tax.statements.outcome.post', { post: w.accounting_post }) }}</template></span>
          </span>
          <span class="tabular-nums">{{ t('tax.statements.parts.remaining', { amount: fmt(w.remaining_amount) }) }}</span>
        </li>
      </ul>
    </section>
  </div>
</template>
