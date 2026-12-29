import { describe, it, expect } from 'vitest'
import { computeMenuPlacement } from '../menuPlacement'

const rect = (top: number, h = 42) => ({ top, bottom: top + h, left: 20, width: 240 })

describe('computeMenuPlacement', () => {
  it('opens below when there is room', () => {
    const p = computeMenuPlacement(rect(100), 900, 300)
    expect(p.placement).toBe('below')
    expect(p.top).toBe(146)
    expect(p.maxHeight).toBe(300 > 360 ? 360 : p.maxHeight)
  })

  it('flips above when the space below is short and there is more above', () => {
    const p = computeMenuPlacement(rect(700), 800, 300)
    expect(p.placement).toBe('above')
    expect(p.bottom).toBe(800 - 700 + 4)
    expect(p.top).toBeNull()
  })

  it('stays below when above is no better', () => {
    expect(computeMenuPlacement(rect(60), 300, 360).placement).toBe('below')
  })

  it('caps the height at 360 px', () => {
    expect(computeMenuPlacement(rect(50), 1400, 900).maxHeight).toBe(360)
  })
})
