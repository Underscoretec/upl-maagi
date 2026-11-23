import { describe, it, expect } from 'vitest'
import {
  addMonthsIso,
  buildCreateLeaseRequest,
  buildPreviewOptions,
  buildTimeline,
  cadenceMonths,
  computeEndDate,
  defaultFormState,
  isLegalizationAllowed,
  monthsBetween,
  resolveEndDate,
  resolveTermMonths,
  showsStampPages,
  type CreateLeaseFormState,
} from '../createLeaseTerms'
import { toMinorUnits } from '@/utils/currency'

const labels = { fee: 'Fee', discount: 'Discount' }
const terms = { duration: 12 } as never

function state(over: Partial<CreateLeaseFormState> = {}): CreateLeaseFormState {
  return {
    ...defaultFormState(),
    startDate: '2026-12-01',
    rent: 130000,
    depositMonths: 2,
    advanceMonths: 2,
    ...over,
  }
}

describe('duration / end date', () => {
  it('computes an inclusive end date for 1, 2 and 3 years', () => {
    expect(computeEndDate('2026-12-01', 12)).toBe('2027-11-30')
    expect(computeEndDate('2026-12-01', 24)).toBe('2028-11-30')
    expect(computeEndDate('2026-12-15', 36)).toBe('2029-12-14')
  })

  it('clamps month-end overflow', () => {
    expect(addMonthsIso('2026-01-31', 1)).toBe('2026-02-28')
    expect(computeEndDate('2027-01-31', 1)).toBe('2027-02-27')
  })

  it('uses the custom end date when the choice is custom', () => {
    const s = state({ durationChoice: 'custom', customEndDate: '2027-05-31' })
    expect(resolveEndDate(s)).toBe('2027-05-31')
    expect(resolveEndDate(state({ durationChoice: 24 }))).toBe('2028-11-30')
  })

  it('derives the term in months (partial month rounds up)', () => {
    expect(monthsBetween('2026-12-01', '2027-11-30')).toBe(12)
    expect(monthsBetween('2026-12-01', '2027-05-31')).toBe(6)
    expect(monthsBetween('2026-12-01', '2027-06-10')).toBe(7)
    expect(monthsBetween('2026-12-01', '2026-11-01')).toBe(0)
    expect(resolveTermMonths(state({ durationChoice: 36 }))).toBe(36)
    expect(resolveTermMonths(state({ durationChoice: 'custom', customEndDate: '2027-05-31' }))).toBe(6)
  })

  it('maps cadence to months', () => {
    expect(cadenceMonths('monthly')).toBe(1)
    expect(cadenceMonths('quarterly')).toBe(3)
    expect(cadenceMonths('annually')).toBe(12)
  })
})

describe('composition rules', () => {
  it('legalization needs residential and rent below 500 000', () => {
    expect(isLegalizationAllowed('residential', 499999)).toBe(true)
    expect(isLegalizationAllowed('residential', 500000)).toBe(false)
    expect(isLegalizationAllowed('commercial', 100000)).toBe(false)
  })

  it('hides stamp pages only for residential legalization', () => {
    expect(showsStampPages('residential', 'legalisation')).toBe(false)
    expect(showsStampPages('residential', 'enregistrement')).toBe(true)
    expect(showsStampPages('commercial', 'legalisation')).toBe(true)
  })
})

describe('buildPreviewOptions', () => {
  it('maps the form to preview params and never sends fee codes', () => {
    const opts = buildPreviewOptions(
      state({
        stampPages: 22,
        fees: [
          { id: '1', label: 'Peinture', amount: 15000, kind: 'fee', recurrence: 'one_time' },
          { id: '2', label: '', amount: 5000, kind: 'discount', recurrence: 'one_time' },
          { id: '3', label: 'Gardien', amount: 8000, kind: 'fee', recurrence: 'recurring' },
          { id: '4', label: 'zero', amount: 0, kind: 'fee', recurrence: 'one_time' },
        ],
      }),
      'XOF',
      labels,
    )
    expect(opts).toMatchObject({
      rent: 130000,
      currency: 'XOF',
      leaseType: 'residential',
      compositionChoice: 'enregistrement',
      depositMonths: 2,
      prepaidMonths: 2,
      termMonths: 12,
      feeQuantities: { stamp_duty: 22 },
    })
    expect(opts.customLines).toEqual([
      { label: 'Peinture', amount: 15000, discount: false },
      { label: 'Discount', amount: 5000, discount: true },
    ])
    expect(opts).not.toHaveProperty('feeCodes')
    expect(opts.feeAmounts).toBeUndefined()
  })

  it('omits stamp pages on legalization and sends key money for commercial', () => {
    const legal = buildPreviewOptions(state({ track: 'legalisation' }), 'XOF', labels)
    expect(legal.feeQuantities).toBeUndefined()
    expect(legal.compositionChoice).toBe('legalisation')

    const commercial = buildPreviewOptions(state({ type: 'commercial', keyMoney: 500000 }), 'XOF', labels)
    expect(commercial.compositionChoice).toBeUndefined()
    expect(commercial.feeAmounts).toEqual({ key_money: 500000 })
    expect(commercial.feeQuantities).toEqual({ stamp_duty: 15 })
  })

  it('uses the custom end date for term_months', () => {
    const opts = buildPreviewOptions(
      state({ durationChoice: 'custom', customEndDate: '2027-05-31' }),
      'XOF',
      labels,
    )
    expect(opts.termMonths).toBe(6)
  })
})

describe('buildCreateLeaseRequest', () => {
  const base = {
    propertyId: 'p1',
    unitId: 'u1',
    party: { prospectId: 'pr1' },
    terms,
    defaultCommission: { type: 'percent' as const, value: 10 },
    labels,
  }

  it('prospect: first-payment inputs, one-time and recurring fee mapping', () => {
    const req = buildCreateLeaseRequest({
      ...base,
      mode: 'prospect',
      state: state({
        stampPages: 22,
        commissionType: 'percent',
        commissionValue: 10,
        fees: [
          { id: '1', label: 'Peinture', amount: 15000, kind: 'fee', recurrence: 'one_time' },
          { id: '2', label: 'Geste', amount: 10000, kind: 'discount', recurrence: 'one_time' },
          { id: '3', label: 'Gardien', amount: 8000, kind: 'fee', recurrence: 'recurring' },
        ],
      }),
    })
    expect(req.type).toBe('residential')
    expect(req.compositionChoice).toBe('enregistrement')
    expect(req.firstPayment).toEqual({ feeQuantities: { stamp_duty: 22 }, feeAmounts: {}, skip: false })
    expect(req.commissionOverride).toBeUndefined()
    expect(req.endDate).toBe('2027-11-30')
    expect(req.securityDeposit).toBe(260000)
    expect(req.settings?.payment_profile?.first_payment).toEqual({
      deposit_months: 2,
      prepaid_rent_months: 2,
    })
    expect(req.fees?.oneTimeFees).toHaveLength(2)
    expect(req.fees?.oneTimeFees[1]).toMatchObject({ name: 'Geste', discount: true, feeType: 'one_time' })
    expect(req.fees?.recurringFees).toEqual([
      expect.objectContaining({ name: 'Gardien', feeType: 'recurring', frequency: 'monthly', discount: false }),
    ])
  })

  it('direct: skips the first invoice and makes every row recurring', () => {
    const req = buildCreateLeaseRequest({
      ...base,
      party: { renterId: 'r1' },
      mode: 'direct',
      state: state({
        stampPages: 22,
        keyMoney: 99,
        fees: [{ id: '1', label: 'Peinture', amount: 15000, kind: 'fee', recurrence: 'one_time' }],
      }),
    })
    expect(req.firstPayment).toEqual({ feeQuantities: {}, feeAmounts: {}, skip: true })
    expect(req.compositionChoice).toBeUndefined()
    expect(req.fees?.oneTimeFees).toEqual([])
    expect(req.fees?.recurringFees).toHaveLength(1)
  })

  it('sends key money on commercial prospect leases', () => {
    const req = buildCreateLeaseRequest({
      ...base,
      mode: 'prospect',
      state: state({ type: 'commercial', keyMoney: 500000 }),
    })
    expect(req.firstPayment?.feeAmounts).toEqual({ key_money: 500000 })
    expect(req.compositionChoice).toBeUndefined()
  })

  it('only overrides the commission when it deviates from the default', () => {
    const changed = buildCreateLeaseRequest({
      ...base,
      mode: 'prospect',
      state: state({ commissionType: 'fixed', commissionValue: 20000 }),
    })
    expect(changed.commissionOverride).toEqual({ type: 'fixed', amount: 20000 })
    const pct = buildCreateLeaseRequest({
      ...base,
      mode: 'prospect',
      state: state({ commissionType: 'percent', commissionValue: 8 }),
    })
    expect(pct.commissionOverride).toEqual({ type: 'percent', ratePercent: 8 })
  })
})

describe('buildTimeline', () => {
  it('prospect: signature, start, first regular rent after the advance months', () => {
    const items = buildTimeline('prospect', '2026-12-01', 2, 'monthly', 'advance')
    expect(items.map((i) => i.key)).toEqual(['signed', 'start', 'firstRent'])
    expect(items[2].date).toBe('2027-02-01')
  })

  it('prospect: no start item without advance rent; cadence caps the covered period', () => {
    expect(buildTimeline('prospect', '2026-12-01', 0, 'quarterly', 'advance').map((i) => i.key)).toEqual([
      'signed',
      'firstRent',
    ])
    expect(buildTimeline('prospect', '2026-12-01', 1, 'quarterly', 'advance')[2].date).toBe('2027-03-01')
  })

  it('direct: start and first rent', () => {
    const items = buildTimeline('direct', '2026-12-01', 2, 'monthly', 'advance')
    expect(items).toEqual([
      { key: 'start', date: '2026-12-01' },
      { key: 'firstRent', date: '2026-12-01' },
    ])
  })
})

describe('charges per month (charges locatives)', () => {
  const chargesBase = {
    propertyId: 'p1',
    unitId: 'u1',
    party: { prospectId: 'pr1' },
    terms,
    defaultCommission: { type: 'percent' as const, value: 10 },
    labels,
  }

  it('defaults to no charges', () => {
    expect(defaultFormState().chargesPerMonth).toBe(0)
  })

  it('preview: sends recurring_fees as a per-lease fee amount in minor units', () => {
    const opts = buildPreviewOptions(state({ chargesPerMonth: 25000 }), 'XOF', labels)
    expect(opts.feeAmounts).toEqual({ recurring_fees: toMinorUnits(25000, 'XOF') })
  })

  it('preview: merges with key money on a commercial lease', () => {
    const opts = buildPreviewOptions(
      state({ type: 'commercial', keyMoney: 500000, chargesPerMonth: 10000 }),
      'XOF',
      labels,
    )
    expect(opts.feeAmounts).toEqual({
      key_money: toMinorUnits(500000, 'XOF'),
      recurring_fees: toMinorUnits(10000, 'XOF'),
    })
  })

  it('preview: 0 or empty charges sends no fee amount', () => {
    expect(buildPreviewOptions(state({ chargesPerMonth: 0 }), 'XOF', labels).feeAmounts).toBeUndefined()
    expect(
      buildPreviewOptions(state({ chargesPerMonth: '' as unknown as number }), 'XOF', labels).feeAmounts,
    ).toBeUndefined()
  })

  it('prospect payload: charges go to firstPayment.feeAmounts.recurring_fees, no recurring fee row', () => {
    const req = buildCreateLeaseRequest({
      ...chargesBase,
      mode: 'prospect',
      state: state({ chargesPerMonth: 25000 }),
    })
    expect(req.firstPayment?.feeAmounts).toEqual({ recurring_fees: 25000 })
    expect(req.fees?.recurringFees).toEqual([])
  })

  it('prospect payload: no charges means no entry', () => {
    const req = buildCreateLeaseRequest({ ...chargesBase, mode: 'prospect', state: state() })
    expect(req.firstPayment?.feeAmounts).toEqual({})
  })

  it('direct payload: charges become a monthly recurring fee row "Charges locatives"', () => {
    const req = buildCreateLeaseRequest({
      ...chargesBase,
      mode: 'direct',
      state: state({
        chargesPerMonth: 25000,
        fees: [{ id: '1', label: 'Gardien', amount: 5000, kind: 'fee', recurrence: 'recurring' }],
      }),
    })
    expect(req.firstPayment?.feeAmounts).toEqual({})
    expect(req.fees?.recurringFees).toHaveLength(2)
    expect(req.fees?.recurringFees[0]).toMatchObject({
      name: 'Charges locatives',
      amount: 25000,
      feeType: 'recurring',
      frequency: 'monthly',
      discount: false,
    })
  })

  it('direct payload: no charges row when 0', () => {
    const req = buildCreateLeaseRequest({ ...chargesBase, mode: 'direct', state: state() })
    expect(req.fees?.recurringFees).toEqual([])
  })
})

describe('advance waived, grace and fee overrides in the request', () => {
  const base = (over: Partial<CreateLeaseFormState> = {}): CreateLeaseFormState => ({
    ...defaultFormState(),
    startDate: '2026-12-01',
    rent: 100000,
    ...over,
  })
  const build = (state: CreateLeaseFormState, extra: Record<string, unknown> = {}) =>
    buildCreateLeaseRequest({
      state,
      mode: 'prospect',
      propertyId: 'p',
      unitId: 'u',
      party: { prospectId: 'pr' },
      terms: { duration: 12 } as never,
      defaultCommission: null,
      labels: { fee: 'Fee', discount: 'Discount' },
      ...extra,
    })

  it('sends an explicit 0 for a waived advance (never dropped as falsy)', () => {
    const profile = (build(base({ advanceMonths: 0 })).settings as any).payment_profile
    expect(profile.first_payment.prepaid_rent_months).toBe(0)
    expect(Object.prototype.hasOwnProperty.call(profile.first_payment, 'prepaid_rent_months')).toBe(true)
    expect(buildPreviewOptions(base({ advanceMonths: 0 }), 'XOF', { fee: 'F', discount: 'D' }).prepaidMonths).toBe(0)
  })

  it('does not write a commission override when the value equals the resolved default', () => {
    const state = base({ commissionType: 'percent', commissionValue: 10 })
    expect(build(state, { defaultCommission: { type: 'percent', value: 10 } }).commissionOverride).toBeUndefined()
    expect(build(state, { defaultCommission: { type: 'percent', value: 8 } }).commissionOverride).toEqual({
      type: 'percent',
      ratePercent: 10,
    })
  })

  it('sends grace_days only when it differs from the tenant default', () => {
    const profile = (req: ReturnType<typeof build>) => (req.settings as any).payment_profile
    expect(profile(build(base({ graceDays: 5 }), { defaultGraceDays: 5 })).grace_days).toBeUndefined()
    expect(profile(build(base({ graceDays: 9 }), { defaultGraceDays: 5 })).grace_days).toBe(9)
    expect(profile(build(base({ graceDays: 9 }))).grace_days).toBeUndefined()
  })

  it('sends an edited catalog fee as fee_amounts[code] computed from the rent', () => {
    const state = base({ feeOverrides: { agency_fee: { mode: 'multiple', value: 1.5 }, application_fee: { mode: 'percent', value: 10 } } })
    expect(build(state).firstPayment?.feeAmounts).toEqual({ agency_fee: 150000, application_fee: 10000 })
    const preview = buildPreviewOptions(state, 'XOF', { fee: 'F', discount: 'D' })
    expect(preview.feeAmounts).toEqual({ agency_fee: 150000, application_fee: 10000 })
  })
})
