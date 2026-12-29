<script setup lang="ts">
/**
 * "Record a payment by the owner": a payment the owner made directly to the tax authority. No cash moves in MAAGI.
 * The agency chooses the instalments it pays: this tax file's (pre-filled by due date) or any other tax file of
 * the same taxpayer, past years included. Without a choice, the server applies it to this tax file's instalments
 * by due date.
 */
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsButton, DsDialog, DsField, DsInput } from '@/shared/components/ds'
import { patchTaxFile } from '@/services/taxStatementApi'
import { listOwnerPayableInstalments, type PayableInstalment } from '@/services/taxPaymentApi'
import type { TaxAuthorityPost } from '@/services/propertyTaxApi'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits, toMinorUnits } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { TaxFileDetail } from '../utils/taxFiles'
import { ownerPaymentBody, ownerPaymentInstalments, ownerPaymentValid, suggestAllocations } from '../utils/taxOutsidePayments'
import { parseMinor } from '../utils/taxStatements'
import { statementErrorMessage } from '../utils/taxStatementErrors'

const props = defineProps<{ open: boolean; file: TaxFileDetail; posts: TaxAuthorityPost[] }>()
const emit = defineEmits<{ (e: 'update:open', v: boolean): void; (e: 'recorded'): void }>()
const { t, te } = useI18n()
const toast = useToast()

const currency = computed(() => props.file.currency)
const today = () => new Date().toISOString().slice(0, 10)
const form = reactive({ date: today(), amountText: '', post: '', receipt: '', notes: '', choose: false })
const allocText = ref<Record<string, string>>({})
const saving = ref(false)
const error = ref('')
const datalistId = `owner-payment-posts-${Math.random().toString(36).slice(2, 8)}`

const ownerRows = ref<PayableInstalment[]>([])
const instalments = computed(() => ownerPaymentInstalments(props.file.id, props.file.fiscal_year, props.file.obligations, ownerRows.value))
const hereInstalments = computed(() => instalments.value.filter((i) => i.here))
const amount = computed(() => parseMinor(form.amountText, (n) => toMinorUnits(n, currency.value)))
const allocations = computed<Record<string, number> | null>(() => {
  if (!form.choose) return null
  return Object.fromEntries(instalments.value.map((i) => [i.id, parseMinor(allocText.value[i.id] ?? '', (n) => toMinorUnits(n, currency.value))]))
})
const allocated = computed(() => Object.values(allocations.value ?? {}).reduce((s, v) => s + v, 0))
const valid = computed(() =>
  ownerPaymentValid(
    { date: form.date, amount: amount.value, accounting_post: form.post, receipt_number: form.receipt, notes: form.notes, allocations: allocations.value },
    instalments.value
  )
)

function fmt(minor: number): string {
  return formatMoney(fromMinorUnits(minor, currency.value), currency.value)
}
// The pre-fill stays on this tax file; the agency moves amounts to other years itself.
function suggest(): void {
  const s = suggestAllocations(hereInstalments.value, amount.value)
  allocText.value = Object.fromEntries(instalments.value.map((i) => [i.id, s[i.id] ? String(fromMinorUnits(s[i.id], currency.value)) : '']))
}

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    Object.assign(form, { date: today(), amountText: '', post: props.file.accounting_post ?? '', receipt: '', notes: '', choose: false })
    allocText.value = {}
    error.value = ''
    ownerRows.value = []
    const ownerId = props.file.taxpayer?.owner_id
    if (ownerId) listOwnerPayableInstalments(ownerId).then((rows) => (ownerRows.value = rows)).catch(() => undefined)
  }
)
watch(() => form.choose, (on) => on && suggest())
watch(amount, () => form.choose && suggest())

async function submit(): Promise<void> {
  if (!valid.value || saving.value) return
  saving.value = true
  error.value = ''
  try {
    const res = await patchTaxFile(
      props.file.id,
      ownerPaymentBody({ date: form.date, amount: amount.value, accounting_post: form.post, receipt_number: form.receipt, notes: form.notes, allocations: allocations.value })
    )
    toast.success(t('tax.files.payments.ownerPayment.saved', { amount: fmt(res.amount) }))
    emit('recorded')
    emit('update:open', false)
  } catch (err) {
    error.value = statementErrorMessage(err, t, te, fmt)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <DsDialog
    :open="open"
    :title="t('tax.files.payments.ownerPayment.title')"
    :subtitle="t('tax.files.payments.ownerPayment.subtitle')"
    size="lg"
    testid="owner-payment-dialog"
    :close-label="t('common.close')"
    @update:open="emit('update:open', $event)"
  >
    <form class="space-y-4" @submit.prevent="submit">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <DsField :label="t('tax.files.payments.ownerPayment.date')" required>
          <DsInput v-model="form.date" type="date" required data-testid="owner-payment-date" />
        </DsField>
        <DsField :label="t('tax.files.payments.ownerPayment.amount', { currency })" required>
          <DsInput v-model="form.amountText" inputmode="decimal" class="text-right tabular-nums" autocomplete="off" data-testid="owner-payment-amount" />
        </DsField>
        <DsField :label="t('tax.files.accountingPost')">
          <DsInput v-model="form.post" :list="datalistId" autocomplete="off" data-testid="owner-payment-post" />
        </DsField>
        <DsField :label="t('tax.files.payments.ownerPayment.receiptNumber')" :hint="t('tax.files.payments.ownerPayment.receiptHelp')">
          <DsInput v-model="form.receipt" autocomplete="off" data-testid="owner-payment-receipt" />
        </DsField>
      </div>
      <datalist :id="datalistId"><option v-for="p in posts" :key="p.code" :value="p.code">{{ p.name }}</option></datalist>
      <DsField :label="t('tax.files.notes')">
        <textarea v-model="form.notes" rows="2" class="w-full rounded-lg border-line text-sm" data-testid="owner-payment-notes"></textarea>
      </DsField>

      <label class="flex items-start gap-2 text-sm text-secondary-700">
        <input v-model="form.choose" type="checkbox" class="mt-0.5 rounded border-gray-300" data-testid="owner-payment-choose" />
        <span>
          {{ t('tax.files.payments.ownerPayment.choose') }}
          <span class="block text-xs text-secondary-500">{{ t('tax.files.payments.ownerPayment.chooseHelp') }}</span>
        </span>
      </label>

      <div v-if="form.choose" class="overflow-x-auto" data-testid="owner-payment-allocations">
        <table class="min-w-full text-sm">
          <thead>
            <tr class="text-left text-xs font-medium uppercase tracking-wider text-secondary-500">
              <th class="py-2 pr-3">{{ t('tax.files.payments.ownerPayment.year') }}</th>
              <th class="py-2 pr-3">{{ t('tax.files.instalment') }}</th>
              <th class="py-2 pr-3">{{ t('tax.files.dueDate') }}</th>
              <th class="py-2 pr-3 text-right">{{ t('tax.files.payments.ownerPayment.outstanding') }}</th>
              <th class="py-2 text-right">{{ t('tax.files.payments.ownerPayment.applied') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-line">
            <tr v-for="i in instalments" :key="i.id" :class="i.here ? '' : 'bg-gray-50'">
              <td class="py-1 pr-3 tabular-nums">
                {{ i.fiscal_year }}
                <span v-if="!i.here" class="block text-xs text-secondary-500">{{ t('tax.files.payments.ownerPayment.otherFile') }}</span>
              </td>
              <td class="py-1 pr-3">{{ i.kind === 'penalty' ? t('tax.files.penaltyLabel') : t('tax.files.instalmentNumber', { number: i.number }) }}</td>
              <td class="py-1 pr-3">{{ formatCalendarDate(i.due_date) }}</td>
              <td class="py-1 pr-3 text-right tabular-nums">{{ fmt(i.outstanding.amount) }}</td>
              <td class="w-36 py-1"><DsInput v-model="allocText[i.id]" size="sm" inputmode="decimal" class="text-right tabular-nums" :aria-label="t('tax.files.payments.ownerPayment.applied')" :data-testid="i.here ? `owner-payment-alloc-${i.number}` : `owner-payment-alloc-${i.fiscal_year}-${i.number}`" /></td>
            </tr>
          </tbody>
        </table>
        <p class="mt-2 text-sm" :class="allocated === amount && amount > 0 ? 'text-success-700' : 'text-warning-700'" data-testid="owner-payment-allocated">
          {{ t('tax.files.payments.ownerPayment.allocated', { allocated: fmt(allocated), amount: fmt(amount) }) }}
        </p>
      </div>
      <p v-else class="text-xs text-secondary-500">{{ t('tax.files.payments.ownerPayment.automaticHelp') }}</p>

      <p v-if="error" class="rounded-md bg-danger-50 p-3 text-sm text-danger-700" role="alert" data-testid="owner-payment-error">{{ error }}</p>
    </form>
    <template #footer>
      <DsButton variant="secondary" @click="emit('update:open', false)">{{ t('common.cancel') }}</DsButton>
      <DsButton :loading="saving" :disabled="!valid" data-testid="owner-payment-save" @click="submit">{{ t('tax.files.payments.ownerPayment.save') }}</DsButton>
    </template>
  </DsDialog>
</template>
