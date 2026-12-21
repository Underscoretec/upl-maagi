import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import propertyTaxApi, { type TaxAuthority } from '@/services/propertyTaxApi'
import { packLabel } from '@/features/property-tax/utils/fiscal'

// The tenant's tax authority rarely changes: it is loaded once per session and shared.
const authority = ref<TaxAuthority | null>(null)
let loading: Promise<void> | null = null

/** Test hook: forget the loaded authority. */
export function resetTaxAuthority(): void {
  authority.value = null
  loading = null
}

/**
 * The tax authority of the tenant's country, from its pack: its name, short name, the label of the
 * taxpayer identifier and its tax centres. Labels are in the user's language. Nothing is shown when the
 * pack has none (callers fall back to generic wording).
 */
export function useTaxAuthority() {
  const { locale } = useI18n()
  if (!authority.value && !loading) {
    loading = propertyTaxApi
      .getTaxAuthority()
      .then((a) => {
        authority.value = a
      })
      .catch(() => {
        authority.value = null
        loading = null
      })
  }
  const shortName = computed(() => (authority.value ? packLabel(authority.value.short_name, locale.value, '') : ''))
  const identifierLabel = computed(() =>
    authority.value ? packLabel(authority.value.identifier_label, locale.value, '') : ''
  )
  const taxCentres = computed(() => authority.value?.tax_centres ?? [])
  return { authority, shortName, identifierLabel, taxCentres, ready: () => loading ?? Promise.resolve() }
}
