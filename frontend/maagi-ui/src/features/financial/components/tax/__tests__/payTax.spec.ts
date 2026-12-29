import { describe, it, expect } from 'vitest'
import type { PayableInstalment } from '@/services/taxPaymentApi'
import {
  PAY_TAX_DEFAULTS,
  buildGroups,
  compareInstalments,
  buildPayloads,
  canSubmit,
  capToReserve,
  isTickedByDefault,
  ownerSummaries,
} from '../payTax'

const NOW = new Date('2026-12-22T10:00:00Z')
const m = (amount: number) => ({ amount, currency: 'XOF' })

function inst(id: string, opts: Partial<PayableInstalment> & { owner?: string; payable?: number; free?: number } = {}): PayableInstalment {
  const { owner, payable: payableOpt, free, ...over } = opts
  const payable = payableOpt ?? 100000
  return {
    id, dossier_id: 'd1', number: 1, due_date: '2026-12-31T00:00:00Z', status: 'pending',
    amount: m(payable), paid: m(0), outstanding: m(payable), asset_label: 'Villa A',
    taxpayer: { owner_id: owner ?? 'o1', name: 'Adjo', salutation: '' },
    fiscal_year: 2026, accounting_post: '', allocated: m(0), payable: m(payable),
    reserve_available: m(free ?? 150000), reserve_committed: m(0),
    proposed_from_reserve: m(0), shortfall: m(0),
    ...over,
  } as PayableInstalment
}

describe('payTax helper', () => {
  it('orders by due date, so a deferred past-year instalment does not jump ahead', () => {
    const rows = [
      inst('late', { fiscal_year: 2025, due_date: '2026-10-15T00:00:00Z', accounting_post: 'P1' }),
      inst('now', { fiscal_year: 2026, due_date: '2026-06-15T00:00:00Z', accounting_post: 'P1' }),
    ]
    expect(buildGroups(rows, NOW)[0].rows.map(r => r.instalment.id)).toEqual(['now', 'late'])
    expect(compareInstalments(rows[0], rows[1], true)).toBeLessThan(0)
  })

  it('groups by accounting post and lists instalments by due date', () => {
    const rows = [
      inst('a', { fiscal_year: 2026, due_date: '2026-09-15T00:00:00Z', accounting_post: 'P1' }),
      inst('b', { fiscal_year: 2025, due_date: '2025-12-15T00:00:00Z', accounting_post: 'P1' }),
      inst('c', { fiscal_year: 2026, due_date: '2026-03-15T00:00:00Z', accounting_post: 'P1' }),
      inst('d', { accounting_post: '' }),
    ]
    const groups = buildGroups(rows, NOW)
    expect(groups.map(g => g.post)).toEqual(['P1', ''])
    expect(groups[0].rows.map(r => r.instalment.id)).toEqual(['b', 'c', 'a'])
  })

  it('ticks overdue, past-year and soon-due instalments, and pre-fills the full remaining amount', () => {
    expect(isTickedByDefault(inst('x', { fiscal_year: 2025 }), NOW)).toBe(true)
    expect(isTickedByDefault(inst('x', { status: 'overdue' }), NOW)).toBe(true)
    expect(isTickedByDefault(inst('x', { due_date: '2027-01-10T00:00:00Z' }), NOW)).toBe(true)
    expect(isTickedByDefault(inst('x', { due_date: '2027-03-15T00:00:00Z' }), NOW)).toBe(false)
    expect(PAY_TAX_DEFAULTS.dueWindowDays).toBe(30)
    const [g] = buildGroups([inst('a', { payable: 80000 })], NOW)
    expect(g.rows[0].amount).toBe(80000)
  })

  it('pre-fills the catch-up of an asset behind, and leaves the rows it does not reach unticked', () => {
    const groups = buildGroups(
      [
        inst('past', { due_date: '2025-06-15T00:00:00Z', fiscal_year: 2025, payable: 120000, catch_up: m(120000) }),
        inst('sep', { due_date: '2026-09-15T00:00:00Z', payable: 75000, catch_up: m(15000) }),
        inst('dec', { due_date: '2026-12-15T00:00:00Z', payable: 75000, catch_up: m(0) }),
        inst('other', { due_date: '2026-12-31T00:00:00Z', owner: 'o2', payable: 10000 }),
      ],
      new Date('2026-12-26T00:00:00Z')
    )
    const rows = Object.fromEntries(groups.flatMap((g) => g.rows).map((r) => [r.instalment.id, r]))
    expect(rows.past.ticked).toBe(true)
    expect(rows.past.amount).toBe(120000)
    expect(rows.sep.amount).toBe(15000)
    expect(rows.dec.ticked).toBe(false)
    expect(rows.other.ticked).toBe(true)
    expect(rows.other.amount).toBe(10000)
  })

  it('leaves out rows with nothing left to pay', () => {
    expect(buildGroups([inst('a', { payable: 0 })], NOW)).toEqual([])
  })

  it('computes the shortfall per owner on ticked rows only', () => {
    const groups = buildGroups([
      inst('a', { payable: 100000, free: 150000 }),
      inst('b', { payable: 100000, free: 150000, due_date: '2027-01-05T00:00:00Z' }),
      inst('c', { payable: 100000, free: 500000, owner: 'o2', due_date: '2027-06-01T00:00:00Z' }),
    ], NOW)
    const s = ownerSummaries(groups)
    expect(s.get('o1')).toMatchObject({ available: 150000, planned: 200000, shortfall: 50000 })
    expect(s.get('o2')).toMatchObject({ planned: 0, shortfall: 0 })
    expect(canSubmit(groups)).toBe(false)
  })

  it('subtracts the reserve already planned on open drafts', () => {
    const i = inst('a', { free: 150000 })
    i.reserve_committed = m(120000)
    const s = ownerSummaries(buildGroups([i], NOW))
    expect(s.get('o1')?.available).toBe(30000)
  })

  it('caps ticked rows in order to what the owner reserve holds', () => {
    const groups = buildGroups([
      inst('a', { due_date: '2026-12-01T00:00:00Z' }),
      inst('b', { due_date: '2026-12-20T00:00:00Z' }),
    ], NOW)
    capToReserve(groups)
    expect(groups[0].rows.map(r => r.amount)).toEqual([100000, 50000])
    expect(ownerSummaries(groups).get('o1')?.shortfall).toBe(0)
    expect(canSubmit(groups)).toBe(true)
  })

  it('refuses an invalid amount on a ticked row', () => {
    const groups = buildGroups([inst('a')], NOW)
    groups[0].rows[0].amount = 0
    expect(canSubmit(groups)).toBe(false)
    groups[0].rows[0].amount = 100001
    expect(canSubmit(groups)).toBe(false)
    groups[0].rows[0].amount = 40000
    expect(canSubmit(groups)).toBe(true)
    groups[0].rows[0].ticked = false
    expect(canSubmit(groups)).toBe(false)
  })

  it('builds one payload per group with zero advance and an amount equal to the sum', () => {
    const groups = buildGroups([
      inst('a', { accounting_post: 'P1', payable: 70000, free: 500000 }),
      inst('b', { accounting_post: 'P1', payable: 30000, free: 500000 }),
      inst('c', { accounting_post: '', payable: 50000, free: 500000 }),
      inst('d', { accounting_post: 'P2', payable: 10000, free: 500000, due_date: '2028-01-01T00:00:00Z' }),
    ], NOW)
    const payloads = buildPayloads(groups)
    expect(payloads.map(p => p.post).sort()).toEqual(['', 'P1'])
    const p1 = payloads.find(p => p.post === 'P1')!
    expect(p1.amount).toBe(100000)
    expect(p1.currency).toBe('XOF')
    expect(p1.allocations).toEqual([
      { obligation_id: expect.any(String), from_reserve: expect.any(Number), advance: 0 },
      { obligation_id: expect.any(String), from_reserve: expect.any(Number), advance: 0 },
    ])
    expect(p1.allocations.reduce((s, a) => s + a.from_reserve + a.advance, 0)).toBe(p1.amount)
  })

  it('splits an advanced owner\'s rows into the reserve part and the advance, oldest first', () => {
    const groups = buildGroups([
      inst('a', { accounting_post: 'P1', payable: 70000, free: 100000, due_date: '2026-12-01T00:00:00Z' }),
      inst('b', { accounting_post: 'P2', payable: 60000, free: 100000, due_date: '2026-12-20T00:00:00Z' }),
    ], NOW)
    expect(ownerSummaries(groups).get('o1')?.shortfall).toBe(30000)
    expect(canSubmit(groups)).toBe(false)
    const advanced = new Set(['o1'])
    expect(canSubmit(groups, advanced)).toBe(true)
    const payloads = buildPayloads(groups, advanced)
    const all = payloads.flatMap(p => p.allocations)
    expect(all.map(a => [a.from_reserve, a.advance])).toEqual([[70000, 0], [30000, 30000]])
    for (const p of payloads) expect(p.amount).toBe(p.allocations.reduce((s, a) => s + a.from_reserve + a.advance, 0))
  })
})
