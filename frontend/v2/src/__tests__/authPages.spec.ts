import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import {
  acceptInvitationSchema,
  forgotPasswordSchema,
  resetPasswordSchema,
} from '../features/auth/schemas'
import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import type { ApiInvitationDetails } from '../features/auth/types'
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

type Wrapper = Awaited<ReturnType<typeof mountAt>>['wrapper']

const messages = (result: { error?: { issues: { message: string }[] } }) =>
  result.error?.issues.map((issue) => issue.message)
const errorsOn = (wrapper: Wrapper) =>
  wrapper.findAll('[data-slot="form-message"]').map((m) => m.text())
const callsTo = (calls: ApiCall[], route: string) => calls.filter((c) => c.route === route)

async function submit(wrapper: Wrapper) {
  await wrapper.get('form').trigger('submit')
  await flushPromises()
}

async function setPasswords(wrapper: Wrapper, password: string, confirm = password) {
  const fields = wrapper.findAll('input[autocomplete="new-password"]')
  await fields[0]!.setValue(password)
  await fields[1]!.setValue(confirm)
}

describe('password and invitation schemas', () => {
  it('requires a valid email to reset a password, trimmed', () => {
    expect(messages(forgotPasswordSchema.safeParse({ email: ' ' }))).toEqual([
      'auth.validation.emailRequired',
    ])
    expect(messages(forgotPasswordSchema.safeParse({ email: 'nope' }))).toEqual([
      'auth.validation.emailInvalid',
    ])
    expect(forgotPasswordSchema.parse({ email: ' awa@agency.com ' })).toEqual({
      email: 'awa@agency.com',
    })
  })

  it('asks for 8 characters at least, 72 bytes at most, typed twice', () => {
    expect(
      messages(resetPasswordSchema.safeParse({ password: 'short', confirmPassword: 'short' })),
    ).toEqual(['auth.validation.passwordTooShort'])
    // 25 three-byte characters: 25 characters, 75 bytes (bcrypt refuses more than 72).
    const long = '€'.repeat(25)
    expect(
      messages(resetPasswordSchema.safeParse({ password: long, confirmPassword: long })),
    ).toEqual(['auth.validation.passwordTooLong'])
    expect(
      resetPasswordSchema.safeParse({ password: 'long enough', confirmPassword: 'different' }).error
        ?.issues,
    ).toMatchObject([{ message: 'auth.validation.passwordMismatch', path: ['confirmPassword'] }])
    expect(
      resetPasswordSchema.safeParse({ password: 'long enough', confirmPassword: 'long enough' })
        .success,
    ).toBe(true)
  })

  it('requires both names to create an account from an invitation', () => {
    const result = acceptInvitationSchema.safeParse({
      firstName: ' ',
      lastName: '',
      password: 'long enough',
      confirmPassword: 'long enough',
    })
    expect(messages(result)).toEqual([
      'auth.validation.firstNameRequired',
      'auth.validation.lastNameRequired',
    ])
  })
})

describe('forgot password page', () => {
  it('sends the reset link and answers the same whoever asks', async () => {
    const calls = mockApi({
      'POST /auth/forgot-password': ok({ message: 'If an account exists…' }),
    })
    const { wrapper } = await mountAt('/en/forgot-password')

    await submit(wrapper)
    await vi.waitFor(() => expect(errorsOn(wrapper)).toEqual(['Enter your email address.']))

    await wrapper.get('input[type="email"]').setValue('awa@agency.com')
    await submit(wrapper)

    await vi.waitFor(() => wrapper.get('[data-testid="forgot-sent"]'))
    expect(wrapper.text()).toContain('If an account uses awa@agency.com')
    expect(callsTo(calls, 'POST /auth/forgot-password')[0]?.body).toEqual({
      email: 'awa@agency.com',
    })
  })

  it('reports a network error and keeps the form', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    const { wrapper } = await mountAt('/en/forgot-password')

    await wrapper.get('input[type="email"]').setValue('awa@agency.com')
    await submit(wrapper)

    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="forgot-error"]').text()).toContain("Can't reach MAAGI"),
    )
    expect(wrapper.find('[data-testid="forgot-sent"]').exists()).toBe(false)
  })

  it('is reached from the password step with the email filled in, not in the URL', async () => {
    mockApi({ 'POST /auth/discover': ok(discovered()) })
    const { wrapper } = await mountAt('/en/login')

    await wrapper.get('input[autocomplete="username"]').setValue('admin@maagi-demo.com')
    await submit(wrapper)
    await vi.waitFor(() => wrapper.get('[data-testid="forgot-password"]'))
    await wrapper.get('[data-testid="forgot-password"]').trigger('click')

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('forgot-password'))
    expect(router.currentRoute.value.fullPath).toBe('/en/forgot-password')
    await vi.waitFor(() =>
      expect((wrapper.get('input[type="email"]').element as HTMLInputElement).value).toBe(
        'admin@maagi-demo.com',
      ),
    )
  })
})

describe('reset password page', () => {
  it('says the link is dead when there is no token', async () => {
    const calls = mockApi({})
    const { wrapper } = await mountAt('/en/reset-password')
    expect(wrapper.find('[data-testid="reset-invalid"]').exists()).toBe(true)
    expect(calls).toEqual([])
  })

  it('says the link is dead when the API finds it invalid', async () => {
    mockApi({
      'GET /auth/reset-password/validate': ok({ valid: false, message: 'expired' }),
    })
    const { wrapper } = await mountAt('/en/reset-password?token=old')
    await vi.waitFor(() => wrapper.get('[data-testid="reset-invalid"]'))
    expect(wrapper.text()).toContain('This reset link no longer works')
  })

  it('sets the new password, then offers to sign in', async () => {
    const calls = mockApi({
      'GET /auth/reset-password/validate': ok({ valid: true, masked_email: 'a***@agency.com' }),
      'POST /auth/reset-password': ok({ success: true, message: 'done' }),
    })
    const { wrapper } = await mountAt('/en/reset-password?token=tok-1')

    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="auth-description"]').text()).toBe(
        'For the account a***@agency.com.',
      ),
    )
    expect(callsTo(calls, 'GET /auth/reset-password/validate')[0]?.query).toEqual({
      token: 'tok-1',
    })

    await setPasswords(wrapper, 'a new password', 'another one')
    await submit(wrapper)
    await vi.waitFor(() => expect(errorsOn(wrapper)).toEqual(["The passwords don't match."]))
    expect(callsTo(calls, 'POST /auth/reset-password')).toEqual([])

    await setPasswords(wrapper, 'a new password')
    await submit(wrapper)
    await vi.waitFor(() => wrapper.get('[data-testid="reset-done"]'))
    expect(callsTo(calls, 'POST /auth/reset-password')[0]?.body).toEqual({
      token: 'tok-1',
      new_password: 'a new password',
    })
  })

  it('switches to the dead-link state when the reset answers 400', async () => {
    mockApi({
      'GET /auth/reset-password/validate': ok({ valid: true, masked_email: 'a***@agency.com' }),
      'POST /auth/reset-password': [400, { error: 'Bad Request', message: 'Token already used' }],
    })
    const { wrapper } = await mountAt('/en/reset-password?token=tok-1')
    await vi.waitFor(() => wrapper.get('form'))

    await setPasswords(wrapper, 'a new password')
    await submit(wrapper)
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="reset-invalid"]').exists()).toBe(true),
    )
    expect(wrapper.find('form').exists()).toBe(false)
  })
})

function invitation(overrides: Partial<ApiInvitationDetails> = {}): ApiInvitationDetails {
  return {
    id: 'inv-1',
    email: 'kofi@agency.com',
    role: 'agency_manager',
    role_name: 'Agency Manager',
    organization_name: 'Abidjan Homes',
    inviter_name: 'Awa Koné',
    expires_at: '2027-01-05T00:00:00Z',
    status: 'pending',
    existing_user: false,
    requires_auth: false,
    party_type: 'staff',
    ...overrides,
  }
}

describe('accept invitation page', () => {
  it('creates the account and opens the workspace', async () => {
    const calls = mockApi({
      'GET /invitations/validate': ok(invitation({ first_name: 'Kofi' })),
      'POST /invitations/accept': ok({
        user: { id: 'u-2', email: 'kofi@agency.com', tenant_id: 'tenant-1' },
        access_token: 'accept-access',
        refresh_token: 'accept-refresh',
      }),
      'POST /auth/refresh': (body) =>
        (body as { refresh_token?: string }).refresh_token === 'accept-refresh'
          ? ok(authResponse('agency_dashboard', { email: 'kofi@agency.com', first_name: 'Kofi' }))
          : fail(401, 'unauthorized'),
    })
    const { wrapper, auth } = await mountAt('/en/invitations/accept?token=inv-tok')

    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="auth-description"]').text()).toBe(
        'Awa Koné invited you to join Abidjan Homes as Agency Manager.',
      ),
    )
    expect(wrapper.text()).toContain('This invitation expires on Jan 5, 2027.')
    expect(
      (wrapper.get('[data-testid="invitation-email"]').element as HTMLInputElement).value,
    ).toBe('kofi@agency.com')
    const firstName = wrapper.get('input[autocomplete="given-name"]')
    expect((firstName.element as HTMLInputElement).value).toBe('Kofi')

    await submit(wrapper)
    await vi.waitFor(() =>
      expect(errorsOn(wrapper)).toEqual([
        'Enter your last name.',
        'Use at least 8 characters.',
        'Type the password again.',
      ]),
    )

    await wrapper.get('input[autocomplete="family-name"]').setValue('Mensah')
    await setPasswords(wrapper, 'a long password')
    await submit(wrapper)

    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/en/agency'))
    expect(callsTo(calls, 'POST /invitations/accept')[0]?.body).toEqual({
      token: 'inv-tok',
      first_name: 'Kofi',
      last_name: 'Mensah',
      password: 'a long password',
    })
    expect(auth.user?.email).toBe('kofi@agency.com')
    expect(localStorage.getItem(REFRESH_TOKEN_KEY)).toMatch(/^refresh-/)
  })

  it('lets an existing account join with the token alone, then sign in', async () => {
    const calls = mockApi({
      'GET /invitations/validate': ok(invitation({ existing_user: true })),
      'POST /invitations/accept': ok({
        user: { id: 'u-2', email: 'kofi@agency.com', tenant_id: 'tenant-0' },
        access_token: 'a',
        refresh_token: 'r',
      }),
    })
    const { wrapper, auth } = await mountAt('/en/invitations/accept?token=inv-tok')

    await vi.waitFor(() => wrapper.get('[data-testid="invitation-join"]'))
    expect(wrapper.find('input[autocomplete="new-password"]').exists()).toBe(false)
    await wrapper.get('[data-testid="invitation-join-button"]').trigger('click')
    await flushPromises()

    await vi.waitFor(() => wrapper.get('[data-testid="invitation-done"]'))
    expect(callsTo(calls, 'POST /invitations/accept')[0]?.body).toEqual({ token: 'inv-tok' })
    // Those tokens may be for the person's other agency: not used.
    expect(auth.isAuthenticated).toBe(false)
    expect(localStorage.getItem(REFRESH_TOKEN_KEY)).toBeNull()

    await wrapper.get('[data-testid="invitation-sign-in"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/en/login'))
    await vi.waitFor(() =>
      expect(
        (wrapper.get('input[autocomplete="username"]').element as HTMLInputElement).value,
      ).toBe('kofi@agency.com'),
    )
  })

  it('sends an account without a password to set one after joining', async () => {
    mockApi({
      'GET /invitations/validate': ok(invitation({ existing_user: true, requires_auth: true })),
      'POST /invitations/accept': ok({ user: {}, access_token: 'a', refresh_token: 'r' }),
    })
    const { wrapper } = await mountAt('/en/invitations/accept?token=inv-tok')
    await vi.waitFor(() => wrapper.get('[data-testid="invitation-join-button"]'))
    await wrapper.get('[data-testid="invitation-join-button"]').trigger('click')

    await vi.waitFor(() => wrapper.get('[data-testid="invitation-set-password"]'))
    expect(wrapper.text()).toContain('Your account has no password yet')
  })

  it.each([
    ['unknown', 404],
    ['expired, accepted or revoked', 422],
  ])('says a %s invitation cannot be used', async (_, status) => {
    mockApi({
      'GET /invitations/validate': [status, { error: 'x', message: 'invitation has expired' }],
    })
    const { wrapper } = await mountAt('/en/invitations/accept?token=inv-tok')
    await vi.waitFor(() => wrapper.get('[data-testid="invitation-invalid"]'))
    expect(wrapper.text()).toContain('Ask your agency administrator to send a new one.')
  })

  it('switches to the dead-link state when the invitation dies before accepting', async () => {
    mockApi({
      'GET /invitations/validate': ok(invitation({ existing_user: true })),
      'POST /invitations/accept': [422, { error: 'x', message: 'invitation has been revoked' }],
    })
    const { wrapper } = await mountAt('/en/invitations/accept?token=inv-tok')
    await vi.waitFor(() => wrapper.get('[data-testid="invitation-join-button"]'))
    await wrapper.get('[data-testid="invitation-join-button"]').trigger('click')
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="invitation-invalid"]').exists()).toBe(true),
    )
    expect(wrapper.find('[data-testid="invitation-join"]').exists()).toBe(false)
  })

  it("explains the agency's team-member limit", async () => {
    mockApi({
      'GET /invitations/validate': ok(invitation({ existing_user: true })),
      'POST /invitations/accept': fail(409, 'entitlement.quota_exceeded'),
    })
    const { wrapper } = await mountAt('/en/invitations/accept?token=inv-tok')
    await vi.waitFor(() => wrapper.get('[data-testid="invitation-join-button"]'))
    await wrapper.get('[data-testid="invitation-join-button"]').trigger('click')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="invitation-error"]').text()).toContain('team-member limit'),
    )
  })

  it('offers a retry when the invitation cannot be checked', async () => {
    mockApi({ 'GET /invitations/validate': [503, { error: 'unavailable' }] })
    const { wrapper } = await mountAt('/en/invitations/accept?token=inv-tok')
    await vi.waitFor(() => wrapper.get('[data-testid="invitation-load-error"]'))
    expect(wrapper.text()).toContain('Try again')
  })

  it('asks someone signed in as another person to sign out first', async () => {
    localStorage.setItem(REFRESH_TOKEN_KEY, 'stored')
    const calls = mockApi({
      'POST /auth/refresh': ok(authResponse('agency_dashboard')),
      'POST /auth/logout': ok({}),
      'GET /invitations/validate': ok(invitation()),
    })
    const { wrapper, auth } = await mountAt('/en/invitations/accept?token=inv-tok')

    await vi.waitFor(() => wrapper.get('[data-testid="invitation-other-account"]'))
    expect(wrapper.text()).toContain(
      "You're signed in as admin@maagi-demo.com, but this invitation is for kofi@agency.com.",
    )

    await wrapper.get('[data-testid="invitation-sign-out"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="invitation-signup"]'))
    expect(auth.isAuthenticated).toBe(false)
    expect(callsTo(calls, 'POST /auth/logout')).toHaveLength(1)
    expect(router.currentRoute.value.name).toBe('invitation-accept')
  })

  it('opens in French, and takes the language from ?lang= on a link without one', async () => {
    mockApi({ 'GET /invitations/validate': ok(invitation()) })
    const { wrapper } = await mountAt('/invitations/accept?token=inv-tok&lang=fr')

    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/fr/invitations/accept?lang=fr'),
    )
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="auth-description"]').text()).toBe(
        'Awa Koné vous invite à rejoindre Abidjan Homes en tant que Agency Manager.',
      ),
    )
    expect(wrapper.text()).toContain('Créer mon compte')
  })

  it('takes the token out of the address bar and still accepts with it', async () => {
    const calls = mockApi({
      'GET /invitations/validate': ok(invitation({ existing_user: true })),
      'POST /invitations/accept': ok({ user: {}, access_token: 'a', refresh_token: 'r' }),
    })
    const { wrapper } = await mountAt('/en/invitations/accept?token=inv-tok')

    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/invitations/accept'),
    )
    expect(window.location.search).toBe('')
    expect(window.history.state.invitationToken).toBe('inv-tok')

    // A language switch keeps it, for the new history entry too.
    await router.push({ name: 'invitation-accept', params: { locale: 'fr' } })
    await vi.waitFor(() => expect(window.history.state.invitationToken).toBe('inv-tok'))

    await vi.waitFor(() => wrapper.get('[data-testid="invitation-join-button"]'))
    await wrapper.get('[data-testid="invitation-join-button"]').trigger('click')
    await vi.waitFor(() =>
      expect(callsTo(calls, 'POST /invitations/accept')[0]?.body).toEqual({ token: 'inv-tok' }),
    )
  })

  it.each(['/invitation/accept', '/rental/invitations/accept'])(
    'still opens a link to %s from an older email',
    async (path) => {
      mockApi({ 'GET /invitations/validate': ok(invitation()) })
      const { wrapper } = await mountAt(`${path}?token=inv-tok&lang=fr`)

      await vi.waitFor(() => wrapper.get('[data-testid="invitation-signup"]'))
      expect(router.currentRoute.value.name).toBe('invitation-accept')
      expect(router.currentRoute.value.params.locale).toBe('fr')
    },
  )

  it.each([
    ['both names', 'Koné', true],
    ['only a first name', '', false],
  ])('locks the names the agency gave only with %s', async (_, last, locked) => {
    mockApi({
      'GET /invitations/validate': ok(invitation({ first_name: 'Awa', last_name: last })),
    })
    const { wrapper } = await mountAt('/en/invitations/accept?token=inv-tok')

    await vi.waitFor(() => wrapper.get('[data-testid="invitation-signup"]'))
    const first = wrapper.get('input[autocomplete="given-name"]')
    expect((first.element as HTMLInputElement).value).toBe('Awa')
    expect(first.attributes('readonly') !== undefined).toBe(locked)
  })
})
