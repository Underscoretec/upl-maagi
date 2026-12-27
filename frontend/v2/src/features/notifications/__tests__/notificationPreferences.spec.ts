import { flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { authResponse, fail, mockApi, mountAt, ok } from '@/__tests__/helpers'
import { toPreferences } from '../preferences'

const SAVED = {
  id: 'p1',
  user_id: 'u1',
  tenant_id: 't1',
  email_enabled: true,
  sms_enabled: false,
  daily_digest: false,
  secret_flag: true,
  quiet_hours_start: '22:00',
}

function session(overrides: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem('maagi.refresh', 'refresh-token')
  return mockApi({
    'POST /auth/refresh': ok(authResponse()),
    'GET /notifications/unread-count': ok({ unread_count: 0 }),
    'GET /notifications': ok({ items: [] }),
    'GET /notifications/preferences': ok(SAVED),
    'PUT /notifications/preferences': ok({}),
    'POST /notifications/preferences/reset': ok({}),
    ...overrides,
  })
}

const find = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)
async function click(id: string) {
  await vi.waitFor(() => expect(find(id)).not.toBeNull())
  find(id)!.click()
  await flushPromises()
}
async function open() {
  await mountAt('/en/agency/notifications')
  await click('notifications-preferences')
}

afterEach(() => {
  vi.unstubAllGlobals()
  localStorage.clear()
})

describe('notification preferences', () => {
  it('keeps unknown fields and drops the ones the server owns', () => {
    const { values, fields } = toPreferences(SAVED)
    expect(Object.keys(values)).toEqual(['email_enabled', 'sms_enabled', 'daily_digest'])
    expect(fields).toMatchObject({ secret_flag: true, quiet_hours_start: '22:00' })
    expect(fields).not.toHaveProperty('user_id')
    expect(fields).not.toHaveProperty('tenant_id')
  })

  it('shows only named switches and saves the whole set', async () => {
    const calls = session()
    await open()
    await vi.waitFor(() => expect(find('preference-email_enabled')).not.toBeNull())
    expect(find('preference-secret_flag')).toBeNull()
    expect((find('preferences-save') as HTMLButtonElement).disabled).toBe(true)

    await click('preference-sms_enabled')
    await vi.waitFor(() =>
      expect((find('preferences-save') as HTMLButtonElement).disabled).toBe(false),
    )
    await click('preferences-save')
    await vi.waitFor(() => expect(find('preferences-dialog')).toBeNull())
    expect(calls.find((c) => c.route === 'PUT /notifications/preferences')!.body).toEqual({
      email_enabled: true,
      sms_enabled: true,
      daily_digest: false,
      secret_flag: true,
      quiet_hours_start: '22:00',
    })
  })

  it('asks before restoring the defaults', async () => {
    const calls = session()
    await open()
    await click('preferences-reset')
    const reset = () => calls.filter((c) => c.route === 'POST /notifications/preferences/reset')
    expect(reset()).toHaveLength(0)
    await click('confirm-action-confirm')
    await vi.waitFor(() => expect(reset()).toHaveLength(1))
  })

  it('stays open and says so when saving fails', async () => {
    session({ 'PUT /notifications/preferences': fail(500, 'server_error') })
    await open()
    await click('preference-sms_enabled')
    await click('preferences-save')
    await vi.waitFor(() => expect(document.body.textContent).toContain('could not be saved'))
    expect(find('preferences-dialog')).not.toBeNull()
  })

  it('offers to create preferences that do not exist yet', async () => {
    session({ 'GET /notifications/preferences': fail(404, 'not_found') })
    await open()
    await vi.waitFor(() => expect(find('preferences-create')).not.toBeNull())
  })
})
