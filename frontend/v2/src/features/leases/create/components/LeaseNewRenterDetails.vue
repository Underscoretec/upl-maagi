<script setup lang="ts">
import { computed } from 'vue'
import { useFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { agencyFigures, useCurrentAgency } from '@/features/agency/useAgencyCurrency'
import RenterAddressFields from '@/features/renters/components/RenterAddressFields.vue'
import { useUiSchema } from '@/features/renters/composables/useCountryForms'
import { asksPostalAddress, optionLabel, visibleOptions } from '@/features/renters/countryForms'
import { isPersonType } from '@/features/renters/types'
import { ID_KINDS, TITLES } from '../options'

/**
 * A new renter's optional details: title, identity, an organisation's registration
 * and legal form, and the postal address where the agency's country asks it.
 */
const { t, locale } = useI18n()
const kind = useFieldValue<string>('new_renter.renter_type')
const agency = useCurrentAgency()
const business = useUiSchema('business_registration')
const postal = useUiSchema('postal_address')
const legalForms = computed(() => visibleOptions(business.data.value, 'legal_form'))
const asksAddress = computed(() =>
  asksPostalAddress(postal.data.value, isPersonType(kind.value ?? '')),
)
</script>

<template>
  <div class="grid items-start gap-4 sm:grid-cols-2">
    <FormField v-slot="{ componentField }" name="new_renter.salutation">
      <FormItem>
        <FormLabel>{{ t('leases.form.newRenter.title') }}</FormLabel>
        <Select v-bind="componentField">
          <FormControl>
            <SelectTrigger class="w-full">
              <SelectValue :placeholder="t('leases.form.newRenter.none')" />
            </SelectTrigger>
          </FormControl>
          <SelectContent>
            <SelectItem v-for="value in TITLES" :key="value" :value="value">
              {{ t(`leases.form.newRenter.titles.${value}`) }}
            </SelectItem>
          </SelectContent>
        </Select>
      </FormItem>
    </FormField>
    <template v-if="!isPersonType(kind)">
      <FormField v-slot="{ componentField }" name="new_renter.registration_number">
        <FormItem>
          <FormLabel>{{ t('leases.form.newRenter.registration') }}</FormLabel>
          <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-if="legalForms.length" v-slot="{ componentField }" name="new_renter.legal_form">
        <FormItem>
          <FormLabel>{{ t('leases.form.newRenter.legalForm') }}</FormLabel>
          <Select v-bind="componentField">
            <FormControl>
              <SelectTrigger class="w-full" data-testid="lease-form-renter-legal-form">
                <SelectValue :placeholder="t('leases.form.newRenter.none')" />
              </SelectTrigger>
            </FormControl>
            <SelectContent>
              <SelectItem v-for="option in legalForms" :key="option.value" :value="option.value">
                {{ optionLabel(option.value, locale, option) }}
              </SelectItem>
            </SelectContent>
          </Select>
          <FormMessage />
        </FormItem>
      </FormField>
      <FormField v-slot="{ componentField }" name="new_renter.contact_person_name">
        <FormItem>
          <FormLabel>{{ t('leases.form.newRenter.contact') }}</FormLabel>
          <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
          <FormMessage />
        </FormItem>
      </FormField>
    </template>
    <FormField v-slot="{ componentField }" name="new_renter.id_type">
      <FormItem>
        <FormLabel>{{ t('leases.form.newRenter.idType') }}</FormLabel>
        <Select v-bind="componentField">
          <FormControl>
            <SelectTrigger class="w-full">
              <SelectValue :placeholder="t('leases.form.newRenter.none')" />
            </SelectTrigger>
          </FormControl>
          <SelectContent>
            <SelectItem v-for="value in ID_KINDS" :key="value" :value="value">
              {{ t(`leases.form.newRenter.idTypes.${value}`) }}
            </SelectItem>
          </SelectContent>
        </Select>
      </FormItem>
    </FormField>
    <FormField v-slot="{ componentField }" name="new_renter.id_number">
      <FormItem>
        <FormLabel>{{ t('leases.form.newRenter.idNumber') }}</FormLabel>
        <FormControl><Input autocomplete="off" v-bind="componentField" /></FormControl>
        <FormMessage />
      </FormItem>
    </FormField>
  </div>
  <fieldset v-if="asksAddress" class="grid gap-3" data-testid="lease-form-renter-address">
    <legend class="mb-3 text-sm font-medium">{{ t('leases.form.newRenter.address') }}</legend>
    <RenterAddressFields
      :country="agencyFigures(agency.data.value).country"
      prefix="new_renter.address_"
    />
  </fieldset>
</template>
