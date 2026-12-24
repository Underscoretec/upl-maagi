<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useMutation, useQuery } from '@tanstack/vue-query'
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { listPaymentMethods, paymentKeys } from '@/features/payments/api'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { markBillPaid, payoutErrorKey } from '../api'
import { dayToRfc3339, localDay } from '../display'
import { billPaidSchema, type BillPaidValues } from '../schemas'
import type { ApprovedBill } from '../types'

/**
 * "Already paid" on an approved bill: paid in cash or outside the app, so it
 * is closed with the day, the method and the reference (PATCH /expenses/{id}
 * mark-paid). The methods are the agency's catalog, which the backend checks
 * the channel against. Mounted only while open.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ bill: ApprovedBill; supplier: string }>()
const emit = defineEmits<{ paid: [bill: ApprovedBill] }>()

const { t, te, locale } = useI18n()
const today = localDay()

const methods = useQuery({
  queryKey: paymentKeys.methods,
  queryFn: ({ signal }) => listPaymentMethods(signal),
  staleTime: 5 * 60_000,
})
const methodLabel = (m: { label_en: string; label_fr: string; code: string }) =>
  (locale.value.startsWith('fr') ? m.label_fr : m.label_en) || m.code

const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(billPaidSchema(today)),
  initialValues: { paid_at: today, channel: '', channel_detail: '', reference: '' },
})
const validateLive = computed(() => submitCount.value > 0)

const error = ref<string | null>(null)
const mutation = useMutation({
  mutationFn: (v: BillPaidValues) =>
    markBillPaid(props.bill.id, {
      paidAt: dayToRfc3339(v.paid_at),
      channel: v.channel,
      channelDetail: v.channel_detail,
      reference: v.reference,
    }),
  onSuccess: () => {
    emit('paid', props.bill)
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
  if (!mutation.isPending.value) mutation.mutate(v as BillPaidValues)
})
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-lg" data-testid="bill-paid-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('payouts.payables.billPaid.title') }}</DialogTitle>
        <DialogDescription>{{
          t('payouts.payables.billPaid.description', {
            name: supplier,
            amount: formatMoney(bill.total_amount, locale),
          })
        }}</DialogDescription>
      </DialogHeader>

      <form
        id="bill-paid-form"
        class="grid gap-4 sm:grid-cols-2"
        novalidate
        data-testid="bill-paid-form"
        @submit="onSubmit"
      >
        <Alert v-if="error" variant="destructive" role="alert" class="sm:col-span-2">
          <CircleAlert />
          <AlertDescription>{{ t(error) }}</AlertDescription>
        </Alert>

        <FormField
          v-slot="{ componentField }"
          name="paid_at"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('payouts.payables.billPaid.paidAt')
              }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl>
              <DatePicker
                :max="today"
                class="w-full"
                data-testid="bill-paid-date"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="channel">
          <FormItem>
            <FormLabel>{{ t('payouts.payables.billPaid.channel') }}</FormLabel>
            <Select v-bind="componentField" :disabled="!methods.data.value?.length">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="bill-paid-channel">
                  <SelectValue :placeholder="t('payouts.payables.billPaid.channelPlaceholder')" />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="m in methods.data.value ?? []" :key="m.code" :value="m.code">
                  {{ methodLabel(m) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="channel_detail">
          <FormItem>
            <FormLabel>{{ t('payouts.payables.billPaid.channelDetail') }}</FormLabel>
            <FormControl>
              <Input
                maxlength="100"
                autocomplete="off"
                :placeholder="t('payouts.payables.billPaid.channelDetailPlaceholder')"
                data-testid="bill-paid-channel-detail"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="reference">
          <FormItem>
            <FormLabel>{{ t('payouts.payables.billPaid.reference') }}</FormLabel>
            <FormControl>
              <Input
                maxlength="120"
                autocomplete="off"
                :placeholder="t('payouts.payables.billPaid.referencePlaceholder')"
                data-testid="bill-paid-reference"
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
          data-testid="bill-paid-cancel"
          @click="open = false"
        >
          {{ t('payouts.payables.billPaid.cancel') }}
        </Button>
        <Button
          type="submit"
          form="bill-paid-form"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          data-testid="bill-paid-submit"
        >
          <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
          {{ t('payouts.payables.billPaid.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
