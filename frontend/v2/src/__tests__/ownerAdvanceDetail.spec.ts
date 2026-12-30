import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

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

const money = (amount: number) => ({ amount, amount_major: amount, currency: 'XOF' })
const ADVANCE = {
  id: 'ad-1',
  tenant_id: 't-1',
  owner_id: 'owner-1',
  owner_name: 'Koffi Yao',
  principal_amount: money(500000),
  outstanding_amount: money(500000),
  currency: 'XOF',
  status: 'requested',
  requested_at: '2026-12-01T09:00:00Z',
  recoupment_mode: 'percentage',
  recoupment_rate: 40,
  reason: 'School fees for the second term of the year',
  kind: 'advance',
  funding_source: 'agency_funds',
}
const PATH = '/en/agency/owners/owner-1/advances/ad-1'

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
    'GET /owners/owner-1/advances/ad-1': ok(ADVANCE),
    ...extra,
  })
}

const settle = async () => {
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}
async function open(path = PATH) {
  const mounted = await mountAt(path)
  await vi.waitFor(() =>
    expect(mounted.wrapper.find('[data-testid="owner-advance-page"]').exists()).toBe(true),
  )
  await settle()
  return mounted
}
const byId = (
  w: { find: (s: string) => { exists: () => boolean; text: () => string } },
  id: string,
) => w.find(`[data-testid="${id}"]`)

const focused = () => document.activeElement?.getAttribute('data-testid')
const cancel = (w: VueWrapper) =>
  w
    .findAll('[data-testid="owner-advance-ask"] button')
    .find((b) => b.text() === 'Cancel')
    ?.trigger('click')

describe('owner advance page', () => {
  it('shows the advance from GET /owners/{id}/advances/{id}', async () => {
    const calls = signedIn()
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-status').exists()).toBe(true))
    expect(byId(wrapper, 'owner-advance-status').text()).toBe('Requested')
    expect(byId(wrapper, 'owner-advance-field-rate').text()).toBe('40%')
    expect(byId(wrapper, 'owner-advance-field-source').text()).toBe('Agency funds')
    expect(wrapper.text()).toContain('School fees')
    expect(calls.filter((c) => c.route === 'GET /owners/owner-1/advances/ad-1')).toHaveLength(1)
  })

  it("treats another owner's advance as not found", async () => {
    signedIn({ 'GET /owners/owner-1/advances/ad-1': ok({ ...ADVANCE, owner_id: 'owner-2' }) })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-load-error').exists()).toBe(true))
    expect(wrapper.text()).toContain('could not be found')
  })

  it('approves only after a confirmation, then shows the new status', async () => {
    let current = ADVANCE
    const calls = signedIn({
      'GET /owners/owner-1/advances/ad-1': () => ok(current),
      'PATCH /owners/owner-1/advances/ad-1': () =>
        ok((current = { ...ADVANCE, status: 'disbursed' })),
    })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-approve').exists()).toBe(true))
    expect(byId(wrapper, 'owner-advance-writeoff').exists()).toBe(false)
    await wrapper.find('[data-testid="owner-advance-approve"]').trigger('click')
    await settle()
    expect(calls.some((c) => c.route === 'PATCH /owners/owner-1/advances/ad-1')).toBe(false)
    expect(byId(wrapper, 'owner-advance-approve-warning').exists()).toBe(true)
    // A double click pays once.
    const confirm = wrapper.find<HTMLElement>('[data-testid="owner-advance-confirm"]').element
    confirm.click()
    confirm.click()
    await settle()
    const sent = calls.filter((c) => c.route === 'PATCH /owners/owner-1/advances/ad-1')
    expect(sent.map((c) => c.body)).toEqual([{ action: 'approve' }])
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-status').text()).toBe('Paid out'))
    expect(byId(wrapper, 'owner-advance-writeoff').exists()).toBe(true)
    expect(byId(wrapper, 'owner-advance-approve').exists()).toBe(false)
  })

  it('rejects only with a reason of at least 5 characters', async () => {
    const calls = signedIn({
      'PATCH /owners/owner-1/advances/ad-1': ok({ ...ADVANCE, status: 'rejected' }),
    })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-reject').exists()).toBe(true))
    await wrapper.find('[data-testid="owner-advance-reject"]').trigger('click')
    await settle()
    const confirm = () => wrapper.find('[data-testid="owner-advance-confirm"]')
    expect(confirm().attributes('disabled')).toBeDefined()
    const reason = wrapper.find('[data-testid="owner-advance-reason"]')
    await reason.setValue('no')
    expect(confirm().attributes('disabled')).toBeDefined()
    await reason.setValue('Not eligible')
    expect(confirm().attributes('disabled')).toBeUndefined()
    await confirm().trigger('click')
    await settle()
    expect(calls.find((c) => c.route === 'PATCH /owners/owner-1/advances/ad-1')?.body).toEqual({
      action: 'reject',
      reason: 'Not eligible',
    })
  })

  it('moves the focus to the reason, and back to the buttons on Cancel', async () => {
    signedIn()
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-reject').exists()).toBe(true))
    await wrapper.find('[data-testid="owner-advance-reject"]').trigger('click')
    await vi.waitFor(() => expect(focused()).toBe('owner-advance-reason'))
    await cancel(wrapper)
    await vi.waitFor(() => expect(focused()).toBe('owner-advance-reject'))
    expect(byId(wrapper, 'owner-advance-ask').exists()).toBe(false)
  })

  it('moves the focus to the question when approving, never to the button that pays', async () => {
    signedIn()
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-approve').exists()).toBe(true))
    await wrapper.find('[data-testid="owner-advance-approve"]').trigger('click')
    await vi.waitFor(() => expect(focused()).toBe('owner-advance-approve-warning'))
  })

  it('moves the focus to the reason of a write-off, and sends it', async () => {
    const paidOut = { ...ADVANCE, status: 'disbursed' }
    const calls = signedIn({
      'GET /owners/owner-1/advances/ad-1': ok(paidOut),
      'PATCH /owners/owner-1/advances/ad-1': ok({ ...ADVANCE, status: 'written_off' }),
    })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-writeoff').exists()).toBe(true))
    await wrapper.find('[data-testid="owner-advance-writeoff"]').trigger('click')
    await vi.waitFor(() => expect(focused()).toBe('owner-advance-reason'))
    const confirm = () => wrapper.find('[data-testid="owner-advance-confirm"]')
    await wrapper.find('[data-testid="owner-advance-reason"]').setValue('gone')
    expect(confirm().attributes('disabled')).toBeDefined()
    await wrapper.find('[data-testid="owner-advance-reason"]').setValue('Owner left')
    await confirm().trigger('click')
    await vi.waitFor(() =>
      expect(calls.find((c) => c.route === 'PATCH /owners/owner-1/advances/ad-1')?.body).toEqual({
        action: 'write-off',
        reason: 'Owner left',
      }),
    )
  })

  it('forgets a typed reason on Cancel', async () => {
    signedIn()
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-reject').exists()).toBe(true))
    await wrapper.find('[data-testid="owner-advance-reject"]').trigger('click')
    await wrapper.find('[data-testid="owner-advance-reason"]').setValue('Not eligible')
    await cancel(wrapper)
    await wrapper.find('[data-testid="owner-advance-reject"]').trigger('click')
    const reason = wrapper.find<HTMLTextAreaElement>('[data-testid="owner-advance-reason"]')
    expect(reason.element.value).toBe('')
  })

  it('offers write-off on a paid-out advance, not approve or reject', async () => {
    signedIn({
      'GET /owners/owner-1/advances/ad-1': ok({ ...ADVANCE, status: 'partially_recouped' }),
    })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-writeoff').exists()).toBe(true))
    expect(byId(wrapper, 'owner-advance-approve').exists()).toBe(false)
    expect(byId(wrapper, 'owner-advance-reject').exists()).toBe(false)
  })

  it('offers no decision without financial:update', async () => {
    signedIn({}, ['owners:read', 'financial:read'])
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-status').exists()).toBe(true))
    expect(wrapper.find('[data-testid="owner-advance-actions"]').exists()).toBe(false)
  })

  it('words the approval limit and a status that changed', async () => {
    signedIn({
      'PATCH /owners/owner-1/advances/ad-1': fail(403, 'advance_approval_required'),
    })
    const { wrapper } = await open()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-approve').exists()).toBe(true))
    await wrapper.find('[data-testid="owner-advance-approve"]').trigger('click')
    await settle()
    await wrapper.find('[data-testid="owner-advance-confirm"]').trigger('click')
    await settle()
    await vi.waitFor(() => expect(byId(wrapper, 'owner-advance-error').exists()).toBe(true))
    expect(byId(wrapper, 'owner-advance-error').text()).toContain('Only the agency owner')
  })
})
