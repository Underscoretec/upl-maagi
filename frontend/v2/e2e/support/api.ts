import type { Page, Route } from '@playwright/test'

/**
 * A fake MAAGI API for the browser tests (docs/DEVELOPMENT_GUIDE.md §16): the
 * REST calls are answered by `page.route`, so no backend is needed. Invented
 * people and places only.
 *
 *   const api = await mockApi(page, { 'GET /owners': page([owner]) })
 *   api.calls('GET /owners')   // what the app sent
 */
/** `[status, body]` is JSON; a string body with a content type is sent as it is (a CSV file). */
export type Reply = [status: number, body?: unknown, contentType?: string]
export type Handler = Reply | ((call: ApiCall) => Reply)
export interface ApiCall {
  route: string
  body: unknown
  query: Record<string, string>
}

export const ok = (data: unknown): Reply => [200, { success: true, message: 'OK', data }]
export const fail = (status: number, code: string, details?: unknown): Reply => [
  status,
  { error: code, message: code, code, details },
]

/** The backend's standard page (SendPaginatedResponse). */
export const paged = (items: unknown[], total = items.length): Reply =>
  ok({
    items,
    total,
    page: 1,
    page_size: 20,
    total_pages: Math.ceil(total / 20),
    has_next: false,
    has_previous: false,
  })

const ROLE = {
  name: 'Agency Administrator',
  slug: 'agency_admin',
  ui_profile: 'agency_dashboard',
  permissions: [{ slug: '*:*' }],
}

/** What every test agency answers unless a test says otherwise. */
const DEFAULTS: Record<string, Handler> = {
  'POST /auth/refresh': ok({
    user: {
      id: 'user-1',
      email: 'admin@maagi-demo.com',
      first_name: 'Awa',
      last_name: 'Koné',
      tenant_id: 'tenant-1',
      tenant_name: 'MAAGI Demo Company',
      ui_profile: 'agency_dashboard',
      primary_role: ROLE,
    },
    access_token: 'access-token',
    refresh_token: 'refresh-token-2',
    expires_in: 900,
  }),
  'GET /tenants/current': ok({
    id: 'tenant-1',
    name: 'MAAGI Demo Company',
    currency: 'XOF',
    country: 'CI',
  }),
  'GET /settings/brand': ok({}),
}

/** Sign in (a returning user with a refresh token) and answer the API with `handlers`. */
export async function mockApi(page: Page, handlers: Record<string, Handler> = {}) {
  const all = { ...DEFAULTS, ...handlers }
  const calls: ApiCall[] = []

  await page.addInitScript(() => localStorage.setItem('maagi.refresh', 'refresh-token-1'))
  await page.route('**/api/v1/**', async (route: Route) => {
    const request = route.request()
    const url = new URL(request.url())
    const key = `${request.method()} ${url.pathname.replace(/^\/api\/v1/, '')}`
    let body: unknown
    try {
      body = request.postDataJSON()
    } catch {
      body = request.postData() ?? undefined
    }
    const call: ApiCall = { route: key, body, query: Object.fromEntries(url.searchParams) }
    calls.push(call)
    const handler = all[key]
    const [status, payload, contentType] =
      typeof handler === 'function'
        ? handler(call)
        : (handler ?? ([404, { error: 'not_found', code: 'not_found' }] as Reply))
    await route.fulfill(
      typeof payload === 'string' && contentType
        ? { status, contentType, body: payload }
        : {
            status,
            contentType: 'application/json',
            body: payload === undefined ? '' : JSON.stringify(payload),
          },
    )
  })

  return {
    calls: (route: string) => calls.filter((call) => call.route === route),
    last: (route: string) => calls.filter((call) => call.route === route).at(-1),
  }
}
