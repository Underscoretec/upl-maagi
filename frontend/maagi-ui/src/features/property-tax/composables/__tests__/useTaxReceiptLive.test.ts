import { describe, it, expect } from 'vitest'
import { parseReceiptChange } from '../useTaxReceiptLive'

describe('parseReceiptChange', () => {
  it('reads a tax_receipt.changed frame', () => {
    const c = parseReceiptChange({ type: 'financial_update', data: { event_type: 'tax_receipt.changed', entity_id: 'e1', data: { receipt_id: 'r1', status: 'verified', dossier_ids: ['d1', 'd2'] } } })
    expect(c).toEqual({ receiptId: 'r1', status: 'verified', dossierIds: ['d1', 'd2'] })
  })
  it('takes the receipt from the entity when the data does not carry it, and tolerates missing lists', () => {
    expect(parseReceiptChange({ type: 'financial_update', data: { event_type: 'tax_receipt.changed', entity_id: 'e1', data: null } })).toEqual({ receiptId: 'e1', status: '', dossierIds: [] })
  })
  it('ignores every other frame', () => {
    expect(parseReceiptChange({ type: 'financial_update', data: { event_type: 'payment.completed', data: {} } })).toBeNull()
    expect(parseReceiptChange({ type: 'financial_update', data: null })).toBeNull()
  })
})
