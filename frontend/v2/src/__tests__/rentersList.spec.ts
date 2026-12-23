import { afterEach, describe, expect, it, vi } from 'vitest'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, router } from './helpers'

const ID = '123e4567-e89b-12d3-a456-426614174000'
const money = (amount: number) => ({ amount, currency: 'XOF' })
const renter = {
  id: ID,
  renter_type: 'individual',
  first_name: 'Awa',
  last_name: 'Koné',
  renter_code: 'RNT-1',
  email: 'awa@example.com',
  phone: '+2250707080021',
  status: 'active',
  verification_status: 'pending',
  government_id: 'SECRET-ID',
  active_lease: null,
  outstanding_balance: money(1500),
}
const page = (items: unknown[], total = items.length) =>
  ok({
    renter_profiles: items,
    total,
    page: 1,
    page_size: 25,
    summary: {
      total_renters: 3,
      active_renters: 2,
      former_renters: 1,
      with_outstanding: 1,
      total_outstanding: money(1500),
      total_monthly_rent_active: money(200000),
    },
  })

afterEach(() => vi.unstubAllGlobals())

async function open(permissions: string[], handlers: Parameters<typeof mockApi>[0], url = '') {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Property Manager',
    slug: 'property_manager',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  const calls = mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    ...handlers,
  })
  return { ...(await mountAt(`/en/agency/renters${url}`)), calls }
}

const text = () => document.body.textContent ?? ''

describe('renters list', () => {
  it('lists renters with the figures, and never shows the ID number', async () => {
    const { wrapper } = await open(['*:*'], { 'GET /renters': page([renter]) })
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="renter-row"]')).toHaveLength(1))
    expect(text()).toContain('Awa Koné')
    expect(wrapper.get('[data-testid="renter-kpi-total"]').text()).toContain('1 not active')
    expect(document.body.innerHTML).not.toContain('SECRET-ID')
  })

  it('reads the filters from the URL and tells "no match" from "no renters"', async () => {
    const { wrapper, calls } = await open(
      ['*:*'],
      { 'GET /renters': page([], 0) },
      '?status=former&type=bogus&size=50',
    )
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="renters-empty"]').exists()).toBe(true),
    )
    expect(text()).toContain('No renters match')
    const call = calls.find((c) => c.route === 'GET /renters')!
    expect(call.query).toEqual({ page: '1', page_size: '50', status: 'former' })
  })

  it('offers a retry after a server error, and none without access', async () => {
    const first = await open(['*:*'], { 'GET /renters': fail(500, 'server_error') })
    await vi.waitFor(() =>
      expect(first.wrapper.find('[data-testid="renters-retry"]').exists()).toBe(true),
    )
    first.wrapper.unmount()
    const second = await open(['*:*'], { 'GET /renters': fail(403, 'forbidden') })
    await vi.waitFor(() => expect(text()).toContain('You do not have access'))
    expect(second.wrapper.find('[data-testid="renters-retry"]').exists()).toBe(false)
  })

  it('hides delete and new lease without the permissions', async () => {
    const { wrapper } = await open(['renters:read'], { 'GET /renters': page([renter]) })
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="renter-row"]')).toHaveLength(1))
    expect(wrapper.find('[data-testid="delete-renter"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="new-lease"]').exists()).toBe(false)
  })

  it('keeps the delete dialog open when the renter has an active lease', async () => {
    const { wrapper } = await open(['*:*'], {
      'GET /renters': page([renter]),
      [`DELETE /renters/${ID}`]: fail(409, 'conflict'),
    })
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="delete-renter"]').exists()).toBe(true),
    )
    await wrapper.get('[data-testid="delete-renter"]').trigger('click')
    await vi.waitFor(() =>
      expect(document.querySelector('[data-testid="confirm-action-confirm"]')).not.toBeNull(),
    )
    document.querySelector<HTMLElement>('[data-testid="confirm-action-confirm"]')!.click()
    await vi.waitFor(() => expect(text()).toContain('has an active lease'))
    expect(router.currentRoute.value.name).toBe('agency.renters')
  })
})
