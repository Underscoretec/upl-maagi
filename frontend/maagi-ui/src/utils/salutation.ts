/**
 * Salutation (civilité) codes stored on renters and owners. The API reads and
 * writes these codes; screens show them localized (salutation.options.*).
 */
export const SALUTATION_CODES = ['mr', 'mrs', 'miss', 'dr', 'me', 'pr'] as const

export type SalutationCode = (typeof SALUTATION_CODES)[number]

/** Form value ('' = none) to a create payload value: omitted when empty. */
export function salutationForCreate(value?: string | null): SalutationCode | undefined {
  return value ? (value as SalutationCode) : undefined
}

/** Form value to an update payload value: '' clears the stored title. */
export function salutationForUpdate(value?: string | null): string {
  return value ?? ''
}

/** Form value from an API value (null when none). */
export function salutationFromApi(value?: string | null): string {
  return value ?? ''
}

/**
 * Short form printed before a name ("M.", "Mme", "Mr"...) from the
 * salutation.short.* messages. '' when there is no code or no short form (Me
 * has none in English).
 */
export function salutationPrefix(code: string | null | undefined, t: (key: string) => string): string {
  if (!code) return ''
  const key = `salutation.short.${code}`
  const label = t(key)
  return label && label !== key ? label : ''
}

/** "Mme Affoué Kouamé": the title in front of a name when there is one. */
export function withSalutation(code: string | null | undefined, name: string, t: (key: string) => string): string {
  const prefix = salutationPrefix(code, t)
  return prefix && name ? `${prefix} ${name}` : name
}
