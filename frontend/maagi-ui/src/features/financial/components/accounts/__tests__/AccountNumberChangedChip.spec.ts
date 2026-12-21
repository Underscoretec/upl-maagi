/**
 * "Account number changed on …": shown for 30 days after a number change, never blocking, with a
 * way to see the account's history.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const api = vi.hoisted(() => ({ history: vi.fn().mockResolvedValue([]) }))
vi.mock('@/services/paymentDestinationApi', () => ({ paymentDestinationApi: api }))

import AccountNumberChangedChip from '../AccountNumberChangedChip.vue'
import { numberChangedRecently, accountNumberTail, maskTail } from '../accountHistory'

const DAY = 86400000

describe('numberChangedRecently', () => {
  const now = new Date('2026-12-13T12:00:00Z')
  it('is true within 30 days of the change only', () => {
    expect(numberChangedRecently('2026-12-01T09:00:00Z', now)).toBe(true)
    expect(numberChangedRecently(new Date(now.getTime() - 30 * DAY).toISOString(), now)).toBe(true)
    expect(numberChangedRecently(new Date(now.getTime() - 31 * DAY).toISOString(), now)).toBe(false)
    expect(numberChangedRecently(null, now)).toBe(false)
    expect(numberChangedRecently('not a date', now)).toBe(false)
  })
})

describe('accountNumberTail', () => {
  it('masks the number money goes to, keeping a value the API already masked', () => {
    expect(maskTail('0033 9509 0008')).toBe('••••0008')
    expect(maskTail('74')).toBe('••')
    expect(accountNumberTail({ destinationKind: 'bank_transfer', details: { account_number: '••••0008' } })).toBe('••••0008')
    expect(accountNumberTail({ destinationKind: 'mobile_money', details: { phone: '+2250700001234' } })).toBe('••••1234')
    expect(accountNumberTail({ destinationKind: 'cash_pickup', details: { phone: '+2250700001234' } })).toBe('')
  })
})

describe('AccountNumberChangedChip', () => {
  it('shows the date of a recent change and opens the history', async () => {
    const w = mount(AccountNumberChangedChip, {
      props: { accountId: 'acc-1', numberChangedAt: new Date(Date.now() - 3 * DAY).toISOString(), title: 'SGBCI' },
      attachTo: document.body,
    })
    expect(w.find('[data-testid="account-number-changed"]').exists()).toBe(true)
    expect(document.querySelector('[data-testid="account-history-dialog"]')).toBeNull()

    await w.get('[data-testid="account-number-changed-history"]').trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="account-history-dialog"]')).not.toBeNull()
    expect(api.history).toHaveBeenCalledWith('acc-1')
    w.unmount()
  })

  it('shows nothing for an old change or none', () => {
    const old = mount(AccountNumberChangedChip, { props: { accountId: 'acc-1', numberChangedAt: new Date(Date.now() - 45 * DAY).toISOString() } })
    expect(old.find('[data-testid="account-number-changed"]').exists()).toBe(false)
    const none = mount(AccountNumberChangedChip, { props: { accountId: 'acc-1', numberChangedAt: null } })
    expect(none.find('[data-testid="account-number-changed"]').exists()).toBe(false)
  })
})
