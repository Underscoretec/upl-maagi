<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useMutation } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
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
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { parseAmount } from '@/features/leases/create/schema'
import { createDisbursementPayment } from '@/features/owners/api'
import { PAYMENT_CHANNELS } from '@/features/owners/types'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { payoutErrorKey } from '../api'
import { currencyUnit, localDay, payeeLabel } from '../display'
import { disbursementPaymentSchema, type DisbursementPaymentValues } from '../schemas'
import type { ApiDisbursementRow } from '../types'

/**
 * "Add a payment" on a signed disbursement paid in several goes:
 * POST /disbursements/{id}/payments, at most what is still to pay. Mounted
 * only while open.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  row: ApiDisbursementRow
  /** Still to pay, minor units. */
  remaining: number
}>()
const emit = defineEmits<{ added: [amount: number] }>()

const { t, te, locale } = useI18n()

const currency = computed(() => props.row.amount.currency)
const today = localDay()
const name = computed(() => payeeLabel(t, props.row) || t('payouts.payeeTypes.other'))
const remainingText = computed(() =>
  formatMoney({ amount: props.remaining, currency: currency.value }, locale.value),
)
/** The method of the disbursement, when it is one a payment can be made by. */
const defaultChannel = (PAYMENT_CHANNELS as readonly string[]).includes(props.row.method)
  ? (props.row.method as (typeof PAYMENT_CHANNELS)[number])
  : undefined

const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(
    disbursementPaymentSchema({ currency: currency.value, remaining: props.remaining }),
  ),
  initialValues: { amount: '', channel: defaultChannel, paid_at: today, reference: '' },
})
const validateLive = computed(() => submitCount.value > 0)

const error = ref<string | null>(null)
const mutation = useMutation({
  mutationFn: (v: DisbursementPaymentValues) =>
    createDisbursementPayment(props.row.id, {
      amount: parseAmount(v.amount),
      currency: currency.value,
      channel: v.channel,
      paidAt: v.paid_at,
      reference: v.reference,
    }),
  onSuccess: (_data, v) => {
    emit('added', parseAmount(v.amount))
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
  if (!mutation.isPending.value) mutation.mutate(v as DisbursementPaymentValues)
})
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-lg" data-testid="disbursement-payment-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('payouts.payables.payment.title') }}</DialogTitle>
        <DialogDescription>{{
          t('payouts.payables.payment.description', { name, remaining: remainingText })
        }}</DialogDescription>
      </DialogHeader>

      <form
        id="disbursement-payment-form"
        class="grid gap-4 sm:grid-cols-2"
        novalidate
        data-testid="disbursement-payment-form"
        @submit="onSubmit"
      >
        <Alert v-if="error" variant="destructive" role="alert" class="sm:col-span-2">
          <CircleAlert />
          <AlertDescription>{{ t(error) }}</AlertDescription>
        </Alert>

        <FormField
          v-slot="{ componentField }"
          name="amount"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('payouts.payables.payment.amount')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <InputGroup>
              <FormControl>
                <InputGroupInput
                  inputmode="decimal"
                  autocomplete="off"
                  aria-required="true"
                  class="tabular-nums"
                  data-testid="disbursement-payment-amount"
                  v-bind="componentField"
                />
              </FormControl>
              <InputGroupAddon align="inline-end" class="text-muted-foreground">{{
                currencyUnit(currency, locale)
              }}</InputGroupAddon>
            </InputGroup>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-slot="{ componentField }"
          name="channel"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('payouts.payables.payment.channel')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="disbursement-payment-channel">
                  <SelectValue :placeholder="t('payouts.payables.payment.channelPlaceholder')" />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="channel in PAYMENT_CHANNELS" :key="channel" :value="channel">
                  {{ t(`payouts.payables.channels.${channel}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField
          v-slot="{ componentField }"
          name="paid_at"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('payouts.payables.payment.paidAt')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl>
              <DatePicker
                :max="today"
                class="w-full"
                data-testid="disbursement-payment-paid-at"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="reference">
          <FormItem>
            <FormLabel>{{ t('payouts.payables.payment.reference') }}</FormLabel>
            <FormControl>
              <Input
                maxlength="120"
                autocomplete="off"
                :placeholder="t('payouts.payables.payment.referencePlaceholder')"
                data-testid="disbursement-payment-reference"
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
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          data-testid="disbursement-payment-cancel"
          @click="open = false"
        >
          {{ t('payouts.payables.payment.cancel') }}
        </Button>
        <Button
          type="submit"
          form="disbursement-payment-form"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          data-testid="disbursement-payment-submit"
        >
          <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
          {{ t('payouts.payables.payment.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
