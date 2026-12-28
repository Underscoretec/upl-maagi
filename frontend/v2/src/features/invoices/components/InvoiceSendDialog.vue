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
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { useToast } from '@/composables/useToast'
import { toTypedSchema } from '@/lib/zodSchema'
import { invoiceErrorKey, invoiceKeys, sendInvoice } from '../api'
import { sendSchema, toSendPayload } from '../schema'
import type { Invoice } from '../types'

/**
 * Send the invoice by email (old app: the Send dialog): to the renter's
 * address unless another is typed, with an optional message.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ invoice: Pick<Invoice, 'id' | 'invoice_number' | 'client_email'> }>()

const { t, te } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const OUTCOME = { testId: 'invoice-outcome' }

const initial = () => ({ recipient: props.invoice.client_email ?? '', message: '' })
const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(sendSchema),
  initialValues: initial(),
})
watch(open, (isOpen) => {
  if (isOpen) resetForm({ values: initial() })
})

const send = useMutation({
  mutationFn: (values: ReturnType<typeof toSendPayload>) => sendInvoice(props.invoice.id, values),
  onSuccess: async (_data, values) => {
    await queryClient.invalidateQueries({ queryKey: invoiceKeys.all })
    toast.success(t('invoices.send.done', { email: values.recipient_email }), OUTCOME)
    open.value = false
  },
  onError: (error) => toast.error(t(invoiceErrorKey(error, te, 'invoices.send.failed')), OUTCOME),
})
const submit = handleSubmit((v) => send.mutateAsync(toSendPayload(v)).catch(() => undefined))

function onOpenChange(value: boolean) {
  if (!value && send.isPending.value) return
  open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-lg" data-testid="invoice-send-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('invoices.send.title') }}</DialogTitle>
        <DialogDescription>
          {{ t('invoices.send.description', { number: invoice.invoice_number }) }}
        </DialogDescription>
      </DialogHeader>

      <form id="invoice-send-form" class="grid gap-4" novalidate @submit="submit">
        <FormField v-slot="{ componentField }" name="recipient">
          <FormItem>
            <FormLabel>
              {{ t('invoices.send.recipient') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Input
                type="email"
                autocomplete="off"
                aria-required="true"
                data-testid="invoice-send-recipient"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
        <FormField v-slot="{ componentField }" name="message">
          <FormItem>
            <FormLabel>{{ t('invoices.send.message') }}</FormLabel>
            <FormControl>
              <Textarea
                rows="3"
                :placeholder="t('invoices.send.messagePlaceholder')"
                data-testid="invoice-send-message"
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
          :disabled="send.isPending.value"
          @click="onOpenChange(false)"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="invoice-send-form"
          class="rounded-full"
          :disabled="send.isPending.value"
          data-testid="invoice-send-submit"
        >
          <Spinner v-if="send.isPending.value" />
          {{ t('invoices.send.confirm') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
