<script setup lang="ts">
import { computed, watch } from 'vue'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import CurrencyText from '@/components/CurrencyText.vue'
import DatePicker from '@/components/DatePicker.vue'
import FormSection from '@/components/FormSection.vue'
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
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { todayUtc } from '@/features/engagements/display'
import { formatMoney } from '@/lib/format'
import { LEASE_TYPES, NEW_LEASE_CUSTODIES, type ApiFirstInvoiceFeeRule } from '../../types'
import {
  defaultEndDate,
  LEGALISATION_RENT_CAP,
  leaseDateLimits,
  MAX_MONTHS,
  termMonths,
  toMinor,
  type FirstPaymentDefaults,
} from '../schema'
import LeaseFeesField from './LeaseFeesField.vue'

/**
 * The lease's terms, in the parent's lease form: when it runs and its type,
 * the rent, deposit and advance, and the fees. Shared by New Lease and a
 * prospect's proforma.
 */
const props = defineProps<{
  currency: string
  defaults: FirstPaymentDefaults
  feeRules: ApiFirstInvoiceFeeRule[]
  feeNames: Record<string, string>
  /** The parts to show, for a form in steps; the others stay mounted. */
  show?: ('term' | 'rent' | 'fees')[]
}>()

const { t, locale } = useI18n()
const today = todayUtc()

const startDate = useFieldValue<string>('start_date')
const endDate = useFieldValue<string>('end_date')
const monthlyRent = useFieldValue<string>('monthly_rent')
const depositMonths = useFieldValue<string>('deposit_months')
const setEndDate = useSetFieldValue<string>('end_date')
const leaseType = useFieldValue<string>('lease_type')
const choice = useFieldValue<string>('composition_choice')
const setChoice = useSetFieldValue<string>('composition_choice')

/** The usual terms, so the end date need not be worked out. */
const DURATIONS = [12, 24, 36]

/** Only where the agency's rules know the two ways. */
const hasFormality = computed(
  () =>
    leaseType.value === 'residential' &&
    props.feeRules.some((rule) => rule.code === 'legalization_fee'),
)
const canLegalise = computed(() => {
  const rent = Number((monthlyRent.value ?? '').replace(/\s/g, '').replace(',', '.'))
  return !(rent >= LEGALISATION_RENT_CAP)
})
watch(canLegalise, (can) => {
  if (!can && choice.value === 'legalisation') setChoice('enregistrement')
})

// A lease usually runs a year: suggest its last day once the first is picked.
watch(startDate, (start) => {
  if (start && !endDate.value) setEndDate(defaultEndDate(start))
})

/** What the date pickers offer: the same limits the form checks. */
const dateLimits = computed(() => leaseDateLimits(today, startDate.value))

const term = computed(() =>
  startDate.value && endDate.value && endDate.value > startDate.value
    ? termMonths(startDate.value, endDate.value)
    : null,
)

/** What the deposit comes to, shown under the months. */
const depositAmount = computed(() => {
  const rent = toMinor(monthlyRent.value ?? '', props.currency)
  const months = Number(depositMonths.value)
  if (!Number.isFinite(rent) || rent <= 0 || !Number.isInteger(months)) return null
  return formatMoney({ amount: rent * months, currency: props.currency }, locale.value)
})
const hasDeposit = computed(() => Number(depositMonths.value) > 0)
</script>

<template>
  <FormSection v-show="!show || show.includes('term')" :title="t('leases.form.sections.term')">
    <div class="grid items-start gap-4 sm:grid-cols-2">
      <FormField v-slot="{ componentField }" name="start_date">
        <FormItem>
          <FormLabel>
            {{ t('leases.form.startDate') }}<span class="text-destructive">*</span>
          </FormLabel>
          <FormControl>
            <DatePicker
              aria-required="true"
              :min="dateLimits.earliestStart"
              data-testid="lease-form-start"
              v-bind="componentField"
            />
          </FormControl>
          <FormDescription>{{ t('leases.form.hints.startDate') }}</FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="end_date">
        <FormItem>
          <FormLabel>
            {{ t('leases.form.endDate') }}<span class="text-destructive">*</span>
          </FormLabel>
          <FormControl>
            <DatePicker
              aria-required="true"
              :min="dateLimits.earliestEnd"
              data-testid="lease-form-end"
              v-bind="componentField"
            />
          </FormControl>
          <FormDescription v-if="term" data-testid="lease-form-term">
            {{ t('leases.form.term', term) }}
          </FormDescription>
          <FormDescription v-else>{{ t('leases.form.endHint') }}</FormDescription>
          <div v-if="startDate" class="flex flex-wrap gap-2">
            <Button
              v-for="months in DURATIONS"
              :key="months"
              type="button"
              size="sm"
              :variant="endDate === defaultEndDate(startDate, months) ? 'default' : 'outline'"
              :aria-pressed="endDate === defaultEndDate(startDate, months)"
              :data-testid="`lease-form-duration-${months}`"
              @click="setEndDate(defaultEndDate(startDate, months))"
            >
              {{ t('leases.form.duration', { n: months }) }}
            </Button>
          </div>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>

    <div class="grid items-start gap-4 sm:grid-cols-2">
      <FormField v-slot="{ componentField }" name="lease_type">
        <FormItem>
          <FormLabel>{{ t('leases.form.leaseType') }}</FormLabel>
          <FormControl>
            <RadioGroup
              v-bind="componentField"
              class="flex flex-wrap gap-4"
              data-testid="lease-form-type"
            >
              <Label
                v-for="type in LEASE_TYPES"
                :key="type"
                class="flex cursor-pointer items-center gap-2 font-normal"
              >
                <RadioGroupItem :value="type" :data-testid="`lease-form-type-${type}`" />
                {{ t(`leases.form.leaseTypes.${type}`) }}
              </Label>
            </RadioGroup>
          </FormControl>
          <FormDescription>{{ t('leases.form.leaseTypeHint') }}</FormDescription>
        </FormItem>
      </FormField>

      <FormField v-if="hasFormality" v-slot="{ componentField }" name="composition_choice">
        <FormItem>
          <FormLabel>{{ t('leases.form.formality.label') }}</FormLabel>
          <FormControl>
            <RadioGroup
              v-bind="componentField"
              class="flex flex-wrap gap-4"
              data-testid="lease-form-formality"
            >
              <Label class="flex cursor-pointer items-center gap-2 font-normal">
                <RadioGroupItem value="enregistrement" />
                {{ t('leases.form.formality.enregistrement') }}
              </Label>
              <Label class="flex cursor-pointer items-center gap-2 font-normal">
                <RadioGroupItem
                  value="legalisation"
                  :disabled="!canLegalise"
                  data-testid="lease-form-formality-legalisation"
                />
                {{ t('leases.form.formality.legalisation') }}
              </Label>
            </RadioGroup>
          </FormControl>
          <FormDescription v-if="!canLegalise">
            {{ t('leases.form.formality.unavailable') }}
          </FormDescription>
        </FormItem>
      </FormField>
    </div>
  </FormSection>

  <FormSection
    v-show="!show || show.includes('rent')"
    :title="t('leases.form.sections.rent')"
    :description="t('leases.form.rentDescription')"
  >
    <div class="grid items-start gap-4 sm:grid-cols-2">
      <FormField v-slot="{ componentField }" name="monthly_rent">
        <FormItem>
          <FormLabel>
            {{ t('leases.form.monthlyRent') }}<span class="text-destructive">*</span>
          </FormLabel>
          <InputGroup>
            <FormControl>
              <InputGroupInput
                inputmode="decimal"
                autocomplete="off"
                aria-required="true"
                data-testid="lease-form-rent"
                v-bind="componentField"
              />
            </FormControl>
            <InputGroupAddon align="inline-end">
              <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
            </InputGroupAddon>
          </InputGroup>
          <FormDescription>{{ t('leases.form.hints.rent') }}</FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>

      <FormField v-slot="{ componentField }" name="monthly_charges">
        <FormItem>
          <FormLabel>{{ t('leases.form.charges.label') }}</FormLabel>
          <InputGroup>
            <FormControl>
              <InputGroupInput
                inputmode="decimal"
                autocomplete="off"
                data-testid="lease-form-charges"
                v-bind="componentField"
              />
            </FormControl>
            <InputGroupAddon align="inline-end">
              <InputGroupText><CurrencyText :currency="currency" /></InputGroupText>
            </InputGroupAddon>
          </InputGroup>
          <FormDescription>{{ t('leases.form.charges.hint') }}</FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>

    <div class="grid items-start gap-4 sm:grid-cols-2">
      <FormField v-slot="{ componentField }" name="deposit_months">
        <FormItem>
          <FormLabel>{{ t('leases.form.depositMonths') }}</FormLabel>
          <InputGroup>
            <FormControl>
              <InputGroupInput
                inputmode="numeric"
                autocomplete="off"
                :max="MAX_MONTHS"
                data-testid="lease-form-deposit-months"
                v-bind="componentField"
              />
            </FormControl>
            <InputGroupAddon align="inline-end">
              <InputGroupText>{{ t('leases.form.monthsUnit') }}</InputGroupText>
            </InputGroupAddon>
          </InputGroup>
          <FormDescription data-testid="lease-form-deposit-amount">
            {{
              depositAmount
                ? t('leases.form.depositAmount', { amount: depositAmount })
                : t('leases.form.agencyDefault', { n: defaults.depositMonths })
            }}
          </FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="prepaid_months">
        <FormItem>
          <FormLabel>{{ t('leases.form.prepaidMonths') }}</FormLabel>
          <InputGroup>
            <FormControl>
              <InputGroupInput
                inputmode="numeric"
                autocomplete="off"
                data-testid="lease-form-prepaid-months"
                v-bind="componentField"
              />
            </FormControl>
            <InputGroupAddon align="inline-end">
              <InputGroupText>{{ t('leases.form.monthsUnit') }}</InputGroupText>
            </InputGroupAddon>
          </InputGroup>
          <FormDescription>
            {{ t('leases.form.agencyDefault', { n: defaults.prepaidMonths }) }}
          </FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>

    <FormField v-if="hasDeposit" v-slot="{ componentField }" name="deposit_custody">
      <FormItem>
        <FormLabel>{{ t('leases.form.custody') }}</FormLabel>
        <FormControl>
          <RadioGroup
            v-bind="componentField"
            class="flex flex-wrap gap-4"
            data-testid="lease-form-custody"
          >
            <Label class="flex cursor-pointer items-center gap-2 font-normal">
              <RadioGroupItem value="default" data-testid="lease-form-custody-default" />
              {{ t('leases.form.custodyDefault') }}
            </Label>
            <Label
              v-for="custody in NEW_LEASE_CUSTODIES"
              :key="custody"
              class="flex cursor-pointer items-center gap-2 font-normal"
            >
              <RadioGroupItem :value="custody" :data-testid="`lease-form-custody-${custody}`" />
              {{ t(`leases.custody.${custody}`) }}
            </Label>
          </RadioGroup>
        </FormControl>
        <FormDescription>{{ t('leases.form.hints.custody') }}</FormDescription>
      </FormItem>
    </FormField>
  </FormSection>

  <FormSection v-show="!show || show.includes('fees')" :title="t('leases.form.sections.fees')">
    <LeaseFeesField :currency="currency" :fee-rules="feeRules" :fee-names="feeNames" />
  </FormSection>
</template>
