<script setup lang="ts">
import { computed, watch } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import CurrencyText from '@/components/CurrencyText.vue'
import DatePicker from '@/components/DatePicker.vue'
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
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
  InputGroupText,
} from '@/components/ui/input-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import { useToast } from '@/composables/useToast'
import { todayUtc } from '@/features/engagements/display'
import { currencyDigits } from '@/features/properties/create/units'
import { formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { arrearsErrorKey, arrearsKeys, createPromise } from '../api'
import { promiseChannelLabel } from '../display'
import { promiseSchema, toPromisePayload } from '../schema'
import { PROMISE_CHANNELS } from '../types'

/**
 * Record a payment promise (old app: the form in the case drawer): how much
 * the renter promised, by which day, how it was obtained and a note. What
 * they owe is proposed; the backend notes it with the promise and checks
 * every day whether the money came in.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  renterId: string
  renterName: string
  currency: string
  /** What the renter owes now, in minor units. */
  owed: number
}>()
const emit = defineEmits<{ recorded: [] }>()

const { t, te, locale } = useI18n()
const toast = useToast()
const queryClient = useQueryClient()
const today = todayUtc()
const OUTCOME = { testId: 'arrears-outcome' }

const major = (minor: number) =>
  minor > 0 ? String(minor / 10 ** currencyDigits(props.currency)) : ''
const initial = () => ({
  amount: major(props.owed),
  date: '',
  channel: 'phone' as const,
  notes: '',
})
const { handleSubmit, resetForm } = useForm({
  validationSchema: computed(() => toTypedSchema(promiseSchema(props.currency, today))),
  initialValues: initial(),
})
watch(open, (isOpen) => {
  if (isOpen) resetForm({ values: initial() })
})

const save = useMutation({
  mutationFn: createPromise,
  onSuccess: async () => {
    await queryClient.invalidateQueries({ queryKey: arrearsKeys.all })
    toast.success(t('arrears.promise.recorded', { name: props.renterName }), OUTCOME)
    open.value = false
    emit('recorded')
  },
  onError: (error) =>
    toast.error(t(arrearsErrorKey(error, te, 'arrears.promise.saveFailed')), OUTCOME),
})
const submit = handleSubmit((v) =>
  save
    .mutateAsync(toPromisePayload(v, { renterId: props.renterId, currency: props.currency }))
    .catch(() => undefined),
)

function onOpenChange(value: boolean) {
  if (!value && save.isPending.value) return
  open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent class="sm:max-w-lg" data-testid="promise-dialog">
      <DialogHeader>
        <DialogTitle>{{ t('arrears.promise.recordTitle') }}</DialogTitle>
        <DialogDescription>
          {{
            t('arrears.promise.recordDescription', {
              name: renterName,
              amount: formatMoney({ amount: owed, currency }, locale),
            })
          }}
        </DialogDescription>
      </DialogHeader>

      <form id="promise-form" class="grid gap-4" novalidate @submit="submit">
        <div class="grid items-start gap-3 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="amount">
            <FormItem>
              <FormLabel>
                {{ t('arrears.promise.amount') }}<span class="text-destructive">*</span>
              </FormLabel>
              <InputGroup>
                <FormControl>
                  <InputGroupInput
                    inputmode="decimal"
                    autocomplete="off"
                    aria-required="true"
                    data-testid="promise-amount"
                    v-bind="componentField"
                  />
                </FormControl>
                <InputGroupAddon align="inline-end">
                  <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
                </InputGroupAddon>
              </InputGroup>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="date">
            <FormItem>
              <FormLabel>
                {{ t('arrears.promise.date') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <DatePicker
                  v-bind="componentField"
                  :min="today"
                  :placeholder="t('arrears.promise.datePlaceholder')"
                  data-testid="promise-date"
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <FormField v-slot="{ componentField }" name="channel">
          <FormItem>
            <FormLabel>{{ t('arrears.promise.channel') }}</FormLabel>
            <Select v-bind="componentField">
              <FormControl>
                <SelectTrigger class="w-full" data-testid="promise-channel">
                  <SelectValue />
                </SelectTrigger>
              </FormControl>
              <SelectContent>
                <SelectItem v-for="ch in PROMISE_CHANNELS" :key="ch" :value="ch">
                  {{ promiseChannelLabel(t, te, ch) }}
                </SelectItem>
              </SelectContent>
            </Select>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="notes">
          <FormItem>
            <FormLabel>{{ t('arrears.promise.notes') }}</FormLabel>
            <FormControl>
              <Textarea
                rows="3"
                :placeholder="t('arrears.promise.notesPlaceholder')"
                data-testid="promise-notes"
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
          form="promise-form"
          class="rounded-full"
          :disabled="save.isPending.value"
          data-testid="promise-submit"
        >
          <Spinner v-if="save.isPending.value" />
          {{ t('arrears.promise.record') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
