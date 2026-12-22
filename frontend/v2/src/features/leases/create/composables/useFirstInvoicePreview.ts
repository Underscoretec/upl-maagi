import { computed, type Ref } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

import { leaseKeys, previewFirstInvoice } from '../../api'
import { firstInvoiceLineLabel } from '../../display'
import type { ApiFirstInvoicePreview } from '../../types'
import { toPreviewInput, type LeaseFormValues } from '../schema'

/**
 * The first payment the lease form's values come to, from the agency's rules
 * (GET /settings/config/first-invoice), re-asked 400 ms after the form stops
 * changing. Until a rent is entered the rules-only answer stands in.
 */
export function useFirstInvoicePreview(
  values: LeaseFormValues,
  currency: string,
  rules: ApiFirstInvoicePreview,
  enabled: Ref<boolean> = computed(() => true),
) {
  const { t, locale } = useI18n()
  const input = computed(() => toPreviewInput(values, currency))
  const debounced = refDebounced(input, 400)
  const waitingForRent = computed(() => !debounced.value.rent)
  const preview = useQuery({
    queryKey: computed(() => leaseKeys.firstInvoice(debounced.value, locale.value)),
    queryFn: ({ signal }) => previewFirstInvoice(debounced.value, signal),
    enabled: computed(() => enabled.value && !waitingForRent.value),
    placeholderData: keepPreviousData,
  })
  const feeRules = computed(() => preview.data.value?.fee_rules ?? rules.fee_rules ?? [])
  const feeNames = computed(() =>
    Object.fromEntries(
      (preview.data.value?.lines ?? []).map((l) => [
        l.code,
        firstInvoiceLineLabel(t, locale.value, l),
      ]),
    ),
  )
  return { preview, waitingForRent, feeRules, feeNames }
}
