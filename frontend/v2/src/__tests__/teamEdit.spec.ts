import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { editMemberSchema, isLastOwner, memberChanges } from '../features/team/edit'
import { buildMembers } from '../features/team/members'
import { authResponse, fail, mockApi, mountAt, ok, router } from './helpers'

afterEach(() => vi.unstubAllGlobals())

const role = (slug: string) => ({ id: `role-${slug}`, name: slug, slug })
const user = (id: string, changes: Record<string, unknown> = {}) => ({
  id,
  email: `${id}@agency.test`,
  first_name: 'Ann',
  last_name: 'Lee',
  phone: '+2250707080021',
  roles: [role('accountant')],
  status: 'active',
  ...changes,
})
const member = (changes: Record<string, unknown> = {}) =>
  buildMembers([user('u2', changes)], [])[0]!
const form = {
  firstName: 'Ann',
  lastName: 'Lee',
  phone: '+2250707080021',
  status: 'active',
  roleIds: ['role-accountant'],
}

describe('member changes', () => {
  it('sends nothing when nothing changed', () => {
    expect(memberChanges(member(), form, [])).toEqual({})
  })

  it('sends only what changed, and never an empty phone', () => {
    expect(memberChanges(member(), { ...form, firstName: ' Anna ', phone: '' }, [])).toEqual({
      first_name: 'Anna',
    })
  })

  it('keeps roles that are not on offer, ahead of new ones', () => {
    const owner = member({ roles: [role('agency_owner')] })
    expect(
      memberChanges(owner, { ...form, roleIds: ['role-office_manager'] }, ['role-agency_owner']),
    ).toEqual({ role_ids: ['role-agency_owner', 'role-office_manager'] })
  })

  it('refuses a removed or unreadable phone, but leaves an old one alone', () => {
    const problem = (original: string, phone: string) =>
      editMemberSchema(original, true).safeParse({ ...form, phone }).success
    expect(problem('+2250707080021', '')).toBe(false)
    expect(problem('', 'abc')).toBe(false)
    expect(problem('0707', '0707')).toBe(true)
    expect(problem('', '')).toBe(true)
  })

  it('knows the only active owner', () => {
    const owners = buildMembers(
      [
        user('a', { roles: [role('agency_owner')] }),
        user('b', { roles: [role('agency_owner')], status: 'inactive' }),
      ],
      [],
    )
    expect(isLastOwner(owners[0]!, owners)).toBe(true)
    expect(isLastOwner(owners[1]!, owners)).toBe(false)
  })
})

async function open(
  handlers: Parameters<typeof mockApi>[0] = {},
  permissions = ['users:read', 'users:write', 'roles:assign'],
) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const primary_role = {
    name: 'Agency Manager',
    slug: 'agency_manager',
    ui_profile: 'agency_dashboard',
    permissions: permissions.map((slug) => ({ slug })),
  }
  const calls = mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role })),
    'GET /users': ok({ items: [user('u2'), user('user-1')], has_next: false }),
    'GET /users/invitations': ok({ invitations: [] }),
    'GET /roles': ok({
      roles: ['accountant', 'office_manager'].map((slug) => ({
        ...role(slug),
        category: 'agency',
      })),
    }),
    ...handlers,
  })
  const app = await mountAt('/en/agency/operations/team')
  await vi.waitFor(() => expect(app.wrapper.findAll('[data-testid="team-row"]')).toHaveLength(2))
  return { ...app, calls }
}

const find = <T extends HTMLElement = HTMLElement>(testid: string) =>
  document.querySelector<T>(`[data-testid="${testid}"]`)
const shows = (testid: string) => vi.waitFor(() => expect(find(testid)).not.toBeNull())
const text = () => document.body.textContent ?? ''
type App = Awaited<ReturnType<typeof open>>
const writes = (calls: App['calls']) =>
  calls.filter((c) => c.route.startsWith('PATCH ') || c.route === 'POST /auth/forgot-password')

function type(element: HTMLElement, value: string) {
  const field = element as HTMLInputElement
  field.value = value
  field.dispatchEvent(new Event(field.tagName === 'SELECT' ? 'change' : 'input'))
}

async function edit({ wrapper }: App, row = 0) {
  await wrapper.findAll('[data-testid="edit-member"]')[row]!.trigger('click')
  await shows('edit-member-dialog')
}

async function choose({ wrapper }: App, item: string, row = 0) {
  await wrapper.findAll('[data-testid="member-more"]')[row]!.trigger('keydown', { key: 'Enter' })
  await shows(item)
  find(item)!.click()
}

describe('member actions', () => {
  it('saves only what changed and reloads', async () => {
    const app = await open({
      'PATCH /users/u2': ok(user('u2', { first_name: 'Anna' })),
    })
    await edit(app)
    type(find('edit-first-name')!, 'Anna')
    find('edit-save')!.click()

    await vi.waitFor(() => expect(text()).toContain('User u2@agency.test updated successfully'))
    expect(writes(app.calls).map((c) => c.body)).toEqual([{ first_name: 'Anna' }])
    await vi.waitFor(() => expect(find('edit-member-dialog')).toBeNull())
  })

  it('adds a second role, and warns when the server did not keep it', async () => {
    const app = await open({ 'PATCH /users/u2': ok(user('u2')) })
    await edit(app)
    find('edit-role-office_manager')!.click()
    find('edit-save')!.click()

    await vi.waitFor(() => expect(text()).toContain('the roles could not all be changed'))
    expect(writes(app.calls)[0]!.body).toEqual({
      role_ids: ['role-accountant', 'role-office_manager'],
    })
  })

  it('does not call the server when nothing changed', async () => {
    const app = await open()
    await edit(app)
    find('edit-save')!.click()

    await vi.waitFor(() => expect(find('edit-member-dialog')).toBeNull())
    expect(writes(app.calls)).toHaveLength(0)
  })

  it('locks your own status and roles, and roles without the permission', async () => {
    const app = await open({}, ['users:read', 'users:write'])
    await edit(app, 1)

    expect(find<HTMLSelectElement>('edit-status')!.disabled).toBe(true)
    expect(find('edit-role-accountant')!.hasAttribute('disabled')).toBe(true)
    expect(text()).toContain('You cannot change your own status or roles')
    expect(text()).toContain('You do not have permission to change roles')
  })

  it('deactivates only after a yes', async () => {
    const app = await open({ 'PATCH /users/u2': ok(user('u2', { status: 'inactive' })) })
    await choose(app, 'member-toggle-active')
    await vi.waitFor(() => expect(text()).toContain('Are you sure you want to deactivate'))
    expect(writes(app.calls)).toHaveLength(0)
    find('confirm-action-confirm')!.click()

    await vi.waitFor(() => expect(text()).toContain('u2@agency.test deactivated'))
    expect(writes(app.calls)[0]!.body).toEqual({ status: 'inactive' })
  })

  it('sends a password reset email after a yes', async () => {
    const app = await open({ 'POST /auth/forgot-password': ok({ message: 'OK' }) })
    await choose(app, 'member-reset-password')
    await vi.waitFor(() => expect(text()).toContain('Send a password reset email to'))
    find('confirm-action-confirm')!.click()

    await vi.waitFor(() => expect(text()).toContain('Password reset email sent'))
    expect(writes(app.calls)[0]!.body).toEqual({ email: 'u2@agency.test' })
  })

  it('keeps the form open and explains a refusal', async () => {
    const app = await open({ 'PATCH /users/u2': fail(400, 'bad_request') })
    await edit(app)
    type(find('edit-first-name')!, 'Anna')
    find('edit-save')!.click()

    await shows('edit-member-error')
    expect(find('edit-member-dialog')).not.toBeNull()
    expect(text()).not.toContain('bad_request')
  })
})

describe('unsaved edits', () => {
  it('asks before leaving the page', async () => {
    const app = await open()
    await edit(app)
    type(find('edit-first-name')!, 'Anna')
    await flushPromises()

    void router.push('/en/agency')
    await shows('confirm-leave')
    expect(router.currentRoute.value.name).toBe('agency.team')

    find('confirm-leave-stay')!.click()
    await vi.waitFor(() => expect(find('confirm-leave')).toBeNull())
    expect((find('edit-first-name') as HTMLInputElement).value).toBe('Anna')
  })

  it('puts the cursor in the first field it refuses', async () => {
    const app = await open()
    await edit(app)
    type(find('edit-last-name')!, ' ')
    find('edit-save')!.click()

    await vi.waitFor(() => expect(document.activeElement).toBe(find('edit-last-name')))
  })
})

describe('a locked account', () => {
  it('says why it cannot be deactivated', async () => {
    const app = await open()
    // The second row is the signed-in user.
    await choose(app, 'member-lock-reason', 1)

    expect(find('member-lock-reason')!.textContent).toContain('your own status')
    expect(find('member-toggle-active')!.hasAttribute('data-disabled')).toBe(true)
  })
})
