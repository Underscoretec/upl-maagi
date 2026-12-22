import {
  getExampleNumber,
  parsePhoneNumberFromString,
  validatePhoneNumberLength,
  type CountryCode,
} from 'libphonenumber-js/max'
import mobileExamples from 'libphonenumber-js/examples.mobile.json'

/**
 * Phone numbers: what a person types → the international (E.164) form the API
 * stores. A local number is read the way its country writes it: Côte d'Ivoire
 * keeps its leading 0 (07 07 08 00 21 → +2250707080021), France drops it
 * (06 12 34 56 78 → +33612345678). "+…" and "00…" numbers carry their own
 * country. Same rules as the old app (maagi-ui utils/phone.ts).
 */

const code = (country?: string) => (country ? (country.toUpperCase() as CountryCode) : undefined)
const intl = (raw: string) => (raw.startsWith('00') ? `+${raw.slice(2)}` : raw)

/** The E.164 form of `input` read in `country` (ISO 3166), or null when it is not a valid number. */
export function toE164(input: string, country?: string): string | null {
  const raw = (input ?? '').trim()
  if (!raw) return null
  const parsed = parsePhoneNumberFromString(intl(raw), code(country))
  return parsed?.isValid() ? parsed.number : null
}

/** Why a typed number is not valid, or null when it is (or is empty). */
export type PhoneProblem = 'country_required' | 'too_short' | 'too_long' | 'invalid'

export function phoneProblem(input: string, country?: string): PhoneProblem | null {
  const raw = intl((input ?? '').replace(/[\s\-().]/g, ''))
  if (!raw) return null
  if (!country && !raw.startsWith('+')) return 'country_required'
  if (toE164(raw, country)) return null
  const length = validatePhoneNumberLength(raw, code(country))
  if (length === 'TOO_SHORT' || length === 'NOT_A_NUMBER') return 'too_short'
  if (length === 'TOO_LONG') return 'too_long'
  return 'invalid'
}

/** A stored number split for editing: its country and the national part. */
export function splitPhone(value: string): { country?: string; national: string } {
  const raw = (value ?? '').replace(/[\s\-()]/g, '')
  if (!raw.startsWith('+')) return { national: raw }
  const parsed = parsePhoneNumberFromString(raw)
  if (parsed?.country) return { country: parsed.country, national: parsed.formatNational() }
  return { national: raw }
}

/** "+225 07 07 08 0021" for display; the input unchanged when it does not parse. */
export function formatPhone(e164: string): string {
  const parsed = parsePhoneNumberFromString(e164 ?? '')
  return parsed ? parsed.formatInternational() : e164
}

/** A sample mobile number in the country's own format, for placeholders. */
export function examplePhone(country?: string): string {
  if (!country) return ''
  try {
    return getExampleNumber(code(country)!, mobileExamples)?.formatNational() ?? ''
  } catch {
    return ''
  }
}

/**
 * The i18n key saying what is wrong with a phone field's value (the
 * international number PhoneInput gives), or null when it is valid or empty.
 */
export function phoneError(value: string): string | null {
  const v = (value ?? '').trim()
  if (!v) return null
  if (!v.startsWith('+')) return 'common.phone.errors.countryRequired'
  switch (phoneProblem(v)) {
    case null:
      return null
    case 'too_short':
      return 'common.phone.errors.tooShort'
    case 'too_long':
      return 'common.phone.errors.tooLong'
    default:
      return 'common.phone.errors.invalid'
  }
}
