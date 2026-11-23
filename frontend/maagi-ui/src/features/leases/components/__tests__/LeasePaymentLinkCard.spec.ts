import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const { mockList, mockIssue, mockRevoke } = vi.hoisted(() => ({
  mockList: vi.fn(),
  mockIssue: vi.fn(),
  mockRevoke: vi.fn(),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      key === 'payLink.agency.errors.payment_link_no_recipient' ? 'Localized: no recipient'
        : params ? `${key}(${JSON.stringify(params)})` : key,
    locale: { value: 'en' },
  }),
}))
vi.mock('@/composables/useRolePermissions', () => ({ useRolePermissions: () => ({ hasPermission: () => true }) }))
vi.mock('@/features/renters/services/paymentLinkApi', () => ({
  default: { list: mockList, issue: mockIssue, revoke: mockRevoke },
}))

import LeasePaymentLinkCard from '../LeasePaymentLinkCard.vue'

const ACTIVE = {
  id: 'l1', state: 'active', channel: 'sms', sent_to: '•••• 56', created_at: '2026-11-15T10:00:00Z',
  expires_at: '2026-11-18T10:00:00Z', opened_at: '2026-11-15T11:00:00Z',
}

describe('LeasePaymentLinkCard', () => {
  beforeEach(() => {
    mockList.mockReset().mockResolvedValue([ACTIVE])
    mockIssue.mockReset()
    mockRevoke.mockReset().mockResolvedValue(undefined)
  })

  it('shows the latest link: state, masked recipient, opened', async () => {
    const w = mount(LeasePaymentLinkCard, { props: { leaseId: 'lease-1' } })
    await flushPromises()
    expect(mockList).toHaveBeenCalledWith('lease-1')
    expect(w.find('[data-testid="plc-state-active"]').exists()).toBe(true)
    expect(w.find('[data-testid="plc-latest"]').text()).toContain('•••• 56')
    expect(w.find('[data-testid="plc-opened"]').text()).toContain('payLink.agency.opened')
  })

  it('sends by the chosen channel and confirms with the masked recipient', async () => {
    mockIssue.mockResolvedValue({ id: 'l2', url: 'https://app/pay/x', channel: 'email', sent_to: 'a•••@example.com' })
    const w = mount(LeasePaymentLinkCard, { props: { leaseId: 'lease-1' } })
    await flushPromises()
    await w.find('[data-testid="plc-channel"]').setValue('email')
    await w.find('[data-testid="plc-send"]').trigger('click')
    await flushPromises()
    expect(mockIssue).toHaveBeenCalledWith('lease-1', 'email')
    expect(w.find('[data-testid="plc-message"]').text()).toContain('a•••@example.com')
    expect(w.find('[data-testid="plc-copy"]').exists()).toBe(false)
  })

  it('shows a link to copy only for "link to copy"', async () => {
    mockIssue.mockResolvedValue({ id: 'l3', url: 'https://app/pay/abc', channel: 'none' })
    const w = mount(LeasePaymentLinkCard, { props: { leaseId: 'lease-1' } })
    await flushPromises()
    await w.find('[data-testid="plc-channel"]').setValue('none')
    await w.find('[data-testid="plc-send"]').trigger('click')
    await flushPromises()
    expect((w.find('[data-testid="plc-copy-url"]').element as HTMLInputElement).value).toBe('https://app/pay/abc')
  })

  it('localizes a backend error code', async () => {
    mockIssue.mockRejectedValue(Object.assign(new Error('x'), { code: 'payment_link_no_recipient' }))
    const w = mount(LeasePaymentLinkCard, { props: { leaseId: 'lease-1' } })
    await flushPromises()
    await w.find('[data-testid="plc-send"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="plc-message"]').text()).toBe('Localized: no recipient')
  })

  it('withdraws the active link', async () => {
    const w = mount(LeasePaymentLinkCard, { props: { leaseId: 'lease-1' } })
    await flushPromises()
    mockList.mockResolvedValue([{ ...ACTIVE, state: 'revoked' }])
    await w.find('[data-testid="plc-revoke"]').trigger('click')
    await flushPromises()
    expect(mockRevoke).toHaveBeenCalledWith('l1')
    expect(w.find('[data-testid="plc-state-revoked"]').exists()).toBe(true)
  })
})
