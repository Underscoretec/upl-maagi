import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { getBankAccountDetails, verifyBankAccount } from '../features/owners/api'
import {
  NUMBER_CHANGE_DAYS,
  REVEAL_SECONDS,
  numberChangedRecently,
} from '../features/owners/composables/useOwnerBankTools'
import { bankAccountFormValues, toUpdateBankAccountPayload } from '../features/owners/payload'
import { bankAccountEditSchema, bankAccountFormSchema } from '../features/owners/schemas'
import type { OwnerBankAccountMasked } from '../features/owners/types'
import { applyBrand } from '../lib/brand'
import {
  authResponse,
  fail,
  mockApi,
  mountAt,
  ok,
  setBrowserLanguages,
  type ApiCall,
} from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

// Invented data (docs/DEVELOPMENT_GUIDE.md §16).
const OWNER = {
  id: 'owner-1',
  created_at: '2026-01-10T09:00:00Z',
  updated_at: '2026-11-04T09:00:00Z',
  company_name: 'SCI Les Palmiers',
  manager_name: 'Awa Koné',
  email: 'palmiers@example.com',
  phone: '+2250700000001',
  owner_type: 'company',
  owner_code: 'P-TEST1',
  status: 'active',
  verification_status: 'pending',
  id_verification_status: 'pending',
  invitation_status: 'none',
  has_linked_user: false,
  properties_count: 1,
  version: 1,
}
const ACCOUNT: OwnerBankAccountMasked = {
  id: 'acc-1',
  owner_id: 'owner-1',
  account_name: 'SCI Les Palmiers',
  account_type: 'bank',
  bank_name: 'Ecobank CI',
  account_number_last4: '4821',
  is_primary: true,
  is_active: true,
  currency: 'XOF',
  is_encrypted: true,
  created_at: '2026-01-10T09:00:00Z',
  updated_at: '2026-01-10T09:00:00Z',
}
const SECOND: OwnerBankAccountMasked = {
  ...ACCOUNT,
  id: 'acc-2',
  bank_name: 'SGCI',
  account_number_last4: '0008',
  is_primary: false,
}
const recently = new Date(Date.now() - 2 * 24 * 60 * 60 * 1000).toISOString()

type Handlers = Parameters<typeof mockApi>[0]

function signedIn(extra: Handlers = {}, permissions = ['*:*']) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /owners/owner-1': ok(OWNER),
    'GET /owners/owner-1/bank-accounts': ok([ACCOUNT]),
    'GET /owners/owner-1/documents': ok({ items: [], total: 0, page: 1, page_size: 20 }),
    'GET /payment-destinations': ok({ items: [], total: 0 }),
    ...extra,
  })
}

const settle = async () => {
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}
const body = () => document.body
const routes = (calls: ApiCall[], route: string) => calls.filter((c) => c.route === route)

async function open(path = '/en/agency/owners/owner-1?tab=bank-accounts') {
  const mounted = await mountAt(path)
  await vi.waitFor(
    () =>
      expect(mounted.wrapper.findAll('[data-testid="owner-bank-row"]').length).toBeGreaterThan(0),
    { timeout: 5000 },
  )
  await settle()
  return mounted
}

/** Open the "…" menu of row `index` (it renders in a portal) and pick an item. */
async function choose(wrapper: VueWrapper, item: string, index = 0) {
  await wrapper
    .findAll('[data-testid="owner-bank-menu"]')
    [index]!.trigger('keydown', { key: 'Enter' })
  await flushPromises()
  const node = body().querySelector<HTMLElement>(`[data-testid="${item}"]`)
  if (!node) throw new Error(`No "${item}" in the menu`)
  node.click()
  await settle()
}
async function menuItems(wrapper: VueWrapper) {
  await wrapper.get('[data-testid="owner-bank-menu"]').trigger('keydown', { key: 'Enter' })
  await flushPromises()
  return [
    ...body().querySelectorAll<HTMLElement>('[data-testid^="owner-bank-"][role="menuitem"]'),
  ].map((node) => node.dataset.testid)
}
/** The eye next to the masked number of row `index`. */
async function eye(wrapper: VueWrapper, index = 0) {
  await wrapper.findAll('[data-testid="owner-bank-eye"]')[index]!.trigger('click')
  await settle()
}
const confirm = async () => {
  body().querySelector<HTMLButtonElement>('[data-testid="confirm-action-confirm"]')!.click()
  await settle()
}
async function type(name: string, value: string) {
  const input = body().querySelector<HTMLInputElement>(`input[name="${name}"]`)!
  input.value = value
  input.dispatchEvent(new Event('input'))
  await settle()
}

describe('bank account badges', () => {
  it('shows Verified and a recent number change from the payment destinations of this owner only', async () => {
    const calls = signedIn({
      'GET /owners/owner-1/bank-accounts': ok([ACCOUNT, SECOND]),
      'GET /payment-destinations': ok({
        items: [
          { id: 'acc-1', payee_type: 'owner', payee_id: 'owner-1', active: true, verified: true },
          {
            id: 'acc-2',
            payee_type: 'owner',
            payee_id: 'owner-1',
            active: true,
            verified: false,
            number_changed_at: recently,
          },
          // Not this owner's: ignored even if the server sent it.
          { id: 'acc-1', payee_type: 'owner', payee_id: 'owner-9', active: true, verified: false },
        ],
        total: 3,
      }),
    })
    const { wrapper } = await open()
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="owner-bank-verified"]')).toHaveLength(1),
    )
    const [first, second] = wrapper.findAll('[data-testid="owner-bank-row"]')
    expect(first!.text()).toContain('Verified')
    expect(second!.find('[data-testid="owner-bank-number-changed"]').exists()).toBe(true)
    expect(routes(calls, 'GET /payment-destinations')[0]?.query).toEqual({
      payee_type: 'owner',
      payee_id: 'owner-1',
    })
  })

  it('still lists the accounts when the badges cannot be read', async () => {
    signedIn({ 'GET /payment-destinations': fail(500, 'server_error') })
    const { wrapper } = await open()
    expect(wrapper.findAll('[data-testid="owner-bank-row"]')).toHaveLength(1)
    expect(wrapper.find('[data-testid="owner-bank-verified"]').exists()).toBe(false)
  })
})

describe('bank account permissions', () => {
  it('offers only edit and delete without the financial permissions, and asks nothing of /payment-destinations', async () => {
    const calls = signedIn({}, ['owners:read', 'owners:write'])
    const { wrapper } = await open()
    expect(await menuItems(wrapper)).toEqual(['owner-bank-edit', 'owner-bank-delete'])
    // No eye without financial:update: the number stays masked.
    expect(wrapper.find('[data-testid="owner-bank-eye"]').exists()).toBe(false)
    expect(routes(calls, 'GET /payment-destinations')).toHaveLength(0)
  })

  it('shows no action at all to a read-only user', async () => {
    signedIn({}, ['owners:read'])
    const { wrapper } = await open()
    expect(wrapper.find('[data-testid="owner-bank-menu"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="owner-bank-eye"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="owner-bank-add"]').exists()).toBe(false)
  })

  it('offers every action to a user with all the permissions', async () => {
    signedIn()
    const { wrapper } = await open()
    expect(wrapper.get('[data-testid="owner-bank-eye"]').attributes('aria-label')).toBe(
      'Show full numbers',
    )
    expect(await menuItems(wrapper)).toEqual([
      'owner-bank-history',
      'owner-bank-edit',
      'owner-bank-verify',
      'owner-bank-delete',
    ])
  })
})

describe('numbers in clear', () => {
  it('shows the numbers of one account on request, only the known fields, and hides them', async () => {
    const calls = signedIn({
      'GET /payment-destinations/acc-1/details': ok({
        id: 'acc-1',
        details: {
          account_number: 'CI0080100123456789012345',
          swift_code: 'ECOCCIAB',
          bank_name: 'Ecobank CI',
          secret_note: 'not shown',
          nested: { a: 1 },
        },
      }),
    })
    const { wrapper } = await open()
    const number = () => wrapper.get('[data-testid="owner-bank-shown-number"]').text()
    expect(number()).toBe('•••• 4821')
    // Nothing is asked before the eye is clicked.
    expect(routes(calls, 'GET /payment-destinations/acc-1/details')).toHaveLength(0)

    await eye(wrapper)
    // The full number takes the place of the masked one, next to the eye.
    await vi.waitFor(() => expect(number()).toBe('CI0080100123456789012345'))
    expect(wrapper.get('[data-testid="owner-bank-eye"]').attributes('aria-pressed')).toBe('true')
    const shown = wrapper.get('[data-testid="owner-bank-revealed"]').text()
    expect(shown).toContain('ECOCCIAB')
    expect(shown).not.toContain('not shown')
    expect(routes(calls, 'GET /payment-destinations/acc-1/details')).toHaveLength(1)

    await eye(wrapper)
    expect(number()).toBe('•••• 4821')
    expect(wrapper.find('[data-testid="owner-bank-revealed"]').exists()).toBe(false)
    expect(routes(calls, 'GET /payment-destinations/acc-1/details')).toHaveLength(1)
  })

  it(`hides the numbers on their own after ${REVEAL_SECONDS} seconds`, async () => {
    signedIn({
      'GET /payment-destinations/acc-1/details': ok({
        id: 'acc-1',
        details: { account_number: '123456789' },
      }),
    })
    const { wrapper } = await open()
    const timers = vi.spyOn(globalThis, 'setTimeout')
    await eye(wrapper)
    const number = () => wrapper.get('[data-testid="owner-bank-shown-number"]').text()
    await vi.waitFor(() => expect(number()).toBe('123456789'))
    const autoHide = timers.mock.calls.find(([, delay]) => delay === REVEAL_SECONDS * 1000)
    expect(autoHide).toBeDefined()
    ;(autoHide![0] as () => void)()
    await settle()
    expect(number()).toBe('•••• 4821')
    expect(wrapper.find('[data-testid="owner-bank-revealed"]').exists()).toBe(false)
  })

  it('explains a refusal and shows nothing', async () => {
    signedIn({ 'GET /payment-destinations/acc-1/details': fail(403, 'forbidden') })
    const { wrapper } = await open()
    await eye(wrapper)
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="owner-bank-reveal-error"]').text()).toContain(
        'You do not have permission',
      ),
    )
    expect(wrapper.find('[data-testid="owner-bank-revealed"]').exists()).toBe(false)
  })

  it('refuses an id that cannot be an account before any request', async () => {
    const calls = signedIn()
    await expect(getBankAccountDetails('../owners/1')).rejects.toMatchObject({ code: 'invalid_id' })
    expect(() => verifyBankAccount('acc 1')).toThrow('Invalid bank account id')
    expect(calls.filter((c) => c.route.includes('payment-destinations'))).toHaveLength(0)
  })
})

describe('edit a bank account', () => {
  it('starts with the numbers blank and sends only what changed', async () => {
    const calls = signedIn({
      'PATCH /owners/owner-1/bank-accounts/acc-1': ok({ ...ACCOUNT, bank_name: 'SGCI' }),
    })
    const { wrapper } = await open()
    await choose(wrapper, 'owner-bank-edit')
    const number = body().querySelector<HTMLInputElement>('[data-testid="owner-bank-number"]')!
    expect(number.value).toBe('')
    expect(number.placeholder).toContain('4821')

    await type('bank_name', 'SGCI')
    body().querySelector<HTMLButtonElement>('[data-testid="owner-bank-submit"]')!.click()
    await settle()
    const patch = routes(calls, 'PATCH /owners/owner-1/bank-accounts/acc-1')
    expect(patch).toHaveLength(1)
    expect(patch[0]?.body).toEqual({ bank_name: 'SGCI' })
    await vi.waitFor(() => expect(wrapper.text()).toContain('The bank account was updated.'))
  })

  it('sends nothing when nothing changed', async () => {
    const calls = signedIn()
    const { wrapper } = await open()
    await choose(wrapper, 'owner-bank-edit')
    body().querySelector<HTMLButtonElement>('[data-testid="owner-bank-submit"]')!.click()
    await settle()
    expect(body().querySelector('[data-testid="owner-bank-unchanged"]')).not.toBeNull()
    expect(routes(calls, 'PATCH /owners/owner-1/bank-accounts/acc-1')).toHaveLength(0)
  })

  it('says so when the account was deleted meanwhile', async () => {
    signedIn({ 'PATCH /owners/owner-1/bank-accounts/acc-1': fail(404, 'not_found') })
    const { wrapper } = await open()
    await choose(wrapper, 'owner-bank-edit')
    await type('account_number', '987654321')
    body().querySelector<HTMLButtonElement>('[data-testid="owner-bank-submit"]')!.click()
    await settle()
    expect(body().textContent).toContain('This bank account no longer exists')
  })
})

describe('delete and verify', () => {
  it('deletes after a confirmation, warning when it is the primary of several accounts', async () => {
    const calls = signedIn({
      'GET /owners/owner-1/bank-accounts': ok([ACCOUNT, SECOND]),
      'DELETE /owners/owner-1/bank-accounts/acc-1': [204, undefined],
    })
    const { wrapper } = await open()
    await choose(wrapper, 'owner-bank-delete')
    expect(body().querySelector('[data-testid="owner-bank-delete-primary"]')).not.toBeNull()
    expect(routes(calls, 'DELETE /owners/owner-1/bank-accounts/acc-1')).toHaveLength(0)
    await confirm()
    expect(routes(calls, 'DELETE /owners/owner-1/bank-accounts/acc-1')).toHaveLength(1)
    await vi.waitFor(() => expect(wrapper.text()).toContain('The bank account was deleted.'))
  })

  it('marks an account verified through its payment destination, then reads the badges again', async () => {
    const calls = signedIn({ 'PATCH /payment-destinations/acc-1': ok({ id: 'acc-1' }) })
    const { wrapper } = await open()
    const before = routes(calls, 'GET /payment-destinations').length
    await choose(wrapper, 'owner-bank-verify')
    await confirm()
    const patch = routes(calls, 'PATCH /payment-destinations/acc-1')
    expect(patch[0]?.body).toEqual({ action: 'verify', method: 'manual_review' })
    await vi.waitFor(() =>
      expect(routes(calls, 'GET /payment-destinations').length).toBeGreaterThan(before),
    )
    expect(wrapper.text()).toContain('The bank account was marked as verified.')
  })

  it('does not offer "Mark as verified" for an account already verified', async () => {
    signedIn({
      'GET /payment-destinations': ok({
        items: [{ id: 'acc-1', payee_type: 'owner', payee_id: 'owner-1', verified: true }],
        total: 1,
      }),
    })
    const { wrapper } = await open()
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="owner-bank-verified"]').exists()).toBe(true),
    )
    expect(await menuItems(wrapper)).not.toContain('owner-bank-verify')
  })
})

describe('history', () => {
  it('lists who changed what, as text only', async () => {
    signedIn({
      'GET /payment-destinations/acc-1/history': ok([
        {
          id: 'h-2',
          action: 'updated',
          changed_by_name: 'Awa Koné',
          changed_at: '2026-11-04T09:00:00Z',
          changes: { account_number: { from: '••••4821', to: '••••0008' } },
        },
        {
          id: 'h-1',
          action: 'created',
          changed_at: '2026-01-10T09:00:00Z',
          changes: { bank_name: { from: null, to: '<img src=x onerror=alert(1)>' } },
        },
      ]),
    })
    const { wrapper } = await open()
    await choose(wrapper, 'owner-bank-history')
    await vi.waitFor(() =>
      expect(body().querySelectorAll('[data-testid="owner-bank-history-entry"]')).toHaveLength(2),
    )
    const dialog = body().querySelector('[data-testid="owner-bank-history-dialog"]')!
    expect(dialog.textContent).toContain('Updated')
    expect(dialog.textContent).toContain('Awa Koné')
    expect(dialog.textContent).toContain('••••4821 → ••••0008')
    expect(dialog.textContent).toContain('Unknown user')
    // Shown as text, never parsed as HTML.
    expect(dialog.querySelector('img')).toBeNull()
    expect(dialog.textContent).toContain('<img src=x onerror=alert(1)>')
    expect(wrapper.exists()).toBe(true)
  })
})

describe('the add form', () => {
  it('offers the bank catalog when the agency has one, and the name field when it has none', async () => {
    signedIn({
      'GET /banks': ok({
        items: [
          {
            id: 'b-1',
            country: 'CI',
            short_name: 'SGCI',
            full_name: 'Société Générale CI',
            swift_code: 'SGCICIAB',
            active: true,
          },
        ],
        total: 1,
        page: 1,
        page_size: 1,
      }),
    })
    const { wrapper } = await open()
    await wrapper.get('[data-testid="owner-bank-add"]').trigger('click')
    await vi.waitFor(() =>
      expect(body().querySelector('[data-testid="owner-bank-picker"]')).not.toBeNull(),
    )
    expect(body().querySelector('[data-testid="owner-bank-name"]')).toBeNull()
  })

  it('types the bank name when the catalog is empty', async () => {
    signedIn({ 'GET /banks': ok({ items: [], total: 0, page: 1, page_size: 0 }) })
    const { wrapper } = await open()
    await wrapper.get('[data-testid="owner-bank-add"]').trigger('click')
    await settle()
    expect(body().querySelector('[data-testid="owner-bank-name"]')).not.toBeNull()
    expect(body().querySelector('[data-testid="owner-bank-picker"]')).toBeNull()
  })
})

describe('bank account rules', () => {
  const values = (over: Partial<ReturnType<typeof bankAccountFormValues>> = {}) => ({
    ...bankAccountFormValues(ACCOUNT),
    ...over,
  })

  it('builds a patch of only the changes, never unsetting primary nor changing the type', () => {
    expect(toUpdateBankAccountPayload(bankAccountEditSchema.parse(values()), ACCOUNT)).toEqual({})
    expect(
      toUpdateBankAccountPayload(
        bankAccountEditSchema.parse(
          values({
            account_number: ' 111 ',
            swift: 'sgcicia1',
            currency: 'eur',
            is_primary: false,
          }),
        ),
        ACCOUNT,
      ),
    ).toEqual({ account_number: '111', swift: 'SGCICIA1', currency: 'EUR' })
    expect(
      toUpdateBankAccountPayload(
        bankAccountEditSchema.parse({ ...bankAccountFormValues(SECOND), is_primary: true }),
        SECOND,
      ),
    ).toEqual({ is_primary: true })
  })

  it('checks SWIFT codes, control characters and the required number when adding', () => {
    const add = (over: object) =>
      bankAccountFormSchema.safeParse({ ...values(), account_number: '123', ...over }).success
    expect(add({ swift: 'SGCICIAB' })).toBe(true)
    expect(add({ swift: 'SGCICIABXXX' })).toBe(true)
    expect(add({ swift: 'SGCI' })).toBe(false)
    expect(add({ account_number: '12\u000034' })).toBe(false)
    expect(add({ account_number: '' })).toBe(false)
    expect(bankAccountEditSchema.safeParse(values()).success).toBe(true)
  })

  it(`flags a number changed within ${NUMBER_CHANGE_DAYS} days only`, () => {
    const now = Date.parse('2026-12-22T12:00:00Z')
    expect(numberChangedRecently('2026-12-20T12:00:00Z', now)).toBe(true)
    expect(numberChangedRecently('2026-10-01T12:00:00Z', now)).toBe(false)
    expect(numberChangedRecently('not a date', now)).toBe(false)
    expect(numberChangedRecently(undefined, now)).toBe(false)
  })
})
