import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const PATH = '/en/agency/operations/vendors'

const vendor = (over: Record<string, unknown> = {}) => ({
  id: 'v-1',
  vendor_kind: 'utility',
  display_name: '<b>City Water</b>',
  email: 'billing@water.test',
  status: 'active',
  bank_details: { account_number: '123456789' },
  ...over,
})
const page = (items: unknown[] | null, total = items?.length ?? 0, totalPages = 1) =>
  ok({ items, total, page: 1, page_size: 20, total_pages: totalPages })

const money = (amount: number) => ({ amount, currency: 'XOF' })
const aging = (over: Record<string, unknown> = {}) => ({
  current: money(1000),
  days_31_60: money(2000),
  days_61_90: money(0),
  days_90_plus: money(500),
  total: money(3500),
  by_vendor: [
    { vendor_id: 'v-2', vendor_name: 'Small Co', balance: money(500) },
    { vendor_id: 'v-1', vendor_name: 'City Water', balance: money(3000) },
  ],
  ...over,
})

function signedIn(handlers: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
    'GET /vendors': page([vendor()]),
    'GET /vendors/payables/aging': ok(aging()),
    ...handlers,
  })
}

type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']
const shown = async (wrapper: Wrapper, id: string) => {
  // The first visit loads the page's code, which can take longer than the default second.
  await vi.waitFor(() => expect(wrapper.find(`[data-testid="${id}"]`).exists()).toBe(true), {
    timeout: 5000,
  })
  await flushPromises()
}
const listCalls = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'GET /vendors')

describe('vendors list', () => {
  it('shows vendors as text, without bank details', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'vendor-row')
    const row = wrapper.get('[data-testid="vendor-row"]').text()
    expect(row).toContain('<b>City Water</b>')
    expect(row).toContain('Utility')
    expect(row).toContain('Active')
    expect(wrapper.text()).not.toContain('123456789')
    expect(listCalls(calls)[0]!.query).toEqual({ page: '1', page_size: '20', limit: '20' })
  })

  it('sends the filters of the URL and drops values it does not know', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(`${PATH}?kind=contractor&status=nope&q=%20water%20&page=-2`)
    await shown(wrapper, 'vendor-row')
    expect(listCalls(calls)[0]!.query).toEqual({
      page: '1',
      page_size: '20',
      limit: '20',
      kind: 'contractor',
      search: 'water',
    })
    await wrapper.get('[data-testid="vendors-clear"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({}))
  })

  it('shows a type or status it does not know as sent', async () => {
    signedIn({ 'GET /vendors': page([vendor({ vendor_kind: 'courier', status: 'paused' })]) })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'vendor-row')
    expect(wrapper.text()).toContain('courier')
    expect(wrapper.text()).toContain('paused')
  })

  it('tells an empty agency from a search that matches nothing', async () => {
    signedIn({ 'GET /vendors': page(null) })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'vendors-empty')
    expect(wrapper.text()).toContain('No vendors yet')
    await router.push(`${PATH}?q=zzz`)
    await vi.waitFor(() => expect(wrapper.text()).toContain('No vendor matches this search.'))
  })

  it('goes to the last page when the URL is past the end', async () => {
    signedIn({
      'GET /vendors': (_body, _init, query) =>
        query.page === '9' ? page([], 25, 2) : page([vendor()], 25, 2),
    })
    await mountAt(`${PATH}?page=9`)
    await vi.waitFor(() => expect(router.currentRoute.value.query.page).toBe('2'), {
      timeout: 5000,
    })
  })

  it('says when access is refused, with no retry', async () => {
    signedIn({ 'GET /vendors': fail(403, 'forbidden') })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'vendors-error')
    const alert = wrapper.get('[data-testid="vendors-error"]')
    expect(alert.text()).toContain('You do not have access to vendors.')
    expect(alert.find('button').exists()).toBe(false)
  })

  it('renders in French', async () => {
    signedIn()
    const { wrapper } = await mountAt('/fr/agency/operations/vendors')
    await shown(wrapper, 'vendor-row')
    expect(wrapper.text()).toContain('Fournisseurs')
    expect(wrapper.text()).toContain('Services publics')
  })
})

describe('add vendor', () => {
  const field = <T extends HTMLElement>(id: string) =>
    document.querySelector<T>(`[data-testid="${id}"]`)!
  async function open(handlers: Parameters<typeof mockApi>[0] = {}) {
    const calls = signedIn(handlers)
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'vendor-row')
    await wrapper.get('[data-testid="vendors-add"]').trigger('click')
    await flushPromises()
    return { calls, wrapper }
  }
  async function fill(id: string, value: string, event = 'input') {
    const el = field<HTMLInputElement>(id)
    el.value = value
    el.dispatchEvent(new Event(event))
    await flushPromises()
  }
  const save = async () => {
    field('vendor-save').click()
    await flushPromises()
  }
  const posts = (calls: ReturnType<typeof mockApi>) =>
    calls.filter((c) => c.route === 'POST /vendors')

  it('asks for a name and a type, never offers contractor, and checks the email', async () => {
    const { calls } = await open()
    await fill('vendor-name', '   ')
    await fill('vendor-email', 'nope')
    await save()
    await vi.waitFor(() => expect(document.body.textContent).toContain('Enter a name.'))
    expect(document.body.textContent).toContain('Choose a vendor type.')
    expect(document.body.textContent).toContain('Enter a valid email address.')
    expect(document.querySelector('option[value="contractor"]')).toBeNull()
    expect(posts(calls)).toHaveLength(0)
  })

  it('sends trimmed values, leaves a blank email out and reloads the list', async () => {
    const { calls } = await open({ 'POST /vendors': ok(vendor({ id: 'v-2' })) })
    await fill('vendor-name', '  Power Co  ')
    await fill('vendor-kind', 'utility', 'change')
    await save()
    await vi.waitFor(() => expect(posts(calls)).toHaveLength(1))
    expect(posts(calls)[0]!.body).toEqual({ vendor_kind: 'utility', display_name: 'Power Co' })
    await vi.waitFor(() => expect(field('vendor-dialog')).toBeNull())
    expect(listCalls(calls).length).toBeGreaterThan(1)
  })

  it('keeps what was typed when the server refuses', async () => {
    await open({ 'POST /vendors': fail(403, 'forbidden') })
    await fill('vendor-name', 'Power Co')
    await fill('vendor-kind', 'utility', 'change')
    await save()
    await vi.waitFor(() =>
      expect(document.body.textContent).toContain('You are not allowed to add vendors.'),
    )
    expect(field<HTMLInputElement>('vendor-name').value).toBe('Power Co')
  })
})

describe('payables ageing', () => {
  it('shows the total, the age bands and who is owed most', async () => {
    signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'vendor-aging-total')
    expect(wrapper.get('[data-testid="vendor-aging-total"]').text()).toContain('3,500')
    expect(wrapper.get('[data-testid="vendor-aging-days_90_plus"]').text()).toContain('500')
    await wrapper.get('[data-testid="vendor-aging-top"]').trigger('click')
    await flushPromises()
    const rows = wrapper.findAll('[data-testid="vendor-aging-row"]')
    expect(rows[0]!.text()).toContain('City Water')
  })

  it('says when nothing is owed', async () => {
    const zero = money(0)
    signedIn({
      'GET /vendors/payables/aging': ok(
        aging({
          current: zero,
          days_31_60: zero,
          days_61_90: zero,
          days_90_plus: zero,
          total: zero,
          by_vendor: null,
        }),
      ),
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'vendor-aging-none')
    expect(wrapper.find('[data-testid="vendor-aging-error"]').exists()).toBe(false)
  })

  it.each([
    ['fails', fail(500, 'internal')],
    ['comes back without figures', ok({})],
  ])('shows an error, not "nothing owed", when the report %s', async (_case, answer) => {
    signedIn({ 'GET /vendors/payables/aging': answer })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'vendor-aging-error')
    expect(wrapper.find('[data-testid="vendor-aging-none"]').exists()).toBe(false)
    await shown(wrapper, 'vendor-row')
  })
})
