/**
 * Postal address (boite postale) of a party: the parts the country pack asks for plus the printed line the
 * backend composes from them. Pure helpers, no I/O.
 */
export interface PostalAddress {
  fields: Record<string, string>
  line: string
}

/** How the country prints an address: one template, or one per value of a field (format_by, e.g. the kind). */
export interface PostalFormat {
  format?: string
  formatBy?: string
  formats?: Record<string, string>
}

/** The template that prints these parts: the one `formatBy` picks, else the default format. */
export function postalTemplate(spec: PostalFormat | string | undefined, fields: Record<string, string>): string {
  if (!spec) return ''
  if (typeof spec === 'string') return spec
  if (spec.formatBy && spec.formats) {
    const picked = spec.formats[fields[spec.formatBy] ?? '']
    if (picked) return picked
  }
  return spec.format ?? ''
}

/**
 * The printed lines of an address, mirroring the backend: per template line the placeholders are replaced
 * by the parts, spaces collapse and an empty line is dropped. Without a template the parts print on one
 * line in the order given (options such as the kind are not printed).
 */
export function formatPostalLines(
  spec: PostalFormat | string | undefined,
  fields: Record<string, string>,
  skipKeys: string[] = ['kind', 'country'],
): string[] {
  const template = postalTemplate(spec, fields)
  if (!template) {
    const line = Object.entries(fields)
      .filter(([k]) => !skipKeys.includes(k))
      .map(([, v]) => (v ?? '').trim())
      .filter(Boolean)
      .join(' ')
    return line ? [line] : []
  }
  return template
    .split('\n')
    .map((line) =>
      line
        .replace(/\{(\w+)\}/g, (_m, key: string) => (fields[key] ?? '').trim())
        .replace(/\s+/g, ' ')
        .trim(),
    )
    .filter(Boolean)
}

/** The printed address as text, one printed line per line break. */
export function formatPostalLine(spec: PostalFormat | string | undefined, fields: Record<string, string>): string {
  return formatPostalLines(spec, fields).join('\n')
}

/** The lines of a stored printed line ("a\nb" -> ["a", "b"]). */
export function postalLinesOf(line: string | undefined | null): string[] {
  return (line ?? '').split('\n').map((l) => l.trim()).filter(Boolean)
}

/** The wire form of a postal address from a response; null when the party has none. */
export function postalAddressFromWire(value: unknown): PostalAddress | null {
  if (!value || typeof value !== 'object') return null
  const v = value as { fields?: Record<string, string> | null; line?: string }
  const fields = v.fields ?? {}
  const line = v.line ?? ''
  if (!line && Object.values(fields).every((x) => !x)) return null
  return { fields: { ...fields }, line }
}

/** The body value for a create or update: the parts, or {} to clear on update. */
export function postalAddressToWire(value: PostalAddress | null | undefined): { fields: Record<string, string> } | Record<string, never> {
  if (!value) return {}
  const fields: Record<string, string> = {}
  for (const [k, v] of Object.entries(value.fields ?? {})) if (v && v.trim()) fields[k] = v.trim()
  return Object.keys(fields).length ? { fields } : {}
}

/**
 * Compiles a country pack's `parse` regex (Go syntax: `(?i)`, `(?P<name>…)`, `\pL`) into a function that reads
 * a one-line address into its named parts; null when the pack gives none or the regex does not compile.
 */
export function compileAddressParser(parse?: string, values?: Record<string, string>): ((line: string) => Record<string, string> | null) | null {
  if (!parse) return null
  try {
    const flags = parse.startsWith('(?i)') ? 'iu' : 'u'
    const source = parse.replace(/^\(\?i\)/, '').replace(/\(\?P</g, '(?<').replace(/\\pL/g, '\\p{L}')
    const re = new RegExp(source, flags)
    return (line: string) => {
      const m = re.exec((line ?? '').trim())
      if (!m?.groups) return null
      const out: Record<string, string> = { ...(values ?? {}) }
      for (const [k, v] of Object.entries(m.groups)) if (v) out[k] = v.trim()
      return out
    }
  } catch {
    return null
  }
}
