import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { applyBrand } from '../lib/brand'
import { authResponse, lastCall, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

// Invented people (docs/DEVELOPMENT_GUIDE.md §16).
const ESTATE = {
  id: 'owner-7',
  created_at: '2026-12-01T09:00:00Z',
  first_name: '',
  last_name: '',
  company_name: 'Estate of the late Suresh Nair',
  manager_name: 'Meera Nair',
  email: 'meera.nair@example.com',
  phone: '',
  owner_type: 'succession',
  owner_code: 'P-00077',
  status: 'active',
  verification_status: 'pending',
  id_verification_status: 'pending',
  properties_count: 1,
}
const PERSON = {
  ...ESTATE,
  company_name: '',
  manager_name: '',
  first_name: 'Ananya',
  last_name: 'Iyer',
  salutation: 'mrs',
  owner_type: 'individual',
}
const CASE = {
  id: 'case-1',
  owner_id: 'owner-7',
  deceased_salutation: 'mr',
  deceased_name: 'Suresh Nair',
  death_date: '2026-03-14T00:00:00Z',
  reported_on: '2026-12-01T00:00:00Z',
  status: 'pending',
  heir_count: 3,
}
const REP = {
  id: 'rep-1',
  role: 'legal_representative',
  salutation: 'mrs',
  full_name: 'Meera Nair',
  phone: '+919812345678',
  email: 'meera.nair@example.com',
  is_primary: true,
  verification_status: 'unverified',
}

type Handlers = Parameters<typeof mockApi>[0]

function signedIn(owner: object, extra: Handlers = {}, permissions = ['*:*']) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /owners/owner-7': ok(owner),
    'GET /owners/owner-7/bank-accounts': ok([]),
    'GET /owners/owner-7/documents': ok({ items: [], total: 0, page: 1, page_size: 20, total_pages: 0 }),
    'GET /owners/owner-7/representatives': ok({ representatives: [] }),
    'GET /owners/owner-7/succession': ok({ case: null, payout_held: false }),
    ...extra,
  })
}

const settle = async () => {
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}
const byId = (w: VueWrapper, id: string) => w.find(`[data-testid="${id}"]`)
const doc = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)
const routes = (calls: ReturnType<typeof mockApi>, route: string) => calls.filter((c) => c.route === route)

async function open() {
  const mounted = await mountAt('/en/agency/owners/owner-7')
  await vi.waitFor(() => expect(mounted.wrapper.find('[data-testid="owner-detail"]').exists()).toBe(true))
  await settle()
  return mounted
}

describe("an estate's succession", () => {
  it('shows the case, why payouts are held, and verifies it after asking', async () => {
    const calls = signedIn(ESTATE, {
      'GET /owners/owner-7/succession': ok({ case: CASE, payout_held: true, payout_hold_reason: 'succession_not_verified' }),
      'PATCH /owners/owner-7/succession': ok({ case: { ...CASE, status: 'verified' }, payout_held: true }),
    })
    const { wrapper } = await open()

    expect(byId(wrapper, 'succession-held-reason').text()).toBe('Payouts stay held until the succession is verified.')
    expect(byId(wrapper, 'succession-status').text()).toBe('Pending')
    expect(byId(wrapper, 'succession-deceased').text()).toBe('Mr Suresh Nair')
    expect(byId(wrapper, 'succession-heirs').text()).toBe('3')
    expect(byId(wrapper, 'succession-reopen').exists()).toBe(false)

    const before = routes(calls, 'GET /owners/owner-7/succession').length
    await byId(wrapper, 'succession-verify').trigger('click')
    await flushPromises()
    expect(doc('confirm-action')?.textContent).toContain('Mark this succession as verified?')
    expect(routes(calls, 'PATCH /owners/owner-7/succession')).toHaveLength(0)
    doc('confirm-action-confirm')!.click()
    await settle()

    expect(lastCall(routes(calls, 'PATCH /owners/owner-7/succession'))?.body).toEqual({ action: 'verify' })
    expect(routes(calls, 'GET /owners/owner-7/succession').length).toBeGreaterThan(before)
    expect(document.body.textContent).toContain('Succession updated.')
  })

  it('points to the representatives when the legal representative holds the payouts', async () => {
    const calls = signedIn(ESTATE, {
      'GET /owners/owner-7/succession': ok({
        case: { ...CASE, status: 'verified' },
        payout_held: true,
        payout_hold_reason: 'representative_not_verified',
      }),
      'GET /owners/owner-7/representatives': ok({ representatives: [REP] }),
      'PATCH /owners/owner-7/representatives/rep-1': ok({ ...REP, verification_status: 'verified' }),
    })
    const { wrapper } = await open()

    expect(byId(wrapper, 'succession-held-reason').text()).toBe(
      'Payouts stay held until the legal representative is verified.',
    )
    expect(byId(wrapper, 'succession-go-representatives').exists()).toBe(true)
    const rep = byId(wrapper, 'representative')
    expect(rep.text()).toContain('Mrs Meera Nair')
    expect(rep.text()).toContain('Legal representative')
    expect(rep.text()).toContain('Unverified')

    const before = routes(calls, 'GET /owners/owner-7/succession').length
    await byId(wrapper, 'representative-verify').trigger('click')
    await settle()

    expect(lastCall(routes(calls, 'PATCH /owners/owner-7/representatives/rep-1'))?.body).toEqual({ action: 'verify' })
    // Verifying the representative can release the payouts: the succession is read again.
    expect(routes(calls, 'GET /owners/owner-7/succession').length).toBeGreaterThan(before)
  })

  it("edits the case's details", async () => {
    const calls = signedIn(ESTATE, {
      'GET /owners/owner-7/succession': ok({ case: CASE, payout_held: true, payout_hold_reason: 'succession_not_verified' }),
      'PUT /owners/owner-7/succession': ok({ case: CASE, payout_held: true }),
    })
    const { wrapper } = await open()

    await byId(wrapper, 'succession-edit').trigger('click')
    await flushPromises()
    const heirs = document.querySelector<HTMLInputElement>('[data-testid="succession-dialog"] input[name="heir_count"]')!
    expect(heirs.value).toBe('3')
    heirs.value = '4'
    heirs.dispatchEvent(new Event('input'))
    await settle()
    doc('succession-save')!.click()
    await settle()

    expect(lastCall(routes(calls, 'PUT /owners/owner-7/succession'))?.body).toEqual({
      deceased_salutation: 'mr',
      deceased_name: 'Suresh Nair',
      death_date: '2026-03-14',
      reported_on: '2026-12-01',
      heir_count: 4,
    })
    expect(document.body.textContent).toContain('Succession saved.')
  })

  it('clears a saved name that was emptied', async () => {
    const calls = signedIn(ESTATE, {
      'GET /owners/owner-7/succession': ok({ case: CASE, payout_held: true, payout_hold_reason: 'succession_not_verified' }),
      'PUT /owners/owner-7/succession': ok({ case: { ...CASE, deceased_name: '' }, payout_held: true }),
    })
    const { wrapper } = await open()

    await byId(wrapper, 'succession-edit').trigger('click')
    await flushPromises()
    const name = document.querySelector<HTMLInputElement>('[data-testid="succession-dialog"] input[name="deceased_name"]')!
    expect(name.value).toBe('Suresh Nair')
    name.value = ''
    name.dispatchEvent(new Event('input'))
    await settle()
    doc('succession-save')!.click()
    await settle()

    expect(lastCall(routes(calls, 'PUT /owners/owner-7/succession'))?.body).toMatchObject({ deceased_name: '' })
  })

  it('offers no verification without owners:approve', async () => {
    signedIn(
      ESTATE,
      {
        'GET /owners/owner-7/succession': ok({ case: CASE, payout_held: true, payout_hold_reason: 'succession_not_verified' }),
        'GET /owners/owner-7/representatives': ok({ representatives: [REP] }),
      },
      ['owners:read', 'owners:write'],
    )
    const { wrapper } = await open()

    expect(byId(wrapper, 'succession-edit').exists()).toBe(true)
    expect(byId(wrapper, 'succession-verify').exists()).toBe(false)
    expect(byId(wrapper, 'representative-verify').exists()).toBe(false)
  })
})

describe('a person', () => {
  it('can report a death, prefilled with their own name', async () => {
    const calls = signedIn(PERSON, {
      'PUT /owners/owner-7/succession': ok({ case: { ...CASE, deceased_name: 'Ananya Iyer' }, payout_held: false }),
    })
    const { wrapper } = await open()

    expect(byId(wrapper, 'succession-card').exists()).toBe(false)
    await byId(wrapper, 'succession-report').trigger('click')
    await flushPromises()
    const name = document.querySelector<HTMLInputElement>('[data-testid="succession-dialog"] input[name="deceased_name"]')!
    expect(name.value).toBe('Ananya Iyer')
    expect(doc('succession-dialog')?.textContent).toContain('changes nothing else about this owner')
    doc('succession-save')!.click()
    await settle()

    expect(lastCall(routes(calls, 'PUT /owners/owner-7/succession'))?.body).toEqual({
      deceased_salutation: 'mrs',
      deceased_name: 'Ananya Iyer',
    })
    expect(document.body.textContent).toContain('The death has been reported.')
  })

  it('has no legal representative to add', async () => {
    signedIn(PERSON)
    const { wrapper } = await open()

    expect(byId(wrapper, 'representatives-empty').exists() || wrapper.text().includes('No representative recorded yet.')).toBe(true)
    await byId(wrapper, 'representative-add').trigger('click')
    await flushPromises()
    Element.prototype.scrollIntoView = () => {}
    doc('field-role')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    const options = [...document.querySelectorAll('[role="option"]')].map((o) => o.textContent?.trim())
    expect(options).toEqual(['Authorised signatory', 'Main contact', 'Payee'])
  })
})

describe('representatives', () => {
  it("adds one with the country's capacity", async () => {
    const calls = signedIn(ESTATE, {
      'GET /settings/ui-schemas/representative_capacity': ok({
        name: 'representative_capacity',
        fields: [{ key: 'capacity', options: [{ value: 'mandataire' }] }],
      }),
      'POST /owners/owner-7/representatives': ok({ ...REP, id: 'rep-2' }),
    })
    const { wrapper } = await open()

    await byId(wrapper, 'representative-add').trigger('click')
    await settle()
    const input = (name: string) =>
      document.querySelector<HTMLInputElement>(`[data-testid="representative-dialog"] input[name="${name}"]`)!
    input('full_name').value = 'Meera Nair'
    input('full_name').dispatchEvent(new Event('input'))
    input('email').value = 'meera.nair@example.com'
    input('email').dispatchEvent(new Event('input'))
    Element.prototype.scrollIntoView = () => {}
    doc('field-capacity')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    ;[...document.querySelectorAll<HTMLElement>('[role="option"]')]
      .find((o) => o.textContent?.trim() === 'Mandataire')!
      .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await settle()
    doc('representative-save')!.click()
    await settle()

    expect(lastCall(routes(calls, 'POST /owners/owner-7/representatives'))?.body).toEqual({
      role: 'legal_representative',
      capacity: 'mandataire',
      full_name: 'Meera Nair',
      email: 'meera.nair@example.com',
      is_primary: false,
    })
    expect(document.body.textContent).toContain('Representative saved.')
  })

  it('speaks French', async () => {
    setBrowserLanguages(['fr-FR'])
    signedIn(ESTATE, {
      'GET /owners/owner-7/succession': ok({ case: CASE, payout_held: true, payout_hold_reason: 'succession_not_verified' }),
    })
    const mounted = await mountAt('/fr/agency/owners/owner-7')
    await vi.waitFor(() => expect(mounted.wrapper.find('[data-testid="owner-detail"]').exists()).toBe(true))
    await settle()

    expect(mounted.wrapper.text()).toContain('Les versements à ce propriétaire sont bloqués')
    expect(mounted.wrapper.text()).toContain('Représentants')
  })
})
