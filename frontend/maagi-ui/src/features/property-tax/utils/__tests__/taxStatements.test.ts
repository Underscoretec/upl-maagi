import { describe, it, expect } from 'vitest'
import {
  AMOUNT_COLUMNS,
  differenceKey,
  differenceShowsAmounts,
  emptyGridRow,
  gridRowsValid,
  isBlankRow,
  isoToLocalInput,
  localInputToIso,
  parseMinor,
  recordedEffects,
  rowOutcome,
  rowsBody,
  sumRows,
  totalGaps,
  zeroAmounts,
  type StatementRow
} from '../taxStatements'

function row(over: Record<string, unknown> = {}) {
  return { ...emptyGridRow(), article_number: '2026 0400 1 000123', fiscal_year: 2026, amount_issued: 288000, remaining: 208000, ...over }
}

describe('statement grid totals', () => {
  it('sums each column over the rows', () => {
    const s = sumRows([row(), row({ amount_issued: 100, remaining: 50, paid: 7 })])
    expect(s.amount_issued).toBe(288100)
    expect(s.remaining).toBe(208050)
    expect(s.paid).toBe(7)
  })

  it('has no gap when the rows add up to the total row', () => {
    const rows = [row(), row({ amount_issued: 100 })]
    const total = { ...zeroAmounts(), amount_issued: 288100, remaining: 416000 }
    expect(totalGaps(rows, total)).toEqual([])
  })

  it('names each column that differs, with the signed difference', () => {
    const rows = [row(), row({ amount_issued: 100 })]
    const total = { ...zeroAmounts(), amount_issued: 288000, remaining: 416100, paid: 0 }
    expect(totalGaps(rows, total)).toEqual([
      { column: 'amount_issued', difference: 100 },
      { column: 'remaining', difference: -100 }
    ])
  })
})

describe('statement rows to send', () => {
  it('leaves blank rows out and positions the rest from 1', () => {
    const rows = [row(), emptyGridRow(), row({ fiscal_year: 2025, article_number: '' })]
    expect(isBlankRow(rows[1])).toBe(true)
    const body = rowsBody(rows)
    expect(body.map((r) => r.position)).toEqual([1, 2])
    expect(body[0].article_number).toBe('202604001000123')
    expect(body[1].fiscal_year).toBe(2025)
    for (const c of AMOUNT_COLUMNS) expect(typeof body[0][c]).toBe('number')
  })

  it('needs a year on every typed row and at least one row', () => {
    expect(gridRowsValid([])).toBe(false)
    expect(gridRowsValid([emptyGridRow()])).toBe(false)
    expect(gridRowsValid([row()])).toBe(true)
    expect(gridRowsValid([row(), row({ fiscal_year: null })])).toBe(false)
    expect(gridRowsValid([row({ fiscal_year: 99 })])).toBe(false)
  })
})

describe('typed amounts and dates', () => {
  it('reads an amount in major units, with a comma or spaces, as minor units', () => {
    const toMinor = (n: number) => Math.round(n * 100)
    expect(parseMinor('1 234,5', toMinor)).toBe(123450)
    expect(parseMinor('', toMinor)).toBe(0)
    expect(parseMinor('-5', toMinor)).toBe(0)
    expect(parseMinor('abc', toMinor)).toBe(0)
  })

  it('round-trips a local date-time field through an instant', () => {
    const local = '2026-12-22T09:30'
    expect(isoToLocalInput(localInputToIso(local))).toBe(local)
    expect(localInputToIso('')).toBe('')
    expect(isoToLocalInput(undefined)).toBe('')
  })
})

describe('recorded row outcome', () => {
  it('badges each way a row was matched', () => {
    expect(rowOutcome('article')).toEqual({ key: 'article', tone: 'success' })
    expect(rowOutcome('year_and_asset')?.tone).toBe('info')
    expect(rowOutcome('created')?.tone).toBe('warning')
    expect(rowOutcome('unmatched')?.tone).toBe('danger')
    expect(rowOutcome(undefined)).toBeNull()
    expect(rowOutcome('something_new')).toBeNull()
  })

  it('lists what recording wrote, only the amounts above zero', () => {
    const r = { ...zeroAmounts(), position: 1, article_number: '', cadastral_reference: '', accounting_post: '', accounting_post_name: '', fiscal_year: 2025, opening_payment: 40000, withholding_pending: 0, penalty_recorded: 5000, relief_recorded: 0, payment_in_progress: 3000 } as StatementRow
    expect(recordedEffects(r)).toEqual([
      { key: 'openingPayment', amount: 40000 },
      { key: 'penaltyRecorded', amount: 5000 },
      { key: 'paymentInProgress', amount: 3000 }
    ])
  })

  it('has a sentence for each known difference and a generic one otherwise', () => {
    expect(differenceKey('remaining_gap')).toBe('tax.statements.diff.remaining_gap')
    expect(differenceKey('a_future_code')).toBe('tax.statements.diff.other')
    expect(differenceShowsAmounts('remaining_gap', { dgi_amount: 1, maagi_amount: 2 })).toBe(true)
    expect(differenceShowsAmounts('no_calendar', { dgi_amount: 0, maagi_amount: 0 })).toBe(false)
  })
})
