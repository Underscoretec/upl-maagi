import { afterEach, describe, expect, it, vi } from 'vitest'

import router from '@/router'
import { fail, mockApi, ok } from '@/__tests__/helpers'
import { getUnreadCount, listNotifications, markAllRead, toNotification } from '../api'
import { formatTimeAgo } from '../display'
import { notificationLink, type Viewer } from '../links'

const ID = '0b7c2f7a-3c1e-4e0a-9d55-6c1f2b8a9e10'
const filters = { page: 1, pageSize: 20, unreadOnly: false }
const manager: Viewer = { profile: 'agency_dashboard', can: () => true }
const item = (over: Record<string, unknown> = {}) =>
  toNotification({ id: 'n1', context_type: 'lease', context_id: ID, ...over })!

afterEach(() => vi.unstubAllGlobals())

describe('notification responses', () => {
  it('reads the standard page and the older named list alike', async () => {
    mockApi({ 'GET /notifications': ok({ items: [{ id: 'a' }], total: 41 }) })
    expect(await listNotifications(filters)).toMatchObject({ total: 41, totalPages: 3 })

    mockApi({ 'GET /notifications': ok({ notifications: [{ id: 'b' }, { title: 'no id' }] }) })
    expect((await listNotifications(filters)).items.map((n) => n.id)).toEqual(['b'])
  })

  it('treats a null list as empty but an unknown shape as an error', async () => {
    mockApi({ 'GET /notifications': ok({ items: null, total: 0 }) })
    expect((await listNotifications(filters)).items).toEqual([])

    mockApi({ 'GET /notifications': ok({ rows: [] }) })
    await expect(listNotifications(filters)).rejects.toMatchObject({ code: 'unexpected_response' })
  })

  it('asks for unread only when filtering', async () => {
    const calls = mockApi({ 'GET /notifications': ok({ items: [] }) })
    await listNotifications(filters)
    await listNotifications({ ...filters, unreadOnly: true })
    expect(calls[0]!.query).toEqual({ page: '1', page_size: '20' })
    expect(calls[1]!.query.unread_only).toBe('true')
  })

  it('does not call an item read because read_at is missing', () => {
    expect(item().is_read).toBe(false)
    expect(item({ read_at: null }).is_read).toBe(false)
    expect(item({ read_at: '2026-12-01T00:00:00Z' }).is_read).toBe(true)
    expect(item({ priority: 'HIGH' }).priority).toBe('high')
    expect(item({ priority: 'whatever' }).priority).toBeNull()
  })

  it('refuses a count that is not a number, and passes errors on', async () => {
    mockApi({ 'GET /notifications/unread-count': ok({ unread_count: 3 }) })
    expect(await getUnreadCount()).toBe(3)
    mockApi({ 'GET /notifications/unread-count': ok({}) })
    await expect(getUnreadCount()).rejects.toMatchObject({ code: 'unexpected_response' })
    mockApi({ 'GET /notifications/unread-count': fail(403, 'forbidden') })
    await expect(getUnreadCount()).rejects.toMatchObject({ status: 403 })
  })

  it('marks all with an empty list of ids', async () => {
    const calls = mockApi({ 'PUT /notifications/bulk-read': ok({}) })
    await markAllRead()
    expect(calls[0]!.body).toEqual({ notification_ids: [] })
  })
})

describe('notification links', () => {
  it('links a known record to our own route', () => {
    expect(notificationLink(item(), manager, router)).toEqual({
      name: 'agency.leases.view',
      params: { id: ID },
    })
  })

  it.each([
    ['an unknown type', { context_type: 'payment' }],
    ['an inherited object key', { context_type: 'constructor' }],
    ['a path for an id', { context_id: '../../settings' }],
    ['no id', { context_id: '' }],
    ['an expired item', { expires_at: '2000-01-01T00:00:00Z' }],
  ])('gives no link for %s', (_, over) => {
    expect(notificationLink(item(over), manager, router)).toBeNull()
  })

  it('gives no link without the route’s permission, or to a portal user', () => {
    const renter = item({ context_type: 'renter' })
    expect(notificationLink(renter, { ...manager, can: () => false }, router)).toBeNull()
    expect(notificationLink(item(), { ...manager, profile: 'renter_portal' }, router)).toBeNull()
  })
})

describe('relative time', () => {
  const now = Date.parse('2026-12-26T12:00:00Z')

  it('counts minutes and hours, in the page language', () => {
    expect(formatTimeAgo('2026-12-26T11:55:00Z', 'en', now)).toBe('5 minutes ago')
    expect(formatTimeAgo('2026-12-26T09:00:00Z', 'fr', now)).toBe('il y a 3 heures')
  })

  it('reads a future time as now and hides a missing one', () => {
    expect(formatTimeAgo('2026-12-26T13:00:00Z', 'en', now)).toBe('now')
    expect(formatTimeAgo('', 'en', now)).toBe('')
    expect(formatTimeAgo('0001-01-01T00:00:00Z', 'en', now)).toBe('')
  })
})
