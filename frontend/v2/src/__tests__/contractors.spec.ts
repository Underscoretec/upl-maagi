import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, router, setBrowserLanguages } from './helpers'

const PATH = '/en/agency/operations/maintenance/contractors'

const contractor = (over: Record<string, unknown> = {}) => ({
  id: 'c-1',
  company_name: '<b>Fix Co</b>',
  contact_name: 'Awa Koné',
  email: 'awa@example.com',
  phone: '+2250700000000',
  business_type: 'individual',
  specialties: ['plumbing', 'electrical', 'hvac', 'roofing'],
  emergency_available: true,
  rating: 4,
  total_jobs_completed: 3,
  status: 'active',
  created_at: '2026-12-29T10:37:07Z',
  ...over,
})
const second = contractor({
  id: 'c-2',
  company_name: 'Zed',
  contact_name: 'Ali',
  email: 'ali@example.com',
  status: 'pending',
  rating: 0,
  specialties: ['painting'],
  emergency_available: false,
})

type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']
let mounted: Wrapper | undefined

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  mounted?.unmount()
  mounted = undefined
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const element = <T extends HTMLElement>(id: string) =>
  document.body.querySelector<T>(`[data-testid="${id}"]`)
const present = (id: string) =>
  vi.waitFor(() => expect(element(id)).not.toBeNull(), { timeout: 5000 })

async function open(
  query = '',
  handlers: Parameters<typeof mockApi>[0] = {},
  rows: unknown[] | null = [contractor(), second],
) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  const calls = mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
    'GET /maintenance/contractors': () => ok(rows),
    'PATCH /maintenance/contractors/c-1': () => ok({ id: 'c-1' }),
    ...handlers,
  })
  const { wrapper } = await mountAt(PATH + query)
  mounted = wrapper
  await present('contractors-view')
  await flushPromises()
  return { calls, wrapper }
}
const patches = (calls: ReturnType<typeof mockApi>) =>
  calls.filter((c) => c.route.startsWith('PATCH')).map((c) => c.body)
const type = async (id: string, value: string) => {
  const field = element<HTMLInputElement>(id)!
  field.value = value
  field.dispatchEvent(new Event('input', { bubbles: true }))
  field.dispatchEvent(new Event('change', { bubbles: true }))
  await flushPromises()
}
const send = async (id: string) => {
  element(id)!.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
  await flushPromises()
}

describe('contractor management', () => {
  it('lists contractors as text with figures over all of them', async () => {
    const { wrapper } = await open()
    await present('contractor-row')
    const row = element('contractor-row')!.textContent!
    for (const part of ['<b>Fix Co</b>', 'Awa Koné', 'Plumbing', '+1', '24/7', 'Active']) {
      expect(row).toContain(part)
    }
    expect(element('contractor-count-total')!.textContent).toBe('2')
    expect(element('contractor-count-pending')!.textContent).toBe('1')
    // Those never rated do not lower the average.
    expect(element('contractor-count-rating')!.textContent).toBe('4.0')
    expect(wrapper.findAll('[data-testid="contractor-row"]')).toHaveLength(2)
  })

  it('searches without accents and filters, from the URL', async () => {
    const { wrapper } = await open('?q=kone&status=active&emergency=true')
    await present('contractor-row')
    expect(wrapper.findAll('[data-testid="contractor-row"]')).toHaveLength(1)
    await router.replace({ query: { specialty: 'roofing', status: 'pending' } })
    await present('contractors-empty')
    expect(element('contractors-empty')!.textContent).toContain('Try adjusting your filters')
  })

  it('ignores filters it does not know and a page past the end', async () => {
    const { wrapper } = await open('?status=nope&specialty=x&page=99')
    await present('contractor-row')
    expect(wrapper.findAll('[data-testid="contractor-row"]')).toHaveLength(2)
  })

  it('reads further batches, and stops when nothing new comes', async () => {
    const many = Array.from({ length: 100 }, (_, i) => contractor({ id: `c-${i}` }))
    const { calls } = await open('', {}, many)
    await present('contractor-row')
    expect(element('contractor-count-total')!.textContent).toBe('100')
    expect(calls.filter((c) => c.route === 'GET /maintenance/contractors')).toHaveLength(2)
  })

  it('says when there are none', async () => {
    await open('', {}, null)
    await present('contractors-empty')
    expect(element('contractors-empty')!.textContent).toContain('adding your first contractor')
  })

  it('shows a failure, never made-up rows, and retries', async () => {
    let broken = true
    await open('', {
      'GET /maintenance/contractors': () => (broken ? fail(500, 'internal') : ok([contractor()])),
    })
    await present('contractors-error')
    expect(element('contractor-row')).toBeNull()
    expect(element('contractor-count-total')!.textContent).toBe('—')
    broken = false
    element('contractors-retry')!.click()
    await present('contractor-row')
  })

  it('offers no retry when access is refused', async () => {
    await open('', { 'GET /maintenance/contractors': fail(403, 'forbidden') })
    await present('contractors-error')
    expect(element('contractors-retry')).toBeNull()
  })

  it('opens a contractor from its link, and says when it is unknown', async () => {
    await open('?contractor=c-1')
    await present('contractor-panel')
    expect(element('contractor-panel')!.textContent).toContain('awa@example.com')
    await router.replace({ query: { contractor: 'gone' } })
    await vi.waitFor(() =>
      expect(element('contractor-panel')!.textContent).toContain('was not found'),
    )
  })

  it('saves only what was changed', async () => {
    const { calls } = await open()
    await present('contractor-edit')
    element('contractor-edit')!.click()
    await present('contractor-dialog')
    expect(element('contractor-submit')!.hasAttribute('disabled')).toBe(true)
    await type('contractor-company', 'New name')
    await send('contractor-form')
    await vi.waitFor(() => expect(patches(calls)).toEqual([{ company_name: 'New name' }]))
    await vi.waitFor(() => expect(element('contractor-dialog')).toBeNull())
  })

  it('keeps the form and says why when the server refuses', async () => {
    await open('', { 'PATCH /maintenance/contractors/c-1': fail(409, 'conflict') })
    await present('contractor-edit')
    element('contractor-edit')!.click()
    await present('contractor-dialog')
    await type('contractor-company', 'Taken')
    await send('contractor-form')
    await vi.waitFor(() =>
      expect(element('contractor-dialog')!.textContent).toContain('already exists'),
    )
  })

  it('suspends with a required reason, not by deactivating', async () => {
    const { calls } = await open('?contractor=c-1')
    await present('contractor-panel-suspend')
    element('contractor-panel-suspend')!.click()
    await present('contractor-status-dialog')
    await send('contractor-status-form')
    expect(patches(calls)).toEqual([])
    await type('contractor-reason', 'Late twice')
    await send('contractor-status-form')
    await vi.waitFor(() =>
      expect(patches(calls)).toEqual([{ action: 'suspend', reason: 'Late twice' }]),
    )
  })

  it('offers no change for a blacklisted contractor', async () => {
    await open('?contractor=c-1', {}, [contractor({ status: 'blacklisted' })])
    await present('contractor-panel-edit')
    for (const action of ['activate', 'deactivate', 'suspend']) {
      expect(element(`contractor-panel-${action}`)).toBeNull()
    }
  })

  it('reads in French', async () => {
    setBrowserLanguages(['fr-FR'])
    localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
    mockApi({
      'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
      'GET /maintenance/contractors': () => ok([contractor()]),
    })
    const { wrapper } = await mountAt(PATH.replace('/en/', '/fr/'))
    mounted = wrapper
    await present('contractor-row')
    expect(wrapper.text()).toContain('Gestion des prestataires')
  })
})
