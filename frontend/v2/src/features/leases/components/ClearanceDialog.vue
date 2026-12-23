<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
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
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { leaseKeys, settlePendingPayment } from '../api'
import { clearanceErrorKey, clearanceSchema } from '../clearance'
import type { ApiLeasePaymentRow } from '../types'

/** Clear or reverse one payment that is still clearing. Mounted only while open. */
const props = defineProps<{ row: ApiLeasePaymentRow; action: 'clear' | 'reverse' }>()
const emit = defineEmits<{ close: [] }>()

const { t, locale } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const reload = () => queryClient.invalidateQueries({ queryKey: leaseKeys.all })

const amount = computed(() =>
  formatMoney(
    {
      amount: props.row.pending_amount ?? 0,
      currency: props.row.amount_paid.currency || props.row.amount_due.currency,
    },
    locale.value,
  ),
)

const { handleSubmit, isSubmitting } = useForm({
  validationSchema: toTypedSchema(clearanceSchema(props.action)),
  initialValues: { reference: '', notes: '', reason: '' },
})
const errorKey = shallowRef<string | null>(null)
const settle = useMutation({
  mutationFn: (body: Parameters<typeof settlePendingPayment>[1]) =>
    settlePendingPayment(props.row.payment_id!, body),
})

const submit = handleSubmit(async (v) => {
  errorKey.value = null
  try {
    await settle.mutateAsync(
      props.action === 'clear'
        ? { action: 'clear', reference: v.reference || undefined, notes: v.notes || undefined }
        : { action: 'reverse', reason: v.reason },
    )
    toast.success(t(`leases.detail.clearance.${props.action}.success`))
    emit('close')
    await reload()
  } catch (error) {
    errorKey.value = clearanceErrorKey(error)
    await reload()
  }
})

/** Not while sending: the result would go unseen. */
function close() {
  if (!isSubmitting.value) emit('close')
}
</script>

<template>
  <Dialog :open="true" @update:open="close">
    <DialogContent class="sm:max-w-md" data-testid="clearance-dialog">
      <DialogHeader>
        <DialogTitle>{{ t(`leases.detail.clearance.${action}.title`) }}</DialogTitle>
        <DialogDescription>
          {{ t(`leases.detail.clearance.${action}.description`, { amount }) }}
        </DialogDescription>
      </DialogHeader>

      <Alert v-if="errorKey" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="clearance-form" class="grid gap-4" novalidate @submit="submit">
        <template v-if="action === 'clear'">
          <FormField v-slot="{ componentField }" name="reference">
            <FormItem>
              <FormLabel>{{ t('leases.detail.clearance.reference') }}</FormLabel>
              <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="notes">
            <FormItem>
              <FormLabel>{{ t('leases.detail.clearance.notes') }}</FormLabel>
              <FormControl><Textarea rows="2" v-bind="componentField" /></FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </template>
        <FormField v-else v-slot="{ componentField }" name="reason">
          <FormItem>
            <FormLabel>
              {{ t('leases.detail.clearance.reason') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Textarea rows="3" aria-required="true" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" :disabled="isSubmitting" @click="close">
          {{ t('leases.detail.clearance.cancel') }}
        </Button>
        <Button
          type="submit"
          form="clearance-form"
          :variant="action === 'reverse' ? 'destructive' : 'default'"
          :disabled="isSubmitting"
          data-testid="clearance-submit"
        >
          <Spinner v-if="isSubmitting" />
          {{ t(`leases.detail.clearance.${action}.submit`) }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
