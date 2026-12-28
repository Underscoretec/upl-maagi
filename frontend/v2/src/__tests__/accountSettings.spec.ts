import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises } from '@vue/test-utils'

import { isAccountPhone, profileSchema } from '../features/account/schemas'
import type { ApiAccountProfile } from '../features/account/types'
import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { initialsOf } from '../lib/initials'
import {
  type ApiCall,
  authResponse,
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

const profile: ApiAccountProfile = {
  id: 'user-1',
  email: 'admin@maagi-demo.com',
  first_name: 'Awa',
  last_name: 'Koné',
  phone: '+2250712345678',
  status: 'active',
  last_login_at: '2026-12-21T09:30:00Z',
  created_at: '2026-03-02T08:00:00Z',
  preferred_language: 'en',
}

type Handlers = Parameters<typeof mockApi>[0]

/** Signed in to the agency workspace, with the profile endpoints. */
function signedIn(extra: Handlers = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard')),
    'GET /users/profile': ok(profile),
    'PUT /users/profile': (body) => ok({ ...profile, ...(body as object) }),
    ...extra,
  })
}

const $ = <T extends HTMLElement = HTMLElement>(selector: string) =>
  document.querySelector<T>(selector)

async function find<T extends HTMLElement = HTMLElement>(selector: string): Promise<T> {
  return vi.waitFor(() => {
    const el = $<T>(selector)
    if (!el) throw new Error(`${selector} not found`)
    return el
  })
}

/** Type into a field of the dialog (teleported to <body>, outside the app wrapper). */
function type(input: HTMLInputElement, value: string) {
  return new DOMWrapper(input).setValue(value)
}

const formErrors = () =>
  [...document.querySelectorAll('[data-testid="account-dialog"] [data-slot="form-message"]')].map(
    (m) => m.textContent?.trim(),
  )
const callsTo = (calls: ApiCall[], route: string) => calls.filter((c) => c.route === route)

async function openAccountSettings(wrapper: Awaited<ReturnType<typeof mountAt>>['wrapper']) {
  await wrapper.get('button[aria-label="Account menu"]').trigger('keydown', { key: 'Enter' })
  await flushPromises()
  ;(await find('[data-testid="account-settings"]')).click()
  return find('[data-testid="account-dialog"]')
}

describe('account helpers', () => {
  it('takes up to two initials', () => {
    expect(initialsOf('Awa Koné')).toBe('AK')
    expect(initialsOf('  awa  marie koné ')).toBe('AM')
    expect(initialsOf('')).toBe('?')
    expect(initialsOf(undefined)).toBe('?')
  })

  it('accepts the phone numbers the backend accepts (10 to 15 of "+" and digits)', () => {
    expect(isAccountPhone('+225 07 12 34 56 78')).toBe(true)
    expect(isAccountPhone('0712345678')).toBe(true)
    expect(isAccountPhone('071234567')).toBe(false)
    expect(isAccountPhone('+1234567890123456')).toBe(false)
    expect(isAccountPhone('07 12 ab 56')).toBe(false)
  })

  it('needs a phone only when one is saved (the backend cannot remove it)', () => {
    const base = { firstName: 'Awa', lastName: 'Koné' }
    expect(profileSchema(() => false).safeParse({ ...base, phone: '' }).success).toBe(true)
    expect(
      profileSchema(() => true)
        .safeParse({ ...base, phone: '' })
        .error?.issues.map((i) => i.message),
    ).toEqual(['account.validation.phoneRequired'])
  })
})

describe('account settings dialog', () => {
  it('opens from the avatar menu with the account details', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency')
    const dialog = await openAccountSettings(wrapper)

    expect(dialog.textContent).toContain('Account settings')
    expect($('[data-testid="account-name"]')?.textContent).toBe('Awa Koné')
    const firstName = await find<HTMLInputElement>('input[autocomplete="given-name"]')
    expect(firstName.value).toBe('Awa')
    // The phone field shows the number as Côte d'Ivoire writes it, with its country picked.
    expect(
      $<HTMLInputElement>('input[autocomplete="tel-national"]')?.value.replace(/\s/g, ''),
    ).toBe('0712345678')

    ;(await find('[data-testid="account-tab-account"]')).dispatchEvent(
      new MouseEvent('mousedown', { bubbles: true }),
    )
    const details = await find('[data-testid="account-details"]')
    expect(details.textContent).toContain('Agency Administrator')
    expect(details.textContent).toContain('MAAGI Demo Company')
    expect(details.textContent).toContain('Dec 21, 2026')
  })

  it('saves the name and shows it at once', async () => {
    const calls = signedIn()
    const { wrapper, auth } = await mountAt('/en/agency')
    await openAccountSettings(wrapper)

    const save = await find<HTMLButtonElement>('[data-testid="account-profile-save"]')
    expect(save.disabled).toBe(true)

    await type(await find<HTMLInputElement>('input[autocomplete="given-name"]'), 'Awa Marie')
    await flushPromises()
    expect(save.disabled).toBe(false)
    save.click()

    await find('[data-testid="account-profile-saved"]')
    expect(callsTo(calls, 'PUT /users/profile')[0]?.body).toEqual({
      first_name: 'Awa Marie',
      last_name: 'Koné',
      phone: '+2250712345678',
    })
    expect(auth.user?.fullName).toBe('Awa Marie Koné')
    expect($('[data-testid="account-name"]')?.textContent).toBe('Awa Marie Koné')
  })

  it('checks the phone before saving', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt('/en/agency')
    await openAccountSettings(wrapper)

    const phone = await find<HTMLInputElement>('input[autocomplete="tel-national"]')
    await type(phone, '12345')
    await flushPromises()
    ;(await find('[data-testid="account-profile-save"]')).click()
    await vi.waitFor(() =>
      expect(formErrors()).toEqual([
        'Enter a phone number of 10 to 15 digits, e.g. +225 07 12 34 56 78.',
      ]),
    )

    await type(phone, '')
    await vi.waitFor(() =>
      expect(formErrors()).toEqual([
        'Enter a phone number. A saved number can be changed but not removed.',
      ]),
    )
    expect(callsTo(calls, 'PUT /users/profile')).toEqual([])
  })

  it('reports a failed save and keeps the edits', async () => {
    signedIn({ 'PUT /users/profile': [500, { error: 'Failed to update user profile' }] })
    const { wrapper } = await mountAt('/en/agency')
    await openAccountSettings(wrapper)

    const lastName = await find<HTMLInputElement>('input[autocomplete="family-name"]')
    await type(lastName, 'Kone')
    await flushPromises()
    ;(await find('[data-testid="account-profile-save"]')).click()

    const error = await find('[data-testid="account-profile-error"]')
    expect(error.textContent).toContain('could not be saved')
    expect(lastName.value).toBe('Kone')
  })

  it('asks before closing with unsaved changes', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency')
    await openAccountSettings(wrapper)

    await type(await find<HTMLInputElement>('input[autocomplete="given-name"]'), 'Changed')
    await flushPromises()
    ;(await find('[data-testid="account-dialog"] [data-slot="dialog-close"]')).click()

    const confirm = await find('[data-testid="confirm-action"]')
    expect(confirm.textContent).toContain('will be lost')
    expect($('[data-testid="account-dialog"]')).not.toBeNull()

    ;(await find('[data-testid="confirm-action-confirm"]')).click()
    await vi.waitFor(() => expect($('[data-testid="account-dialog"]')).toBeNull())
  })

  it('switches the language and saves it to the account', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt('/en/agency')
    await openAccountSettings(wrapper)

    ;(await find('[data-testid="account-tab-preferences"]')).dispatchEvent(
      new MouseEvent('mousedown', { bubbles: true }),
    )
    ;(await find('[data-testid="account-language-fr"]')).click()

    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/fr/agency'))
    await vi.waitFor(() =>
      expect(callsTo(calls, 'PUT /users/profile')[0]?.body).toEqual({ preferred_language: 'fr' }),
    )
    await vi.waitFor(() =>
      expect($('[data-testid="account-dialog"]')?.textContent).toContain('Paramètres du compte'),
    )
  })

  it('offers a retry when the details cannot be loaded', async () => {
    signedIn({ 'GET /users/profile': fail(503, 'server_error') })
    const { wrapper } = await mountAt('/en/agency')
    await openAccountSettings(wrapper)

    const error = await find('[data-testid="account-load-error"]')
    expect(error.textContent).toContain('could not be loaded')
  })
})
