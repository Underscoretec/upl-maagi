<script setup lang="ts">
import { computed, ref } from 'vue'
import { Banknote, CircleAlert, Info, Landmark, Plus, Smartphone } from '@lucide/vue'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { currencyDigits } from '@/features/properties/create/units'
import { formatDate, formatMoney } from '@/lib/format'
import { destinationsForMethod, numberTail } from '../display'
import type {
  ApprovedBill,
  DestinationKind,
  DisbursementMethod,
  OwnerFundsRow,
  PayeeType,
  PaymentDestination,
} from '../types'
import DestinationDialog from './DestinationDialog.vue'

/**
 * Step 2, how much and into what: the owner's figures and the amount (more
 * than available asks how to fund the rest), a vendor's approved bills, or an
 * amount for anyone else; then the payment method and the account it goes into.
 */
const props = defineProps<{
  payeeType: PayeeType
  /** The payee's id, or the one made for a payee with no record. */
  payeeKey: string
  payeeName: string
  currency: string
  owner: OwnerFundsRow | null
  ownerOwes: boolean
  /** Minor units above the owner's available funds. */
  shortfall: number
  agencyAvailable: number | null
  bills: ApprovedBill[]
  billsTotal: number
  destinations: PaymentDestination[]
  destinationsLoading: boolean
  /** The payee's accounts could not be read: not the same as having none. */
  destinationsError: boolean
}>()
const emit = defineEmits<{
  chooseMethod: [method: DisbursementMethod]
  retryDestinations: []
  destinationAdded: [destination: PaymentDestination]
}>()

const { t, locale } = useI18n()
const method = useFieldValue<DisbursementMethod>('method')
const destinationId = useFieldValue<string>('destination_id')
const billIds = useFieldValue<string[]>('bill_ids')
const setAmount = useSetFieldValue<string>('amount')
const setBillIds = useSetFieldValue<string[]>('bill_ids')
const setShortfall = useSetFieldValue<string>('shortfall')
const setDestination = useSetFieldValue<string>('destination_id')
/** The radio value of "no account: paid by hand" (the field keeps ''). */
const NONE = '__none__'

const money = (amount: number, currency = props.currency) =>
  formatMoney({ amount, currency }, locale.value)
const asText = (minor: number) => String(minor / 10 ** currencyDigits(props.currency))
const available = computed(() => Math.max(props.owner?.available ?? 0, 0))
const advanceFits = computed(
  () => props.agencyAvailable === null || props.shortfall <= props.agencyAvailable,
)

/** The amount's unit, as money is written in the page language ("F CFA", "€"). */
const unit = computed(() => {
  try {
    return (
      new Intl.NumberFormat(locale.value, { style: 'currency', currency: props.currency })
        .formatToParts(0)
        .find((p) => p.type === 'currency')?.value ?? props.currency
    )
  } catch {
    return props.currency
  }
})

const facts = computed(() =>
  props.owner
    ? [
        { id: 'balance', value: props.owner.balance },
        { id: 'inProgress', value: props.owner.in_progress },
        { id: 'notCleared', value: props.owner.not_cleared },
        { id: 'available', value: available.value },
      ]
    : [],
)

/* the method cards: cash, cheque, transfer; Mobile Money when the payee has such an account */
const methods = computed<DisbursementMethod[]>(() => {
  const list: DisbursementMethod[] = ['cash', 'check', 'bank_transfer']
  if (props.destinations.some((d) => d.kind === 'mobile_money') || method.value === 'mobile_money')
    list.push('mobile_money')
  return list
})
const METHOD_ICON = {
  cash: Banknote,
  check: Banknote,
  bank_transfer: Landmark,
  mobile_money: Smartphone,
}
const accounts = computed(() => destinationsForMethod(props.destinations, method.value ?? 'cash'))
const byHand = computed(() => method.value === 'cash' || method.value === 'check')

/** The kind a new account starts as, for the chosen method. */
const NEW_KIND: Partial<Record<DisbursementMethod, DestinationKind>> = {
  bank_transfer: 'bank_transfer',
  mobile_money: 'mobile_money',
  cash: 'cash_pickup',
  check: 'check_to_payee',
}
const adding = ref(false)
function onAdded(destination: PaymentDestination) {
  emit('destinationAdded', destination)
}

function toggleBill(id: string, checked: boolean) {
  const current = new Set(billIds.value ?? [])
  if (checked) current.add(id)
  else current.delete(id)
  setBillIds([...current])
}
const isOverdue = (due?: string | null) => !!due && new Date(due).getTime() < Date.now()
</script>

<template>
  <div class="grid gap-5" data-testid="disbursement-amount-step">
    <!-- Owner: the Funds tab's figures. -->
    <template v-if="payeeType === 'owner'">
      <div
        v-if="owner"
        class="grid grid-cols-2 overflow-hidden rounded-xl border sm:grid-cols-4"
        data-testid="disbursement-owner-funds"
      >
        <div
          v-for="(fact, index) in facts"
          :key="fact.id"
          class="grid gap-0.5 px-3 py-2.5"
          :class="index > 0 && 'border-l'"
        >
          <span class="text-[10px] font-medium tracking-wide text-muted-foreground uppercase">{{
            t(`payouts.new.facts.${fact.id}`)
          }}</span>
          <span class="text-sm tabular-nums text-success">{{ money(fact.value) }}</span>
        </div>
      </div>
      <Skeleton v-else class="h-14 w-full rounded-xl" />
      <Alert v-if="ownerOwes" variant="destructive" data-testid="disbursement-owner-owes">
        <CircleAlert />
        <AlertDescription>{{
          t('payouts.new.ownerOwes', {
            amount: money(-((owner?.balance ?? 0) + (owner?.deferred ?? 0))),
          })
        }}</AlertDescription>
      </Alert>
    </template>

    <!-- Vendor: the bills being paid. -->
    <FormField v-if="payeeType === 'vendor'" name="bill_ids">
      <FormItem>
        <FormLabel>{{ t('payouts.new.billsToPay') }}</FormLabel>
        <ul class="divide-y overflow-hidden rounded-xl border" data-testid="disbursement-bills">
          <li v-for="bill in bills" :key="bill.id">
            <Label
              :for="`bill-${bill.id}`"
              class="flex cursor-pointer items-center gap-3 px-4 py-2.5 font-normal"
              :class="billIds?.includes(bill.id) && 'bg-primary/5'"
            >
              <Checkbox
                :id="`bill-${bill.id}`"
                :model-value="billIds?.includes(bill.id) ?? false"
                :data-testid="`bill-option-${bill.id}`"
                @update:model-value="toggleBill(bill.id, $event === true)"
              />
              <span class="grid min-w-0 flex-1">
                <span class="truncate text-sm">{{ bill.reference || bill.description }}</span>
                <span v-if="bill.reference" class="truncate text-xs text-muted-foreground">{{
                  bill.description
                }}</span>
              </span>
              <span class="grid justify-items-end text-sm tabular-nums">
                {{ money(bill.total_amount.amount, bill.total_amount.currency) }}
                <span
                  v-if="bill.due_date"
                  class="text-xs"
                  :class="isOverdue(bill.due_date) ? 'text-destructive' : 'text-muted-foreground'"
                >
                  {{
                    isOverdue(bill.due_date)
                      ? t('payouts.new.overdue')
                      : t('payouts.new.due', { date: formatDate(bill.due_date, locale) })
                  }}
                </span>
              </span>
            </Label>
          </li>
        </ul>
        <p class="flex justify-between text-xs text-muted-foreground">
          <span>{{
            t('payouts.new.billsSelected', { n: billIds?.length ?? 0, total: bills.length })
          }}</span>
          <span
            class="font-medium tabular-nums text-foreground"
            data-testid="disbursement-bills-total"
            >{{ t('payouts.new.total', { amount: money(billsTotal) }) }}</span
          >
        </p>
        <FormMessage />
      </FormItem>
    </FormField>

    <!-- Everyone else: an amount. -->
    <FormField v-else-if="!ownerOwes" v-slot="{ componentField }" name="amount">
      <FormItem>
        <FormLabel class="text-base">{{ t('payouts.new.amount') }}</FormLabel>
        <InputGroup class="h-14 rounded-lg">
          <FormControl>
            <InputGroupInput
              inputmode="decimal"
              autocomplete="off"
              class="text-2xl tabular-nums"
              data-testid="disbursement-amount"
              v-bind="componentField"
            />
          </FormControl>
          <InputGroupAddon align="inline-end" class="text-sm text-muted-foreground">{{
            unit
          }}</InputGroupAddon>
        </InputGroup>
        <p
          v-if="payeeType === 'owner' && owner"
          class="flex flex-wrap items-center gap-1.5 text-xs text-primary"
        >
          <Info class="size-3.5" aria-hidden="true" />
          {{ t('payouts.new.availableBalance') }}
          <span class="font-medium tabular-nums">{{ money(available) }}</span>
          <Button
            v-if="available > 0"
            variant="link"
            size="xs"
            class="ml-auto h-auto p-0"
            data-testid="fill-available"
            @click="setAmount(asText(available))"
          >
            {{ t('payouts.new.useAll') }}
          </Button>
        </p>
        <p
          v-else-if="payeeType !== 'owner'"
          class="text-xs text-muted-foreground"
          data-testid="disbursement-funding-note"
        >
          {{ t(`payouts.new.funding.${payeeType}`) }}
        </p>
        <FormMessage />
      </FormItem>
    </FormField>

    <!-- Owner paid more than available: pay what is available, or add an agency advance. -->
    <FormField
      v-if="payeeType === 'owner' && shortfall > 0 && !ownerOwes"
      v-slot="{ value }"
      name="shortfall"
    >
      <FormItem
        class="rounded-xl border border-warning/30 bg-warning/10 p-3"
        data-testid="disbursement-shortfall"
      >
        <FormLabel class="text-foreground">{{
          t('payouts.new.shortfall', { amount: money(shortfall) })
        }}</FormLabel>
        <FormControl>
          <RadioGroup
            :model-value="value"
            class="gap-2"
            @update:model-value="
              (v) => {
                setShortfall(String(v))
                if (v === 'available') setAmount(asText(available))
              }
            "
          >
            <div class="flex items-start gap-2">
              <RadioGroupItem
                id="shortfall-available"
                value="available"
                :disabled="available <= 0"
                data-testid="shortfall-available"
              />
              <Label for="shortfall-available" class="font-normal">{{
                t('payouts.new.payAvailable', { amount: money(available) })
              }}</Label>
            </div>
            <div class="flex items-start gap-2">
              <RadioGroupItem
                id="shortfall-advance"
                value="advance"
                :disabled="!advanceFits"
                data-testid="shortfall-advance"
              />
              <Label for="shortfall-advance" class="grid gap-0.5 font-normal">
                {{ t('payouts.new.addAdvance', { amount: money(shortfall) }) }}
                <span v-if="agencyAvailable !== null" class="text-xs text-muted-foreground">
                  {{ t('payouts.new.agencyFunds', { amount: money(agencyAvailable) }) }}
                  <template v-if="!advanceFits"> — {{ t('payouts.new.agencyShort') }}</template>
                </span>
              </Label>
            </div>
          </RadioGroup>
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <!-- Other: why. -->
    <FormField v-if="payeeType === 'other'" v-slot="{ componentField }" name="notes">
      <FormItem>
        <FormLabel>{{ t('payouts.new.reason') }}<span class="text-destructive">*</span></FormLabel>
        <FormControl>
          <Textarea
            rows="2"
            maxlength="500"
            :placeholder="t('payouts.new.reasonPlaceholder')"
            aria-required="true"
            data-testid="disbursement-reason"
            v-bind="componentField"
          />
        </FormControl>
        <FormMessage />
      </FormItem>
    </FormField>

    <template v-if="!ownerOwes">
      <!-- How it is paid. -->
      <div class="grid gap-2">
        <p id="method-label" class="text-base font-medium">{{ t('payouts.new.method') }}</p>
        <RadioGroup
          :model-value="method"
          class="grid grid-cols-2 gap-2 sm:grid-flow-col sm:grid-cols-none"
          aria-labelledby="method-label"
          @update:model-value="emit('chooseMethod', $event as DisbursementMethod)"
        >
          <Label
            v-for="m in methods"
            :key="m"
            :for="`method-${m}`"
            class="flex h-11 cursor-pointer items-center gap-2.5 rounded-lg border px-3 font-normal transition-colors"
            :class="
              method === m ? 'border-primary bg-primary/5 ring-1 ring-primary' : 'hover:bg-muted/50'
            "
          >
            <RadioGroupItem :id="`method-${m}`" :value="m" :data-testid="`method-${m}`" />
            <component
              :is="METHOD_ICON[m as keyof typeof METHOD_ICON]"
              class="size-4 text-muted-foreground"
              aria-hidden="true"
            />
            {{ t(`payouts.methods.${m}`) }}
          </Label>
        </RadioGroup>
      </div>

      <!-- Where the money goes. -->
      <FormField name="destination_id">
        <FormItem>
          <FormLabel class="text-base">{{ t('payouts.new.destination') }}</FormLabel>
          <div v-if="destinationsLoading" class="grid gap-2">
            <Skeleton class="h-14 w-full rounded-lg" />
          </div>
          <Alert
            v-else-if="destinationsError"
            variant="destructive"
            role="alert"
            data-testid="disbursement-accounts-error"
          >
            <CircleAlert />
            <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
              {{ t('payouts.new.accountsFailed') }}
              <Button
                variant="outline"
                size="sm"
                data-testid="disbursement-accounts-retry"
                @click="emit('retryDestinations')"
              >
                {{ t('common.retry') }}
              </Button>
            </AlertDescription>
          </Alert>
          <FormControl v-else>
            <RadioGroup
              :model-value="destinationId || NONE"
              class="gap-2"
              data-testid="disbursement-accounts"
              @update:model-value="setDestination($event === NONE ? '' : String($event))"
            >
              <Label
                v-for="account in accounts"
                :key="account.id"
                :for="`account-${account.id}`"
                class="flex cursor-pointer items-center gap-3 rounded-lg border px-3 py-2.5 font-normal transition-colors"
                :class="
                  destinationId === account.id
                    ? 'border-primary bg-primary/5 ring-1 ring-primary'
                    : 'hover:bg-muted/50'
                "
              >
                <RadioGroupItem
                  :id="`account-${account.id}`"
                  :value="account.id"
                  :data-testid="`destination-option-${account.id}`"
                />
                <span
                  class="flex size-8 shrink-0 items-center justify-center rounded-md border bg-background text-muted-foreground"
                  aria-hidden="true"
                >
                  <Smartphone v-if="account.kind === 'mobile_money'" class="size-4" />
                  <Landmark v-else class="size-4" />
                </span>
                <span class="grid min-w-0 flex-1">
                  <span class="truncate text-sm font-medium">{{ account.label }}</span>
                  <span class="text-xs text-muted-foreground">
                    {{ t(`payouts.destination.kinds.${account.kind}`)
                    }}<template v-if="numberTail(account)">
                      · <span class="tabular-nums">{{ numberTail(account) }}</span></template
                    >
                  </span>
                </span>
                <Badge v-if="account.is_primary" variant="tag-warning" class="rounded-sm">{{
                  t('payouts.destination.primary')
                }}</Badge>
                <Badge v-if="account.verified" variant="success" class="rounded-sm">{{
                  t('payouts.destination.verified')
                }}</Badge>
              </Label>
              <Label
                v-if="byHand"
                for="account-none"
                class="flex cursor-pointer items-center gap-3 rounded-lg border px-3 py-2.5 font-normal transition-colors"
                :class="
                  !destinationId
                    ? 'border-primary bg-primary/5 ring-1 ring-primary'
                    : 'hover:bg-muted/50'
                "
              >
                <RadioGroupItem
                  id="account-none"
                  :value="NONE"
                  data-testid="destination-option-none"
                />
                <Banknote class="size-4 text-muted-foreground" aria-hidden="true" />
                <span class="text-sm">{{ t('payouts.new.byHand') }}</span>
              </Label>
              <p
                v-if="!byHand && accounts.length === 0"
                class="text-sm text-muted-foreground"
                data-testid="disbursement-no-account"
              >
                {{
                  t('payouts.new.noAccount', {
                    name: payeeName || t(`payouts.payeeTypes.${payeeType}`),
                  })
                }}
              </p>
            </RadioGroup>
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>

      <Button
        variant="link"
        class="h-auto justify-self-start p-0"
        :disabled="!payeeKey"
        data-testid="add-destination-toggle"
        @click="adding = true"
      >
        <Plus />
        {{ t('payouts.destination.addNew') }}
      </Button>
      <DestinationDialog
        v-if="adding"
        v-model:open="adding"
        :payee-type="payeeType"
        :payee-id="payeeKey"
        :payee-name="payeeName"
        :currency="currency"
        :initial-kind="NEW_KIND[method ?? 'cash'] ?? 'bank_transfer'"
        @created="onAdded"
      />
    </template>
  </div>
</template>
