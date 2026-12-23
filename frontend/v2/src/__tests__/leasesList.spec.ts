import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper } from '@vue/test-utils'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { filtersFromQuery, nextSort, parseSort } from '../features/leases/composables/useLeaseList'
import type { ApiLeaseListItem, ApiLeaseStats } from '../features/leases/types'
import { applyBrand } from '../lib/brand'
import { readBlobText } from '../lib/download'
import { formatMoney } from '../lib/format'
import {
  authResponse,
  fail,
  lastCall,
  mockApi,
  mountAt,
  ok,
  router,
  setBrowserLanguages,
  type ApiCall,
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

// Invented places and people (docs/DEVELOPMENT_GUIDE.md §16).
function lease(n: number, extra: Partial<ApiLeaseListItem> = {}): ApiLeaseListItem {
  return {
    id: `lease-${n}`,
    lease_number: `LSE-000${n}`,
    status: 'active',
    property_id: 'property-1',
    unit_id: 'unit-1',
    renter_id: 'renter-1',
    monthly_rent: { amount: 150000, currency: 'XOF' },
    start_date: '2026-03-01T00:00:00Z',
    end_date: '2027-02-28T00:00:00Z',
    property_name: 'Résidence Test',
    property_code: 'VTEST-1',
    unit_number: 'B2',
    renter_name: 'Kouassi Yao',
    renter_code: 'RNT-0001',
    ...extra,
  }
}

const STATS: ApiLeaseStats = {
  total: 14,
  active: 9,
  draft: 3,
  expiring_soon: 2,
  expired: 1,
  terminated: 1,
  total_monthly_rent: 1350000,
}

/** The backend's standard page (SendPaginatedResponse). */
const page = <T>(items: T[], extra: Record<string, unknown> = {}) =>
  ok({
    items,
    total: items.length,
    page: 1,
    page_size: 20,
    total_pages: 1,
    has_next: false,
    has_previous: false,
    ...extra,
  })

type Handlers = Parameters<typeof mockApi>[0]

function signedIn(extra: Handlers = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: '*:*' }],
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /settings/brand': ok({}),
    'GET /tenants/current': ok({ id: 'tenant-1', name: 'MAAGI Demo Company', currency: 'XOF' }),
    'GET /leases': page([
      lease(1, { total_monthly_charges: { amount: 175000, currency: 'XOF' } }),
      lease(2, {
        status: 'draft',
        renter_id: null,
        renter_name: null,
        renter_code: null,
        unit_number: null,
      }),
    ]),
    'GET /leases/stats': ok(STATS),
    'GET /reporting/kpi-dashboard': ok({ unit_stats: { total_units: 14, occupancy_rate: 92.857 } }),
    ...extra,
  })
}

const calls = (all: ApiCall[], route: string) => all.filter((call) => call.route === route)
const lastList = (api: ApiCall[]) => lastCall(calls(api, 'GET /leases'))

/** Open a filter pill's menu (it renders in a portal) and pick a choice. */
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

describe('lease list helpers', () => {
  it('reads the filters from the URL, ignoring what is not valid', () => {
    expect(filtersFromQuery({})).toEqual({ page: 1 })
    expect(
      filtersFromQuery({ page: '3', status: 'draft', search: '  LSE ', sort: 'end_date:desc' }),
    ).toEqual({
      page: 3,
      status: 'draft',
      search: 'LSE',
      sort: { field: 'end_date', direction: 'desc' },
    })
    // cancelled cannot be filtered on yet; bad pages, sorts and blanks fall back.
    expect(
      filtersFromQuery({ page: '-2', status: 'cancelled', search: '  ', sort: 'created_at:asc' }),
    ).toEqual({ page: 1 })
    // "Ending soon" only goes with active leases, or with no status.
    expect(filtersFromQuery({ expiring: '1' })).toEqual({ page: 1, expiring: true })
    expect(filtersFromQuery({ expiring: '1', status: 'active' })).toMatchObject({ expiring: true })
    expect(filtersFromQuery({ expiring: '1', status: 'draft' })).toEqual({
      page: 1,
      status: 'draft',
    })
  })

  it('reads a sort and steps through ascending, descending and the default order', () => {
    expect(parseSort('rent_amount:asc')).toEqual({ field: 'rent_amount', direction: 'asc' })
    expect(parseSort('rent_amount:up')).toBeUndefined()
    expect(parseSort('status:asc')).toBeUndefined()
    expect(parseSort(undefined)).toBeUndefined()

    const asc = nextSort(undefined, 'start_date')
    expect(asc).toEqual({ field: 'start_date', direction: 'asc' })
    expect(nextSort(asc, 'start_date')).toEqual({ field: 'start_date', direction: 'desc' })
    expect(nextSort({ field: 'start_date', direction: 'desc' }, 'start_date')).toBeUndefined()
    expect(nextSort(asc, 'end_date')).toEqual({ field: 'end_date', direction: 'asc' })
  })
})

describe('leases list', () => {
  it('shows the counts and each lease with its property, unit, renter, dates, rent and status', async () => {
    const api = signedIn()
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="lease-row"]')).toHaveLength(2))

    expect(wrapper.get('[data-testid="lease-kpi-total"]').text()).toContain('14')
    expect(wrapper.get('[data-testid="lease-kpi-active"]').text()).toContain('9')
    expect(wrapper.get('[data-testid="lease-kpi-expiring"]').text()).toContain('Ending in 60 days')
    expect(wrapper.get('[data-testid="lease-kpi-expiring"]').text()).toContain('2')
    expect(wrapper.get('[data-testid="lease-kpi-draft"]').text()).toContain('3')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="lease-kpi-occupancy"]').text()).toContain('92.9%'),
    )
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="lease-kpi-monthlyRent"]').text()).toContain(
        formatMoney({ amount: 1350000, currency: 'XOF' }, 'en'),
      ),
    )

    const [first, second] = wrapper.findAll('[data-testid="lease-row"]')
    const row = first!.text()
    expect(row).toContain('LSE-0001')
    expect(row).toContain('Résidence Test')
    expect(row).toContain('Unit B2 · VTEST-1')
    expect(row).toContain('Kouassi Yao')
    expect(row).toContain('RNT-0001')
    expect(row).toContain('Mar 1, 2026')
    expect(row).toContain('Feb 28, 2027')
    expect(row).toContain(formatMoney({ amount: 150000, currency: 'XOF' }, 'en'))
    expect(first!.get('[data-testid="lease-charges"]').text()).toBe(
      `${formatMoney({ amount: 175000, currency: 'XOF' }, 'en')} with charges`,
    )
    expect(row).toContain('Active')

    // No renter or unit: said plainly, no charges line.
    expect(second!.text()).toContain('Draft')
    expect(second!.text()).toContain('—')
    expect(second!.find('[data-testid="lease-charges"]').exists()).toBe(false)

    expect(lastList(api)?.query).toEqual({ page: '1', page_size: '20' })
    expect(document.title).toBe('Leases · MAAGI')
  })

  it('shows no rent total while the agency’s currency is unknown (not a guessed one)', async () => {
    signedIn({ 'GET /tenants/current': fail(503, 'server_error') })
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="lease-kpi-total"]').text()).toContain('14'),
    )
    expect(wrapper.get('[data-testid="lease-kpi-monthlyRent"]').text()).toContain('—')
  })

  it('filters by status, ending soon and search, kept in the URL and sent to the API', async () => {
    const api = signedIn()
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-row"]'))

    await chooseFilter('lease-status-filter', 'Draft')
    await vi.waitFor(() => expect(lastList(api)?.query.status).toBe('draft'))
    expect(router.currentRoute.value.query).toEqual({ status: 'draft' })

    // "Ending soon" replaces a status that cannot end soon.
    await wrapper.get('[data-testid="lease-expiring-filter"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({ expiring: '1' }))
    await vi.waitFor(() => expect(lastList(api)?.query.expiring_in_days).toBe('60'))
    expect(lastList(api)?.query.status).toBeUndefined()

    await wrapper.get('[data-testid="lease-search"]').setValue('Kouassi')
    await vi.waitFor(() => expect(lastList(api)?.query.q).toBe('Kouassi'))
    expect(router.currentRoute.value.query).toEqual({ expiring: '1', search: 'Kouassi' })
  })

  it('filters from a count', async () => {
    const api = signedIn()
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-row"]'))

    await wrapper.get('[data-testid="lease-kpi-active"] a').trigger('click')
    await vi.waitFor(() => expect(lastList(api)?.query.status).toBe('active'))
    expect(router.currentRoute.value.query).toEqual({ status: 'active' })
  })

  it('sorts on the server from the column headers, and says which way', async () => {
    const api = signedIn()
    const { wrapper } = await mountAt('/en/agency/leases?page=2')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-row"]'))
    const header = () => wrapper.get('[data-testid="lease-sort-end"]').element.closest('th')!

    expect(header().getAttribute('aria-sort')).toBeNull()
    await wrapper.get('[data-testid="lease-sort-end"]').trigger('click')
    await vi.waitFor(() => expect(lastList(api)?.query.sort).toBe('end_date:asc'))
    // A new order starts again from page 1.
    expect(router.currentRoute.value.query).toEqual({ sort: 'end_date:asc' })
    expect(header().getAttribute('aria-sort')).toBe('ascending')

    await wrapper.get('[data-testid="lease-sort-end"]').trigger('click')
    await vi.waitFor(() => expect(lastList(api)?.query.sort).toBe('end_date:desc'))
    expect(header().getAttribute('aria-sort')).toBe('descending')

    await wrapper.get('[data-testid="lease-sort-end"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({}))
    expect(lastList(api)?.query.sort).toBeUndefined()
    expect(header().getAttribute('aria-sort')).toBeNull()
  })

  it('opens the property from its name', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-property-link"]'))
    await wrapper.get('[data-testid="lease-property-link"]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/properties/property-1'),
    )
  })

  it('pages through the list', async () => {
    const api = signedIn({
      'GET /leases': (_body, _init, query) =>
        page([lease(Number(query.page))], { total: 25, page: Number(query.page), total_pages: 2 }),
    })
    const { wrapper } = await mountAt('/en/agency/leases?page=2')
    await vi.waitFor(() => expect(wrapper.text()).toContain('LSE-0002'))
    expect(lastList(api)?.query.page).toBe('2')
  })

  it('says when there are no leases yet', async () => {
    signedIn({ 'GET /leases': page([]) })
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="leases-empty"]'))
    expect(wrapper.text()).toContain('No leases yet')
    expect(wrapper.find('[data-testid="leases-clear-filters"]').exists()).toBe(false)
  })

  it('says when nothing matches and clears the filters, keeping the order', async () => {
    signedIn({ 'GET /leases': page([]) })
    const { wrapper } = await mountAt(
      '/en/agency/leases?status=expired&search=zz&sort=end_date:asc',
    )
    await vi.waitFor(() => wrapper.get('[data-testid="leases-empty"]'))
    expect(wrapper.text()).toContain('No lease matches')
    await wrapper.get('[data-testid="leases-clear-filters"]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.query).toEqual({ sort: 'end_date:asc' }),
    )
    expect((wrapper.get('[data-testid="lease-search"]').element as HTMLInputElement).value).toBe('')
  })

  it('clears the filters from the toolbar while rows are shown', async () => {
    signedIn({ 'GET /leases': page([lease(1)]) })
    const { wrapper } = await mountAt('/en/agency/leases?search=Kouassi&sort=end_date:asc')
    await vi.waitFor(() => wrapper.get('[data-testid="clear-filters"]'))
    await wrapper.get('[data-testid="clear-filters"]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.query).toEqual({ sort: 'end_date:asc' }),
    )
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false),
    )
  })

  it('says when the list could not be loaded, and tries again', async () => {
    let fails = true
    const api = signedIn({
      'GET /leases': () => (fails ? fail(500, 'INTERNAL_ERROR') : page([lease(1)])),
    })
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="leases-error"]'))
    expect(wrapper.text()).toContain('The leases could not be loaded.')

    fails = false
    await wrapper.get('[data-testid="leases-retry"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.findAll('[data-testid="lease-row"]')).toHaveLength(1))
    expect(calls(api, 'GET /leases')).toHaveLength(2)
  })

  it('says when the user has no access to leases', async () => {
    signedIn({ 'GET /leases': fail(403, 'FORBIDDEN') })
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="leases-error"]'))
    expect(wrapper.text()).toContain("You don't have access to leases.")
  })

  it('speaks French', async () => {
    signedIn()
    const { wrapper } = await mountAt('/fr/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-row"]'))
    const row = wrapper.get('[data-testid="lease-row"]').text()
    expect(row).toContain('Lot B2 · VTEST-1')
    expect(row).toContain('Actif')
    expect(row).toContain('1 mars 2026')
    expect(wrapper.get('[data-testid="lease-kpi-expiring"]').text()).toContain('Fin sous 60 jours')
    expect(document.title).toBe('Baux · MAAGI')
  })
})

describe('bulk status change', () => {
  const body = () => new DOMWrapper(document.body)
  const pending = () => page([lease(1, { status: 'pending' }), lease(2, { status: 'pending' })])
  const BULK = 'POST /leases/bulk/status'

  async function selectAll(extra: Handlers) {
    const api = signedIn(extra)
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="lease-select"]'))
    await wrapper.get('[data-testid="lease-select-all"]').trigger('click')
    return { wrapper, api }
  }

  it('cancels the selected leases, with a reason', async () => {
    const { wrapper, api } = await selectAll({
      'GET /leases': pending(),
      [BULK]: ok({
        results: [
          { lease_id: lease(1).id, success: true },
          { lease_id: lease(2).id, success: false },
        ],
      }),
    })
    await wrapper.get('[data-testid="lease-bulk-cancel"]').trigger('click')
    await vi.waitFor(() => body().get('#lease-bulk-form'))
    await body().get('#lease-bulk-form').trigger('submit')
    await vi.waitFor(() => expect(document.body.textContent).toContain('This is required.'))
    expect(calls(api, BULK)).toHaveLength(0)
    await body().get('#lease-bulk-form textarea').setValue('Not going ahead')
    await body().get('#lease-bulk-form').trigger('submit')
    await vi.waitFor(() =>
      expect(document.body.textContent).toContain(`Not changed: ${lease(2).lease_number}`),
    )
    expect(calls(api, BULK)[0]!.body).toEqual({
      lease_ids: [lease(1).id, lease(2).id],
      status: 'cancelled',
      reason: 'Not going ahead',
    })
  })

  it('offers nothing for leases of different statuses', async () => {
    const { wrapper } = await selectAll({})
    expect(wrapper.get('[data-testid="lease-bulk-bar"]').text()).toContain('same status')
  })
})

describe('lease CSV export', () => {
  const csv = 'lease_number,renter_name\nLSE-0001,=cmd()\n'

  it('downloads the active leases, with formulas made harmless', async () => {
    signedIn()
    // The export answers with a file, not the API's JSON envelope.
    const json = globalThis.fetch
    const exported = vi.fn<typeof fetch>(
      async () => new Response(csv, { headers: { 'Content-Type': 'text/csv' } }),
    )
    vi.stubGlobal('fetch', ((input, init) =>
      String(input).includes('/leases/export')
        ? exported(input, init)
        : json(input, init)) as typeof fetch)
    let file: Blob | undefined
    vi.stubGlobal(
      'URL',
      Object.assign(URL, {
        createObjectURL: (blob: Blob) => ((file = blob), 'blob:x'),
        revokeObjectURL: () => {},
      }),
    )
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    const { wrapper } = await mountAt('/en/agency/leases')
    await vi.waitFor(() => wrapper.get('[data-testid="export-leases"]'))
    await wrapper.get('[data-testid="export-leases"]').trigger('click')
    await vi.waitFor(() => new DOMWrapper(document.body).get('#lease-export-form'))
    await new DOMWrapper(document.body).get('#lease-export-form').trigger('submit')
    await vi.waitFor(() => expect(file).toBeDefined())
    expect(await readBlobText(file!)).toContain("'=cmd()")
    expect(String(exported.mock.calls[0]![0])).toContain('active_only=true')
  })
})
