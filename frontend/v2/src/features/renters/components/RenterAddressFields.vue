<script setup lang="ts">
import { computed } from 'vue'
import { useFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { countryName, sortedCountries } from '@/lib/countries'
import RenterFormField from './RenterFormField.vue'

/** The postal address. No country chosen means the agency's own. */
const props = defineProps<{ country: string }>()

const { t, locale } = useI18n()
const chosen = useFieldValue<string>('address_country')
const abroad = computed(() => !!chosen.value && chosen.value !== props.country)
const countries = computed(() =>
  sortedCountries(locale.value).map((c) => ({
    value: c.iso2,
    label: countryName(c, locale.value),
  })),
)
const label = (name: string) => t(`renters.edit.addressFields.${name}`)
</script>

<template>
  <div class="grid gap-4 sm:grid-cols-2">
    <RenterFormField name="address_line1" :label="label('line1')" class="sm:col-span-2" />
    <RenterFormField name="address_line2" :label="label('line2')" class="sm:col-span-2" />
    <RenterFormField name="address_locality" :label="label('locality')" />
    <RenterFormField name="address_country" :label="label('country')" :options="countries" />
    <template v-if="abroad">
      <RenterFormField name="address_region" :label="label('region')" />
      <RenterFormField name="address_postal_code" :label="label('postalCode')" />
    </template>
  </div>
</template>
