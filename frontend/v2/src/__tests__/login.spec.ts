import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { authErrorKey } from '../features/auth/errors'
import { identifierSchema, passwordSchema } from '../features/auth/schemas'
import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { networkError, toApiError } from '../lib/api/errors'
import {
  type ApiCall,
  authResponse,
  discovered,
  fail,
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

describe('login schemas', () => {
  const messages = (result: { error?: { issues: { message: string }[] } }) =>
    result.error?.issues.map((issue) => issue.message)

  it('requires an identifier', () => {
    expect(messages(identifierSchema.safeParse({ identifier: '  ' }))).toEqual([
      'auth.validation.identifierRequired',
    ])
  })

  it('accepts an email or a phone number, trimmed', () => {
    expect(identifierSchema.parse({ identifier: ' admin@maagi-demo.com ' })).toEqual({
      identifier: 'admin@maagi-demo.com',
    })
    expect(identifierSchema.safeParse({ identifier: '+225 07 12 34 56 78' }).success).toBe(true)
  })

  it('rejects anything else', () => {
    expect(messages(identifierSchema.safeParse({ identifier: 'nope' }))).toEqual([
      'auth.validation.identifierInvalid',
    ])
    expect(identifierSchema.safeParse({ identifier: '12345' }).success).toBe(false)
  })

  it('requires a password', () => {
    expect(messages(passwordSchema.safeParse({ password: '' }))).toEqual([
      'auth.validation.passwordRequired',
    ])
  })
})

describe('authErrorKey', () => {
  it('maps known codes, statuses and the rest', () => {
    expect(authErrorKey(toApiError(401, { code: 'invalid_credentials' }))).toBe(
      'auth.errors.invalid_credentials',
    )
    expect(authErrorKey(toApiError(403, { code: 'tenant_suspended' }))).toBe(
      'auth.errors.tenant_suspended',
    )
    expect(authErrorKey(toApiError(429, {}))).toBe('auth.errors.rate_limited')
    expect(authErrorKey(toApiError(401, {}))).toBe('auth.errors.invalid_credentials')
    expect(authErrorKey(toApiError(502, {}))).toBe('auth.errors.server_error')
    expect(authErrorKey(networkError(new TypeError('offline')))).toBe('auth.errors.network_error')
    expect(authErrorKey(new Error('boom'))).toBe('auth.errors.unknown')
  })
})

/** The last sign-in request (the agency workspace also loads its brand). */
const lastLogin = (calls: ApiCall[]) => calls.filter((c) => c.route === 'POST /auth/login').pop()

describe('login page', () => {
  type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']

  const errorsOn = (wrapper: Wrapper) =>
    wrapper.findAll('[data-slot="form-message"]').map((m) => m.text())

  // Validation and API calls are async: wait for the expected state, don't count ticks.
  async function submit(wrapper: Wrapper) {
    await wrapper.get('form').trigger('submit')
    await flushPromises()
  }

  /** Fill step 1 and wait until the flow has moved on from it. */
  async function enterIdentifier(wrapper: Wrapper, value = 'admin@maagi-demo.com') {
    await wrapper.get('input[autocomplete="username"]').setValue(value)
    await submit(wrapper)
    await vi.waitFor(() =>
      expect(
        wrapper.find('input[inputmode="email"]').exists() &&
          !wrapper.find('[data-testid="login-error"]').exists(),
      ).toBe(false),
    )
  }

  async function enterPassword(wrapper: Wrapper, value = 'password123') {
    await vi.waitFor(() => wrapper.get('input[autocomplete="current-password"]'))
    await wrapper.get('input[autocomplete="current-password"]').setValue(value)
    await submit(wrapper)
  }

  it('shows translated errors on an empty submit, and re-translates them', async () => {
    const { wrapper } = await mountAt('/en/login')
    await submit(wrapper)
    await vi.waitFor(() =>
      expect(errorsOn(wrapper)).toEqual(['Enter your email address or phone number.']),
    )

    await wrapper.get('button[lang="fr"]').trigger('click')
    await flushPromises()
    await vi.waitFor(() =>
      expect(errorsOn(wrapper)).toEqual([
        'Saisissez votre adresse e-mail ou votre numéro de téléphone.',
      ]),
    )
  })

  it('signs in with email and password and opens the agency workspace', async () => {
    const calls = mockApi({
      'POST /auth/discover': ok(discovered()),
      'POST /auth/login': ok(authResponse('agency_dashboard')),
    })
    const { wrapper, auth } = await mountAt('/en/login')

    await enterIdentifier(wrapper)
    expect(wrapper.get('[data-testid="signing-in-as"]').text()).toBe('admin@maagi-demo.com')
    await enterPassword(wrapper)

    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/en/agency'))
    const authCalls = calls.filter((c) => c.route.startsWith('POST /auth/'))
    expect(authCalls.map((c) => c.route)).toEqual(['POST /auth/discover', 'POST /auth/login'])
    expect(authCalls[1]?.body).toEqual({ email: 'admin@maagi-demo.com', password: 'password123' })
    expect(auth.isAuthenticated).toBe(true)
    expect(localStorage.getItem(REFRESH_TOKEN_KEY)).toMatch(/^refresh-/)
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="workspace-welcome"]').text()).toBe('Welcome, Awa Koné'),
    )
  })

  it('asks for the agency after a 409, then signs in to it', async () => {
    const agencies = [
      { tenant_id: 'a-1', tenant_name: 'Abidjan Homes', user_role: 'Property Owner' },
      { tenant_id: 'a-2', tenant_name: 'Lagune Immobilier', user_role: 'Property Owner' },
    ]
    const calls = mockApi({
      'POST /auth/discover': ok(discovered()),
      'POST /auth/login': (body) =>
        (body as { tenant_id?: string }).tenant_id === 'a-2'
          ? ok(authResponse('owner_portal'))
          : fail(409, 'tenant_selection_required', { tenants: agencies }),
    })
    const { wrapper } = await mountAt('/en/login')

    await enterIdentifier(wrapper)
    await enterPassword(wrapper)
    await vi.waitFor(() => expect(wrapper.text()).toContain('Lagune Immobilier'))

    const choice = wrapper.findAll('li button').find((b) => b.text().includes('Lagune'))
    await choice!.trigger('click')

    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/en/portal/owner'))
    expect(lastLogin(calls)?.body).toEqual({
      email: 'admin@maagi-demo.com',
      password: 'password123',
      tenant_id: 'a-2',
    })
  })

  it('lets the user choose the agency before the password when discovery lists several', async () => {
    const calls = mockApi({
      'POST /auth/discover': ok(
        discovered([
          { tenant_id: 'a-1', tenant_name: 'Abidjan Homes' },
          { tenant_id: 'a-2', tenant_name: 'Lagune Immobilier' },
        ]),
      ),
      'POST /auth/login': ok(authResponse('financial_dashboard')),
    })
    const { wrapper } = await mountAt('/en/login')

    await enterIdentifier(wrapper)
    expect(wrapper.text()).toContain('Choose an agency')
    await wrapper.findAll('li button')[0]!.trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Abidjan Homes')

    await enterPassword(wrapper)
    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/en/agency'))
    expect((lastLogin(calls)?.body as { tenant_id?: string } | undefined)?.tenant_id).toBe('a-1')
  })

  it('shows the error for wrong credentials and stays on the password step', async () => {
    mockApi({
      'POST /auth/discover': ok(discovered()),
      'POST /auth/login': fail(401, 'invalid_credentials'),
    })
    const { wrapper, auth } = await mountAt('/en/login')

    await enterIdentifier(wrapper)
    await enterPassword(wrapper, 'wrong')

    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="login-error"]').text()).toBe(
        'Incorrect email or password.',
      ),
    )
    expect(wrapper.find('input[autocomplete="current-password"]').exists()).toBe(true)
    expect(auth.isAuthenticated).toBe(false)
    expect(router.currentRoute.value.name).toBe('login')
  })

  it('explains that phone sign-in is not available yet', async () => {
    mockApi({
      'POST /auth/discover': ok({
        identifier_type: 'phone',
        display_name: '+2250***5678',
        available_methods: [{ method: 'sms_otp', enabled: true, display_name: 'SMS Code' }],
        recommended_method: 'sms_otp',
      }),
    })
    const { wrapper } = await mountAt('/en/login')

    await enterIdentifier(wrapper, '+225 07 12 34 56 78')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="login-unsupported"]').exists()).toBe(true),
    )
    expect(wrapper.text()).toContain('coming soon')
  })

  it('reports a network error on the first step', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    const { wrapper } = await mountAt('/en/login')

    await enterIdentifier(wrapper)
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="login-error"]').text()).toContain("Can't reach MAAGI"),
    )
  })

  it('returns to a safe ?redirect= after sign-in, and ignores an external one', async () => {
    mockApi({
      'POST /auth/discover': ok(discovered()),
      'POST /auth/login': ok(authResponse('agency_dashboard')),
    })
    let { wrapper } = await mountAt('/en/login?redirect=%2Ffr%2Fagency')
    await enterIdentifier(wrapper)
    await enterPassword(wrapper)
    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/fr/agency'))

    wrapper.unmount()
    localStorage.clear()
    ;({ wrapper } = await mountAt('/en/login?redirect=%2F%2Fevil.example'))
    await enterIdentifier(wrapper)
    await enterPassword(wrapper)
    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/en/agency'))
  })

  it('says why when the session expired', async () => {
    const { wrapper } = await mountAt('/en/login?reason=expired')
    expect(wrapper.get('[data-testid="login-notice"]').text()).toBe(
      'Your session has expired. Sign in again to continue.',
    )
  })

  it('shows and hides the password', async () => {
    mockApi({ 'POST /auth/discover': ok(discovered()) })
    const { wrapper } = await mountAt('/en/login')
    await enterIdentifier(wrapper)

    await vi.waitFor(() => wrapper.get('button[aria-label="Show password"]'))
    await wrapper.get('button[aria-label="Show password"]').trigger('click')
    expect(wrapper.get('input[autocomplete="current-password"]').attributes('type')).toBe('text')
  })
})
