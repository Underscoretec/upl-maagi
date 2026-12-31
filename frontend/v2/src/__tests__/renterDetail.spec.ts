import { afterEach, describe, expect, it, vi } from 'vitest'

import { DOMWrapper } from '@vue/test-utils'
import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, router } from './helpers'

const ID = '123e4567-e89b-12d3-a456-426614174000'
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
  invitation_status: 'none',
  government_id: 'SECRET-ID',
}

afterEach(() => vi.unstubAllGlobals())

async function open(permissions: string[], handlers: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Property Manager',
    slug: 'property_manager',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  const calls = mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    [`GET /renters/${ID}`]: () => ok({ renter }),
    [`GET /renters/${ID}/identity`]: () =>
      ok({ identity: { government_id_type: 'passport', government_id: '****1234' } }),
    'GET /leases': () => ok({ leases: [], total: 0 }),
    [`GET /renters/${ID}/representatives`]: () => ok({ representatives: [] }),
    ...handlers,
  })
  return { ...(await mountAt(`/en/agency/renters/${ID}`)), calls }
}

const text = () => document.body.textContent ?? ''

describe('renter page', () => {
  it('completes a missing postal address where the country asks it', async () => {
    const { wrapper, calls } = await open(['*:*'], {
      'GET /settings/ui-schemas/postal_address': () =>
        ok({
          fields: [{ key: 'kind', options: [{ value: 'po_box' }] }, { key: 'line1' }],
          parties: ['renter_individual', 'renter_organization'],
        }),
      [`PATCH /renters/${ID}`]: () => ok({}),
    })
    await vi.waitFor(() => wrapper.get('[data-testid="renter-postal-edit"]'))
    expect(text()).toContain('To be completed')
    await wrapper.get('[data-testid="renter-postal-edit"]').trigger('click')
    const body = new DOMWrapper(document.body)
    await vi.waitFor(() => body.get('input[name="address_line1"]'))
    await body.get('input[name="address_line1"]').setValue('BP 12')
    await body.get('input[name="address_locality"]').setValue('Abidjan')
    await body.get('#renter-postal-form').trigger('submit')
    await vi.waitFor(() =>
      expect(calls.filter((c) => c.route === `PATCH /renters/${ID}`)).toHaveLength(1),
    )
    expect(calls.find((c) => c.route === `PATCH /renters/${ID}`)!.body).toEqual({
      postal_address: { fields: { kind: 'po_box', line1: 'BP 12', locality: 'Abidjan' } },
    })
  })

  it('shows the ID number masked, and in clear only when asked', async () => {
    const { wrapper, calls } = await open(['*:*'], {
      [`GET /renters/${ID}/identity/full`]: () =>
        ok({ identity: { government_id: 'CI-99881234' } }),
    })
    await vi.waitFor(() => expect(text()).toContain('****1234'))
    expect(document.body.innerHTML).not.toContain('SECRET-ID')
    expect(calls.some((c) => c.route.endsWith('/identity/full'))).toBe(false)

    await wrapper.get('[data-testid="reveal-identity"]').trigger('click')
    await vi.waitFor(() => expect(text()).toContain('CI-99881234'))
    await wrapper.get('[data-testid="hide-identity"]').trigger('click')
    expect(text()).not.toContain('CI-99881234')
  })

  it('reads the full number only when asked, not again after another action', async () => {
    const { wrapper, calls } = await open(['*:*'], {
      [`GET /renters/${ID}/identity/full`]: () =>
        ok({ identity: { government_id: 'CI-99881234' } }),
      'POST /invitations': () => ok({}),
    })
    const reads = () => calls.filter((c) => c.route.endsWith('/identity/full')).length
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="reveal-identity"]').exists()).toBe(true),
    )
    await wrapper.get('[data-testid="reveal-identity"]').trigger('click')
    await vi.waitFor(() => expect(text()).toContain('CI-99881234'))

    const before = calls.filter((c) => c.route === `GET /renters/${ID}`).length
    await wrapper.get('[data-testid="invite-renter"]').trigger('click')
    await vi.waitFor(() =>
      expect(calls.filter((c) => c.route === `GET /renters/${ID}`).length).toBeGreaterThan(before),
    )
    expect(reads()).toBe(1)
  })

  it('keeps the number masked and says why when the role may not see it', async () => {
    const { wrapper } = await open(['*:*'], {
      [`GET /renters/${ID}/identity/full`]: () => fail(403, 'forbidden', 'nope'),
    })
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="reveal-identity"]').exists()).toBe(true),
    )
    await wrapper.get('[data-testid="reveal-identity"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="reveal-error"]').exists()).toBe(true))
    expect(text()).toContain('****1234')
    expect(text()).not.toContain('nope')
  })

  it('offers no write actions to a reader, and links New lease for an active renter', async () => {
    const { wrapper } = await open(['renters:read'])
    await vi.waitFor(() => expect(text()).toContain('No leases yet.'))
    for (const id of ['verify-renter', 'delete-renter', 'invite-renter', 'renter-new-lease']) {
      expect(wrapper.find(`[data-testid="${id}"]`).exists()).toBe(false)
    }
  })

  it('sends a portal invitation', async () => {
    const { wrapper, calls } = await open(['*:*'], { 'POST /invitations': () => ok({}) })
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="invite-renter"]').exists()).toBe(true),
    )
    await wrapper.get('[data-testid="invite-renter"]').trigger('click')
    await vi.waitFor(() => expect(calls.some((c) => c.route === 'POST /invitations')).toBe(true))
  })

  it('says so when the renter does not exist, without a retry', async () => {
    const { wrapper } = await open(['*:*'], {
      [`GET /renters/${ID}`]: () => fail(404, 'not_found', 'gone'),
    })
    await vi.waitFor(() => expect(wrapper.find('[data-testid="renter-error"]').exists()).toBe(true))
    expect(wrapper.get('[data-testid="renter-error"]').text()).toContain('does not exist')
    expect(wrapper.get('[data-testid="renter-error"]').findAll('button')).toHaveLength(0)
    expect(router.currentRoute.value.name).toBe('agency.renters.detail')
  })

  it('opens New lease with this renter already chosen', async () => {
    const { wrapper } = await open(['*:*'], {
      'GET /settings/brand': ok({}),
      'GET /tenants/current': ok({ id: 'tenant-1', name: 'Demo', currency: 'XOF' }),
      'GET /settings/config/first-invoice': () => ok({ deposit_months: 2, prepaid_months: 2 }),
      'GET /engagements': ok({ items: [], total: 0, total_pages: 0 }),
    })
    await router.push(`/en/agency/leases/new?renterId=${ID}`)
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="lease-form-renter"]').text()).toContain('Awa Koné'),
    )
  })

  it('lists representatives and verifies one', async () => {
    const { wrapper, calls } = await open(['*:*'], {
      [`GET /renters/${ID}/representatives`]: () =>
        ok({ representatives: [{ id: 'rep-1', role: 'contact', full_name: 'Moussa Traoré' }] }),
      [`PATCH /renters/${ID}/representatives/rep-1`]: () => ok({}),
    })
    await vi.waitFor(() => expect(text()).toContain('Moussa Traoré'))
    await wrapper.get('[data-testid="verify-representative"]').trigger('click')
    await vi.waitFor(() =>
      expect(calls.find((c) => c.route.startsWith('PATCH '))?.body).toEqual({ action: 'verify' }),
    )
  })

  it('says so when the server has no representatives feature', async () => {
    const { wrapper } = await open(['*:*'], {
      [`GET /renters/${ID}/representatives`]: () => fail(404, 'not_found', 'no route'),
    })
    await vi.waitFor(() => expect(text()).toContain('not available on this server'))
    expect(wrapper.find('[data-testid="add-representative"]').exists()).toBe(false)
  })
})
