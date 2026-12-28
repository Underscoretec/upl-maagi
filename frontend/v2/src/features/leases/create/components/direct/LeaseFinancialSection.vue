<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import CurrencyText from '@/components/CurrencyText.vue'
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { formatMoney } from '@/lib/format'
import { DEPOSIT_CUSTODIES } from '../../../types'
import { MAX_DEPOSIT_MONTHS, type DefaultCommission } from '../../direct'
import { isAmount, isWhole, toMinor } from '../../schema'

/**
 * Financial terms: the rent, the deposit in months of rent and who holds it,
 * and the agency's commission. The commission starts from the one billing
 * would apply (`defaultCommission`); a different one is saved for this lease.
 */
const props = defineProps<{
  currency: string
  defaultDepositMonths: number
  defaultCustody: 'held_by_agency' | 'held_by_owner'
  /** undefined while it loads; null when the property has none. */
  defaultCommission: DefaultCommission | null | undefined
}>()

const { t, locale } = useI18n()
const rent = useFieldValue<string>('monthly_rent')
const depositMonths = useFieldValue<string>('deposit_months')
const commissionType = useFieldValue<'percent' | 'fixed'>('commission_type')
const commissionValue = useFieldValue<string>('commission_value')
const setCustody = useSetFieldValue<string>('deposit_custody')
const setCommissionType = useSetFieldValue<'percent' | 'fixed'>('commission_type')
const setCommissionValue = useSetFieldValue<string>('commission_value')

const depositTotal = computed(() => {
  if (!isAmount(rent.value ?? '', props.currency) || !isWhole(depositMonths.value ?? ''))
    return null
  const amount = toMinor(rent.value, props.currency) * Number(depositMonths.value)
  return formatMoney({ amount, currency: props.currency }, locale.value)
})

// No deposit: nobody holds one. A deposit again: the agency's holder (unless one was picked).
const custodyTouched = ref(false)
watch(depositMonths, (months) => {
  if (custodyTouched.value || !isWhole(months ?? '')) return
  setCustody(Number(months) > 0 ? props.defaultCustody : 'no_deposit_required')
})

// The default commission fills the field until it is edited.
const commissionTouched = ref(false)
watch(
  () => props.defaultCommission,
  (def) => {
    if (commissionTouched.value) return
    if (def && def.type !== 'tiered') {
      setCommissionType(def.type)
      setCommissionValue(def.value)
    } else {
      setCommissionValue('')
    }
  },
  { immediate: true },
)

const commissionHint = computed(() => {
  const def = props.defaultCommission
  if (def === undefined) return null
  if (def === null) return t('leases.form.commission.unset')
  if (def.type === 'tiered') return t('leases.form.commission.tiered')
  return t('leases.form.commission.hint')
})
const commissionDiffers = computed(() => {
  const def = props.defaultCommission
  if (!def || def.type === 'tiered' || !commissionValue.value) return false
  return def.type !== commissionType.value || def.value !== commissionValue.value.trim()
})
</script>

<template>
  <FormSection :title="t('leases.form.sections.financialTerms')">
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
          <FormMessage />
        </FormItem>
      </FormField>

      <FormField v-slot="{ componentField }" name="deposit_months">
        <FormItem>
          <FormLabel>{{ t('leases.form.deposit') }}</FormLabel>
          <InputGroup>
            <FormControl>
              <InputGroupInput
                inputmode="numeric"
                autocomplete="off"
                :max="MAX_DEPOSIT_MONTHS"
                data-testid="lease-form-deposit-months"
                v-bind="componentField"
              />
            </FormControl>
            <InputGroupAddon align="inline-end">
              <InputGroupText>{{ t('leases.form.monthsUnit') }}</InputGroupText>
            </InputGroupAddon>
          </InputGroup>
          <FormDescription data-testid="lease-form-deposit-total">
            <template v-if="depositTotal">
              {{ t('leases.form.depositAmount', { amount: depositTotal }) }} ·
            </template>
            {{
              defaultDepositMonths > 0
                ? t('leases.form.agencyDefault', { n: defaultDepositMonths })
                : t('leases.form.agencyNoDeposit')
            }}
          </FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>

      <FormField v-slot="{ componentField }" name="deposit_custody">
        <FormItem>
          <FormLabel>{{ t('leases.form.custody') }}</FormLabel>
          <Select v-bind="componentField" @update:model-value="custodyTouched = true">
            <FormControl>
              <SelectTrigger class="w-full" data-testid="lease-form-custody">
                <SelectValue />
              </SelectTrigger>
            </FormControl>
            <SelectContent position="popper">
              <SelectItem v-for="c in DEPOSIT_CUSTODIES" :key="c" :value="c">
                {{ t(`leases.custody.${c}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </FormItem>
      </FormField>

      <div class="grid gap-2">
        <FormField v-slot="{ componentField }" name="commission_value">
          <FormItem>
            <FormLabel>{{ t('leases.form.commission.label') }}</FormLabel>
            <div class="flex gap-2">
              <ToggleGroup
                type="single"
                variant="outline"
                :aria-label="t('leases.form.commission.type')"
                data-testid="lease-form-commission-type"
                :model-value="commissionType"
                @update:model-value="
                  (v) => {
                    if (!v) return
                    commissionTouched = true
                    setCommissionType(v as 'percent' | 'fixed')
                  }
                "
              >
                <ToggleGroupItem value="percent" :aria-label="t('leases.form.commission.percent')">
                  %
                </ToggleGroupItem>
                <ToggleGroupItem value="fixed" :aria-label="t('leases.form.commission.fixed')">
                  {{ currency }}
                </ToggleGroupItem>
              </ToggleGroup>
              <FormControl>
                <InputGroup>
                  <InputGroupInput
                    inputmode="decimal"
                    autocomplete="off"
                    :placeholder="t('leases.form.commission.notSet')"
                    data-testid="lease-form-commission"
                    v-bind="componentField"
                    @input="commissionTouched = true"
                  />
                  <InputGroupAddon align="inline-end">
                    <InputGroupText>
                      {{
                        commissionType === 'percent'
                          ? t('leases.form.commission.ofRent')
                          : t('leases.form.commission.perMonth')
                      }}
                    </InputGroupText>
                  </InputGroupAddon>
                </InputGroup>
              </FormControl>
            </div>
            <FormDescription v-if="commissionHint" data-testid="lease-form-commission-hint">
              {{ commissionHint }}
            </FormDescription>
            <p
              v-if="commissionDiffers"
              class="text-xs text-warning"
              data-testid="lease-form-commission-differs"
            >
              {{ t('leases.form.commission.differs') }}
            </p>
            <FormMessage />
          </FormItem>
        </FormField>
      </div>
    </div>
  </FormSection>
</template>
