/**
 * usePartyTitles — whether names show their title (M., Mme…) before them.
 *
 * The agency's setting "Show titles before names" (knob
 * localization.party_titles, on by default). Loaded once after sign-in and
 * kept in the shared switch of utils/partyName, so screens re-render when it
 * arrives or changes. Any failure leaves titles shown.
 */
import { configApi } from '@/services/configApi'
import { setPartyTitlesShown } from '@/utils/partyName'

export const PARTY_TITLES_KEY = 'localization.party_titles'

let cache: Promise<void> | undefined

async function fetchValue(): Promise<void> {
  try {
    const eff = await configApi.getEffective()
    const knob = eff.knobs.find((k) => k.key === PARTY_TITLES_KEY)
    setPartyTitlesShown(knob?.value !== false)
  } catch {
    setPartyTitlesShown(true)
  }
}

/** Loads the setting once; later calls share the first load. Never rejects. */
export function loadPartyTitles(): Promise<void> {
  if (!cache) cache = fetchValue()
  return cache
}

/** Reads the setting again, e.g. after the agency saved it or a new sign-in. */
export function refreshPartyTitles(): Promise<void> {
  cache = fetchValue()
  return cache
}

/** For tests: forget what was loaded. */
export function resetPartyTitlesCache(): void {
  cache = undefined
}

/** On sign-out: forget the agency's choice. */
export function resetPartyTitles(): void {
  cache = undefined
  setPartyTitlesShown(true)
}
