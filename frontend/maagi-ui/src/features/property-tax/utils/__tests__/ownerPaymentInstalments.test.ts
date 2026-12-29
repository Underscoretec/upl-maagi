import { describe, expect, it } from 'vitest'
import { ownerPaymentInstalments, suggestAllocations } from '../taxOutsidePayments'

describe('ownerPaymentInstalments', () => {
  const m = (amount: number) => ({ amount, currency: 'XOF' })
  const inst = (id: string, dossier: string, number: number, due: string, outstanding: number, extra: Record<string, unknown> = {}) =>
    ({ id, dossier_id: dossier, number, due_date: due, status: 'due', amount: m(100), paid: m(0), outstanding: m(outstanding), asset_label: '', taxpayer: { owner_id: 'o', name: '', salutation: '' }, ...extra }) as never

  it('lists this tax file first by due date, then the other years, and pre-fills this file only', () => {
    const here = [inst('h2', 'f26', 2, '2026-06-15', 100), inst('h1', 'f26', 1, '2026-03-15', 100)]
    const owner = [
      inst('h1', 'f26', 1, '2026-03-15', 100, { fiscal_year: 2026, payable: m(100) }),
      inst('p4', 'f25', 4, '2025-12-15', 80, { fiscal_year: 2025, payable: m(60) }),
      inst('p3', 'f25', 3, '2025-09-15', 0, { fiscal_year: 2025, payable: m(0) })
    ]
    const list = ownerPaymentInstalments('f26', 2026, here, owner)
    expect(list.map((i) => i.id)).toEqual(['h1', 'h2', 'p4'])
    expect(list.map((i) => i.here)).toEqual([true, true, false])
    expect(list[2].outstanding.amount).toBe(60)
    expect(suggestAllocations(list.filter((i) => i.here), 150)).toEqual({ h1: 100, h2: 50 })
  })
})
