import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises } from '@vue/test-utils'

import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import { prospectErrorKey } from '../features/prospects/api'
import { offeredActions, writtenReason } from '../features/prospects/display'
import {
  applicationSchema,
  emptyApplication,
  emptyProspectForm,
  proformaStepSchema,
  prospectFormSchema,
  toApplicationPayload,
  toCreateProspectPayload,
  toUpdateProspectPayload,
  type ApplicationValues,
  type ProspectFormValues,
} from '../features/prospects/schema'
import type { ApiProforma, ApiProspect, ApiProspectDetail } from '../features/prospects/types'
import type { ApiEngagement } from '../features/engagements/types'
import { applyBrand } from '../lib/brand'
import { ApiError } from '../lib/api'
import {
  authResponse,
  fail,
  lastCall,
  mockApi,
  mountAt,
  ok,
  router,
  setBrowserLanguages,
  type ApiCall,
} from './helpers'

beforeEach(() => {
  // The forms' date rules count from today: a fixed day keeps these tests true.
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date('2026-12-22T09:00:00Z'))
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  vi.useRealTimers()
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

// Invented places and people (docs/DEVELOPMENT_GUIDE.md §16).
const ENGAGEMENT: ApiEngagement = {
  id: 'eng-1',
  reference: 'ENG-0001',
  property_id: 'property-1',
  owner_id: 'owner-1',
  engagement_type: 'rental',
  status: 'active',
  property_title: 'Résidence Test',
  property_city: 'Abidjan',
  owner_name: 'Aya Test',
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
}

const PROSPECT: ApiProspect = {
  id: 'prospect-1',
  email: 'kouassi@example.com',
  first_name: 'Kouassi',
  last_name: 'Yao',
  phone_number: '+2250700000000',
  salutation: 'mr',
  status: 'prospect',
  status_history: [
    {
      from_status: null,
      to_status: 'prospect',
      transition_at: '2026-12-20T09:00:00Z',
      transition_by: 'user-1',
    },
  ],
  interested_properties: ['property-1'],
  desired_move_date: '2027-02-01T00:00:00Z',
  budget_range: {
    min: { amount: 100000, currency: 'XOF' },
    max: { amount: 200000, currency: 'XOF' },
    currency: 'XOF',
  },
  source: 'website',
  notes: 'Prefers a ground floor.',
  created_at: '2026-12-20T09:00:00Z',
  updated_at: '2026-12-20T09:00:00Z',
}

type Handlers = Parameters<typeof mockApi>[0]

function signedIn(extra: Handlers = {}) {
  localStorage.setItem(REFRESH_TOKEN_KEY, 'stored-refresh')
  const role = {
    name: 'Agency Administrator',
    slug: 'agency_admin',
    ui_profile: 'agency_dashboard',
    permissions: [{ slug: '*:*' }],
  }
  return mockApi({
    'POST /auth/refresh': () => ok(authResponse('agency_dashboard', { primary_role: role })),
    'GET /settings/brand': ok({}),
    'GET /tenants/current': ok({ id: 'tenant-1', name: 'MAAGI Demo Company', currency: 'XOF' }),
    'GET /prospects': (_b, _i, query) =>
      ok({
        prospects: query.status ? [] : [PROSPECT],
        total: query.status ? 0 : 1,
        page: 1,
        page_size: 20,
      }),
    'GET /prospects/prospect-1': ok({ prospect: PROSPECT }),
    'GET /files': ok({ files: [], total: 0, limit: 50, offset: 0 }),
    'GET /settings/dial-code': ok({
      dial_code: '+225',
      country: 'CI',
      preferred_countries: ['CI'],
    }),
    'GET /prospects/prospect-1/transitions': ok({
      current_status: 'prospect',
      workflow_type: 'prospect_to_renter',
      transitions: ['schedule_visit', 'rejected', 'closed'],
    }),
    'GET /properties/property-1': ok({
      property: { id: 'property-1', title: 'Résidence Test', city: 'Abidjan' },
    }),
    'GET /engagements': ok({
      items: [ENGAGEMENT],
      total: 1,
      page: 1,
      page_size: 20,
      total_pages: 1,
      has_next: false,
      has_previous: false,
    }),
    ...extra,
  })
}

const callsTo = (all: ApiCall[], route: string) => all.filter((call) => call.route === route)
/** The list's own requests (20 a page), not the cards' counts. */
const listCalls = (all: ApiCall[]) =>
  callsTo(all, 'GET /prospects').filter((call) => call.query.limit === '20')

const $ = <T extends HTMLElement = HTMLElement>(selector: string) =>
  document.querySelector<T>(selector)

async function find<T extends HTMLElement = HTMLElement>(selector: string): Promise<T> {
  return vi.waitFor(() => {
    const el = $<T>(selector)
    if (!el) throw new Error(`${selector} not found`)
    return el
  })
}

const values = (extra: Partial<ProspectFormValues> = {}): ProspectFormValues => ({
  ...emptyProspectForm(),
  first_name: ' Kouassi ',
  last_name: 'Yao',
  email: 'kouassi@example.com ',
  phone_number: '+2250700000000',
  ...extra,
})

describe('prospect helpers', () => {
  it('offers every open stage in pipeline order, reject and reopen; never close', () => {
    expect(offeredActions(['schedule_visit', 'rejected', 'closed'])).toEqual({
      steps: ['schedule_visit'],
      reject: true,
      reopen: false,
    })
    expect(
      offeredActions(['custom_step', 'approve', 'submit_application', 'reject', 'close']),
    ).toEqual({
      steps: ['submit_application', 'approve', 'custom_step'],
      reject: true,
      reopen: false,
    })
    expect(offeredActions(['reopen'])).toEqual({ steps: [], reject: false, reopen: true })
  })

  it('shows a reason only when someone wrote it', () => {
    expect(writtenReason('schedule_visit')).toBe('')
    expect(writtenReason(' Budget too low ')).toBe('Budget too low')
    expect(writtenReason(undefined)).toBe('')
  })

  it('turns failures into sentences, never the backend text', () => {
    const err = (status: number, code: string, message = code) =>
      new ApiError(status, code, message)
    expect(prospectErrorKey(err(409, 'conflict', 'prospect with this email already exists'))).toBe(
      'prospects.errors.duplicateEmail',
    )
    expect(
      prospectErrorKey(err(409, 'conflict', 'phone number already in use by another prospect')),
    ).toBe('prospects.errors.duplicatePhone')
    expect(
      prospectErrorKey(
        err(409, 'conflict', 'transition action not available for current prospect status'),
      ),
    ).toBe('prospects.errors.actionNotAvailable')
    expect(prospectErrorKey(err(400, 'invalid_salutation'))).toBe('prospects.errors.salutation')
    expect(prospectErrorKey(err(404, 'not_found'))).toBe('prospects.errors.notFound')
    expect(prospectErrorKey(err(0, 'network_error'))).toBe('prospects.errors.network')
    expect(prospectErrorKey(err(500, 'server_error', 'pq: boom'))).toBe('prospects.errors.generic')
    expect(prospectErrorKey(err(409, 'PROFORMA_TERMS_LOCKED'))).toBe(
      'prospects.errors.proformaTermsLocked',
    )
    expect(prospectErrorKey(err(409, 'UNIT_ALREADY_LEASED'))).toBe(
      'prospects.errors.proformaUnitLeased',
    )
    expect(
      prospectErrorKey(err(400, 'bad_request', 'invalid application data: date of birth required')),
    ).toBe('prospects.errors.applicationInvalid')
    expect(prospectErrorKey(err(409, 'conflict', 'Vetting is already in progress'))).toBe(
      'prospects.errors.vettingInProgress',
    )
  })

  it('sends a new prospect as a rental one, with only what was filled in', () => {
    expect(toCreateProspectPayload(values(), 'XOF')).toEqual({
      email: 'kouassi@example.com',
      first_name: 'Kouassi',
      last_name: 'Yao',
      phone_number: '+2250700000000',
      engagement_type: 'rental',
      source: 'walk_in',
    })
    expect(
      toCreateProspectPayload(
        values({
          salutation: 'mrs',
          desired_move_date: '2027-02-01',
          budget_min: '100 000',
          notes: ' Ground floor ',
          source: 'referral',
        }),
        'XOF',
      ),
    ).toEqual({
      email: 'kouassi@example.com',
      first_name: 'Kouassi',
      last_name: 'Yao',
      phone_number: '+2250700000000',
      salutation: 'mrs',
      engagement_type: 'rental',
      desired_move_date: '2027-02-01T00:00:00Z',
      budget_range: { min: { amount: 100000, currency: 'XOF' }, currency: 'XOF' },
      source: 'referral',
      notes: 'Ground floor',
    })
  })

  it('sends the prospect’s properties back unchanged on edit and clears a removed budget', () => {
    const original = { ...PROSPECT, interested_properties: ['property-1', 'property-2'] }
    expect(toUpdateProspectPayload(values(), 'XOF', original)).toEqual({
      first_name: 'Kouassi',
      last_name: 'Yao',
      phone_number: '+2250700000000',
      salutation: '',
      engagement_type: 'rental',
      interested_properties: ['property-1', 'property-2'],
      budget_range: { currency: 'XOF' },
      notes: '',
    })
  })

  it('checks the budget and the move-in date', () => {
    const today = '2026-12-22'
    const schema = prospectFormSchema('XOF', { today })
    const issues = (v: ProspectFormValues, s = schema) =>
      (s.safeParse(v).error?.issues ?? []).map((i) => `${i.path.join('.')}:${i.message}`)
    expect(issues(values({ budget_min: '200000', budget_max: '100000' }))).toEqual([
      'budget_max:prospects.validation.maxBelowMin',
    ])
    expect(issues(values({ budget_min: '0' }))).toEqual([
      'budget_min:prospects.validation.amountInvalid',
    ])
    expect(issues(values({ budget_min: '10.5' }))).toEqual([
      'budget_min:prospects.validation.amountInvalid',
    ])
    expect(issues(values({ email: 'kouassi' }))).toEqual([
      'email:prospects.validation.emailInvalid',
    ])
    // A new move-in date is today or later.
    expect(issues(values({ desired_move_date: '2026-12-21' }))).toEqual([
      'desired_move_date:prospects.validation.moveDatePast',
    ])
    expect(issues(values({ desired_move_date: '2026-12-22' }))).toEqual([])
    // Editing: a saved date that has passed may stay, not be emptied.
    const editing = prospectFormSchema('XOF', { today, savedMoveDate: '2026-12-01' })
    expect(issues(values({ desired_move_date: '2026-12-01' }), editing)).toEqual([])
    expect(issues(values({ desired_move_date: '2026-12-02' }), editing)).toEqual([
      'desired_move_date:prospects.validation.moveDatePast',
    ])
    expect(issues(values(), editing)).toEqual([
      'desired_move_date:prospects.validation.moveDateKept',
    ])
  })

  it('checks the application and sends it in the backend shape', () => {
    const today = '2026-12-22'
    const schema = applicationSchema('XOF', today)
    const filled: ApplicationValues = {
      ...emptyApplication(),
      date_of_birth: '1990-05-01',
      street: 'Rue des Jardins',
      city: 'Abidjan',
      country: "Côte d'Ivoire",
      emergency_name: 'Adjoua Yao',
      emergency_phone: '+2250701020304',
      employer_contact_name: 'Awa Test',
      employer_contact_phone: '+2250707070707',
      monthly_income: '450000',
      references: [
        { name: 'Konan Test', relationship: 'employer', phone: '+2250701020304', years_known: '3' },
      ],
      consent_credit_check: true,
    }
    const issues = (v: ApplicationValues) =>
      (schema.safeParse(v).error?.issues ?? []).map((i) => `${i.path.join('.')}:${i.message}`)
    expect(issues(filled)).toEqual([])
    // Born less than 18 years ago; no consent.
    expect(issues({ ...filled, date_of_birth: '2009-01-01', consent_credit_check: false })).toEqual(
      [
        'consent_credit_check:prospects.validation.consentRequired',
        'date_of_birth:prospects.validation.adultOnly',
      ],
    )
    expect(issues({ ...filled, references: [] })).toEqual([
      'references:prospects.validation.referenceRequired',
    ])

    const payload = toApplicationPayload(filled, 'XOF')
    expect(payload.personal_info).toEqual({
      date_of_birth: '1990-05-01T00:00:00Z',
      number_of_children: 0,
      previous_address: { street: 'Rue des Jardins', city: 'Abidjan', country: "Côte d'Ivoire" },
      emergency_contact: { name: 'Adjoua Yao', phone_number: '+2250701020304' },
    })
    expect(payload.employment_info).toEqual({
      employment_status: 'employed',
      employer_contact: { name: 'Awa Test', phone_number: '+2250707070707' },
      monthly_income: { amount: 450000, currency: 'XOF' },
      income_verified: false,
      years_employed: 0,
    })
    expect(payload.references).toEqual([
      { name: 'Konan Test', relationship: 'employer', phone: '+2250701020304', years_known: 3 },
    ])
    expect(payload.consent_credit_check).toBe(true)
  })

  it('asks a justification, a later date or a note only where the backend does', () => {
    const issues = (schema: ReturnType<typeof proformaStepSchema>, text = '', until = '') =>
      (schema.safeParse({ text, valid_until: until }).error?.issues ?? []).map((i) => i.message)
    expect(issues(proformaStepSchema('accept', { justificationRequired: false }))).toEqual([])
    expect(issues(proformaStepSchema('accept', { justificationRequired: true }))).toEqual([
      'prospects.validation.justificationRequired',
    ])
    expect(issues(proformaStepSchema('reject', { justificationRequired: false }))).toEqual([
      'prospects.validation.rejectNoteRequired',
    ])
    expect(issues(proformaStepSchema('approve', { justificationRequired: false }))).toEqual([])
    const extend = proformaStepSchema('extend', {
      justificationRequired: false,
      validUntil: '2027-01-06T09:00:00Z',
    })
    expect(issues(extend)).toEqual(['prospects.validation.validUntilRequired'])
    expect(issues(extend, '', '2027-01-06')).toEqual(['prospects.validation.validUntilLater'])
    expect(issues(extend, '', '2027-01-07')).toEqual([])
  })

  it('hides reasons the backend wrote itself', () => {
    for (const reason of [
      'prospect created',
      'vetting process started',
      'vetting completed successfully',
    ])
      expect(writtenReason(reason)).toBe('')
  })
})

describe('prospects list', () => {
  it('lists prospects with their stage and budget, and opens one', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt('/en/agency/prospects')
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-status-prospect-1"]'))

    expect(wrapper.get('[data-testid="prospect-status-prospect-1"]').text()).toBe('New')
    // The old app's columns: name, email, phone, status, source, created, actions.
    expect(wrapper.findAll('[data-testid="prospects-table"] th').map((th) => th.text())).toEqual([
      'Name',
      'Email',
      'Phone',
      'Status',
      'Source',
      'Created',
      'Actions',
    ])
    const row = wrapper.get('[data-testid="prospect-row"]').text()
    expect(row).toContain('Kouassi Yao')
    expect(row).toContain('kouassi@example.com')
    expect(row).toContain('+225 07 00 00 0000')
    expect(row).toContain('Website')
    expect(lastCall(listCalls(calls))!.query).toEqual({ page: '1', limit: '20' })

    await wrapper.get('[data-testid="prospect-link"]').trigger('click')
    // The prospect page is a lazy chunk; its first load can be slow in a full parallel run.
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.prospects.view'), {
      timeout: 5000,
    })
  })

  it('counts the prospects at each stage on the cards', async () => {
    signedIn({
      'GET /prospects': (_b, _i, query) =>
        ok({
          prospects: Array.from(
            { length: query.status === 'approved' ? 3 : query.status === 'applicant' ? 100 : 1 },
            (_, n) => ({ ...PROSPECT, id: `p-${n}` }),
          ),
          total: 140,
          page: 1,
          page_size: Number(query.limit),
        }),
    })
    const { wrapper } = await mountAt('/en/agency/prospects')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="prospect-kpi-approved"]').text()).toContain('3'),
    )
    expect(wrapper.get('[data-testid="prospect-kpi-total"]').text()).toContain('140')
    // Applicants = applied + in vetting (as in the old app); a count reaching the largest page is "100+".
    expect(wrapper.get('[data-testid="prospect-kpi-applicants"]').text()).toContain('100+')
    expect(wrapper.get('[data-testid="prospect-kpi-vetting"]').text()).toContain('1')
    // The old app's order.
    expect(
      wrapper.findAll('[data-testid^="prospect-kpi-"]').map((c) => c.attributes('data-testid')),
    ).toEqual([
      'prospect-kpi-total',
      'prospect-kpi-applicants',
      'prospect-kpi-approved',
      'prospect-kpi-vetting',
    ])
  })

  /** Opens a row's menu (Reka opens on Enter; the content is teleported to <body>). */
  async function openRowMenu(wrapper: Awaited<ReturnType<typeof mountAt>>['wrapper'], id: string) {
    await vi.waitFor(() => wrapper.get(`[data-testid="prospect-actions-${id}"]`))
    await wrapper.get(`[data-testid="prospect-actions-${id}"]`).trigger('keydown', { key: 'Enter' })
    await flushPromises()
    return find('[data-testid="prospect-row-edit"]')
  }

  it('edits a prospect from its row menu, in the same dialog as its page', async () => {
    const calls = signedIn({
      'PUT /prospects/prospect-1': (body) =>
        ok({ prospect: { ...PROSPECT, ...(body as Partial<ApiProspect>) } }),
    })
    const { wrapper } = await mountAt('/en/agency/prospects')
    const edit = await openRowMenu(wrapper, 'prospect-1')
    // The next steps come from the workflow, read when the menu opens.
    await find('[data-testid="prospect-row-step-schedule_visit"]')
    expect($('[data-testid="prospect-row-reject"]')).not.toBeNull()
    edit.click()
    const dialog = await find('[data-testid="prospect-form-dialog"]')
    const first = dialog.querySelector<HTMLInputElement>('input[name="first_name"]')!
    await vi.waitFor(() => expect(first.value).toBe('Kouassi'))
    first.value = 'Kouadio'
    first.dispatchEvent(new Event('input'))
    await flushPromises()
    $('[data-testid="prospect-form-submit"]')!.click()
    await vi.waitFor(() => expect(callsTo(calls, 'PUT /prospects/prospect-1')).toHaveLength(1))
    expect(callsTo(calls, 'PUT /prospects/prospect-1')[0]!.body).toMatchObject({
      first_name: 'Kouadio',
    })
    // Stays on the list.
    expect(router.currentRoute.value.name).toBe('agency.prospects')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="prospect-saved"]').text()).toContain('were saved.'),
    )
  })

  it('runs a workflow step and rejects from the row menu', async () => {
    const vetting = { ...PROSPECT, status: 'in_vetting' }
    const calls = signedIn({
      'GET /prospects': ok({ prospects: [vetting], total: 1, page: 1, page_size: 20 }),
      ...at('in_vetting', ['approve', 'rejected', 'closed']),
      'PATCH /prospects/prospect-1': (body) =>
        ok({
          prospect: {
            ...vetting,
            status: (body as { action: string }).action === 'reject' ? 'rejected' : 'approved',
          },
        }),
    })
    const { wrapper } = await mountAt('/en/agency/prospects')
    await openRowMenu(wrapper, 'prospect-1')
    ;(await find('[data-testid="prospect-row-step-approve"]')).click()
    await find('[data-testid="prospect-step-dialog"]')
    $('[data-testid="prospect-step-confirm"]')!.click()
    await vi.waitFor(() =>
      expect(callsTo(calls, 'PATCH /prospects/prospect-1')[0]?.body).toEqual({
        action: 'approve',
      }),
    )
    await vi.waitFor(() => expect($('[data-testid="prospect-step-dialog"]')).toBeNull())

    await openRowMenu(wrapper, 'prospect-1')
    ;(await find('[data-testid="prospect-row-reject"]')).click()
    const reason = await find<HTMLTextAreaElement>('[data-testid="prospect-reject-reason"]')
    reason.value = 'Revenus insuffisants pour le loyer demandé.'
    reason.dispatchEvent(new Event('input'))
    await flushPromises()
    $('[data-testid="prospect-reject-confirm"]')!.click()
    await vi.waitFor(() =>
      expect(callsTo(calls, 'PATCH /prospects/prospect-1')[1]?.body).toEqual({
        action: 'reject',
        reason: 'Revenus insuffisants pour le loyer demandé.',
      }),
    )
  })

  it('searches by email or phone on the server', async () => {
    const calls = signedIn()
    const { wrapper } = await mountAt('/en/agency/prospects')
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-status-prospect-1"]'))
    await wrapper.get('[data-testid="prospect-search"]').setValue('kouassi@')
    await vi.waitFor(() =>
      expect(lastCall(listCalls(calls))!.query).toEqual({
        page: '1',
        limit: '20',
        email: 'kouassi@',
      }),
    )
    expect(router.currentRoute.value.query).toMatchObject({ q: 'kouassi@' })
    await wrapper.get('[data-testid="prospect-search"]').setValue('0700')
    await vi.waitFor(() => expect(lastCall(listCalls(calls))!.query.phone).toBe('0700'))
  })

  it('filters on the server and pages without a count when filtered', async () => {
    const calls = signedIn({
      'GET /prospects': (_b, _i, query) =>
        ok({
          prospects: Array.from({ length: 20 }, (_, n) => ({ ...PROSPECT, id: `p-${n}` })),
          // The backend counts every prospect, whatever the filters (#29).
          total: 57,
          page: Number(query.page),
          page_size: 20,
        }),
    })
    const { wrapper } = await mountAt('/en/agency/prospects?status=approved')
    await vi.waitFor(() => wrapper.get('[data-testid="prospects-pager"]'))

    expect(lastCall(listCalls(calls))!.query).toEqual({
      page: '1',
      limit: '20',
      status: 'approved',
    })
    expect(wrapper.get('[data-testid="prospects-pager"]').text()).not.toContain('57')
    expect(wrapper.get('[data-testid="prospects-pager"]').text()).toContain('Page 1')

    await wrapper.get('[data-testid="prospects-next"]').trigger('click')
    await vi.waitFor(() => expect(lastCall(listCalls(calls))!.query.page).toBe('2'))
    expect(router.currentRoute.value.query).toMatchObject({ status: 'approved', page: '2' })

    await wrapper.get('[data-testid="clear-filters"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({}))
    await vi.waitFor(() =>
      expect(lastCall(listCalls(calls))!.query).toEqual({ page: '1', limit: '20' }),
    )
    expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false)
  })

  it('offers to add the first prospect, and a retry when loading fails', async () => {
    signedIn({ 'GET /prospects': ok({ prospects: [], total: 0, page: 1, page_size: 20 }) })
    const { wrapper } = await mountAt('/en/agency/prospects')
    await vi.waitFor(() => wrapper.get('[data-testid="prospects-empty-new"]'))
    expect(wrapper.get('[data-testid="prospects-empty"]').text()).toContain('No prospects yet')
    wrapper.unmount()

    let failing = true
    signedIn({
      'GET /prospects': () =>
        failing
          ? fail(500, 'server_error')
          : ok({ prospects: [PROSPECT], total: 1, page: 1, page_size: 20 }),
    })
    const second = await mountAt('/en/agency/prospects?source=website')
    await vi.waitFor(() => second.wrapper.get('[data-testid="prospects-error"]'))
    failing = false
    await second.wrapper.get('[data-testid="prospects-retry"]').trigger('click')
    await vi.waitFor(() => second.wrapper.get('[data-testid="prospect-status-prospect-1"]'))
    expect(second.wrapper.find('[data-testid="prospects-error"]').exists()).toBe(false)
  })
})

/** A field in the open dialog (dialogs render outside the page). */
const field = (selector: string) => new DOMWrapper(document.querySelector<HTMLElement>(selector)!)
const dialogErrors = (dialog: string) =>
  [...document.querySelectorAll(`[data-testid="${dialog}"] [data-slot="form-message"]`)].map((m) =>
    m.textContent?.trim(),
  )

async function openNewForm() {
  const { wrapper } = await mountAt('/en/agency/prospects')
  await vi.waitFor(() => wrapper.get('[data-testid="new-prospect"]'))
  await wrapper.get('[data-testid="new-prospect"]').trigger('click')
  await find('[data-testid="prospect-form"]')
  return wrapper
}

async function fillIn() {
  await field('[data-testid="prospect-form"] input[name="first_name"]').setValue('Kouassi')
  await field('[data-testid="prospect-form"] input[name="last_name"]').setValue('Yao')
  await field('[data-testid="prospect-form"] input[name="email"]').setValue('kouassi@example.com')
  await field('[data-testid="prospect-form"] input[name="phone_number"]').setValue('+2250700000000')
}

const submitForm = () => $('[data-testid="prospect-form-submit"]')!.click()

describe('new prospect', () => {
  it('adds a prospect in a dialog and confirms it on their page', async () => {
    const calls = signedIn({
      'POST /prospects': [201, { success: true, message: 'Created', data: { prospect: PROSPECT } }],
    })
    const wrapper = await openNewForm()
    await fillIn()

    await field('[data-testid="prospect-form"] input[name="budget_max"]').setValue('250000')
    await field('[data-testid="prospect-form-notes"]').setValue('Calls after 5pm')

    submitForm()
    await vi.waitFor(() => expect(callsTo(calls, 'POST /prospects')).toHaveLength(1))
    expect(callsTo(calls, 'POST /prospects')[0]!.body).toEqual({
      email: 'kouassi@example.com',
      first_name: 'Kouassi',
      last_name: 'Yao',
      phone_number: '+2250700000000',
      engagement_type: 'rental',
      budget_range: { max: { amount: 250000, currency: 'XOF' }, currency: 'XOF' },
      source: 'walk_in',
      notes: 'Calls after 5pm',
    })

    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.prospects.view'))
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-saved"]'))
    expect(wrapper.get('[data-testid="prospect-saved"]').text()).toContain('Kouassi Yao was added.')
  })

  it('asks for the required fields before sending', async () => {
    const calls = signedIn()
    await openNewForm()
    submitForm()
    await vi.waitFor(() =>
      expect(dialogErrors('prospect-form-dialog')).toEqual([
        'Enter the first name.',
        'Enter the last name.',
        'Enter the email.',
        'Enter the phone number.',
      ]),
    )
    expect(callsTo(calls, 'POST /prospects')).toHaveLength(0)
  })

  it('says when the email is already a prospect and keeps the dialog open', async () => {
    signedIn({
      'POST /prospects': [
        409,
        { error: 'conflict', message: 'prospect with this email already exists' },
      ],
    })
    await openNewForm()
    await fillIn()
    submitForm()
    const error = await find('[data-testid="prospect-form-error"]')
    expect(error.textContent?.trim()).toBe('A prospect with this email already exists.')
    expect(router.currentRoute.value.name).toBe('agency.prospects')
    expect($('[data-testid="prospect-form-dialog"]')).not.toBeNull()
  })
})

async function openProspect(path = '/en/agency/prospects/prospect-1') {
  const { wrapper } = await mountAt(path)
  await vi.waitFor(() => wrapper.get('[data-testid="prospect-detail-header"]'))
  return wrapper
}

describe('edit prospect', () => {
  it('edits in a dialog: the email is locked and the changes are saved', async () => {
    const calls = signedIn({
      'PUT /prospects/prospect-1': (body) =>
        ok({
          prospect: { ...PROSPECT, phone_number: (body as { phone_number: string }).phone_number },
        }),
    })
    const wrapper = await openProspect()
    await wrapper.get('[data-testid="prospect-edit"]').trigger('click')
    await find('[data-testid="prospect-form"]')
    await vi.waitFor(() =>
      expect($<HTMLInputElement>('input[name="budget_min"]')?.value).toBe('100000'),
    )

    // As in the old app: no property to choose, and the source doesn't change.
    expect($('[data-testid="prospect-form-property"]')).toBeNull()
    expect($('[data-testid="prospect-form-source"]')).toBeNull()
    expect($<HTMLInputElement>('input[name="email"]')!.disabled).toBe(true)
    expect($<HTMLInputElement>('input[name="budget_min"]')!.value).toBe('100000')

    await field('input[name="phone_number"]').setValue('+2250711111111')
    await field('input[name="budget_min"]').setValue('')
    await field('input[name="budget_max"]').setValue('')
    submitForm()

    await vi.waitFor(() => expect(callsTo(calls, 'PUT /prospects/prospect-1')).toHaveLength(1))
    expect(callsTo(calls, 'PUT /prospects/prospect-1')[0]!.body).toEqual({
      first_name: 'Kouassi',
      last_name: 'Yao',
      phone_number: '+2250711111111',
      salutation: 'mr',
      engagement_type: 'rental',
      interested_properties: ['property-1'],
      desired_move_date: '2027-02-01T00:00:00Z',
      budget_range: { currency: 'XOF' },
      notes: 'Prefers a ground floor.',
    })
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-saved"]'))
    expect(wrapper.get('[data-testid="prospect-saved"]').text()).toContain(
      'Changes to Kouassi Yao were saved.',
    )
    await vi.waitFor(() => expect($('[data-testid="prospect-form-dialog"]')).toBeNull())
  })
})

const at = (status: string, transitions: string[], extra: Partial<ApiProspectDetail> = {}) => ({
  'GET /prospects/prospect-1': ok({ prospect: { ...PROSPECT, status, ...extra } }),
  'GET /prospects/prospect-1/transitions': ok({
    current_status: status,
    workflow_type: 'prospect_to_renter',
    transitions,
  }),
})

describe('prospect page', () => {
  it('shows who they are, what they want and their history', async () => {
    signedIn()
    const wrapper = await openProspect()

    expect(wrapper.get('h1').text()).toBe('Mr Kouassi Yao')
    expect(wrapper.get('[data-testid="prospect-status"]').text()).toBe('New')
    expect(wrapper.get('[data-testid="prospect-source"]').text()).toBe('Website')
    expect(wrapper.get('[data-testid="prospect-budget"]').text()).toMatch(/100,000.*200,000/)
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="prospect-interest"]').text()).toContain('Résidence Test'),
    )
    expect(wrapper.get('[data-testid="prospect-notes"]').text()).toContain(
      'Prefers a ground floor.',
    )
    expect(wrapper.findAll('[data-testid="prospect-history-entry"]')).toHaveLength(1)
    expect(wrapper.find('[data-testid="prospect-lease"]').exists()).toBe(false)
    // No application or vetting yet.
    expect(wrapper.find('[data-testid="prospect-application"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="prospect-vetting"]').exists()).toBe(false)
  })

  it('lists the prospect’s invoices and receipts and downloads one', async () => {
    const RECEIPT = {
      id: 'file-1',
      original_name: 'receipt-0001.pdf',
      file_name: 'f1.pdf',
      file_size: 20480,
      mime_type: 'application/pdf',
      uploaded_at: '2026-12-21T10:00:00Z',
    }
    const calls = signedIn({
      'GET /files': (_b, _i, query) =>
        ok({ files: query.type === 'receipts' ? [RECEIPT] : [], total: 0, limit: 50, offset: 0 }),
      // The mock answers every route as JSON; the bytes don't matter here.
      'GET /files/file-1/download': ok('%PDF'),
    })
    const createObjectURL = vi.fn<(blob: Blob) => string>(() => 'blob:receipt')
    vi.stubGlobal(
      'URL',
      Object.assign(URL, { createObjectURL, revokeObjectURL: vi.fn<(url: string) => void>() }),
    )
    const wrapper = await openProspect()
    await vi.waitFor(() => wrapper.get('[data-testid="entity-file"]'))
    expect(wrapper.get('[data-testid="prospect-documents"]').text()).toContain('receipt-0001.pdf')
    expect(wrapper.get('[data-testid="prospect-documents"]').text()).toContain('No invoices yet.')
    expect(
      callsTo(calls, 'GET /files').map((c) => [
        c.query.entity_type,
        c.query.type,
        c.query.exclude_type,
      ]),
    ).toEqual(
      expect.arrayContaining([
        ['prospect', undefined, 'receipts'],
        ['prospect', 'receipts', undefined],
      ]),
    )
    await wrapper.get('[aria-label="Download receipt-0001.pdf"]').trigger('click')
    await vi.waitFor(() => expect(callsTo(calls, 'GET /files/file-1/download')).toHaveLength(1))
    await vi.waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
  })

  describe('document preview and delete', () => {
    const doc = (over: Record<string, unknown> = {}) => ({
      id: 'file-1',
      original_name: 'receipt-0001.pdf',
      file_name: 'f1.pdf',
      file_size: 20480,
      mime_type: 'application/pdf',
      uploaded_at: '2026-12-21T10:00:00Z',
      uploaded_by: 'user-1',
      ...over,
    })
    const body = () => new DOMWrapper(document.body)

    async function openWith(file: ReturnType<typeof doc>, extra: Handlers = {}) {
      const revoke = vi.fn<(url: string) => void>()
      const createObjectURL = vi.fn<(blob: Blob) => string>(() => 'blob:preview')
      vi.stubGlobal('URL', Object.assign(URL, { createObjectURL, revokeObjectURL: revoke }))
      const calls = signedIn({
        'GET /files': (_b, _i, query) =>
          ok({ files: query.type === 'receipts' ? [file] : [], total: 0 }),
        ...extra,
      })
      const wrapper = await openProspect()
      await vi.waitFor(() => wrapper.get('[data-testid="entity-file"]'))
      return { wrapper, calls, createObjectURL, revoke }
    }

    it('previews a PDF from an object URL and revokes it on close', async () => {
      const { wrapper, createObjectURL, revoke } = await openWith(doc(), {
        'GET /files/file-1/download': ok('%PDF'),
      })
      await wrapper.get('[aria-label="Preview receipt-0001.pdf"]').trigger('click')
      await vi.waitFor(() =>
        expect(body().get('[data-testid="file-preview"] iframe').attributes('src')).toBe(
          'blob:preview',
        ),
      )
      // The type comes from the allowlist, whatever the response claimed.
      expect(createObjectURL.mock.calls[0]![0].type).toBe('application/pdf')
      await body().get('[data-slot="dialog-close"]').trigger('click')
      await vi.waitFor(() => expect(revoke).toHaveBeenCalledWith('blob:preview'))
    })

    it('never loads a type that could run script', async () => {
      const { wrapper, calls, createObjectURL } = await openWith(
        doc({ original_name: 'logo.svg', mime_type: 'image/svg+xml' }),
      )
      await wrapper.get('[aria-label="Preview logo.svg"]').trigger('click')
      await vi.waitFor(() =>
        expect(body().get('[data-testid="file-preview"]').text()).toContain('cannot be previewed'),
      )
      expect(callsTo(calls, 'GET /files/file-1/download')).toHaveLength(0)
      expect(createObjectURL).not.toHaveBeenCalled()
    })

    it('deletes after confirmation and reloads the list', async () => {
      const { wrapper, calls } = await openWith(doc(), { 'DELETE /files/file-1': ok(null) })
      const listed = callsTo(calls, 'GET /files').length
      await wrapper.get('[aria-label="Delete receipt-0001.pdf"]').trigger('click')
      expect(callsTo(calls, 'DELETE /files/file-1')).toHaveLength(0)
      await vi.waitFor(() => body().get('[data-testid="confirm-action-confirm"]'))
      await body().get('[data-testid="confirm-action-confirm"]').trigger('click')
      await vi.waitFor(() => expect(document.body.textContent).toContain('Document deleted.'))
      expect(callsTo(calls, 'DELETE /files/file-1')).toHaveLength(1)
      expect(callsTo(calls, 'GET /files').length).toBeGreaterThan(listed)
    })

    it.each([
      [403, 'Only the person who uploaded this document'],
      [404, 'already deleted'],
      [500, 'could not be deleted'],
    ])('reports a %i on delete', async (status, message) => {
      const { wrapper } = await openWith(doc(), {
        'DELETE /files/file-1': fail(status, 'x', 'x'),
      })
      await wrapper.get('[aria-label="Delete receipt-0001.pdf"]').trigger('click')
      await vi.waitFor(() => body().get('[data-testid="confirm-action-confirm"]'))
      await body().get('[data-testid="confirm-action-confirm"]').trigger('click')
      await vi.waitFor(() => expect(document.body.textContent).toContain(message))
    })

    it('offers no delete on a document someone else uploaded', async () => {
      const { wrapper } = await openWith(doc({ uploaded_by: 'user-2' }))
      expect(wrapper.find('[aria-label="Delete receipt-0001.pdf"]').exists()).toBe(false)
      expect(wrapper.find('[aria-label="Preview receipt-0001.pdf"]').exists()).toBe(true)
    })
  })

  it('shows the application and the vetting result', async () => {
    signedIn({
      ...at('in_vetting', ['approve', 'rejected'], {
        application_submitted_at: '2026-12-21T09:00:00Z',
        vetting_started_at: '2026-12-21T10:00:00Z',
        personal_info: { date_of_birth: '1990-05-01T00:00:00Z', nationality: 'Ivorian' },
        employment_info: {
          employment_status: 'employed',
          employer_name: 'Société Test',
          monthly_income: { amount: 450000, currency: 'XOF' },
        },
        references: [
          { name: 'Konan Test', relationship: 'employer', phone: '+2250701020304', years_known: 3 },
        ],
        consent_credit_check: true,
      }),
      'GET /prospects/prospect-1/vetting-status': ok({
        prospect_id: 'prospect-1',
        status: 'in_progress',
        overall_score: 62,
        pass_threshold: 70,
        completed_steps: 2,
        total_steps: 4,
        started_at: '2026-12-21T10:00:00Z',
        passed: false,
      }),
    })
    const wrapper = await openProspect()
    const application = wrapper.get('[data-testid="prospect-application"]').text()
    expect(application).toContain('Employed')
    expect(application).toContain('Société Test')
    expect(application).toContain('Konan Test')
    expect(application).toContain('Known for 3 years')
    expect(application).toContain('Credit check agreed')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="prospect-vetting"]').text()).toContain(
        '2 of 4 checks done',
      ),
    )
    expect(wrapper.get('[data-testid="prospect-vetting"]').text()).toContain('62 / 70')
    expect(wrapper.find('[data-testid="prospect-vetting-result"]').exists()).toBe(false)
  })

  it('says when a vetting has no checks, instead of an empty progress and a 0 score', async () => {
    signedIn({
      ...at('in_vetting', ['approve', 'rejected'], {
        application_submitted_at: '2026-12-21T09:00:00Z',
        vetting_started_at: '2026-12-21T10:00:00Z',
      }),
      'GET /prospects/prospect-1/vetting-status': ok({
        prospect_id: 'prospect-1',
        status: 'pending',
        overall_score: 0,
        pass_threshold: 60,
        completed_steps: 0,
        total_steps: 0,
        passed: false,
      }),
    })
    const wrapper = await openProspect()
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-vetting-no-checks"]'))
    const card = wrapper.get('[data-testid="prospect-vetting"]').text()
    expect(card).toContain('No checks are set up for this vetting.')
    expect(card).not.toContain('0 / 60')
  })

  it('moves to the next stage after confirming, and offers no close', async () => {
    const calls = signedIn({
      ...at('delivering', ['hand_over_keys', 'rejected', 'closed']),
      'POST /prospects/prospect-1/transition': ok({
        prospect: {
          ...PROSPECT,
          status: 'keys_handed_over',
          status_history: [
            ...PROSPECT.status_history!,
            {
              from_status: 'delivering',
              to_status: 'keys_handed_over',
              transition_at: '2026-12-22T09:00:00Z',
              transition_by: 'user-1',
              reason: 'hand_over_keys',
            },
          ],
        },
      }),
    })
    const wrapper = await openProspect()
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-action-hand_over_keys"]'))
    expect(wrapper.find('[data-testid="prospect-action-reject"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="prospect-actions"]').text()).not.toMatch(/close/i)

    await wrapper.get('[data-testid="prospect-action-hand_over_keys"]').trigger('click')
    expect((await find('[data-testid="prospect-step-dialog"]')).textContent).toContain(
      'Hand over the keys to Kouassi Yao?',
    )
    await field('[data-testid="prospect-step-note"]').setValue('Two sets of keys')
    $('[data-testid="prospect-step-confirm"]')!.click()

    await vi.waitFor(() =>
      expect(callsTo(calls, 'POST /prospects/prospect-1/transition')).toHaveLength(1),
    )
    expect(callsTo(calls, 'POST /prospects/prospect-1/transition')[0]!.body).toEqual({
      action: 'hand_over_keys',
      reason: 'Two sets of keys',
    })
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="prospect-status"]').text()).not.toBe('New'),
    )
    // The stage change has no written reason: none is shown.
    const latest = wrapper.findAll('[data-testid="prospect-history-entry"]')[0]!
    expect(latest.text()).not.toContain('hand_over_keys')
    expect(callsTo(calls, 'GET /prospects/prospect-1/transitions').length).toBeGreaterThan(1)
  })

  it('schedules a visit on the calendar, then moves the prospect', async () => {
    const calls = signedIn({
      'GET /schedules/definitions': (_b, _i, query) =>
        ok({
          definitions:
            query.category === 'calendar_event'
              ? [
                  { id: 'definition-0', schedule_type: 'calendar_meeting' },
                  { id: 'definition-1', schedule_type: 'calendar_viewing' },
                ]
              : [],
        }),
      'POST /schedules/events': [
        201,
        { success: true, message: 'Created', data: { id: 'event-1' } },
      ],
      'POST /prospects/prospect-1/transition': ok({
        prospect: { ...PROSPECT, status: 'visiting' },
      }),
    })
    const wrapper = await openProspect()
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-action-schedule_visit"]'))
    await wrapper.get('[data-testid="prospect-action-schedule_visit"]').trigger('click')
    await find('[data-testid="prospect-visit-dialog"]')
    // The prospect's property is already chosen; the title and place follow it; today, 09:00 to 10:00.
    await vi.waitFor(() =>
      expect($('[data-testid="visit-chosen"]')?.textContent).toContain('Résidence Test'),
    )
    await vi.waitFor(() =>
      expect(($('[data-testid="visit-title"]') as HTMLInputElement).value).toBe(
        'Visit: Résidence Test – Mr Kouassi Yao',
      ),
    )
    expect(($('[data-testid="visit-location"]') as HTMLInputElement).value).toBe('Résidence Test')
    expect(($('[data-testid="visit-description"]') as HTMLTextAreaElement).value).toBe(
      'Prospect: Mr Kouassi Yao',
    )
    $('[data-testid="prospect-visit-confirm"]')!.click()

    await vi.waitFor(() =>
      expect(callsTo(calls, 'POST /prospects/prospect-1/transition')).toHaveLength(1),
    )
    const event = callsTo(calls, 'POST /schedules/events')[0]!.body as Record<string, unknown>
    expect(event).toMatchObject({
      definition_id: 'definition-1',
      calendar_event_type: 'viewing',
      event_title: 'Visit: Résidence Test – Mr Kouassi Yao',
      event_location: 'Résidence Test',
      event_description: 'Prospect: Mr Kouassi Yao',
      is_all_day: false,
    })
    // The same properties: the prospect is not updated.
    expect(callsTo(calls, 'PUT /prospects/prospect-1')).toHaveLength(0)
    expect(callsTo(calls, 'POST /prospects/prospect-1/transition')[0]!.body).toEqual({
      action: 'schedule_visit',
    })
    await vi.waitFor(() => expect($('[data-testid="prospect-visit-dialog"]')).toBeNull())
  })

  it('starts vetting, then reads the prospect again (the answer is the vetting record)', async () => {
    let status = 'applicant'
    const calls = signedIn({
      'GET /prospects/prospect-1': () =>
        ok({
          prospect: { ...PROSPECT, status, application_submitted_at: '2026-12-21T09:00:00Z' },
        }),
      'GET /prospects/prospect-1/transitions': () =>
        ok({
          current_status: status,
          workflow_type: 'prospect_to_renter',
          transitions:
            status === 'applicant' ? ['start_vetting', 'rejected'] : ['approve', 'rejected'],
        }),
      'PATCH /prospects/prospect-1': () => {
        status = 'in_vetting'
        return ok({ vetting_workflow_id: 'vetting-1', status: 'pending' })
      },
    })
    const wrapper = await openProspect()
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-action-start_vetting"]'))
    await wrapper.get('[data-testid="prospect-action-start_vetting"]').trigger('click')
    await find('[data-testid="prospect-vetting-dialog"]')
    $('[data-testid="vetting-standard"]')!.click()
    await flushPromises()
    $('[data-testid="prospect-vetting-confirm"]')!.click()

    await vi.waitFor(() =>
      expect(callsTo(calls, 'PATCH /prospects/prospect-1')[0]?.body).toEqual({
        action: 'start_vetting',
        workflow_type: 'standard',
        auto_approve: false,
      }),
    )
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="prospect-status"]').text()).toBe('Vetting'),
    )
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-action-approve"]'))
    expect(wrapper.find('[data-testid="prospect-action-start_vetting"]').exists()).toBe(false)
  })

  it('rejects only with a reason', async () => {
    const calls = signedIn({
      'PATCH /prospects/prospect-1': () => ok({ prospect: { ...PROSPECT, status: 'rejected' } }),
    })
    const wrapper = await openProspect()
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-action-reject"]'))
    await wrapper.get('[data-testid="prospect-action-reject"]').trigger('click')

    const dialog = await find('[data-testid="prospect-reject-dialog"]')
    $('[data-testid="prospect-reject-confirm"]')!.click()
    await vi.waitFor(() => expect(dialog.textContent).toContain('Enter a reason.'))
    expect(callsTo(calls, 'PATCH /prospects/prospect-1')).toHaveLength(0)

    await new DOMWrapper(
      $<HTMLTextAreaElement>('[data-testid="prospect-reject-reason"]')!,
    ).setValue('Budget too low')
    $('[data-testid="prospect-reject-confirm"]')!.click()
    await vi.waitFor(() => expect(callsTo(calls, 'PATCH /prospects/prospect-1')).toHaveLength(1))
    expect(callsTo(calls, 'PATCH /prospects/prospect-1')[0]!.body).toEqual({
      action: 'reject',
      reason: 'Budget too low',
    })
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="prospect-status"]').text()).toBe('Rejected'),
    )
    await vi.waitFor(() => expect($('[data-testid="prospect-reject-dialog"]')).toBeNull())
  })

  it('opens the long steps on their own page', async () => {
    signedIn(at('approved', ['create_lease', 'rejected', 'closed'], { lease_id: 'lease-1' }))
    const wrapper = await openProspect()
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-action-create_lease"]'))
    expect(wrapper.get('[data-testid="prospect-lease"]').attributes('href')).toBe(
      '/en/agency/leases/lease-1',
    )
    await wrapper.get('[data-testid="prospect-action-create_lease"]').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.prospects.lease'))
  })

  it('says when a step is no longer open', async () => {
    signedIn({
      ...at('delivering', ['hand_over_keys', 'rejected']),
      'POST /prospects/prospect-1/transition': [
        409,
        {
          error: 'conflict',
          message: 'transition action not available for current prospect status',
        },
      ],
    })
    const wrapper = await openProspect()
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-action-hand_over_keys"]'))
    await wrapper.get('[data-testid="prospect-action-hand_over_keys"]').trigger('click')
    ;(await find('[data-testid="prospect-step-confirm"]')).click()
    await vi.waitFor(() =>
      expect($('[data-testid="prospect-step-error"]')?.textContent).toContain(
        'This step is no longer available.',
      ),
    )
  })

  it('says when the prospect does not exist', async () => {
    signedIn({ 'GET /prospects/prospect-1': fail(404, 'not_found') })
    const { wrapper } = await mountAt('/en/agency/prospects/prospect-1')
    await vi.waitFor(() => wrapper.get('[data-testid="prospect-load-error"]'))
    expect(wrapper.get('[data-testid="prospect-load-error"]').text()).toContain(
      "This prospect doesn't exist or was removed.",
    )
  })
})

describe('application page', () => {
  it('asks for what the backend requires before sending', async () => {
    const calls = signedIn(at('visiting', ['submit_application', 'rejected']))
    const { wrapper } = await mountAt('/en/agency/prospects/prospect-1/application')
    await vi.waitFor(() => wrapper.get('[data-testid="application-form"]'))
    expect(wrapper.findAll('[data-testid="application-reference"]')).toHaveLength(1)
    await wrapper.get('[data-testid="application-add-reference"]').trigger('click')
    expect(wrapper.findAll('[data-testid="application-reference"]')).toHaveLength(2)

    await wrapper.get('[data-testid="application-form"]').trigger('submit')
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-slot="form-message"]').map((m) => m.text())).toEqual(
        expect.arrayContaining([
          'Enter the date of birth.',
          'Enter the street.',
          "Enter the reference's name.",
          'The applicant must agree to the credit check.',
        ]),
      ),
    )
    expect(callsTo(calls, 'PATCH /prospects/prospect-1')).toHaveLength(0)
  })

  it('says when the application was already sent', async () => {
    signedIn(
      at('applicant', ['start_vetting'], { application_submitted_at: '2026-12-21T09:00:00Z' }),
    )
    const { wrapper } = await mountAt('/en/agency/prospects/prospect-1/application')
    await vi.waitFor(() => wrapper.get('[data-testid="application-already-sent"]'))
    expect(wrapper.find('[data-testid="application-form"]').exists()).toBe(false)
  })
})

const UNIT = { id: 'unit-1', unit_number: 'B2', unit_type: 'apartment', status: 'available' }
const RULES = {
  billing_role: 'first',
  rules_only: true,
  currency: 'XOF',
  deposit_months: 2,
  prepaid_months: 1,
  profile_rules: [],
  fee_rules: [],
  lines: null,
  total_minor: 0,
}
const VERSION = {
  id: 'proforma-1',
  lease_id: 'lease-1',
  version: 1,
  created_at: '2026-12-21T09:00:00Z',
}
const proformaAt = (extra: Partial<ApiProforma> = {}): ApiProforma => ({
  validity_days: 15,
  history: [],
  ...extra,
})
const DRAFT_LEASE = {
  id: 'lease-1',
  lease_number: 'LSE-0001',
  status: 'draft',
  property_id: 'property-1',
  unit_id: 'unit-1',
  engagement_id: 'eng-1',
  monthly_rent: { amount: 150000, currency: 'XOF' },
  security_deposit: { amount: 300000, currency: 'XOF' },
  lease_type: 'residential',
  start_date: '2027-02-01T00:00:00Z',
  end_date: '2028-01-31T00:00:00Z',
  created_at: '2026-12-21T09:00:00Z',
  updated_at: '2026-12-21T09:00:00Z',
}

function leasePage(extra: Handlers = {}) {
  const calls = signedIn({
    ...at('approved', ['create_lease', 'rejected']),
    'GET /settings/config/first-invoice': ok(RULES),
    'GET /properties/property-1/engagements': ok([ENGAGEMENT]),
    'GET /properties/property-1/units': ok({ units: [UNIT] }),
    'GET /leases/lease-1': ok({ lease: DRAFT_LEASE }),
    ...extra,
  })
  return calls
}

async function openLeasePage() {
  const { wrapper } = await mountAt('/en/agency/prospects/prospect-1/lease')
  await vi.waitFor(() => wrapper.get('[data-testid="proforma-panel"]'))
  return wrapper
}

describe('lease offer page', () => {
  it('offers only the prospect’s properties and saves the terms without a renter', async () => {
    const calls = leasePage({
      'GET /prospects/prospect-1/proforma': ok(proformaAt()),
      'PUT /prospects/prospect-1/lease-terms': ok(
        proformaAt({ lease_id: 'lease-1', current: { ...VERSION, status: 'draft' } }),
      ),
    })
    const wrapper = await openLeasePage()
    expect(wrapper.get('[data-testid="proforma-hint"]').text()).toContain('valid for 15 days')
    // Its one rentable property is chosen, and its one unit.
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="lease-form-property"]').text()).toContain('Résidence Test'),
    )
    expect(wrapper.find('[data-testid="lease-form-property-search"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="lease-form-renter"]').exists()).toBe(false)
    // The move-in date the prospect asked for starts the lease.
    await wrapper.get('[data-testid="lease-form-rent"]').setValue('150000')
    await flushPromises()

    await wrapper.get('[data-testid="proforma-save"]').trigger('click')
    await vi.waitFor(() =>
      expect(callsTo(calls, 'PUT /prospects/prospect-1/lease-terms')).toHaveLength(1),
    )
    const body = callsTo(calls, 'PUT /prospects/prospect-1/lease-terms')[0]!.body as Record<
      string,
      unknown
    >
    expect(body).toMatchObject({
      property_id: 'property-1',
      unit_id: 'unit-1',
      engagement_id: 'eng-1',
      monthly_rent: { amount: 150000, currency: 'XOF' },
      security_deposit: { amount: 300000, currency: 'XOF' },
      start_date: '2027-02-01T00:00:00Z',
      end_date: '2028-01-31T00:00:00Z',
    })
    expect(body).not.toHaveProperty('renter_id')
    expect(body).not.toHaveProperty('new_renter')
    await vi.waitFor(() => wrapper.get('[data-testid="proforma-saved"]'))
    expect(wrapper.get('[data-testid="proforma-status"]').text()).toBe('Draft')
    expect(callsTo(calls, 'PATCH /prospects/prospect-1/proforma')).toHaveLength(0)
  })

  it('loads the saved terms back and keeps them when saved again', async () => {
    const money = (amount: number) => ({ amount, currency: 'XOF' })
    const calls = leasePage({
      'GET /leases/lease-1': ok({
        lease: {
          ...DRAFT_LEASE,
          lease_terms: {
            payment_day: 5,
            smoking_allowed: true,
            late_fee_percentage: 0,
            late_fee_amount: money(5000),
            special_conditions: ['No sign on the front wall'],
          },
          rental_conditions: { parking_spaces: 2, parking_included: true, max_pets: 1 },
          settings: {
            payment_profile: {
              due_day: 5,
              lead_time_days: 7,
              first_payment: { prepaid_rent_months: 3, fee_codes: ['agency_fee'] },
            },
          },
        },
      }),
      'GET /prospects/prospect-1/proforma': ok(
        proformaAt({ lease_id: 'lease-1', current: { ...VERSION, status: 'draft' } }),
      ),
      'PUT /prospects/prospect-1/lease-terms': ok(
        proformaAt({ lease_id: 'lease-1', current: { ...VERSION, status: 'draft' } }),
      ),
    })
    const wrapper = await openLeasePage()
    const field = (testid: string) =>
      (wrapper.get(`[data-testid="${testid}"]`).element as HTMLInputElement).value
    expect(field('lease-form-due-day')).toBe('5')
    expect(field('lease-form-conditions')).toBe('No sign on the front wall')

    await wrapper.get('[data-testid="proforma-save"]').trigger('click')
    await vi.waitFor(() =>
      expect(callsTo(calls, 'PUT /prospects/prospect-1/lease-terms')).toHaveLength(1),
    )
    const body = callsTo(calls, 'PUT /prospects/prospect-1/lease-terms')[0]!.body
    expect(body).toMatchObject({
      lease_terms: {
        payment_day: 5,
        smoking_allowed: true,
        late_fee_percentage: 0,
        late_fee_amount: money(5000),
        special_conditions: ['No sign on the front wall'],
      },
      rental_conditions: { parking_spaces: 2, parking_included: true, max_pets: 1 },
      settings: {
        payment_profile: {
          due_day: 5,
          lead_time_days: 7,
          first_payment: { prepaid_rent_months: 3, fee_codes: ['agency_fee'] },
        },
      },
    })
    expect(body).not.toHaveProperty('commission_override')
    expect(body).not.toHaveProperty('rent_withholding')
  })

  it('locks sent terms; accepting terms that differ asks a justification', async () => {
    const DIFF = [
      { section: 'each_period', code: 'rent', label: 'Rent', default: 160000, proposed: 150000 },
    ]
    const calls = leasePage({
      'GET /prospects/prospect-1/proforma': ok(
        proformaAt({
          lease_id: 'lease-1',
          approval: { required: true, mode: 'any_change', diff: DIFF },
          current: {
            ...VERSION,
            status: 'issued',
            issued_at: '2026-12-21T10:00:00Z',
            valid_until: '2027-01-05T10:00:00Z',
            total_minor: 450000,
            currency: 'XOF',
          },
        }),
      ),
      'PATCH /prospects/prospect-1/proforma': ok(
        proformaAt({ lease_id: 'lease-1', current: { ...VERSION, status: 'pending_approval' } }),
      ),
    })
    const wrapper = await openLeasePage()
    await vi.waitFor(() => wrapper.get('[data-testid="proforma-locked"]'))
    expect(wrapper.find('[data-testid="proforma-save"]').exists()).toBe(false)
    expect(wrapper.get<HTMLFieldSetElement>('fieldset').element.disabled).toBe(true)
    expect(wrapper.find('[data-testid="proforma-needs-approval"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="proforma-diff"]').text()).toMatch(/Rent.*160,000.*150,000/)

    await wrapper.get('[data-testid="proforma-accept"]').trigger('click')
    const dialog = await find('[data-testid="proforma-step-dialog"]')
    expect(dialog.textContent).toContain('Send for approval')
    $('[data-testid="proforma-step-confirm"]')!.click()
    await vi.waitFor(() => expect(dialog.textContent).toContain('Explain why the terms differ.'))
    expect(callsTo(calls, 'PATCH /prospects/prospect-1/proforma')).toHaveLength(0)

    await field('[data-testid="proforma-step-text"]').setValue(
      'Long-term renter, pays a year ahead',
    )
    $('[data-testid="proforma-step-confirm"]')!.click()
    await vi.waitFor(() =>
      expect(callsTo(calls, 'PATCH /prospects/prospect-1/proforma')).toHaveLength(1),
    )
    expect(callsTo(calls, 'PATCH /prospects/prospect-1/proforma')[0]!.body).toEqual({
      action: 'accept',
      justification: 'Long-term renter, pays a year ahead',
    })
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="proforma-status"]').text()).toBe('Waiting for approval'),
    )
  })

  it('lets an approver decide, and creates the lease once agreed', async () => {
    let agreed = false
    const calls = leasePage({
      'GET /prospects/prospect-1/proforma': () =>
        ok(
          proformaAt({
            lease_id: 'lease-1',
            current: { ...VERSION, status: agreed ? 'agreed' : 'pending_approval' },
          }),
        ),
      'PATCH /prospects/prospect-1/proforma/versions/1': () => {
        agreed = true
        return ok(proformaAt({ lease_id: 'lease-1', current: { ...VERSION, status: 'agreed' } }))
      },
      'POST /prospects/prospect-1/transition': ok({
        prospect: { ...PROSPECT, status: 'lease_created', lease_id: 'lease-1' },
      }),
    })
    const wrapper = await openLeasePage()
    await vi.waitFor(() => wrapper.get('[data-testid="proforma-approve"]'))
    expect(wrapper.find('[data-testid="proforma-reject"]').exists()).toBe(true)

    await wrapper.get('[data-testid="proforma-approve"]').trigger('click')
    ;(await find('[data-testid="proforma-step-confirm"]')).click()
    await vi.waitFor(() =>
      expect(callsTo(calls, 'PATCH /prospects/prospect-1/proforma/versions/1')).toHaveLength(1),
    )
    expect(callsTo(calls, 'PATCH /prospects/prospect-1/proforma/versions/1')[0]!.body).toEqual({
      approval: { decision: 'approved' },
    })

    await vi.waitFor(() => wrapper.get('[data-testid="proforma-create_lease"]'))
    await wrapper.get('[data-testid="proforma-create_lease"]').trigger('click')
    ;(await find('[data-testid="proforma-step-confirm"]')).click()
    await vi.waitFor(() =>
      expect(callsTo(calls, 'POST /prospects/prospect-1/transition')[0]?.body).toEqual({
        action: 'create_lease',
      }),
    )
    await vi.waitFor(() => expect(router.currentRoute.value.name).toBe('agency.prospects.view'))
  })

  it('says a lease can be offered only to an approved prospect', async () => {
    leasePage({
      ...at('applicant', ['start_vetting']),
      'GET /prospects/prospect-1/proforma': ok(proformaAt()),
    })
    const { wrapper } = await mountAt('/en/agency/prospects/prospect-1/lease')
    await vi.waitFor(() => wrapper.get('[data-testid="proforma-unavailable"]'))
    expect(wrapper.text()).toContain('A lease can be offered once the prospect is approved.')
  })
})

describe('rejected offer', () => {
  it('shows why the owner rejected the version before this draft', async () => {
    const rejected = {
      ...VERSION,
      status: 'superseded' as const,
      approval: { required: true, decision: 'rejected' as const, note: 'Rent is too low' },
    }
    const current = { ...VERSION, id: 'proforma-2', version: 2, status: 'draft' as const }
    leasePage({
      'GET /prospects/prospect-1/proforma': ok(
        proformaAt({ lease_id: 'lease-1', current, history: [current, rejected] }),
      ),
    })
    const wrapper = await openLeasePage()
    expect(wrapper.get('[data-testid="proforma-rejected"]').text()).toContain('Rent is too low')
  })
})

describe('interested property', () => {
  it('shows the property’s code, type, status and size', async () => {
    signedIn({
      'GET /properties/property-1': ok({
        property: {
          id: 'property-1',
          title: 'Test villa',
          city: 'Abidjan',
          property_code: 'WKX2P-SL3WB-J',
          property_type: 'villa',
          property_status: 'fully_rented',
          characteristics: { total_area: 300, bedrooms: 0, bathrooms: 0 },
        },
      }),
    })
    const { wrapper } = await mountAt('/en/agency/prospects/prospect-1')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="prospect-property"]').text()).toContain('WKX2P-SL3WB-J'),
    )
    const text = wrapper.get('[data-testid="prospect-property"]').text()
    expect(text).toContain('Villa')
    expect(text).toContain('Fully rented')
    expect(text).toContain('300 m²')
    expect(text).not.toContain('bath')
  })
})
