import { describe, expect, it } from 'vitest'

import { createRenterErrorKey } from '@/features/leases/api'
import {
  agencyTermsFrom,
  emptyLeaseForm,
  toCreateLeasePayload,
  toNewRenter,
} from '@/features/leases/create/schema'
import { toCreateRenterPayload } from '@/features/renters/payload'
import { apiRenterType, partyType, RENTER_TYPES } from '@/features/renters/types'
import { ApiError } from '@/lib/api/errors'
import { currencySymbol } from '@/lib/format'

/** What the New lease form sends must be what the backend stores (seen in the 2026-12-28 test). */

describe('renter categories', () => {
  it('offers only the categories the backend can store', () => {
    expect(RENTER_TYPES).toEqual(['individual', 'company', 'nonprofit', 'public_body'])
  })

  it('sends non-profit and public body under the names the backend stores', () => {
    expect(apiRenterType('nonprofit')).toBe('association')
    expect(apiRenterType('public_body')).toBe('government')
    expect(apiRenterType('company')).toBe('company')
    expect(apiRenterType('individual')).toBe('individual')
    // And reads them back as the same categories.
    expect(partyType('association')).toBe('nonprofit')
    expect(partyType('government')).toBe('public_body')
  })

  it('creates a non-profit renter as an association with its name', () => {
    const renter = {
      ...emptyLeaseForm().new_renter,
      renter_type: 'nonprofit',
      company_name: 'Abobo Hope Association',
      contact_person_name: 'Fanta Coulibaly',
      email: 'contact@abobo-hope.example.com',
      phone: '+2250102030405',
    }
    expect(toNewRenter(renter)).toMatchObject({
      renter_type: 'association',
      company_name: 'Abobo Hope Association',
      first_name: '',
      last_name: '',
    })
  })

  it('maps the category on the renters page too', () => {
    const payload = toCreateRenterPayload({
      renter_type: 'public_body',
      salutation: '',
      first_name: '',
      last_name: '',
      company_name: 'Angré Municipal Housing Agency',
      registration_number: '',
      contact_person_name: 'Koffi N’Guessan',
      email: 'housing@angre-mha.example.com',
      phone: '+2252722415566',
      secondary_phone: '',
      date_of_birth: '',
    })
    expect(payload.renter_type).toBe('government')
  })
})

describe('why a new renter was refused', () => {
  it('names a duplicate email or phone only on 409', () => {
    expect(createRenterErrorKey(new ApiError(409, 'conflict', 'exists'))).toBe(
      'leases.form.errors.renterDuplicate',
    )
  })
  it('asks to check the details on 400', () => {
    expect(createRenterErrorKey(new ApiError(400, 'bad_request', 'first name is required'))).toBe(
      'leases.form.errors.renterInvalid',
    )
  })
  it('says try again otherwise', () => {
    expect(createRenterErrorKey(new ApiError(500, 'server', 'boom'))).toBe(
      'leases.form.errors.renterCreate',
    )
  })
})

describe('lease terms left as they are', () => {
  const defaults = { depositMonths: 2, prepaidMonths: 2 }
  const form = () => ({
    ...emptyLeaseForm(),
    renter_mode: 'existing' as const,
    renter_id: 'r1',
    engagement_id: 'e1',
    property_id: 'p1',
    unit_id: 'u1',
    start_date: '2026-12-01',
    end_date: '2027-11-30',
    monthly_rent: '350000',
    deposit_months: '2',
    prepaid_months: '2',
    utilities: ['water'],
  })

  it('keeps the agency’s grace, due day and frequency when one other term is set', () => {
    const terms = agencyTermsFrom({
      payment_profile: { effective: { frequency: 'monthly', due_day: 1, grace_days: 5 } },
      first_payment: { effective: {} },
    })
    const payload = toCreateLeasePayload(form(), 'XOF', { ...defaults, terms })
    expect(payload.lease_terms).toMatchObject({
      payment_day: 1,
      payment_frequency: 'monthly',
      grace_period_days: 5,
      late_fee_grace_days: 5,
      utilities_included: ['water'],
    })
  })

  it('still sends what the form chose over the agency’s', () => {
    const terms = agencyTermsFrom({
      payment_profile: { effective: { frequency: 'monthly', due_day: 1, grace_days: 5 } },
      first_payment: { effective: {} },
    })
    const payload = toCreateLeasePayload(
      { ...form(), payment_frequency: 'quarterly', due_day: '5', grace_days: '2' },
      'XOF',
      { ...defaults, terms },
    )
    expect(payload.lease_terms).toMatchObject({
      payment_day: 5,
      payment_frequency: 'quarterly',
      grace_period_days: 2,
    })
  })

  it('ignores a frequency the form does not know', () => {
    expect(
      agencyTermsFrom({
        payment_profile: { effective: { frequency: 'weekly', grace_days: 4 } },
        first_payment: { effective: {} },
      }),
    ).toEqual({ frequency: undefined, dueDay: undefined, graceDays: 4 })
    expect(agencyTermsFrom(undefined)).toBeUndefined()
  })
})

describe('currency next to an amount input', () => {
  it('matches how amounts show the currency', () => {
    const shown = new Intl.NumberFormat('en', { style: 'currency', currency: 'XOF' }).format(1000)
    expect(shown).toContain(currencySymbol('XOF', 'en'))
    expect(currencySymbol('EUR', 'fr')).toBe('€')
  })
  it('falls back to the code, or nothing', () => {
    expect(currencySymbol('NOT-A-CODE', 'en')).toBe('NOT-A-CODE')
    expect(currencySymbol('', 'en')).toBe('')
  })
})
