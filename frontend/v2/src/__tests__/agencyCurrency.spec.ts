import { describe, expect, it } from 'vitest'

import {
  agencyFigures,
  FALLBACK_COUNTRY,
  FALLBACK_CURRENCY,
  normalizeCountry,
  normalizeCurrency,
} from '../features/agency/useAgencyCurrency'

describe('the agency’s currency and country', () => {
  it('accepts an ISO currency in any case and rejects anything else', () => {
    expect(normalizeCurrency('xof')).toBe('XOF')
    expect(normalizeCurrency(' eur ')).toBe('EUR')
    for (const bad of ['', 'EURO', 'X1F', 'ZZZZ', '12', null, undefined, 5, {}]) {
      expect(normalizeCurrency(bad)).toBeUndefined()
    }
  })

  it('accepts a two-letter country and rejects anything else', () => {
    expect(normalizeCountry('ci')).toBe('CI')
    for (const bad of ['', 'CIV', 'C', '1A', null, undefined, 7]) {
      expect(normalizeCountry(bad)).toBeUndefined()
    }
  })

  it('uses the agency’s own values, and the fallbacks only for what is missing or invalid', () => {
    expect(agencyFigures({ id: 'a', name: 'A', currency: 'EUR', country: 'FR' })).toEqual({
      currency: 'EUR',
      country: 'FR',
    })
    // The API leaves the country out while the agency has none.
    expect(agencyFigures({ id: 'a', name: 'A', currency: 'GHS' })).toEqual({
      currency: 'GHS',
      country: FALLBACK_COUNTRY,
    })
    expect(agencyFigures({ id: 'a', name: 'A', currency: '<script>', country: 'ivory' })).toEqual({
      currency: FALLBACK_CURRENCY,
      country: FALLBACK_COUNTRY,
    })
    expect(agencyFigures(undefined)).toEqual({
      currency: FALLBACK_CURRENCY,
      country: FALLBACK_COUNTRY,
    })
  })
})
