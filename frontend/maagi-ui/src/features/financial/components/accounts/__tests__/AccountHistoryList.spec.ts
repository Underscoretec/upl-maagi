/**
 * An account's history: newest first, who and when, what happened, and each changed field's old
 * and new value with its name translated; masked numbers are shown as they are.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const api = vi.hoisted(() => ({ history: vi.fn() }))
vi.mock('@/services/paymentDestinationApi', () => ({ paymentDestinationApi: api }))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, values?: Record<string, unknown>) => (values ? `${key}(${Object.values(values).join('|')})` : key),
    te: (key: string) => !key.endsWith('.unknown_field') && !key.includes('verificationMethods.weird'),
    locale: { value: 'en' },
  }),
}))

import AccountHistoryList from '../AccountHistoryList.vue'

const H = 'paymentAccounts.history'

describe('AccountHistoryList', () => {
  beforeEach(() => { api.history.mockReset() })

  it('lists the entries newest first with who, what and the changed fields', async () => {
    api.history.mockResolvedValue([
      { id: 'c1', action: 'created', changedBy: 'u1', changedByName: 'Awa Koné', changedAt: '2026-12-01T10:00:00Z',
        changes: { account_number: { from: null, to: '••••0008' }, label: { from: null, to: 'SGBCI' }, bank_id: { from: null, to: 'uuid' } } },
      { id: 'c3', action: 'viewed', changedBy: 'u2', changedByName: '', changedAt: '2026-12-10T10:00:00Z', changes: {} },
      { id: 'c2', action: 'updated', changedBy: 'u1', changedByName: 'Awa Koné', changedAt: '2026-12-05T10:00:00Z',
        changes: { account_number: { from: '••••0008', to: '••••1234' }, is_primary: { from: true, to: false } } },
    ])
    const w = mount(AccountHistoryList, { props: { accountId: 'acc-1' } })
    await flushPromises()

    expect(api.history).toHaveBeenCalledWith('acc-1')
    const entries = w.findAll('li[data-testid^="account-history-entry-"]')
    expect(entries.map(e => e.attributes('data-testid'))).toEqual([
      'account-history-entry-c3', 'account-history-entry-c2', 'account-history-entry-c1',
    ])

    // A view: no fields, and an unknown name falls back to "A team member".
    expect(entries[0].get('[data-testid="account-history-action"]').text()).toBe(`${H}.actions.viewed`)
    expect(entries[0].get('[data-testid="account-history-by"]').text()).toContain(`${H}.someone`)
    expect(entries[0].find('dl').exists()).toBe(false)

    // An edit: old → new, masked values as they are, booleans translated.
    expect(entries[1].get('[data-testid="account-history-action"]').text()).toBe(`${H}.actions.updated`)
    expect(entries[1].get('[data-testid="account-history-by"]').text()).toContain('Awa Koné')
    const number = entries[1].get('[data-testid="account-history-change-account_number"]').text()
    expect(number).toContain('••••0008')
    expect(number).toContain('→')
    expect(number).toContain('••••1234')
    expect(entries[1].text()).toContain(`${H}.fields.account_number`)
    expect(entries[1].get('[data-testid="account-history-change-is_primary"]').text()).toContain(`${H}.yes`)

    // A creation lists the values it started with; internal ids are not shown.
    expect(entries[2].get('[data-testid="account-history-change-account_number"]').text()).toBe('••••0008')
    expect(entries[2].find('[data-testid="account-history-change-bank_id"]').exists()).toBe(false)
  })

  it('says when there is nothing, and when it cannot load', async () => {
    api.history.mockResolvedValue(null)
    const w = mount(AccountHistoryList, { props: { accountId: 'acc-1' } })
    await flushPromises()
    expect(w.find('[data-testid="account-history-empty"]').exists()).toBe(true)

    api.history.mockRejectedValue(new Error('500'))
    const failed = mount(AccountHistoryList, { props: { accountId: 'acc-2' } })
    await flushPromises()
    expect(failed.get('[data-testid="account-history-error"]').text()).toBe(`${H}.loadFailed`)
  })
})
