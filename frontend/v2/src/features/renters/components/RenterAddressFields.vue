<script setup lang="ts">
import { computed, watch } from 'vue'
import { useFieldValue, useSetFieldValue } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import { countryName, sortedCountries } from '@/lib/countries'
import { useUiSchema } from '../composables/useCountryForms'
import { optionLabel, visibleOptions } from '../countryForms'
import RenterFormField from './RenterFormField.vue'

/** The postal address. No country chosen means the agency's own. */
const props = withDefaults(defineProps<{ country: string; prefix?: string }>(), {
  prefix: 'address_',
})

const { t, locale } = useI18n()
const chosen = useFieldValue<string>(() => `${props.prefix}country`)
const abroad = computed(() => !!chosen.value && chosen.value !== props.country)
const countries = computed(() =>
  sortedCountries(locale.value).map((c) => ({
    value: c.iso2,
    label: countryName(c, locale.value),
  })),
)

// The kind of address (PO box, street) where the country's form has one; it refuses an address without.
const postal = useUiSchema('postal_address')
const kinds = computed(() =>
  visibleOptions(postal.data.value, 'kind').map((option) => ({
    value: option.value,
    label: optionLabel(option.value, locale.value, option),
  })),
)
const kind = useFieldValue<string>(() => `${props.prefix}kind`)
const setKind = useSetFieldValue<string>(() => `${props.prefix}kind`)
const typed = ['line1', 'line2', 'locality'].map((key) =>
  useFieldValue<string>(() => `${props.prefix}${key}`),
)
// The one shown is the one sent: kept once an address is typed.
watch([() => typed.map((value) => value.value ?? '').join(''), kinds], ([text]) => {
  if (text && !kind.value && kinds.value[0]) setKind(kinds.value[0].value)
})

const label = (name: string) => t(`renters.edit.addressFields.${name}`)
</script>

<template>
  <div class="grid gap-4 sm:grid-cols-2">
    <RenterFormField
      v-if="kinds.length"
      :name="`${prefix}kind`"
      :label="label('kind')"
      :options="kinds"
      :default-value="kinds[0]?.value"
      required
    />
    <RenterFormField :name="`${prefix}line1`" :label="label('line1')" class="sm:col-span-2" />
    <RenterFormField :name="`${prefix}line2`" :label="label('line2')" class="sm:col-span-2" />
    <RenterFormField :name="`${prefix}locality`" :label="label('locality')" />
    <RenterFormField :name="`${prefix}country`" :label="label('country')" :options="countries" />
    <template v-if="abroad">
      <RenterFormField :name="`${prefix}region`" :label="label('region')" />
      <RenterFormField :name="`${prefix}postal_code`" :label="label('postalCode')" />
    </template>
  </div>
</template>
