import { flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, router } from './helpers'

const ID = '123e4567-e89b-12d3-a456-426614174000'
const person = {
  id: ID,
  renter_type: 'individual',
  first_name: 'Awa',
  last_name: 'Koné',
  email: 'awa@example.com',
  phone: '+2250707080021',
  status: 'active',
  verification_status: 'pending',
}

afterEach(() => vi.unstubAllGlobals())

async function open(
  handlers: Parameters<typeof mockApi>[0] = {},
  renter: object = person,
  permissions = ['*:*'],
) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Property Manager',
    slug: 'property_manager',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  const calls = mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /tenants/current': ok({ id: 'tenant-1', name: 'Demo', currency: 'XOF' }),
    [`GET /renters/${ID}`]: () => ok({ renter }),
    [`GET /renters/${ID}/identity`]: () => ok({}),
    [`PUT /renters/${ID}`]: () => ok({}),
    'GET /leases': () => ok({ leases: [], total: 0 }),
    ...handlers,
  })
  return { ...(await mountAt(`/en/agency/renters/${ID}/edit`)), calls }
}

const form = async (wrapper: Awaited<ReturnType<typeof open>>['wrapper']) => {
  await vi.waitFor(() => expect(wrapper.find('[data-testid="renter-form"]').exists()).toBe(true))
  return wrapper.get('[data-testid="renter-form"]')
}
const writes = (calls: Awaited<ReturnType<typeof open>>['calls']) =>
  calls.filter((c) => c.route.startsWith('PUT '))

describe('renter edit form', () => {
  it('sends only the details when only they changed, then opens the renter', async () => {
    const { wrapper, calls } = await open()
    const el = await form(wrapper)
    await wrapper.get('input[name="first_name"]').setValue('Aminata')
    await el.trigger('submit')
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.renters.detail'))
    expect(writes(calls).map((c) => c.route)).toEqual([`PUT /renters/${ID}`])
    expect(writes(calls)[0]!.body).toMatchObject({ first_name: 'Aminata', last_name: 'Koné' })
    expect(writes(calls)[0]!.body).not.toHaveProperty('emergency_contact_name')
  })

  it('asks for the whole employment record once a contract type is chosen', async () => {
    const { wrapper, calls } = await open()
    const el = await form(wrapper)
    // The test DOM has no scrolling, which the select asks for when it opens.
    Element.prototype.scrollIntoView = () => {}
    await wrapper
      .get('[data-testid="renter-select-employment_type"]')
      .trigger('keydown', { key: 'Enter' })
    await flushPromises()
    const option = [...document.querySelectorAll<HTMLElement>('[role="option"]')].find((el) =>
      el.textContent?.includes('Full time'),
    )!
    option.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    await el.trigger('submit')
    await vi.waitFor(() => expect(wrapper.text()).toContain('This field is required.'))
    expect(writes(calls)).toHaveLength(0)
  })

  it('saves the employer alone, without the employment endpoint', async () => {
    const { wrapper, calls } = await open()
    const el = await form(wrapper)
    await wrapper.get('input[name="employer_name"]').setValue('Sonatel')
    await el.trigger('submit')
    await vi.waitFor(() => expect(writes(calls)).toHaveLength(1))
    expect(writes(calls)[0]!.route).toBe(`PUT /renters/${ID}`)
    expect(writes(calls)[0]!.body).toMatchObject({ employer_name: 'Sonatel' })
  })

  it('stays on the form and names the part that failed', async () => {
    const { wrapper } = await open({
      [`PUT /renters/${ID}/financial`]: () => fail(500, 'internal_error', 'boom'),
    })
    const el = await form(wrapper)
    await wrapper.get('input[name="monthly_income"]').setValue('250000')
    await el.trigger('submit')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="renter-form-error"]').exists()).toBe(true),
    )
    expect(wrapper.text()).toContain('The income was not saved.')
    expect(wrapper.text()).not.toContain('boom')
    expect(router.currentRoute.value.name).toBe('agency.renters.edit')
  })

  it('warns when the server drops a field', async () => {
    const { wrapper } = await open()
    const el = await form(wrapper)
    await wrapper.get('input[name="emergency_name"]').setValue('Moussa')
    await el.trigger('submit')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="renter-not-kept"]').exists()).toBe(true),
    )
    expect(wrapper.text()).toContain('emergency contact name')
  })

  it('is refused without the write permission', async () => {
    const { wrapper } = await open({}, person, ['renters:read'])
    expect(wrapper.find('[data-testid="renter-form"]').exists()).toBe(false)
  })
})
