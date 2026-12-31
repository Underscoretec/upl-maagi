import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, type VueWrapper } from '@vue/test-utils'

import { engagementErrorKey } from '../features/engagements/api'
import { filtersFromQuery } from '../features/engagements/composables/useEngagementList'
import {
  allowedActions,
  commissionSummary,
  dayBefore,
  toDay,
  todayUtc,
} from '../features/engagements/display'
import {
  emptyEngagementForm,
  engagementFormSchema,
  engagementToFormValues,
  parseNumber,
  toCreatePayload,
  toUpdatePayload,
} from '../features/engagements/schema'
import type { ApiEngagement, ApiEngagementStatistics } from '../features/engagements/types'
import { REFRESH_TOKEN_KEY } from '../features/auth/store'
import type { ApiOwner } from '../features/owners/types'
import type { ApiProperty } from '../features/properties/types'
import { i18n } from '../i18n'
import { ApiError } from '../lib/api'
import { applyBrand } from '../lib/brand'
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
  localStorage.clear()
  setBrowserLanguages(['en-US'])
})

afterEach(() => {
  applyBrand(null)
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

// Invented places and people (docs/DEVELOPMENT_GUIDE.md §16).
function engagement(n: number, extra: Partial<ApiEngagement> = {}): ApiEngagement {
  return {
    id: `eng-${n}`,
    reference: `ENG-00${n}`,
    property_id: 'property-1',
    owner_id: 'owner-1',
    engagement_type: 'rental',
    status: 'active',
    start_date: '2026-03-01T00:00:00Z',
    end_date: null,
    commission_type: 'percent',
    commission_rate: 8,
    property_title: 'Résidence Test',
    property_neighborhood: 'Cocody',
    property_city: 'Abidjan',
    owner_name: 'Awa Koné',
    created_at: '2026-02-01T09:00:00Z',
    updated_at: '2026-02-01T09:00:00Z',
    ...extra,
  }
}

const PROPERTY: ApiProperty = {
  id: 'property-1',
  title: 'Résidence Test',
  property_type: 'villa',
  property_status: 'available',
  address: { street: 'Rue des Jardins', city: 'Abidjan', country: 'CI' },
  neighborhood: 'Cocody',
  city: 'Abidjan',
  characteristics: { total_area: 120, bedrooms: 3, bathrooms: 2 },
  property_code: 'VTEST-1',
  owner_id: 'owner-1',
  is_multi_unit: false,
}

const OWNER: ApiOwner = {
  id: 'owner-1',
  created_at: '2026-01-10T09:00:00Z',
  first_name: 'Awa',
  last_name: 'Koné',
  email: 'awa@example.com',
  phone: '+225 07 00 00 00',
  owner_type: 'individual',
  status: 'active',
  verification_status: 'verified',
  id_verification_status: 'verified',
  properties_count: 1,
}

const STATS: ApiEngagementStatistics = {
  total: 12,
  by_status: { active: 7, scheduled: 1, draft: 3, closed: 1 },
  by_type: { rental: 9, sales: 2, tax: 1 },
  by_type_and_status: {},
  expiring_soon: 2,
  drafts_count: 3,
  properties_without_active_rental: 0,
}

/** The backend's standard page (SendPaginatedResponse). */
const page = <T>(items: T[]) =>
  ok({
    items,
    total: items.length,
    page: 1,
    page_size: 20,
    total_pages: 1,
    has_next: false,
    has_previous: false,
  })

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
    'GET /engagements': page([engagement(1), engagement(2, { status: 'draft' })]),
    'GET /engagements/statistics': ok(STATS),
    'GET /properties': page([PROPERTY]),
    'GET /properties/property-1': ok({ property: PROPERTY }),
    'GET /properties/property-1/engagements': ok([engagement(1)]),
    'GET /owners/owner-1': ok(OWNER),
    ...extra,
  })
}

const calls = (all: ApiCall[], route: string) => all.filter((call) => call.route === route)

/** Open a row's "…" menu (it renders in a portal) and pick an item. */
async function chooseRowAction(wrapper: VueWrapper, id: string, action: string) {
  await wrapper.get(`[data-testid="engagement-actions-${id}"]`).trigger('keydown', { key: 'Enter' })
  await flushPromises()
  const item = document.querySelector<HTMLElement>(`[data-testid="engagement-action-${action}"]`)
  if (!item) throw new Error(`No "${action}" in the menu`)
  item.click()
  await flushPromises()
}

/**
 * Pick a day on a DatePicker: open its calendar (in a portal), turn to the
 * month with the month and year lists, click the day.
 */
/** Steps the open calendar with its arrows until it shows the month of `day`. */
async function showMonth(calendar: HTMLElement, day: string) {
  const month = day.slice(0, 7)
  for (let i = 0; i < 120; i++) {
    const shown = calendar
      .querySelector<HTMLElement>('[data-value]:not([data-outside-view])')!
      .getAttribute('data-value')!
      .slice(0, 7)
    if (shown === month) return
    const arrow = month < shown ? 'calendar-prev-button' : 'calendar-next-button'
    calendar.querySelector<HTMLElement>(`[data-slot="${arrow}"]`)!.click()
    await flushPromises()
  }
  throw new Error(`Could not reach ${month}`)
}

async function pickDate(testid: string, day: string) {
  document.querySelector<HTMLElement>(`[data-testid="${testid}"]`)!.click()
  await flushPromises()
  const calendar = () => document.querySelector<HTMLElement>('[data-testid="date-picker"]')!
  await showMonth(calendar(), day)
  const cell = calendar().querySelector<HTMLElement>(
    `[data-value="${day}"]:not([data-outside-view])`,
  )
  if (!cell) throw new Error(`No ${day} in the calendar`)
  cell.click()
  await flushPromises()
}

const t = (key: string, params?: Record<string, unknown>) => i18n.global.t(key, params ?? {})

describe('engagement helpers', () => {
  it('says the commission in words, in the reader’s format', () => {
    const base = engagement(1)
    expect(commissionSummary(base, t, 'en', 'XOF')).toBe('8% of rent collected')
    expect(
      commissionSummary(
        { ...base, engagement_type: 'tax', commission_type: 'fixed', commission_amount: 50000 },
        t,
        'en',
        'XOF',
      ),
    ).toMatch(/^F\sCFA\s?50,000 per year$/)
    expect(
      commissionSummary(
        {
          ...base,
          commission_type: 'tiered',
          commission_tier_mode: 'progressive',
          commission_tiers: [
            { up_to: 500000, rate: 8 },
            { up_to: null, rate: 5 },
          ],
        },
        t,
        'en',
        'XOF',
      ),
    ).toMatch(/^8% up to F\sCFA\s?500,000, then 5% \(progressive\)$/)
    expect(commissionSummary({ ...base, commission_rate: null }, t, 'en', 'XOF')).toBe(
      'No commission set',
    )
  })

  it('reads the filters from the URL, ignoring what is not valid', () => {
    expect(
      filtersFromQuery({
        page: '2',
        type: 'sales',
        status: 'active',
        expiring: '1',
        search: ' ENG ',
      }),
    ).toEqual({ page: 2, type: 'sales', status: 'active', expiring: true, search: 'ENG' })
    expect(filtersFromQuery({ page: '-1', type: 'lease', status: 'gone' })).toEqual({ page: 1 })
    // Only active engagements are "ending soon": with another status it is dropped.
    expect(filtersFromQuery({ status: 'scheduled', expiring: '1' })).toEqual({
      page: 1,
      status: 'scheduled',
    })
  })

  it('offers only the status changes the backend allows', () => {
    expect(allowedActions('draft')).toEqual(['activate', 'close'])
    expect(allowedActions('scheduled')).toEqual(['unschedule', 'close'])
    expect(allowedActions('active')).toEqual(['pause', 'close'])
    expect(allowedActions('paused')).toEqual(['activate', 'close'])
    expect(allowedActions('closed')).toEqual([])
  })

  it('works with calendar days and the API’s timestamps', () => {
    expect(toDay('2026-03-01T00:00:00Z')).toBe('2026-03-01')
    expect(dayBefore('2026-03-01')).toBe('2026-02-28')
    expect(todayUtc(new Date('2026-12-21T23:30:00Z'))).toBe('2026-12-21')
    expect(parseNumber('1 500,5')).toBe(1500.5)
    expect(parseNumber('')).toBeNaN()
  })

  it('sends dates as timestamps and only the chosen commission', () => {
    const values = engagementFormSchema.parse({
      ...emptyEngagementForm({ property_id: 'property-1' }, '2026-03-01'),
      end_mode: 'date',
      end_date: '2027-02-28',
      commission_type: 'tiered',
      commission_rate: '9',
      tiers: [
        { up_to: '500 000', rate: '8' },
        { up_to: '999', rate: '5' },
      ],
    })
    expect(toCreatePayload(values)).toEqual({
      property_id: 'property-1',
      engagement_type: 'rental',
      start_date: '2026-03-01T00:00:00Z',
      end_date: '2027-02-28T00:00:00Z',
      commission_type: 'tiered',
      commission_tier_mode: 'flat_by_band',
      // The last band is always open-ended.
      commission_tiers: [
        { up_to: 500000, rate: 8 },
        { up_to: null, rate: 5 },
      ],
    })
  })

  it('checks the commission and dates before saving', () => {
    const result = engagementFormSchema.safeParse({
      ...emptyEngagementForm({}, '2026-03-01'),
      end_mode: 'date',
      end_date: '2026-02-01',
      commission_rate: '120',
    })
    expect(result.success).toBe(false)
    const messages = result.success ? [] : result.error.issues.map((i) => i.message)
    expect(messages).toEqual(
      expect.arrayContaining([
        'engagements.validation.propertyRequired',
        'engagements.validation.endBeforeStart',
        'engagements.validation.rateInvalid',
      ]),
    )
  })

  it('updates the commission only when it changed, from the day chosen', () => {
    const saved = engagement(1, { end_date: '2027-02-28T00:00:00Z' })
    const unchanged = engagementFormSchema.parse({
      ...engagementToFormValues(saved, '2026-06-01'),
      end_mode: 'open',
      notes: 'Renegotiated',
    })
    expect(toUpdatePayload(unchanged, saved)).toEqual({
      // The start date of an active engagement is locked: not sent when unchanged.
      // Removing the end date sends null: the engagement becomes open-ended.
      end_date: null,
      notes: 'Renegotiated',
    })

    const changed = engagementFormSchema.parse({
      ...engagementToFormValues(saved, '2026-06-01'),
      commission_rate: '10',
    })
    expect(toUpdatePayload(changed, saved)).toMatchObject({
      commission_type: 'percent',
      commission_rate: 10,
      commission_effective_from: '2026-06-01T00:00:00Z',
    })
  })

  it('sends a start date only while the engagement is not running, or when it was edited', () => {
    const active = engagement(1)
    const values = engagementFormSchema.parse(engagementToFormValues(active, '2026-06-01'))
    expect(toUpdatePayload(values, active)).not.toHaveProperty('start_date')
    // A draft may still move its start date.
    const draft = engagement(2, { status: 'draft' })
    expect(
      toUpdatePayload(
        engagementFormSchema.parse(engagementToFormValues(draft, '2026-06-01')),
        draft,
      ),
    ).toHaveProperty('start_date', '2026-03-01T00:00:00Z')
  })

  it('words the new engagement error codes', () => {
    for (const code of [
      'ENGAGEMENT_START_DATE_LOCKED',
      'ENGAGEMENT_PROPERTY_NOT_FOUND',
      'ENGAGEMENT_PROPERTY_HAS_NO_OWNER',
    ]) {
      expect(engagementErrorKey(new ApiError(400, code, 'x'))).toBe(
        `engagements.errors.codes.${code}`,
      )
    }
  })

  it('explains a refused change in the user’s words, never the backend’s', () => {
    expect(engagementErrorKey(new ApiError(409, 'ENGAGEMENT_ALREADY_SCHEDULED', 'x'))).toBe(
      'engagements.errors.codes.ENGAGEMENT_ALREADY_SCHEDULED',
    )
    expect(engagementErrorKey(new ApiError(500, 'ENGAGEMENT_UNEXPECTED_ERROR', 'pq: …'))).toBe(
      'engagements.errors.generic',
    )
    expect(engagementErrorKey(new ApiError(403, 'forbidden', 'x'))).toBe(
      'engagements.errors.forbidden',
    )
  })
})

describe('engagements list', () => {
  it('shows the counts and each engagement with its property, owner, period and commission', async () => {
    const api = signedIn()
    const { wrapper } = await mountAt('/en/agency/engagements')
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="engagement-row"]')).toHaveLength(2),
    )

    expect(wrapper.get('[data-testid="engagement-kpi-total"]').text()).toContain('12')
    expect(wrapper.get('[data-testid="engagement-kpi-active"]').text()).toContain('7')
    expect(wrapper.get('[data-testid="engagement-kpi-expiring"]').text()).toContain('2')

    const row = wrapper.get('[data-testid="engagement-row"]').text()
    expect(row).toContain('ENG-001')
    expect(row).toContain('Rental')
    expect(row).toContain('Résidence Test')
    expect(row).toContain('Cocody, Abidjan')
    expect(row).toContain('Awa Koné')
    expect(row).toContain('Mar 1, 2026 – Open-ended')
    expect(row).toContain('8% of rent collected')
    expect(row).toContain('Active')

    expect(lastCall(calls(api, 'GET /engagements'))?.query).toMatchObject({
      page: '1',
      page_size: '20',
    })
    expect(document.title).toBe('Engagements · MAAGI')
  })

  it('filters from a count, and searches by property, owner or reference', async () => {
    const api = signedIn()
    const { wrapper } = await mountAt('/en/agency/engagements')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-row"]'))

    await wrapper.get('[data-testid="engagement-kpi-expiring"] a').trigger('click')
    await vi.waitFor(() =>
      expect(lastCall(calls(api, 'GET /engagements'))?.query.expiring).toBe('true'),
    )
    expect(router.currentRoute.value.query).toEqual({ expiring: '1' })

    await wrapper.get('[data-testid="engagement-search"]').setValue('ENG-002')
    await vi.waitFor(() =>
      expect(lastCall(calls(api, 'GET /engagements'))?.query.q).toBe('ENG-002'),
    )
    expect(router.currentRoute.value.query).toMatchObject({ search: 'ENG-002', expiring: '1' })
  })

  it('never asks for "ending soon" with a status that cannot end soon', async () => {
    const api = signedIn()
    const { wrapper } = await mountAt('/en/agency/engagements?type=rental&status=scheduled')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-row"]'))

    // "Ending soon" replaces the scheduled status.
    await wrapper.get('[data-testid="expiring-filter"]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.query).toEqual({ type: 'rental', expiring: '1' }),
    )
    await vi.waitFor(() =>
      expect(lastCall(calls(api, 'GET /engagements'))?.query).toMatchObject({
        type: 'rental',
        expiring: 'true',
      }),
    )
    expect(lastCall(calls(api, 'GET /engagements'))?.query.status).toBeUndefined()

    // A shared link with both shows the status alone, and asks for that.
    await router.replace('/en/agency/engagements?status=paused&expiring=1')
    await vi.waitFor(() =>
      expect(lastCall(calls(api, 'GET /engagements'))?.query.status).toBe('paused'),
    )
    expect(lastCall(calls(api, 'GET /engagements'))?.query.expiring).toBeUndefined()
    expect(wrapper.get('[data-testid="expiring-filter"]').attributes('data-state')).toBe('off')
  })

  it('opens the engagement from anywhere on its row; the property name opens the property', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/engagements')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-row"]'))

    // The owner's name is plain text: the click goes to the row.
    const firstRow = wrapper.findAll('[data-testid="engagement-row"]')[0]!
    await firstRow.findAll('td')[2]!.trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/engagements/eng-1'),
    )

    await router.push('/en/agency/engagements')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-property-link"]'))
    await wrapper.get('[data-testid="engagement-property-link"]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/properties/property-1'),
    )
  })

  it('says when nothing matches and clears the filters', async () => {
    signedIn({ 'GET /engagements': page([]) })
    const { wrapper } = await mountAt('/en/agency/engagements?status=paused')
    await vi.waitFor(() => wrapper.get('[data-testid="engagements-empty"]'))
    expect(wrapper.text()).toContain('No engagement matches')
    await wrapper.get('[data-testid="engagements-empty"] button').trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({}))
  })

  it('shows “Clear filters” in the toolbar only while a filter applies, and clears them all', async () => {
    signedIn({ 'GET /engagements': page([engagement(1)]) })
    const { wrapper } = await mountAt('/en/agency/engagements?type=rental&expiring=1&search=abc')
    const clear = await vi.waitFor(() => wrapper.get('[data-testid="clear-filters"]'))
    expect(clear.text()).toBe('Clear filters')
    await clear.trigger('click')
    await vi.waitFor(() => expect(router.currentRoute.value.query).toEqual({}))
    await vi.waitFor(() =>
      expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false),
    )
  })

  it('pauses an engagement from its menu and confirms it', async () => {
    const api = signedIn({
      'PATCH /engagements/eng-1': ok(engagement(1, { status: 'paused' })),
    })
    const { wrapper } = await mountAt('/en/agency/engagements')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-row"]'))

    await chooseRowAction(wrapper, 'eng-1', 'pause')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-notice"]').text()).toContain(
        'ENG-001 is paused.',
      ),
    )
    expect(lastCall(calls(api, 'PATCH /engagements/eng-1'))?.body).toEqual({ action: 'pause' })
    // The list and its counts reload.
    expect(calls(api, 'GET /engagements/statistics').length).toBeGreaterThan(1)
  })

  it('asks before replacing the active engagement of the service', async () => {
    let replaced = false
    const api = signedIn({
      'PATCH /engagements/eng-2': (body) => {
        if ((body as { replace_active?: boolean }).replace_active) {
          replaced = true
          return ok(engagement(2, { status: 'active' }))
        }
        return fail(409, 'ENGAGEMENT_ALREADY_ACTIVE')
      },
    })
    const { wrapper } = await mountAt('/en/agency/engagements')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-actions-eng-2"]'))

    await chooseRowAction(wrapper, 'eng-2', 'activate')
    await vi.waitFor(() => document.querySelector('[data-testid="replace-active-dialog"]'))
    const dialog = document.querySelector('[data-testid="replace-active-dialog"]')!
    // It ends the day before this one starts.
    expect(dialog.textContent).toContain('Feb 28, 2026')

    document.querySelector<HTMLElement>('[data-testid="replace-active-confirm"]')!.click()
    await vi.waitFor(() => expect(replaced).toBe(true))
    expect(lastCall(calls(api, 'PATCH /engagements/eng-2'))?.body).toEqual({
      action: 'activate',
      replace_active: true,
    })
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-notice"]').text()).toContain(
        'ENG-002 is now active.',
      ),
    )
  })

  it('closes an engagement on the day chosen', async () => {
    const api = signedIn({
      'PATCH /engagements/eng-1': ok(engagement(1, { status: 'closed' })),
    })
    const { wrapper } = await mountAt('/en/agency/engagements')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-row"]'))

    await chooseRowAction(wrapper, 'eng-1', 'close')
    await vi.waitFor(() => document.querySelector('[data-testid="close-engagement-dialog"]'))
    // Today, by default.
    expect(document.querySelector('[data-testid="close-engagement-date"]')!.textContent).toContain(
      new Intl.DateTimeFormat('en', { dateStyle: 'long', timeZone: 'UTC' }).format(
        new Date(`${todayUtc()}T00:00:00Z`),
      ),
    )

    // Days before the start can't be picked.
    document.querySelector<HTMLElement>('[data-testid="close-engagement-date"]')!.click()
    await flushPromises()
    const calendar = document.querySelector<HTMLElement>('[data-testid="date-picker"]')!
    await showMonth(calendar, '2026-03-01')
    // The start month is as far back as it goes.
    expect(
      calendar.querySelector('[data-slot="calendar-prev-button"]')!.hasAttribute('disabled'),
    ).toBe(true)
    // Closed again from its button (Escape would close the dialog too).
    document.querySelector<HTMLElement>('[data-testid="close-engagement-date"]')!.click()
    await flushPromises()

    await pickDate('close-engagement-date', '2026-06-30')
    document.querySelector<HTMLElement>('[data-testid="close-engagement-confirm"]')!.click()
    await vi.waitFor(() => expect(calls(api, 'PATCH /engagements/eng-1')).toHaveLength(1))
    expect(lastCall(calls(api, 'PATCH /engagements/eng-1'))?.body).toEqual({
      action: 'close',
      end_date: '2026-06-30',
    })
  })
})

describe('new engagement', () => {
  it('starts on the property and service from the property page, with its owner', async () => {
    signedIn()
    const { wrapper } = await mountAt(
      '/en/agency/engagements/new?property_id=property-1&type=sales',
    )
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-property"]').text()).toContain('Résidence Test'),
    )
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-property-owner"]').text()).toContain('Awa Koné'),
    )
    expect(wrapper.get('[data-testid="engagement-type-sales"]').attributes('data-state')).toBe(
      'checked',
    )
    expect(wrapper.text()).toContain('Percentage of the sale price')
    // The property's other engagements, beside the form.
    expect(wrapper.get('[data-testid="property-engagements"]').text()).toContain('ENG-001')
  })

  it('checks the form before sending anything', async () => {
    const api = signedIn()
    const { wrapper } = await mountAt('/en/agency/engagements/new')
    await vi.waitFor(() => wrapper.get('[data-testid="property-option-property-1"]'))

    await wrapper.get('[data-testid="engagement-save"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Choose a property.'))
    expect(wrapper.text()).toContain('Enter a percentage between 0 and 100.')
    expect(calls(api, 'POST /engagements')).toHaveLength(0)
  })

  it("offers the owner's properties only, and picks their only one", async () => {
    const api = signedIn()
    const { wrapper } = await mountAt('/en/agency/engagements/new?owner_id=owner-1')
    await vi.waitFor(() => wrapper.get('[data-testid="change-property"]'))
    expect(calls(api, 'GET /properties')[0]!.query).toMatchObject({ owner_id: 'owner-1' })
  })

  it('offers only a yearly fee for taxes', async () => {
    signedIn()
    const { wrapper } = await mountAt('/en/agency/engagements/new?type=tax')
    await vi.waitFor(() => wrapper.get('[data-testid="commission-type-fixed"]'))
    expect(wrapper.find('[data-testid="commission-type-percent"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="commission-type-tiered"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('Fee per year')
  })

  it('saves it, activates it and confirms on its page', async () => {
    const api = signedIn({
      'GET /engagements/eng-5': ok(engagement(5, { status: 'active' })),
      'POST /engagements': (body) => [
        201,
        { success: true, data: { ...engagement(5, { status: 'draft' }), ...(body as object) } },
      ],
      'PATCH /engagements/eng-5': ok(engagement(5, { status: 'active' })),
    })
    const { wrapper } = await mountAt('/en/agency/engagements/new')
    await vi.waitFor(() => wrapper.get('[data-testid="property-option-property-1"]'))
    await wrapper.get('[data-testid="property-option-property-1"]').trigger('click')
    await vi.waitFor(() => wrapper.get('[data-testid="change-property"]'))
    await pickDate('engagement-start', '2026-03-01')
    await wrapper.get('[data-testid="commission-rate"]').setValue('8,5')

    await wrapper.get('[data-testid="engagement-activate"]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/engagements/eng-5'),
    )

    expect(lastCall(calls(api, 'POST /engagements'))?.body).toEqual({
      property_id: 'property-1',
      engagement_type: 'rental',
      start_date: '2026-03-01T00:00:00Z',
      commission_type: 'percent',
      commission_rate: 8.5,
    })
    expect(lastCall(calls(api, 'PATCH /engagements/eng-5'))?.body).toEqual({ action: 'activate' })
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-notice"]').text()).toContain(
        'ENG-005 is now active.',
      ),
    )
  })

  it('keeps a refused engagement on the form with the reason', async () => {
    signedIn({ 'POST /engagements': fail(400, 'ENGAGEMENT_COMMISSION_RATE_INVALID') })
    const { wrapper } = await mountAt('/en/agency/engagements/new?property_id=property-1')
    await vi.waitFor(() => wrapper.get('[data-testid="change-property"]'))
    await wrapper.get('[data-testid="commission-rate"]').setValue('8')
    await wrapper.get('[data-testid="engagement-save"]').trigger('click')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-form-error"]').text()).toContain(
        'Enter a percentage between 0 and 100.',
      ),
    )
    expect(router.currentRoute.value.name).toBe('agency.engagements.new')
  })
})

describe('editing an engagement', () => {
  it('saves the notes without touching the commission', async () => {
    const api = signedIn({
      'GET /engagements/eng-1': ok(engagement(1)),
      'PATCH /engagements/eng-1': ok(engagement(1, { notes: 'Keys at the agency' })),
    })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-1/edit')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-form"]'))

    // Property and service are fixed once created.
    expect(wrapper.get('[data-testid="engagement-property"]').text()).toContain('Résidence Test')
    expect(wrapper.find('[data-testid="engagement-activate"]').exists()).toBe(false)

    await wrapper.get('[data-testid="engagement-notes"]').setValue('Keys at the agency')
    await wrapper.get('[data-testid="engagement-save"]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/engagements/eng-1'),
    )
    // The engagement is active: its start date is locked, so it is not sent.
    expect(lastCall(calls(api, 'PATCH /engagements/eng-1'))?.body).toEqual({
      notes: 'Keys at the agency',
    })
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-notice"]').text()).toContain(
        'ENG-001 was saved.',
      ),
    )
  })

  it('goes back to the engagement, not the list', async () => {
    signedIn({ 'GET /engagements/eng-1': ok(engagement(1)) })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-1/edit')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-form-back"]'))
    expect(wrapper.get('[data-testid="engagement-form-back"]').text()).toContain('ENG-001')
    await wrapper.get('[data-testid="engagement-form-back"]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/engagements/eng-1'),
    )
  })

  it('asks from when a new commission applies on a running engagement', async () => {
    signedIn({ 'GET /engagements/eng-1': ok(engagement(1)) })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-1/edit')
    await vi.waitFor(() => wrapper.get('[data-testid="commission-rate"]'))
    expect(wrapper.find('[data-testid="engagement-effective-from"]').exists()).toBe(false)
    await wrapper.get('[data-testid="commission-rate"]').setValue('10')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-effective-from"]'))
  })

  it('shows a closed engagement read-only', async () => {
    signedIn({ 'GET /engagements/eng-1': ok(engagement(1, { status: 'closed' })) })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-1/edit')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-closed"]'))
    expect(wrapper.find('[data-testid="engagement-save"]').exists()).toBe(false)
    expect(
      wrapper.get('[data-testid="engagement-notes"]').element.closest('fieldset')?.disabled,
    ).toBe(true)
  })

  it('says when the engagement does not exist', async () => {
    signedIn({ 'GET /engagements/nope': fail(404, 'ENGAGEMENT_NOT_FOUND') })
    const { wrapper } = await mountAt('/en/agency/engagements/nope/edit')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-load-error"]').text()).toContain(
        'This engagement could not be found.',
      ),
    )
  })
})

describe('engagement page', () => {
  it('shows what was agreed, its property and owner, and offers to edit it', async () => {
    signedIn({
      'GET /engagements/eng-1': ok(
        engagement(1, { end_date: '2027-02-28T00:00:00Z', notes: 'Keys at the agency' }),
      ),
    })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-1')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-detail-header"]'))

    expect(wrapper.get('h1').text()).toBe('ENG-001')
    expect(wrapper.get('[data-testid="engagement-status"]').text()).toBe('Active')
    expect(wrapper.get('[data-testid="engagement-detail-start"]').text()).toBe('Mar 1, 2026')
    expect(wrapper.get('[data-testid="engagement-detail-end"]').text()).toBe('Feb 28, 2027')
    expect(wrapper.get('[data-testid="engagement-commission-summary"]').text()).toBe(
      '8% of rent collected',
    )
    expect(wrapper.get('[data-testid="engagement-notes-card"]').text()).toContain(
      'Keys at the agency',
    )
    expect(wrapper.get('[data-testid="engagement-owner"]').text()).toBe(engagement(1).owner_name)
    expect(wrapper.get('[data-testid="engagement-property-link"]').attributes('href')).toBe(
      '/en/agency/properties/property-1',
    )
    expect(document.title).toBe('Engagement · MAAGI')

    await wrapper.get('[data-testid="edit-engagement"]').trigger('click')
    await vi.waitFor(() =>
      expect(router.currentRoute.value.fullPath).toBe('/en/agency/engagements/eng-1/edit'),
    )
  })

  it('lists the leases signed under a rental engagement', async () => {
    const lease = (n: number, status: string) => ({
      id: `lease-${n}`,
      lease_number: `BAIL-000${n}`,
      unit_id: null,
      renter_name: `Aya Traoré ${n}`,
      monthly_rent: { amount: 250_000, currency: 'XOF' },
      start_date: '2026-03-01T00:00:00Z',
      end_date: '2027-02-28T00:00:00Z',
      status,
    })
    const api = signedIn({
      'GET /engagements/eng-1': ok(engagement(1)),
      'GET /leases': ok({
        items: [lease(1, 'active'), lease(2, 'expired')],
        total: 52,
        page: 1,
        page_size: 50,
        total_pages: 2,
        has_next: true,
        has_previous: false,
      }),
    })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-1')
    await vi.waitFor(() =>
      expect(wrapper.findAll('[data-testid="engagement-lease-row"]')).toHaveLength(2),
    )
    const [first] = wrapper.findAll('[data-testid="engagement-lease-row"]')
    expect(first!.text()).toContain('BAIL-0001')
    expect(first!.text()).toContain('Aya Traoré 1')
    expect(first!.text()).toContain('250,000')
    expect(first!.text()).toContain('Active')
    // 52 in all, 2 shown here.
    expect(wrapper.get('[data-testid="engagement-leases-more"]').text()).toBe('and 50 more leases')
    expect(calls(api, 'GET /leases')[0]?.query).toMatchObject({ engagement_id: 'eng-1' })
  })

  it('says so when no lease was signed under the engagement', async () => {
    signedIn({ 'GET /engagements/eng-1': ok(engagement(1)), 'GET /leases': page([]) })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-1')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-leases"]').text()).toContain(
        'No lease has been signed under this engagement yet.',
      ),
    )
  })

  it('keeps the page and offers a retry when the leases cannot be loaded', async () => {
    signedIn({
      'GET /engagements/eng-1': ok(engagement(1)),
      // e.g. a user who may see engagements but not leases.
      'GET /leases': fail(403, 'forbidden'),
    })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-1')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-leases"]').text()).toContain(
        'The leases could not be loaded.',
      ),
    )
    expect(wrapper.find('[data-testid="engagement-detail-header"]').exists()).toBe(true)
  })

  it('has no leases card for a sales engagement', async () => {
    const api = signedIn({
      'GET /engagements/eng-1': ok(engagement(1, { engagement_type: 'sales' })),
    })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-1')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-detail-header"]'))
    expect(wrapper.find('[data-testid="engagement-leases"]').exists()).toBe(false)
    expect(calls(api, 'GET /leases')).toHaveLength(0)
  })

  it('changes the status from the page and confirms it', async () => {
    const api = signedIn({
      'GET /engagements/eng-1': ok(engagement(1)),
      'PATCH /engagements/eng-1': ok(engagement(1, { status: 'paused' })),
    })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-1')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-action-pause"]'))
    // Active: pause or close.
    expect(
      wrapper
        .findAll('[data-testid^="engagement-action-"]')
        .map((b) => b.attributes('data-testid')),
    ).toEqual(['engagement-action-pause', 'engagement-action-close'])

    await wrapper.get('[data-testid="engagement-action-pause"]').trigger('click')
    await vi.waitFor(() =>
      expect(lastCall(calls(api, 'PATCH /engagements/eng-1'))?.body).toEqual({ action: 'pause' }),
    )
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-notice"]').text()).toContain(
        'ENG-001 is paused.',
      ),
    )
  })

  it('shows a closed engagement without edit or status changes', async () => {
    signedIn({
      'GET /engagements/eng-4': ok(
        engagement(4, { status: 'closed', end_date: '2026-10-31T00:00:00Z' }),
      ),
    })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-4')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-closed"]'))
    expect(wrapper.find('[data-testid="edit-engagement"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid^="engagement-action-"]').exists()).toBe(false)
  })

  it('lists the bands of a tiered commission', async () => {
    signedIn({
      'GET /engagements/eng-1': ok(
        engagement(1, {
          commission_type: 'tiered',
          commission_rate: null,
          commission_tier_mode: 'progressive',
          commission_tiers: [
            { up_to: 500000, rate: 8 },
            { up_to: null, rate: 6.5 },
          ],
        }),
      ),
    })
    const { wrapper } = await mountAt('/en/agency/engagements/eng-1')
    await vi.waitFor(() => wrapper.get('[data-testid="engagement-bands"]'))
    const rows = wrapper
      .findAll('[data-testid="engagement-bands"] tbody tr')
      .map((row) => row.findAll('td').map((cell) => cell.text().replace(/\s+/g, ' ')))
    expect(rows).toHaveLength(2)
    expect(rows[0]![0]).toMatch(/^Up to F\sCFA\s?500,000$/)
    expect(rows[0]![1]).toBe('8%')
    expect(rows[1]![0]).toMatch(/^Above F\sCFA\s?500,000$/)
    expect(rows[1]![1]).toBe('6.5%')
    expect(wrapper.get('[data-testid="engagement-commission"]').text()).toContain('Progressive')
  })

  it('says when the engagement does not exist', async () => {
    signedIn({ 'GET /engagements/nope': fail(404, 'ENGAGEMENT_NOT_FOUND') })
    const { wrapper } = await mountAt('/en/agency/engagements/nope')
    await vi.waitFor(() =>
      expect(wrapper.get('[data-testid="engagement-load-error"]').text()).toBe(
        'This engagement could not be found.',
      ),
    )
  })
})
