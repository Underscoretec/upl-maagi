/**
 * The country pack's label of an option in a language ("fr", "fr-CI" → fr), else undefined so the caller
 * falls back to the app's translation key.
 */
export function packOptionLabel(translations: Record<string, string> | undefined, locale: string): string | undefined {
  if (!translations) return undefined
  const lang = (locale || '').toLowerCase().split(/[-_]/)[0]
  return translations[lang] || undefined
}
