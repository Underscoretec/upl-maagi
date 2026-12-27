<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { CircleAlert, LoaderCircle } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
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
import { Progress } from '@/components/ui/progress'
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { isAmount, toMinor } from '@/features/leases/create/schema'
import { currencyDigits } from '@/features/properties/create/units'
import { formatNumber } from '@/lib/format'
import { toTypedSchema } from '@/lib/zodSchema'
import {
  createBatch,
  createDisbursement,
  getAgencyFunds,
  getOwnerFundsDetail,
  listActiveVendors,
  listApprovedBills,
  listDestinations,
  listOwnerFunds,
  payoutErrorKey,
  payoutKeys,
  searchRenters,
} from '../api'
import {
  destinationsForMethod,
  matchesSearch,
  methodFor,
  newPayeeId,
  owesNow,
  ownerLabel,
} from '../display'
import {
  DISBURSEMENT_STEPS,
  DISBURSEMENT_STEP_FIELDS,
  disbursementFormSchema,
  emptyDisbursement,
  isNamedPayee,
  type DisbursementContext,
  type DisbursementFormValues,
} from '../schemas'
import {
  BATCH_METHODS,
  type BatchMethod,
  type DisbursementMethod,
  type OwnerFundsRow,
  type PayeeType,
  type PaymentDestination,
} from '../types'
import DisbursementAmountStep from './DisbursementAmountStep.vue'
import DisbursementPayeeStep, { type PayeeOption } from './DisbursementPayeeStep.vue'
import DisbursementReviewStep from './DisbursementReviewStep.vue'

/**
 * New Disbursement (old app: RecordDisbursementModal), in three steps: who,
 * how much and into which account, then review. Every payee type says where
 * the money comes from: an owner is paid from what they have available (more
 * needs an agency advance, sent as a one-owner batch for approval), a vendor
 * for approved bills (the amount is their total), a renter from the deposit
 * held, the tax authority from tax withheld, anyone else from agency funds
 * with a reason. It creates a draft, shown in Payables.
 */
export interface DisbursementCreated {
  kind: 'draft' | 'batch'
  name: string
  reference?: string
}

const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  /**
   * Open on a payee (step 2): the Funds table's "disburse", the owner sheet,
   * and a supplier bill's "Prepare payment" (the vendor, with that bill ticked).
   */
  prefill: {
    payeeType: PayeeType
    payeeId: string
    payeeName?: string
    billIds?: string[]
  } | null
}>()
const emit = defineEmits<{ created: [result: DisbursementCreated] }>()

const { t, te, locale } = useI18n()
const queryClient = useQueryClient()
const { currency: agencyCurrency } = useAgencyCurrency()

const step = ref(0)
const stepId = computed(() => DISBURSEMENT_STEPS[step.value]!)

/* ---------------- the form ---------------- */

const ctx = reactive<DisbursementContext>({
  currency: agencyCurrency.value,
  ownerAvailable: null,
  ownerOwes: false,
  agencyAvailable: null,
})
const { values, errors, setFieldValue, setValues, resetForm, validateField, handleSubmit } =
  useForm({
    validationSchema: computed(() => toTypedSchema(disbursementFormSchema({ ...ctx }))),
    initialValues: emptyDisbursement(),
    // Each step unmounts the others' fields: keep what was entered in them.
    keepValuesOnUnmount: true,
  })

const payeeType = computed(() => values.payee_type ?? 'owner')
const named = computed(() => isNamedPayee(payeeType.value))
/** Tax authority and "other" have no record: one id is made for the payment and its accounts. */
const syntheticId = ref('')
const payeeKey = computed(() => (named.value ? syntheticId.value : (values.payee_id ?? '')))
const payeeName = computed(() => (values.payee_name ?? '').trim())

/* ---------------- payees ---------------- */

const search = ref('')
const renterSearch = refDebounced(search, 250)

const owners = useQuery({
  queryKey: payoutKeys.funds(''),
  queryFn: ({ signal }) => listOwnerFunds('', signal),
  enabled: computed(() => open.value && payeeType.value === 'owner'),
})
const bills = useQuery({
  queryKey: payoutKeys.approvedBills(),
  queryFn: ({ signal }) => listApprovedBills(signal),
  enabled: computed(() => open.value && payeeType.value === 'vendor'),
})
const vendors = useQuery({
  queryKey: payoutKeys.vendors(),
  queryFn: ({ signal }) => listActiveVendors(signal),
  enabled: computed(() => open.value && payeeType.value === 'vendor'),
})
const renters = useQuery({
  queryKey: computed(() => payoutKeys.renters(renterSearch.value.trim())),
  queryFn: ({ signal }) => searchRenters(renterSearch.value.trim(), signal),
  enabled: computed(() => open.value && payeeType.value === 'renter'),
})

/** Bills a vendor can be paid for now: approved, from a vendor, not already being paid. */
const payableBills = computed(() =>
  (bills.data.value ?? []).filter((b) => !!b.vendor_id && !b.payment_in_progress),
)

const ownerRows = computed(() => owners.data.value?.owners ?? [])

const payeeOptions = computed<PayeeOption[]>(() => {
  switch (payeeType.value) {
    case 'owner':
      return [...ownerRows.value]
        .sort((a, b) => Number(owesNow(a)) - Number(owesNow(b)) || b.available - a.available)
        .map((o) => {
          const owes = owesNow(o)
          const name = ownerLabel(t, o)
          return {
            id: o.owner_id,
            name,
            sub: [
              // Not twice when the API sent no name and the code stands in for it.
              name === o.owner_code ? '' : o.owner_code,
              t(
                'payouts.funds.properties',
                { count: formatNumber(o.property_count, locale.value) },
                o.property_count,
              ),
            ]
              .filter(Boolean)
              .join(' · '),
            amount: {
              amount: owes ? -(o.balance + o.deferred) : Math.max(o.available, 0),
              currency: o.currency,
            },
            amountLabel: t(owes ? 'payouts.new.owesAgency' : 'payouts.new.available'),
            disabled: owes,
          }
        })
    case 'vendor': {
      const byVendor = new Map<string, PayeeOption & { count: number }>()
      for (const b of payableBills.value) {
        const id = b.vendor_id!
        const row = byVendor.get(id) ?? {
          id,
          name: b.vendor_name || b.recipient_name || '',
          sub: '',
          amount: { amount: 0, currency: b.total_amount.currency },
          amountLabel: t('payouts.new.toPay'),
          disabled: false,
          count: 0,
        }
        row.amount!.amount += b.total_amount.amount
        row.count += 1
        row.sub = t('payouts.new.approvedBills', { count: row.count }, row.count)
        byVendor.set(id, row)
      }
      const toPay = [...byVendor.values()].sort((a, b) => b.amount!.amount - a.amount!.amount)
      // Vendors with nothing approved to pay come after, with a way to record a bill.
      const nothingToPay = (vendors.data.value ?? [])
        .filter((v) => !byVendor.has(v.id))
        .sort((a, b) => a.display_name.localeCompare(b.display_name))
        .map<PayeeOption>((v) => ({
          id: v.id,
          name: v.display_name,
          sub: t('payouts.new.noApprovedBill'),
          amount: null,
          amountLabel: '',
          disabled: true,
          recordBill: true,
        }))
      return [...toPay, ...nothingToPay]
    }
    case 'renter':
      return (renters.data.value ?? []).map((r) => ({
        id: r.id,
        name:
          r.company_name ||
          r.full_name ||
          `${r.first_name ?? ''} ${r.last_name ?? ''}`.trim() ||
          (r.renter_code ?? ''),
        sub: r.renter_code ?? '',
        amount: null,
        amountLabel: '',
        disabled: false,
      }))
    default:
      return []
  }
})

/** Owners and vendors are matched here; renters are searched on the server. */
const shownOptions = computed(() =>
  (payeeType.value === 'renter'
    ? payeeOptions.value
    : payeeOptions.value.filter((p) => matchesSearch(`${p.name} ${p.sub}`, search.value))
  ).slice(0, 50),
)
const payeesLoading = computed(
  () =>
    (payeeType.value === 'owner' && owners.isPending.value) ||
    (payeeType.value === 'vendor' && (bills.isPending.value || vendors.isPending.value)) ||
    (payeeType.value === 'renter' && renters.isPending.value),
)
const payeesError = computed(
  () =>
    (payeeType.value === 'owner' && owners.isError.value) ||
    (payeeType.value === 'vendor' && (bills.isError.value || vendors.isError.value)) ||
    (payeeType.value === 'renter' && renters.isError.value),
)

function changeType(type: PayeeType) {
  if (type === payeeType.value) return
  syntheticId.value = isNamedPayee(type) ? newPayeeId() : ''
  search.value = ''
  setValues({
    ...emptyDisbursement(type),
    payee_name: type === 'tax_authority' ? t('payouts.payeeTypes.tax_authority') : '',
  })
}

function selectPayee(option: PayeeOption) {
  if (option.disabled) return
  setFieldValue('payee_id', option.id)
  setFieldValue('payee_name', option.name, false)
  setFieldValue('amount', '', false)
  setFieldValue('bill_ids', [], false)
  setFieldValue('shortfall', '', false)
}

/* ---------------- the money behind the payee ---------------- */

const ownerDetail = useQuery({
  queryKey: computed(() => payoutKeys.ownerFunds(values.payee_id ?? '', '')),
  queryFn: ({ signal }) => getOwnerFundsDetail(values.payee_id!, '', signal),
  enabled: computed(
    () => open.value && step.value >= 1 && payeeType.value === 'owner' && !!values.payee_id,
  ),
})
/** The owner's figures: fresh from their sheet, else the list's. */
const ownerSummary = computed<OwnerFundsRow | null>(() =>
  payeeType.value !== 'owner'
    ? null
    : (ownerDetail.data.value?.summary ??
      ownerRows.value.find((o) => o.owner_id === values.payee_id) ??
      null),
)
const vendorBills = computed(() =>
  payableBills.value.filter((b) => b.vendor_id === values.payee_id),
)
const billsTotal = computed(() =>
  vendorBills.value
    .filter((b) => (values.bill_ids ?? []).includes(b.id))
    .reduce((sum, b) => sum + b.total_amount.amount, 0),
)

const currency = computed(
  () =>
    ownerSummary.value?.currency ||
    (payeeType.value === 'vendor' ? vendorBills.value[0]?.total_amount.currency : undefined) ||
    agencyCurrency.value,
)
const ownerAvailable = computed(() => Math.max(ownerSummary.value?.available ?? 0, 0))
const ownerOwes = computed(() => !!ownerSummary.value && owesNow(ownerSummary.value))

/** What is paid (minor units): the bills' total for a vendor, the amount typed for anyone else. */
const amountMinor = computed(() =>
  payeeType.value === 'vendor'
    ? billsTotal.value
    : isAmount(values.amount ?? '', currency.value)
      ? toMinor(values.amount ?? '', currency.value)
      : 0,
)
/** An owner paid more than they have available: the part above it. */
const shortfall = computed(() =>
  payeeType.value === 'owner' && ownerSummary.value
    ? Math.max(amountMinor.value - ownerAvailable.value, 0)
    : 0,
)
const withAdvance = computed(() => shortfall.value > 0 && values.shortfall === 'advance')

const agency = useQuery({
  queryKey: payoutKeys.agencyFunds(),
  queryFn: ({ signal }) => getAgencyFunds(signal),
  enabled: computed(() => open.value && shortfall.value > 0),
})

// The schema's view of the money (it re-validates when these change).
watch(
  [currency, ownerSummary, ownerOwes, () => agency.data.value],
  () => {
    ctx.currency = currency.value
    ctx.ownerAvailable = ownerSummary.value ? ownerSummary.value.available : null
    ctx.ownerOwes = ownerOwes.value
    ctx.agencyAvailable = agency.data.value?.available ?? null
  },
  { immediate: true },
)
watch(shortfall, (value) => {
  if (value <= 0 && values.shortfall) setFieldValue('shortfall', '', false)
})

/* ---------------- accounts ---------------- */

const destinations = useQuery({
  queryKey: computed(() => payoutKeys.destinations(payeeType.value, payeeKey.value)),
  queryFn: ({ signal }) => listDestinations(payeeType.value, payeeKey.value, signal),
  enabled: computed(() => open.value && step.value >= 1 && !!payeeKey.value),
})
const destinationList = computed(() => destinations.data.value ?? [])
const selectedDestination = computed<PaymentDestination | null>(
  () => destinationList.value.find((d) => d.id === values.destination_id) ?? null,
)

/** An account error already shown goes once the choice changes; none is shown before the step is confirmed. */
function recheckAccount() {
  if (errors.value.destination_id) void validateField('destination_id')
}

/** A method chosen: its first account (primary first), or none for a payment by hand. */
function chooseMethod(method: DisbursementMethod) {
  setFieldValue('method', method, false)
  setFieldValue(
    'destination_id',
    destinationsForMethod(destinationList.value, method)[0]?.id ?? '',
    false,
  )
  recheckAccount()
}

/** On reaching step 2 once per payee: the primary account and its method, else cash by hand. */
let accountsReadyFor = ''
watch(
  () => [step.value, destinations.data.value] as const,
  ([s, list]) => {
    if (s !== 1 || !list || accountsReadyFor === payeeKey.value) return
    accountsReadyFor = payeeKey.value
    if (list.some((d) => d.id === values.destination_id)) return
    const primary = list.find((d) => d.is_primary) ?? list[0]
    setFieldValue('method', methodFor('cash', primary) as DisbursementMethod, false)
    setFieldValue('destination_id', primary?.id ?? '', false)
  },
)

/** An account was just added: use it. */
async function onDestinationAdded(destination: PaymentDestination) {
  await queryClient.invalidateQueries({
    queryKey: payoutKeys.destinations(payeeType.value, payeeKey.value),
  })
  setFieldValue('method', methodFor('cash', destination) as DisbursementMethod, false)
  setFieldValue('destination_id', destination.id, false)
  recheckAccount()
}

// The owner's available funds fill the amount, once they are known (old app).
watch(ownerSummary, (summary) => {
  if (step.value === 1 && summary && !values.amount && summary.available > 0 && !owesNow(summary))
    setFieldValue(
      'amount',
      String(summary.available / 10 ** currencyDigits(summary.currency)),
      false,
    )
})

/* ---------------- steps ---------------- */

async function next() {
  submitError.value = null
  const fields = DISBURSEMENT_STEP_FIELDS[stepId.value]
  const results = await Promise.all(fields.map((field) => validateField(field)))
  if (!results.every((r) => r.valid)) return
  if (step.value === 0) {
    // A vendor pays all their approved bills unless some are unticked.
    if (payeeType.value === 'vendor' && (values.bill_ids ?? []).length === 0)
      setFieldValue(
        'bill_ids',
        vendorBills.value.map((b) => b.id),
        false,
      )
    if (
      payeeType.value === 'owner' &&
      ownerSummary.value &&
      !values.amount &&
      ownerSummary.value.available > 0
    )
      setFieldValue(
        'amount',
        String(ownerSummary.value.available / 10 ** currencyDigits(ownerSummary.value.currency)),
        false,
      )
  }
  step.value = Math.min(step.value + 1, DISBURSEMENT_STEPS.length - 1)
}
function back() {
  submitError.value = null
  step.value = Math.max(step.value - 1, 0)
}

/* ---------------- submit ---------------- */

const submitError = ref<string | null>(null)

const mutation = useMutation({
  mutationFn: async (v: DisbursementFormValues): Promise<DisbursementCreated> => {
    const method = methodFor(v.method, selectedDestination.value) as DisbursementMethod
    if (withAdvance.value) {
      // More than available with an advance: a one-owner batch, so the advance is approved and leaves with it.
      const batchMethod: BatchMethod = (BATCH_METHODS as readonly string[]).includes(method)
        ? (method as BatchMethod)
        : 'bank_transfer'
      const batch = await createBatch({
        notes: v.notes.trim(),
        rows: [
          {
            owner_id: v.payee_id,
            amount: amountMinor.value,
            advance: shortfall.value,
            method: batchMethod,
          },
        ],
      })
      return { kind: 'batch', name: payeeName.value, reference: batch.reference }
    }
    await createDisbursement({
      payee_type: v.payee_type,
      payee_id: payeeKey.value,
      amount: { amount: amountMinor.value, currency: currency.value },
      method,
      destination_id: v.destination_id || null,
      notes: v.notes.trim(),
      payee_name_hint: payeeName.value || undefined,
      ...(v.payee_type === 'vendor' ? { bill_ids: v.bill_ids } : {}),
    })
    return { kind: 'draft', name: payeeName.value }
  },
  onSuccess: async (result) => {
    await queryClient.invalidateQueries({ queryKey: payoutKeys.all })
    emit('created', result)
    open.value = false
  },
  onError: (error) => {
    submitError.value = payoutErrorKey(error, te)
  },
})

const onSubmit = handleSubmit(
  (v) => {
    if (!mutation.isPending.value) mutation.mutate(v as DisbursementFormValues)
  },
  ({ errors }) => {
    // A field of an earlier step is wrong (e.g. the funds changed): go back to it.
    const first = Object.keys(errors)[0] as keyof DisbursementFormValues | undefined
    const target = DISBURSEMENT_STEPS.findIndex(
      (s) => first && DISBURSEMENT_STEP_FIELDS[s].includes(first),
    )
    if (target >= 0) step.value = target
  },
)

/* ---------------- open / close ---------------- */

watch(
  open,
  (isOpen) => {
    if (!isOpen) return
    step.value = 0
    search.value = ''
    submitError.value = null
    accountsReadyFor = ''
    mutation.reset()
    const type = props.prefill?.payeeType ?? 'owner'
    syntheticId.value = isNamedPayee(type) ? newPayeeId() : ''
    resetForm({ values: emptyDisbursement(type) })
    if (props.prefill?.payeeId) {
      setFieldValue('payee_id', props.prefill.payeeId, false)
      const row = ownerRows.value.find((o) => o.owner_id === props.prefill?.payeeId)
      const name = props.prefill.payeeName || (row ? ownerLabel(t, row) : '')
      if (name) setFieldValue('payee_name', name, false)
      if (props.prefill.billIds?.length)
        setFieldValue('bill_ids', [...props.prefill.billIds], false)
      step.value = 1
    }
  },
  { immediate: true },
)
// Opened on an owner before the list had loaded: name them once it has.
watch(ownerRows, (rows) => {
  if (!open.value || !values.payee_id || values.payee_name) return
  const row = rows.find((o) => o.owner_id === values.payee_id)
  if (row) setFieldValue('payee_name', ownerLabel(t, row), false)
})

const onOpenChange = (value: boolean) => {
  if (!mutation.isPending.value) open.value = value
}
const submitLabel = computed(() =>
  t(withAdvance.value ? 'payouts.new.submitForApproval' : 'payouts.new.submit'),
)
</script>

<template>
  <Dialog :open="open" @update:open="onOpenChange">
    <DialogContent
      class="max-h-[92vh] gap-5 overflow-y-auto sm:max-w-xl"
      data-testid="new-disbursement-dialog"
    >
      <DialogHeader>
        <DialogTitle>{{ t('payouts.new.title') }}</DialogTitle>
        <DialogDescription class="sr-only">{{ t('payouts.new.description') }}</DialogDescription>
        <!-- Three bars, filled up to the current step (the mockup). -->
        <ol class="mt-3 grid grid-cols-3 gap-2" data-testid="new-disbursement-steps">
          <li
            v-for="(id, index) in DISBURSEMENT_STEPS"
            :key="id"
            class="grid gap-1.5"
            :aria-current="index === step ? 'step' : undefined"
          >
            <span
              class="text-xs"
              :class="index <= step ? 'text-foreground' : 'text-muted-foreground'"
            >
              {{ t(`payouts.new.steps.${id}`) }}
            </span>
            <Progress
              :model-value="index <= step ? 100 : 0"
              class="h-1.5"
              :aria-label="t(`payouts.new.steps.${id}`)"
            />
          </li>
        </ol>
      </DialogHeader>

      <Alert
        v-if="submitError"
        variant="destructive"
        role="alert"
        data-testid="new-disbursement-error"
      >
        <CircleAlert />
        <AlertDescription>{{ t(submitError) }}</AlertDescription>
      </Alert>

      <DisbursementPayeeStep
        v-if="stepId === 'payee'"
        v-model:search="search"
        :payee-type="payeeType"
        :options="shownOptions"
        :loading="payeesLoading"
        :error="payeesError"
        @change-type="changeType"
        @select="selectPayee"
        @record-bill="open = false"
      />
      <DisbursementAmountStep
        v-else-if="stepId === 'amount'"
        :payee-type="payeeType"
        :payee-key="payeeKey"
        :payee-name="payeeName"
        :currency="currency"
        :owner="ownerSummary"
        :owner-owes="ownerOwes"
        :shortfall="shortfall"
        :agency-available="agency.data.value?.available ?? null"
        :bills="vendorBills"
        :bills-total="billsTotal"
        :destinations="destinationList"
        :destinations-loading="destinations.isPending.value && destinations.isFetching.value"
        :destinations-error="destinations.isError.value"
        @retry-destinations="destinations.refetch()"
        @choose-method="chooseMethod"
        @destination-added="onDestinationAdded"
      />
      <DisbursementReviewStep
        v-else
        :payee-type="payeeType"
        :payee-name="payeeName"
        :currency="currency"
        :amount="amountMinor"
        :advance="withAdvance ? shortfall : 0"
        :bills="vendorBills.filter((b) => (values.bill_ids ?? []).includes(b.id))"
        :destination="selectedDestination"
        :method="values.method ?? 'cash'"
      />

      <DialogFooter class="flex-row items-center sm:justify-between">
        <Button
          v-if="step > 0"
          variant="outline"
          shape="pill"
          class="px-5"
          :disabled="mutation.isPending.value"
          data-testid="new-disbursement-back"
          @click="back"
        >
          {{ t('payouts.new.back') }}
        </Button>
        <span v-else />
        <div class="flex gap-2">
          <Button
            variant="outline"
            shape="pill"
            class="px-5"
            :disabled="mutation.isPending.value"
            data-testid="new-disbursement-cancel"
            @click="open = false"
          >
            {{ t('common.cancel') }}
          </Button>
          <Button
            v-if="stepId !== 'review'"
            shape="pill"
            class="px-5"
            data-testid="new-disbursement-next"
            @click="next"
          >
            {{ t('payouts.new.confirm') }}
          </Button>
          <Button
            v-else
            shape="pill"
            class="px-5"
            :disabled="mutation.isPending.value"
            data-testid="new-disbursement-submit"
            @click="onSubmit"
          >
            <LoaderCircle v-if="mutation.isPending.value" class="animate-spin" aria-hidden="true" />
            {{ submitLabel }}
          </Button>
        </div>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
