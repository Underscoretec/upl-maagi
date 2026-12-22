import { describe, expect, it } from 'vitest'

import { salutationCode } from '../features/owners/display'
import { leaseContract, leaseDeposit, leasePaymentTerms } from '../features/properties/detail/lease'

describe('lease deposit', () => {
  it('shows a positive deposit only', () => {
    expect(leaseDeposit({ security_deposit: { amount: 500000, currency: 'XOF' } })).toEqual({
      amount: 500000,
      currency: 'XOF',
    })
    for (const none of [
      undefined,
      null,
      { amount: 0, currency: 'XOF' },
      { amount: -5, currency: 'XOF' },
      { amount: 100, currency: '' },
      { amount: Number.NaN, currency: 'XOF' },
    ]) {
      expect(leaseDeposit({ security_deposit: none })).toBeNull()
    }
  })
})

describe('lease contract', () => {
  it('links the signed contract first, and only over https', () => {
    expect(
      leaseContract({
        contract_url: 'https://files.example.com/draft.pdf',
        signed_contract_url: 'https://files.example.com/signed.pdf',
      }),
    ).toEqual({ href: 'https://files.example.com/signed.pdf', signed: true, onFile: true })
    expect(leaseContract({ contract_url: 'https://files.example.com/a.pdf' })).toEqual({
      href: 'https://files.example.com/a.pdf',
      signed: false,
      onFile: true,
    })
  })

  it('never makes a link of anything else, but still says a contract exists', () => {
    for (const bad of [
      'javascript:alert(1)',
      'data:text/html,x',
      'http://files.example.com/a.pdf',
      '/api/v1/files/abc/inline',
      'not a url',
    ]) {
      expect(leaseContract({ contract_url: bad })).toEqual({
        href: null,
        signed: false,
        onFile: true,
      })
    }
    expect(leaseContract({})).toEqual({ href: null, signed: false, onFile: false })
    expect(leaseContract({ contract_url: '  ', signed_contract_url: null }).onFile).toBe(false)
  })
})

describe('lease payment terms', () => {
  it('keeps only the terms that are set and make sense', () => {
    expect(
      leasePaymentTerms({
        lease_terms: { payment_day: 5, grace_period_days: 3, late_fee_percentage: 2.5 },
      }),
    ).toEqual({ day: 5, grace: 3, lateFee: 2.5 })
    expect(
      leasePaymentTerms({
        lease_terms: { payment_day: 0, grace_period_days: 0, late_fee_percentage: 0 },
      }),
    ).toEqual({ day: null, grace: null, lateFee: null })
    expect(leasePaymentTerms({ lease_terms: { payment_day: 40 } }).day).toBeNull()
    expect(leasePaymentTerms({})).toEqual({ day: null, grace: null, lateFee: null })
  })
})

describe('owner title', () => {
  it('accepts the codes the API knows, in any case, and nothing else', () => {
    expect(salutationCode('Mrs')).toBe('mrs')
    expect(salutationCode(' DR ')).toBe('dr')
    for (const bad of ['', 'sir', '<b>mr</b>', null, undefined]) {
      expect(salutationCode(bad)).toBeNull()
    }
  })
})
