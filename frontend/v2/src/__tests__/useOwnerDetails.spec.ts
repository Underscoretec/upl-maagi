import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'
import { createMemoryHistory, createRouter } from 'vue-router'
import { defineComponent, h } from 'vue'

import { ApiError } from '../lib/api'
import {
  IDENTITY_REVEAL_MS,
  ownerErrorKind,
  useOwnerDetails,
} from '../features/owners/composables/useOwnerDetails'
import { fail, mockApi, ok } from './helpers'

const ID = '123e4567-e89b-12d3-a456-426614174000'
const OWNER = {
  id: ID,
  created_at: '2026-01-10T09:00:00Z',
  first_name: 'Awa',
  last_name: 'Koné',
  email: 'awa@example.com',
  phone: '+2250700000000',
  owner_type: 'individual',
  status: 'active',
  verification_status: 'verified',
  id_verification_status: 'verified',
  properties_count: 1,
  version: 1,
  invitation_status: 'none',
  has_linked_user: false,
  has_identity_docs: true,
  national_id: '********1234',
}

/** Run the composable inside a real component, with its own router and query client. */
async function setup(id: string, path = '/') {
  setActivePinia(createPinia())
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:rest(.*)*', component: { render: () => null } }],
  })
  await router.push(path)
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  let page!: ReturnType<typeof useOwnerDetails>
  const Probe = defineComponent({
    setup() {
      page = useOwnerDetails(id)
      return () => h('div')
    },
  })
  const wrapper = mount(Probe, {
    global: { plugins: [router, [VueQueryPlugin, { queryClient }]] },
  })
  await flushPromises()
  return { page, router, wrapper, queryClient }
}

const routes = (calls: { route: string }[]) => calls.map((c) => c.route)

describe('ownerErrorKind', () => {
  const err = (status: number, code: string, details?: unknown) =>
    new ApiError(status, code, code, details)
  it('sorts failures into kinds a screen can word', () => {
    expect(ownerErrorKind(err(404, 'not_found'))).toBe('not_found')
    expect(ownerErrorKind(err(400, 'invalid_id'))).toBe('not_found')
    expect(ownerErrorKind(err(500, 'server_error', 'owner not found'))).toBe('not_found')
    expect(ownerErrorKind(err(403, 'forbidden'))).toBe('forbidden')
    expect(ownerErrorKind(err(0, 'network_error'))).toBe('network')
    expect(ownerErrorKind(err(413, 'x'))).toBe('file_too_large')
    expect(ownerErrorKind(err(400, 'validation_failed'))).toBe('validation')
    expect(ownerErrorKind(err(500, 'server_error'))).toBe('generic')
    expect(ownerErrorKind(new Error('boom'))).toBe('generic')
  })
  it('reads a 409 as active properties only when deleting', () => {
    expect(ownerErrorKind(err(409, 'conflict'), 'delete')).toBe('has_active_properties')
    expect(ownerErrorKind(err(409, 'conflict'))).toBe('generic')
  })
})

afterEach(() => vi.useRealTimers())

describe('useOwnerDetails', () => {
  it('sends no request for an id the API cannot accept', async () => {
    const calls = mockApi({})
    const { page } = await setup('../etc')
    expect(calls).toHaveLength(0)
    expect(page.errorKind.value).toBe('not_found')
    expect(page.canRetry.value).toBe(false)
  })

  it('loads the owner and fetches only the open tab', async () => {
    const calls = mockApi({
      [`GET /owners/${ID}`]: ok(OWNER),
      [`GET /owners/${ID}/properties`]: ok({ properties: [], total: 0, page: 1, page_size: 20 }),
      [`GET /owners/${ID}/properties/stats`]: ok({}),
      [`GET /owners/${ID}/bank-accounts`]: ok([]),
      [`GET /owners/${ID}/documents`]: ok({
        items: [],
        total: 0,
        page: 1,
        page_size: 20,
        total_pages: 0,
      }),
    })
    const { page, router } = await setup(ID)
    expect(page.displayName.value).toBe('Awa Koné')
    // The overview shows the owner, its bank accounts and its documents; nothing from other tabs.
    expect(routes(calls).sort()).toEqual(
      [
        `GET /owners/${ID}`,
        `GET /owners/${ID}/bank-accounts`,
        `GET /owners/${ID}/documents`,
      ].sort(),
    )

    page.setTab('properties')
    await flushPromises()
    expect(router.currentRoute.value.query.tab).toBe('properties')
    expect(routes(calls)).toContain(`GET /owners/${ID}/properties`)
  })

  it('falls back to the overview for an unknown tab and ignores a bad page', async () => {
    mockApi({ [`GET /owners/${ID}`]: ok(OWNER) })
    const { page } = await setup(ID, '/?tab=hack&page=-3')
    expect(page.tab.value).toBe('overview')
    expect(page.properties.page.value).toBe(1)
  })

  it('does not retry a missing or forbidden owner', async () => {
    mockApi({ [`GET /owners/${ID}`]: fail(404, 'not_found') })
    const { page } = await setup(ID)
    expect(page.errorKind.value).toBe('not_found')
    expect(page.canRetry.value).toBe(false)
  })

  it('deletes with the reason, forgets the owner and does not refetch it', async () => {
    const calls = mockApi({
      [`GET /owners/${ID}`]: ok(OWNER),
      [`DELETE /owners/${ID}`]: ok(null),
      'GET /owners': ok({ items: [], total: 0, page: 1, page_size: 20, total_pages: 1 }),
    })
    const { page, queryClient } = await setup(ID)
    await page.actions.remove.mutateAsync('moved abroad')
    await flushPromises()
    const del = calls.find((c) => c.route === `DELETE /owners/${ID}`)
    expect(del?.query.reason).toBe('moved abroad')
    expect(queryClient.getQueryData(['owners', 'detail', ID])).toBeUndefined()
    expect(routes(calls).filter((r) => r === `GET /owners/${ID}`)).toHaveLength(1)
  })

  it('words a delete blocked by active properties', async () => {
    mockApi({
      [`GET /owners/${ID}`]: ok(OWNER),
      [`DELETE /owners/${ID}`]: fail(409, 'conflict'),
    })
    const { page } = await setup(ID)
    await expect(page.actions.remove.mutateAsync(undefined)).rejects.toBeInstanceOf(ApiError)
    expect(page.actions.removeErrorKey.value).toBe('owners.details.errors.has_active_properties')
  })

  it('never fetches clear-text identity until asked, and goes back to masked on 403', async () => {
    const calls = mockApi({
      [`GET /owners/${ID}`]: ok(OWNER),
      [`GET /owners/${ID}/full`]: fail(403, 'forbidden'),
    })
    const { page } = await setup(ID)
    expect(routes(calls)).not.toContain(`GET /owners/${ID}/full`)
    page.identity.reveal()
    await flushPromises()
    expect(routes(calls)).toContain(`GET /owners/${ID}/full`)
    expect(page.identity.isRevealed.value).toBe(false)
    expect(page.identity.identity.value).toBeNull()
    expect(page.identity.errorKey.value).toBe('owners.details.errors.forbidden')
  })

  it('shows clear-text identity after a reveal and hides it again', async () => {
    mockApi({
      [`GET /owners/${ID}`]: ok(OWNER),
      [`GET /owners/${ID}/full`]: ok({ ...OWNER, national_id: 'CI-123456' }),
    })
    const { page } = await setup(ID)
    page.identity.reveal()
    await flushPromises()
    expect(page.identity.identity.value?.national_id).toBe('CI-123456')
    page.identity.hide()
    await flushPromises()
    expect(page.identity.identity.value).toBeNull()
    expect(IDENTITY_REVEAL_MS).toBe(60_000)
  })

  it('hides the clear-text identity by itself after the delay', async () => {
    mockApi({
      [`GET /owners/${ID}`]: ok(OWNER),
      [`GET /owners/${ID}/full`]: ok({ ...OWNER, national_id: 'CI-123456' }),
    })
    const { page } = await setup(ID)
    vi.useFakeTimers()
    page.identity.reveal()
    await vi.advanceTimersByTimeAsync(10)
    await flushPromises()
    expect(page.identity.isRevealed.value).toBe(true)
    await vi.advanceTimersByTimeAsync(IDENTITY_REVEAL_MS)
    await flushPromises()
    expect(page.identity.isRevealed.value).toBe(false)
  })
})
