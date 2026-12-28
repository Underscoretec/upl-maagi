import { afterEach, describe, expect, it, vi } from 'vitest'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { inviteFailureKey, parseEmails } from '../features/team/invite'
import { authResponse, fail, mockApi, mountAt, ok, router } from './helpers'

afterEach(() => vi.unstubAllGlobals())

/** Types into the address box and leaves it, which adds what was typed. */
function enter(text: string) {
  const field = find<HTMLInputElement>('invite-emails')!
  field.value = text
  field.dispatchEvent(new Event('blur'))
}

describe('parseEmails', () => {
  it('splits, lowers and removes repeats', () => {
    expect(parseEmails('A@x.co, b@x.co;c@x.co\n a@x.co  ').valid).toEqual([
      'a@x.co',
      'b@x.co',
      'c@x.co',
    ])
  })

  it('returns what is not an address', () => {
    expect(parseEmails('bob, ann@x, ok@x.co')).toEqual({
      valid: ['ok@x.co'],
      rejected: ['bob', 'ann@x'],
    })
  })
})

describe('inviteFailureKey', () => {
  it('knows the reasons the server gives', () => {
    expect(inviteFailureKey('pending invitation already exists for this email')).toContain(
      'invited',
    )
    expect(inviteFailureKey('user with this email already exists in this tenant')).toContain(
      'exists',
    )
    expect(inviteFailureKey("validation: role 'x' not found")).toContain('role')
    expect(inviteFailureKey('pq: connection refused')).toContain('generic')
  })
})

async function open(handlers: Parameters<typeof mockApi>[0] = {}, url = '') {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const primary_role = {
    name: 'Agency Manager',
    slug: 'agency_manager',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: 'users:read' }, { slug: 'users:write' }],
  }
  const calls = mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role })),
    'GET /users': ok({ items: [], has_next: false }),
    'GET /users/invitations': ok({ invitations: [] }),
    'GET /roles': ok({
      roles: [{ id: 'r1', name: 'Accountant', slug: 'accountant', category: 'agency' }],
    }),
    ...handlers,
  })
  return { ...(await mountAt(`/en/agency/operations/team${url}`)), calls }
}

const find = <T extends HTMLElement = HTMLElement>(testid: string) =>
  document.querySelector<T>(`[data-testid="${testid}"]`)
const all = <T extends HTMLElement>(testid: string) => [
  ...document.querySelectorAll<T>(`[data-testid="${testid}"]`),
]
const text = () => document.body.textContent ?? ''
const shows = (testid: string) => vi.waitFor(() => expect(find(testid)).not.toBeNull())

function type(element: HTMLElement, value: string) {
  const field = element as HTMLTextAreaElement | HTMLSelectElement
  field.value = value
  field.dispatchEvent(new Event(field.tagName === 'SELECT' ? 'change' : 'input'))
}

async function toRoles(emails: string) {
  await shows('invite-member')
  find('invite-member')!.click()
  await shows('invite-emails')
  enter(emails)
  find('invite-next')!.click()
  await shows('invite-person')
}

async function toReview(emails: string) {
  await toRoles(emails)
  await vi.waitFor(() =>
    expect(all<HTMLSelectElement>('invite-role')[0]!.options.length).toBeGreaterThan(1),
  )
  all<HTMLSelectElement>('invite-role').forEach((select) => type(select, 'accountant'))
  find('invite-next')!.click()
  await shows('invite-message')
  type(find('invite-message')!, 'Welcome aboard')
  find('invite-next')!.click()
  await shows('invite-review')
}

const posts = (calls: Awaited<ReturnType<typeof open>>['calls']) =>
  calls.filter((call) => call.route === 'POST /users/invitations/bulk')

describe('invite dialog', () => {
  it('does not move on without an address, or without a role', async () => {
    await open()
    await shows('invite-member')
    find('invite-member')!.click()
    await shows('invite-emails')
    enter('not-an-address')
    find('invite-next')!.click()
    await vi.waitFor(() => expect(text()).toContain('Enter at least one valid email address'))

    enter('ann@x.co')
    find('invite-next')!.click()
    await shows('invite-person')
    expect(text()).not.toContain('Choose a role')
    find('invite-next')!.click()
    await vi.waitFor(() => expect(text()).toContain('Choose a role'))
    expect(find('invite-message')).toBeNull()
  })

  it('sends email, role and language only, then closes and says so', async () => {
    const { calls } = await open({
      'POST /users/invitations/bulk': ok({ successful: [{ email: 'ann@x.co' }], failed: [] }),
    })
    await toReview('Ann@x.co')
    expect(text()).toContain('Welcome aboard')

    find('invite-send')!.click()
    find('invite-send')!.click()

    await vi.waitFor(() => expect(find('invite-dialog')).toBeNull())
    expect(text()).toContain('Invitation sent successfully to ann@x.co')
    expect(posts(calls).map((call) => call.body)).toEqual([
      {
        invitations: [{ email: 'ann@x.co', role: 'accountant', locale: 'en' }],
      },
    ])
  })

  it('lists the refused addresses and tries only those again', async () => {
    const { calls } = await open({
      'POST /users/invitations/bulk': ok({
        successful: [{ email: 'ann@x.co' }],
        failed: [{ email: 'bob@x.co', error: 'pending invitation already exists' }],
      }),
    })
    await toReview('ann@x.co bob@x.co')
    find('invite-send')!.click()

    await shows('invite-failed')
    expect(find('invite-failed')!.textContent).toContain('already waiting')
    expect(find('invite-failed')!.textContent).not.toContain('ann@x.co')
    find('invite-retry')!.click()

    await vi.waitFor(() => expect(all('invite-person')).toHaveLength(1))
    expect(find('invite-person')!.textContent).toContain('bob@x.co')
    expect(posts(calls)).toHaveLength(1)
  })

  it('shows the reasons when every address is refused', async () => {
    await open({
      'POST /users/invitations/bulk': [
        400,
        {
          success: true,
          message: 'All invitations failed',
          data: {
            successful: [],
            failed: [{ email: 'ann@x.co', error: 'user with this email already exists' }],
          },
        },
      ],
    })
    await toReview('ann@x.co')
    find('invite-send')!.click()

    await shows('invite-failed')
    expect(find('invite-failed')!.textContent).toContain('already has an account')
  })

  it('warns when an invitation was created but its email was not sent', async () => {
    await open({
      'POST /users/invitations/bulk': ok({
        successful: [{ email: 'ann@x.co' }],
        failed: [],
        email_send_failures: [{ email: 'ann@x.co' }],
      }),
    })
    await toReview('ann@x.co')
    find('invite-send')!.click()

    await vi.waitFor(() => expect(text()).toContain('the email could not be sent to ann@x.co'))
  })

  it('stays on the review when the request fails', async () => {
    await open({ 'POST /users/invitations/bulk': fail(500, 'server_error') })
    await toReview('ann@x.co')
    find('invite-send')!.click()

    await shows('invite-error')
    expect(find('invite-review')).not.toBeNull()
  })

  it('removes an address for good, and asks before discarding', async () => {
    await open()
    await toRoles('ann@x.co bob@x.co')
    all('invite-remove')[0]!.click()
    await vi.waitFor(() => expect(all('invite-person')).toHaveLength(1))
    find('invite-back')!.click()
    await shows('invite-emails')
    expect(all('invite-chip').map((chip) => chip.textContent)).toEqual([
      expect.stringContaining('bob@x.co'),
    ])

    find('invite-cancel')!.click()
    await shows('confirm-action')
    expect(find('invite-dialog')).not.toBeNull()
  })

  it('opens from ?action=invite and tidies the address', async () => {
    await open({}, '?action=invite')
    await shows('invite-dialog')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({}))
  })
})

describe('email chips', () => {
  const chips = () =>
    all('invite-chip').map((chip) => chip.querySelector('[data-slot="email"]')!.textContent)

  it('makes a chip per address, marks a wrong one and removes it', async () => {
    await open()
    await shows('invite-member')
    find('invite-member')!.click()
    await shows('invite-emails')

    enter('Ann@x.co, oops bob@x.co')
    await vi.waitFor(() => expect(chips()).toEqual(['Ann@x.co', 'oops', 'bob@x.co']))
    expect(text()).toContain('2 addresses')
    expect(text()).toContain('1 entry is not an email address')

    all('invite-chip')[1]!.querySelector('button')!.click()
    await vi.waitFor(() => expect(chips()).toEqual(['Ann@x.co', 'bob@x.co']))
    expect(text()).not.toContain('is not an email address')
  })
})
