<script setup lang="ts">
import { computed } from 'vue'
import { useFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { useRenterTaxNumberRule } from '../composables/useRenterTaxNumberRule'

/**
 * A new organisation renter's tax number (a private individual has none: the backend
 * ignores it). Required when the renter withholds tax from the rent and the country
 * wants the number for it (Côte d'Ivoire: the NCC); the form's rules check it.
 */
const { t } = useI18n()
const startDate = useFieldValue<string>('start_date')
const withholds = useFieldValue<boolean>('withholding')
const rule = useRenterTaxNumberRule(startDate)
const required = computed(() => !!withholds.value && rule.value.requiredToWithhold)
</script>

<template>
  <FormField v-slot="{ componentField }" name="new_renter.tax_number">
    <FormItem>
      <FormLabel>
        {{ t('leases.form.newRenter.taxNumber')
        }}<span v-if="required" class="text-destructive">*</span>
      </FormLabel>
      <FormControl>
        <Input
          autocomplete="off"
          spellcheck="false"
          :aria-required="required"
          data-testid="lease-form-renter-tax-number"
          v-bind="componentField"
        />
      </FormControl>
      <FormDescription v-if="required">
        {{ t('leases.form.newRenter.taxNumberForWithholding') }}
      </FormDescription>
      <FormMessage />
    </FormItem>
  </FormField>
</template>
