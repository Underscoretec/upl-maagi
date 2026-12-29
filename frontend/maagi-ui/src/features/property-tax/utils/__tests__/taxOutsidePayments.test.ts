import { describe, it, expect } from 'vitest'
import type { TaxPaymentAllocation } from '@/services/taxPaymentApi'
import type { Instalment } from '../taxFiles'
import {
  canRecordReceipt,
  cancelPaymentBody,
  receiptPrefillFor,
  mergePayments,
  ownerPaymentBody,
  ownerPaymentValid,
  paidToDateBody,
  paymentTotals,
  payableInstalments,
  showsCancel,
  suggestAllocations,
  type OutsidePayment
} from '../taxOutsidePayments'

function center(id: string, date: string, status: TaxPaymentAllocation['status'] = 'sent'): TaxPaymentAllocation {
  return {
    id, disbursement_id: 'd', dossier_id: 'f', installment_id: 'i', owner_id: 'o', owner_name: 'A', owner_salutation: '', asset_label: 'V',
    fiscal_year: 2026, instalment_number: 1, due_date: date, accounting_post: '', amount: 72000, from_reserve: 72000, advance: 0, currency: 'XOF',
    status, receipt_status: 'missing', sent_at: date, created_at: date
  }
}
function outside(id: string, date: string, over: Partial<OutsidePayment> = {}): OutsidePayment {
  return {
    id, payment_id: 'p1', source: 'owner_direct', status: 'completed', instalment_id: 'i2', instalment_number: 2, due_date: date, fiscal_year: 2026,
    amount: 8000, currency: 'XOF', payment_date: date, receipt_status: 'missing', counts_as_paid: true, cancellable: true, replaced_amount: 0, created_at: date, ...over
  }
}
function inst(id: string, number: number, due: string, outstanding: number, status: Instalment['status'] = 'due'): Instalment {
  const m = (amount: number) => ({ amount, currency: 'XOF' })
  return { id, dossier_id: 'f', number, due_date: due, status, amount: m(72000), paid: m(72000 - outstanding), outstanding: m(outstanding), asset_label: 'V', taxpayer: { owner_id: 'o', name: 'A', salutation: '' } }
}

describe('payments of a tax file from every source', () => {
  it('puts Payment Center and outside payments together, newest first, each with its source', () => {
    const lines = mergePayments(
      [center('a', '2026-03-01T00:00:00Z')],
      [outside('b', '2026-05-01T00:00:00Z'), outside('c', '2026-04-01T00:00:00Z', { source: 'migration', receipt_status: '', payment_id: 'p2' })]
    )
    expect(lines.map((l) => l.source)).toEqual(['owner_direct', 'migration', 'payment_center'])
    expect(lines[0].receipt).toBe('missing')
    expect(lines[1].receipt).toBe('toConfirm')
    expect(lines[2].state).toBe('paid')
  })

  it('puts the payment written last first when dates are the same', () => {
    const lines = mergePayments(null, [
      outside('old', '2026-05-01T00:00:00Z', { payment_id: 'p-old', created_at: '2026-05-01T08:00:00Z' }),
      outside('new', '2026-05-01T00:00:00Z', { payment_id: 'p-new', created_at: '2026-05-01T09:00:00Z' })
    ])
    expect(lines.map((l) => l.paymentId)).toEqual(['p-new', 'p-old'])
  })

  it('shows a payment in progress apart and does not count it', () => {
    const lines = mergePayments(null, [
      outside('a', '2026-05-01T00:00:00Z', { source: 'dgi_statement', status: 'in_progress', counts_as_paid: false, cancellable: false, instalment_id: null, instalment_number: 0, receipt_status: 'statement' }),
      outside('b', '2026-05-02T00:00:00Z', { source: 'dgi_statement', receipt_status: 'statement', cancellable: false })
    ])
    const progress = lines.find((l) => l.state === 'in_progress')!
    expect(progress.receipt).toBe('')
    expect(progress.instalmentNumber).toBeUndefined()
    expect(paymentTotals(lines)).toEqual({ counted: 8000, inProgress: 8000 })
  })

  it('handles missing lists', () => {
    expect(mergePayments(undefined, null)).toEqual([])
  })

  it('offers cancel once per payment, on its first row, only when cancellable', () => {
    const lines = mergePayments(null, [
      outside('a', '2026-05-01T00:00:00Z'),
      outside('b', '2026-05-01T00:00:00Z'),
      outside('c', '2026-04-01T00:00:00Z', { payment_id: 'p9', cancellable: false })
    ])
    const flags = lines.map((_, i) => showsCancel(lines, i))
    expect(flags.filter(Boolean)).toHaveLength(1)
    expect(lines[flags.indexOf(true)].paymentId).toBe('p1')
  })
})

describe('allocating a payment by the owner', () => {
  const list = [inst('i3', 3, '2026-09-01T00:00:00Z', 72000), inst('i1', 1, '2026-03-01T00:00:00Z', 0, 'paid'), inst('i2', 2, '2026-06-01T00:00:00Z', 64000, 'partial'), inst('x', 4, '2026-12-01T00:00:00Z', 5, 'cancelled')]

  it('lists the instalments still to pay, by due date', () => {
    expect(payableInstalments(list).map((i) => i.id)).toEqual(['i2', 'i3'])
  })

  it('spreads the amount over them by due date, each up to what it has outstanding', () => {
    expect(suggestAllocations(list, 70000)).toEqual({ i2: 64000, i3: 6000 })
    expect(suggestAllocations(list, 1000)).toEqual({ i2: 1000 })
    expect(suggestAllocations(list, 0)).toEqual({})
  })

  it('accepts an automatic payment with a date and an amount', () => {
    const f = { date: '2026-12-22', amount: 1000, accounting_post: '', receipt_number: '', notes: '', allocations: null }
    expect(ownerPaymentValid(f, list)).toBe(true)
    expect(ownerPaymentValid({ ...f, amount: 0 }, list)).toBe(false)
    expect(ownerPaymentValid({ ...f, date: '' }, list)).toBe(false)
  })

  it('needs chosen allocations to add up to the amount and stay within what is outstanding', () => {
    const f = { date: '2026-12-22', amount: 70000, accounting_post: '908', receipt_number: ' 123 ', notes: '', allocations: { i2: 64000, i3: 6000 } as Record<string, number> }
    expect(ownerPaymentValid(f, list)).toBe(true)
    expect(ownerPaymentValid({ ...f, allocations: { i2: 64000, i3: 5000 } }, list)).toBe(false)
    expect(ownerPaymentValid({ ...f, amount: 65000, allocations: { i2: 65000 } }, list)).toBe(false)
    expect(ownerPaymentValid({ ...f, allocations: {} }, list)).toBe(false)
  })

  it('builds the payload: UTC date, trimmed text, only the allocations above zero', () => {
    const body = ownerPaymentBody({ date: '2026-12-22', amount: 70000, accounting_post: ' 908 ', receipt_number: ' 123 ', notes: '', allocations: { i2: 64000, i3: 6000, i4: 0 } })
    expect(body).toEqual({
      action: 'record_owner_payment', date: '2026-12-22T00:00:00Z', amount: 70000, accounting_post: '908', receipt_number: '123', notes: undefined,
      allocations: [{ installment_id: 'i2', amount: 64000 }, { installment_id: 'i3', amount: 6000 }]
    })
    expect(ownerPaymentBody({ date: '2026-12-22', amount: 1, accounting_post: '', receipt_number: '', notes: '', allocations: null }).allocations).toBeUndefined()
  })

  it('builds the paid-to-date and cancel payloads', () => {
    expect(paidToDateBody('2026-12-22', 80000)).toEqual({ action: 'record_paid_to_date', date: '2026-12-22T00:00:00Z', amount: 80000 })
    expect(cancelPaymentBody('p1')).toEqual({ action: 'cancel_payment', payment_id: 'p1' })
  })
})

describe('recording a receipt for a payment', () => {
  const center = (id: string, status: 'sent' | 'planned', receipt: 'missing' | 'verified', post = '908') =>
    ({ id, disbursement_id: 'd', dossier_id: 'f1', installment_id: 'i', owner_id: 'o', owner_name: '', owner_salutation: '', asset_label: '', fiscal_year: 2026, instalment_number: 1, due_date: '', accounting_post: post, amount: 100, from_reserve: 100, advance: 0, currency: 'XOF', status, receipt_status: receipt, sent_at: '2026-01-02T00:00:00Z', created_at: '2026-01-01T00:00:00Z' }) as never
  const owner = (id: string, payment_id: string, over = {}) =>
    ({ id, payment_id, source: 'owner_direct', status: 'completed', fiscal_year: 2026, amount: 50, currency: 'XOF', payment_date: '2026-02-01T00:00:00Z', accounting_post: '', receipt_status: 'missing', counts_as_paid: true, cancellable: true, replaced_amount: 0, created_at: '2026-02-01T00:00:00Z', ...over }) as never

  it('offers it for paid payments of the Payment Center or the owner that have no receipt', () => {
    const lines = mergePayments([center('a', 'sent', 'missing'), center('b', 'planned', 'missing'), center('c', 'sent', 'verified')], [owner('r1', 'p1'), owner('r2', 'p2', { source: 'dgi_statement', receipt_status: 'statement' })])
    expect(lines.filter(canRecordReceipt).map((l) => l.recordId).sort()).toEqual(['a', 'r1'])
  })

  it('ticks all the rows of a payment by the owner and takes the payment post, else the file post', () => {
    const lines = mergePayments([], [owner('r1', 'p1', { payment_date: '2026-02-01T00:00:00Z' }), owner('r2', 'p1')])
    const first = lines[0]
    expect(receiptPrefillFor(lines, first, 'f1', '909')).toEqual({ post: '909', dossier: 'f1', allocations: [], payments: expect.arrayContaining(['r1', 'r2']) })
    const one = mergePayments([center('a', 'sent', 'missing')], [])
    expect(receiptPrefillFor(one, one[0], 'f1', '909')).toEqual({ post: '908', dossier: 'f1', allocations: ['a'], payments: [] })
  })
})
