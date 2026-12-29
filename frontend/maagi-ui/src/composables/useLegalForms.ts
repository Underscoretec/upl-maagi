import { computed, onMounted, ref, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { customizationsApi } from '@/services/customizationsApi'
import { packOptionLabel } from '@/utils/packLabel'

export interface LegalFormOption {
  value: string
  label: string
  /** The full designation behind the label ("Société à responsabilité limitée"). */
  description?: string
  aliases?: string[]
  /** The option group the form belongs to ("sa"); empty for a form on its own. */
  group?: string
  /** What the form is called inside its group's second field ("Board of directors"). */
  variantLabel?: string
}

/** A group of legal forms shown as one entry (SA) with the member chosen in a second field. */
export interface LegalFormGroup {
  value: string
  label: string
  description?: string
  /** The second field's label. */
  variantLabelKey?: string
  members: Array<{ value: string; label: string }>
}

interface LegalFormCode {
  value: string
  labelKey: string
  translations?: Record<string, string>
  descriptions?: Record<string, string>
  aliases?: string[]
  group?: string
  variantTranslations?: Record<string, string>
}

interface LegalFormGroupDef {
  value: string
  labelKey?: string
  translations?: Record<string, string>
  descriptions?: Record<string, string>
  variantLabelKey?: string
}

interface LegalFormPack {
  codes: LegalFormCode[]
  groups: LegalFormGroupDef[]
}

const LABEL_PREFIX = 'country_forms.business.legal_forms.'

// A sole proprietorship is a party category, not the legal form of an organisation.
const EXCLUDED = new Set(['entreprise_individuelle'])

let cache: Promise<LegalFormPack> | null = null

/** Test helper. */
export function resetLegalFormsCache() {
  cache = null
}

function loadCodes(): Promise<LegalFormPack> {
  if (!cache) {
    cache = customizationsApi
      .getUISchema('business_registration')
      .then((schema) => {
        if (schema.empty) return { codes: [], groups: [] }
        const field = schema.fields.find((f) => f.key === 'legal_form')
        const codes = (field?.options ?? [])
          .filter((o) => o.value && !o.hidden && !EXCLUDED.has(o.value))
          .map((o) => ({
            value: o.value,
            labelKey: o.labelKey || `${LABEL_PREFIX}${o.value}`,
            translations: o.translations,
            descriptions: o.descriptions,
            aliases: o.aliases ?? [],
            group: o.group,
            variantTranslations: o.variantTranslations,
          }))
        return { codes, groups: field?.optionGroups ?? [] }
      })
      .catch(() => ({ codes: [], groups: [] }))
  }
  return cache
}

/**
 * The legal forms of the country pack, loaded once. `current` is a stored code that
 * stays selectable even if the pack no longer lists it (only when it has a label).
 *
 * `options` lists every form (a grouped form such as the two SA variants appears once per member);
 * `menuOptions` is what a menu shows: a group appears once, at the place of its first member, with
 * the full designation as description. `groupOf` and `governanceOptions` map a stored member code to
 * its group and back.
 */
export function useLegalForms(current?: Ref<string | undefined | null>) {
  const { t, te, locale } = useI18n()
  const pack = ref<LegalFormPack>({ codes: [], groups: [] })
  const loading = ref(false)
  const lang = () => locale?.value ?? ''

  const options = computed<LegalFormOption[]>(() => {
    const list: LegalFormOption[] = pack.value.codes.map((c) => ({
      value: c.value,
      label: packOptionLabel(c.translations, lang()) ?? t(c.labelKey),
      description: packOptionLabel(c.descriptions, lang()),
      // Found under its names in every language, as the pack lists them (a French designation in an English UI).
      aliases: [
        ...(c.aliases ?? []),
        ...Object.values(c.translations ?? {}),
        ...Object.values(c.descriptions ?? {}),
        ...Object.values(c.variantTranslations ?? {}),
      ],
      group: c.group,
      variantLabel: packOptionLabel(c.variantTranslations, lang()),
    }))
    const cur = current?.value
    if (list.length && cur && !list.some((o) => o.value === cur) && te(`${LABEL_PREFIX}${cur}`)) {
      list.push({ value: cur, label: t(`${LABEL_PREFIX}${cur}`) })
    }
    return list
  })

  const groups = computed<LegalFormGroup[]>(() =>
    pack.value.groups
      .map((g) => ({
        value: g.value,
        label: packOptionLabel(g.translations, lang()) ?? (g.labelKey && te(g.labelKey) ? t(g.labelKey) : g.value.toUpperCase()),
        description: packOptionLabel(g.descriptions, lang()),
        variantLabelKey: g.variantLabelKey,
        members: options.value
          .filter((o) => o.group === g.value)
          .map((o) => ({ value: o.value, label: o.variantLabel ?? o.label })),
      }))
      .filter((g) => g.members.length > 0),
  )

  const menuOptions = computed<LegalFormOption[]>(() => {
    const seen = new Set<string>()
    const out: LegalFormOption[] = []
    for (const o of options.value) {
      const g = o.group ? groups.value.find((x) => x.value === o.group) : undefined
      if (!g) {
        out.push(o)
        continue
      }
      if (seen.has(g.value)) continue
      seen.add(g.value)
      const members = options.value.filter((m) => m.group === g.value)
      out.push({
        value: g.value,
        label: g.label,
        description: g.description,
        group: g.value,
        aliases: members.flatMap((m) => [m.label, m.variantLabel ?? '', ...(m.aliases ?? [])]).filter(Boolean),
      })
    }
    return out
  })

  /** The group a stored legal form belongs to, if any. */
  function groupOf(code?: string | null): LegalFormGroup | undefined {
    if (!code) return undefined
    return groups.value.find((g) => g.members.some((m) => m.value === code))
  }

  /** Translated label of a code, or '' (never the raw code). */
  function labelFor(code?: string | null): string {
    if (!code) return ''
    const found = options.value.find((o) => o.value === code)
    if (found) return found.label
    const key = `${LABEL_PREFIX}${code}`
    return te(key) ? t(key) : ''
  }

  async function load() {
    loading.value = true
    try {
      pack.value = await loadCodes()
    } finally {
      loading.value = false
    }
  }

  onMounted(load)

  return { options, menuOptions, groups, groupOf, loading, labelFor }
}
