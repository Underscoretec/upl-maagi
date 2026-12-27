import { afterEach, describe, expect, it, vi } from 'vitest'

import { authResponse, fail, mockApi, mountAt, ok, router } from '@/__tests__/helpers'

function session(overrides: Parameters<typeof mockApi>[0] = {}, profile = 'agency_dashboard') {
  localStorage.setItem('maagi.refresh', 'refresh-token')
  return mockApi({
    'POST /auth/refresh': ok(authResponse(profile)),
    'GET /notifications/unread-count': ok({ unread_count: 1 }),
    'GET /notifications': ok({
      items: [{ id: 'n1', title: 'Rent received', message: 'Paid' }],
      total: 45,
      total_pages: 3,
    }),
    'PUT /notifications/bulk-read': ok({}),
    ...overrides,
  })
}

const find = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)
const listCalls = (calls: ReturnType<typeof session>) =>
  calls.filter((c) => c.route === 'GET /notifications')

afterEach(() => {
  vi.unstubAllGlobals()
  localStorage.clear()
})

describe('notifications page', () => {
  it.each([
    ['agency_dashboard', '/en/agency/notifications'],
    ['admin_dashboard', '/en/admin/notifications'],
    ['owner_portal', '/en/portal/owner/notifications'],
    ['renter_portal', '/en/portal/renter/notifications'],
    ['vendor_portal', '/en/portal/vendor/notifications'],
  ])('opens for %s', async (profile, path) => {
    session({}, profile)
    await mountAt(path)
    await vi.waitFor(() => expect(document.body.textContent).toContain('Rent received'))
    expect(router.currentRoute.value.path).toBe(path)
  })

  it('takes the filter and page from the URL, and ignores nonsense', async () => {
    const calls = session()
    await mountAt('/en/agency/notifications?filter=unread&page=2')
    await vi.waitFor(() => expect(listCalls(calls)).toHaveLength(1))
    expect(listCalls(calls)[0]!.query).toMatchObject({ page: '2', unread_only: 'true' })

    await router.replace('/en/agency/notifications?filter=x&page=-4')
    await vi.waitFor(() => expect(listCalls(calls)).toHaveLength(2))
    expect(listCalls(calls)[1]!.query).toEqual({ page: '1', page_size: '20' })
  })

  it('steps back from a page past the end', async () => {
    session({ 'GET /notifications': ok({ items: [], total: 0, total_pages: 0 }) })
    await mountAt('/en/agency/notifications?page=7')
    await vi.waitFor(() => expect(router.currentRoute.value.query.page).toBeUndefined())
  })

  it('marks everything as read and asks for the list again', async () => {
    const calls = session()
    await mountAt('/en/agency/notifications')
    await vi.waitFor(() => expect(find('notifications-page-mark-all')).not.toBeNull())
    const before = listCalls(calls).length
    find('notifications-page-mark-all')!.click()
    await vi.waitFor(() => expect(listCalls(calls).length).toBeGreaterThan(before))
    expect(calls.some((c) => c.route === 'PUT /notifications/bulk-read')).toBe(true)
  })

  it('says when access is refused, in French', async () => {
    session({ 'GET /notifications': fail(403, 'forbidden') })
    await mountAt('/fr/agency/notifications')
    await vi.waitFor(() =>
      expect(document.body.textContent).toContain('Vous n’avez pas accès aux notifications.'),
    )
  })
})
