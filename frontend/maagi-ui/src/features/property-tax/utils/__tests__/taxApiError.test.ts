import { describe, it, expect } from 'vitest'
import { taxApiError } from '../taxApiError'
import { statementErrorMessage } from '../taxStatementErrors'

describe('taxApiError', () => {
  it('reads the code and details of an error made by the API client', () => {
    const err = Object.assign(new Error('x'), { code: 'tax.payment.paid_to_date_below_held', details: { code: 'tax.payment.paid_to_date_below_held', details: { held: 80000 } } })
    expect(taxApiError(err)).toEqual({ code: 'tax.payment.paid_to_date_below_held', details: { held: 80000 } })
  })

  it('reads a raw response too, and survives anything else', () => {
    expect(taxApiError({ response: { data: { code: 'tax.statement.other_taxpayer', details: { position: 3 } } } })).toEqual({
      code: 'tax.statement.other_taxpayer', details: { position: 3 }
    })
    expect(taxApiError(null)).toEqual({ code: '', details: {} })
    expect(taxApiError({ code: 'ERR_NETWORK' }).code).toBe('')
  })
})

describe('statementErrorMessage', () => {
  const messages: Record<string, string> = {
    'tax.statements.errors.tax_statement_other_taxpayer': 'Row {position} is another taxpayer',
    'tax.statements.errors.tax_statement_total_mismatch': 'Differs: {columns}',
    'tax.statements.errors.tax_payment_paid_to_date_below_held': 'Holds {held}',
    'tax.statements.columns.paid': 'Paid',
    'tax.files.errors.generic': 'Generic'
  }
  const t = (key: string, p: Record<string, unknown> = {}) => (messages[key] ?? key).replace(/\{(\w+)\}/g, (_, k) => String(p[k]))
  const te = (key: string) => key in messages

  it('turns a code into its sentence with its details, never the code', () => {
    const e = (code: string, details: unknown) => ({ code, details: { details } })
    expect(statementErrorMessage(e('tax.statement.other_taxpayer', { position: 3 }), t, te)).toBe('Row 3 is another taxpayer')
    expect(statementErrorMessage(e('tax.statement.total_mismatch', { columns: ['paid', 'bogus'] }), t, te)).toBe('Differs: Paid')
    expect(statementErrorMessage(e('tax.payment.paid_to_date_below_held', { held: 80000 }), t, te, (m) => `${m} F`)).toBe('Holds 80000 F')
  })

  it('falls back to a generic sentence for an unknown code', () => {
    expect(statementErrorMessage({ code: 'tax.statement.brand_new' }, t, te)).toBe('Generic')
    expect(statementErrorMessage(new Error('SELECT 1'), t, te)).toBe('Generic')
  })
})
