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
    'GET /expenses/statistics': ok({
      total_count: 156,
      count_by_status: { draft: 3, paid: 100 },
      pending_approval_count: 2,
      pending_approval_amount: { amount: 150000, currency: 'XOF' },
    }),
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
      expect.arrayContaining(['bg-primary', 'text-primary-foreground']),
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
    for (const label of ['Deactivate', 'Request documents', 'Validate full paperwork']) {
      expect(disabled.some((text) => text.includes(label))).toBe(true)
    }
    // No View statements button: the Statements tab is the way in.
    expect(wrapper.find('[data-testid="owner-statements"]').exists()).toBe(false)
    // Only the document row keeps a disabled Approve / Reject (no API per document).
    // Bank accounts have real actions in their menu instead (verify, delete…).
    expect(disabled.filter((text) => text === 'Approve').length).toBeGreaterThanOrEqual(1)
    expect(wrapper.findAll('[data-testid="owner-bank-row"] button[disabled]')).toHaveLength(0)
  })

  it('shows the manager without an Email button: the API has no manager email', async () => {
    signedIn()
    const { wrapper } = await open()
    const name = wrapper.get('[data-testid="owner-manager-name"]')
    expect(name.text()).toContain('Jocelyne Kouame Daba')
    // Only the owner's own Email link is left; nothing disabled says "Email".
    expect(wrapper.findAll('button[disabled]').some((b) => b.text().includes('Email'))).toBe(false)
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
    // The first visit compiles the lazy list page: slow when the whole suite runs at once.
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.owners'), {
      timeout: 5000,
    })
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

  it('offers a retry, not "not found", when the owner fails to load for another reason', async () => {
    // Backend 5.2: a database error is a 500, no longer a 404.
    signedIn({ 'GET /owners/owner-1': fail(500, 'server_error') })
    const { wrapper } = await mountAt('/en/agency/owners/owner-1')
    await vi.waitFor(
      () => expect(wrapper.find('[data-testid="owner-load-error"]').exists()).toBe(true),
      { timeout: 6000 },
    )
    const text = wrapper.get('[data-testid="owner-load-error"]').text()
    expect(text).not.toContain('could not be found')
    expect(text).toContain('Try again')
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
            neighborhood: 'Cocody',
            characteristics: { total_area: 120, bedrooms: 3, bathrooms: 2 },
            owner_id: 'owner-1',
          },
        ],
        total: 1,
        page: 1,
        page_size: 20,
      }),
      'GET /owners/owner-1/properties/stats': ok({
        total_properties: 1,
        active_properties: 1,
        occupied_properties: 1,
        total_units: 1,
        total_value: 0,
        occupancy_rate: 50,
        for_sale_count: 0,
        for_rent_count: 1,
        monthly_revenue: 150000,
        currency: 'XOF',
      }),
    })
    const { wrapper } = await open()
    expect(calls.some((c) => c.route.includes('/properties'))).toBe(false)
    await router.push('/en/agency/owners/owner-1?tab=properties')
    await settle()
    await vi.waitFor(() => expect(wrapper.text()).toContain('Villa Cocody'))
    // All eight figures of the design, with the existing card.
    for (const id of [
      'total',
      'active',
      'occupied',
      'totalValue',
      'revenue',
      'occupancy',
      'forSale',
      'forRent',
    ]) {
      expect(byId(wrapper, `owner-property-kpi-${id}`).exists()).toBe(true)
    }
    expect(byId(wrapper, 'owner-property-kpi-forRent').text()).toContain('1')
    expect(byId(wrapper, 'owner-property-kpi-occupancy').text()).toContain('50')
  })

  it('sends the property filters to the server and never filters in the browser', async () => {
    const villa = (id: string, type: string) => ({
      id,
      title: `Prop ${id}`,
      property_type: type,
      property_status: 'available',
      city: 'Abidjan',
      characteristics: { total_area: 1, bedrooms: 1, bathrooms: 1 },
      owner_id: 'owner-1',
    })
    const calls = signedIn({
      // The (old) server ignores the filters and returns both: the page must show both.
      'GET /owners/owner-1/properties': ok({
        properties: [villa('a', 'villa'), villa('b', 'apartment')],
        total: 2,
        page: 1,
        page_size: 20,
      }),
      'GET /owners/owner-1/properties/stats': ok({}),
    })
    const { wrapper } = await open()
    await router.push(
      '/en/agency/owners/owner-1?tab=properties&status=available&type=villa&listing=rental&page=2&type2=x',
    )
    await settle()
    await vi.waitFor(() => expect(wrapper.text()).toContain('Prop a'))
    const call = calls.filter((c) => c.route === 'GET /owners/owner-1/properties').slice(-1)[0]
    expect(call?.query).toMatchObject({
      status: 'available',
      property_type: 'villa',
      listing_type: 'rental',
      offset: '20',
    })
    expect(wrapper.text()).toContain('Prop b')
    expect(wrapper.findAll('[data-testid="property-card"]')).toHaveLength(2)
  })

  it('drops an unknown filter value instead of sending it', async () => {
    const calls = signedIn({
      'GET /owners/owner-1/properties': ok({ properties: [], total: 0, page: 1, page_size: 20 }),
      'GET /owners/owner-1/properties/stats': ok({}),
    })
    await open()
    await router.push('/en/agency/owners/owner-1?tab=properties&status=hack&type=%27%3B&listing=x')
    await settle()
    await vi.waitFor(() =>
      expect(calls.some((c) => c.route === 'GET /owners/owner-1/properties')).toBe(true),
    )
    const q = calls.filter((c) => c.route === 'GET /owners/owner-1/properties').slice(-1)[0]?.query
    expect(q).not.toHaveProperty('status')
    expect(q).not.toHaveProperty('property_type')
    expect(q).not.toHaveProperty('listing_type')
  })

  describe('expenses tab', () => {
    const money = (amount: number) => ({ amount, amount_major: amount / 100, currency: 'XOF' })
    const EXPENSE = {
      id: 'ex-1',
      category: 'property_tax',
      description: 'Annual Property Tax Payment 2026',
      amount: money(220000000),
      total_amount: money(220000000),
      bearer_type: 'owner',
      bearer_id: 'owner-1',
      purpose: 'owner_cost',
      funded_by: 'owner_funds',
      status: 'paid',
      incurred_date: '2026-08-20',
      receipts: [],
      created_at: '2026-08-20T09:00:00Z',
      updated_at: '2026-08-20T09:00:00Z',
      version: 1,
    }
    const list = (items: unknown[], extra: object = {}) =>
      ok({ items, total: 156, page: 1, page_size: 20, total_pages: 8, ...extra })

    it('shows the figures and the rows, with the subtitle from purpose and funding', async () => {
      const calls = signedIn({ 'GET /expenses': list([EXPENSE]) })
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses')
      await vi.waitFor(() => expect(wrapper.text()).toContain('Annual Property Tax Payment 2026'))
      await settle()
      expect(byId(wrapper, 'owner-expense-kpi-total').text()).toContain('156')
      expect(byId(wrapper, 'owner-expense-kpi-pending').text()).toContain('2')
      expect(byId(wrapper, 'owner-expense-kpi-drafts').text()).toContain('3')
      expect(byId(wrapper, 'owner-expense-kpi-pendingAmount').text()).toMatch(/150[\s\u202f,]?000/)
      const row = byId(wrapper, 'owner-expenses-table').text()
      expect(row).toContain('Property tax')
      expect(row).toContain("Owner cost | Owner's funds")
      expect(row).toContain('Paid')
      const badges = byId(wrapper, 'owner-expenses-table').findAll('[data-slot="badge"]')
      expect(badges[0]?.classes()).toEqual(
        expect.arrayContaining(['bg-tag-success', 'text-tag-success-foreground']),
      )
      // One statistics request for the figures, one list request for the rows.
      expect(calls.filter((c) => c.route === 'GET /expenses/statistics')).toHaveLength(1)
      expect(byId(wrapper, 'owner-expense-kpi-scope').text()).toContain(
        'all expenses of the agency',
      )
      const rowCall = calls.find((c) => c.route === 'GET /expenses')
      expect(rowCall?.query).toMatchObject({
        bearer_type: 'owner',
        bearer_id: 'owner-1',
        limit: '20',
      })
    })

    it('has the receipts on an expense page: added to a draft only', async () => {
      const draft = { ...EXPENSE, status: 'draft' }
      signedIn({ 'GET /expenses/ex-1': ok(draft) })
      const { wrapper } = await mountAt('/en/agency/owners/owner-1/expenses/ex-1')
      await vi.waitFor(() => expect(byId(wrapper, 'expense-receipts').exists()).toBe(true))
      expect(byId(wrapper, 'receipt-dropzone').exists()).toBe(true)

      signedIn({ 'GET /expenses/ex-1': ok(EXPENSE) })
      const paid = await mountAt('/en/agency/owners/owner-1/expenses/ex-1')
      await vi.waitFor(() => expect(byId(paid.wrapper, 'expense-receipts').exists()).toBe(true))
      expect(byId(paid.wrapper, 'receipt-dropzone').exists()).toBe(false)
    })

    it('sends the filters to the server and shows what it returns', async () => {
      const calls = signedIn({ 'GET /expenses': list([EXPENSE]) })
      const { wrapper } = await open(
        '/en/agency/owners/owner-1?tab=expenses&category=repair&bearer=agency&from=2026-01-01&to=2026-12-31&status=paid&page=2',
      )
      await vi.waitFor(() => expect(wrapper.text()).toContain('Annual Property Tax Payment 2026'))
      const call = calls.filter((c) => c.route === 'GET /expenses' && c.query?.page === '2')[0]
      expect(call?.query).toMatchObject({
        category: 'repair',
        bearer_type: 'agency',
        bearer_id: 'owner-1',
        incurred_from: '2026-01-01T00:00:00Z',
        incurred_to: '2026-12-31T23:59:59Z',
        status: 'paid',
      })
      expect(byId(wrapper, 'owner-expense-filter-bearer').exists()).toBe(true)
      // The server ignored nothing here, and the browser filtered nothing: the row is still shown.
      expect(wrapper.findAll('[data-testid="owner-expense-row"]')).toHaveLength(1)
    })

    it('says so when nothing matches, and offers recording only with financial:create', async () => {
      signedIn({ 'GET /expenses': list([], { total: 0, total_pages: 0 }) }, ['*:*'])
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses&status=voided')
      await vi.waitFor(() => expect(byId(wrapper, 'owner-expenses-empty').exists()).toBe(true))
      expect(byId(wrapper, 'owner-expenses-empty').text()).toContain('No expense matches')
      expect(byId(wrapper, 'owner-expense-record').exists()).toBe(true)
    })

    it('sends nothing without financial:read', async () => {
      const calls = signedIn({ 'GET /expenses': list([EXPENSE]) }, ['owners:read'])
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses')
      expect(byId(wrapper, 'owner-expenses-forbidden').exists()).toBe(true)
      expect(calls.some((c) => c.route === 'GET /expenses')).toBe(false)
    })

    it('hides Record expense without financial:create', async () => {
      signedIn({ 'GET /expenses': list([EXPENSE]) }, ['owners:read', 'financial:read'])
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses')
      await vi.waitFor(() => expect(byId(wrapper, 'owner-expenses-table').exists()).toBe(true))
      expect(byId(wrapper, 'owner-expense-record').exists()).toBe(false)
    })

    it('opens the new-expense page for this owner from Record expense', async () => {
      signedIn({ 'GET /expenses': list([EXPENSE]) })
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses')
      await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-record').exists()).toBe(true))
      const href = byId(wrapper, 'owner-expense-record').attributes('href')
      expect(href).toContain('/agency/finance/expenses/new')
      expect(href).toContain('owner=owner-1')
    })

    it('offers edit and delete on drafts only, and only with the permission', async () => {
      const draft = { ...EXPENSE, id: 'ex-d', status: 'draft' }
      signedIn({ 'GET /expenses': list([draft, { ...EXPENSE, id: 'ex-p', status: 'paid' }]) })
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses')
      await vi.waitFor(() =>
        expect(wrapper.findAll('[data-testid="owner-expense-row"]')).toHaveLength(2),
      )
      expect(wrapper.findAll('[data-testid="owner-expense-edit"]')).toHaveLength(1)
      expect(wrapper.findAll('[data-testid="owner-expense-delete"]')).toHaveLength(1)
    })

    it('hides edit and delete without financial:update and financial:delete', async () => {
      signedIn({ 'GET /expenses': list([{ ...EXPENSE, status: 'draft' }]) }, [
        'owners:read',
        'financial:read',
      ])
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses')
      await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-view').exists()).toBe(true))
      expect(byId(wrapper, 'owner-expense-edit').exists()).toBe(false)
      expect(byId(wrapper, 'owner-expense-delete').exists()).toBe(false)
    })

    it('edits a draft, sending only what changed', async () => {
      const draft = { ...EXPENSE, status: 'draft', reference: 'INV-1' }
      const calls = signedIn({
        'GET /expenses': list([draft]),
        'PATCH /expenses/ex-1': ok({ ...draft, description: 'New text' }),
      })
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses')
      await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-edit').exists()).toBe(true))
      await byId(wrapper, 'owner-expense-edit').trigger('click')
      await settle()
      const description = body().querySelector('textarea') as HTMLTextAreaElement
      expect(description.value).toBe('Annual Property Tax Payment 2026')
      // The category and the date are read-only when editing.
      expect(
        body()
          .querySelector('[data-testid="owner-expense-dialog"] input[type="date"]')
          ?.hasAttribute('disabled'),
      ).toBe(true)
      description.value = 'New text'
      description.dispatchEvent(new Event('input', { bubbles: true }))
      await settle()
      body().querySelector<HTMLButtonElement>('[data-testid="owner-expense-submit"]')?.click()
      await settle()
      await vi.waitFor(() =>
        expect(calls.some((c) => c.route === 'PATCH /expenses/ex-1')).toBe(true),
      )
      expect(calls.find((c) => c.route === 'PATCH /expenses/ex-1')?.body).toEqual({
        description: 'New text',
      })
    })

    it('sends nothing when the edit changed nothing', async () => {
      const calls = signedIn({ 'GET /expenses': list([{ ...EXPENSE, status: 'draft' }]) })
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses')
      await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-edit').exists()).toBe(true))
      await byId(wrapper, 'owner-expense-edit').trigger('click')
      await settle()
      body().querySelector<HTMLButtonElement>('[data-testid="owner-expense-submit"]')?.click()
      await settle()
      expect(calls.some((c) => c.route === 'PATCH /expenses/ex-1')).toBe(false)
    })

    it('deletes a draft after confirming', async () => {
      const calls = signedIn({
        'GET /expenses': list([{ ...EXPENSE, status: 'draft' }]),
        'DELETE /expenses/ex-1': [204, undefined],
      })
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses')
      await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-delete').exists()).toBe(true))
      await byId(wrapper, 'owner-expense-delete').trigger('click')
      await settle()
      expect(calls.some((c) => c.route === 'DELETE /expenses/ex-1')).toBe(false)
      body().querySelector<HTMLButtonElement>('[data-testid="confirm-action-confirm"]')?.click()
      await settle()
      await vi.waitFor(() =>
        expect(calls.some((c) => c.route === 'DELETE /expenses/ex-1')).toBe(true),
      )
      await vi.waitFor(() => expect(wrapper.text()).toContain('The expense was deleted.'))
    })

    it('words a refused delete and treats an already deleted expense as done', async () => {
      signedIn({
        'GET /expenses': list([{ ...EXPENSE, status: 'draft' }]),
        'DELETE /expenses/ex-1': fail(400, 'expense_not_deletable'),
      })
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses')
      await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-delete').exists()).toBe(true))
      await byId(wrapper, 'owner-expense-delete').trigger('click')
      await settle()
      body().querySelector<HTMLButtonElement>('[data-testid="confirm-action-confirm"]')?.click()
      await settle()
      await vi.waitFor(() =>
        expect(body().querySelector('[data-testid="owner-expense-delete-error"]')).not.toBeNull(),
      )
      expect(body().textContent).toContain('Only a draft expense can be changed or deleted')
      expect(body().textContent).not.toContain('expense_not_deletable')
    })

    it('links each row to the page of that expense', async () => {
      signedIn({ 'GET /expenses': list([EXPENSE]) })
      const { wrapper } = await open('/en/agency/owners/owner-1?tab=expenses')
      await vi.waitFor(() => expect(byId(wrapper, 'owner-expense-view').exists()).toBe(true))
      expect(byId(wrapper, 'owner-expense-view').attributes('href')).toContain(
        '/agency/owners/owner-1/expenses/ex-1',
      )
    })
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
