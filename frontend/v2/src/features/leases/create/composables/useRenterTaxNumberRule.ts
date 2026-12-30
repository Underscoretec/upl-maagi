import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { getUiSchema } from '@/features/renters/countryForms'
import { getWithholdingRule, leaseKeys } from '../../api'

export interface RenterTaxNumberRule {
  /** The country wants the renter's tax number before the renter withholds (Côte d'Ivoire). */
  requiredToWithhold: boolean
  /** The tax number's format (UI schema `party_tax_identity`), when the country has one. */
  pattern?: string
}

/**
 * What the agency's country asks of a renter's tax number on a lease that starts on
 * `startDate`: GET /leases/withholding-rule (`requires_renter_tax_number`, else the lease is
 * refused with rental.lease.withholding_needs_tax_number) and the number's format. Same
 * query keys as New Lease's withholding tick and the renter forms, so nothing loads twice.
 */
export function useRenterTaxNumberRule(startDate: MaybeRefOrGetter<string | undefined>) {
  const day = computed(() => toValue(startDate) ?? '')
  const rule = useQuery({
    queryKey: computed(() => [...leaseKeys.all, 'withholding-rule', day.value] as const),
    queryFn: ({ signal }) => getWithholdingRule(day.value, signal),
    enabled: computed(() => !!day.value),
  })
  const identity = useQuery({
    queryKey: ['ui-schemas', 'party_tax_identity'],
    queryFn: ({ signal }) => getUiSchema('party_tax_identity', signal),
    staleTime: Infinity,
    retry: false,
  })
  return computed<RenterTaxNumberRule>(() => ({
    requiredToWithhold:
      rule.data.value?.available === true &&
      rule.data.value.rule?.requires_renter_tax_number === true,
    pattern:
      identity.data.value?.fields?.find((field) => field.key === 'tax_number')?.validation
        ?.pattern || undefined,
  }))
}
