import { computed, onMounted, ref, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import propertyTaxApi from '@/services/propertyTaxApi'
import { categoriesInForce, packLabel, type TaxpayerCategory } from '@/features/property-tax/utils/fiscal'

export interface LegalFormSubcategoryOption {
  value: string
  label: string
  description?: string
}

let cache: Promise<TaxpayerCategory[]> | null = null

/** Test helper. */
export function resetLegalFormSubcategoriesCache() {
  cache = null
}

function loadCategories(): Promise<TaxpayerCategory[]> {
  if (!cache) {
    cache = propertyTaxApi
      .listTaxRuleSets()
      .then((sets) => categoriesInForce(sets, new Date().getFullYear()))
      .catch(() => [])
  }
  return cache
}

/**
 * The taxpayer subcategories the country pack reserves for a legal form (Côte d'Ivoire: the kinds of SCI for
 * the legal form sci), with their pack labels. Empty for a legal form no subcategory names, so the owner
 * form only asks when the country has something to ask.
 */
export function useLegalFormSubcategories(legalForm: Ref<string | null | undefined>) {
  const { locale } = useI18n()
  const categories = ref<TaxpayerCategory[]>([])

  const options = computed<LegalFormSubcategoryOption[]>(() => {
    const lf = legalForm.value
    if (!lf) return []
    const seen = new Set<string>()
    const out: LegalFormSubcategoryOption[] = []
    for (const c of categories.value) {
      for (const s of c.subcategories ?? []) {
        if (!(s.legal_forms ?? []).includes(lf) || seen.has(s.code)) continue
        seen.add(s.code)
        out.push({
          value: s.code,
          label: packLabel(s.labels, locale?.value ?? '', s.code),
          description: packLabel(s.descriptions, locale?.value ?? '', '') || undefined,
        })
      }
    }
    return out
  })

  /** The pack label of a subcategory, or '' (never the raw code). */
  function labelFor(code?: string | null): string {
    if (!code) return ''
    for (const c of categories.value) {
      const s = (c.subcategories ?? []).find((x) => x.code === code)
      if (s) return packLabel(s.labels, locale?.value ?? '', '')
    }
    return ''
  }

  onMounted(async () => {
    categories.value = await loadCategories()
  })

  return { options, labelFor }
}
