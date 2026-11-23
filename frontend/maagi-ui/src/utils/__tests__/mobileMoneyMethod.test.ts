import { describe, it, expect } from 'vitest'
import { isMobileMoneyMethodCode, MOBILE_MONEY_METHOD_CODES } from '../mobileMoneyMethod'

describe('isMobileMoneyMethodCode', () => {
  it('returns true for every known mobile-money provider code', () => {
    for (const code of MOBILE_MONEY_METHOD_CODES) {
      expect(isMobileMoneyMethodCode(code)).toBe(true)
    }
  })

  it('returns true for orange_money, wave, mtn_momo and moov_money explicitly', () => {
    expect(isMobileMoneyMethodCode('orange_money')).toBe(true)
    expect(isMobileMoneyMethodCode('wave')).toBe(true)
    expect(isMobileMoneyMethodCode('mtn_momo')).toBe(true)
    expect(isMobileMoneyMethodCode('moov_money')).toBe(true)
  })

  it('returns false for non-mobile-money catalog codes', () => {
    expect(isMobileMoneyMethodCode('cash')).toBe(false)
    expect(isMobileMoneyMethodCode('bank_transfer')).toBe(false)
    expect(isMobileMoneyMethodCode('check')).toBe(false)
    expect(isMobileMoneyMethodCode('card')).toBe(false)
  })

  it('returns false for undefined/null/empty', () => {
    expect(isMobileMoneyMethodCode(undefined)).toBe(false)
    expect(isMobileMoneyMethodCode(null)).toBe(false)
    expect(isMobileMoneyMethodCode('')).toBe(false)
  })
})
