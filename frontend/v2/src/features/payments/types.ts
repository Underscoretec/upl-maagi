import type { Money } from '@/lib/format'

/** GET /payments/methods → data.items[] (dto/payment_method_response.go), for the agency's region. */
export interface ApiPaymentMethod {
  code: string
  label_en: string
  label_fr: string
  sort_order: number
  /** Cheques and transfers: the payment waits to clear before it counts. */
  settles_async: boolean
  requires_fields?: { name: string; type: string; required: boolean }[] | null
}

/** GET /payment-destinations?payee_type=agency&payee_id= → data.items[] (party_account_dto.go). */
export interface ApiCollectionAccount {
  id: string
  /** bank_transfer, wire_swift, mobile_money… */
  kind: string
  details?: { provider?: string } & Record<string, unknown>
  is_primary: boolean
  label: string
  currency: string
  active: boolean
  purposes: string[] | null
}

/** POST /payments/invoice-settlement body (invoice_settlement_handler.go recordInvoicePaymentRequest). */
export interface RecordPaymentPayload {
  /** The renter who paid. */
  client_id: string
  invoice_id?: string
  lease_id?: string
  amount: Money
  method: string
  receipt_ref?: string
  description?: string
  paid_at?: string
  generate_receipt: boolean
  collection_account_id?: string
  cheque_bank?: string
  cheque_number?: string
}

/** The invoice a payment is for, when known: shown, and its balance proposed. */
export interface PaymentTarget {
  invoiceId: string
  label: string
  /** What is left to pay, minor units. */
  remaining: Money
  dueDate?: string
  /** Already recorded and waiting to be confirmed, minor units. */
  pending?: number
}
