/**
 * The tax number of a party (owner, renter): its label, hint and format come
 * from the country pack's `party_tax_identity` UI schema, never from the code.
 * Without a pack schema the field falls back to a generic label and no pattern.
 */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { customizationsApi } from '@/services/customizationsApi'

interface TaxNumberFieldDef {
  labelKey?: string
  hintKey?: string
  pattern?: string
}

let cached: TaxNumberFieldDef | null = null
let inflight: Promise<TaxNumberFieldDef> | null = null

/** Test helper: forget the cached schema. */
export function resetTaxNumberFieldCache() {
  cached = null
  inflight = null
}

async function loadField(): Promise<TaxNumberFieldDef> {
  if (cached) return cached
  if (!inflight) {
    inflight = customizationsApi
      .getUISchema('party_tax_identity')
      .then((schema) => {
        const f = schema?.fields?.find((x) => x.key === 'tax_number')
        cached = { labelKey: f?.labelKey, hintKey: f?.hintKey, pattern: f?.validation?.pattern }
        return cached
      })
      .catch(() => {
        cached = {}
        return cached
      })
  }
  return inflight
}

/** Normalise a typed tax number before matching or sending it. */
export function normalizeTaxNumber(value: string): string {
  return (value ?? '').trim().toUpperCase().replace(/\s+/g, ' ')
}

export function useTaxNumberField() {
  const { t, te } = useI18n()
  const def = ref<TaxNumberFieldDef>(cached ?? {})
  const loading = ref(!cached)

  if (cached) {
    loading.value = false
  } else {
    loadField().then((d) => {
      def.value = d
      loading.value = false
    })
  }

  const label = computed(() =>
    def.value.labelKey && te(def.value.labelKey) ? t(def.value.labelKey) : t('tax_number.label'),
  )
  const hint = computed(() =>
    def.value.hintKey && te(def.value.hintKey) ? t(def.value.hintKey) : '',
  )
  const pattern = computed(() => def.value.pattern ?? '')

  function isValid(value: string): boolean {
    const v = normalizeTaxNumber(value)
    if (!v) return true
    if (!pattern.value) return true
    try {
      return new RegExp(pattern.value).test(v)
    } catch {
      return true
    }
  }

  return { label, hint, pattern, loading, isValid }
}
