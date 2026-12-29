/**
 * Phone numbers: what a person types → the international (E.164) form the API
 * stores and looks up. Country rules come from libphonenumber-js, so a local
 * number is read the way that country writes it: Côte d'Ivoire keeps its
 * leading 0 (07 07 08 00 21 → +2250707080021), France drops it
 * (06 12 34 56 78 → +33612345678). "+…" and "00…" numbers keep their own
 * country.
 */
import {
  AsYouType,
  getExampleNumber,
  parsePhoneNumberFromString,
  validatePhoneNumberLength,
  type CountryCode,
} from 'libphonenumber-js/max'
import mobileExamples from 'libphonenumber-js/examples.mobile.json'

/** The E.164 form of `input` read in `country` (ISO 3166), or null when it is not a valid number. */
export function toE164(input: string, country?: string): string | null {
  const raw = (input ?? '').trim()
  if (!raw) return null
  const intl = raw.startsWith('00') ? `+${raw.slice(2)}` : raw
  const parsed = parsePhoneNumberFromString(intl, country ? (country.toUpperCase() as CountryCode) : undefined)
  return parsed && parsed.isValid() ? parsed.number : null
}

/** The country (ISO 3166) a "+…" / "00…" number belongs to, else undefined. */
export function countryOfNumber(input: string): string | undefined {
  const raw = (input ?? '').trim()
  if (!raw.startsWith('+') && !raw.startsWith('00')) return undefined
  return parsePhoneNumberFromString(raw.startsWith('00') ? `+${raw.slice(2)}` : raw)?.country
}

/** "+225 07 07 08 0021" for display; the input unchanged when it does not parse. */
export function formatInternational(e164: string): string {
  const parsed = parsePhoneNumberFromString(e164 ?? '')
  return parsed ? parsed.formatInternational() : e164
}

/** Formats a local number while it is typed, in the country's own grouping. */
export function formatAsYouType(input: string, country?: string): string {
  return new AsYouType(country ? (country.toUpperCase() as CountryCode) : undefined).input(input)
}

/** True when the text reads as a phone number rather than an email address. */
export function looksLikePhone(input: string): boolean {
  const v = (input ?? '').trim()
  return v.length > 0 && !v.includes('@') && /^[+(]?[\d\s().\-/]+$/.test(v) && /\d/.test(v)
}

/** Why a typed number is not a valid phone number, or null when it is (or is empty). */
export type PhoneProblem = 'country_required' | 'too_short' | 'too_long' | 'invalid'

export function phoneProblem(input: string, country?: string): PhoneProblem | null {
  const raw = (input ?? '').replace(/[\s\-().]/g, '')
  if (!raw) return null
  const intl = raw.startsWith('00') ? `+${raw.slice(2)}` : raw
  // Without a country, only a number that carries its own dial code can be read.
  if (!country && !intl.startsWith('+')) return 'country_required'
  if (toE164(intl, country)) return null
  const code = country ? (country.toUpperCase() as CountryCode) : undefined
  const length = validatePhoneNumberLength(intl, code)
  if (length === 'TOO_SHORT' || length === 'NOT_A_NUMBER') return 'too_short'
  if (length === 'TOO_LONG') return 'too_long'
  return 'invalid'
}

/** A sample mobile number in the country's own format ("01 23 45 6789"), for placeholders. */
export function exampleNationalNumber(country?: string): string {
  if (!country) return ''
  try {
    return getExampleNumber(country.toUpperCase() as CountryCode, mobileExamples)?.formatNational() ?? ''
  } catch {
    return ''
  }
}

/** A complete local number in the country's own grouping ("07 12 34 56 78"); the input unchanged when it is not valid. */
export function formatNational(input: string, country?: string): string {
  const e164 = toE164(input, country)
  const parsed = e164 ? parsePhoneNumberFromString(e164) : undefined
  return parsed ? parsed.formatNational() : input
}

/** True for a placeholder number: the national part is all zeros (e.g. +2250000000000). */
export function isPlaceholderPhone(phone: string | null | undefined): boolean {
  const raw = (phone ?? '').trim()
  if (!raw) return false
  const parsed = parsePhoneNumberFromString(raw)
  if (parsed?.nationalNumber) return /^0+$/.test(parsed.nationalNumber)
  const digits = raw.replace(/\D/g, '')
  if (!digits) return false
  return /^0+$/.test(digits) || /^\d{1,3}0{6,}$/.test(digits)
}

/**
 * The one way a stored number is shown on screens (lists, quick view, cards, owner page): the international
 * form ("+225 07 07 08 0021"); null when absent or a placeholder, so callers show "Phone unavailable".
 */
export function displayPhone(phone: string | null | undefined): string | null {
  const raw = (phone ?? '').trim()
  if (!raw || isPlaceholderPhone(raw)) return null
  const e164 = raw.startsWith('+') ? raw : toE164(raw)
  return e164 ? formatInternational(e164) : raw
}
