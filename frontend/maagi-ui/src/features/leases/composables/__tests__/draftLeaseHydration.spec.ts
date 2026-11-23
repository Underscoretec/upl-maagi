import { describe, it, expect } from 'vitest'
import { draftLeaseToForm } from '../draftLeaseHydration'

describe('draftLeaseToForm', () => {
  it('maps a saved draft lease back to form state', () => {
    const h = draftLeaseToForm(
      {
        unit_id: 'u1',
        property_id: 'p1',
        monthly_rent: { amount: 15000000, currency: 'XOF' },
        security_deposit: { amount: 30000000, currency: 'XOF' },
        lease_type: 'commercial',
        start_date: '2026-12-01T00:00:00Z',
        end_date: '2027-11-30T00:00:00Z',
        settings: {
          payment_profile: {
            basis: 'arrears',
            frequency: 'quarterly',
            due_day: 5,
            first_payment: { deposit_months: 2, prepaid_rent_months: 3 },
          },
          first_payment: { fee_quantities: { stamp_duty: 20 }, fee_amounts: { key_money: 500000, recurring_fees: 20000 } },
        },
        rental_conditions: {
          fees: {
            one_time_fees: [{ name: 'Setup', amount: { amount: 10000 }, discount: false }],
            recurring_fees: [{ name: 'Promo', amount: { amount: 5000 }, discount: true }],
          },
        },
        lease_terms: { auto_renewal: true, termination_notice_days: 60, pets_allowed: true },
      },
      'XOF',
    )
    expect(h.unitId).toBe('u1')
    expect(h.form).toMatchObject({
      type: 'commercial',
      basis: 'arrears',
      frequency: 'quarterly',
      dueDay: 5,
      depositMonths: 2,
      advanceMonths: 3,
      stampPages: 20,
      durationChoice: 12,
      startDate: '2026-12-01',
    })
    expect(h.form.fees).toEqual([
      expect.objectContaining({ label: 'Setup', kind: 'fee', recurrence: 'one_time' }),
      expect.objectContaining({ label: 'Promo', kind: 'discount', recurrence: 'recurring' }),
    ])
    expect(h.terms).toMatchObject({ autoRenewal: true, noticePeriod: 60 })
    expect(h.petsAllowed).toBe(true)
  })

  it('uses a custom end date for a non-standard duration and tolerates a bare lease', () => {
    const h = draftLeaseToForm({ start_date: '2026-12-01', end_date: '2027-05-31' }, 'XOF')
    expect(h.form).toMatchObject({ durationChoice: 'custom', customEndDate: '2027-05-31' })
    expect(draftLeaseToForm({}, 'XOF').unitId).toBe('')
  })

  it('treats a sparse (inherited) deposit as unset and derives the months from the lease deposit', () => {
    // Shape returned by the dev API for a draft lease whose deposit/advance match the agency defaults.
    const h = draftLeaseToForm(
      {
        monthly_rent: { amount: 130000, currency: 'XOF' },
        security_deposit: { amount: 260000, currency: 'XOF' },
        settings: {
          payment_profile: { first_payment: { deposit_months: 0, fee_codes: null } },
          first_payment: { fee_quantities: { stamp_duty: 15 }, fee_amounts: { recurring_fees: 10000 } },
        },
      },
      'XOF',
    )
    expect(h.form.depositMonths).toBe(2)
    expect(h.form.advanceMonths).toBeUndefined() // inherited → the form keeps the agency default
  })
})

describe('draftLeaseToForm advance rent and fee overrides', () => {
  const lease = (first: Record<string, unknown> | undefined, extra: Record<string, unknown> = {}) => ({
    monthly_rent: { amount: 100000, currency: 'XOF' },
    security_deposit: { amount: 200000, currency: 'XOF' },
    settings: { payment_profile: { frequency: 'monthly', ...extra, first_payment: first } },
  })

  it('hydrates an explicit 0 advance as waived (not as inherited)', () => {
    const h = draftLeaseToForm(lease({ prepaid_rent_months: 0 }), 'XOF')
    expect(h.form.advanceMonths).toBe(0)
  })

  it('leaves the advance unset when the stored profile does not carry it', () => {
    expect(draftLeaseToForm(lease({}), 'XOF').form.advanceMonths).toBeUndefined()
    expect(draftLeaseToForm(lease(undefined), 'XOF').form.advanceMonths).toBeUndefined()
  })

  it('hydrates the grace override and edited catalog fee amounts', () => {
    const h = draftLeaseToForm(
      {
        ...lease({}, { grace_days: 7 }),
        settings: {
          payment_profile: { grace_days: 7 },
          first_payment: { fee_amounts: { agency_fee: 150000, key_money: 500, recurring_fees: 20 } },
        },
      },
      'XOF',
    )
    expect(h.form.graceDays).toBe(7)
    expect(h.form.feeOverrides).toEqual({ agency_fee: { mode: 'amount', value: 150000 } })
    expect(h.form.keyMoney).toBe(500)
  })
})
