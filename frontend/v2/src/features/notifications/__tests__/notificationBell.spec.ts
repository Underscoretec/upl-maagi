import { flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { authResponse, mockApi, mountAt, ok, fail } from '@/__tests__/helpers'

const ITEMS = [
  { id: 'n1', title: 'Rent received', message: '<img src=x onerror=alert(1)>', is_read: false },
  { id: 'n2', title: 'Lease signed', message: 'Done', is_read: true },
]

function session(overrides: Parameters<typeof mockApi>[0] = {}, profile = 'agency_dashboard') {
  localStorage.setItem('maagi.refresh', 'refresh-token')
  return mockApi({
    'POST /auth/refresh': ok(authResponse(profile)),
    'GET /notifications/unread-count': ok({ unread_count: 12 }),
    'GET /notifications': ok({ items: ITEMS, total: 2 }),
    'PUT /notifications/n1/read': ok({}),
    'PUT /notifications/bulk-read': ok({}),
    ...overrides,
  })
}

const bell = () => document.querySelector<HTMLElement>('[data-testid="notification-bell"]')
const find = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)
async function open() {
  bell()!.click()
  await flushPromises()
  await vi.waitFor(() => expect(document.body.textContent).toContain('Rent received'))
}

afterEach(() => {
  vi.unstubAllGlobals()
  localStorage.clear()
})

describe('notification bell', () => {
  it('shows a capped badge and names the exact count', async () => {
    session()
    await mountAt('/en/agency')
    await vi.waitFor(() => expect(find('notification-badge')?.textContent?.trim()).toBe('9+'))
    expect(bell()!.getAttribute('aria-label')).toBe('Notifications, 12 unread')
  })

  it('loads the list only when opened, and shows API text as text', async () => {
    const calls = session()
    await mountAt('/en/agency')
    expect(calls.some((c) => c.route === 'GET /notifications')).toBe(false)
    await open()
    expect(document.body.textContent).toContain('<img src=x onerror=alert(1)>')
    expect(document.querySelector('img[src="x"]')).toBeNull()
  })

  it('marks one as read once', async () => {
    const calls = session()
    await mountAt('/en/agency')
    await open()
    const button = find('notification-mark-read')!
    button.click()
    button.click()
    await flushPromises()
    expect(calls.filter((c) => c.route === 'PUT /notifications/n1/read')).toHaveLength(1)
  })

  it('puts the item back when marking is refused', async () => {
    session({ 'PUT /notifications/n1/read': fail(500, 'server_error') })
    await mountAt('/en/agency')
    await open()
    find('notification-mark-read')!.click()
    await vi.waitFor(() => expect(document.body.textContent).toContain('could not be saved'))
    expect(find('notification-mark-read')).not.toBeNull()
  })

  it('offers a retry when the list fails', async () => {
    session({ 'GET /notifications': fail(500, 'server_error') })
    await mountAt('/en/agency')
    bell()!.click()
    await vi.waitFor(() => expect(find('notifications-retry')).not.toBeNull())
  })

  it('is there for a renter too, in French', async () => {
    session({}, 'renter_portal')
    await mountAt('/fr/portal/renter')
    await vi.waitFor(() =>
      expect(bell()!.getAttribute('aria-label')).toBe('Notifications, 12 non lues'),
    )
  })

  it('is hidden when the server forbids it', async () => {
    session({ 'GET /notifications/unread-count': fail(403, 'forbidden') })
    await mountAt('/en/agency')
    await vi.waitFor(() => expect(bell()).toBeNull())
  })
})
