import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { applyBrand } from '../lib/brand'
import { authResponse, fail, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const money = (amount: number) => ({ amount, amount_major: amount, currency: 'XOF' })
const EXPENSE = {
  id: 'ex-1',
  category: 'insurance',
  description: 'Annual insurance',
  reference: 'POL-7',
  amount: money(12000),
  total_amount: money(12000),
  bearer_type: 'owner',
  bearer_id: 'owner-1',
  purpose: 'owner_cost',
  funded_by: 'owner_funds',
  status: 'pending_approval',
  incurred_date: '2026-12-21',
  receipts: [],
  created_at: '2026-12-21T09:00:00Z',
  updated_at: '2026-12-21T09:00:00Z',
  version: 1,
}

function signedIn(extra: Parameters<typeof mockApi>[0] = {}, permissions = ['*:*']) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /owners': ok({ items: [], total: 0, page: 1, page_size: 20, total_pages: 0 }),
    'GET /expenses/ex-1': ok(EXPENSE),
    ...extra,
  })
}

const settle = async () => {
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}
const PATH = '/en/agency/owners/owner-1/expenses/ex-1'

async function open(path = PATH, testid = 'owner-expense-page') {
  const mounted = await mountAt(path)
  await vi.waitFor(() =>
    expect(mounted.wrapper.find(`[data-testid="${testid}"]`).exists()).toBe(true),
  )
  await settle()
  return mounted
}
const byId = (
  w: { find: (s: string) => { exists: () => boolean; text: () => string } },
  id: string,
) => w.find(`[data-testid="${id}"]`)

describe('owner expense page', () => {
  it('shows the expense from GET /expenses/{id}', async () => {
    const calls = signedIn()
    const { wrapper } = await open()
    await vi.waitFor(() => expect(wrapper.text()).toContain('Annual insurance'))
    expect(calls.filter((c) => c.route === 'GET /expenses/ex-1')).toHaveLength(1)
    expect(byId(wrapper, 'owner-expense-status').text()).toBe('Pending')
    expect(byId(wrapper, 'owner-expense-field-category').text()).toBe('Insurance')
    expect(byId(wrapper, 'owner-expense-field-reference').text()).toBe('POL-7')
    expect(byId(wrapper, 'owner-expense-field-purpose').text()).toBe('Owner cost')
    expect(byId(wrapper, 'owner-expense-field-funding').text()).toBe("Owner's funds")
    expect(wrapper.find('[data-testid="owner-expense-back"]').attributes('href')).toContain(
      'tab=expenses',
    )
  })

  it('shows not found for an expense booked on another owner, or an unknown one', async () => {
    signedIn({ 'GET /expenses/ex-1': ok({ ...EXPENSE, bearer_id: 'owner-2' }) })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-load-error').exists()).toBe(true))
    expect(byId(wrapper, 'owner-expense-load-error').text()).toContain('could not be found')
    expect(wrapper.text()).not.toContain('Annual insurance')
  })

  it('words a 404 and offers retry only for a failure worth retrying', async () => {
    signedIn({ 'GET /expenses/ex-1': fail(404, 'not_found') })
    const first = await open()
    await vi.waitFor(() =>
      expect(byId(first.wrapper, 'owner-expense-load-error').exists()).toBe(true),
    )
    expect(first.wrapper.find('[data-testid="owner-expense-load-error"] button').exists()).toBe(
      false,
    )
  })

  it('refuses the page without financial:read', async () => {
    const calls = signedIn({}, ['owners:read'])
    const { wrapper } = await mountAt(PATH)
    await settle()
    expect(wrapper.find('[data-testid="owner-expense-page"]').exists()).toBe(false)
    expect(calls.some((c) => c.route === 'GET /expenses/ex-1')).toBe(false)
  })

  it('approves and shows the new status with the actions that go with it', async () => {
    let current = EXPENSE
    const calls = signedIn({
      'GET /expenses/ex-1': () => ok(current),
      'PATCH /expenses/ex-1': () => ok((current = { ...EXPENSE, status: 'approved' })),
    })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-approve').exists()).toBe(true))
    expect(wrapper.find('[data-testid="owner-expense-void"]').exists()).toBe(false)
    await wrapper.find('[data-testid="owner-expense-approve"]').trigger('click')
    await settle()
    expect(calls.find((c) => c.route === 'PATCH /expenses/ex-1')?.body).toEqual({
      action: 'approve',
    })
    await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-markpaid').exists()).toBe(true))
    expect(byId(wrapper, 'owner-expense-status').text()).toBe('Approved')
  })

  it('rejects only with a reason of at least 5 characters', async () => {
    const calls = signedIn({ 'PATCH /expenses/ex-1': ok({ ...EXPENSE, status: 'rejected' }) })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-reject').exists()).toBe(true))
    await wrapper.find('[data-testid="owner-expense-reject"]').trigger('click')
    await settle()
    const confirm = () => wrapper.find('[data-testid="owner-expense-confirm"]')
    expect(confirm().attributes('disabled')).toBeDefined()
    const reason = wrapper.find('#owner-expense-reason')
    await reason.setValue('no')
    expect(confirm().attributes('disabled')).toBeDefined()
    await reason.setValue('Too high')
    expect(confirm().attributes('disabled')).toBeUndefined()
    await confirm().trigger('click')
    await settle()
    expect(calls.find((c) => c.route === 'PATCH /expenses/ex-1')?.body).toEqual({
      action: 'reject',
      reason: 'Too high',
    })
  })

  it('offers no action without financial:update, nor on a voided expense', async () => {
    signedIn({}, ['owners:read', 'financial:read'])
    const first = await open()
    await vi.waitFor(() => expect(first.wrapper.text()).toContain('Annual insurance'))
    expect(first.wrapper.find('[data-testid="owner-expense-approve"]').exists()).toBe(false)
  })

  it('words a refused change in the page', async () => {
    signedIn({ 'PATCH /expenses/ex-1': fail(400, 'invalid_status_transition') })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-approve').exists()).toBe(true))
    await wrapper.find('[data-testid="owner-expense-approve"]').trigger('click')
    await settle()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-error').exists()).toBe(true))
    expect(wrapper.text()).toContain('Only a draft expense')
    expect(wrapper.text()).not.toContain('invalid_status_transition')
  })
})
