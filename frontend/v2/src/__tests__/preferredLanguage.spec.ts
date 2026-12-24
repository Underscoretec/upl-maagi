import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import {
  authResponse,
  chooseLanguage,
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
afterEach(() => vi.unstubAllGlobals())

async function reload(path: string, preferred: string) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
  const calls = mockApi({
    'POST /auth/refresh': () =>
      ok(authResponse('agency_dashboard', { preferred_language: preferred })),
    'PUT /users/profile': ok({ preferred_language: 'en' }),
  })
  return { ...(await mountAt(path)), calls }
}

describe('the account language', () => {
  it.each([
    ['fr', '/en/agency', '/fr/agency'],
    ['en', '/fr/agency', '/en/agency'],
    ['', '/fr/agency', '/en/agency'],
  ])('shows a session with preference "%s" in that language', async (preferred, from, to) => {
    await reload(from, preferred)
    expect(router.currentRoute.value.fullPath).toBe(to)
    expect(document.documentElement.lang).toBe(to.slice(1, 3))
  })

  it('does not move the page back after a token renewal', async () => {
    const { auth } = await reload('/en/agency', 'fr')
    await router.push('/en/agency')
    await auth.refresh()
    await router.push('/en/agency/operations/team')
    expect(router.currentRoute.value.params.locale).toBe('en')
  })

  it('saves a choice made in the header menu on the account', async () => {
    const { wrapper, calls } = await reload('/fr/agency', 'fr')
    await chooseLanguage(wrapper, 'en')

    await vi.waitFor(() =>
      expect(calls.find((c) => c.route === 'PUT /users/profile')?.body).toEqual({
        preferred_language: 'en',
      }),
    )
    expect(router.currentRoute.value.fullPath).toBe('/en/agency')
  })
})
