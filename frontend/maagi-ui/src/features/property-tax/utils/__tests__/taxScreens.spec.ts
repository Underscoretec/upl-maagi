import { describe, it, expect } from 'vitest'
import type { RegisterRow } from '../taxRegister'
import type { Declaration } from '@/services/propertyDeclarationApi'
import { byDueDate, comingUp, coverageOf, groupRows, noticeStatus, notConfirmed, pageOf, paymentStatus, workItems } from '../taxScreens'

function row(id: string, over: Partial<RegisterRow> = {}): RegisterRow {
  return {
    dossier_id: id, owner: { id: 'o' + id, name: 'Owner ' + id, code: 'P-' + id }, taxpayer_type: 'individual', asset_label: 'Villa ' + id,
    asset_authority_reference: '', properties: [], accounting_post: 'COCODY', article_number: '', currency: 'XOF', assessed: 100000, notice_count: 1,
    previous_assessed: null, gap: null, paid: { total: 0, from_reserve: 0, advance: 0, by_owner: 0, opening: 0, credits_withholding: 0, credits_relief: 0 },
    obligations: 100000, remaining: 100000, arrears: 0, next_due_amount: 0, overdue_amount: 0, planned: 0, reserve_available: 0, shortfall: 0,
    documents: { notice: 'held', statement: 'held', receipts_missing: 0 }, open_differences: 0, flags: [], reasons: [], owner_note: '',
    ...over
  } as RegisterRow
}

const missing = (id: string, over: Partial<RegisterRow> = {}) =>
  row(id, { assessed: 0, notice_count: 0, obligations: 0, remaining: 0, documents: { notice: 'missing', statement: 'to_request', receipts_missing: 0 }, ...over })

describe('tax screens', () => {
  it('reads the notice status', () => {
    expect(noticeStatus(row('1'))).toBe('confirmed')
    expect(noticeStatus(row('1', { documents: { notice: 'held', notice_imported: true, statement: 'held', receipts_missing: 0 } }))).toBe('imported')
    expect(noticeStatus(row('1', { documents: { notice: 'to_complete', statement: 'held', receipts_missing: 0 } }))).toBe('to_complete')
    expect(noticeStatus(missing('1'))).toBe('missing')
  })

  it('measures coverage over the files and the properties without one', () => {
    const rows = [
      row('1'),
      row('2', { owner: { id: 'o1', name: 'Owner 1', code: '' }, documents: { notice: 'held', notice_imported: true, statement: 'held', receipts_missing: 0 } }),
      row('3', { documents: { notice: 'to_complete', statement: 'held', receipts_missing: 0 }, accounting_post: '' }),
      missing('4', { accounting_post: '' })
    ]
    const c = coverageOf(rows, 5, [{ property_id: 'p', property_name: 'Duplex', owner: { owner_id: 'o9', name: 'X', salutation: '' } }])
    expect(c).toMatchObject({ taxpayers: 3, files: 4, verified: 2, toComplete: 1, missing: 1, noFile: 1, noPost: 1, base: 5, eligible: 5, percent: 40 })
  })

  it('groups by taxpayer and never shows an incomplete group as paid', () => {
    const paid = { total: 100000, from_reserve: 0, advance: 0, by_owner: 0, opening: 0, credits_withholding: 0, credits_relief: 0 }
    const rows = [
      row('1', { owner: { id: 'a', name: 'A', code: '' }, remaining: 0, paid }),
      missing('2', { owner: { id: 'a', name: 'A', code: '' } }),
      row('3', { owner: { id: 'b', name: 'B', code: '' }, overdue_amount: 50000 }),
      row('4', { owner: { id: 'c', name: 'C', code: '' }, remaining: 0, paid })
    ]
    const g = groupRows(rows, 'taxpayer')
    expect(g.map((x) => [x.key, x.rows.length, x.payment])).toEqual([['a', 2, 'incomplete'], ['b', 1, 'overdue'], ['c', 1, 'paid']])
    expect(g[0].verified).toBe(1)
    expect(g[0].paid).toBe(100000)
    const posts = groupRows([row('1'), row('2', { accounting_post: '' })], 'post')
    expect(posts.map((x) => x.key)).toEqual(['COCODY', ''])
  })

  it('orders the register by due date, overdue first', () => {
    const rows = [
      missing('a'),
      row('b', { remaining: 0 }),
      row('c', { next_due_date: '2026-12-15' }),
      row('d', { overdue_amount: 10 }),
      row('e', { overdue_amount: 99 }),
      row('f', { next_due_date: '2026-11-15' })
    ]
    expect(byDueDate(rows).map((r) => r.dossier_id)).toEqual(['e', 'd', 'f', 'c', 'b', 'a'])
    expect(paymentStatus(rows[0])).toBe('not_started')
    expect(paymentStatus(rows[1])).toBe('paid')
  })

  it('estimates files without a notice from the estimate, else last year', () => {
    expect(notConfirmed([missing('1', { estimated: 300 }), missing('2', { previous_assessed: 200 }), missing('3'), row('4', { estimated: 999 })]))
      .toEqual({ amount: 500, files: 2 })
  })

  it('lists the work: overdue first, then notices, posts, missing files and late declarations', () => {
    const decl = (id: string, over: Partial<Declaration>) => ({ id, dossier_id: 'd', owner: { id: 'o', name: 'O' }, asset_label: 'Lot', status: 'in_preparation', deadline_state: 'on_track', ...over }) as Declaration
    const items = workItems(
      [missing('1'), row('2', { overdue_amount: 5 }), row('3', { accounting_post: '', documents: { notice: 'to_complete', statement: 'held', receipts_missing: 0 } })],
      [{ property_id: 'p', property_name: 'Duplex', owner: { owner_id: 'o9', name: 'X', salutation: '' } }],
      [decl('x', {}), decl('y', { deadline_state: 'legally_overdue' }), decl('z', { status: 'declaration_required' })]
    )
    expect(items.map((i) => i.kind)).toEqual(['overdue_instalment', 'declaration', 'no_notice', 'lines_to_complete', 'no_post', 'no_file', 'declaration'])
    expect(items[1].declarationId).toBe('y')
  })

  it('lists what is coming up from today', () => {
    const rows = [
      row('1', { next_due_date: '2026-12-15T00:00:00Z', next_due_amount: 5 }),
      row('2', { next_due_date: '2026-12-15T00:00:00Z', next_due_amount: 5 }),
      row('3', { next_due_date: '2026-09-15T00:00:00Z', next_due_amount: 5 })
    ]
    const camp = [{ code: 'legal_entity', statutory_due_date: '2027-01-15', annual_required: true, tax_files: 3, with_declaration: 0 },
      { code: 'individual', statutory_due_date: '2026-11-15', annual_required: false, tax_files: 0, with_declaration: 0 }]
    expect(comingUp(rows, camp, '2026-10-01')).toEqual([
      { date: '2026-12-15', kind: 'instalments', count: 2 },
      { date: '2027-01-15', kind: 'declarations', count: 3, category: 'legal_entity' }
    ])
  })

  it('pages a list', () => {
    expect(pageOf([1, 2, 3, 4, 5], 2, 2)).toEqual({ items: [3, 4], from: 3, to: 4, pages: 3 })
    expect(pageOf([], 3, 10)).toEqual({ items: [], from: 0, to: 0, pages: 1 })
  })
})
