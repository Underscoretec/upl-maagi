import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import {
  getUiSchema,
  optionLabel,
  visibleOptions,
  type UiSchema,
  type UiSchemaName,
} from '@/features/renters/countryForms'

/** One of the agency country's UI schemas, shared by every screen that asks for it. */
function useSchema(name: UiSchemaName) {
  return useQuery({
    queryKey: ['ui-schemas', name],
    queryFn: ({ signal }) => getUiSchema(name, signal),
    staleTime: 10 * 60_000,
  })
}

/**
 * What the owner wizard takes from the agency's country (as maagi-ui's
 * useLegalForms, useRepresentativeCapacities and usePostalAddressSchema):
 * legal forms, the representative's capacities, the postal address and the
 * tax number's format. A country without a list asks nothing for it.
 */
export function useOwnerCountryLists() {
  const { locale } = useI18n()
  const business = useSchema('business_registration')
  const capacity = useSchema('representative_capacity')
  const postal = useSchema('postal_address')
  const tax = useSchema('party_tax_identity')

  const options = (schema: UiSchema | undefined, key: string) =>
    visibleOptions(schema, key).map((option) => ({
      value: option.value,
      label: optionLabel(option.value, locale.value, option),
    }))

  const legalForms = computed(() => options(business.data.value, 'legal_form'))
  const capacities = computed(() => options(capacity.data.value, 'capacity'))
  const addressKinds = computed(() => options(postal.data.value, 'kind'))
  /** Whether the country asks owners for a postal address. */
  const asksPostalAddress = computed(() => {
    const schema = postal.data.value
    return !!schema && !schema.empty && (schema.parties ?? []).includes('owner')
  })
  /** The postal address parts the country requires once an address is given (line1, locality…). */
  const postalRequired = computed(() =>
    asksPostalAddress.value
      ? (postal.data.value?.fields ?? []).filter((field) => field.required).map((field) => field.key)
      : [],
  )
  const taxPattern = computed(
    () =>
      tax.data.value?.fields?.find((field) => field.key === 'tax_number')?.validation?.pattern ??
      undefined,
  )
  const legalFormLabel = (code: string) =>
    legalForms.value.find((form) => form.value === code)?.label ?? code
  const capacityLabel = (code: string) =>
    capacities.value.find((item) => item.value === code)?.label ?? code

  return {
    legalForms,
    capacities,
    addressKinds,
    asksPostalAddress,
    postalRequired,
    taxPattern,
    legalFormLabel,
    capacityLabel,
  }
}
