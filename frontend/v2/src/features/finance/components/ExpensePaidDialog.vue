<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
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
import { dayToRfc3339, localDay } from '@/features/payouts/display'
import { toTypedSchema } from '@/lib/zodSchema'
import { expensePaidSchema } from '../schemas'
import type { ExpenseChange } from '../types'

/**
 * "Mark as paid": the day, how (the agency's payment methods, optional) and the
 * reference. Without the methods the rest can still be recorded. Mounted only
 * while asked.
 */
const props = defineProps<{ amount: string; pending: boolean; errorKey: string | null }>()
const emit = defineEmits<{ submit: [change: ExpenseChange]; cancel: [] }>()

const { t, locale } = useI18n()
const today = localDay()

const methods = useQuery({
  queryKey: paymentKeys.methods,
  queryFn: ({ signal }) => listPaymentMethods(signal),
  staleTime: 5 * 60_000,
})

const { handleSubmit, submitCount } = useForm({
  validationSchema: toTypedSchema(expensePaidSchema(today)),
  initialValues: { paid_at: today, channel: '', channel_detail: '', reference: '' },
})
const validateLive = computed(() => submitCount.value > 0)
const onSubmit = handleSubmit((values) =>
  emit('submit', {
    action: 'mark-paid',
    paidAt: dayToRfc3339(String(values.paid_at)),
    channel: String(values.channel ?? ''),
    channelDetail: String(values.channel_detail ?? ''),
    reference: String(values.reference ?? ''),
  }),
)

function onOpenChange(open: boolean) {
  if (!open && !props.pending) emit('cancel')
}
</script>

<template>
  <Dialog open @update:open="onOpenChange">
    <DialogContent class="sm:max-w-lg" data-testid="expense-paid-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('finance.detail.paid.title') }}</DialogTitle>
        <DialogDescription>
          {{ t('finance.detail.paid.description', { amount }) }}
        </DialogDescription>
      </DialogHeader>

      <form id="expense-paid-form" class="grid gap-4 sm:grid-cols-2" novalidate @submit="onSubmit">
        <Alert v-if="errorKey" variant="destructive" role="alert" class="sm:col-span-2">
          <CircleAlert />
          <AlertDescription>{{ t(errorKey) }}</AlertDescription>
        </Alert>

        <FormField
          v-slot="{ componentField }"
          name="paid_at"
          :validate-on-model-update="validateLive"
        >
          <FormItem>
            <FormLabel
              >{{ t('finance.detail.paid.date') }}<span class="text-destructive">*</span></FormLabel
            >
            <FormControl>
              <DatePicker
                :max="today"
                class="w-full"
                data-testid="expense-paid-date"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="channel">
          <FormItem>
            <FormLabel>{{ t('finance.detail.paid.channel') }}</FormLabel>
            <Select v-bind="componentField" :disabled="!methods.data.value?.length">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="expense-paid-channel">
                  <SelectValue :placeholder="t('finance.detail.paid.channelPlaceholder')" />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="m in methods.data.value ?? []" :key="m.code" :value="m.code">
                  {{ (locale.startsWith('fr') ? m.label_fr : m.label_en) || m.code }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="channel_detail">
          <FormItem>
            <FormLabel>{{ t('finance.detail.paid.channelDetail') }}</FormLabel>
            <FormControl>
              <Input maxlength="100" autocomplete="off" v-bind="componentField" />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="reference">
          <FormItem>
            <FormLabel>{{ t('finance.detail.paid.reference') }}</FormLabel>
            <FormControl>
              <Input
                maxlength="120"
                autocomplete="off"
                data-testid="expense-paid-reference"
                v-bind="componentField"
              />
            </FormControl>
            <FormMessage />
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button variant="outline" shape="pill" :disabled="pending" @click="emit('cancel')">
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="expense-paid-form"
          variant="solid-primary"
          shape="pill"
          :disabled="pending"
          data-testid="expense-paid-confirm"
        >
          <LoaderCircle v-if="pending" class="animate-spin" aria-hidden="true" />
          {{ t('finance.detail.action.markPaid') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
