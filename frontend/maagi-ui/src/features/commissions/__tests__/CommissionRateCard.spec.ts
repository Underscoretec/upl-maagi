import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const { mockList, mockCreate, mockRemove, mockEffective, perms } = vi.hoisted(() => ({
  mockList: vi.fn(),
  mockCreate: vi.fn(),
  mockRemove: vi.fn(),
  mockEffective: vi.fn(),
  perms: { canWrite: true },
}))

vi.mock('@/services/commissionRuleApi', () => {
  class CommissionRuleApiError extends Error {
    code: string
    status: number
    constructor(code: string, message: string, status: number) {
      super(message)
      this.code = code
      this.status = status
    }
  }
  return {
    CommissionRuleApiError,
    commissionRuleApi: {
      list: mockList,
      create: mockCreate,
      remove: mockRemove,
      effective: mockEffective,
    },
  }
})

vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({
    hasPermission: (resource: string, action: string) =>
      perms.canWrite && action === 'write' && (resource === 'leases' || resource === 'commissions'),
    isAgencyAdmin: { value: false },
    isSystemAdmin: { value: false },
  }),
}))

vi.mock('@/utils/currency', async (orig) => ({
  ...(await orig<typeof import('@/utils/currency')>()),
  getDefaultCurrency: () => 'XOF',
}))

const messages: Record<string, string> = {
  'commissions.card.source.none': 'No commission set',
  'commissions.card.source.agency': 'Agency default',
  'commissions.card.source.own.lease': 'Set on this lease',
  'commissions.card.source.from.engagement': 'From the engagement',
  'commissions.card.confirmRemove': 'Remove this rate?',
  'commissions.errors.COMMISSION_RULE_RATE_REQUIRED': 'Enter a commission rate',
}
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k: string, p?: Record<string, string>) =>
      (messages[k] ?? k) + (p ? ` ${JSON.stringify(p)}` : ''),
    te: (k: string) => k in messages,
  }),
}))

import CommissionRateCard from '../components/CommissionRateCard.vue'

const baseRule = {
  id: 'r1',
  scope: 'lease',
  scopeId: 'L1',
  kind: 'management',
  calcType: 'percentage',
  ratePercent: 7,
  basis: 'rent',
  trigger: 'payment',
  createdAt: '',
  updatedAt: '',
  version: 1,
}

function mountCard() {
  return mount(CommissionRateCard, {
    props: { scope: 'lease', scopeId: 'L1', chain: { leaseId: 'L1', propertyId: 'P1' } },
  })
}

describe('CommissionRateCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    perms.canWrite = true
    mockList.mockResolvedValue([])
    mockEffective.mockResolvedValue(null)
    mockCreate.mockResolvedValue(baseRule)
    mockRemove.mockResolvedValue(undefined)
  })

  it('says "No commission set" when nothing applies', async () => {
    const w = mountCard()
    await flushPromises()
    expect(w.get('[data-testid="commission-effective-source"]').text()).toBe('No commission set')
    expect(mockList).toHaveBeenCalledWith(
      expect.objectContaining({ scope: 'lease', scopeId: 'L1', includeExpired: true }),
    )
    expect(mockEffective).toHaveBeenCalledWith(
      expect.objectContaining({ leaseId: 'L1', propertyId: 'P1', kind: 'management' }),
    )
  })

  it('shows the rate and its source in plain words', async () => {
    mockList.mockResolvedValue([baseRule])
    mockEffective.mockResolvedValue(baseRule)
    const w = mountCard()
    await flushPromises()
    expect(w.get('[data-testid="commission-effective-value"]').text()).toBe('7%')
    expect(w.get('[data-testid="commission-effective-source"]').text()).toBe('Set on this lease')
  })

  it('shows an inherited source when the rule comes from another level', async () => {
    mockEffective.mockResolvedValue({ ...baseRule, scope: 'engagement', scopeId: 'E1' })
    const w = mountCard()
    await flushPromises()
    expect(w.get('[data-testid="commission-effective-source"]').text()).toBe('From the engagement')
  })

  it('first rate defaults to all periods and sends no effective_from', async () => {
    const w = mountCard()
    await flushPromises()
    await w.get('[data-testid="commission-set-button"]').trigger('click')
    expect((w.get('[data-testid="commission-all-periods"]').element as HTMLInputElement).checked).toBe(true)
    expect(w.find('[data-testid="commission-from"]').exists()).toBe(false)
    await w.get('[data-testid="commission-rate"]').setValue(5)
    await w.get('[data-testid="commission-rate-form"]').trigger('submit')
    await flushPromises()
    expect(mockCreate).toHaveBeenCalledTimes(1)
    const sent = mockCreate.mock.calls[0][0]
    expect(sent).toMatchObject({
      scope: 'lease',
      scopeId: 'L1',
      kind: 'management',
      calcType: 'percentage',
      ratePercent: 5,
    })
    expect(sent.effectiveFrom).toBeUndefined()
  })

  it('a change on a target with a rule asks for a From date (default today) and sends it', async () => {
    mockList.mockResolvedValue([baseRule])
    const w = mountCard()
    await flushPromises()
    await w.get('[data-testid="commission-set-button"]').trigger('click')
    expect(w.find('[data-testid="commission-all-periods"]').exists()).toBe(false)
    const from = w.get('[data-testid="commission-from"]')
    expect((from.element as HTMLInputElement).value).toMatch(/^\d{4}-\d{2}-\d{2}$/)
    await from.setValue('2026-12-01')
    await w.get('[data-testid="commission-rate"]').setValue(8)
    await w.get('[data-testid="commission-rate-form"]').trigger('submit')
    await flushPromises()
    expect(mockCreate.mock.calls[0][0].effectiveFrom).toBe('2026-12-01T00:00:00Z')
  })

  it('converts a fixed amount to minor units for the currency', async () => {
    const w = mountCard()
    await flushPromises()
    await w.get('[data-testid="commission-set-button"]').trigger('click')
    await w.get('[data-testid="commission-calc-type"]').setValue('fixed')
    await w.get('[data-testid="commission-amount"]').setValue(1500)
    await w.get('[data-testid="commission-currency"]').setValue('USD')
    await w.get('[data-testid="commission-rate-form"]').trigger('submit')
    await flushPromises()
    expect(mockCreate.mock.calls[0][0].amount).toEqual({ amount: 150000, currency: 'USD' })
  })

  it('validates the rate locally', async () => {
    const w = mountCard()
    await flushPromises()
    await w.get('[data-testid="commission-set-button"]').trigger('click')
    await w.get('[data-testid="commission-rate-form"]').trigger('submit')
    expect(w.get('[data-testid="commission-form-error"]').text()).toBe('Enter a commission rate')
    expect(mockCreate).not.toHaveBeenCalled()
  })

  it('removes a rule only after an inline confirmation', async () => {
    mockList.mockResolvedValue([baseRule])
    const w = mountCard()
    await flushPromises()
    await w.get('[data-testid="commission-remove-r1"]').trigger('click')
    expect(mockRemove).not.toHaveBeenCalled()
    expect(w.text()).toContain('Remove this rate?')
    await w.get('[data-testid="commission-remove-confirm-r1"]').trigger('click')
    await flushPromises()
    expect(mockRemove).toHaveBeenCalledWith('r1')
  })

  it('hides every edit control without write permission', async () => {
    perms.canWrite = false
    mockList.mockResolvedValue([baseRule])
    const w = mountCard()
    await flushPromises()
    expect(w.find('[data-testid="commission-set-button"]').exists()).toBe(false)
    expect(w.find('[data-testid="commission-remove-r1"]').exists()).toBe(false)
    expect(w.find('[data-testid="commission-row-r1"]').exists()).toBe(true)
  })
})
