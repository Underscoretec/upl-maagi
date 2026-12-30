import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { maskNumber } from '../features/vendors/api'
import { mailHref, phoneHref } from '../features/vendors/display'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const PATH = '/en/agency/operations/vendors/v-1'

const vendor = {
  id: 'v-1',
  vendor_kind: 'utility',
  display_name: '<b>City Water</b>',
  status: 'active',
  email: 'billing@water.test',
  bank_details: { bank_name: 'BOA', account_number: '000123456789', iban: 'SN08 0100 1234 5678' },
}
const expense = {
  id: 'exp-1',
  category: 'utilities',
  description: 'Water bill',
  total_amount: { amount: 12000, currency: 'XOF' },
  status: 'approved',
  incurred_date: '2026-12-01',
}

function signedIn(handlers: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: 'financial:read' }, { slug: 'financial:update' }],
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /vendors/v-1': ok(vendor),
    'GET /vendors/v-1/account': ok({
      balance: { amount: 45000, currency: 'XOF' },
      currency: 'XOF',
      status: 'active',
    }),
    'GET /vendors/v-1/expenses': ok({ items: [expense], total: 1, total_pages: 1 }),
    ...handlers,
  })
}

type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']
const shown = async (wrapper: Wrapper, id: string) => {
  // The first visit loads the page's code, which can take longer than the default second.
  await vi.waitFor(() => expect(wrapper.find(`[data-testid="${id}"]`).exists()).toBe(true), {
    timeout: 5000,
  })
  await flushPromises()
}

describe('vendor detail rules', () => {
  it('masks numbers and only links plain addresses', () => {
    expect(maskNumber('0001 2345 6789')).toBe('••••6789')
    expect(maskNumber('123')).toBe('••••')
    expect(maskNumber(null)).toBe('')
    expect(mailHref('a@b.co')).toBe('mailto:a@b.co')
    expect(mailHref('a@b.co?bcc=x@y.z')).toBeUndefined()
    expect(phoneHref('+221 77 000 00 00')).toBe('tel:+221770000000')
    expect(phoneHref('call me')).toBeUndefined()
  })
})

describe('vendor detail page', () => {
  it('shows the overview with account numbers masked, asking for nothing else', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'vendor-section-bank')
    expect(wrapper.get('h1').text()).toBe('<b>City Water</b>')
    expect(wrapper.text()).toContain('••••6789')
    expect(wrapper.text()).not.toContain('000123456789')
    expect(wrapper.text()).not.toContain('SN08')
    expect(calls.some((c) => c.route === 'GET /vendors/v-1/account')).toBe(false)
  })

  it('keeps the tab in the URL: balance, then expenses', async () => {
    signedIn()
    const { wrapper } = await mountAt(`${PATH}?tab=account`)
    await shown(wrapper, 'vendor-account')
    expect(wrapper.get('[data-testid="vendor-account"]').text()).toContain('45,000')
    await router.replace({ query: { tab: 'expenses' } })
    await shown(wrapper, 'vendor-expense-row')
    expect(wrapper.get('[data-testid="vendor-expense-row"]').text()).toContain('Water bill')
  })

  it('never shows a failed balance as zero', async () => {
    signedIn({ 'GET /vendors/v-1/account': fail(500, 'internal') })
    const { wrapper } = await mountAt(`${PATH}?tab=account`)
    await shown(wrapper, 'vendor-account-error')
    expect(wrapper.find('[data-testid="vendor-account"]').exists()).toBe(false)
  })

  it('says a vendor does not exist, with no retry', async () => {
    signedIn({ 'GET /vendors/v-1': fail(404, 'not_found') })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'vendor-load-error')
    const alert = wrapper.get('[data-testid="vendor-load-error"]')
    expect(alert.text()).toContain('This vendor does not exist.')
    expect(alert.find('button').exists()).toBe(false)
  })

  it('opens from the list and goes back to it as it was', async () => {
    signedIn({ 'GET /vendors': ok({ items: [vendor], total: 1, total_pages: 1 }) })
    const { wrapper } = await mountAt('/en/agency/operations/vendors?status=active')
    await shown(wrapper, 'vendor-view')
    await router.push(PATH)
    await shown(wrapper, 'vendor-back')
    expect(wrapper.get('[data-testid="vendor-back"]').attributes('href')).toBe(
      '/en/agency/operations/vendors?status=active',
    )
  })
})

describe('vendor payment accounts', () => {
  const account = (over: Record<string, unknown> = {}) => ({
    id: 'pd-1',
    payee_type: 'vendor',
    payee_id: 'v-1',
    kind: 'bank_transfer',
    label: 'Main account',
    is_primary: true,
    verified: false,
    active: true,
    details: { account_number: '••••6789' },
    ...over,
  })
  const two = () =>
    ok({
      items: [account({ id: 'pd-2', label: 'Wave', is_primary: false }), account()],
      total: 2,
    })
  const el = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)

  async function open(handlers: Parameters<typeof mockApi>[0] = {}) {
    const calls = signedIn({ 'GET /payment-destinations': two(), ...handlers })
    const { wrapper } = await mountAt(`${PATH}?tab=accounts`)
    await shown(wrapper, 'vendor-account-row')
    return { calls, wrapper }
  }

  it('has the four tabs of the old app and lists the primary account first', async () => {
    const { wrapper } = await open()
    for (const name of ['overview', 'account', 'accounts', 'expenses']) {
      expect(wrapper.find(`[data-testid="vendor-tab-${name}"]`).exists()).toBe(true)
    }
    const rows = wrapper.findAll('[data-testid="vendor-account-row"]')
    expect(rows[0]!.text()).toContain('Main account')
    expect(rows[0]!.text()).toContain('••••6789')
  })

  it('shows a number only when asked, and hides it again', async () => {
    const { calls, wrapper } = await open({
      'GET /payment-destinations/pd-1/details': ok({
        id: 'pd-1',
        details: { account_number: '000123456789' },
      }),
    })
    expect(wrapper.text()).not.toContain('000123456789')
    const reveal = wrapper.findAll('[data-testid="vendor-account-reveal"]')[0]!
    await reveal.trigger('click')
    await vi.waitFor(() => expect(wrapper.text()).toContain('000123456789'))
    await reveal.trigger('click')
    expect(wrapper.text()).not.toContain('000123456789')
    expect(calls.filter((c) => c.route.endsWith('/details'))).toHaveLength(1)
  })

  it('makes another account primary', async () => {
    const { calls, wrapper } = await open({ 'PATCH /payment-destinations/pd-2': ok({}) })
    await wrapper.get('[data-testid="vendor-account-primary"]').trigger('click')
    await vi.waitFor(() =>
      expect(calls.find((c) => c.route === 'PATCH /payment-destinations/pd-2')?.body).toEqual({
        is_primary: true,
      }),
    )
  })

  it('asks before removing, and keeps the account when the server refuses', async () => {
    const { calls, wrapper } = await open({
      'DELETE /payment-destinations/pd-1': fail(403, 'forbidden'),
    })
    await wrapper.findAll('[data-testid="vendor-account-remove"]')[0]!.trigger('click')
    await flushPromises()
    expect(document.body.textContent).toContain('is the primary account')
    expect(calls.some((c) => c.route.startsWith('DELETE'))).toBe(false)
    const confirm = [...document.querySelectorAll('button')].find(
      (b) => b.textContent?.trim() === 'Remove',
    )!
    confirm.click()
    await vi.waitFor(() =>
      expect(document.body.textContent).toContain('You do not have access to this.'),
    )
    expect(wrapper.findAll('[data-testid="vendor-account-row"]')).toHaveLength(2)
  })

  it('opens the add form for this vendor', async () => {
    await open()
    el('vendor-account-add')!.click()
    await vi.waitFor(() => expect(el('destination-dialog')).not.toBeNull())
    expect(el('destination-dialog')!.textContent).toContain('City Water')
  })
})
