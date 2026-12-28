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

const LIST = '/en/agency/finance/expenses'
const PATH = `${LIST}/exp-1`
const ALL = ['financial:view', 'financial:read', 'financial:update', 'financial:delete']

const money = { amount: 12000, amount_major: 12000, currency: 'XOF' }
const expense = (over: Record<string, unknown> = {}) => ({
  id: 'exp-1',
  category: 'maintenance',
  description: 'Pump repair',
  amount: money,
  total_amount: money,
  bearer_type: 'agency',
  purpose: 'agency_cost',
  status: 'approved',
  incurred_date: '2026-12-01',
  created_at: '2026-12-01T10:00:00Z',
  updated_at: '2026-12-01T10:00:00Z',
  receipts: [],
  version: 1,
  ...over,
})

function signedIn(
  handlers: Parameters<typeof mockApi>[0] = {},
  permissions: string[] = ALL,
  current: Record<string, unknown> = {},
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
    'GET /expenses/exp-1': ok(expense(current)),
    ...handlers,
  })
}

type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']
const find = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)
const shown = (wrapper: Wrapper, id: string) =>
  vi.waitFor(() => expect(wrapper.find(`[data-testid="${id}"]`).exists()).toBe(true), {
    timeout: 5000,
  })
const inBody = (id: string) => vi.waitFor(() => expect(find(id)).not.toBeNull(), { timeout: 5000 })
async function settle() {
  await flushPromises()
  await flushPromises()
}
const patches = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route === 'PATCH /expenses/exp-1')

describe('finance expense detail', () => {
  it('shows the expense and what its status allows', async () => {
    signedIn()
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-total')
    expect(wrapper.text()).toContain('Pump repair')
    expect(wrapper.get('[data-testid="expense-status"]').text()).toBe('Approved')
    expect(wrapper.find('[data-testid="expense-action-markpaid"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="expense-action-void"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="expense-action-delete"]').exists()).toBe(false)
  })

  it('offers no action without the permissions', async () => {
    signedIn({}, ['financial:view', 'financial:read'], { status: 'draft' })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-total')
    expect(wrapper.findAll('[data-testid^="expense-action-"]')).toHaveLength(0)
  })

  it('leaves a bill being paid by a vendor payment alone', async () => {
    signedIn({}, ALL, {
      payment_in_progress: { disbursement_id: 'd-1', disbursement_status: 'draft' },
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-payment-in-progress')
    expect(wrapper.find('[data-testid="expense-action-markpaid"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="expense-action-void"]').exists()).toBe(false)
  })

  it('asks for a reason of at least 5 characters before rejecting', async () => {
    const calls = signedIn({ 'PATCH /expenses/exp-1': ok(expense({ status: 'rejected' })) }, ALL, {
      status: 'pending_approval',
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-action-reject')
    await wrapper.get('[data-testid="expense-action-reject"]').trigger('click')
    await inBody('expense-reason')
    const box = find('expense-reason') as HTMLTextAreaElement
    const submit = () => box.form!.dispatchEvent(new Event('submit', { cancelable: true }))
    box.value = 'no'
    box.dispatchEvent(new Event('input'))
    submit()
    await vi.waitFor(() =>
      expect(document.body.textContent).toContain('Give a reason of at least 5 characters.'),
    )
    expect(patches(calls)).toHaveLength(0)
    box.value = '  Wrong amount  '
    box.dispatchEvent(new Event('input'))
    submit()
    await vi.waitFor(() =>
      expect(patches(calls)[0]?.body).toEqual({ action: 'reject', reason: 'Wrong amount' }),
    )
  })

  it('says so and reloads when the status changed meanwhile', async () => {
    let status = 'pending_approval'
    const calls = signedIn({
      'GET /expenses/exp-1': () => ok(expense({ status })),
      'PATCH /expenses/exp-1': () => {
        status = 'approved'
        return fail(409, 'invalid_status_transition')
      },
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-action-approve')
    await wrapper.get('[data-testid="expense-action-approve"]').trigger('click')
    await shown(wrapper, 'expense-action-markpaid')
    expect(wrapper.get('[data-testid="expense-action-error"]').text()).toContain('changed')
    expect(patches(calls)).toHaveLength(1)
  })

  it('says an unknown expense does not exist, with nothing to retry', async () => {
    signedIn({ 'GET /expenses/exp-1': fail(404, 'expense_not_found') })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-load-error')
    const alert = wrapper.get('[data-testid="expense-load-error"]')
    expect(alert.text()).toContain('does not exist')
    expect(alert.find('button').exists()).toBe(false)
  })

  it('goes back to the list as it was left', async () => {
    signedIn({
      'GET /expenses': ok({ items: [expense()], total: 1, total_pages: 1 }),
      'GET /expenses/statistics': ok({}),
    })
    const { wrapper } = await mountAt(`${LIST}?status=approved`)
    await shown(wrapper, 'expense-view')
    await wrapper.get('[data-testid="expense-view"]').trigger('click')
    await shown(wrapper, 'expense-back')
    expect(wrapper.get('[data-testid="expense-back"]').attributes('href')).toBe(
      `${LIST}?status=approved`,
    )
  })

  it('returns to the list after deleting a draft', async () => {
    const calls = signedIn(
      {
        'DELETE /expenses/exp-1': ok(null),
        'GET /expenses': ok({ items: [], total: 0, total_pages: 1 }),
        'GET /expenses/statistics': ok({}),
      },
      ALL,
      { status: 'draft' },
    )
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'expense-action-delete')
    await wrapper.get('[data-testid="expense-action-delete"]').trigger('click')
    await inBody('confirm-action-confirm')
    find('confirm-action-confirm')!.click()
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe(LIST))
    await settle()
    expect(calls.filter((c) => c.route === 'GET /expenses/exp-1')).toHaveLength(1)
  })

  async function pick(wrapper: Wrapper, file: File) {
    const input = wrapper.get<HTMLInputElement>('[data-testid="receipt-input"]')
    Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
    await input.trigger('change')
    await settle()
  }

  it('uploads a receipt to a draft, then attaches it', async () => {
    const calls = signedIn(
      {
        'POST /files': ok({ id: 'f-1' }),
        'POST /expenses/exp-1/receipts': ok(expense({ status: 'draft' })),
      },
      ALL,
      { status: 'draft' },
    )
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'receipt-dropzone')
    await pick(wrapper, new File(['x'], 'note.txt', { type: 'text/plain' }))
    expect(wrapper.get('[data-testid="receipt-refused"]').text()).toContain('note.txt')
    expect(calls.some((c) => c.route === 'POST /files')).toBe(false)

    await pick(wrapper, new File(['x'], 'bill.pdf', { type: 'application/pdf' }))
    await vi.waitFor(() =>
      expect(calls.find((c) => c.route === 'POST /expenses/exp-1/receipts')?.body).toEqual({
        file_id: 'f-1',
      }),
    )
  })

  it('lists and removes the receipts of a draft', async () => {
    const calls = signedIn(
      {
        'GET /files/f-1': ok({ id: 'f-1', original_name: 'bill.pdf', file_size: 2048 }),
        'DELETE /expenses/exp-1/receipts/f-1': ok(expense()),
      },
      ALL,
      { status: 'draft', receipts: ['f-1'] },
    )
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'receipt-view')
    expect(wrapper.get('[data-testid="receipt-item"]').text()).toContain('bill.pdf')
    await wrapper.get('[data-testid="receipt-remove"]').trigger('click')
    await inBody('confirm-action-confirm')
    find('confirm-action-confirm')!.click()
    await vi.waitFor(() =>
      expect(calls.some((c) => c.route === 'DELETE /expenses/exp-1/receipts/f-1')).toBe(true),
    )
  })

  it('cannot change the receipts once it is no longer a draft', async () => {
    signedIn({ 'GET /files/f-1': ok({ id: 'f-1', original_name: 'bill.pdf' }) }, ALL, {
      receipts: ['f-1'],
    })
    const { wrapper } = await mountAt(PATH)
    await shown(wrapper, 'receipt-view')
    expect(wrapper.find('[data-testid="receipt-dropzone"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="receipt-remove"]').exists()).toBe(false)
  })
})
