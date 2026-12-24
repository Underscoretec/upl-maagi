<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, Info, LoaderCircle } from '@lucide/vue'
import { useMutation } from '@tanstack/vue-query'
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
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { payoutErrorKey, runBatchAction } from '../api'
import { batchRowPayment, batchSendableRows } from '../display'
import { disbursementActionSchema, type DisbursementActionValues } from '../schemas'
import type { ApiBatch, BatchActionResult } from '../types'

/**
 * Record a batch's signed payments as sent, with the bank, mobile money or
 * cheque reference: PATCH /payment-batches/{id} {action: mark_sent}. Mounted
 * only while open, so each opening starts empty.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ batch: ApiBatch }>()
const emit = defineEmits<{ done: [result: BatchActionResult] }>()

const { t, te, locale } = useI18n()

const rows = computed(() => batchSendableRows(props.batch))
const amount = computed(() =>
  formatMoney(
    {
      amount: rows.value.reduce((sum, r) => sum + batchRowPayment(r), 0),
      currency: props.batch.currency,
    },
    locale.value,
  ),
)

const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(disbursementActionSchema('mark_deposited')),
  initialValues: { text: '' },
})
const validateLive = computed(() => submitCount.value > 0)

const error = ref<string | null>(null)
const mutation = useMutation({
  mutationFn: ({ text }: DisbursementActionValues) =>
    runBatchAction(props.batch.id, { action: 'mark_sent', reference: text }),
  onSuccess: (result) => {
    emit('done', result)
    open.value = false
  },
  onError: (e) => {
    error.value = payoutErrorKey(e, te)
  },
})

const onOpenChange = (value: boolean) => {
  if (!mutation.isPending.value) open.value = value
}
const onSubmit = handleSubmit((v) => {
  error.value = null
  if (!mutation.isPending.value) mutation.mutate(v)
})
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-md" data-testid="batch-sent-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('payouts.batches.sent.title') }}</DialogTitle>
        <DialogDescription>
          {{ batch.reference }} ·
          {{ t('payouts.batches.sent.description', { count: rows.length, amount }, rows.length) }}
        </DialogDescription>
      </DialogHeader>

      <form
        id="batch-sent-form"
        class="grid gap-4"
        novalidate
        data-testid="batch-sent-form"
        @submit="onSubmit"
      >
        <Alert v-if="error" variant="destructive" role="alert" data-testid="batch-sent-error">
          <CircleAlert />
          <AlertDescription>{{ t(error) }}</AlertDescription>
        </Alert>
        <Alert class="border-info/30 bg-info/10 *:[svg]:text-info">
          <Info />
          <AlertDescription class="text-foreground">
            {{ t('payouts.batches.sent.hint') }}
          </AlertDescription>
        </Alert>

        <FormField v-slot="{ componentField }" name="text" :validate-on-model-update="validateLive">
          <FormItem>
            <FormLabel>
              {{ t('payouts.batches.sent.reference') }}<span class="text-destructive">*</span>
            </FormLabel>
            <FormControl>
              <Input
                maxlength="120"
                autocomplete="off"
                aria-required="true"
                :placeholder="t('payouts.batches.sent.referencePlaceholder')"
                data-testid="batch-sent-reference"
                v-bind="componentField"
              />
            </FormControl>
            <FormDescription>{{ t('payouts.batches.sent.referenceHint') }}</FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button
          variant="outline"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          @click="open = false"
        >
          {{ t('payouts.batches.sent.back') }}
        </Button>
        <Button
          type="submit"
          form="batch-sent-form"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          data-testid="batch-sent-submit"
        >
          <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
          {{ t('payouts.batches.sent.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
