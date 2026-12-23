import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  createRenter,
  exportRentersCsv,
  getRenterDetail,
  getRenterIdentity,
  getRenterStatementPreview,
  listRenters,
  listRenterLeases,
} from '@/features/renters/api'
import { renterDisplayName } from '@/features/renters/display'
import { isRetryable, renterErrorKey } from '@/features/renters/errors'
import {
  toCreateRenterPayload,
  toFinancialPayload,
  toIdentityPayload,
  toUpdateRenterPayload,
} from '@/features/renters/payload'
import { renterBasicsSchema } from '@/features/renters/schemas'
import type { ApiRenter } from '@/features/renters/types'
import { ApiError } from '@/lib/api'
import { readBlobText } from '@/lib/download'
import { i18n } from '../i18n'
import { fail, mockApi, ok } from './helpers'

const ID = '123e4567-e89b-12d3-a456-426614174000'
afterEach(() => vi.unstubAllGlobals())

const basics = {
  renter_type: 'individual' as const,
  salutation: '' as const,
  first_name: 'Awa',
  last_name: 'Koné',
  company_name: '',
  registration_number: '',
  contact_person_name: '',
  email: 'awa@example.com',
  phone: '+2250707080021',
  secondary_phone: '',
  date_of_birth: '',
}

describe('renter api', () => {
  it('never sends a request for an id that would reach another route', async () => {
    const calls = mockApi({})
    for (const bad of ['', '../x', `${ID}/full`, 'a?b=1']) {
      await expect(getRenterDetail(bad)).rejects.toMatchObject({ code: 'invalid_id' })
      await expect(listRenterLeases(bad, 1)).rejects.toMatchObject({ code: 'invalid_id' })
    }
    expect(calls).toHaveLength(0)
  })

  it('drops the clear-text ID number from the list and the detail', async () => {
    const renter = { id: ID, government_id: 'SECRET' }
    mockApi({
      'GET /renters': ok({ renter_profiles: [renter], total: 1, page: 1, page_size: 20 }),
      [`GET /renters/${ID}`]: ok({ renter }),
    })
    const page = await listRenters({ page: 1, pageSize: 25 })
    expect(JSON.stringify([page, await getRenterDetail(ID)])).not.toContain('SECRET')
  })

  it('sends only filter values the server accepts', async () => {
    const calls = mockApi({ 'GET /renters': ok({ renter_profiles: null, total: 0 }) })
    const page = await listRenters({
      page: 2,
      pageSize: 10,
      search: '  awa ',
      status: 'nope' as never,
      type: 'company',
    })
    expect(calls[0]!.query).toEqual({ page: '2', page_size: '10', q: 'awa', type: 'company' })
    expect(page).toMatchObject({ items: [], totalPages: 0 })
  })

  it('removes identity columns and formulas from the export', async () => {
    const csv =
      'renter_id,display_name,phone,id_type,id_number\n1,"=HYPERLINK(""x"")",+225 0707,passport,SECRET\n'
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(csv, { headers: { 'Content-Type': 'text/csv' } })),
    )
    const text = await readBlobText(await exportRentersCsv())
    expect(text).not.toContain('SECRET')
    expect(text).not.toContain('id_number')
    expect(text).toContain(`"'=HYPERLINK(""x"")",+225 0707`)
  })

  it('refuses an export or a preview that is not what it says', async () => {
    mockApi({
      'GET /renters/export': [200, '<html>login</html>'],
      [`GET /renters/${ID}/account-statement/preview`]: ok({ not: 'html' }),
    })
    await expect(exportRentersCsv()).rejects.toMatchObject({ code: 'export_invalid' })
    await expect(getRenterStatementPreview(ID, {})).rejects.toMatchObject({
      code: 'invalid_response',
    })
  })

  it('reads a missing identity as none, and keeps other failures', async () => {
    mockApi({ [`GET /renters/${ID}/identity`]: fail(404, 'not_found') })
    expect(await getRenterIdentity(ID)).toBeNull()
    mockApi({ [`GET /renters/${ID}/identity`]: fail(403, 'forbidden') })
    await expect(getRenterIdentity(ID)).rejects.toMatchObject({ status: 403 })
  })

  it('reads a renter’s leases under the documented name', async () => {
    const calls = mockApi({ 'GET /leases': ok({ leases: [{ id: 'l1' }], total: 1 }) })
    expect(await listRenterLeases(ID, 1)).toMatchObject({ total: 1, totalPages: 1 })
    expect(calls[0]!.query).toMatchObject({ renter_id: ID })
  })

  it('returns only the new renter id from a create', async () => {
    mockApi({ 'POST /renters': ok({ renter: { id: ID, government_id: 'SECRET' } }) })
    expect(await createRenter(toCreateRenterPayload(basics))).toBe(ID)
  })
})

describe('renter forms', () => {
  const paths = (value: unknown, schema = renterBasicsSchema) =>
    schema.safeParse(value).error?.issues.map((issue) => issue.path.join('.')) ?? []

  it('asks for the names that fit the renter type', () => {
    expect(paths(basics)).toEqual([])
    expect(paths({ ...basics, first_name: ' ', last_name: '' })).toEqual([
      'first_name',
      'last_name',
    ])
    expect(paths({ ...basics, renter_type: 'company' })).toEqual(['company_name'])
  })

  it('refuses a bad email, phone or birth date', () => {
    expect(paths({ ...basics, email: 'a@', phone: '0707', date_of_birth: '2999-01-01' })).toEqual([
      'email',
      'phone',
      'date_of_birth',
    ])
    expect(paths({ ...basics, date_of_birth: '2001-02-30' })).toContain('date_of_birth')
  })

  it('builds the documented request bodies', () => {
    expect(toCreateRenterPayload({ ...basics, date_of_birth: '1990-05-01' })).toMatchObject({
      date_of_birth: '1990-05-01T00:00:00Z',
      salutation: undefined,
    })
    expect(toUpdateRenterPayload(basics)).toMatchObject({ salutation: '', secondary_phone: '' })
    expect(toUpdateRenterPayload(basics)).not.toHaveProperty('renter_type')
    const money = {
      monthly_income: '1 500,50',
      credit_score: '',
      bank_name: '',
      account_type: '' as const,
      account_exists: false,
    }
    expect(toFinancialPayload(money, 'EUR').monthly_income).toEqual({
      amount: 150050,
      currency: 'EUR',
    })
    const identity = {
      government_id_type: 'passport' as const,
      government_id: '',
      nationality: '',
      place_of_birth: '',
    }
    expect(toIdentityPayload(identity)).toEqual({ government_id_type: 'passport' })
    expect(toIdentityPayload({ ...identity, government_id: 'AB1' })).toMatchObject({
      government_id: 'AB1',
      passport_number: 'AB1',
    })
  })
})

describe('renter messages', () => {
  const error = (status: number, code = 'x', message = 'x') => new ApiError(status, code, message)

  it('turns every failure into a translated key, never the server text', () => {
    const cases = [
      new Error('boom'),
      error(0, 'network_error'),
      error(400, 'INVALID_PHONE'),
      error(400, 'INVALID_RENTER_TYPE'),
      error(409, 'entitlement.quota_exceeded'),
      error(403),
      error(404),
      error(429),
      error(500),
    ]
    const keys = [
      ...cases.map((c) => renterErrorKey(c)),
      renterErrorKey(error(409), 'save'),
      renterErrorKey(error(409), 'delete'),
    ]
    expect(keys).toEqual(
      [
        'generic',
        'network',
        'invalidPhone',
        'invalidType',
        'quota',
        'forbidden',
        'notFound',
        'rateLimited',
        'server',
        'duplicateContact',
        'cannotDelete',
      ].map((name) => `renters.errors.${name}`),
    )
    for (const key of keys) {
      expect(i18n.global.te(key, 'en')).toBe(true)
      expect(i18n.global.te(key, 'fr')).toBe(true)
    }
  })

  it('offers a retry only when it can help', () => {
    expect([0, 429, 503].every((status) => isRetryable(error(status)))).toBe(true)
    expect([400, 403, 404, 409].some((status) => isRetryable(error(status)))).toBe(false)
  })

  it('names a company by its name and a person by theirs', () => {
    const renter = { renter_type: 'company', company_name: 'Sika SA', first_name: 'A' }
    expect(renterDisplayName(renter as ApiRenter)).toBe('Sika SA')
    expect(renterDisplayName({ renter_type: 'individual', email: 'a@b.co' } as ApiRenter)).toBe(
      'a@b.co',
    )
  })
})
