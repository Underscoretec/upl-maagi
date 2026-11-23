import { describe, it, expect } from 'vitest'
import {
  computeApprovalHint,
  serverApprovalChanges,
  type ApprovalDefaults,
  type ApprovalTerms,
} from '../useCreateLeaseApproval'

const defaults: ApprovalDefaults = {
  rent: 150000,
  depositMonths: 2,
  advanceMonths: 2,
  commission: { type: 'percent', value: 10 },
}
const matching: ApprovalTerms = {
  rent: 150000,
  depositMonths: 2,
  advanceMonths: 2,
  commissionType: 'percent',
  commissionValue: 10,
  fees: [],
}

describe('computeApprovalHint', () => {
  it('matches the defaults', () => {
    const h = computeApprovalHint(matching, defaults, 'prospect')
    expect(h.required).toBe(false)
    expect(h.count).toBe(0)
  })

  it('flags rent, deposit, advance and commission changes', () => {
    const h = computeApprovalHint(
      { ...matching, rent: 130000, depositMonths: 1, advanceMonths: 3, commissionValue: 8 },
      defaults,
      'prospect',
    )
    expect(h.required).toBe(true)
    expect(h.count).toBe(4)
    expect(h.changed).toEqual({ rent: true, deposit: true, advance: true, commission: true })
  })

  it('flags a commission type change at the same value', () => {
    const h = computeApprovalHint({ ...matching, commissionType: 'fixed' }, defaults, 'prospect')
    expect(h.changed.commission).toBe(true)
  })

  it('counts every discount and custom fee row, ignoring empty amounts', () => {
    const h = computeApprovalHint(
      {
        ...matching,
        fees: [
          { id: '1', label: 'Peinture', amount: 15000, kind: 'fee', recurrence: 'one_time' },
          { id: '2', label: 'Geste', amount: 10000, kind: 'discount', recurrence: 'one_time' },
          { id: '3', label: '', amount: 0, kind: 'fee', recurrence: 'one_time' },
        ],
      },
      defaults,
      'prospect',
    )
    expect(h.count).toBe(2)
    expect(h.differences.map((d) => d.key)).toEqual(['customFee', 'discount'])
  })

  it('direct: rent and advance are not compared', () => {
    const h = computeApprovalHint(
      { ...matching, rent: 90000, advanceMonths: 0 },
      defaults,
      'direct',
    )
    expect(h.required).toBe(false)
  })

  it('does not compare commission or rent when no default is known', () => {
    const h = computeApprovalHint(
      { ...matching, rent: 1, commissionValue: 99 },
      { ...defaults, rent: null, commission: null },
      'prospect',
    )
    expect(h.required).toBe(false)
  })
})

describe('advance waived and fee overrides', () => {
  it('treats a waived (0) advance as a deviation from a non-zero default', () => {
    const h = computeApprovalHint({ ...matching, advanceMonths: 0 }, defaults, 'prospect')
    expect(h.changed.advance).toBe(true)
  })

  it('flags edited catalog fees', () => {
    const h = computeApprovalHint(
      { ...matching, feeOverrides: { agency_fee: { mode: 'multiple', value: 2 } } },
      defaults,
      'prospect',
    )
    expect(h.required).toBe(true)
    expect(h.feeOverrideCodes).toEqual(['agency_fee'])
  })
})

describe('serverApprovalChanges', () => {
  it('maps server diff codes to the form fields', () => {
    const c = serverApprovalChanges([
      { code: 'security_deposit' },
      { code: 'prepaid_rent_month_2' },
      { code: 'rent' },
      { code: 'agency_commission' },
      { code: 'custom_fee_1' },
      { code: 'fee:agency_fee' },
    ])
    expect(c).toEqual({
      rent: true,
      deposit: true,
      advance: true,
      commission: true,
      customFees: true,
      feeCodes: ['agency_fee'],
    })
    expect(serverApprovalChanges(null).feeCodes).toEqual([])
  })
})
