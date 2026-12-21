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

const OWNER = {
  id: 'owner-1',
  created_at: '2026-01-10T09:00:00Z',
  first_name: '',
  last_name: '',
  company_name: 'AYANTS DROIT Bouaké Tiote',
  email: 'koualyna@example.com',
  owner_type: 'joint_tenancy',
  owner_code: 'P-SV9T4',
  status: 'active',
  verification_status: 'pending',
  id_verification_status: 'pending',
  invitation_status: 'none',
  has_linked_user: false,
  version: 1,
}
const STATEMENT = {
  id: 'st-1',
  statement_number: 'OS-2026-10',
  owner_id: 'owner-1',
  owner_name: 'AYANTS DROIT Bouaké Tiote',
  period: { start_date: '2026-10-01T00:00:00Z', end_date: '2026-10-31T00:00:00Z' },
  status: 'sent',
  amount_due: { amount: 150000, currency: 'XOF' },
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
    'GET /owners/owner-1': ok(OWNER),
    'GET /owners/owner-1/bank-accounts': ok([]),
    'GET /owners/owner-1/documents': ok({
      items: [],
      total: 0,
      page: 1,
      page_size: 20,
      total_pages: 0,
    }),
    'GET /owners/owner-1/statements': ok({ statements: [STATEMENT], total: 1, total_pages: 1 }),
    ...extra,
  })
}

const settle = async () => {
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}

async function open(path: string, testid: string) {
  const mounted = await mountAt(path)
  await vi.waitFor(() =>
    expect(mounted.wrapper.find(`[data-testid="${testid}"]`).exists()).toBe(true),
  )
  await settle()
  return mounted
}

describe('owner Statements tab', () => {
  it("opens from View statements as the Statements tab and lists the owner's statements", async () => {
    const calls = signedIn()
    const { wrapper } = await open('/en/agency/owners/owner-1', 'owner-detail')
    const link = wrapper.find('[data-testid="owner-statements"]')
    expect(link.attributes('href')).toContain('tab=statements')
    await link.trigger('click')
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="owner-statement-row"]')).toHaveLength(1),
    )
    const text = wrapper.text()
    expect(text).toContain('OS-2026-10')
    expect(text).toContain('Sent')
    expect(text).toMatch(/150[\s\u202f,]?000/)
    expect(text).not.toContain('Coming soon')
    const call = calls.find((c) => c.route === 'GET /owners/owner-1/statements')
    expect(call?.query).toMatchObject({ page: '1', limit: '20' })
  })

  it('offers the button only with agency_financials:view', async () => {
    signedIn({}, ['owners:read'])
    const { wrapper } = await open('/en/agency/owners/owner-1', 'owner-detail')
    expect(wrapper.find('[data-testid="owner-statements"]').exists()).toBe(false)
  })

  it('says so, and sends nothing, without the permission', async () => {
    const calls = signedIn({}, ['owners:read'])
    const { wrapper } = await open('/en/agency/owners/owner-1?tab=statements', 'owner-detail')
    expect(wrapper.find('[data-testid="owner-statements-forbidden"]').exists()).toBe(true)
    expect(calls.some((c) => c.route === 'GET /owners/owner-1/statements')).toBe(false)
  })

  it('sends the old statements address to the tab', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/owners/owner-1/statements')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-detail"]').exists()).toBe(true))
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="owner-statement-row"]')).toHaveLength(1),
    )
  })

  it('shows the empty state', async () => {
    signedIn({ 'GET /owners/owner-1/statements': ok({ statements: null, total: 0 }) })
    const { wrapper } = await open('/en/agency/owners/owner-1?tab=statements', 'owner-detail')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="owner-statements-empty"]').exists()).toBe(true),
    )
  })

  it('shows a readable error and can try again', async () => {
    const calls = signedIn({ 'GET /owners/owner-1/statements': fail(403, 'forbidden') })
    const { wrapper } = await open('/en/agency/owners/owner-1?tab=statements', 'owner-detail')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="owner-statements-error"]').exists()).toBe(true),
    )
    expect(wrapper.text()).not.toContain('forbidden')
    expect(
      calls.filter((c) => c.route === 'GET /owners/owner-1/statements').length,
    ).toBeGreaterThan(0)
  })
})
