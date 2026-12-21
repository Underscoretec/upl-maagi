/**
 * usePhoneDefaults — where phone fields start from: the dial code for numbers
 * typed without one, and the countries listed first in the picker.
 *
 * Signed in: the agency's defaults (its country pack). Before sign-in: the
 * platform's. Loaded once per page and shared by every field.
 */
import { ref, type Ref } from 'vue'
import { customizationsApi, type PhoneDefaults } from '@/services/customizationsApi'

const EMPTY: PhoneDefaults = { dial_code: '', preferred_countries: [] }
const LAST_SIGN_IN_COUNTRY_KEY = 'maagi_sign_in_phone_country'

const cache: Record<'agency' | 'platform', Promise<PhoneDefaults> | undefined> = { agency: undefined, platform: undefined }

function load(scope: 'agency' | 'platform'): Promise<PhoneDefaults> {
  if (!cache[scope]) {
    const request = scope === 'agency' ? customizationsApi.getPhoneDefaults() : customizationsApi.getPublicPhoneDefaults()
    // A failed read leaves the fields without a default (people type +…), and
    // is tried again by the next field that asks.
    cache[scope] = request.catch(() => {
      cache[scope] = undefined
      return EMPTY
    })
  }
  return cache[scope]!
}

export function usePhoneDefaults(scope: 'agency' | 'platform' = 'agency'): {
  defaults: Ref<PhoneDefaults>
  ready: Promise<PhoneDefaults>
} {
  const defaults = ref<PhoneDefaults>(EMPTY)
  const ready = load(scope).then((d) => {
    defaults.value = d
    return d
  })
  return { defaults, ready }
}

/** For tests: forget what was loaded. */
export function resetPhoneDefaultsCache(): void {
  cache.agency = undefined
  cache.platform = undefined
}

/** The country of the last phone sign-in on this device (ISO 3166), if any. */
export function lastSignInPhoneCountry(): string | undefined {
  try {
    return localStorage.getItem(LAST_SIGN_IN_COUNTRY_KEY) || undefined
  } catch {
    return undefined
  }
}

export function rememberSignInPhoneCountry(country: string | undefined): void {
  if (!country) return
  try {
    localStorage.setItem(LAST_SIGN_IN_COUNTRY_KEY, country.toUpperCase())
  } catch {
    // Private windows and blocked storage: nothing to remember, sign-in still works.
  }
}
