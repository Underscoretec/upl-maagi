/**
 * useRepresentativeCapacities — the capacities a legal representative can act in (Gérant, Président, ...),
 * from the agency's country pack (UI schema representative_capacity). A country without the list yields no
 * options and the capacity field is not shown anywhere. Loaded once and shared.
 */
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { customizationsApi, type UISchemaFieldOption } from '@/services/customizationsApi'
import { packOptionLabel } from '@/utils/packLabel'
import type { SelectMenuOption } from '@/shared/components/ui/SelectMenu.vue'

let cache: Promise<UISchemaFieldOption[]> | null = null

/** For tests: forget what was loaded. */
export function resetRepresentativeCapacitiesCache(): void {
  cache = null
}

function load(): Promise<UISchemaFieldOption[]> {
  if (!cache) {
    cache = customizationsApi
      .getUISchema('representative_capacity')
      .then((schema) => {
        if (schema.empty) return []
        const field = schema.fields.find((f) => f.key === 'capacity') ?? schema.fields[0]
        return (field?.options ?? []).filter((o) => o.value && !o.hidden)
      })
      .catch(() => {
        cache = null
        return []
      })
  }
  return cache
}

export function useRepresentativeCapacities() {
  const { t, te, locale } = useI18n()
  const packOptions = ref<UISchemaFieldOption[]>([])
  const loading = ref(true)

  const labelOf = (o: UISchemaFieldOption): string =>
    packOptionLabel(o.translations, locale?.value ?? '') ?? (o.labelKey && te(o.labelKey) ? t(o.labelKey) : o.value)

  /** The menu entries: "Not specified" first, then the pack's capacities. */
  const options = computed<SelectMenuOption[]>(() => [
    { value: '', label: t('representative_capacity.not_specified') },
    ...packOptions.value.map((o) => ({ value: o.value, label: labelOf(o), aliases: o.aliases ?? [] })),
  ])

  /** Whether the country asks for a capacity at all. */
  const available = computed(() => packOptions.value.length > 0)

  /** The label of a stored code, or '' (never the raw code). */
  function labelFor(code?: string | null): string {
    if (!code) return ''
    const found = packOptions.value.find((o) => o.value === code)
    return found ? labelOf(found) : ''
  }

  onMounted(async () => {
    packOptions.value = await load()
    loading.value = false
  })

  return { options, available, labelFor, loading }
}
