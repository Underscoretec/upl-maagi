<script setup lang="ts">
import { computed, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
import FormSection from '@/components/FormSection.vue'
import { Checkbox } from '@/components/ui/checkbox'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { formatDate } from '@/lib/format'
import { getWithholdingRule, leaseKeys } from '../../../api'
import { LEASE_TYPES, type LeaseType } from '../../../types'
import { DURATIONS, resolvedEndDate, withholdingAllowed, type Duration } from '../../direct'
import { addDays } from '../../schema'

/**
 * Lease type & terms: residential or commercial, the effective date, how long
 * (1, 2, 3 years or an end date), and whether the renter withholds the
 * owner's tax from the rent (when the country's rule lets this renter).
 */
const props = defineProps<{
  /** The renter's type (individual, company…), for the withholding rule. */
  renterType?: string
}>()

const { t, locale } = useI18n()
const leaseType = useFieldValue<LeaseType>('lease_type')
const startDate = useFieldValue<string>('start_date')
const duration = useFieldValue<Duration>('duration')
const endDate = useFieldValue<string>('end_date')
const withholds = useFieldValue<boolean>('withholds')
const setWithholds = useSetFieldValue<boolean>('withholds')

const end = computed(() =>
  resolvedEndDate({
    start_date: startDate.value ?? '',
    duration: duration.value ?? '12',
    end_date: endDate.value ?? '',
  }),
)
const endLabel = computed(() =>
  end.value ? formatDate(`${end.value}T00:00:00Z`, locale.value) : null,
)

// --- the renter withholding the owner's tax (country rule of the start's year) -------
const ruleYear = computed(() => (startDate.value || new Date().toISOString()).slice(0, 4))
const rule = useQuery({
  queryKey: computed(() => leaseKeys.withholdingRule(ruleYear.value)),
  queryFn: ({ signal }) => getWithholdingRule(`${ruleYear.value}-01-01`, signal),
  staleTime: Infinity,
})
// GET /leases/withholding-rule answers { available, rule }.
const ruleOf = computed(() => (rule.data.value?.available ? (rule.data.value.rule ?? null) : null))
const allowed = computed(() =>
  withholdingAllowed(ruleOf.value, props.renterType, leaseType.value ?? 'residential'),
)
// A renter or lease type the rule refuses turns it off, so nothing is sent.
watch(allowed, (ok) => {
  if (!ok && withholds.value) setWithholds(false)
})
const rates = computed(() => {
  const bps = (ruleOf.value?.rates ?? []).map((r) => r.rate_bps)
  if (bps.length === 0) return null
  const pct = (n: number) =>
    new Intl.NumberFormat(locale.value, { style: 'percent', maximumFractionDigits: 2 }).format(
      n / 10_000,
    )
  const low = Math.min(...bps)
  const high = Math.max(...bps)
  return low === high
    ? t('leases.form.withholding.rateOne', { rate: pct(low) })
    : t('leases.form.withholding.rateByOwner', { low: pct(low), high: pct(high) })
})
</script>

<template>
  <FormSection :title="t('leases.form.sections.typeTerms')">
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
      </FormItem>
    </FormField>

    <div class="grid items-start gap-4 sm:grid-cols-2">
      <FormField v-slot="{ componentField }" name="start_date">
        <FormItem>
          <FormLabel>
            {{ t('leases.form.effectiveDate') }}<span class="text-destructive">*</span>
          </FormLabel>
          <FormControl>
            <DatePicker aria-required="true" data-testid="lease-form-start" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>

      <FormField v-slot="{ componentField }" name="duration">
        <FormItem>
          <FormLabel>{{ t('leases.form.duration') }}</FormLabel>
          <FormControl>
            <ToggleGroup
              type="single"
              variant="outline"
              class="w-full"
              data-testid="lease-form-duration"
              :model-value="componentField.modelValue"
              @update:model-value="(v) => v && componentField['onUpdate:modelValue']?.(v)"
            >
              <ToggleGroupItem
                v-for="d in DURATIONS"
                :key="d"
                :value="d"
                class="flex-1"
                :data-testid="`lease-form-duration-${d}`"
              >
                {{ d === 'custom' ? t('leases.form.durationCustom') : t('leases.form.years', Number(d) / 12) }}
              </ToggleGroupItem>
            </ToggleGroup>
          </FormControl>
          <FormDescription v-if="duration !== 'custom' && endLabel" data-testid="lease-form-ends">
            {{ t('leases.form.endsOn', { date: endLabel }) }}
          </FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>

    <FormField v-if="duration === 'custom'" v-slot="{ componentField }" name="end_date">
      <FormItem class="sm:max-w-[calc(50%-0.5rem)]">
        <FormLabel>{{ t('leases.form.endDate') }}<span class="text-destructive">*</span></FormLabel>
        <FormControl>
          <DatePicker
            aria-required="true"
            :min="startDate ? addDays(startDate, 1) : undefined"
            data-testid="lease-form-end"
            v-bind="componentField"
          />
        </FormControl>
        <FormDescription>{{ t('leases.form.customEndHint') }}</FormDescription>
        <FormMessage />
      </FormItem>
    </FormField>

    <div v-if="allowed" class="grid gap-3 rounded-lg border p-3" data-testid="lease-form-withholding">
      <FormField v-slot="{ value, handleChange }" type="checkbox" name="withholds">
        <FormItem class="flex flex-row items-start gap-3">
          <FormControl>
            <Checkbox
              id="lease-withholds"
              :model-value="value"
              data-testid="lease-form-withholds"
              @update:model-value="handleChange"
            />
          </FormControl>
          <div class="grid gap-1">
            <Label for="lease-withholds">{{ t('leases.form.withholding.switch') }}</Label>
            <FormDescription v-if="rates">{{ rates }}</FormDescription>
          </div>
        </FormItem>
      </FormField>
      <FormField v-if="withholds" v-slot="{ componentField }" name="withholding_from">
        <FormItem class="sm:max-w-xs">
          <FormLabel>{{ t('leases.form.withholding.from') }}</FormLabel>
          <FormControl>
            <DatePicker
              :min="startDate || undefined"
              data-testid="lease-form-withholding-from"
              v-bind="componentField"
            />
          </FormControl>
          <FormDescription>{{ t('leases.form.withholding.fromHint') }}</FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>
  </FormSection>
</template>
