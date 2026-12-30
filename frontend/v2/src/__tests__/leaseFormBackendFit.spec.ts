import { describe, expect, it } from 'vitest'

import { createLeaseErrorKey, createRenterErrorKey } from '@/features/leases/api'
import {
  agencyTermsFrom,
  emptyLeaseForm,
  leaseFormSchema,
  toCreateLeasePayload,
  toNewRenter,
} from '@/features/leases/create/schema'
import { toCreateRenterPayload } from '@/features/renters/payload'
import { partyType, RENTER_TYPES } from '@/features/renters/types'
import { ApiError } from '@/lib/api/errors'
import { currencySymbol } from '@/lib/format'

/** What the New lease form sends must be what the backend stores (seen in the 2026-12-28 test). */

describe('renter categories', () => {
  it('offers the shared party categories when the country lists none', () => {
    expect(RENTER_TYPES).toEqual([
      'individual',
      'individual_enterprise',
      'company',
      'nonprofit',
      'public_body',
      'other_organization',
    ])
  })

  it('reads renters saved under the old names as the new categories', () => {
    expect(partyType('association')).toBe('nonprofit')
    expect(partyType('government')).toBe('public_body')
  })

  it('creates a non-profit renter under its own category, with its name', () => {
    const renter = {
      ...emptyLeaseForm().new_renter,
      renter_type: 'nonprofit',
      company_name: 'Abobo Hope Association',
      contact_person_name: 'Fanta Coulibaly',
      email: 'contact@abobo-hope.example.com',
      phone: '+2250102030405',
    }
    expect(toNewRenter(renter)).toMatchObject({
      renter_type: 'nonprofit',
      company_name: 'Abobo Hope Association',
      first_name: '',
      last_name: '',
    })
  })

  it('sends the category as it is on the renters page too', () => {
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
    expect(payload.renter_type).toBe('public_body')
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

describe('a new renter that withholds tax from the rent', () => {
  // Côte d'Ivoire: the renter's NCC must be recorded before it withholds.
  const rules = (requiredToWithhold: boolean) =>
    leaseFormSchema({
      currency: 'XOF',
      defaultDepositMonths: 2,
      today: '2026-12-30',
      renterTaxNumber: () => ({ requiredToWithhold, pattern: '^[0-9]{7} ?[A-Z]$' }),
    })
  const company = (tax_number: string, withholding = true) => ({
    ...emptyLeaseForm(),
    renter_mode: 'new' as const,
    withholding,
    new_renter: {
      ...emptyLeaseForm().new_renter,
      renter_type: 'company',
      company_name: 'Banque Atlantique Côte d’Ivoire',
      email: 'facilities@baci.example.com',
      phone: '+2252720250000',
      tax_number,
    },
  })
  const taxIssues = (schema: ReturnType<typeof rules>, values: unknown) =>
    (schema.safeParse(values).error?.issues ?? [])
      .filter((i) => i.path.join('.') === 'new_renter.tax_number')
      .map((i) => i.message)

  it('asks for the tax number only when the country requires it to withhold', () => {
    expect(taxIssues(rules(true), company(''))).toEqual([
      'leases.form.validation.taxNumberRequired',
    ])
    expect(taxIssues(rules(true), company('', false))).toEqual([])
    expect(taxIssues(rules(false), company(''))).toEqual([])
  })

  it("checks the number against the country's format", () => {
    expect(taxIssues(rules(true), company('12345'))).toEqual([
      'leases.form.validation.taxNumberInvalid',
    ])
    expect(taxIssues(rules(true), company('1234567 A'))).toEqual([])
  })

  it('sends it for an organisation, never for a private individual', () => {
    expect(toNewRenter(company('1234567a').new_renter).tax_number).toBe('1234567A')
    const person = { ...company('1234567A').new_renter, renter_type: 'individual' }
    expect(toNewRenter(person).tax_number).toBeUndefined()
  })

  it('says what is missing when the server refuses', () => {
    expect(
      createLeaseErrorKey(
        new ApiError(400, 'rental.lease.withholding_needs_tax_number', 'record it first'),
      ),
    ).toBe('leases.form.errors.withholdingNeedsTaxNumber')
    expect(createLeaseErrorKey(new ApiError(400, 'rental.lease.withholding_not_allowed', ''))).toBe(
      'leases.form.errors.withholding',
    )
    expect(createRenterErrorKey(new ApiError(400, 'invalid_tax_number', 'bad format'))).toBe(
      'leases.form.errors.renterTaxNumber',
    )
  })
})
