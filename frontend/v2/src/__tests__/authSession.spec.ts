import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { api } from '../lib/api'
import {
  authResponse,
  fail,
  lastCall,
  freshAuth,
  mockApi,
  mountAt,
  ok,
  router,
  setBrowserLanguages,
} from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

/** A returning visitor: a refresh token is stored and the API renews it. */
function returningUser(profile: string) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse(profile)),
    'POST /auth/logout': ok(null),
  })
}

describe('route guard', () => {
  it('sends a signed-out visitor to login, keeping where they were going', async () => {
    mockApi({})
    await mountAt('/en/agency')
    expect(router.currentRoute.value.name).toBe('login')
    expect(router.currentRoute.value.query.redirect).toBe('/en/agency')
  })

  it('restores the session from the stored refresh token', async () => {
    const calls = returningUser('agency_dashboard')
    const { wrapper, auth } = await mountAt('/en/agency')

    expect(router.currentRoute.value.fullPath).toBe('/en/agency')
    expect(calls[0]).toMatchObject({
      route: 'POST /auth/refresh',
      body: { refresh_token: 'stored-refresh' },
    })
    // The refresh token rotates: the new one replaces the old.
    expect(localStorage.getItem(REFRESH_TOKEN_KEY)).toBe(
      auth.accessToken?.replace('access', 'refresh'),
    )
    expect(wrapper.get('[data-testid="workspace-welcome"]').text()).toBe('Welcome, Awa Koné')
  })

  it("sends a user to their own workspace when they open someone else's", async () => {
    returningUser('owner_portal')
    await mountAt('/en/admin')
    expect(router.currentRoute.value.fullPath).toBe('/en/portal/owner')
  })

  it('sends a signed-in user away from the login page', async () => {
    returningUser('vendor_portal')
    await mountAt('/fr/login')
    expect(router.currentRoute.value.fullPath).toBe('/fr/portal/vendor')
  })

  it('signs out a user whose profile no workspace serves', async () => {
    returningUser('something_new')
    const { auth } = await mountAt('/en/agency')
    expect(router.currentRoute.value.name).toBe('login')
    expect(router.currentRoute.value.query.reason).toBe('no_workspace')
    expect(auth.isAuthenticated).toBe(false)
  })

  it('treats a rejected refresh token as signed out', async () => {
    localStorage.setItem(REFRESH_TOKEN_KEY, 'revoked')
    mockApi({ 'POST /auth/refresh': fail(401, 'invalid_token') })
    await mountAt('/en/agency')
    expect(router.currentRoute.value.name).toBe('login')
    expect(localStorage.getItem(REFRESH_TOKEN_KEY)).toBeNull()
  })

  it('keeps the stored token when the server is unreachable', async () => {
    localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    await mountAt('/en/agency')
    expect(router.currentRoute.value.name).toBe('login')
    expect(localStorage.getItem(REFRESH_TOKEN_KEY)).toBe('stored-refresh')
  })
})

describe('session', () => {
  it('signs out: tells the server, forgets the token, goes to login', async () => {
    const calls = returningUser('agency_dashboard')
    const { auth } = await mountAt('/en/agency')
    const token = localStorage.getItem(REFRESH_TOKEN_KEY)

    await auth.logout()
    await flushPromises()

    expect(lastCall(calls)).toMatchObject({
      route: 'POST /auth/logout',
      body: { refresh_token: token },
    })
    expect(lastCall(calls)?.headers.Authorization).toMatch(/^Bearer access-/)
    expect(localStorage.getItem(REFRESH_TOKEN_KEY)).toBeNull()
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('login'))
    expect(router.currentRoute.value.query.reason).toBeUndefined()
  })

  it('signs out from the user menu after a confirmation', async () => {
    const calls = returningUser('agency_dashboard')
    const { wrapper, auth } = await mountAt('/en/agency')

    async function chooseSignOut() {
      // Reka opens menus on pointerdown (or Enter); the content is teleported to <body>.
      await wrapper.get('button[aria-label="Account menu"]').trigger('keydown', { key: 'Enter' })
      await flushPromises()
      const item = await vi.waitFor(() => {
        const el = document.querySelector<HTMLElement>('[data-testid="sign-out"]')
        if (!el) throw new Error('menu not open')
        return el
      })
      item.click()
      return vi.waitFor(() => {
        const dialog = document.querySelector<HTMLElement>('[data-testid="confirm-action"]')
        if (!dialog) throw new Error('no confirmation')
        return dialog
      })
    }

    // Cancel: still signed in, nothing sent.
    const dialog = await chooseSignOut()
    expect(dialog.textContent).toContain('Sign out?')
    document.querySelector<HTMLElement>('[data-testid="confirm-action-cancel"]')!.click()
    await vi.waitFor(() =>
      expect(document.querySelector('[data-testid="confirm-action"]')).toBeNull(),
    )
    expect(auth.isAuthenticated).toBe(true)
    expect(calls.some((c) => c.route === 'POST /auth/logout')).toBe(false)

    // Confirm: signed out.
    await chooseSignOut()
    document.querySelector<HTMLElement>('[data-testid="confirm-action-confirm"]')!.click()
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('login'))
    expect(lastCall(calls)?.route).toBe('POST /auth/logout')
  })

  it('asks before the one-click sign-out too', async () => {
    const calls = returningUser('agency_dashboard')
    const { wrapper, auth } = await mountAt('/en/agency')

    await wrapper.get('[data-testid="sign-out-quick"]').trigger('click')
    await vi.waitFor(() =>
      expect(document.querySelector('[data-testid="confirm-action"]')).not.toBeNull(),
    )
    expect(auth.isAuthenticated).toBe(true)
    expect(calls.some((c) => c.route === 'POST /auth/logout')).toBe(false)
  })

  it('sends the user to login with a notice when the session expires', async () => {
    returningUser('agency_dashboard')
    const { auth } = await mountAt('/en/agency?tab=x')

    mockApi({ 'POST /auth/refresh': fail(401, 'invalid_token') })
    await auth.refresh()
    await flushPromises()

    expect(router.currentRoute.value.name).toBe('login')
    expect(router.currentRoute.value.query).toEqual({
      redirect: '/en/agency?tab=x',
      reason: 'expired',
    })
  })

  it('signs this tab out when another tab signs out', async () => {
    returningUser('agency_dashboard')
    const { auth } = await mountAt('/en/agency')

    window.dispatchEvent(new StorageEvent('storage', { key: REFRESH_TOKEN_KEY, newValue: null }))
    await flushPromises()

    expect(auth.isAuthenticated).toBe(false)
    expect(router.currentRoute.value.name).toBe('login')
  })
})

describe('API client', () => {
  it('sends the token, and on a 401 refreshes once and retries', async () => {
    const { auth } = freshAuth()
    localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
    let profileCalls = 0
    const calls = mockApi({
      // A function: each refresh rotates to new tokens.
      'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
      'GET /users/profile': () =>
        ++profileCalls === 1 ? fail(401, 'token_expired') : ok({ id: 'user-1' }),
    })
    await auth.restore()
    const firstToken = auth.accessToken

    await expect(api.get('/users/profile')).resolves.toEqual({ id: 'user-1' })

    const profileRequests = calls.filter((c) => c.route === 'GET /users/profile')
    expect(profileRequests[0]?.headers.Authorization).toBe(`Bearer ${firstToken}`)
    expect(profileRequests[1]?.headers.Authorization).toBe(`Bearer ${auth.accessToken}`)
    expect(auth.accessToken).not.toBe(firstToken)
  })

  it('shares one refresh between concurrent callers', async () => {
    const { auth } = freshAuth()
    localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
    const calls = mockApi({ 'POST /auth/refresh': ok(authResponse('agency_dashboard')) })

    await Promise.all([auth.refresh(), auth.refresh(), auth.refresh()])
    expect(calls.filter((c) => c.route === 'POST /auth/refresh')).toHaveLength(1)
  })

  it('sends the page language', async () => {
    freshAuth()
    const calls = mockApi({ 'GET /ping': ok('pong') })
    document.documentElement.lang = 'fr'
    await api.get('/ping', { auth: false })
    expect(calls[0]?.headers['Accept-Language']).toBe('fr')
  })
})
