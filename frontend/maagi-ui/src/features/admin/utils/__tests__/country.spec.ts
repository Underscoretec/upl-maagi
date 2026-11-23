import { describe, it, expect } from 'vitest'
import { countryFlag, countryName } from '../country'

describe('country util', () => {
  it('countryFlag maps alpha-2 codes to regional-indicator emoji', () => {
    expect(countryFlag('CI')).toBe('🇨🇮')
    expect(countryFlag('fr')).toBe('🇫🇷') // case-insensitive
    expect(countryFlag('SN')).toBe('🇸🇳')
  })

  it('countryFlag returns empty string for non-alpha-2 input', () => {
    expect(countryFlag('cote_d_ivoire')).toBe('')
    expect(countryFlag('')).toBe('')
    expect(countryFlag('USA')).toBe('')
  })

  it('countryName resolves a localized country name, falling back to the code', () => {
    expect(countryName('FR', 'en')).toBe('France')
    expect(countryName('CI', 'en')).toMatch(/Ivoire|Ivory Coast/)
    // Unknown / non-alpha-2 falls back to the raw input.
    expect(countryName('cote_d_ivoire', 'en')).toBe('cote_d_ivoire')
  })

  it('countryName honours locale', () => {
    // Côte d'Ivoire is the French name; English is "Côte d'Ivoire" or "Ivory Coast".
    expect(countryName('DE', 'fr')).toBe('Allemagne')
    expect(countryName('DE', 'en')).toBe('Germany')
  })
})
