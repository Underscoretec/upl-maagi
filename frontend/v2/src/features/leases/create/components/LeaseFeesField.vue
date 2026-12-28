<script setup lang="ts">
import { computed } from 'vue'
import { Plus, Trash2 } from '@lucide/vue'
import { useFieldArray } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import CurrencyText from '@/components/CurrencyText.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
  InputGroupText,
} from '@/components/ui/input-group'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { FEE_FREQUENCIES, type ApiFirstInvoiceFeeRule } from '../../types'
import type { OneTimeFeeRow, RecurringFeeRow } from '../schema'

/**
 * The lease's own fees: charges billed with the rent (`recurring_fees`) and
 * one-time fees or discounts on the first invoice (`one_time_fees`). Plus the
 * agency's catalog fees that are set per lease: a quantity (stamp duty pages)
 * or an amount (key money), keyed by fee code.
 */
const props = defineProps<{
  currency: string
  /** The catalog fees of the preview, to know which are set per lease. */
  feeRules: ApiFirstInvoiceFeeRule[]
  /** Fee code → its name, from the preview's lines. */
  feeNames: Record<string, string>
}>()

const { t, te } = useI18n()
const recurring = useFieldArray<RecurringFeeRow>('recurring_fees')
const oneTime = useFieldArray<OneTimeFeeRow>('one_time_fees')

/** Catalog fees charged per unit on this lease: their quantity can change. */
const perUnit = computed(() =>
  props.feeRules.filter((rule) => rule.kind === 'fixed_per_unit' && rule.applied),
)
/** Catalog fees whose amount is entered per lease (key money): charged only with one. */
const operatorInput = computed(() =>
  props.feeRules.filter((rule) => rule.operator_input && rule.applies_here),
)

/** Fees of a set amount the lease may change (the server ignores a change to a percentage). */
const OWN_FIELD = [
  'stamp_duty',
  'key_money',
  'recurring_fees',
  'registration_fee',
  'registration_fee_fixed',
  'legalization_fee',
  'renewal_fee',
]
const fixedFees = computed(() =>
  props.feeRules.filter(
    (rule) => rule.kind === 'fixed' && rule.applied && !OWN_FIELD.includes(rule.code),
  ),
)

function feeName(code: string): string {
  if (props.feeNames[code]) return props.feeNames[code]!
  const key = `leases.form.catalogFees.${code}`
  return te(key) ? t(key) : code
}
</script>

<template>
  <div class="grid gap-3">
    <div class="grid gap-1">
      <h3 class="text-sm font-medium">{{ t('leases.form.fees.recurringTitle') }}</h3>
      <p class="text-xs text-muted-foreground">{{ t('leases.form.fees.recurringHint') }}</p>
    </div>
    <div
      v-for="(field, index) in recurring.fields.value"
      :key="field.key"
      class="grid items-start gap-2 sm:grid-cols-[minmax(0,1fr)_10rem_9rem_auto_auto]"
      data-testid="lease-form-recurring-fee"
    >
      <FormField v-slot="{ componentField }" :name="`recurring_fees[${index}].name`">
        <FormItem>
          <FormLabel class="sr-only">{{ t('leases.form.fees.name') }}</FormLabel>
          <FormControl>
            <Input
              :placeholder="t('leases.form.fees.recurringPlaceholder')"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" :name="`recurring_fees[${index}].amount`">
        <FormItem>
          <FormLabel class="sr-only">{{ t('leases.form.fees.amount') }}</FormLabel>
          <InputGroup>
            <FormControl>
              <InputGroupInput inputmode="decimal" autocomplete="off" v-bind="componentField" />
            </FormControl>
            <InputGroupAddon align="inline-end">
              <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
            </InputGroupAddon>
          </InputGroup>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" :name="`recurring_fees[${index}].frequency`">
        <FormItem>
          <FormLabel class="sr-only">{{ t('leases.form.fees.frequency') }}</FormLabel>
          <Select v-bind="componentField">
            <FormControl>
              <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
            </FormControl>
            <SelectContent>
              <SelectItem v-for="f in FEE_FREQUENCIES" :key="f" :value="f">
                {{ t(`leases.feeFrequencies.${f}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </FormItem>
      </FormField>
      <FormField
        v-slot="{ value, handleChange }"
        type="checkbox"
        :name="`recurring_fees[${index}].discount`"
      >
        <FormItem class="flex h-9 flex-row items-center gap-2">
          <FormControl>
            <Checkbox :model-value="value" @update:model-value="handleChange" />
          </FormControl>
          <FormLabel class="font-normal">{{ t('leases.form.fees.discount') }}</FormLabel>
        </FormItem>
      </FormField>
      <Button
        type="button"
        variant="ghost"
        size="icon"
        :aria-label="t('leases.form.fees.remove')"
        @click="recurring.remove(index)"
      >
        <Trash2 />
      </Button>
    </div>
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="w-fit rounded-full"
      data-testid="lease-form-add-recurring"
      @click="recurring.push({ name: '', amount: '', frequency: 'monthly', discount: false })"
    >
      <Plus />
      {{ t('leases.form.fees.addRecurring') }}
    </Button>
  </div>

  <div class="grid gap-3">
    <div class="grid gap-1">
      <h3 class="text-sm font-medium">{{ t('leases.form.fees.oneTimeTitle') }}</h3>
      <p class="text-xs text-muted-foreground">{{ t('leases.form.fees.oneTimeHint') }}</p>
    </div>
    <div
      v-for="(field, index) in oneTime.fields.value"
      :key="field.key"
      class="grid items-start gap-2 sm:grid-cols-[minmax(0,1fr)_10rem_9rem_auto]"
      data-testid="lease-form-one-time-fee"
    >
      <FormField v-slot="{ componentField }" :name="`one_time_fees[${index}].name`">
        <FormItem>
          <FormLabel class="sr-only">{{ t('leases.form.fees.name') }}</FormLabel>
          <FormControl>
            <Input
              :placeholder="t('leases.form.fees.oneTimePlaceholder')"
              v-bind="componentField"
            />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" :name="`one_time_fees[${index}].amount`">
        <FormItem>
          <FormLabel class="sr-only">{{ t('leases.form.fees.amount') }}</FormLabel>
          <InputGroup>
            <FormControl>
              <InputGroupInput inputmode="decimal" autocomplete="off" v-bind="componentField" />
            </FormControl>
            <InputGroupAddon align="inline-end">
              <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
            </InputGroupAddon>
          </InputGroup>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField
        v-slot="{ value, handleChange }"
        type="checkbox"
        :name="`one_time_fees[${index}].discount`"
      >
        <FormItem class="flex h-9 flex-row items-center gap-2">
          <FormControl>
            <Checkbox :model-value="value" @update:model-value="handleChange" />
          </FormControl>
          <FormLabel class="font-normal">{{ t('leases.form.fees.discount') }}</FormLabel>
        </FormItem>
      </FormField>
      <Button
        type="button"
        variant="ghost"
        size="icon"
        :aria-label="t('leases.form.fees.remove')"
        @click="oneTime.remove(index)"
      >
        <Trash2 />
      </Button>
    </div>
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="w-fit rounded-full"
      data-testid="lease-form-add-one-time"
      @click="oneTime.push({ name: '', amount: '', discount: false })"
    >
      <Plus />
      {{ t('leases.form.fees.addOneTime') }}
    </Button>
  </div>

  <div
    v-if="perUnit.length > 0 || operatorInput.length > 0 || fixedFees.length > 0"
    class="grid gap-3"
  >
    <div class="grid gap-1">
      <h3 class="text-sm font-medium">{{ t('leases.form.fees.catalogTitle') }}</h3>
      <p class="text-xs text-muted-foreground">{{ t('leases.form.fees.catalogHint') }}</p>
    </div>
    <div class="grid items-start gap-4 sm:grid-cols-2">
      <FormField
        v-for="rule in perUnit"
        :key="`qty-${rule.code}`"
        v-slot="{ componentField }"
        :name="`fee_quantities.${rule.code}`"
      >
        <FormItem>
          <FormLabel>{{
            t('leases.form.fees.quantityOf', { name: feeName(rule.code) })
          }}</FormLabel>
          <FormControl>
            <Input
              inputmode="numeric"
              autocomplete="off"
              :placeholder="rule.quantity !== undefined ? String(rule.quantity) : undefined"
              :data-testid="`lease-form-fee-qty-${rule.code}`"
              v-bind="componentField"
            />
          </FormControl>
          <FormDescription v-if="rule.quantity !== undefined">
            {{ t('leases.form.fees.defaultQuantity', { n: rule.quantity }) }}
          </FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField
        v-for="rule in fixedFees"
        :key="`fixed-${rule.code}`"
        v-slot="{ componentField }"
        :name="`fee_amounts.${rule.code}`"
      >
        <FormItem>
          <FormLabel>{{ feeName(rule.code) }}</FormLabel>
          <InputGroup>
            <FormControl>
              <InputGroupInput
                inputmode="decimal"
                autocomplete="off"
                :data-testid="`lease-form-fee-amount-${rule.code}`"
                v-bind="componentField"
              />
            </FormControl>
            <InputGroupAddon align="inline-end">
              <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
            </InputGroupAddon>
          </InputGroup>
          <FormDescription>{{ t('leases.form.fees.fixedHint') }}</FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField
        v-for="rule in operatorInput"
        :key="`amount-${rule.code}`"
        v-slot="{ componentField }"
        :name="`fee_amounts.${rule.code}`"
      >
        <FormItem>
          <FormLabel>{{ feeName(rule.code) }}</FormLabel>
          <InputGroup>
            <FormControl>
              <InputGroupInput
                inputmode="decimal"
                autocomplete="off"
                :data-testid="`lease-form-fee-amount-${rule.code}`"
                v-bind="componentField"
              />
            </FormControl>
            <InputGroupAddon align="inline-end">
              <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
            </InputGroupAddon>
          </InputGroup>
          <FormDescription>{{ t('leases.form.fees.operatorInputHint') }}</FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>
  </div>
</template>
