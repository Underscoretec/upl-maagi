/**
 * The API answers 403 tenant_suspended / tenant_inactive on every request once the
 * user's organization is suspended or deactivated: the client signs the user out and
 * sends them to the login page with the reason.
 */
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { createApiClient, isTenantNotActiveCode, MAAGIApiError } from '@/services/apiClient'

// axios is mocked globally (src/test/setup.ts): take the error handler the client registers
// and hand it the error a 403 response produces.
const answer = (status: number, data: unknown) => {
  const client = createApiClient()
  const onError = vi.mocked(client.interceptors.response.use).mock.calls[0][1] as (e: unknown) => Promise<unknown>
  return onError({ response: { status, data }, config: { url: '/agency/overview' } })
}

describe('organization suspended or deactivated', () => {
  beforeEach(() => {
    // localStorage is a mock (src/test/setup.ts): assert on what the client removes.
    vi.mocked(localStorage.removeItem).mockClear()
    Object.defineProperty(window, 'location', {
      value: { pathname: '/agency/overview', href: '/agency/overview' },
      writable: true,
    })
  })

  it.each(['tenant_suspended', 'tenant_inactive'])('signs out and sends the user to login on %s', async (code) => {
    await expect(answer(403, { code })).rejects.toBeInstanceOf(MAAGIApiError)

    expect(localStorage.removeItem).toHaveBeenCalledWith('maagi_access_token')
    expect(localStorage.removeItem).toHaveBeenCalledWith('maagi_refresh_token')
    expect(window.location.href).toBe(`/login?reason=${code}`)
  })

  it('leaves the session alone on other 403s', async () => {
    await expect(answer(403, { code: 'forbidden' })).rejects.toBeInstanceOf(MAAGIApiError)

    expect(localStorage.removeItem).not.toHaveBeenCalled()
    expect(window.location.href).toBe('/agency/overview')
  })

  it('recognises only the two organization codes', () => {
    expect(isTenantNotActiveCode('tenant_suspended')).toBe(true)
    expect(isTenantNotActiveCode('tenant_inactive')).toBe(true)
    expect(isTenantNotActiveCode('forbidden')).toBe(false)
    expect(isTenantNotActiveCode(undefined)).toBe(false)
  })
})
