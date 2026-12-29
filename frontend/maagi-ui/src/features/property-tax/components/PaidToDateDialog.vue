<script setup lang="ts">
/**
 * "Paid to date": during migration, what the owner has paid so far when no statement is at hand. MAAGI records
 * the amount above what it already holds for this tax file; below that it is refused.
 */
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { DsButton, DsDialog, DsField, DsInput } from '@/shared/components/ds'
import { patchTaxFile } from '@/services/taxStatementApi'
import { useToast } from '@/composables/useToast'
import { formatMoney, fromMinorUnits, toMinorUnits } from '@/utils/currency'
import { paidToDateBody } from '../utils/taxOutsidePayments'
import { parseMinor } from '../utils/taxStatements'
import { statementErrorMessage } from '../utils/taxStatementErrors'

const props = defineProps<{ open: boolean; fileId: string; currency: string }>()
const emit = defineEmits<{ (e: 'update:open', v: boolean): void; (e: 'recorded'): void }>()
const { t, te } = useI18n()
const toast = useToast()

const today = () => new Date().toISOString().slice(0, 10)
const form = reactive({ date: today(), amountText: '' })
const saving = ref(false)
const error = ref('')
const amount = computed(() => parseMinor(form.amountText, (n) => toMinorUnits(n, props.currency)))
const valid = computed(() => !!form.date && amount.value > 0)

function fmt(minor: number): string {
  return formatMoney(fromMinorUnits(minor, props.currency), props.currency)
}

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    Object.assign(form, { date: today(), amountText: '' })
    error.value = ''
  }
)

async function submit(): Promise<void> {
  if (!valid.value || saving.value) return
  saving.value = true
  error.value = ''
  try {
    const res = await patchTaxFile(props.fileId, paidToDateBody(form.date, amount.value))
    if (res.payment_id) {
      toast.success(t('tax.files.payments.paidToDate.saved', { amount: fmt(res.amount) }))
    } else {
      toast.info(t('tax.files.payments.paidToDate.nothingToAdd', { held: fmt(res.held ?? amount.value) }))
    }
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
    :title="t('tax.files.payments.paidToDate.title')"
    :subtitle="t('tax.files.payments.paidToDate.subtitle')"
    size="md"
    testid="paid-to-date-dialog"
    :close-label="t('common.close')"
    @update:open="emit('update:open', $event)"
  >
    <form class="space-y-4" @submit.prevent="submit">
      <DsField :label="t('tax.files.payments.paidToDate.date')" required>
        <DsInput v-model="form.date" type="date" required data-testid="paid-to-date-date" />
      </DsField>
      <DsField :label="t('tax.files.payments.paidToDate.amount', { currency })" :hint="t('tax.files.payments.paidToDate.amountHelp')" required>
        <DsInput v-model="form.amountText" inputmode="decimal" class="text-right tabular-nums" autocomplete="off" data-testid="paid-to-date-amount" />
      </DsField>
      <p v-if="error" class="rounded-md bg-danger-50 p-3 text-sm text-danger-700" role="alert" data-testid="paid-to-date-error">{{ error }}</p>
    </form>
    <template #footer>
      <DsButton variant="secondary" @click="emit('update:open', false)">{{ t('common.cancel') }}</DsButton>
      <DsButton :loading="saving" :disabled="!valid" data-testid="paid-to-date-save" @click="submit">{{ t('tax.files.payments.paidToDate.save') }}</DsButton>
    </template>
  </DsDialog>
</template>
