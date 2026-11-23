import { describe, it, expect } from 'vitest'
import {
  applyLineOrder,
  buildLineOrderValue,
  isOrderableLineCode,
  moveLine,
  orderableCodes,
  parseLineOrder,
  reorderLines,
  resetLineOrderValue,
  sameOrder,
} from '../firstInvoiceLineOrder'

const rows = [
  { code: 'prepaid_rent' },
  { code: 'security_deposit' },
  { code: 'agency_fee' },
  { code: 'custom_fee_1' },
  { code: 'custom_discount_2' },
]

describe('line order helpers', () => {
  it('treats custom fees and discounts as not orderable', () => {
    expect(isOrderableLineCode('agency_fee')).toBe(true)
    expect(isOrderableLineCode('prepaid_rent')).toBe(true)
    expect(isOrderableLineCode('custom_fee_abc')).toBe(false)
    expect(isOrderableLineCode('custom_discount_x')).toBe(false)
  })

  it('lists only the orderable codes', () => {
    expect(orderableCodes(rows)).toEqual(['prepaid_rent', 'security_deposit', 'agency_fee'])
  })

  it('moves a line up and down, clamped at the edges, without mutating', () => {
    const codes = ['a', 'b', 'c']
    expect(moveLine(codes, 1, -1)).toEqual(['b', 'a', 'c'])
    expect(moveLine(codes, 1, 1)).toEqual(['a', 'c', 'b'])
    expect(moveLine(codes, 0, -1)).toEqual(['a', 'b', 'c'])
    expect(moveLine(codes, 2, 1)).toEqual(['a', 'b', 'c'])
    expect(moveLine(codes, 9, 1)).toEqual(['a', 'b', 'c'])
    expect(codes).toEqual(['a', 'b', 'c'])
  })

  it('reorders by drag and drop (from -> to)', () => {
    expect(reorderLines(['a', 'b', 'c', 'd'], 0, 2)).toEqual(['b', 'c', 'a', 'd'])
    expect(reorderLines(['a', 'b', 'c', 'd'], 3, 0)).toEqual(['d', 'a', 'b', 'c'])
    expect(reorderLines(['a', 'b'], 1, 1)).toEqual(['a', 'b'])
    expect(reorderLines(['a', 'b'], -1, 1)).toEqual(['a', 'b'])
  })

  it('applies an order: listed first, unlisted after, custom lines always last', () => {
    const out = applyLineOrder(rows, ['agency_fee', 'security_deposit'])
    expect(out.map((r) => r.code)).toEqual([
      'agency_fee',
      'security_deposit',
      'prepaid_rent',
      'custom_fee_1',
      'custom_discount_2',
    ])
  })

  it('keeps the default order for an empty or missing order', () => {
    expect(applyLineOrder(rows, []).map((r) => r.code)).toEqual(rows.map((r) => r.code))
    expect(applyLineOrder(rows, null).map((r) => r.code)).toEqual(rows.map((r) => r.code))
  })

  it('ignores unknown codes in the order and never moves custom lines forward', () => {
    const out = applyLineOrder(rows, ['custom_fee_1', 'ghost', 'agency_fee'])
    expect(out.map((r) => r.code)).toEqual([
      'agency_fee',
      'prepaid_rent',
      'security_deposit',
      'custom_fee_1',
      'custom_discount_2',
    ])
  })

  it('builds the value to persist without custom codes, and reset is an empty array', () => {
    expect(buildLineOrderValue(['a', 'custom_fee_1', 'b', 'custom_discount_2'])).toEqual(['a', 'b'])
    expect(resetLineOrderValue()).toEqual([])
  })

  it('compares orders and parses the knob value defensively', () => {
    expect(sameOrder(['a', 'b'], ['a', 'b'])).toBe(true)
    expect(sameOrder(['a', 'b'], ['b', 'a'])).toBe(false)
    expect(parseLineOrder(['a', 1, 'b'])).toEqual(['a', 'b'])
    expect(parseLineOrder(null)).toEqual([])
    expect(parseLineOrder('x')).toEqual([])
  })
})
