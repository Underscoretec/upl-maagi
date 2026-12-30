import { flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { authResponse, mockApi, mountAt, ok, router } from '@/__tests__/helpers'
import { createEventParser } from '@/lib/sse'

describe('event parser', () => {
  const names = (...chunks: string[]) => {
    const seen: string[] = []
    const parse = createEventParser((name) => seen.push(name))
    chunks.forEach(parse)
    return seen
  }

  it('joins an event split over chunks and reads two in one', () => {
    expect(names('event: noti', 'fication\nda', 'ta: {}\n', '\n')).toEqual(['notification'])
    expect(names('data: 1\n\nevent: ping\ndata: 2\n\n')).toEqual(['message', 'ping'])
  })

  it('handles CRLF split between chunks, and ignores comments', () => {
    expect(names('data: 1\r', '\n\r\n')).toEqual(['message'])
    expect(names(': keep-alive\n\n')).toEqual([])
  })

  it('gives up on a line that never ends', () => {
    expect(() => names('x'.repeat(70_000))).toThrow('too long')
  })
})

describe('live notifications', () => {
  let count = 1
  let server: ReadableStreamDefaultController<Uint8Array> | null = null
  const streams: RequestInit[] = []

  function session() {
    localStorage.setItem('maagi.refresh', 'refresh-token')
    const calls = mockApi({
      'POST /auth/refresh': ok(authResponse()),
      'POST /auth/logout': ok({}),
      'GET /notifications/unread-count': () => ok({ unread_count: count }),
    })
    const rest = globalThis.fetch
    vi.stubGlobal('fetch', ((input, init = {}) => {
      if (!String(input).includes('/realtime/sse/notifications')) return rest(input, init)
      streams.push({ ...init, body: String(input) })
      const body = new ReadableStream<Uint8Array>({ start: (c) => (server = c) })
      return Promise.resolve(new Response(body, { status: 200 }))
    }) as typeof fetch)
    return calls
  }
  const badge = () =>
    document.querySelector('[data-testid="notification-badge"]')?.textContent?.trim()

  afterEach(() => {
    vi.unstubAllGlobals()
    localStorage.clear()
    streams.length = 0
    count = 1
    server = null
  })

  it('refreshes on an event, keeps the token out of the URL and closes on sign-out', async () => {
    session()
    const { auth } = await mountAt('/en/agency')
    await vi.waitFor(() => expect(badge()).toBe('1'))
    expect(streams).toHaveLength(1)
    expect(String(streams[0]!.body)).toBe('/api/v1/realtime/sse/notifications')
    expect((streams[0]!.headers as Record<string, string>).Authorization).toMatch(/^Bearer /)

    count = 4
    server!.enqueue(new TextEncoder().encode('event: notification\ndata: {"id":"x"}\n\n'))
    await vi.waitFor(() => expect(badge()).toBe('4'))

    await auth.logout()
    await flushPromises()
    expect(streams[0]!.signal!.aborted).toBe(true)
    // Signing out loads the login page: let it finish before the test ends.
    await vi.waitFor(() => expect(router.currentRoute.value.path).toContain('/login'), {
      timeout: 5000,
    })
  })
})
