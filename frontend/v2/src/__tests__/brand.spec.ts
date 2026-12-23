import { afterEach, describe, expect, it } from 'vitest'

import {
  applyBrand,
  BRAND_STORAGE_KEY,
  brandPalette,
  contrast,
  hideBrand,
  parseHex,
  showCachedBrand,
} from '../lib/brand'

afterEach(() => {
  applyBrand(null)
  localStorage.clear()
})

const rgb = (hex: string) => parseHex(hex)!

describe('brand colour', () => {
  it('accepts only hex colours', () => {
    expect(parseHex('#2f6b5e')).toEqual([47, 107, 94])
    expect(parseHex('#abc')).toEqual([170, 187, 204])
    for (const bad of ['teal', 'rgb(1,2,3)', '#12345', '', null, '#2f6b5e;}body{}']) {
      expect(parseHex(bad)).toBeNull()
      expect(brandPalette(bad)).toBeNull()
    }
  })

  it('keeps a readable colour as it is in light mode', () => {
    expect(brandPalette('#2f6b5e')?.light).toEqual({
      primary: '#2f6b5e',
      primaryForeground: '#ffffff',
      primaryAccent: '#2f6b5e',
    })
  })

  it('darkens a colour too light for a white page, lightens one too dark for a dark page', () => {
    const yellow = brandPalette('#ffd400')!
    expect(contrast(rgb(yellow.light.primary), [255, 255, 255])).toBeGreaterThanOrEqual(3)
    expect(yellow.light.primaryForeground).toBe('#171717')

    const black = brandPalette('#000000')!
    expect(contrast(rgb(black.dark.primary), [23, 23, 23])).toBeGreaterThanOrEqual(4.5)
  })

  it('always picks readable text on the primary colour', () => {
    for (const color of ['#2f6b5e', '#1a73e8', '#ff6b35', '#ffd400', '#7c3aed', '#ffffff']) {
      const palette = brandPalette(color)!
      for (const mode of [palette.light, palette.dark]) {
        expect(contrast(rgb(mode.primary), rgb(mode.primaryForeground))).toBeGreaterThanOrEqual(4.5)
      }
    }
  })

  it('keeps the accent readable as text on the page', () => {
    for (const color of ['#1a73e8', '#ff6b35', '#ffd400', '#ffffff', '#000000']) {
      const { light, dark } = brandPalette(color)!
      expect(contrast(rgb(light.primaryAccent), [255, 255, 255])).toBeGreaterThanOrEqual(4.5)
      expect(contrast(rgb(dark.primaryAccent), [23, 23, 23])).toBeGreaterThanOrEqual(4.5)
    }
  })

  it('applies, caches and resets the palette', () => {
    applyBrand('#7c3aed')
    const style = document.getElementById('maagi-brand')
    expect(style?.textContent).toContain('html:root{--primary:#7c3aed;')
    expect(JSON.parse(localStorage.getItem(BRAND_STORAGE_KEY)!).light.primary).toBe('#7c3aed')

    applyBrand(null)
    expect(document.getElementById('maagi-brand')).toBeNull()
    expect(localStorage.getItem(BRAND_STORAGE_KEY)).toBeNull()
  })
  it('hides the colour without forgetting it, and shows only a valid cached one', () => {
    applyBrand('#7c3aed')
    hideBrand()
    expect(document.getElementById('maagi-brand')).toBeNull()

    showCachedBrand()
    expect(document.getElementById('maagi-brand')?.textContent).toContain('--primary:#7c3aed;')

    hideBrand()
    // The last one was saved before the palette had an accent.
    const old = { primary: '#7c3aed', primaryForeground: '#ffffff' }
    const oldCache = JSON.stringify({ light: old, dark: old })
    for (const bad of ['{"light":{"primary":"red"}}', 'not json', '{}', oldCache]) {
      localStorage.setItem(BRAND_STORAGE_KEY, bad)
      showCachedBrand()
      expect(document.getElementById('maagi-brand')).toBeNull()
    }
  })
})
