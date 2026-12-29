<script setup lang="ts">
/**
 * Payments of a tax file's instalments to the tax authority: the Payment Center's and those recorded outside it
 * (paid by the owner, from a DGI account statement, paid to date), newest first. A payment in progress is shown
 * apart and not counted. The agency records a payment by the owner or a paid to date from here.
 */
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { DsBadge, DsButton } from '@/shared/components/ds'
import type { DsBadgeTone } from '@/shared/components/ds'
import { patchTaxFile } from '@/services/taxStatementApi'
import type { TaxAuthorityPost } from '@/services/propertyTaxApi'
import { useToast } from '@/composables/useToast'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { TaxFileDetail } from '../utils/taxFiles'
import { canRecordReceipt, cancelPaymentBody, mergePayments, paymentTotals, receiptPrefillFor, showsCancel, type PaymentState } from '../utils/taxOutsidePayments'
import { prefillQuery } from '../utils/taxReceipts'
import { useTaxReceiptLive } from '../composables/useTaxReceiptLive'
import { statementErrorMessage } from '../utils/taxStatementErrors'
import RecordOwnerPaymentDialog from './RecordOwnerPaymentDialog.vue'
import PaidToDateDialog from './PaidToDateDialog.vue'

const props = defineProps<{ file: TaxFileDetail; canManage?: boolean; posts?: TaxAuthorityPost[] }>()
const emit = defineEmits<{ (e: 'changed'): void }>()
const { t, te } = useI18n()
const toast = useToast()
const router = useRouter()

const STATE_TONES: Record<PaymentState, DsBadgeTone> = { planned: 'info', paid: 'success', in_progress: 'warning', released: 'neutral', cancelled: 'neutral' }

// A receipt read from the DGI that proves a payment of this file was settled: show what it did.
useTaxReceiptLive((c) => {
  if (c.dossierIds.includes(props.file.id)) emit('changed')
})

const lines = computed(() => mergePayments(props.file.payments, props.file.outside_payments))
const totals = computed(() => paymentTotals(lines.value))
const ownerOpen = ref(false)
const paidToDateOpen = ref(false)
const open = computed(() => props.file.status === 'open')

function fmt(minor: number, currency: string = props.file.currency): string {
  return formatMoney(fromMinorUnits(minor, currency), currency)
}

function recordReceipt(index: number): void {
  const line = lines.value[index]
  if (!line) return
  void router.push({ name: 'property-tax-receipt-new', query: prefillQuery(receiptPrefillFor(lines.value, line, props.file.id, props.file.accounting_post ?? '')) })
}

async function cancel(paymentId: string): Promise<void> {
  const ok = await confirmDialog({
    title: t('tax.files.payments.cancel.title'),
    message: t('tax.files.payments.cancel.confirm'),
    confirmLabel: t('tax.files.payments.cancel.action'),
    tone: 'danger'
  })
  if (!ok) return
  try {
    await patchTaxFile(props.file.id, cancelPaymentBody(paymentId))
    toast.success(t('tax.files.payments.cancel.done'))
    emit('changed')
  } catch (err) {
    toast.error(statementErrorMessage(err, t, te))
  }
}
</script>

<template>
  <section class="rounded-lg bg-white shadow" data-testid="tax-file-payments">
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-200 px-6 py-4">
      <div>
        <h2 class="text-lg font-medium text-gray-900">{{ t('tax.files.payments.title') }}</h2>
        <p class="text-xs text-gray-500">{{ t('tax.files.payments.help') }}</p>
      </div>
      <div v-if="canManage && open" class="flex flex-wrap gap-2">
        <DsButton size="sm" data-testid="tax-file-record-owner-payment" @click="ownerOpen = true">{{ t('tax.files.payments.ownerPayment.open') }}</DsButton>
        <DsButton size="sm" variant="secondary" data-testid="tax-file-paid-to-date" @click="paidToDateOpen = true">{{ t('tax.files.payments.paidToDate.open') }}</DsButton>
      </div>
    </div>

    <p v-if="lines.length === 0" class="px-6 py-6 text-sm text-gray-500" data-testid="tax-file-no-payments">{{ t('tax.files.payments.none') }}</p>
    <div v-else class="overflow-x-auto">
      <table class="min-w-full divide-y divide-gray-200">
        <thead>
          <tr class="text-xs font-medium uppercase tracking-wider text-gray-500">
            <th class="px-4 py-3 text-left">{{ t('tax.files.payments.date') }}</th>
            <th class="px-4 py-3 text-left">{{ t('tax.files.payments.sourceLabel') }}</th>
            <th class="px-4 py-3 text-left">{{ t('tax.files.instalment') }}</th>
            <th class="px-4 py-3 text-right">{{ t('tax.files.amount') }}</th>
            <th class="px-4 py-3 text-right">{{ t('tax.files.payments.fromReserve') }}</th>
            <th class="px-4 py-3 text-left">{{ t('tax.files.statusLabel') }}</th>
            <th class="px-4 py-3 text-left">{{ t('tax.files.payments.receipt') }}</th>
            <th class="px-4 py-3"><span class="sr-only">{{ t('tax.files.payments.actions') }}</span></th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200">
          <tr
            v-for="(p, i) in lines"
            :key="p.key"
            :class="{ 'text-gray-400': p.state === 'released' || p.state === 'cancelled' }"
            :data-status="p.state"
            :data-source="p.source"
            data-testid="tax-file-payment"
          >
            <td class="px-4 py-3 text-sm">{{ formatCalendarDate(p.date) }}</td>
            <td class="px-4 py-3 text-sm" data-testid="tax-file-payment-source">{{ t(`tax.files.payments.source.${p.source}`) }}</td>
            <td class="px-4 py-3 text-sm">
              <template v-if="p.instalmentNumber">{{ t('tax.files.payments.instalmentOfYear', { number: p.instalmentNumber, year: p.fiscalYear }) }}</template>
              <template v-else>{{ t('tax.files.payments.ofYear', { year: p.fiscalYear }) }}</template>
            </td>
            <td class="px-4 py-3 text-right text-sm tabular-nums">
              {{ fmt(p.amount, p.currency) }}
              <span v-if="p.replacedAmount > 0" class="block text-xs text-gray-500">{{ t('tax.files.payments.replaced', { amount: fmt(p.replacedAmount, p.currency) }) }}</span>
            </td>
            <td class="px-4 py-3 text-right text-sm tabular-nums">{{ p.fromReserve === undefined ? '–' : fmt(p.fromReserve, p.currency) }}</td>
            <td class="px-4 py-3 text-sm">
              <DsBadge :tone="STATE_TONES[p.state]" size="sm" data-testid="tax-file-payment-state">{{ t(`tax.files.payments.state.${p.state}`) }}</DsBadge>
              <span v-if="p.state === 'in_progress'" class="block text-xs text-gray-500">{{ t('tax.files.payments.notCounted') }}</span>
            </td>
            <td class="px-4 py-3 text-sm">
              <DsBadge v-if="p.receipt" :tone="p.receipt === 'missing' || p.receipt === 'toConfirm' ? 'warning' : 'success'" size="sm" data-testid="tax-file-payment-receipt">
                {{ t(`tax.files.payments.receiptStatus.${p.receipt}`) }}
              </DsBadge>
              <router-link
                v-if="p.receiptId && p.receiptNumber"
                :to="{ name: 'property-tax-receipt', params: { id: p.receiptId } }"
                class="block text-xs text-primary-700 hover:underline"
                data-testid="tax-file-payment-receipt-link"
              >{{ t('tax.files.payments.receiptNumber', { number: p.receiptNumber }) }}</router-link>
              <span v-else-if="p.receiptNumber" class="block text-xs text-gray-500">{{ t('tax.files.payments.receiptNumber', { number: p.receiptNumber }) }}</span>
              <router-link
                v-if="p.receiptId && p.receipt === 'received'"
                :to="{ name: 'property-tax-receipt', params: { id: p.receiptId } }"
                class="block text-xs font-medium text-primary-700 hover:underline"
                data-testid="tax-file-payment-receipt-verify"
              >{{ t('tax.files.payments.verifyReceipt') }}</router-link>
              <button
                v-if="canManage && canRecordReceipt(p)"
                type="button"
                class="block text-xs font-medium text-primary-700 hover:underline"
                data-testid="tax-file-payment-record-receipt"
                :data-record-id="p.recordId"
                @click="recordReceipt(i)"
              >{{ t('tax.files.payments.recordReceipt') }}</button>
              <router-link v-if="p.statementId" :to="{ name: 'property-tax-statement', params: { id: p.statementId } }" class="block text-xs text-primary-700 hover:underline">{{ t('tax.files.payments.openStatement') }}</router-link>
            </td>
            <td class="px-4 py-3 text-right text-sm">
              <button
                v-if="canManage && showsCancel(lines, i)"
                type="button"
                class="font-medium text-red-700 hover:text-red-900"
                data-testid="tax-file-payment-cancel"
                @click="cancel(p.paymentId as string)"
              >{{ t('tax.files.payments.cancel.action') }}</button>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-if="totals.inProgress > 0" class="border-t border-gray-200 px-6 py-3 text-sm text-amber-800" data-testid="tax-file-in-progress-total">
        {{ t('tax.files.payments.inProgressTotal', { amount: fmt(totals.inProgress) }) }}
      </p>
    </div>

    <RecordOwnerPaymentDialog v-if="canManage" v-model:open="ownerOpen" :file="file" :posts="posts ?? []" @recorded="emit('changed')" />
    <PaidToDateDialog v-if="canManage" v-model:open="paidToDateOpen" :file-id="file.id" :currency="file.currency" @recorded="emit('changed')" />
  </section>
</template>
