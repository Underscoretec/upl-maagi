import { describe, it, expect, vi } from 'vitest'
import type { CreateLeaseRequest } from '@/types/lease'

vi.mock('axios')
vi.mock('../apiClient', () => ({
  createApiClient: () => ({ post: vi.fn(), get: vi.fn(), patch: vi.fn(), put: vi.fn(), delete: vi.fn() }),
  apiClient: {},
  handleApiResponse: (resp: any) => resp?.data?.data ?? resp?.data,
  buildQueryParams: () => '',
  apiResponseToPagination: (_resp: any, fallback: any) => fallback,
}))

import { buildCreateLeasePayload, buildLeaseSettings } from '../leaseApi'

const base: CreateLeaseRequest = {
  propertyId: 'p1',
  unitId: 'u1',
  startDate: '2026-12-01',
  endDate: '2027-11-30',
  rentAmount: 130000,
  securityDeposit: 260000,
  paymentDay: 1,
  type: 'residential',
  terms: { duration: 12 } as CreateLeaseRequest['terms'],
}

describe('buildCreateLeasePayload — first payment inputs and fees', () => {
  it('emits settings.first_payment with quantities and minor-unit amounts', () => {
    const body: any = buildCreateLeasePayload({
      ...base,
      settings: { payment_profile: { basis: 'advance', frequency: 'monthly', due_day: 5 } },
      firstPayment: { feeQuantities: { stamp_duty: 22 }, feeAmounts: { key_money: 500000 } },
    })
    expect(body.settings.payment_profile).toEqual({ basis: 'advance', frequency: 'monthly', due_day: 5 })
    expect(body.settings.first_payment).toEqual({
      fee_quantities: { stamp_duty: 22 },
      fee_amounts: { key_money: 500000 },
    })
  })

  it('omits empty maps and only sends skip when true', () => {
    expect(
      buildLeaseSettings({ firstPayment: { feeQuantities: {}, feeAmounts: {}, skip: false } }),
    ).toBeUndefined()
    expect(buildLeaseSettings({ firstPayment: { feeQuantities: {}, feeAmounts: {}, skip: true } })).toEqual({
      first_payment: { skip: true },
    })
  })

  it('direct lease payload carries skip: true', () => {
    const body: any = buildCreateLeasePayload({ ...base, firstPayment: { skip: true } })
    expect(body.settings.first_payment).toEqual({ skip: true })
  })

  it('maps one-time and recurring fees including the discount flag', () => {
    const body: any = buildCreateLeasePayload({
      ...base,
      fees: {
        oneTimeFees: [
          { name: 'Peinture', amount: 15000, feeType: 'one_time', mandatory: true, refundable: false },
          { name: 'Geste', amount: 10000, feeType: 'one_time', mandatory: true, refundable: false, discount: true },
        ],
        recurringFees: [
          { name: 'Gardien', amount: 8000, feeType: 'recurring', frequency: 'monthly', mandatory: true, refundable: false },
        ],
      },
    })
    const { one_time_fees, recurring_fees } = body.rental_conditions.fees
    expect(one_time_fees[0]).toMatchObject({
      name: 'Peinture',
      amount: { amount: 15000, currency: 'XOF' },
      fee_type: 'one_time',
      discount: false,
    })
    expect(one_time_fees[1].discount).toBe(true)
    expect(recurring_fees[0]).toMatchObject({ name: 'Gardien', fee_type: 'recurring', frequency: 'monthly' })
  })

  it('leaves settings undefined when there is nothing to send', () => {
    const body: any = buildCreateLeasePayload(base)
    expect(body.settings).toBeUndefined()
  })
})
