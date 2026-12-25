import type { ApiConfigField, ApiScheduleDefinition } from './types'

/** A schedule type's settings, built from the definition's config_schema. */

export type ConfigKind = 'string' | 'integer' | 'boolean' | 'date' | 'select' | 'multi' | 'list'
export type ConfigValue = string | boolean | string[]

export interface ConfigInput {
  name: string
  kind: ConfigKind
  required: boolean
  options: string[]
  /** The values are numbers (sent as such). */
  numeric: boolean
  emails: boolean
  min?: number
  max?: number
  minLength?: number
  maxLength?: number
  pattern?: RegExp
  defaultValue: ConfigValue
}

const num = (value: unknown) => (typeof value === 'number' ? value : undefined)

function toPattern(value: unknown) {
  if (typeof value !== 'string') return undefined
  try {
    return new RegExp(value)
  } catch {
    return undefined
  }
}

export function toFormValue(input: Pick<ConfigInput, 'kind'>, value: unknown): ConfigValue {
  if (input.kind === 'boolean') return value === true
  if (input.kind === 'multi' || input.kind === 'list') {
    return Array.isArray(value) ? value.map(String) : []
  }
  if (input.kind === 'date') return typeof value === 'string' ? value.slice(0, 10) : ''
  return value === null || value === undefined ? '' : String(value)
}

function toInput(name: string, field: ApiConfigField): ConfigInput | null {
  if (field.type === 'object') return null
  const rules = field.validation ?? {}
  const options = Array.isArray(rules.enum) ? rules.enum.map(String) : []
  const sample: unknown = Array.isArray(rules.enum)
    ? rules.enum[0]
    : Array.isArray(field.default)
      ? field.default[0]
      : undefined

  let kind: ConfigKind = 'string'
  if (field.type === 'integer' || field.type === 'boolean' || field.type === 'date') {
    kind = field.type
  } else if (field.type === 'array') kind = options.length ? 'multi' : 'list'
  else if (options.length) kind = 'select'

  return {
    name,
    kind,
    required: !!field.required,
    options,
    numeric: field.type === 'integer' || typeof sample === 'number' || rules.min !== undefined,
    emails: name === 'recipients',
    min: num(rules.min),
    max: num(rules.max),
    minLength: num(rules.min_length),
    maxLength: num(rules.max_length),
    pattern: toPattern(rules.pattern),
    defaultValue: toFormValue({ kind }, field.default),
  }
}

export function configInputs(definition: ApiScheduleDefinition | undefined): ConfigInput[] {
  return Object.entries(definition?.config_schema ?? {}).flatMap(([name, field]) => {
    const input = toInput(name, field)
    return input ? [input] : []
  })
}

/**
 * Types that need a structured setting (invoice generation needs a lease's
 * invoice data) cannot be set up from this form.
 */
export const canCreate = (definition: ApiScheduleDefinition) =>
  !Object.values(definition.config_schema ?? {}).some((f) => f.required && f.type === 'object')

const isEmpty = (value: ConfigValue | undefined) =>
  value === undefined || value === '' || (Array.isArray(value) && value.length === 0)

const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

/** The i18n key under schedules.validation for a setting, or null when it is fine. */
export function configError(input: ConfigInput, value: ConfigValue | undefined): string | null {
  if (input.kind === 'boolean') return null
  if (isEmpty(value)) return input.required ? 'required' : null
  const items = Array.isArray(value) ? value : [String(value)]
  if (Array.isArray(value)) {
    if (input.minLength !== undefined && items.length < input.minLength) return 'tooFew'
    if (input.maxLength !== undefined && items.length > input.maxLength) return 'tooMany'
  }
  for (const item of items) {
    if (input.numeric) {
      const n = Number(item)
      if (!Number.isInteger(n)) return 'integer'
      if (input.min !== undefined && n < input.min) return 'range'
      if (input.max !== undefined && n > input.max) return 'range'
    }
    if (input.pattern && !input.pattern.test(item)) return 'format'
    if (input.emails && !EMAIL.test(item)) return 'email'
  }
  return null
}

/**
 * The config to send. Keys the form does not show are kept; a cleared setting
 * is left out, so the server falls back to its default.
 */
export function toConfig(
  inputs: ConfigInput[],
  values: Record<string, ConfigValue | undefined>,
  original: Record<string, unknown> = {},
): Record<string, unknown> {
  const config: Record<string, unknown> = { ...original }
  for (const input of inputs) {
    const value = values[input.name]
    if (value === undefined || isEmpty(value)) delete config[input.name]
    else if (Array.isArray(value)) config[input.name] = input.numeric ? value.map(Number) : value
    else if (input.kind === 'integer') config[input.name] = Number(value)
    else config[input.name] = value
  }
  return config
}
