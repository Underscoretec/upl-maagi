<template>
  <section v-if="groups.length" class="mx-6 mt-6" data-testid="batch-instructions">
    <h3 class="text-sm font-semibold text-gray-900">{{ t('paymentCenter.batches.instructions.title') }}</h3>
    <p class="text-xs text-gray-500">{{ t('paymentCenter.batches.instructions.hint') }}</p>
    <div class="mt-3 space-y-3">
      <div
        v-for="group in groups"
        :key="group.method"
        class="rounded-lg border border-gray-200"
        :data-testid="`batch-instructions-${group.method}`"
      >
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-100 bg-gray-50 px-4 py-2">
          <p class="text-sm font-medium text-gray-900">
            {{ t(`paymentCenter.batches.instructions.method.${group.method}`) }}
            <span class="font-normal text-gray-500">
              · {{ t('paymentCenter.batches.instructions.count', { count: group.rows.length }, group.rows.length) }} · {{ money(group.total) }}
            </span>
          </p>
          <button type="button" class="text-xs font-medium text-primary-700 hover:underline" :data-testid="`batch-instructions-download-${group.method}`" @click="download(group)">
            {{ t('paymentCenter.batches.instructions.download') }}
          </button>
        </div>
        <p class="px-4 pt-2 text-xs text-gray-600">{{ t(`paymentCenter.batches.instructions.how.${group.method}`) }}</p>
        <ul class="divide-y divide-gray-100 px-4 pb-1">
          <li v-for="row in group.rows" :key="row.id" class="flex items-center justify-between gap-3 py-2 text-sm">
            <span class="min-w-0">
              <span class="block truncate font-medium text-gray-900">{{ titledName(row.ownerName, row.ownerSalutation, t) }}</span>
              <span v-if="row.destinationLabel" class="block truncate text-xs text-gray-500">{{ row.destinationLabel }}</span>
              <span v-else-if="needsAccount(group.method)" class="block text-xs text-amber-700" :data-testid="`batch-instructions-noaccount-${row.ownerId}`">
                {{ t('paymentCenter.batches.instructions.noAccount') }}
              </span>
            </span>
            <span class="whitespace-nowrap font-semibold tabular-nums text-gray-900">{{ money(row.fromFunds + row.advance) }}</span>
          </li>
        </ul>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import type { DisbursementBatch, DisbursementBatchRow } from '@/services/disbursementBatchesApi'
import { formatMoney } from '@/utils/currency'

/**
 * What to do to send a batch, by payment method: the transfers to make at the bank, the mobile money
 * payments, the cheques to write, the cash to hand over. Lists the rows still to send, each with the
 * account it goes to (a label; account numbers stay on the owner's page) and the single amount the
 * owner receives (funds and advance together). Each list downloads as a CSV for the bank or operator.
 */
const props = defineProps<{ batch: DisbursementBatch }>()
const { t } = useI18n()

const ORDER = ['bank_transfer', 'mobile_money', 'check', 'cash']

// Still to send: prepared, its disbursement not sent yet (or an advance-only row not paid yet).
function toSend(row: DisbursementBatchRow): boolean {
  if (row.state === 'failed') return false
  if (row.disbursementId) return row.disbursementStatus === 'draft' || row.disbursementStatus === 'pending_signature'
  return row.advanceStatus === 'requested' || row.advanceStatus === 'approved'
}

const groups = computed(() => {
  const byMethod = new Map<string, DisbursementBatchRow[]>()
  for (const row of props.batch.rows.filter(toSend)) {
    byMethod.set(row.method, [...(byMethod.get(row.method) ?? []), row])
  }
  return [...byMethod.entries()]
    .sort(([a], [b]) => (ORDER.indexOf(a) + 1 || 99) - (ORDER.indexOf(b) + 1 || 99))
    .map(([method, rows]) => ({ method, rows, total: rows.reduce((sum, r) => sum + r.fromFunds + r.advance, 0) }))
})

function needsAccount(method: string): boolean {
  return method === 'bank_transfer' || method === 'mobile_money'
}

function money(amount: number): string {
  return formatMoney(amount, props.batch.currency)
}

function csvCell(value: string | number): string {
  const text = String(value)
  return /[",\n;]/.test(text) ? `"${text.replace(/"/g, '""')}"` : text
}

/** One line per payment: who, to which account, how much, and the batch reference to quote. */
function download(group: { method: string; rows: DisbursementBatchRow[] }): void {
  const header = [
    t('paymentCenter.batches.instructions.csv.owner'),
    t('paymentCenter.batches.instructions.csv.account'),
    t('paymentCenter.batches.instructions.csv.amount'),
    t('paymentCenter.batches.instructions.csv.currency'),
    t('paymentCenter.batches.instructions.csv.reference'),
  ]
  const lines = group.rows.map(r => [r.ownerName, r.destinationLabel, r.fromFunds + r.advance, r.currency, props.batch.reference])
  const csv = [header, ...lines].map(line => line.map(csvCell).join(',')).join('\n')
  const url = URL.createObjectURL(new Blob([`﻿${csv}\n`], { type: 'text/csv;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = `${props.batch.reference}-${group.method}.csv`
  a.click()
  URL.revokeObjectURL(url)
}
</script>
