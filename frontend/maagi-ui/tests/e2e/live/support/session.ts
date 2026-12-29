/**
 * Sign-in for live specs (real dev backend). Two ways:
 *   LIVE_PASSWORD      signs in as LIVE_ADMIN_EMAIL through the API and the sign-in form, like the other live specs.
 *   LIVE_SESSION_FILE  a saved sign-in instead: a JSON file holding the `data` of an /auth/login response
 *                      ({ access_token, refresh_token?, user }). The page starts signed in with it; useful
 *                      where no password is at hand. The access token must still be valid.
 */
import { readFileSync } from 'node:fs'
import { expect, type APIRequestContext, type Page } from '@playwright/test'

export const API = process.env.LIVE_API_BASE || 'http://localhost:8080'
const EMAIL = process.env.LIVE_ADMIN_EMAIL || 'admin@e2e-agency.test'
const PASSWORD = process.env.LIVE_PASSWORD || ''
const SESSION_FILE = process.env.LIVE_SESSION_FILE || ''

export interface LiveSession {
  token: string
  refreshToken: string
  user: unknown
  email: string
}

/** Whether a live spec can sign in at all. */
export const canSignIn = Boolean(PASSWORD || SESSION_FILE)

export async function openSession(request: APIRequestContext): Promise<LiveSession> {
  if (SESSION_FILE) {
    const data = JSON.parse(readFileSync(SESSION_FILE, 'utf8'))
    const d = data.data ?? data
    return { token: d.access_token, refreshToken: d.refresh_token ?? '', user: d.user, email: d.user?.email ?? '' }
  }
  const login = await request.post(`${API}/api/v1/auth/login`, { data: { email: EMAIL, password: PASSWORD } })
  expect(login.ok(), `login ${EMAIL}`).toBeTruthy()
  const d = (await login.json()).data
  return { token: d.access_token, refreshToken: d.refresh_token ?? '', user: d.user, email: EMAIL }
}

export function api(request: APIRequestContext, session: LiveSession) {
  const headers = { Authorization: `Bearer ${session.token}` }
  return {
    get: (path: string) => request.get(`${API}/api/v1${path}`, { headers }),
    post: (path: string, data: unknown) => request.post(`${API}/api/v1${path}`, { headers, data }),
    put: (path: string, data: unknown) => request.put(`${API}/api/v1${path}`, { headers, data }),
    patch: (path: string, data: unknown) => request.patch(`${API}/api/v1${path}`, { headers, data }),
    del: (path: string) => request.delete(`${API}/api/v1${path}`, { headers }),
  }
}

/** Opens the app signed in. */
export async function signIn(page: Page, session: LiveSession): Promise<void> {
  if (SESSION_FILE) {
    await page.addInitScript((s) => {
      localStorage.setItem('maagi_access_token', s.token)
      localStorage.setItem('token', s.token)
      if (s.refreshToken) localStorage.setItem('maagi_refresh_token', s.refreshToken)
      localStorage.setItem('maagi_user_data', JSON.stringify(s.user))
    }, session)
    return
  }
  await page.goto('/login')
  await page.fill('#identifier', EMAIL)
  await page.keyboard.press('Enter')
  await page.locator('input[type=password]').fill(PASSWORD)
  await page.keyboard.press('Enter')
  await page.waitForURL((url) => !url.pathname.startsWith('/login'), { timeout: 30_000 })
}
