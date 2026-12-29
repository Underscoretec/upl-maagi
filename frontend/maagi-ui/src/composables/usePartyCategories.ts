import { computed, onMounted, ref, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { customizationsApi, type UISchemaFieldOption } from '@/services/customizationsApi'
import { packOptionLabel } from '@/utils/packLabel'
import {
  PARTY_CATEGORIES,
  normalizePartyCategory,
  partyCategoryLabelKey,
} from '@/utils/partyCategory'

export type PartyRole = 'owner' | 'renter'

export interface PartyCategoryOption {
  value: string
  label: string
  /** A shorter wording for narrow places (a table column) when the pack gives one. */
  shortLabel?: string
}

const cache = new Map<PartyRole, Promise<UISchemaFieldOption[]>>()

const platformOptions = (): UISchemaFieldOption[] => PARTY_CATEGORIES.map((value) => ({ value }))

/** Test helper. */
export function resetPartyCategoriesCache() {
  cache.clear()
}

/** The country pack's categories for a role (with their labels), else the platform list. */
function loadOptions(role: PartyRole): Promise<UISchemaFieldOption[]> {
  let p = cache.get(role)
  if (!p) {
    p = customizationsApi
      .getUISchema(`${role}_category`)
      .then((schema) => {
        if (schema.empty) return platformOptions()
        const field = schema.fields.find((f) => f.key === 'category') ?? schema.fields[0]
        const options = (field?.options ?? []).filter((o) => o.value)
        return options.length ? options : platformOptions()
      })
      .catch(() => platformOptions())
    cache.set(role, p)
  }
  return p
}

export function usePartyCategories(role: PartyRole, current?: Ref<string | undefined | null>) {
  const { t, locale } = useI18n()
  const packOptions = ref<UISchemaFieldOption[]>(platformOptions())
  const loading = ref(false)

  // Hidden pack options stay out of the list unless they are the stored value.
  const options = computed<PartyCategoryOption[]>(() => {
    const cur = current?.value
    const list = packOptions.value.filter((o) => !o.hidden || o.value === cur)
    if (cur && !list.some((o) => o.value === cur || o.value === normalizePartyCategory(cur))) {
      list.push({ value: cur })
    }
    return list.map((o) => {
      const label = packOptionLabel(o.translations, locale?.value ?? '') ?? t(partyCategoryLabelKey(o.value))
      return { value: o.value, label, shortLabel: packOptionLabel(o.shortTranslations, locale?.value ?? '') }
    })
  })

  async function load() {
    loading.value = true
    try {
      packOptions.value = await loadOptions(role)
    } finally {
      loading.value = false
    }
  }

  onMounted(load)

  return { options, loading, reload: load }
}
