import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { applyBrand } from '../lib/brand'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

// An invented joint tenancy (docs/DEVELOPMENT_GUIDE.md §16).
const OWNER = {
  id: 'owner-1',
  created_at: '2026-01-10T09:00:00Z',
  updated_at: '2026-11-04T09:00:00Z',
  first_name: '',
  last_name: '',
  company_name: 'AYANTS DROIT Bouaké Tiote',
  manager_name: 'Jocelyne Kouame Daba',
  email: 'koualyna@example.com',
  phone: '+2250708626631',
  owner_type: 'joint_tenancy',
  owner_code: 'P-SV9T4',
  status: 'active',
  verification_status: 'pending',
  id_verification_status: 'pending',
  invitation_status: 'none',
  has_linked_user: false,
  has_identity_docs: true,
  properties_count: 1,
  version: 3,
}
const ACCOUNT = {
  id: 'acc-1',
  owner_id: 'owner-1',
  account_name: 'AYANTS DROIT Bouaké Tiote',
  account_type: 'bank',
  bank_name: 'Ecobank CI',
  account_number_last4: '4821',
  is_primary: true,
  is_active: true,
  currency: 'XOF',
  is_encrypted: true,
  created_at: '2026-01-10T09:00:00Z',
  updated_at: '2026-01-10T09:00:00Z',
}
const DOC = {
  id: 'doc-1',
  document_type: 'identity_card',
  title: 'National ID card',
  file_name: 'id.pdf',
  file_size: 1000,
  mime_type: 'application/pdf',
  source: 'owner',
  created_at: '2026-10-31T09:00:00Z',
}
const docs = (items: unknown[]) =>
  ok({ items, total: items.length, page: 1, page_size: 20, total_pages: 1 })

type Handlers = Parameters<typeof mockApi>[0]

function signedIn(extra: Handlers = {}, permissions = ['*:*'], owner: object = OWNER) {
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
    'GET /owners/owner-1': ok(owner),
    'GET /owners/owner-1/bank-accounts': ok([ACCOUNT]),
    'GET /owners/owner-1/documents': docs([DOC]),
    ...extra,
  })
}

const settle = async () => {
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}
const byId = (w: VueWrapper, id: string) => w.find(`[data-testid="${id}"]`)
const body = () => document.body

async function open(path = '/en/agency/owners/owner-1') {
  const mounted = await mountAt(path)
  await vi.waitFor(() =>
    expect(mounted.wrapper.find('[data-testid="owner-detail"]').exists()).toBe(true),
  )
  await settle()
  return mounted
}

describe('owner details page', () => {
  it('shows the owner, the masked bank account and the identity documents', async () => {
    signedIn()
    const { wrapper } = await open()
    const text = wrapper.text()
    expect(text).toContain('AYANTS DROIT Bouaké Tiote')
    expect(text).toContain('P-SV9T4')
    expect(text).toContain('Joint tenancy')
    expect(text).toContain('Jocelyne Kouame Daba')
    expect(text).toContain('Ecobank CI')
    expect(text).toContain('•••• 4821')
    expect(text).toContain('Primary')
    expect(text).toContain('National ID card')
  })

  it('colours the header tags with the design tokens, only on this page', async () => {
    signedIn()
    const { wrapper } = await open()
    const tag = (text: string) =>
      wrapper.findAll('[data-slot="badge"]').find((b) => b.text().includes(text))
    expect(tag('Joint tenancy')?.classes()).toEqual(
      expect.arrayContaining(['bg-tag-violet', 'text-tag-violet-foreground']),
    )
    expect(tag('Verification pending')?.classes()).toEqual(
      expect.arrayContaining(['bg-tag-warning', 'text-tag-warning-foreground']),
    )
    expect(wrapper.get('button[aria-label*="P-SV9T4"]').classes()).toEqual(
      expect.arrayContaining(['bg-tag-info', 'text-tag-info-foreground']),
    )
  })

  it('colours the Company badge with the violet tag as well', async () => {
    signedIn({}, ['*:*'], { ...OWNER, owner_type: 'company' })
    const { wrapper } = await open()
    const badge = wrapper.findAll('[data-slot="badge"]').find((b) => b.text() === 'Company')
    expect(badge?.classes()).toEqual(
      expect.arrayContaining(['bg-tag-violet', 'text-tag-violet-foreground']),
    )
  })

  it('styles Approve, Reject and the awaiting badge with the design tokens', async () => {
    signedIn()
    const { wrapper } = await open()
    expect(byId(wrapper, 'owner-identity-approve').classes()).toEqual(
      expect.arrayContaining(['bg-primary-accent', 'text-primary-accent-foreground']),
    )
    expect(byId(wrapper, 'owner-identity-reject').classes()).toEqual(
      expect.arrayContaining(['border-destructive-accent', 'text-destructive-accent']),
    )
    const badge = wrapper.find(
      '[data-testid="owner-identity-row-status"], [data-testid="owner-identity-status"]',
    )
    expect(badge.text()).toBe('Awaiting agent')
    expect(badge.classes()).toEqual(
      expect.arrayContaining(['bg-tag-warning', 'text-tag-warning-foreground']),
    )
  })

  it('shows what the API cannot do yet as disabled buttons', async () => {
    signedIn()
    const { wrapper } = await open()
    const disabled = wrapper.findAll('button[disabled]').map((b) => b.text())
    for (const label of [
      'View statements',
      'Deactivate',
      'Request documents',
      'Validate full paperwork',
    ]) {
      expect(disabled.some((text) => text.includes(label))).toBe(true)
    }
    // The bank row and the document row each have a disabled Approve / Reject.
    expect(disabled.filter((text) => text === 'Approve').length).toBeGreaterThanOrEqual(2)
  })

  it('does not offer invitation until the identity is verified', async () => {
    signedIn()
    const { wrapper } = await open()
    expect(wrapper.text()).toContain('Invite after identity is approved')
    expect(byId(wrapper, 'owner-invite').attributes('disabled')).toBeDefined()
  })

  it('sends the invitation once the identity is verified', async () => {
    const calls = signedIn({ 'POST /owners/owner-1/send-invitation': ok(null) }, ['*:*'], {
      ...OWNER,
      id_verification_status: 'verified',
    })
    const { wrapper } = await open()
    await byId(wrapper, 'owner-invite').trigger('click')
    await settle()
    expect(calls.filter((c) => c.route === 'POST /owners/owner-1/send-invitation')).toHaveLength(1)
    expect(wrapper.text()).toContain('The invitation was sent.')
  })

  it('approves the identity with a PATCH action, and asks before rejecting', async () => {
    const calls = signedIn({ 'PATCH /owners/owner-1': ok(OWNER) })
    const { wrapper } = await open()
    await byId(wrapper, 'owner-identity-approve').trigger('click')
    await settle()
    expect(calls.find((c) => c.route === 'PATCH /owners/owner-1')?.body).toEqual({
      action: 'verify_identity',
    })

    await byId(wrapper, 'owner-identity-reject').trigger('click')
    await settle()
    expect(calls.filter((c) => c.route === 'PATCH /owners/owner-1')).toHaveLength(1)
    expect(body().querySelector('[data-testid="confirm-action"]')).not.toBeNull()
  })

  it('hides the identity verdict while the owner has no documents', async () => {
    signedIn({ 'GET /owners/owner-1/documents': docs([]) })
    const { wrapper } = await open()
    expect(byId(wrapper, 'owner-identity-empty').exists()).toBe(true)
    expect(byId(wrapper, 'owner-identity-approve').exists()).toBe(false)
    expect(byId(wrapper, 'owner-identity-reject').exists()).toBe(false)
  })

  it('hides every write for a read-only user', async () => {
    signedIn({}, ['owners:read'])
    const { wrapper } = await open()
    for (const id of [
      'owner-edit',
      'owner-delete',
      'owner-bank-add',
      'owner-identity-add',
      'owner-identity-approve',
      'owner-invite',
    ]) {
      expect(byId(wrapper, id).exists()).toBe(false)
    }
    expect(wrapper.text()).toContain('AYANTS DROIT Bouaké Tiote')
  })

  it('refuses the page without owners:read', async () => {
    signedIn({}, ['properties:read'])
    const { wrapper } = await mountAt('/en/agency/owners/owner-1')
    await settle()
    expect(wrapper.find('[data-testid="owner-detail"]').exists()).toBe(false)
  })

  it('deletes with the reason and goes back to the list', async () => {
    const calls = signedIn({ 'DELETE /owners/owner-1': ok(null) })
    const { wrapper } = await open()
    await byId(wrapper, 'owner-delete').trigger('click')
    await settle()
    const reason = body().querySelector<HTMLTextAreaElement>('#owner-delete-reason')!
    reason.value = 'moved abroad'
    reason.dispatchEvent(new Event('input', { bubbles: true }))
    await settle()
    body().querySelector<HTMLButtonElement>('[data-testid="confirm-action-confirm"]')!.click()
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.owners'))
    expect(calls.find((c) => c.route === 'DELETE /owners/owner-1')?.query.reason).toBe(
      'moved abroad',
    )
    // The deleted owner is never fetched again.
    expect(calls.filter((c) => c.route === 'GET /owners/owner-1')).toHaveLength(1)
  })

  it('stays on the page and explains when the owner still has active properties', async () => {
    signedIn({ 'DELETE /owners/owner-1': fail(409, 'conflict') })
    const { wrapper } = await open()
    await byId(wrapper, 'owner-delete').trigger('click')
    await settle()
    body().querySelector<HTMLButtonElement>('[data-testid="confirm-action-confirm"]')!.click()
    await settle()
    expect(body().querySelector('[data-testid="owner-delete-error"]')?.textContent).toContain(
      'active properties',
    )
    expect(router.currentRoute.value.name).toBe('agency.owners.detail')
    expect(wrapper.exists()).toBe(true)
  })

  it('says so when the owner does not exist, without offering a retry', async () => {
    signedIn({ 'GET /owners/owner-1': fail(404, 'not_found') })
    const { wrapper } = await mountAt('/en/agency/owners/owner-1')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="owner-load-error"]').exists()).toBe(true),
    )
    expect(wrapper.get('[data-testid="owner-load-error"]').text()).toContain('could not be found')
    expect(wrapper.get('[data-testid="owner-load-error"]').text()).not.toContain('Try again')
  })

  it('shows an empty state for no bank account and keeps the page working if the list fails', async () => {
    signedIn({ 'GET /owners/owner-1/bank-accounts': fail(500, 'server_error') })
    const { wrapper } = await open()
    expect(byId(wrapper, 'owner-bank-error').exists()).toBe(true)
    expect(wrapper.text()).toContain('AYANTS DROIT Bouaké Tiote')
  })

  it('adds a bank account and refreshes the list', async () => {
    const calls = signedIn({
      'POST /owners/owner-1/bank-accounts': [201, { success: true, data: ACCOUNT }],
    })
    const { wrapper } = await open()
    await byId(wrapper, 'owner-bank-add').trigger('click')
    await settle()
    const set = async (name: string, value: string) => {
      const input = body().querySelector<HTMLInputElement>(`input[name="${name}"]`)!
      input.value = value
      input.dispatchEvent(new Event('input'))
      await settle()
    }
    await set('account_holder_name', ' Awa Koné ')
    await set('bank_name', 'Ecobank CI')
    await set('account_number', '1234567890')
    body().querySelector<HTMLButtonElement>('[data-testid="owner-bank-submit"]')!.click()
    await settle()
    const post = calls.find((c) => c.route === 'POST /owners/owner-1/bank-accounts')
    expect(post?.body).toMatchObject({
      account_holder_name: 'Awa Koné',
      bank_name: 'Ecobank CI',
      account_number: '1234567890',
      account_type: 'bank',
      is_primary: false,
    })
    expect(
      calls.filter((c) => c.route === 'GET /owners/owner-1/bank-accounts').length,
    ).toBeGreaterThanOrEqual(2)
  })

  it('loads the properties only on their tab', async () => {
    const calls = signedIn({
      'GET /owners/owner-1/properties': ok({
        properties: [
          {
            id: 'p1',
            title: 'Villa Cocody',
            property_type: 'villa',
            property_status: 'available',
            city: 'Abidjan',
            country: 'CI',
            region: '',
            owner_id: 'owner-1',
          },
        ],
        total: 1,
        page: 1,
        page_size: 20,
      }),
      'GET /owners/owner-1/properties/stats': ok({
        total_properties: 1,
        total_units: 1,
        occupancy_rate: 50,
        monthly_revenue: 150000,
        currency: 'XOF',
      }),
    })
    const { wrapper } = await open()
    expect(calls.some((c) => c.route.includes('/properties'))).toBe(false)
    await router.push('/en/agency/owners/owner-1?tab=properties')
    await settle()
    await vi.waitFor(() => expect(wrapper.text()).toContain('Villa Cocody'))
  })

  it('links to the page from the owners list', async () => {
    signedIn({
      'GET /owners': ok({ items: [OWNER], total: 1, page: 1, page_size: 20, total_pages: 1 }),
    })
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="view-owner"]').exists()).toBe(true))
    expect(wrapper.get('[data-testid="view-owner"]').attributes('href')).toContain(
      '/agency/owners/owner-1',
    )
  })
})
