import { afterEach, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { VueQueryPlugin } from '@tanstack/vue-query'
import { START_LOCATION } from 'vue-router'
import { toast } from 'vue-sonner'

import App from '../App.vue'
import router from '../router'
import { i18n } from '../i18n'
import { setupAuth } from '../features/auth/session'
import { useAuthStore } from '../features/auth/store'
import type { ApiAuthResponse } from '../features/auth/types'
import { queryClient } from '../lib/query'

// The router is shared: unmount each test's app so it can't re-render into a later test.
enableAutoUnmount(afterEach)

// Tests describe each response once: no retries (and their delays), no data kept between tests.
queryClient.setDefaultOptions({
  ...queryClient.getDefaultOptions(),
  queries: { ...queryClient.getDefaultOptions().queries, retry: false },
})

let teardownAuth: (() => void) | null = null
afterEach(() => {
  teardownAuth?.()
  teardownAuth = null
  queryClient.clear()
  toast.dismiss()
})

/** A fresh Pinia (so a fresh, signed-out auth store) wired to the router and API client. */
export function freshAuth() {
  teardownAuth?.()
  const pinia = createPinia()
  setActivePinia(pinia)
  teardownAuth = setupAuth(router)
  return { pinia, auth: useAuthStore() }
}

/** Mount the whole app at a URL, with the real router, i18n and auth store. */
export async function mountAt(path: string) {
  const { pinia, auth } = freshAuth()
  // The router outlives tests: pushing the URL it is already on would skip the guards.
  const current = router.currentRoute.value
  if (current !== START_LOCATION && current.fullPath === path) await router.replace('/en/__reset')
  await router.push(path)
  await router.isReady()
  const wrapper = mount(App, {
    global: { plugins: [router, i18n, pinia, [VueQueryPlugin, { queryClient }]] },
    attachTo: document.body,
  })
  await flushPromises()
  return { wrapper, auth }
}

/** Pick a language in the language menu (it opens in a portal on <body>). */
export async function chooseLanguage(
  wrapper: Awaited<ReturnType<typeof mountAt>>['wrapper'],
  locale: string,
) {
  await wrapper.get('[data-testid="language-switcher"]').trigger('keydown', { key: 'Enter' })
  await flushPromises()
  const item = document.querySelector<HTMLElement>(`[role="menuitemradio"][lang="${locale}"]`)
  if (!item) throw new Error(`No "${locale}" in the language menu`)
  item.click()
  await flushPromises()
  return item
}

export function setBrowserLanguages(languages: string[]) {
  vi.spyOn(navigator, 'languages', 'get').mockReturnValue(languages)
}

// ---------------------------------------------------------------------------
// A fake backend: tests describe the responses, the real API client runs.

type Reply = [status: number, body?: unknown]
type Handler = (body: unknown, init: RequestInit, query: Record<string, string>) => Reply
export interface ApiCall {
  route: string
  body: unknown
  headers: Record<string, string>
  /** Query string parameters, e.g. { page: '2', status: 'active' }. */
  query: Record<string, string>
}

/**
 * Stub fetch with handlers keyed by "METHOD /path" (after /api/v1). Unknown
 * routes answer 404. Returns the list of calls made, for assertions.
 */
/** What every test agency answers unless a test says otherwise (GET /tenants/current). */
const DEFAULT_HANDLERS: Record<string, Handler | Reply> = {
  'GET /tenants/current': [
    200,
    {
      success: true,
      message: 'OK',
      data: { id: 'tenant-1', name: 'KCRA Homes', currency: 'XOF', country: 'CI' },
    },
  ],
}

export function mockApi(overrides: Record<string, Handler | Reply>) {
  const handlers = { ...DEFAULT_HANDLERS, ...overrides }
  const calls: ApiCall[] = []
  const fetchMock = vi.fn<typeof fetch>(async (input, init = {}) => {
    const url = new URL(String(input), 'http://localhost')
    const route = `${init.method ?? 'GET'} ${url.pathname.replace(/^\/api\/v1/, '')}`
    const body = typeof init.body === 'string' ? JSON.parse(init.body) : init.body
    const query = Object.fromEntries(url.searchParams)
    calls.push({ route, body, headers: (init.headers ?? {}) as Record<string, string>, query })

    const handler = handlers[route]
    const [status, payload] =
      typeof handler === 'function'
        ? handler(body, init, query)
        : (handler ?? [404, { error: 'not_found', code: 'not_found' }])
    return new Response(payload === undefined ? null : JSON.stringify(payload), {
      status,
      headers: { 'Content-Type': 'application/json' },
    })
  })
  vi.stubGlobal('fetch', fetchMock)
  return calls
}

/** The most recent call. */
export const lastCall = (calls: ApiCall[]): ApiCall | undefined => calls[calls.length - 1]

/** The API's success envelope. */
export const ok = (data: unknown): Reply => [200, { success: true, message: 'OK', data }]

/** The API's error body. */
export const fail = (status: number, code: string, details?: unknown): Reply => [
  status,
  { error: code, message: code, code, details },
]

let tokenCount = 0

/** A login/refresh response for a user with the given UI profile. */
export function authResponse(
  profile = 'agency_dashboard',
  user: Partial<ApiAuthResponse['user']> = {},
): ApiAuthResponse {
  tokenCount += 1
  return {
    user: {
      id: 'user-1',
      email: 'admin@maagi-demo.com',
      first_name: 'Awa',
      last_name: 'Koné',
      tenant_id: 'tenant-1',
      tenant_name: 'MAAGI Demo Company',
      ui_profile: profile,
      primary_role: { name: 'Agency Administrator', slug: 'agency_admin', ui_profile: profile },
      ...user,
    },
    access_token: `access-${tokenCount}`,
    refresh_token: `refresh-${tokenCount}`,
    expires_in: 900,
  }
}

/** Discovery answer for an email with password sign-in. */
export function discovered(
  tenants?: { tenant_id: string; tenant_name: string; user_role?: string }[],
) {
  return {
    identifier_type: 'email',
    display_name: 'admin@maagi-demo.com',
    available_methods: [
      { method: 'passkey', enabled: true, display_name: 'Passkey' },
      { method: 'password', enabled: true, display_name: 'Password' },
    ],
    recommended_method: 'passkey',
    ...(tenants ? { tenants } : {}),
  }
}

export { router }
