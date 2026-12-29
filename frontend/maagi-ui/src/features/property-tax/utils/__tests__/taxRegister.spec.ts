import { describe, expect, it } from 'vitest'
import { normalizeRegister, propertiesLabel, registerSheets, type Register } from '../taxRegister'

const t = (key: string, params?: Record<string, unknown>) => (params ? `${key}:${JSON.stringify(params)}` : key)

const reg: Register = normalizeRegister(
  {
    fiscal_year: 2026,
    currency: 'XOF',
    rows: [
      {
        dossier_id: 'd1', owner: { id: 'o1', name: 'Owner A', code: 'P001' }, taxpayer_type: 'individual', asset_label: 'Lot 4',
        asset_authority_reference: 'TF 1', properties: [{ id: 'p1', title: 'Villa', code: 'B12' }, { id: 'p2', title: 'Studio', code: '' }],
        accounting_post: '908', article_number: '20260000000001', currency: 'XOF', assessed: 400000, notice_count: 1,
        previous_assessed: null, gap: null,
        paid: { total: 100000, from_reserve: 60000, advance: 0, by_owner: 40000, opening: 0, credits_withholding: 20000, credits_relief: 0 },
        obligations: 400000, remaining: 280000, arrears: 0, next_due_amount: 100000, overdue_amount: 200000, planned: 0,
        reserve_available: 120000, shortfall: 80000,
        documents: { notice: 'held', statement: 'to_request', receipts_missing: 1 }, open_differences: 0,
        flags: ['overdue', 'shortfall'], reasons: ['reserve_short'], owner_note: 'January rent not collected'
      }
    ],
    totals_by_accounting_post: [
      { accounting_post: '908', rows: 1, assessed: 400000, paid: 100000, credits: 20000, remaining: 280000, arrears: 0, overdue_amount: 200000, reserve_available: 120000, shortfall: 80000 }
    ],
    totals: { accounting_post: '', rows: 1, assessed: 400000, paid: 100000, credits: 20000, remaining: 280000, arrears: 0, overdue_amount: 200000, reserve_available: 120000, shortfall: 80000 }
  },
  2026
)

describe('taxRegister', () => {
  it('fills empty lists from the API', () => {
    const empty = normalizeRegister({ rows: null } as unknown as Register, 2027)
    expect(empty.fiscal_year).toBe(2027)
    expect(empty.rows).toEqual([])
    expect(empty.totals.rows).toBe(0)
  })

  it('lists the properties with their codes', () => {
    expect(propertiesLabel(reg.rows[0])).toBe('Villa (B12), Studio')
  })

  it('exports the rows with the codes to compare, and the totals per post', () => {
    const [rows, totals] = registerSheets(reg, t, (minor) => minor)
    expect(rows.name).toBe('tax.register.sheetRows:{"year":2026}')
    expect(rows.rows).toHaveLength(2)
    const header = rows.rows[0]
    const line = rows.rows[1]
    expect(line[header.indexOf('tax.register.columns.ownerCode')]).toBe('P001')
    expect(line[header.indexOf('tax.register.columns.articleNumber')]).toBe('20260000000001')
    expect(line[header.indexOf('tax.register.columns.previousAssessed')]).toBe('')
    expect(line[header.indexOf('tax.register.columns.byOwner')]).toBe(40000)
    expect(line[header.indexOf('tax.register.columns.flags')]).toBe('tax.register.flags.overdue, tax.register.flags.shortfall')
    expect(line[header.indexOf('tax.register.columns.ownerNote')]).toBe('January rent not collected')
    expect(totals.rows).toHaveLength(3)
    expect(totals.rows[1][0]).toBe('908')
    expect(totals.rows[2][0]).toBe('tax.register.allPosts')
  })
})
