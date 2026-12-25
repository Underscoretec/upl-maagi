import { afterEach, describe, expect, it, vi } from 'vitest'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, router } from './helpers'

const ID = '123e4567-e89b-12d3-a456-426614174000'
const statement = {
  renter: { name: 'Awa Koné', display_name: 'Mme Awa Koné', code: 'RNT-1', email: '', phone: '' },
  lease: {
    property_location: 'Cocody',
    property_type: 'apartment',
    contract_code: 'LSE-1',
    monthly_rent: 150000,
    charges: 0,
    start_date: '2026-01-01',
  },
  opening_balance: 0,
  transactions: null,
  total_charged: 0,
  total_paid: 0,
  closing_balance: 0,
  credit_available: 0,
  currency: 'XOF',
  period_start_iso: '2026-01-01',
  period_end_iso: '2026-12-23',
}

afterEach(() => vi.unstubAllGlobals())

async function open(handlers: Parameters<typeof mockApi>[0] = {}, query = '') {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Finance Manager',
    slug: 'finance_manager',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: '*:*' }],
  }
  const calls = mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    [`GET /renters/${ID}/account-statement`]: () => ok(statement),
    'GET /leases': () => ok({ leases: [], total: 0 }),
    ...handlers,
  })
  return { ...(await mountAt(`/en/agency/renters/${ID}/statement${query}`)), calls }
}

const text = () => document.body.textContent ?? ''

describe('renter account statement', () => {
  it('shows an empty ledger, and ignores filters that are not ids or days', async () => {
    const { wrapper, calls } = await open({}, '?from=nonsense&to=2026-12-01&lease_id=../x')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="statement-ledger"]').exists()).toBe(true),
    )
    expect(text()).toContain('No transactions for this period.')
    const call = calls.find((c) => c.route.endsWith('/account-statement'))!
    expect(call.query).toEqual({ to: '2026-12-01' })
    // Nothing is created until asked.
    expect(calls.some((c) => c.route === 'POST /documents/generate')).toBe(false)
  })

  it('asks for a lease when the renter has none active', async () => {
    const { wrapper } = await open({
      [`GET /renters/${ID}/account-statement`]: () => fail(400, 'INVALID_REQUEST', 'lease_id'),
    })
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="statement-error"]').exists()).toBe(true),
    )
    expect(text()).toContain('Choose a lease above.')
  })

  it('asks for a lease too when the server answers 500 "no active lease", without Retry', async () => {
    const { wrapper } = await open({
      [`GET /renters/${ID}/account-statement`]: () =>
        fail(500, 'server_error', `renter ${ID} has no active lease`),
    })
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="statement-error"]').exists()).toBe(true),
    )
    expect(text()).toContain('Choose a lease above.')
    expect(wrapper.get('[data-testid="statement-error"]').text()).not.toContain('Try again')
  })

  it('makes one document, even when the PDF is asked for twice', async () => {
    const { wrapper, calls } = await open({
      'POST /documents/generate': () => ok({ document_id: 'doc-1', status: 'ready' }),
      'GET /documents/doc-1/content': () => fail(404, 'not_found', 'gone'),
    })
    const click = async () => {
      await vi.waitFor(() => expect(wrapper.find('[data-testid="open-pdf"]').exists()).toBe(true))
      await wrapper.get('[data-testid="open-pdf"]').trigger('click')
    }
    await click()
    await vi.waitFor(() =>
      expect(document.body.querySelector('[data-testid="statement-pdf-retry"]')).not.toBeNull(),
    )
    ;(document.body.querySelector('[data-testid="statement-pdf-retry"]') as HTMLElement).click()
    await vi.waitFor(() =>
      expect(calls.filter((c) => c.route === 'GET /documents/doc-1/content')).toHaveLength(2),
    )
    const made = calls.filter((c) => c.route === 'POST /documents/generate')
    expect(made).toHaveLength(1)
    expect(made[0]!.body).toMatchObject({
      document_type: 'renter_account_statement',
      entity_ref: `renter:${ID}`,
      language: 'en',
    })
    expect(router.currentRoute.value.name).toBe('agency.renters.statement')
  })
})
