// Small helpers to render an ISO 3166-1 alpha-2 country code as a flag + a
// human country name. config.country_profiles keys country rows by alpha-2
// (CI, FR, SN, …), so the control-plane country list can show the flag + name
// instead of a bare code.

/** True for a plausible ISO alpha-2 code (two ASCII letters). */
function isAlpha2(code: string): boolean {
  return /^[A-Za-z]{2}$/.test(code)
}

/**
 * Regional-indicator flag emoji for an alpha-2 code (e.g. "CI" → 🇨🇮). Returns
 * '' for anything that isn't a two-letter code so callers can fall back.
 */
export function countryFlag(code: string): string {
  if (!isAlpha2(code)) return ''
  const base = 0x1f1e6 // 🇦
  const up = code.toUpperCase()
  return String.fromCodePoint(base + (up.charCodeAt(0) - 65), base + (up.charCodeAt(1) - 65))
}

/**
 * Localized country name for an alpha-2 code via Intl.DisplayNames, falling
 * back to the raw code when the runtime can't resolve it (unknown code, or no
 * Intl.DisplayNames support).
 */
export function countryName(code: string, locale = 'en'): string {
  if (!isAlpha2(code)) return code
  try {
    const dn = new Intl.DisplayNames([locale], { type: 'region' })
    return dn.of(code.toUpperCase()) || code
  } catch {
    return code
  }
}
