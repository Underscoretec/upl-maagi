import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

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

const PATH = '/en/agency/finance/expenses'

const expense = (over: Record<string, unknown> = {}) => ({
  id: 'exp-1',
  category: 'maintenance',
  description: 'Pump repair',
  amount: { amount: 12000, amount_major: 12000, currency: 'XOF' },
  total_amount: { amount: 12000, amount_major: 12000, currency: 'XOF' },
  bearer_type: 'renter',
  purpose: 'renter_charge',
  status: 'pending_approval',
  incurred_date: '2026-12-01',
  receipts: [],
  ...over,
})
const page = (items: unknown[], total = items.length, totalPages = 1) =>
  ok({ items, total, page: 1, page_size: 20, total_pages: totalPages })
const figures = ok({
  total_count: 42,
  count_by_status: { draft: 3 },
  pending_approval_count: 5,
  pending_approval_amount: { amount: 75000, currency: 'XOF' },
})

function signedIn(
  permissions: string[] = ['financial:view', 'financial:read'],
  handlers: Parameters<typeof mockApi>[0] = {},
) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /expenses': page([expense()]),
    'GET /expenses/statistics': figures,
    ...handlers,
  })
}

async function settle() {
  await flushPromises()
  await flushPromises()
}
const listCalls = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'GET /expenses')
type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']
const shown = (wrapper: Wrapper, id: string) =>
  // The first visit loads the page's code, which can take longer than the default second.
  vi.waitFor(() => expect(wrapper.find(`[data-testid="${id}"]`).exists()).toBe(true), {
    timeout: 5000,
  })

describe('finance expenses list', () => {
  it('shows the rows and the agency figures, asking with no filter', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-row')
    await settle()
    const row = wrapper.get('[data-testid="expense-row"]').text()
    expect(row).toContain('Pump repair')
    expect(row).toContain('Renter')
    expect(row).toContain('Pending')
    expect(wrapper.get('[data-testid="expenses-figure-total"]').text()).toContain('42')
    expect(wrapper.get('[data-testid="expenses-figure-drafts"]').text()).toContain('3')
    expect(listCalls(calls)[0]!.query).toEqual({ page: '1', limit: '20' })
  })

  it('sends the filters of the URL and drops values it does not know', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(
      `${PATH}?status=paid&category=nope&bearer=passthrough&from=2026-01-01&to=2026-02-31&q=%20pump%20&page=-3`,
    )
    await shown(wrapper, 'expense-row')
    expect(listCalls(calls)[0]!.query).toEqual({
      page: '1',
      limit: '20',
      status: 'paid',
      bearer_type: 'passthrough',
      incurred_from: '2026-01-01T00:00:00Z',
      search: 'pump',
    })
  })

  it('does not ask when the period starts after it ends, then clears both ends', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(`${PATH}?from=2026-03-01&to=2026-02-01`)
    await shown(wrapper, 'expenses-bad-range')
    expect(listCalls(calls)).toHaveLength(0)
    await wrapper.get('[data-testid="expenses-period-clear"]').trigger('click')
    await shown(wrapper, 'expense-row')
    expect(router.currentRoute.value.query).toEqual({})
  })

  it('goes to the last page when the URL is past the end', async () => {
    signedIn(undefined, {
      'GET /expenses': (_body, _init, query) =>
        query.page === '9' ? page([], 25, 2) : page([expense()], 25, 2),
    })
    await mountAt(`${PATH}?page=9`)
    await vi.waitFor(() => expect(router.currentRoute.value.query.page).toBe('2'), {
      timeout: 5000,
    })
  })

  it('tells an empty agency from filters that match nothing', async () => {
    signedIn(undefined, { 'GET /expenses': page([]) })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expenses-empty')
    expect(wrapper.text()).toContain('No expenses yet')
    await router.push(`${PATH}?status=paid`)
    await vi.waitFor(() => expect(wrapper.text()).toContain('No expense matches these filters.'))
  })

  it('fails the list and the figures separately', async () => {
    signedIn(undefined, { 'GET /expenses/statistics': fail(500, 'internal') })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expenses-figures-error')
    await shown(wrapper, 'expense-row')

    signedIn(undefined, { 'GET /expenses': fail(403, 'forbidden') })
    const refused = await mountAt(`${PATH}?status=draft`)
    await shown(refused.wrapper, 'expenses-error')
    expect(refused.wrapper.text()).toContain('You are not allowed to see expenses.')
  })

  it('is refused without financial:read', async () => {
    const calls = signedIn(['financial:view'])
    const { wrapper } = await mountAt(PATH)
    await settle()
    expect(wrapper.find('[data-testid="expenses-view"]').exists()).toBe(false)
    expect(listCalls(calls)).toHaveLength(0)
  })

  it('renders in French', async () => {
    signedIn()
    const { wrapper } = await mountAt('/fr/agency/finance/expenses')
    await shown(wrapper, 'expense-row')
    expect(wrapper.text()).toContain('Dépenses')
    expect(wrapper.text()).toContain('En attente d’approbation')
  })

  it('opens every expense on the finance page, whoever bears it', async () => {
    signedIn(undefined, {
      'GET /expenses': page([
        expense(),
        expense({ id: 'exp-2', bearer_type: 'owner', bearer_id: 'owner-1' }),
      ]),
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-view')
    expect(
      wrapper.findAll('[data-testid="expense-view"]').map((link) => link.attributes('href')),
    ).toEqual([`${PATH}/exp-1`, `${PATH}/exp-2`])
  })

  it('hides "Record expense" without financial:create', async () => {
    signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-row')
    expect(wrapper.find('[data-testid="expenses-record"]').exists()).toBe(false)
  })

  it('links "Record expense" to the form with financial:create', async () => {
    signedIn(['financial:view', 'financial:read', 'financial:create'])
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expenses-record')
    expect(wrapper.get('[data-testid="expenses-record"]').attributes('href')).toContain(
      '/agency/finance/expenses/new',
    )
  })

  it('shows the rows behind a figure, and takes a page size from a fixed list', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(`${PATH}?bearer=owner&size=500`)
    await shown(wrapper, 'expense-row')
    expect(listCalls(calls)[0]!.query.limit).toBe('20')
    await wrapper.get('[data-testid="expenses-figure-view-drafts"]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.query).toEqual({ status: 'draft', size: '500' }),
    )
  })

  it('searches from the filter row, from page 1, and "Clear filters" empties the box', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt(`${PATH}?page=3`)
    await shown(wrapper, 'expense-row')
    const input = wrapper.get<HTMLInputElement>('[data-testid="list-search-input"]')
    await input.setValue('  pump  ')
    await input.trigger('keydown', { key: 'Enter' })
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({ q: 'pump' }))
    await vi.waitFor(() =>
      expect(listCalls(calls)[listCalls(calls).length - 1]!.query.search).toBe('pump'),
    )

    await shown(wrapper, 'expenses-clear')
    await wrapper.get('[data-testid="expenses-clear"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({}))
    await vi.waitFor(() => expect(input.element.value).toBe(''))
  })

  const draft = () => expense({ status: 'draft' })
  const confirm = () =>
    document.querySelector<HTMLButtonElement>('[data-testid="confirm-action-confirm"]')
  const canDelete = ['financial:view', 'financial:read', 'financial:delete']

  it('offers delete on drafts only, and only with financial:delete', async () => {
    signedIn(canDelete, {
      'GET /expenses': page([draft(), expense({ id: 'exp-2', status: 'paid' })]),
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-delete')
    expect(wrapper.findAll('[data-testid="expense-delete"]')).toHaveLength(1)

    signedIn(undefined, { 'GET /expenses': page([draft()]) })
    const without = await mountAt(`${PATH}?status=draft`)
    await shown(without.wrapper, 'expense-row')
    expect(without.wrapper.find('[data-testid="expense-delete"]').exists()).toBe(false)
  })

  it('deletes after a confirmation and asks for the list again', async () => {
    const calls = signedIn(canDelete, {
      'GET /expenses': page([draft()]),
      'DELETE /expenses/exp-1': [204],
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-delete')
    await wrapper.get('[data-testid="expense-delete"]').trigger('click')
    await settle()
    expect(calls.some((c) => c.route.startsWith('DELETE'))).toBe(false)
    const before = listCalls(calls).length
    confirm()!.click()
    await vi.waitFor(() => expect(confirm()).toBeNull())
    expect(calls.filter((c) => c.route === 'DELETE /expenses/exp-1')).toHaveLength(1)
    await vi.waitFor(() => expect(listCalls(calls).length).toBeGreaterThan(before))
  })

  it('keeps the dialog open and says why when it is no longer a draft', async () => {
    signedIn(canDelete, {
      'GET /expenses': page([draft()]),
      'DELETE /expenses/exp-1': fail(409, 'expense_not_deletable'),
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-delete')
    await wrapper.get('[data-testid="expense-delete"]').trigger('click')
    await settle()
    confirm()!.click()
    await vi.waitFor(() => expect(document.body.textContent).toContain('not a draft any more'))
  })

  const twoDrafts = () => [draft(), expense({ id: 'exp-2', status: 'draft' })]
  const node = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)

  it('ticks drafts only, and a new filter drops the ticks', async () => {
    signedIn(canDelete, {
      'GET /expenses': page([...twoDrafts(), expense({ id: 'exp-3', status: 'paid' })]),
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-select-all')
    const boxes = wrapper.findAll('[data-testid="expense-select"]')
    // The paid one has no box at all.
    expect(boxes).toHaveLength(2)

    await wrapper.get('[data-testid="expense-select-all"]').trigger('click')
    await settle()
    expect(wrapper.get('[data-testid="expenses-selection"]').text()).toContain(
      '2 expenses selected',
    )
    await router.push(`${PATH}?status=draft`)
    await shown(wrapper, 'expense-row')
    await settle()
    expect(wrapper.find('[data-testid="expenses-selection"]').exists()).toBe(false)
  })

  it('deletes the selected drafts and keeps the one that failed', async () => {
    const calls = signedIn(canDelete, {
      'GET /expenses': page(twoDrafts()),
      'DELETE /expenses/exp-1': [204],
      'DELETE /expenses/exp-2': fail(403, 'forbidden'),
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-select-all')
    await wrapper.get('[data-testid="expense-select-all"]').trigger('click')
    await settle()
    await wrapper.get('[data-testid="expenses-delete-selected"]').trigger('click')
    await settle()
    expect(document.body.textContent).toContain('2 drafts will be deleted')
    expect(calls.some((c) => c.route.startsWith('DELETE'))).toBe(false)
    confirm()!.click()
    await vi.waitFor(() =>
      expect(node('expense-delete-error')?.textContent).toContain('1 expense was not deleted'),
    )
    expect(calls.filter((c) => c.route.startsWith('DELETE'))).toHaveLength(2)
  })

  it('cannot tick anything without financial:delete', async () => {
    signedIn(undefined, { 'GET /expenses': page(twoDrafts()) })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-row')
    expect(wrapper.find('[data-testid="expense-select-all"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="expense-select"]').exists()).toBe(false)
  })
})
