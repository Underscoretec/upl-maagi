<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import CurrencyText from '@/components/CurrencyText.vue'
import DatePicker from '@/components/DatePicker.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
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
import { useAuthStore } from '@/features/auth/store'
import { useCurrentAgency } from '@/features/agency/useAgencyCurrency'
import { todayUtc } from '@/features/engagements/display'
import { currencyDigits } from '@/features/properties/create/units'
import { formatDate, formatMoney } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import { parseAmount, toMinor } from '@/features/leases/create/schema'
import {
  accountsForMethod,
  defaultAccountForMethod,
  isCheque,
  listCollectionAccounts,
  listPaymentMethods,
  paymentKeys,
  recordPayment,
  clearPayment,
  recordPaymentErrorKey,
} from '../api'
import { recordPaymentSchema, toRecordPaymentPayload } from '../schema'
import type { PaymentTarget } from '../types'

/**
 * "Record a payment received" from a renter: the amount (the invoice's balance
 * proposed), how they paid (the agency's region's methods), the account it
 * arrived in when the method has one, the day, the reference, a cheque's
 * bank and number, and whether to make a receipt. Used on the lease and for a
 * prospect's first payment.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  /** The renter who paid. */
  clientId: string
  leaseId?: string
  currency: string
  /** The invoice paid, when known. */
  target?: PaymentTarget | null
}>()
/** `pending`: saved, but not counted until someone confirms the money arrived. */
const emit = defineEmits<{ recorded: [result: { pending: boolean }] }>()

const auth = useAuthStore()

const { t, locale } = useI18n()
const today = todayUtc()

const methods = useQuery({
  queryKey: paymentKeys.methods,
  queryFn: ({ signal }) => listPaymentMethods(signal),
  staleTime: Infinity,
  enabled: open,
})
const agency = useCurrentAgency()
const accounts = useQuery({
  queryKey: computed(() => paymentKeys.collectionAccounts(agency.data.value?.id ?? '')),
  queryFn: ({ signal }) => listCollectionAccounts(agency.data.value!.id, signal),
  enabled: computed(() => open.value && !!agency.data.value?.id),
  staleTime: 5 * 60_000,
})

const major = (minor: number) => String(minor / 10 ** currencyDigits(props.currency))
const initial = () => ({
  amount: props.target?.remaining.amount ? major(props.target.remaining.amount) : '',
  method: '',
  collection_account_id: '',
  paid_at: today,
  receipt_ref: '',
  cheque_bank: '',
  cheque_number: '',
  notes: '',
  generate_receipt: true,
  cheque: false,
})
const { handleSubmit, resetForm, isSubmitting, values, setFieldValue } = useForm({
  validationSchema: computed(() => toTypedSchema(recordPaymentSchema(props.currency))),
  initialValues: initial(),
})
const errorKey = ref<string | null>(null)
/** Cheques and transfers: the server waits for a confirmation before counting them. */
const confirmedMoney = ref(false)
const waits = computed(
  () => !!methods.data.value?.find((m) => m.code === values.method)?.settles_async,
)

watch(open, (isOpen) => {
  if (!isOpen) return
  errorKey.value = null
  confirmedMoney.value = false
  resetForm({ values: initial() })
})

/** More than the invoice's balance: the server keeps the rest as the renter's credit. */
const credit = computed(() => {
  const n = parseAmount(values.amount ?? '')
  if (!props.target || !Number.isFinite(n)) return 0
  return Math.max(0, toMinor(values.amount ?? '', props.currency) - props.target.remaining.amount)
})

const methodLabel = (m: { label_en: string; label_fr: string }) =>
  locale.value.startsWith('fr') ? m.label_fr : m.label_en
const receivingAccounts = computed(() =>
  accountsForMethod(accounts.data.value ?? [], values.method ?? ''),
)
/** A method change: preselect where such a payment usually arrives; cheques ask more. */
watch(
  () => values.method,
  (method) => {
    if (!method) return
    setFieldValue('cheque', isCheque(method))
    setFieldValue(
      'collection_account_id',
      defaultAccountForMethod(accounts.data.value ?? [], method)?.id ?? '',
    )
  },
)

const submit = handleSubmit(async (v) => {
  errorKey.value = null
  try {
    const saved = await recordPayment(
      toRecordPaymentPayload(v, {
        clientId: props.clientId,
        leaseId: props.leaseId,
        invoiceId: props.target?.invoiceId,
        currency: props.currency,
      }),
    )
    let pending = !!saved?.pending_clearance
    if (pending && waits.value && confirmedMoney.value && saved.payment_id) {
      // The payment is saved whatever happens next: a failure leaves it pending.
      pending = await clearPayment(saved.payment_id).then(
        () => false,
        () => true,
      )
    }
    open.value = false
    emit('recorded', { pending })
  } catch (error) {
    errorKey.value = recordPaymentErrorKey(error)
  }
})

function onOpenChange(value: boolean) {
  if (!value && isSubmitting.value) return
  open.value = value
}
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[90dvh] overflow-y-auto sm:max-w-lg"
      data-testid="record-payment-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{ t('payments.record.title') }}</DialogTitle>
        <DialogDescription>{{ t('payments.record.description') }}</DialogDescription>
      </DialogHeader>

      <dl
        v-if="target"
        class="grid grid-cols-2 gap-x-4 gap-y-1 rounded-lg bg-muted px-3 py-2 text-sm"
        data-testid="record-payment-target"
      >
        <dt class="text-muted-foreground">{{ t('payments.record.invoice') }}</dt>
        <dd class="text-right font-medium">{{ target.label }}</dd>
        <template v-if="target.dueDate">
          <dt class="text-muted-foreground">{{ t('payments.record.due') }}</dt>
          <dd class="text-right tabular-nums">{{ formatDate(target.dueDate, locale) }}</dd>
        </template>
        <dt class="text-muted-foreground">{{ t('payments.record.remaining') }}</dt>
        <dd class="text-right font-medium tabular-nums">
          {{ formatMoney(target.remaining, locale) }}
        </dd>
      </dl>

      <p
        v-if="target?.pending"
        class="rounded-lg bg-muted px-3 py-2 text-sm"
        data-testid="record-payment-already"
      >
        {{
          t('payments.record.alreadyPending', {
            amount: formatMoney({ amount: target.pending, currency }, locale),
          })
        }}
      </p>

      <Alert v-if="methods.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('payments.errors.methods') }}
          <Button variant="outline" size="sm" @click="methods.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="record-payment-error">
        <CircleAlert />
        <AlertDescription>{{ t(errorKey) }}</AlertDescription>
      </Alert>

      <form id="record-payment-form" class="grid gap-4" novalidate @submit="submit">
        <div class="grid items-start gap-3 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="amount">
            <FormItem>
              <FormLabel>
                {{ t('payments.record.amount') }}<span class="text-destructive">*</span>
              </FormLabel>
              <InputGroup>
                <FormControl>
                  <InputGroupInput
                    inputmode="decimal"
                    autocomplete="off"
                    aria-required="true"
                    data-testid="record-payment-amount"
                    v-bind="componentField"
                  />
                </FormControl>
                <InputGroupAddon align="inline-end">
                  <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
                </InputGroupAddon>
              </InputGroup>
              <p
                v-if="credit"
                class="text-xs text-muted-foreground"
                data-testid="record-payment-credit"
              >
                {{
                  t('payments.record.credit', {
                    amount: formatMoney({ amount: credit, currency }, locale),
                  })
                }}
              </p>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="paid_at">
            <FormItem>
              <FormLabel>
                {{ t('payments.record.paidAt') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl>
                <DatePicker v-bind="componentField" />
              </FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <div class="grid items-start gap-3 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="method">
            <FormItem>
              <FormLabel>
                {{ t('payments.record.method') }}<span class="text-destructive">*</span>
              </FormLabel>
              <Select v-bind="componentField" :disabled="!methods.data.value">
                <FormControl>
                  <SelectTrigger class="w-full" data-testid="record-payment-method">
                    <SelectValue :placeholder="t('payments.record.methodPlaceholder')" />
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
          <FormField
            v-if="receivingAccounts.length"
            v-slot="{ componentField }"
            name="collection_account_id"
          >
            <FormItem>
              <FormLabel>{{ t('payments.record.receivedIn') }}</FormLabel>
              <Select v-bind="componentField">
                <FormControl>
                  <SelectTrigger class="w-full" data-testid="record-payment-account">
                    <SelectValue />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  <SelectItem v-for="a in receivingAccounts" :key="a.id" :value="a.id">
                    {{ a.label }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </FormItem>
          </FormField>
        </div>

        <div v-if="values.cheque" class="grid items-start gap-3 sm:grid-cols-2">
          <FormField v-slot="{ componentField }" name="cheque_bank">
            <FormItem>
              <FormLabel>
                {{ t('payments.record.chequeBank') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
          <FormField v-slot="{ componentField }" name="cheque_number">
            <FormItem>
              <FormLabel>
                {{ t('payments.record.chequeNumber') }}<span class="text-destructive">*</span>
              </FormLabel>
              <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
              <FormMessage />
            </FormItem>
          </FormField>
        </div>

        <FormField v-slot="{ componentField }" name="receipt_ref">
          <FormItem>
            <FormLabel>{{ t('payments.record.reference') }}</FormLabel>
            <FormControl>
              <Input
                autocomplete="off"
                :placeholder="t('payments.record.referencePlaceholder')"
                v-bind="componentField"
              />
            </FormControl>
            <FormDescription>{{ t('payments.record.referenceHint') }}</FormDescription>
            <FormMessage />
          </FormItem>
        </FormField>

        <FormField v-slot="{ componentField }" name="notes">
          <FormItem>
            <FormLabel>{{ t('payments.record.notes') }}</FormLabel>
            <FormControl><Textarea rows="2" v-bind="componentField" /></FormControl>
            <FormMessage />
          </FormItem>
        </FormField>

        <div v-if="waits" class="grid gap-2 rounded-lg bg-muted p-3 text-sm">
          <p>{{ t('payments.record.waits') }}</p>
          <label v-if="auth.can('financial:update')" class="flex items-center gap-2">
            <Checkbox v-model="confirmedMoney" data-testid="record-payment-arrived" />
            {{ t('payments.record.arrived') }}
          </label>
        </div>

        <FormField v-slot="{ value, handleChange }" type="checkbox" name="generate_receipt">
          <FormItem class="flex flex-row items-start gap-3">
            <FormControl>
              <Checkbox
                :model-value="value"
                data-testid="record-payment-receipt"
                @update:model-value="handleChange"
              />
            </FormControl>
            <div class="grid gap-1">
              <FormLabel class="font-normal">{{ t('payments.record.receipt') }}</FormLabel>
              <FormDescription>{{ t('payments.record.receiptHint') }}</FormDescription>
            </div>
          </FormItem>
        </FormField>
      </form>

      <DialogFooter>
        <Button
          variant="outline"
          class="rounded-full"
          :disabled="isSubmitting"
          @click="onOpenChange(false)"
        >
          {{ t('common.cancel') }}
        </Button>
        <Button
          type="submit"
          form="record-payment-form"
          class="rounded-full"
          :disabled="isSubmitting || !methods.data.value"
          data-testid="record-payment-confirm"
        >
          <Spinner v-if="isSubmitting" />
          {{ t('payments.record.submit') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
