import { api } from '@/lib/api'

/**
 * GET /settings/ui-schemas/{name}: what the agency's country asks for. An empty
 * schema (or none) means the country asks nothing special.
 */
export interface UiOption {
  value: string
  label_key?: string
  translations?: Record<string, string>
  hidden?: boolean
}
export interface UiField {
  key: string
  options?: UiOption[] | null
  validation?: { pattern?: string; max_length?: number } | null
  required?: boolean
}
export interface UiSchema {
  empty?: boolean
  fields?: UiField[] | null
  parties?: string[] | null
}
export type UiSchemaName =
  | 'renter_category'
  | 'owner_category'
  | 'business_registration'
  | 'party_tax_identity'
  | 'postal_address'
  | 'representative_capacity'

export const getUiSchema = (name: UiSchemaName, signal?: AbortSignal) =>
  api.get<UiSchema>(`/settings/ui-schemas/${name}`, { signal })

export const visibleOptions = (schema: UiSchema | undefined, key: string) =>
  (schema?.fields?.find((field) => field.key === key)?.options ?? []).filter(
    (option) => option.value && !option.hidden,
  )

/** The schema's own wording, else the code made readable ("sarl" → "SARL"). */
export function optionLabel(value: string, locale: string, option?: UiOption) {
  const translated = option?.translations?.[locale.slice(0, 2)]
  if (translated) return translated
  if (value.length <= 4) return value.toUpperCase()
  const words = value.replace(/_/g, ' ')
  return words.charAt(0).toUpperCase() + words.slice(1)
}

/** Whether the country wants a postal address for this kind of renter. */
export const asksPostalAddress = (schema: UiSchema | undefined, person: boolean) =>
  !!schema &&
  !schema.empty &&
  !!schema.fields?.length &&
  (schema.parties ?? []).includes(person ? 'renter_individual' : 'renter_organization')

/** False only when the value breaks the country's pattern. The server checks again. */
export function matchesPattern(value: string, pattern?: string) {
  if (!value || !pattern) return true
  try {
    return new RegExp(pattern).test(value.trim().toUpperCase().replace(/\s+/g, ' '))
  } catch {
    return true
  }
}
