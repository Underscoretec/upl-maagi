import { describe, it, expect } from 'vitest'
import { canViewReceipt, paidParts, receiptKey, yearOptions } from '../ownerTaxFiles'

describe('owner tax files', () => {
  it('lists only the parts of what is paid that are not zero, in a fixed order', () => {
    expect(paidParts({ from_reserve: 0, by_owner: 20000, renter_withholding: 5000, statement: 0, total: 25000 })).toEqual([
      { key: 'by_owner', amount: 20000 },
      { key: 'renter_withholding', amount: 5000 }
    ])
    expect(paidParts({ from_reserve: 0, by_owner: 0, renter_withholding: 0, statement: 0, total: 0 })).toEqual([])
    expect(paidParts({ from_reserve: 7, by_owner: 0, renter_withholding: 0, statement: 9, total: 16 }).map((p) => p.key)).toEqual(['from_reserve', 'statement'])
  })

  it('opens a receipt only when it is verified and its id is given', () => {
    expect(canViewReceipt({ receipt_status: 'verified', receipt_id: 'r1' })).toBe(true)
    expect(canViewReceipt({ receipt_status: 'verified' })).toBe(false)
    expect(canViewReceipt({ receipt_status: 'received', receipt_id: 'r1' })).toBe(false)
  })

  it('words an unknown receipt status as missing', () => {
    expect(receiptKey({ receipt_status: 'statement' })).toBe('statement')
    expect(receiptKey({ receipt_status: '' as never })).toBe('missing')
  })

  it('offers the current year first and the years of the files, newest first, once each', () => {
    expect(yearOptions([{ fiscal_year: 2024 }, { fiscal_year: 2026 }, { fiscal_year: 2024 }], 2026)).toEqual([2026, 2024])
    expect(yearOptions([{ fiscal_year: 2023 }], 2026)).toEqual([2026, 2023])
  })
})
