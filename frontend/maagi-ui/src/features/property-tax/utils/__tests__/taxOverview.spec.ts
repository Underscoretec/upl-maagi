import { describe, it, expect } from 'vitest'
import { defaultYear } from '../taxOverview'

describe('tax overview', () => {
  const now = new Date('2026-12-10T00:00:00Z')

  it('opens on the latest opened year up to this one', () => {
    expect(defaultYear([2025, 2026, 2027], now)).toBe(2026)
    expect(defaultYear([2027], now)).toBe(2026)
    expect(defaultYear([2024], now)).toBe(2024)
  })
})
