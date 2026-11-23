import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const { mockList, mockCreate, admin } = vi.hoisted(() => ({
  mockList: vi.fn(),
  mockCreate: vi.fn(),
  admin: { value: true },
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
  return { CommissionRuleApiError, commissionRuleApi: { list: mockList, create: mockCreate } }
})

vi.mock('@/composables/useRolePermissions', () => ({
  useRolePermissions: () => ({
    isAgencyAdmin: { get value() { return admin.value } },
    isSystemAdmin: { value: false },
    hasPermission: () => false,
  }),
}))

const messages: Record<string, string> = {
  'commissions.errors.COMMISSION_RULE_AGENCY_DEFAULT_ADMIN_ONLY': 'Only an agency administrator can change it.',
}
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k: string, p?: Record<string, string>) =>
      (messages[k] ?? k) + (p ? ` ${JSON.stringify(p)}` : ''),
    te: (k: string) => k in messages,
  }),
}))

import AgencyDefaultCommissionCard from '../AgencyDefaultCommissionCard.vue'
import { CommissionRuleApiError } from '@/services/commissionRuleApi'

const rule = (over: Record<string, unknown>) => ({
  id: 'x',
  scope: 'tenant',
  kind: 'management',
  calcType: 'percentage',
  ratePercent: 5,
  basis: 'rent',
  trigger: 'payment',
  createdAt: '',
  updatedAt: '',
  version: 1,
  ...over,
})

describe('AgencyDefaultCommissionCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    admin.value = true
    mockList.mockResolvedValue([])
    mockCreate.mockResolvedValue(rule({}))
  })

  it('loads only agency-default rules, including expired ones', async () => {
    mount(AgencyDefaultCommissionCard)
    await flushPromises()
    expect(mockList).toHaveBeenCalledWith(
      expect.objectContaining({ scope: 'tenant', kind: 'management', includeExpired: true }),
    )
  })

  it('shows the rate in effect and the history newest first', async () => {
    mockList.mockResolvedValue([
      rule({ id: 'old', ratePercent: 4, effectiveTo: '2020-12-31T00:00:00Z' }),
      rule({ id: 'new', ratePercent: 6, effectiveFrom: '2021-01-01T00:00:00Z' }),
    ])
    const w = mount(AgencyDefaultCommissionCard)
    await flushPromises()
    expect(w.get('[data-testid="agency-default-current"]').text()).toBe('6%')
    const rows = w.findAll('li')
    expect(rows[0].attributes('data-testid')).toBe('commission-row-new')
    expect(rows[1].attributes('data-testid')).toBe('commission-row-old')
  })

  it('first default applies to all periods (no effective_from)', async () => {
    const w = mount(AgencyDefaultCommissionCard)
    await flushPromises()
    expect(w.find('[data-testid="agency-default-none"]').exists()).toBe(true)
    await w.get('[data-testid="agency-default-change"]').trigger('click')
    await w.get('[data-testid="commission-rate"]').setValue(5)
    await w.get('[data-testid="commission-rate-form"]').trigger('submit')
    await flushPromises()
    const sent = mockCreate.mock.calls[0][0]
    expect(sent).toMatchObject({ scope: 'tenant', scopeId: null, kind: 'management', ratePercent: 5 })
    expect(sent.effectiveFrom).toBeUndefined()
  })

  it('changing an existing default sends the From date', async () => {
    mockList.mockResolvedValue([rule({ id: 'a' })])
    const w = mount(AgencyDefaultCommissionCard)
    await flushPromises()
    await w.get('[data-testid="agency-default-change"]').trigger('click')
    await w.get('[data-testid="commission-from"]').setValue('2027-01-01')
    await w.get('[data-testid="commission-rate"]').setValue(7)
    await w.get('[data-testid="commission-rate-form"]').trigger('submit')
    await flushPromises()
    expect(mockCreate.mock.calls[0][0].effectiveFrom).toBe('2027-01-01T00:00:00Z')
  })

  it('shows the localized message on the admin-only 403', async () => {
    mockCreate.mockRejectedValue(
      new CommissionRuleApiError('COMMISSION_RULE_AGENCY_DEFAULT_ADMIN_ONLY', 'raw', 403),
    )
    const w = mount(AgencyDefaultCommissionCard)
    await flushPromises()
    await w.get('[data-testid="agency-default-change"]').trigger('click')
    await w.get('[data-testid="commission-rate"]').setValue(5)
    await w.get('[data-testid="commission-rate-form"]').trigger('submit')
    await flushPromises()
    expect(w.get('[data-testid="commission-form-error"]').text()).toBe(
      'Only an agency administrator can change it.',
    )
  })
})
