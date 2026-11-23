import { describe, it, expect, vi, beforeEach } from 'vitest'
import { commissionRuleApi, CommissionRuleApiError } from '../commissionRuleApi'

vi.mock('../apiClient', () => ({
  apiClient: {
    get: vi.fn(),
    post: vi.fn(),
    patch: vi.fn(),
    delete: vi.fn(),
  },
  handleApiResponse: vi.fn(),
}))

describe('commissionRuleApi', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>
  let handleApiResponseMock: ReturnType<typeof vi.fn>

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('../apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
    handleApiResponseMock = mod.handleApiResponse as ReturnType<typeof vi.fn>
  })

  it('create maps camelCase input → snake_case wire and wire → camelCase result', async () => {
    apiClientMock.post.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      id: 'rule-1',
      scope: 'unit',
      scope_id: 'unit-9',
      kind: 'management',
      calc_type: 'percentage',
      rate_percent: 15,
      basis: 'monthly_rent',
      trigger: 'per_period',
      created_at: '2026-06-01T00:00:00Z',
      updated_at: '2026-06-01T00:00:00Z',
      version: 0,
    })

    const created = await commissionRuleApi.create({
      scope: 'unit',
      scopeId: 'unit-9',
      calcType: 'percentage',
      ratePercent: 15,
    })

    expect(apiClientMock.post).toHaveBeenCalledWith('/commission-rules', {
      scope: 'unit',
      scope_id: 'unit-9',
      calc_type: 'percentage',
      rate_percent: 15,
    })
    expect(created.scopeId).toBe('unit-9')
    expect(created.calcType).toBe('percentage')
    expect(created.ratePercent).toBe(15)
  })

  it('list maps the array and forwards filters', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue([
      {
        id: 'r1',
        scope: 'lease',
        scope_id: 'l1',
        kind: 'management',
        calc_type: 'fixed',
        amount: { amount: 50000, currency: 'XOF' },
        basis: 'flat',
        trigger: 'per_period',
        created_at: 'x',
        updated_at: 'x',
        version: 1,
      },
    ])

    const rules = await commissionRuleApi.list({ scope: 'lease', includeExpired: true })

    expect(apiClientMock.get).toHaveBeenCalledWith('/commission-rules', {
      params: { scope: 'lease', scope_id: undefined, kind: undefined, include_expired: 'true' },
    })
    expect(rules).toHaveLength(1)
    expect(rules[0].calcType).toBe('fixed')
    expect(rules[0].amount).toEqual({ amount: 50000, currency: 'XOF' })
  })

  it('effective returns null when no rule is authored', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue(null)
    const rule = await commissionRuleApi.effective({ leaseId: 'l1' })
    expect(rule).toBeNull()
  })

  it('surfaces the backend error code on failure', async () => {
    apiClientMock.post.mockRejectedValue({
      response: { status: 400, data: { code: 'COMMISSION_RULE_RATE_REQUIRED', message: 'rate required' } },
    })
    await expect(
      commissionRuleApi.create({ scope: 'lease', scopeId: 'l1', calcType: 'percentage' }),
    ).rejects.toMatchObject({ code: 'COMMISSION_RULE_RATE_REQUIRED', status: 400 })
    await expect(
      commissionRuleApi.create({ scope: 'lease', scopeId: 'l1', calcType: 'percentage' }),
    ).rejects.toBeInstanceOf(CommissionRuleApiError)
  })
})
