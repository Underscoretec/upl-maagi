import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

const streams = new Map<string, ReadableStreamDefaultController<Uint8Array>>()

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  streams.clear()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

/** A signed-in person whose event streams stay open, to be written to by the test. */
function signedIn() {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  const calls = mockApi({
    'POST /auth/refresh': ok(
      authResponse('agency_dashboard', {
        primary_role: {
          name: 'Role',
          slug: 'role',
          ui_profile: 'agency_dashboard',
          permissions: [{ slug: '*:*' }],
        },
      }),
    ),
    'GET /reporting/my-work': ok({ kpi_counts: {} }),
    'GET /reporting/my-work/items': ok({ items: [], total: 0, counts: {} }),
    'GET /reporting/agency-overview': ok({ kpis: {}, portfolio: {} }),
    'GET /reporting/kpi-dashboard': ok({}),
    'GET /payment-exceptions': ok({ items: [] }),
  })
  const rest = globalThis.fetch
  vi.stubGlobal('fetch', ((input, init = {}) => {
    const name = /\/realtime\/sse\/(\w+)/.exec(String(input))?.[1]
    if (!name) return rest(input, init)
    const body = new ReadableStream<Uint8Array>({ start: (c) => void streams.set(name, c) })
    return Promise.resolve(new Response(body, { status: 200 }))
  }) as typeof fetch)
  return calls
}

const send = (stream: string, event: string) =>
  streams.get(stream)!.enqueue(new TextEncoder().encode(`event: ${event}\ndata: {}\n\n`))

describe('live refresh on the Home pages', () => {
  it('asks again for My Work when maintenance or a notification changes', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt('/en/agency/my-work')
    const asked = () => calls.filter((c) => c.route === 'GET /reporting/my-work/items').length
    await vi.waitFor(() => expect(wrapper.find('[data-testid="live-badge"]').exists()).toBe(true), {
      timeout: 5000,
    })
    // One notification stream, the bell's.
    expect([...streams.keys()].sort()).toEqual(['maintenance', 'notifications'])
    await vi.waitFor(() => expect(asked()).toBe(1))

    send('maintenance', 'maintenance_update')
    await vi.waitFor(() => expect(asked()).toBe(2), { timeout: 3000 })
    send('notifications', 'notification')
    await vi.waitFor(() => expect(asked()).toBe(3), { timeout: 3000 })
  })

  it('asks again for the dashboard when money changes', async () => {
    const calls = signedIn()
    await mountAt('/en/agency')
    const asked = (path: string) => calls.filter((c) => c.route === `GET ${path}`).length
    await vi.waitFor(() => expect(streams.has('financial')).toBe(true), { timeout: 5000 })
    await vi.waitFor(() => expect(asked('/payment-exceptions')).toBe(1), { timeout: 5000 })

    send('financial', 'financial_update')
    await vi.waitFor(
      () => {
        expect(asked('/reporting/agency-overview')).toBe(2)
        expect(asked('/payment-exceptions')).toBe(2)
      },
      { timeout: 3000 },
    )
  })
})
