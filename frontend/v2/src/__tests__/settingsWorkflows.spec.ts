import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { authResponse, fail, mockApi, mountAt, ok, setBrowserLanguages } from './helpers'

beforeEach(() => {
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const invoice = { document_type: 'proposal_invoice', enabled: true, auto_send: true }
const stage = (id: string, required = false, document_outputs?: unknown[]) => ({
  id,
  required,
  label: `x.${id}`,
  document_outputs,
})
const STAGES = [
  stage('prospect', true),
  stage('visiting'),
  stage('in_vetting'),
  stage('approved', true, [{ ...invoice, template_id: 't1' }]),
  stage('lease_created'),
  stage('brand_new_step'),
]
const workflow = (workflow_type: string, stages = STAGES) => ({
  workflow_type,
  name: 'From the server',
  module: 'x',
  stages,
  is_active: true,
})
const EFFECTIVE = ok({
  workflow_type: 'prospect_to_renter',
  all_stages: STAGES,
  active_stages: STAGES.filter((s) => s.id !== 'in_vetting'),
  terminal_states: ['rejected', 'prospect'],
  universal_transitions: ['rejected'],
})

const config = (value: string) => ok({ knobs: [{ key: 'approvals.lease_terms.mode', value }] })

function admin(handlers: Parameters<typeof mockApi>[0] = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse()),
    'GET /settings/workflows': ok([
      workflow('prospect_to_renter'),
      workflow('maintenance_request'),
    ]),
    'GET /settings/workflows/prospect_to_renter/effective': EFFECTIVE,
    'GET /settings/config/effective': config('any_change'),
    'GET /documents/templates': ok({ templates: [{ id: 't1', name: 'Standard proforma' }] }),
    ...handlers,
  })
}

async function open(path = '/en/agency/settings?tab=workflows') {
  const { wrapper } = await mountAt(path)
  await flushPromises()
  return wrapper
}
type Wrapper = Awaited<ReturnType<typeof open>>
const get = (wrapper: Wrapper, id: string) => wrapper.get(`[data-testid="${id}"]`)
const has = (wrapper: Wrapper, id: string) => wrapper.find(`[data-testid="${id}"]`).exists()
const shown = (id: string, wrapper: Wrapper) => vi.waitFor(() => get(wrapper, id))

describe('workflows view', () => {
  it('shows what is on and off for this agency, and hides maintenance', async () => {
    const calls = admin()
    const wrapper = await open()
    await shown('workflow-step-visiting', wrapper)

    expect(get(wrapper, 'workflow-switch-visiting').attributes('aria-checked')).toBe('true')
    expect(get(wrapper, 'workflow-switch-in_vetting').attributes('aria-checked')).toBe('false')
    expect(get(wrapper, 'workflow-flow-in_vetting').attributes('data-on')).toBe('false')
    // Forced milestone, although the backend calls it optional.
    expect(get(wrapper, 'workflow-milestones').text()).toContain('Lease created')
    expect(has(wrapper, 'workflow-step-lease_created')).toBe(false)
    // An unknown step is readable, and is not offered as a choice.
    expect(get(wrapper, 'workflow-flow-brand_new_step').text()).toContain('Brand new step')
    expect(has(wrapper, 'workflow-step-brand_new_step')).toBe(false)
    // Exceptions: once each, and only what is not a step already.
    expect(has(wrapper, 'workflow-exception-rejected')).toBe(true)
    expect(has(wrapper, 'workflow-exception-prospect')).toBe(false)
    expect(has(wrapper, 'workflow-maintenance_request')).toBe(false)
    expect(calls.some((c) => c.route.includes('maintenance'))).toBe(false)
    expect(calls.some((c) => c.route.startsWith('PUT '))).toBe(false)
    expect(get(wrapper, 'workflows-save').attributes('disabled')).toBeDefined()
  })

  it('shows each document with its template and sending', async () => {
    admin()
    const wrapper = await open()
    await vi.waitFor(() =>
      expect(get(wrapper, 'document-template-approved-proposal_invoice').text()).toContain(
        'Standard proforma',
      ),
    )
    expect(get(wrapper, 'workflow-document-approved-proposal_invoice').text()).toContain(
      'Proforma invoice',
    )
    expect(get(wrapper, 'document-send-approved-proposal_invoice').attributes('aria-checked')).toBe(
      'true',
    )
  })

  it('still works when the template list fails, with the picker locked', async () => {
    admin({ 'GET /documents/templates': fail(400, 'bad') })
    const wrapper = await open()
    await shown('workflows-no-templates', wrapper)
    await shown('document-template-approved-proposal_invoice', wrapper)
    expect(
      get(wrapper, 'document-template-approved-proposal_invoice').attributes('disabled'),
    ).toBeDefined()
  })

  it('shows no steps for a workflow it could not load, and retries', async () => {
    let up = false
    admin({
      'GET /settings/workflows/prospect_to_renter/effective': () =>
        up ? EFFECTIVE : fail(404, 'not_found'),
    })
    const wrapper = await open()
    await shown('workflow-load-error', wrapper)
    expect(get(wrapper, 'workflow-load-error').text()).toContain('no longer exists')
    expect(has(wrapper, 'workflow-step-visiting')).toBe(false)

    up = true
    await get(wrapper, 'workflow-load-error').get('button').trigger('click')
    await shown('workflow-step-visiting', wrapper)
  })

  it('offers a retry when the list fails', async () => {
    admin({ 'GET /settings/workflows': fail(400, 'bad') })
    const wrapper = await open()
    await shown('workflows-load-error', wrapper)
    expect(has(wrapper, 'workflow-prospect_to_renter')).toBe(false)
  })

  it('says when there is nothing to show', async () => {
    admin({ 'GET /settings/workflows': ok(null) })
    const wrapper = await open()
    await shown('workflows-empty', wrapper)
    expect(has(wrapper, 'workflows-load-error')).toBe(false)
  })

  it('is in French on a French page', async () => {
    admin()
    const wrapper = await open('/fr/agency/settings?tab=workflows')
    await shown('workflow-step-visiting', wrapper)
    expect(wrapper.text()).toContain('Du prospect au locataire')
    expect(wrapper.text()).toContain('Étapes facultatives')
  })
})

const inPage = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`)
const PUT = (type: string) => `PUT /settings/workflows/${type}/overrides`

function two(handlers: Parameters<typeof mockApi>[0] = {}) {
  return admin({
    'GET /settings/workflows': ok([
      workflow('prospect_to_renter'),
      workflow('lease_lifecycle', [stage('draft', true), stage('pending')]),
    ]),
    'GET /settings/workflows/lease_lifecycle/effective': ok({
      all_stages: [stage('draft', true), stage('pending')],
      active_stages: [stage('draft', true), stage('pending')],
    }),
    [PUT('prospect_to_renter')]: ok(null),
    [PUT('lease_lifecycle')]: ok(null),
    ...handlers,
  })
}
const puts = (calls: ReturnType<typeof admin>) => calls.filter((c) => c.route.startsWith('PUT '))

async function toggle(wrapper: Wrapper, id: string) {
  await shown(`workflow-switch-${id}`, wrapper)
  await get(wrapper, `workflow-switch-${id}`).trigger('click')
  await flushPromises()
}
async function turnOff(wrapper: Wrapper, id: string) {
  await toggle(wrapper, id)
  await vi.waitFor(() => expect(inPage('confirm-action')).not.toBeNull())
  inPage('confirm-action-confirm')!.click()
  await flushPromises()
  await vi.waitFor(() => expect(inPage('confirm-action')).toBeNull())
}
async function giveReason(wrapper: Wrapper, button: string, reason: string) {
  await get(wrapper, button).trigger('click')
  await vi.waitFor(() => expect(inPage('reason-input')).not.toBeNull())
  const input = inPage('reason-input') as HTMLTextAreaElement
  input.value = reason
  input.dispatchEvent(new Event('input'))
  await flushPromises()
  inPage('reason-confirm')!.click()
  await flushPromises()
}

describe('workflows editing', () => {
  it('warns before a step is switched off, and can be cancelled', async () => {
    two()
    const wrapper = await open()
    await toggle(wrapper, 'visiting')
    await vi.waitFor(() => expect(inPage('confirm-action')).not.toBeNull())
    inPage('confirm-action-cancel')!.click()
    await flushPromises()
    expect(get(wrapper, 'workflow-switch-visiting').attributes('aria-checked')).toBe('true')
    expect(get(wrapper, 'workflows-save').attributes('disabled')).toBeDefined()
  })

  it('asks for a reason, then saves only what changed, documents included', async () => {
    const calls = two()
    const wrapper = await open()
    await turnOff(wrapper, 'visiting')
    await giveReason(wrapper, 'workflows-save', '   ')
    await vi.waitFor(() => expect(document.body.textContent).toContain('Give a reason.'), {
      timeout: 5000,
    })
    expect(puts(calls)).toHaveLength(0)

    const input = inPage('reason-input') as HTMLTextAreaElement
    input.value = 'No more visits'
    input.dispatchEvent(new Event('input'))
    await flushPromises()
    inPage('reason-confirm')!.click()
    inPage('reason-confirm')!.click()
    await flushPromises()
    await vi.waitFor(() => expect(inPage('reason-dialog')).toBeNull(), { timeout: 5000 })

    expect(puts(calls)).toHaveLength(1)
    expect(puts(calls)[0]).toMatchObject({
      route: PUT('prospect_to_renter'),
      body: {
        enabled_stages: {
          visiting: false,
          in_vetting: false,
          lease_created: true,
          brand_new_step: true,
        },
        document_output_overrides: {
          approved: [{ ...invoice, template_id: 't1' }],
        },
        reason: 'No more visits',
      },
    })
  })

  it('says what was saved and what was not, and keeps the failed change', async () => {
    let failing = true
    const calls = two({
      [PUT('lease_lifecycle')]: () => (failing ? fail(500, 'internal') : ok(null)),
    })
    const wrapper = await open()
    await turnOff(wrapper, 'visiting')
    await turnOff(wrapper, 'pending')
    await giveReason(wrapper, 'workflows-save', 'why')
    await shown('workflows-summary', wrapper)
    const summary = get(wrapper, 'workflows-summary').text()
    expect(summary).toContain('Saved: Prospect to renter.')
    expect(summary).toContain('Not saved: Lease lifecycle.')
    expect(get(wrapper, 'workflow-switch-pending').attributes('aria-checked')).toBe('false')

    failing = false
    await giveReason(wrapper, 'workflows-save', 'again')
    await vi.waitFor(() => expect(puts(calls)).toHaveLength(3))
    expect(puts(calls)[2]!.route).toBe(PUT('lease_lifecycle'))
  })

  it('keeps the reason dialog when the server refuses the reason', async () => {
    two({ [PUT('lease_lifecycle')]: fail(400, 'CONFIG_CHANGE_REASON_REQUIRED') })
    const wrapper = await open()
    await turnOff(wrapper, 'pending')
    await giveReason(wrapper, 'workflows-save', 'why')
    await vi.waitFor(() => expect(inPage('reason-error')).not.toBeNull())
  })

  it('resets every workflow with a reason', async () => {
    const calls = two()
    const wrapper = await open()
    await shown('workflow-switch-pending', wrapper)
    await giveReason(wrapper, 'workflows-reset', 'start again')
    await vi.waitFor(() => expect(puts(calls)).toHaveLength(2))
    expect(puts(calls)[0]!.body).toEqual({
      enabled_stages: {},
      document_output_overrides: {},
      reason: 'start again',
    })
  })

  it('asks before another tab throws changes away, and discards on request', async () => {
    two()
    const wrapper = await open()
    await turnOff(wrapper, 'pending')
    await get(wrapper, 'settings-tab-brand').trigger('mousedown', { button: 0 })
    await flushPromises()
    await vi.waitFor(() => expect(document.body.textContent).toContain('Leave'))
    expect(has(wrapper, 'workflow-switch-pending')).toBe(true)

    await get(wrapper, 'workflows-discard').trigger('click')
    await flushPromises()
    expect(get(wrapper, 'workflow-switch-pending').attributes('aria-checked')).toBe('true')
  })
})

describe('lease approval setting', () => {
  const PATCH = 'PATCH /settings/config'
  const patches = (calls: ReturnType<typeof admin>) => calls.filter((c) => c.route === PATCH)
  const checked = (wrapper: Wrapper, mode: string) =>
    get(wrapper, `approval-${mode}`).attributes('aria-checked')
  const saveOff = (wrapper: Wrapper) => get(wrapper, 'approval-save').attributes('disabled')

  async function choose(wrapper: Wrapper, mode: string) {
    await shown(`approval-${mode}`, wrapper)
    await get(wrapper, `approval-${mode}`).trigger('click')
    await flushPromises()
  }

  it('shows the current rule, and saves a new one with a reason', async () => {
    let value = 'any_change'
    const calls = admin({
      'GET /settings/config/effective': () => config(value),
      [PATCH]: () => {
        value = 'off'
        return ok(null)
      },
    })
    const wrapper = await open()
    await shown('approval-off', wrapper)
    expect(checked(wrapper, 'any_change')).toBe('true')
    expect(saveOff(wrapper)).toBeDefined()

    await choose(wrapper, 'off')
    await giveReason(wrapper, 'approval-save', 'Owner trusts the team')
    await vi.waitFor(() => expect(patches(calls)).toHaveLength(1), { timeout: 5000 })
    expect(patches(calls)[0]!.body).toEqual({
      key: 'approvals.lease_terms.mode',
      value: 'off',
      reason: 'Owner trusts the team',
    })
    await vi.waitFor(() => expect(saveOff(wrapper)).toBeDefined(), { timeout: 5000 })
    expect(checked(wrapper, 'off')).toBe('true')
  })

  it('shows an unknown value as not chosen and cannot save it over', async () => {
    const calls = admin({ 'GET /settings/config/effective': config('over_amount') })
    const wrapper = await open()
    await shown('approval-unset', wrapper)
    expect(checked(wrapper, 'any_change')).toBe('false')
    expect(checked(wrapper, 'off')).toBe('false')
    expect(saveOff(wrapper)).toBeDefined()
    expect(patches(calls)).toHaveLength(0)
  })

  it('keeps the choice when saving fails', async () => {
    admin({ [PATCH]: fail(500, 'internal') })
    const wrapper = await open()
    await choose(wrapper, 'off')
    await giveReason(wrapper, 'approval-save', 'why')
    await shown('approval-error', wrapper)
    expect(checked(wrapper, 'off')).toBe('true')
  })

  it('offers a retry when it cannot load, without touching the workflows', async () => {
    admin({ 'GET /settings/config/effective': fail(400, 'bad') })
    const wrapper = await open()
    await shown('approval-retry', wrapper)
    await shown('workflow-switch-visiting', wrapper)
    expect(has(wrapper, 'approval-save')).toBe(false)
  })

  it('asks before another tab throws the choice away', async () => {
    admin()
    const wrapper = await open()
    await choose(wrapper, 'off')
    await get(wrapper, 'settings-tab-brand').trigger('mousedown', { button: 0 })
    await flushPromises()
    await vi.waitFor(() => expect(document.body.textContent).toContain('Leave'))
    expect(has(wrapper, 'approval-off')).toBe(true)
  })
})

describe('workflows colour key', () => {
  it('says what each colour of a step means', async () => {
    admin()
    const wrapper = await open()
    await shown('workflow-legend', wrapper)
    expect(
      get(wrapper, 'workflow-legend')
        .findAll('li')
        .map((li) => li.text().replace(/^Aa/, '').trim()),
    ).toEqual(['Always included', 'You can turn it on or off', 'Set automatically', 'Turned off'])
  })
})
