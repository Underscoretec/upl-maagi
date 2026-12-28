import { describe, expect, it } from 'vitest'

import { initials } from '../features/owners/display'
import { initialsOf } from '../lib/initials'
import { formatPhone } from '../lib/phone'

describe('avatar initials', () => {
  it('skips words that are not names', () => {
    expect(initialsOf('Iyer & Menon Associates')).toBe('IM')
    expect(initials('Priya & Arjun Nair')).toBe('PA')
    expect(initialsOf('Galerie – Treichville')).toBe('GT')
  })
  it('keeps names as they were', () => {
    expect(initialsOf('Awa Koné')).toBe('AK')
    expect(initials('Élodie Ouattara')).toBe('ÉO')
    expect(initialsOf('3F Holdings')).toBe('3H')
    expect(initialsOf('&')).toBe('?')
    expect(initialsOf('')).toBe('?')
  })
})

describe('phone display', () => {
  it('shows stored numbers in international format', () => {
    expect(formatPhone('+2250707123456')).toBe('+225 07 07 12 3456')
    expect(formatPhone('+919876543210')).toBe('+91 98765 43210')
  })
  it('leaves a number it cannot read unchanged', () => {
    expect(formatPhone('not a phone')).toBe('not a phone')
  })
})
