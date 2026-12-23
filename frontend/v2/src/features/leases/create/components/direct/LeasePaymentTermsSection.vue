<script setup lang="ts">
import { useI18n } from 'vue-i18n'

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
import { BILLING_BASES, PAYMENT_FREQUENCIES } from '../../../types'
import { DUE_DAYS, MAX_GRACE_DAYS } from '../../direct'

/**
 * Payment terms: how often rent is billed, in advance or in arrears, the day
 * it is due and the grace days before it is late. They start from the
 * agency's settings; a change applies to this lease only.
 */
defineProps<{
  /** The agency's grace days; null when unknown. */
  defaultGraceDays: number | null
}>()

const { t } = useI18n()
</script>

<template>
  <FormSection :title="t('leases.form.sections.paymentTerms')">
    <div class="grid items-start gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <FormField v-slot="{ componentField }" name="frequency">
        <FormItem>
          <FormLabel>{{ t('leases.form.frequency') }}</FormLabel>
          <Select v-bind="componentField">
            <FormControl>
              <SelectTrigger class="w-full" data-testid="lease-form-frequency">
                <SelectValue />
              </SelectTrigger>
            </FormControl>
            <SelectContent position="popper">
              <SelectItem v-for="f in PAYMENT_FREQUENCIES" :key="f" :value="f">
                {{ t(`leases.frequencies.${f}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </FormItem>
      </FormField>

      <FormField v-slot="{ componentField }" name="basis">
        <FormItem>
          <FormLabel>{{ t('leases.form.basis') }}</FormLabel>
          <Select v-bind="componentField">
            <FormControl>
              <SelectTrigger class="w-full" data-testid="lease-form-basis">
                <SelectValue />
              </SelectTrigger>
            </FormControl>
            <SelectContent position="popper">
              <SelectItem v-for="b in BILLING_BASES" :key="b" :value="b">
                {{ t(`leases.form.bases.${b}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </FormItem>
      </FormField>

      <FormField v-slot="{ componentField }" name="due_day">
        <FormItem>
          <FormLabel>{{ t('leases.form.dueDay') }}</FormLabel>
          <Select v-bind="componentField">
            <FormControl>
              <SelectTrigger class="w-full" data-testid="lease-form-due-day">
                <SelectValue />
              </SelectTrigger>
            </FormControl>
            <SelectContent position="popper" class="max-h-64">
              <SelectItem v-for="d in DUE_DAYS" :key="d" :value="d">{{ d }}</SelectItem>
            </SelectContent>
          </Select>
          <FormMessage />
        </FormItem>
      </FormField>

      <FormField v-slot="{ componentField }" name="grace_days">
        <FormItem>
          <FormLabel>{{ t('leases.form.grace') }}</FormLabel>
          <InputGroup>
            <FormControl>
              <InputGroupInput
                inputmode="numeric"
                autocomplete="off"
                :max="MAX_GRACE_DAYS"
                data-testid="lease-form-grace"
                v-bind="componentField"
              />
            </FormControl>
            <InputGroupAddon align="inline-end">
              <InputGroupText>{{ t('leases.form.daysUnit') }}</InputGroupText>
            </InputGroupAddon>
          </InputGroup>
          <FormDescription v-if="defaultGraceDays != null">
            {{ t('leases.form.agencyDefaultDays', { n: defaultGraceDays }) }}
          </FormDescription>
          <FormMessage />
        </FormItem>
      </FormField>
    </div>
  </FormSection>
</template>
