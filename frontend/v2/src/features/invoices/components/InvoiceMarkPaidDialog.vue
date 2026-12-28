<script setup lang="ts">
import { watch } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import { useToast } from '@/composables/useToast'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { invoiceErrorKey, invoiceKeys, markInvoicePaid } from '../api'
import { paymentMethodLabel } from '../display'
import { markPaidSchema, toMarkPaidPayload } from '../schema'
import { PAYMENT_METHODS, type Invoice } from '../types'

/**
 * Mark the invoice paid in full by hand (old app: the Mark paid dialog): how
 * it was paid and the payment's reference.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  invoice: Pick<Invoice, 'id' | 'invoice_number' | 'currency'>
  /** What is still due, in minor units. */
  balance: number
}>()

const { t, te, locale } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const OUTCOME = { testId: 'invoice-outcome' }

const initial = () => ({ method: 'bank_transfer' as const, reference: '' })
const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(markPaidSchema),
  initialValues: initial(),
})
watch(open, (isOpen) => {
  if (isOpen) resetForm({ values: initial() })
})

const save = useMutation({
  mutationFn: (values: ReturnType<typeof toMarkPaidPayload>) =>
    markInvoicePaid(props.invoice.id, values),
  onSuccess: async () => {
    await queryClient.invalidateQueries({ queryKey: invoiceKeys.all })
    toast.success(t('invoices.markPaid.done', { number: props.invoice.invoice_number }), OUTCOME)
    open.value = false
  },
  onError: (error) =>
    toast.error(t(invoiceErrorKey(error, te, 'invoices.markPaid.failed')), OUTCOME),
})
const submit = handleSubmit((v) => save.mutateAsync(toMarkPaidPayload(v)).catch(() => undefined))

function onOpenChange(value: boolean) {
  if (!value && save.isPending.value) return
  open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-lg" data-testid="invoice-mark-paid-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('invoices.markPaid.title') }}</DialogTitle>
        <DialogDescription>
          {{
            t('invoices.markPaid.description', {
              number: invoice.invoice_number,
              amount: formatMoney({ amount: balance, currency: invoice.currency }, locale),
            })
          }}
        </DialogDescription>
      </DialogHeader>

      <form id="invoice-mark-paid-form" class="grid gap-4" novalidate @submit="submit">
        <FormField v-slot="{ componentField }" name="method">
          <FormItem>
            <FormLabel>{{ t('invoices.markPaid.method') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="invoice-mark-paid-method">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="m in PAYMENT_METHODS" :key="m" :value="m">
                  {{ paymentMethodLabel(t, te, m) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="reference">
          <FormItem>
            <FormLabel>{{ t('invoices.markPaid.reference') }}</FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                :placeholder="t('invoices.markPaid.referencePlaceholder')"
                data-testid="invoice-mark-paid-reference"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button
          variant="outline"
          class="rounded-full"
          :disabled="save.isPending.value"
          @click="onOpenChange(false)"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="invoice-mark-paid-form"
          class="rounded-full"
          :disabled="save.isPending.value"
          data-testid="invoice-mark-paid-submit"
        >
          <Spinner v-if="save.isPending.value" />
          {{ t('invoices.markPaid.confirm') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
