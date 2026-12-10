/**
 * Country forms (country-pack ui_schemas) — visibility and validation.
 * Mirrors the server (internal/shared/customizations/ui_schema_values.go), which
 * has the final say; errors are the same codes, translated under
 * country_forms.errors.<code>.
 */
import type { UISchema, UISchemaField } from '@/services/customizationsApi'

export type CountryFormValues = Record<string, unknown>
export type CountryFormErrors = Record<string, string>

function asText(value: unknown): string {
  if (value === undefined || value === null) return ''
  return String(value).trim()
}

/** A field with applies_when shows only while every named field has that value. */
export function isFieldVisible(field: UISchemaField, values: CountryFormValues): boolean {
  if (!field.appliesWhen) return true
  return Object.entries(field.appliesWhen).every(([key, want]) => asText(values[key]) === String(want))
}

export function visibleFields(schema: UISchema | null, values: CountryFormValues): UISchemaField[] {
  return (schema?.fields ?? []).filter((f) => f.input !== 'readonly_country' && isFieldVisible(f, values))
}

function fieldError(field: UISchemaField, raw: unknown): string | null {
  if (field.input === 'checkbox') return null
  const text = asText(raw)
  if (text === '') return field.required ? 'required' : null

  if (field.input === 'number') {
    const n = Number(text.replace(/\s/g, ''))
    if (Number.isNaN(n)) return 'invalid_type'
    const v = field.validation
    if ((v?.min !== undefined && n < v.min) || (v?.max !== undefined && n > v.max)) return 'out_of_range'
    return null
  }
  if (field.input === 'select' && field.options?.length && !field.options.some((o) => o.value === text)) {
    return 'invalid_option'
  }
  if (field.input === 'date' && !/^\d{4}-\d{2}-\d{2}$/.test(text)) return 'invalid_format'

  const v = field.validation
  if (v?.pattern) {
    try {
      if (!new RegExp(v.pattern).test(text)) return 'invalid_format'
    } catch {
      // A pattern JavaScript can't compile is left to the server.
    }
  }
  if ((v?.minLength !== undefined && text.length < v.minLength) || (v?.maxLength !== undefined && text.length > v.maxLength)) {
    return 'invalid_format'
  }
  if (v?.enum?.length && !v.enum.includes(text)) return 'invalid_option'
  return null
}

/** Field errors for the visible fields, keyed by field key. */
export function validateCountryForm(schema: UISchema | null, values: CountryFormValues): CountryFormErrors {
  const errors: CountryFormErrors = {}
  for (const field of visibleFields(schema, values)) {
    const code = fieldError(field, values[field.key])
    if (code) errors[field.key] = code
  }
  return errors
}

/** The values to submit: visible fields only, trimmed, numbers as numbers, empties dropped. */
export function countryFormPayload(schema: UISchema | null, values: CountryFormValues): CountryFormValues {
  const out: CountryFormValues = {}
  for (const field of visibleFields(schema, values)) {
    const raw = values[field.key]
    if (field.input === 'checkbox') {
      if (typeof raw === 'boolean') out[field.key] = raw
      continue
    }
    const text = asText(raw)
    if (text === '') continue
    out[field.key] = field.input === 'number' ? Number(text.replace(/\s/g, '')) : text
  }
  return out
}

type FieldErrorList = { fields?: Array<{ field: string; code: string }> }

/** Server field errors ({ field, code }[] in details.fields) as a map. Accepts the
 *  error's details or the whole response body (MAAGIApiError.details). */
export function serverFieldErrors(details: unknown): CountryFormErrors {
  const d = details as (FieldErrorList & { details?: FieldErrorList }) | undefined
  const fields = d?.fields ?? d?.details?.fields
  const out: CountryFormErrors = {}
  for (const f of fields ?? []) out[f.field] = f.code
  return out
}
