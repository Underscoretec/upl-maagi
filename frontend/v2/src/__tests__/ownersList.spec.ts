import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { filtersFromQuery } from '../features/owners/composables/useOwnerList'
import { initials, ownerDisplayName } from '../features/owners/display'
import { ownerKpis } from '../features/owners/stats'
import type { ApiOwner } from '../features/owners/types'
import { applyBrand } from '../lib/brand'
import { formatPhone } from '../lib/phone'
import {
  authResponse,
  fail,
  lastCall,
  mockApi,
  mountAt,
  ok,
  router,
  setBrowserLanguages,
} from './helpers'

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
function owner(n: number, extra: Partial<ApiOwner> = {}): ApiOwner {
  return {
    id: `owner-${n}`,
    created_at: '2026-01-10T09:00:00Z',
    first_name: 'Awa',
    last_name: `Koné ${n}`,
    email: `awa${n}@example.com`,
    phone: '+2250700000000',
    owner_type: 'individual',
    owner_code: `P-TEST${n}`,
    status: 'active',
    verification_status: 'verified',
    id_verification_status: 'verified',
    properties_count: n,
    ...extra,
  }
}

/** The backend's standard page (SendPaginatedResponse). */
function page(items: ApiOwner[], total = items.length, pageNumber = 1) {
  const pageSize = 20
  const totalPages = Math.ceil(total / pageSize)
  return ok({
    items,
    total,
    page: pageNumber,
    page_size: pageSize,
    total_pages: totalPages,
    has_next: pageNumber < totalPages,
    has_previous: pageNumber > 1,
  })
}

/** A returning agency user; GET /owners answers with `owners`. */
const STATS = {
  total: { count: 13, previous_month: 10, change: 3, change_percent: 30 },
  by_status: { active: { count: 12, previous_month: 10, change: 2, change_percent: 20 } },
  by_owner_type: {
    individual: { count: 9, previous_month: 8, change: 1, change_percent: 12.5 },
    company: { count: 3, previous_month: 2, change: 1, change_percent: 50 },
    trust: { count: 1, previous_month: 0, change: 1 },
  },
}

function signedIn(
  owners: Parameters<typeof mockApi>[0][string],
  stats: Parameters<typeof mockApi>[0][string] = () => ok(STATS),
  extra: Parameters<typeof mockApi>[0] = {},
) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: '*:*' }],
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /owners': owners,
    'GET /owners/stats': stats,
    ...extra,
  })
}

const ownerCalls = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'GET /owners')

describe('owner display', () => {
  it('names individuals by person and others by entity, with two initials', () => {
    expect(ownerDisplayName(owner(1))).toBe('Awa Koné 1')
    expect(
      ownerDisplayName(owner(2, { owner_type: 'company', company_name: 'Baobab Immobilier' })),
    ).toBe('Baobab Immobilier')
    expect(initials('Pierre Agbedjro')).toBe('PA')
    expect(initials('')).toBe('?')
  })

  it('reads filters from the URL and ignores invalid values', () => {
    expect(filtersFromQuery({})).toEqual({ page: 1 })
    expect(filtersFromQuery({ page: '3', status: 'pending' })).toEqual({
      page: 3,
      status: 'pending',
    })
    expect(filtersFromQuery({ page: '-2', status: 'deleted', search: '  ' })).toEqual({ page: 1 })
  })
})

describe('owner statistics', () => {
  it('adds up every type but individual as corporate, with a change only when last month had owners', () => {
    const kpis = ownerKpis(STATS)
    expect(kpis.total).toMatchObject({ value: 13, change: 30 })
    expect(kpis.active.value).toBe(12)
    expect(kpis.individual).toMatchObject({ value: 9, change: 12.5 })
    // company 3 + trust 1 = 4, against 2 + 0 last month: +100 %.
    expect(kpis.corporate).toMatchObject({ value: 4, change: 100 })
  })

  it('gives zero and no change for what the server does not count, never a made-up number', () => {
    const kpis = ownerKpis({
      total: { count: 0, previous_month: 0, change: 0 },
      by_status: {},
      by_owner_type: {},
    })
    expect(kpis.active).toEqual({ id: 'active', value: 0, change: null })
    expect(kpis.corporate).toEqual({ id: 'corporate', value: 0, change: null })
    expect(kpis.total.change).toBeNull()
  })
})

describe('owners list', () => {
  it('filters the list from a card, the whole card being its link', async () => {
    const calls = signedIn(page([owner(1)]))
    const { wrapper } = await mountAt('/en/agency/owners')
    const link = (id: string) => wrapper.find(`[data-testid="owner-kpi-${id}"] a`)
    for (const [id, query] of [
      ['active', { status: 'active' }],
      ['individual', { type: 'individual' }],
      ['total', {}],
    ] as const) {
      await link(id).trigger('click')
      await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual(query))
    }
    // The API was asked for each filter (the unfiltered list is already cached).
    expect(ownerCalls(calls).map((c) => c.query.status ?? c.query.categories)).toEqual([
      undefined,
      'active',
      'individual',
    ])
    expect(link('active').classes()).toContain('after:inset-0')
    // GET /owners cannot ask for the four types "Corporate" counts.
    expect(link('corporate').exists()).toBe(false)
  })

  it('shows the agency’s owners from the API', async () => {
    const calls = signedIn(
      page([
        owner(1),
        owner(2, {
          owner_type: 'joint_tenancy',
          status: 'pending',
          company_name: 'Famille Dosso',
          manager_name: 'Fatou Dosso',
        }),
      ]),
    )
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="owner-row"]')).toHaveLength(2))

    expect(ownerCalls(calls)[0]?.query).toEqual({ page: '1', page_size: '20' })
    const [first, second] = wrapper.findAll('[data-testid="owner-row"]')
    expect(first!.text()).toContain('Awa Koné 1')
    expect(first!.text()).toContain('P-TEST1')
    expect(first!.text()).toContain('Individual')
    expect(first!.text()).toContain('Active')
    expect(second!.text()).toContain('Famille Dosso')
    expect(second!.text()).toContain('Joint tenancy')
    expect(second!.text()).toContain('Pending')

    // The cards come from GET /owners/stats, not from the loaded page.
    expect(wrapper.findAll('[data-testid^="owner-kpi-"]')).toHaveLength(4)
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="owner-kpi-total"]').text()).toContain('13'),
    )
    expect(wrapper.get('[data-testid="owner-kpi-active"]').text()).toContain('12')
    expect(wrapper.get('[data-testid="owner-kpi-individual"]').text()).toContain('9')
    // Corporate adds every type but individual: 3 + 1.
    expect(wrapper.get('[data-testid="owner-kpi-corporate"]').text()).toContain('4')
    // The list's own requests never carry the stats.
    expect(ownerCalls(calls)).toHaveLength(1)
    expect(document.title).toBe('Owners · MAAGI')
  })

  it('opens the owner when its name is clicked', async () => {
    signedIn(page([owner(1)]))
    const { wrapper } = await mountAt('/en/agency/owners')
    const link = await vi.waitFor(() => wrapper.get('[data-testid="owner-name-link"]'))
    expect(link.text()).toBe('Awa Koné 1')
    expect(link.attributes('href')).toBe('/en/agency/owners/owner-1')
    await link.trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/owners/owner-1'),
    )
  })

  it('shows "—" and no change when the statistics cannot be loaded', async () => {
    signedIn(page([owner(1)]), () => fail(500, 'server_error'))
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-row"]').exists()).toBe(true))
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="owner-kpi-total"]').text()).toContain('—'),
    )
    // The list itself still works, and no invented figure appears.
    expect(wrapper.get('[data-testid="owner-kpi-total"]').text()).not.toContain('%')
  })

  it("shows each owner's main contact, a person as their own, and flags an organisation without one", async () => {
    signedIn(
      page([
        owner(1),
        owner(2, {
          owner_type: 'company',
          company_name: 'Baobab Immobilier',
          primary_contact: { full_name: 'Yao Kouadio', salutation: 'mr', phone: '+2250707070707' },
        }),
        owner(3, { owner_type: 'company', company_name: 'Lagune Invest' }),
      ]),
    )
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="owner-row"]')).toHaveLength(3))
    const cells = wrapper.findAll('[data-testid="owner-contact-cell"]').map((c) => c.text())
    expect(cells[0]).toContain('Awa Koné 1')
    expect(cells[0]).toContain('Own contact')
    expect(cells[1]).toContain('Mr Yao Kouadio')
    expect(cells[1]).toContain(formatPhone('+2250707070707'))
    expect(cells[2]).toBe('No contact')
  })

  it('has one Bulk options button, and no “coming soon” placeholder behind it', async () => {
    signedIn(page([owner(1)]))
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-row"]').exists()).toBe(true))
    expect(wrapper.findAll('[data-testid="bulk-options"]')).toHaveLength(1)
    const labelled = wrapper.findAll('button').filter((b) => b.text().includes('Bulk options'))
    expect(labelled).toHaveLength(1)
  })

  it('renders in French', async () => {
    signedIn(page([owner(1)]))
    const { wrapper } = await mountAt('/fr/agency/owners')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-row"]').exists()).toBe(true))
    expect(wrapper.text()).toContain('Propriétaires')
    expect(wrapper.text()).toContain('Particulier')
    expect(wrapper.text()).toContain('Actif')
    // French puts a space before the colon.
    const statusPill = wrapper.get('[data-testid="status-filter"]')
    expect(statusPill.text()).toBe('Statut')
    expect(statusPill.attributes('aria-label')).toBe('Statut : Tous')
    expect(wrapper.get('[data-testid="pagination-summary"]').text()).toBe('1–1 sur 1')
  })

  it('filters by owner type in the URL, and ignores a type the API does not know', async () => {
    expect(filtersFromQuery({ type: 'company' })).toEqual({ page: 1, ownerType: 'company' })
    expect(filtersFromQuery({ type: 'alien' })).toEqual({ page: 1 })
    const calls = signedIn(page([owner(1)]))
    await mountAt('/en/agency/owners?type=company&status=active')
    await vi.waitFor(() => expect(ownerCalls(calls)).toHaveLength(1))
    expect(ownerCalls(calls)[0]?.query).toMatchObject({ categories: 'company', status: 'active' })
    expect(ownerCalls(calls)[0]?.query).not.toHaveProperty('owner_type')
  })

  it('searches on the server after a pause in typing, from page 1, and keeps it in the URL', async () => {
    const calls = signedIn(page([owner(1)], 45))
    const { wrapper } = await mountAt('/en/agency/owners?page=2&status=active')
    await vi.waitFor(() => expect(ownerCalls(calls)).toHaveLength(1))
    const input = wrapper.get('[data-testid="owners-search"] input')
    await input.setValue('  Kouamé ')
    // Nothing is asked while typing.
    expect(ownerCalls(calls)).toHaveLength(1)
    await vi.waitFor(() => expect(router.currentRoute.value.query.search).toBe('Kouamé'), {
      timeout: 2000,
    })
    expect(router.currentRoute.value.query.page).toBeUndefined()
    expect(router.currentRoute.value.query.status).toBe('active')
    await vi.waitFor(() =>
      expect(lastCall(ownerCalls(calls))?.query).toMatchObject({
        search: 'Kouamé',
        status: 'active',
        page: '1',
      }),
    )
  })

  it('reads the search from the URL, and clearing it shows every owner again', async () => {
    const calls = signedIn(page([owner(1)]))
    const { wrapper } = await mountAt('/en/agency/owners?search=awa')
    await vi.waitFor(() => expect(ownerCalls(calls)).toHaveLength(1))
    expect(ownerCalls(calls)[0]?.query.search).toBe('awa')
    const input = wrapper.get<HTMLInputElement>('[data-testid="owners-search"] input')
    expect(input.element.value).toBe('awa')
    await wrapper.get('[data-testid="list-search-clear"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query.search).toBeUndefined())
    await vi.waitFor(() => expect(lastCall(ownerCalls(calls))?.query).not.toHaveProperty('search'))
  })

  it('caps a search that came in a hand-made link', () => {
    expect(filtersFromQuery({ search: 'x'.repeat(300) }).search).toHaveLength(100)
  })

  it('filters by the status in the URL', async () => {
    const calls = signedIn(page([owner(1)]))
    await mountAt('/en/agency/owners?status=active')
    await vi.waitFor(() => expect(ownerCalls(calls)).toHaveLength(1))
    expect(ownerCalls(calls)[0]?.query.status).toBe('active')
  })

  it('moves between pages through the URL', async () => {
    const calls = signedIn((_body, _init, query) =>
      page([owner(Number(query.page) * 100)], 45, Number(query.page)),
    )
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="pagination-summary"]').text()).toBe('Showing 1–20 of 45'),
    )

    await wrapper.get('[data-testid="pagination-next"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query.page).toBe('2'))
    await vi.waitFor(() => expect(ownerCalls(calls).slice(-1)[0]?.query.page).toBe('2'))
    await vi.waitFor(() => expect(wrapper.text()).toContain('Awa Koné 200'))
  })

  it('says when no owner matches the filters, and clears them', async () => {
    signedIn(page([], 0))
    const { wrapper } = await mountAt('/en/agency/owners?status=inactive')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owners-empty"]').exists()).toBe(true))
    expect(wrapper.text()).toContain('No owners match these filters')

    const clear = wrapper.findAll('button').find((b) => b.text() === 'Clear filters')
    await clear!.trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query.status).toBeUndefined())
  })

  it('shows “Clear filters” in the toolbar only while a filter applies, and clears them all', async () => {
    signedIn(page([owner(1)]))
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Awa Koné 1'))
    expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false)

    await router.replace('/en/agency/owners?status=active&type=company&search=awa')
    const clear = await vi.waitFor(() => wrapper.get('[data-testid="clear-filters"]'))
    await clear.trigger('click')
    await vi.waitFor(() => {
      const { query } = router.currentRoute.value
      expect(query.status ?? query.type ?? query.search).toBeUndefined()
    })
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false),
    )
    expect(wrapper.get<HTMLInputElement>('[data-testid="owners-search"] input').element.value).toBe(
      '',
    )
  })

  it('shows an error with a retry when the list fails', async () => {
    let fails = true
    signedIn(() => (fails ? fail(500, 'server_error') : page([owner(1)])))
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owners-error"]').exists()).toBe(true))
    expect(wrapper.text()).toContain('The owners could not be loaded.')

    fails = false
    await wrapper.get('[data-testid="owners-retry"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="owner-row"]')).toHaveLength(1))
  })

  it('explains a missing permission instead of a generic error', async () => {
    signedIn(fail(403, 'forbidden'))
    const { wrapper } = await mountAt('/en/agency/owners')
    await flushPromises()
    await vi.waitFor(() =>
      expect(wrapper.text()).toContain('You do not have access to the owners.'),
    )
  })
})

async function chooseFilter(testid: string, label: string) {
  document
    .querySelector<HTMLElement>(`[data-testid="${testid}"]`)!
    .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
  await flushPromises()
  const item = [...document.querySelectorAll<HTMLElement>('[role="menuitemradio"]')].find(
    (el) => el.textContent?.trim() === label,
  )
  if (!item) throw new Error(`No "${label}" in the menu`)
  item.click()
  await flushPromises()
}

async function openMenu(testid: string) {
  document
    .querySelector<HTMLElement>(`[data-testid="${testid}"]`)!
    .dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
  await flushPromises()
}
const inDocument = (testid: string) => document.querySelector<HTMLElement>(`[data-testid="${testid}"]`)

describe('owner directory', () => {
  it('sends every filter and the order from the URL, and ignores values the list does not offer', async () => {
    expect(filtersFromQuery({ eng: 'tax', docs: 'maybe', sort: 'random', contact: 'x' })).toEqual({ page: 1 })
    const calls = signedIn(page([owner(1)]))
    await mountAt(
      '/en/agency/owners?type=succession&contact=missing&contact_name=Yao&props=with&eng=rental&payout=missing&docs=complete&sort=name',
    )
    await vi.waitFor(() => expect(ownerCalls(calls)).toHaveLength(1))
    expect(ownerCalls(calls)[0]?.query).toMatchObject({
      categories: 'succession',
      contact: 'missing',
      contact_name: 'Yao',
      properties: 'with',
      engagement: 'rental',
      payout_account: 'missing',
      documents: 'complete',
      sort_by: 'name',
      sort_order: 'asc',
    })
  })

  it('filters from a pill, from page 1, and counts it for "Clear filters"', async () => {
    const calls = signedIn(page([owner(1)], 45))
    const { wrapper } = await mountAt('/en/agency/owners?page=2')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Awa Koné 1'))

    await chooseFilter('contact-filter', 'No contact')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({ contact: 'missing' }))
    await vi.waitFor(() => expect(lastCall(ownerCalls(calls))?.query.contact).toBe('missing'))
    expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(true)

    await chooseFilter('engagement-filter', 'No active engagement')
    await vi.waitFor(() => expect(router.currentRoute.value.query.eng).toBe('none'))
    // Tax engagements come later: not offered yet.
    await openMenu('engagement-filter')
    expect(document.body.textContent).not.toContain('Tax')
  })

  it('shows, hides and reorders columns, and keeps the choice for this user', async () => {
    signedIn(page([owner(1, { engagement_types: ['rental'], has_payout_account: false })]))
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-row"]').exists()).toBe(true))
    const headers = () => wrapper.findAll('[data-testid^="owner-col-"]').map((h) => h.attributes('data-testid'))
    expect(headers()).toEqual([
      'owner-col-name', 'owner-col-code', 'owner-col-type', 'owner-col-contact',
      'owner-col-phone', 'owner-col-properties', 'owner-col-status',
    ])

    await wrapper.get('[data-testid="owner-columns"]').trigger('click')
    await flushPromises()
    const toggle = (column: string) =>
      inDocument(`owner-column-${column}`)!.querySelector<HTMLElement>('[role="checkbox"]')!.click()
    toggle('phone')
    await flushPromises()
    toggle('engagements')
    await flushPromises()
    // Move "Engagements" above "Properties".
    inDocument('owner-column-engagements')!.querySelector<HTMLElement>('button[aria-label="Move Engagements up"]')!.click()
    await flushPromises()

    expect(headers()).toEqual([
      'owner-col-name', 'owner-col-code', 'owner-col-type', 'owner-col-contact',
      'owner-col-engagements', 'owner-col-properties', 'owner-col-status',
    ])
    expect(wrapper.get('[data-testid="owner-row"]').text()).toContain('Rental')

    wrapper.unmount()
    const again = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(again.wrapper.find('[data-testid="owner-row"]').exists()).toBe(true))
    expect(again.wrapper.find('[data-testid="owner-col-engagements"]').exists()).toBe(true)
    expect(again.wrapper.find('[data-testid="owner-col-phone"]').exists()).toBe(false)
  })

  it("deactivates one owner from its row menu, through the same confirmation", async () => {
    const patch = signedIn(page([owner(1), owner(2)]), undefined, {
      'PATCH /owners/bulk-status': ok({
        processed: 1,
        failed: 0,
        results: [{ owner_id: 'owner-2', status: 'success' }],
      }),
    })
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="owner-row"]')).toHaveLength(2))

    const menus = wrapper.findAll('[data-testid="owner-row-menu"]')
    await menus[1]!.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    inDocument('owner-row-deactivate')!.click()
    await flushPromises()
    const confirm = [...document.querySelectorAll<HTMLElement>('[role="dialog"] button')].find(
      (b) => b.textContent?.trim() === 'Deactivate',
    )!
    confirm.click()
    await vi.waitFor(() =>
      expect(lastCall(patch.filter((c) => c.route === 'PATCH /owners/bulk-status'))?.body).toMatchObject({
        owner_ids: ['owner-2'],
        status: 'inactive',
      }),
    )
  })

  it('exports the ticked owners, with their contact and without identity numbers', async () => {
    signedIn(
      page([
        owner(1),
        owner(2, { owner_type: 'company', company_name: '=Baobab', primary_contact: { full_name: 'Yao Kouadio' } }),
      ]),
    )
    let blob: Blob | null = null
    URL.createObjectURL = (b: Blob | MediaSource) => ((blob = b as Blob), 'blob:owners')
    URL.revokeObjectURL = () => {}
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="owner-row"]')).toHaveLength(2))
    await wrapper.get('[aria-label="Select =Baobab"]').trigger('click')
    await openMenu('bulk-options')
    inDocument('owners-export-selected')!.click()
    await flushPromises()

    const text = await (blob as unknown as Blob).text()
    expect(text).toContain('Name,Reference,Type,Email,Phone,Contact,Contact phone,Status')
    expect(text).toContain("'=Baobab,P-TEST2,Company")
    expect(text).toContain('Yao Kouadio')
    expect(text).not.toContain('Awa Koné 1')
    expect(document.body.textContent).toContain('1 owner exported.')
  })

  it('assigns a main contact to the ticked owners, skipping one who already has that person', async () => {
    const all = signedIn(
      page([
        // Shown through its legal representative (no contact yet): still assigned.
        owner(1, {
          owner_type: 'company',
          company_name: 'Baobab Immobilier',
          primary_contact: { full_name: 'Yao Kouadio', role: 'legal_representative' },
        }),
        owner(2, {
          owner_type: 'company',
          company_name: 'Lagune Invest',
          primary_contact: { full_name: 'Yao Kouadio', role: 'contact' },
        }),
      ]),
      undefined,
      {
        'POST /owners/owner-1/representatives': ok({
          id: 'rep-1',
          role: 'contact',
          full_name: 'Yao Kouadio',
        }),
      },
    )
    const { wrapper } = await mountAt('/en/agency/owners')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="owner-row"]')).toHaveLength(2))
    await wrapper.get('[aria-label="Select all owners on this page"]').trigger('click')
    await openMenu('bulk-options')
    inDocument('owners-assign-contact')!.click()
    await flushPromises()

    const dialog = inDocument('assign-contact-dialog')!
    expect(dialog.textContent).toContain('the 2 selected owners')
    const name = dialog.querySelector<HTMLInputElement>('input[name="full_name"]')!
    name.value = 'Yao Kouadio'
    name.dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()
    inDocument('assign-contact-save')!.click()

    await vi.waitFor(() => expect(inDocument('assign-contact-dialog')).toBeNull())
    const reps = all.filter((c) => c.route.startsWith('POST /owners/') && c.route.endsWith('/representatives'))
    expect(reps.map((c) => c.route)).toEqual(['POST /owners/owner-1/representatives'])
    expect(reps[0]?.body).toEqual({ role: 'contact', full_name: 'Yao Kouadio', is_primary: true })
    expect(document.body.textContent).toContain('Yao Kouadio is now the contact of 1 owner.')
    expect(document.body.textContent).toContain('1 owner already had Yao Kouadio as contact.')
  })

  it('speaks French on the new filters', async () => {
    signedIn(page([owner(1)]))
    const { wrapper } = await mountAt('/fr/agency/owners')
    await vi.waitFor(() => expect(wrapper.find('[data-testid="owner-row"]').exists()).toBe(true))
    expect(wrapper.get('[data-testid="payoutAccount-filter"]').text()).toBe('Compte de versement')
    expect(wrapper.get('[data-testid="owner-columns"]').text()).toBe('Colonnes')
    expect(wrapper.text()).toContain('Son propre contact')
  })
})
