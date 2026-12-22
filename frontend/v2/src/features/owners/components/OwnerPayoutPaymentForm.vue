<script setup lang="ts">
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { currencyDigits } from '@/features/properties/create/units'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { payoutPaymentSchema, todayIso } from '../schemas'
import {
  PAYMENT_CHANNELS,
  type CreateDisbursementPaymentPayload,
  type ExpenseMoney,
} from '../types'

/**
 * "Record a payment" of a signed payout: part (or all) of what remains. The
 * amount is checked against what remains and the currency's decimals before
 * anything is sent; the backend checks it again (and the cleared funds).
 */
const props = defineProps<{ remaining: ExpenseMoney; pending: boolean; errorKey: string | null }>()
const emit = defineEmits<{ submit: [payload: CreateDisbursementPaymentPayload]; cancel: [] }>()

const { t, locale } = useI18n()
const digits = computed(() => currencyDigits(props.remaining.currency))

const { handleSubmit } = useForm({
  validationSchema: computed(() =>
    toTypedSchema(payoutPaymentSchema(props.remaining.amount_major, digits.value)),
  ),
  initialValues: {
    amount: String(props.remaining.amount_major),
    channel: 'bank_transfer' as const,
    paid_at: todayIso(),
    reference: '',
  },
})

const onSubmit = handleSubmit((values) => {
  if (props.pending) return
  emit('submit', {
    amount: Number(values.amount.replace(',', '.')),
    currency: props.remaining.currency,
    channel: values.channel,
    paidAt: values.paid_at || undefined,
    reference: values.reference || undefined,
  })
})
</script>

<template>
  <form
    class="grid gap-3 rounded-lg border p-3"
    novalidate
    data-testid="owner-payout-payment-form"
    @submit="onSubmit"
  >
    <p class="text-xs text-muted-foreground">
      {{ t('owners.payout.payments.remaining', { amount: formatMoney(remaining, locale) }) }}
    </p>
    <Alert v-if="errorKey" variant="destructive" role="alert">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>
    <div class="grid gap-3 sm:grid-cols-2">
      <FormField v-slot="{ componentField }" name="amount">
        <FormItem>
          <FormLabel
            >{{ t('owners.payout.payments.amount', { currency: remaining.currency })
            }}<span class="text-destructive">*</span></FormLabel
          >
          <FormControl>
            <Input
              inputmode="decimal"
              autocomplete="off"
              aria-required="true"
              data-testid="owner-payout-payment-amount"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="channel">
        <FormItem>
          <FormLabel>{{ t('owners.payout.payments.channel') }}</FormLabel>
          <Select v-bind="componentField">
            <FormControl>
              <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
            </FormControl>
            <SelectContent>
              <SelectItem v-for="channel in PAYMENT_CHANNELS" :key="channel" :value="channel">
                {{ t(`owners.payout.channels.${channel}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="paid_at">
        <FormItem>
          <FormLabel>{{ t('owners.payout.payments.paidAt') }}</FormLabel>
          <FormControl>
            <DatePicker :max="todayIso()" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="reference">
        <FormItem>
          <FormLabel>{{ t('owners.payout.payments.reference') }}</FormLabel>
          <FormControl>
            <Input autocomplete="off" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>
    <div class="flex justify-end gap-2">
      <Button type="button" variant="outline" size="sm" :disabled="pending" @click="emit('cancel')">
        {{ t('common.cancel') }}
      </Button>
      <Button type="submit" size="sm" :disabled="pending" data-testid="owner-payout-payment-submit">
        <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
        {{ t('owners.payout.payments.submit') }}
      </Button>
    </div>
  </form>
</template>
