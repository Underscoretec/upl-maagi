/**
 * useCountries — locale-aware country registry.
 *
 * Consolidates the 3 previously-duplicated COUNTRY_NAMES maps into one
 * composable. Tests pin:
 *  1. Every country from the OLD duplicates is still present in the new
 *     registry (regression floor).
 *  2. Lookups by ISO2 + by dial code work.
 *  3. Locale sort orders French names by French collation ("Sénégal"
 *     sorts near "S", not "S" + accented latin-1 offset).
 *  4. `+1` dial code disambiguation returns both CA and US.
 */

import { describe, it, expect } from 'vitest'
import { createI18n } from 'vue-i18n'
import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'

import { COUNTRIES, useCountries } from '../useCountries'

// ─── Fixtures ────────────────────────────────────────────────────────────────

// The exact 6 countries the 3 duplicated COUNTRY_NAMES maps carried.
// Everything below must remain resolvable — this is the regression floor.
const LEGACY_COUNTRIES = [
  { iso2: 'CI', en: "Côte d'Ivoire", fr: "Côte d'Ivoire" },
  { iso2: 'FR', en: 'France',        fr: 'France' },
  { iso2: 'GH', en: 'Ghana',         fr: 'Ghana' },
  { iso2: 'SN', en: 'Senegal',       fr: 'Sénégal' },
  { iso2: 'US', en: 'United States', fr: 'États-Unis' },
  { iso2: 'CA', en: 'Canada',        fr: 'Canada' },
]

// ─── Helpers ─────────────────────────────────────────────────────────────────

// useCountries reads i18n's active locale, so it needs a component
// context. This tiny wrapper mounts a stub that calls the composable
// and exposes its return value on the wrapper's vm.
function callComposable(locale: 'en' | 'fr' = 'en') {
  const i18n = createI18n({ legacy: false, locale, fallbackLocale: 'en', messages: {} })

  let captured!: ReturnType<typeof useCountries>
  const Component = defineComponent({
    setup() {
      captured = useCountries()
      return () => null
    },
  })
  mount(Component, { global: { plugins: [i18n] } })
  return captured
}

// ─── Registry ────────────────────────────────────────────────────────────────

describe('useCountries — registry', () => {
  it('carries every country from the old duplicated COUNTRY_NAMES maps', () => {
    for (const legacy of LEGACY_COUNTRIES) {
      const entry = COUNTRIES.find((c) => c.iso2 === legacy.iso2)
      expect(entry, `iso2=${legacy.iso2} missing from consolidated registry`).toBeDefined()
      expect(entry!.name.en).toBe(legacy.en)
      expect(entry!.name.fr).toBe(legacy.fr)
    }
  })

  it('every country has a well-formed E.164 dial code and a flag emoji', () => {
    for (const c of COUNTRIES) {
      expect(c.dialCode).toMatch(/^\+\d{1,4}$/) // + followed by 1–4 digits
      expect(c.flag.length).toBeGreaterThan(0)
    }
  })

  it('ISO2 codes are uppercase and unique', () => {
    const seen = new Set<string>()
    for (const c of COUNTRIES) {
      expect(c.iso2).toMatch(/^[A-Z]{2}$/)
      expect(seen.has(c.iso2), `duplicate iso2 ${c.iso2}`).toBe(false)
      seen.add(c.iso2)
    }
  })
})

// ─── Lookups ─────────────────────────────────────────────────────────────────

describe('useCountries — lookups', () => {
  it('getByIso returns the entry for a valid ISO2 (case-insensitive)', () => {
    const { getByIso } = callComposable()
    expect(getByIso('CI')?.dialCode).toBe('+225')
    expect(getByIso('ci')?.dialCode).toBe('+225') // lower-case works too
    expect(getByIso('FR')?.dialCode).toBe('+33')
  })

  it('getByIso returns undefined for an unknown ISO2', () => {
    const { getByIso } = callComposable()
    expect(getByIso('XX')).toBeUndefined()
  })

  it('getByDialCode returns the first country matching a dial code', () => {
    const { getByDialCode } = callComposable()
    expect(getByDialCode('+225')?.iso2).toBe('CI')
    expect(getByDialCode('+33')?.iso2).toBe('FR')
    expect(getByDialCode('+221')?.iso2).toBe('SN')
    // +1 is shared by US and CA — getByDialCode returns exactly one;
    // callers needing disambiguation use getAllByDialCode.
    expect(getByDialCode('+1')?.iso2).toMatch(/^(CA|US)$/)
  })

  it('getByDialCode returns undefined for an unknown dial code', () => {
    const { getByDialCode } = callComposable()
    expect(getByDialCode('+999')).toBeUndefined()
  })

  it('getAllByDialCode returns every country matching a shared dial code', () => {
    const { getAllByDialCode } = callComposable()
    const plus1 = getAllByDialCode('+1')
    const iso2s = plus1.map((c) => c.iso2).sort()
    expect(iso2s).toEqual(['CA', 'US'])

    // Non-shared dial codes still work.
    expect(getAllByDialCode('+225').map((c) => c.iso2)).toEqual(['CI'])
  })
})

// ─── Sort ────────────────────────────────────────────────────────────────────

describe('useCountries — locale-aware sort', () => {
  it('sortedCountries orders by localized name in English', () => {
    const { sortedCountries } = callComposable('en')
    const names = sortedCountries.value.map((c) => c.name.en)
    const sortedCopy = [...names].sort((a, b) =>
      new Intl.Collator('en-US', { sensitivity: 'base' }).compare(a, b),
    )
    expect(names).toEqual(sortedCopy)
    // Sanity: 'Algeria' (A) comes before 'United States' (U)
    expect(names.indexOf('Algeria')).toBeLessThan(names.indexOf('United States'))
  })

  it('sortedCountries orders by localized name in French (accent folding)', () => {
    const { sortedCountries } = callComposable('fr')
    const names = sortedCountries.value.map((c) => c.name.fr)
    // "Égypte" folds to "E" — should sort near other E-initial names,
    // NOT at the very end (which is where naive ASCII sort would put
    // it because È is 0xC8, well past the ASCII letter range).
    const egyptIdx = names.indexOf('Égypte')
    const spainIdx = names.indexOf('Espagne') // also E-initial
    expect(egyptIdx).toBeGreaterThan(-1)
    expect(Math.abs(egyptIdx - spainIdx)).toBeLessThan(5)
  })
})

// ─── Display ─────────────────────────────────────────────────────────────────

describe('useCountries — displayName', () => {
  it('returns the English name when locale=en', () => {
    const { displayName, getByIso } = callComposable('en')
    expect(displayName(getByIso('SN'))).toBe('Senegal')
    expect(displayName(getByIso('CI'))).toBe("Côte d'Ivoire")
  })

  it('returns the French name when locale=fr', () => {
    const { displayName, getByIso } = callComposable('fr')
    expect(displayName(getByIso('SN'))).toBe('Sénégal')
    expect(displayName(getByIso('US'))).toBe('États-Unis')
  })

  it('returns "—" when country is undefined (unknown ISO2)', () => {
    const { displayName, getByIso } = callComposable()
    expect(displayName(getByIso('XX'))).toBe('—')
  })

  it('respects an explicit locale argument over the i18n active locale', () => {
    const { displayName, getByIso } = callComposable('en')
    expect(displayName(getByIso('SN'), 'fr')).toBe('Sénégal')
  })
})
