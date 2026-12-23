import { describe, expect, it } from 'vitest'

import {
  commissionPayload,
  commissionSchema,
  withholdingPayload,
  withholdingSchema,
} from '@/features/leases/rates'

describe('lease commission and withholding', () => {
  it('sends a percentage or a fixed amount, with a start only when chosen', () => {
    expect(
      commissionPayload('lease-1', 'XOF', { calc_type: 'percentage', value: '7,5', from: '' }),
    ).toEqual({
      scope: 'lease',
      scope_id: 'lease-1',
      kind: 'management',
      calc_type: 'percentage',
      rate_percent: 7.5,
    })
    expect(
      commissionPayload('lease-1', 'XOF', {
        calc_type: 'fixed',
        value: '12 000',
        from: '2027-02-01',
      }),
    ).toMatchObject({
      amount: { amount: 12000, currency: 'XOF' },
      effective_from: '2027-02-01T00:00:00Z',
    })
  })

  it('refuses a rate over 100, an empty fixed amount and a later rate without a start', () => {
    const ok = (startRequired: boolean, v: object) =>
      commissionSchema('XOF', startRequired).safeParse(v).success
    expect(ok(false, { calc_type: 'percentage', value: '0', from: '' })).toBe(true)
    expect(ok(false, { calc_type: 'percentage', value: '101', from: '' })).toBe(false)
    expect(ok(false, { calc_type: 'fixed', value: '0', from: '' })).toBe(false)
    expect(ok(true, { calc_type: 'percentage', value: '5', from: '' })).toBe(false)
  })

  it('checks the withholding dates against each other and the lease', () => {
    const schema = withholdingSchema('2027-12-31')
    expect(schema.safeParse({ from: '2027-01-01', to: '' }).success).toBe(true)
    expect(schema.safeParse({ from: '2028-01-01', to: '' }).success).toBe(false)
    expect(schema.safeParse({ from: '2027-02-01', to: '2027-01-01' }).success).toBe(false)
    expect(withholdingPayload({ from: '2027-01-01', to: '' })).toEqual({
      from: '2027-01-01T00:00:00Z',
    })
  })
})
