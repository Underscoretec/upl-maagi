<script setup lang="ts">
import DatePicker from '@/components/DatePicker.vue'
import { computed, watch } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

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
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { getWithholdingRule, leaseKeys } from '../../api'
import { leaseEnumLabel } from '../../display'
import { PAYMENT_FREQUENCIES } from '../../types'

/**
 * New Lease's optional terms: billing schedule, commission, special conditions
 * and, where the country has the rule, rent withholding.
 */
const props = defineProps<{
  currency: string
  noWithholding?: boolean
  /** An existing lease: the commission is changed on its own card. */
  noCommission?: boolean
  /** Saved terms: the server doesn't say which commission they hold. */
  commissionKept?: boolean
}>()

const { t, te } = useI18n()

const startDate = useFieldValue<string>('start_date')
const withholds = useFieldValue<boolean>('withholding')
const commissionType = useFieldValue<string>('commission_type')
const setWithholding = useSetFieldValue<boolean>('withholding')

const rule = useQuery({
  queryKey: computed(() => [...leaseKeys.all, 'withholding-rule', startDate.value] as const),
  queryFn: ({ signal }) => getWithholdingRule(startDate.value!, signal),
  enabled: computed(() => !props.noWithholding && !!startDate.value),
})
const canWithhold = computed(
  () => !props.noWithholding && !!startDate.value && rule.data.value?.available === true,
)
// A date without the rule must not carry an earlier tick.
watch(canWithhold, (can) => {
  if (!can) setWithholding(false)
})
</script>

<template>
  <FormSection
    :title="t('leases.form.extra.title')"
    :description="t('leases.form.extra.description')"
  >
    <div class="grid items-start gap-4 sm:grid-cols-2" data-testid="lease-form-extra">
      <FormField v-slot="{ componentField }" name="payment_frequency">
        <FormItem>
          <FormLabel>{{ t('leases.form.extra.frequency') }}</FormLabel>
          <Select v-bind="componentField">
            <FormControl>
              <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
            </FormControl>
            <SelectContent>
              <SelectItem value="default">{{ t('leases.form.extra.default') }}</SelectItem>
              <SelectItem v-for="f in PAYMENT_FREQUENCIES" :key="f" :value="f">
                {{ leaseEnumLabel(t, te, 'frequencies', f) }}
              </SelectItem>
            </SelectContent>
          </Select>
          <FormDescription>{{ t('leases.form.hints.frequency') }}</FormDescription>
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="billing_basis">
        <FormItem>
          <FormLabel>{{ t('leases.form.extra.basis') }}</FormLabel>
          <Select v-bind="componentField">
            <FormControl>
              <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
            </FormControl>
            <SelectContent>
              <SelectItem value="default">{{ t('leases.form.extra.default') }}</SelectItem>
              <SelectItem value="advance">{{ t('leases.form.extra.bases.advance') }}</SelectItem>
              <SelectItem value="arrears">{{ t('leases.form.extra.bases.arrears') }}</SelectItem>
            </SelectContent>
          </Select>
          <FormDescription>{{ t('leases.form.hints.basis') }}</FormDescription>
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="due_day">
        <FormItem>
          <FormLabel>{{ t('leases.form.extra.dueDay') }}</FormLabel>
          <FormControl>
            <Input
              inputmode="numeric"
              autocomplete="off"
              :placeholder="t('leases.form.extra.default')"
              data-testid="lease-form-due-day"
              v-bind="componentField"
            />
          </FormControl>
          <FormDescription>{{ t('leases.form.hints.dueDay') }}</FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="grace_days">
        <FormItem>
          <FormLabel>{{ t('leases.form.extra.grace') }}</FormLabel>
          <FormControl>
            <Input
              inputmode="numeric"
              autocomplete="off"
              :placeholder="t('leases.form.extra.default')"
              v-bind="componentField"
            />
          </FormControl>
          <FormDescription>{{ t('leases.form.hints.grace') }}</FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-if="!noCommission" v-slot="{ componentField }" name="commission_type">
        <FormItem>
          <FormLabel>{{ t('leases.form.extra.commission') }}</FormLabel>
          <Select v-bind="componentField">
            <FormControl>
              <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
            </FormControl>
            <SelectContent>
              <SelectItem value="default">{{ t('leases.form.extra.default') }}</SelectItem>
              <SelectItem value="percent">
                {{ t('leases.form.extra.commissionTypes.percent') }}
              </SelectItem>
              <SelectItem value="fixed">
                {{ t('leases.form.extra.commissionTypes.fixed') }}
              </SelectItem>
            </SelectContent>
          </Select>
          <FormDescription v-if="commissionKept">
            {{ t('leases.form.extra.commissionKept') }}
          </FormDescription>
        </FormItem>
      </FormField>
      <FormField
        v-if="commissionType && commissionType !== 'default'"
        v-slot="{ componentField }"
        name="commission_value"
      >
        <FormItem>
          <FormLabel>
            {{ t('leases.form.extra.commissionValue') }}
            ({{ commissionType === 'percent' ? '%' : currency }})
          </FormLabel>
          <FormControl>
            <Input inputmode="decimal" autocomplete="off" v-bind="componentField" />
          </FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>

    <FormField v-slot="{ componentField }" name="special_conditions">
      <FormItem>
        <FormLabel>{{ t('leases.form.extra.conditions') }}</FormLabel>
        <FormControl>
          <Textarea rows="3" data-testid="lease-form-conditions" v-bind="componentField" />
        </FormControl>
        <FormDescription>{{ t('leases.form.extra.conditionsHint') }}</FormDescription>
        <FormMessage />
      </FormItem>
    </FormField>

    <FormField
      v-if="canWithhold"
      v-slot="{ value, handleChange }"
      type="checkbox"
      name="withholding"
    >
      <FormItem class="flex flex-row items-start gap-3">
        <FormControl>
          <Checkbox :model-value="value" @update:model-value="handleChange" />
        </FormControl>
        <FormLabel class="font-normal">{{ t('leases.form.extra.withholding') }}</FormLabel>
      </FormItem>
    </FormField>
    <FormField v-if="withholds" v-slot="{ componentField }" name="withholding_from">
      <FormItem>
        <FormLabel>{{ t('leases.form.extra.withholdingFrom') }}</FormLabel>
        <FormControl><DatePicker v-bind="componentField" /></FormControl>
        <p class="text-sm text-muted-foreground">
          {{ t('leases.form.extra.withholdingFromHint') }}
        </p>
        <FormMessage />
      </FormItem>
    </FormField>
  </FormSection>
</template>
