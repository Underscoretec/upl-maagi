import { onMounted, ref } from 'vue'
import { customizationsApi, type UISchemaFieldOption } from '@/services/customizationsApi'

/** What the country pack says about naming: leading name prefixes and legal-form abbreviations. */
export interface OwnerIdentityPacks {
  prefixes: string[]
  legalForms: string[]
}

const EMPTY: OwnerIdentityPacks = { prefixes: [], legalForms: [] }

/** Every wording an option is known by: its code-less labels in all languages plus aliases. */
function wordings(o: UISchemaFieldOption): string[] {
  return [...Object.values(o.translations ?? {}), ...(o.aliases ?? [])].filter(Boolean)
}

async function fieldOptions(schema: string, key: string): Promise<UISchemaFieldOption[]> {
  try {
    const s = await customizationsApi.getUISchema(schema)
    if (s.empty) return []
    return (s.fields.find((f) => f.key === key) ?? s.fields[0])?.options ?? []
  } catch {
    return []
  }
}

let cache: Promise<OwnerIdentityPacks> | null = null

/** Test helper. */
export function resetOwnerIdentityPacksCache() {
  cache = null
}

export function loadOwnerIdentityPacks(): Promise<OwnerIdentityPacks> {
  if (!cache) {
    cache = Promise.all([
      fieldOptions('party_name_prefixes', 'prefix'),
      fieldOptions('business_registration', 'legal_form'),
    ]).then(([prefixes, forms]) => ({
      prefixes: [...new Set(prefixes.flatMap(wordings))],
      legalForms: [...new Set(forms.flatMap(wordings))],
    }))
  }
  return cache
}

/** The pack's prefixes and legal forms, loaded once per session (empty until then). */
export function useOwnerIdentityPacks() {
  const packs = ref<OwnerIdentityPacks>(EMPTY)
  onMounted(async () => {
    packs.value = await loadOwnerIdentityPacks()
  })
  return packs
}
