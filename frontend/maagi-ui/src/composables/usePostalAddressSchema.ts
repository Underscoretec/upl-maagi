/**
 * usePostalAddressSchema — the postal address (boite postale) the agency's country pack asks for.
 * Fetched once per page and shared. A country without it yields an empty schema: no postal address
 * is shown anywhere.
 */
import { computed, ref, type ComputedRef, type Ref } from 'vue'
import { customizationsApi, type UISchema, type UISchemaField } from '@/services/customizationsApi'
import { compileAddressParser, formatPostalLine, formatPostalLines } from '@/utils/postalAddress'

const EMPTY: UISchema = { name: 'postal_address', fields: [], empty: true }
let cache: Promise<UISchema> | undefined

function load(): Promise<UISchema> {
  if (!cache) {
    cache = customizationsApi.getUISchema('postal_address').catch(() => {
      cache = undefined
      return EMPTY
    })
  }
  return cache
}

export type PostalAddressRole = 'owner' | 'renter'

export function usePostalAddressSchema(): {
  schema: Ref<UISchema>
  fields: ComputedRef<UISchemaField[]>
  isEmpty: ComputedRef<boolean>
  ready: Promise<UISchema>
  /** The printed address, lines separated by a line break. */
  format: (fields: Record<string, string>) => string
  formatLines: (fields: Record<string, string>) => string[]
  asks: (role: PostalAddressRole, isOrganization?: boolean) => boolean
  /** Reads a one-line legacy street ("22 BP 1765 Abidjan 22") into postal fields when the pack says how; else null. */
  parseStreet: (street: string) => Record<string, string> | null
} {
  const schema = ref<UISchema>(EMPTY)
  const ready = load().then((s) => {
    schema.value = s
    return s
  })
  const fields = computed(() => schema.value.fields ?? [])
  const isEmpty = computed(() => schema.value.empty || fields.value.length === 0)
  const format = (values: Record<string, string>) => formatPostalLine(schema.value, values)
  const formatLines = (values: Record<string, string>) => formatPostalLines(schema.value, values)
  const asks = (role: PostalAddressRole, isOrganization = false): boolean => {
    if (isEmpty.value) return false
    const party = role === 'owner' ? 'owner' : isOrganization ? 'renter_organization' : 'renter_individual'
    return (schema.value.parties ?? []).includes(party)
  }
  const parseStreet = (street: string) => compileAddressParser(schema.value.parse, schema.value.parseValues)?.(street) ?? null
  return { schema, fields, isEmpty, ready, format, formatLines, asks, parseStreet }
}

/** For tests: forget what was loaded. */
export function resetPostalAddressSchemaCache(): void {
  cache = undefined
}
