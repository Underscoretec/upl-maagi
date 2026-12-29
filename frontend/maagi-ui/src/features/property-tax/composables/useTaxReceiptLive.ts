import { useSSE, type SSEEvent } from '@/composables/useSSE'

export interface ReceiptChange {
  receiptId: string
  status: string
  dossierIds: string[]
}

/** Reads a tax_receipt.changed frame of the financial stream; null for any other frame. */
export function parseReceiptChange(event: SSEEvent): ReceiptChange | null {
  const frame = event.data as { event_type?: unknown; entity_id?: unknown; data?: Record<string, unknown> | null } | null
  if (!frame || frame.event_type !== 'tax_receipt.changed') return null
  const d = frame.data ?? {}
  const receiptId = typeof d.receipt_id === 'string' ? d.receipt_id : typeof frame.entity_id === 'string' ? frame.entity_id : ''
  const ids = Array.isArray(d.dossier_ids) ? d.dossier_ids.filter((x): x is string => typeof x === 'string') : []
  return { receiptId, status: typeof d.status === 'string' ? d.status : '', dossierIds: ids }
}

/** Calls onChange when a DGI receipt of the agency is settled (its lookup ended); stops with the screen. */
export function useTaxReceiptLive(onChange: (c: ReceiptChange) => void) {
  return useSSE({
    endpoint: 'financial',
    events: ['financial_update'],
    onEvent: (e) => {
      const change = parseReceiptChange(e)
      if (change) onChange(change)
    }
  })
}
