import { describe, it, expect, vi, beforeEach } from 'vitest'

const effective = vi.fn()
const getByProperty = vi.fn()
vi.mock('@/services/commissionRuleApi', () => ({
  commissionRuleApi: { effective: (...a: unknown[]) => effective(...a) },
}))
vi.mock('@/services/engagementApi', () => ({
  engagementApi: { getByProperty: (...a: unknown[]) => getByProperty(...a) },
}))

import { engagementCommission, resolveCommissionDefault } from '../commissionDefault'

const eng = (over: Record<string, unknown>) => ({ engagement_type: 'rental', status: 'active', ...over })

describe('resolveCommissionDefault', () => {
  beforeEach(() => vi.clearAllMocks())

  it('prefers an authored rule', async () => {
    effective.mockResolvedValue({ calcType: 'percentage', ratePercent: 8 })
    expect(await resolveCommissionDefault({ propertyId: 'p', currency: 'XOF' })).toEqual({
      type: 'percent',
      value: 8,
      source: 'rule',
    })
    expect(getByProperty).not.toHaveBeenCalled()
  })

  it('falls back to the active rental engagement percent when no rule exists', async () => {
    effective.mockResolvedValue(null)
    getByProperty.mockResolvedValue([
      eng({ engagement_type: 'tax', commission_type: 'percent', commission_rate: 3 }),
      eng({ commission_type: 'percent', commission_rate: 10 }),
    ])
    expect(await resolveCommissionDefault({ propertyId: 'p', currency: 'XOF' })).toEqual({
      type: 'percent',
      value: 10,
      source: 'engagement',
    })
  })

  it('maps a fixed engagement commission from minor units', async () => {
    effective.mockResolvedValue(null)
    getByProperty.mockResolvedValue([
      eng({ commission_type: 'fixed', commission_amount: { amount: 50000, currency: 'XOF' } }),
    ])
    expect(await resolveCommissionDefault({ propertyId: 'p', currency: 'XOF' })).toMatchObject({
      type: 'fixed',
      value: 50000,
    })
    expect(
      engagementCommission([eng({ commission_type: 'fixed', commission_amount: 70000 })], 'XOF'),
    ).toMatchObject({ type: 'fixed', value: 70000 })
  })

  it('returns null (not set) without a rule or an active rental engagement with a commission', async () => {
    effective.mockResolvedValue(null)
    getByProperty.mockResolvedValue([
      eng({ status: 'paused', commission_type: 'percent', commission_rate: 10 }),
      eng({ commission_type: 'percent', commission_rate: null }),
    ])
    expect(await resolveCommissionDefault({ propertyId: 'p', currency: 'XOF' })).toBeNull()
    getByProperty.mockResolvedValue(null)
    expect(await resolveCommissionDefault({ propertyId: 'p', currency: 'XOF' })).toBeNull()
  })

  it('treats failing lookups as not set', async () => {
    effective.mockRejectedValue(new Error('x'))
    getByProperty.mockRejectedValue(new Error('y'))
    expect(await resolveCommissionDefault({ propertyId: 'p', currency: 'XOF' })).toBeNull()
  })
})
