import { describe, expect, it } from 'vitest'
import { formatRateBps, withholdingRateHint } from '../rentWithholding'
import type { RentWithholdingRule } from '@/types/lease'

const t = (key: string, values?: Record<string, unknown>) => `${key}:${JSON.stringify(values ?? {})}`

const rule = (rates: number[]): RentWithholdingRule => ({
  fiscal_year: 2026,
  renter_types: ['company'],
  lease_types: [],
  rates: rates.map((r, i) => ({ rate_category: `c${i}`, rate_bps: r })),
  labels: { en: 'Withheld ({rate})' },
  proofs: [],
})

describe('rent withholding', () => {
  it('formats a rate in the language style', () => {
    expect(formatRateBps(1200, 'fr')).toBe('12 %')
    expect(formatRateBps(1250, 'fr')).toBe('12,5 %')
    expect(formatRateBps(1500, 'en')).toBe('15%')
  })

  it('names the lowest and highest rate when the rate depends on the owner', () => {
    expect(withholdingRateHint(rule([1200, 1500, 1500]), 'en', t)).toBe(
      'leases.withholding.rateByOwner:{"low":"12%","high":"15%"}',
    )
    expect(withholdingRateHint(rule([1200]), 'en', t)).toBe('leases.withholding.rateOne:{"rate":"12%"}')
    expect(withholdingRateHint(null, 'en', t)).toBe('')
  })
})
