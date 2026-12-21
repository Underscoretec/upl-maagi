/**
 * destinationKind.ts
 *
 * Shared constants for payment destination kinds and the details each kind
 * carries. Exported from a separate module (not inside <script setup>) because
 * <script setup> does not allow ES module exports.
 *
 * The detail keys and required fields mirror the backend
 * (financial/domain/payment_destination.go, *Details structs and their
 * constructors): a key the backend does not read is dropped, and a missing
 * required key is refused with missing_<key>.
 */

import type { DestinationKind } from '@/services/paymentDestinationApi'

export const DESTINATION_KINDS: DestinationKind[] = [
  'bank_transfer',
  'mobile_money',
  'cash_pickup',
  'check_to_payee',
  'wire_swift',
  'other',
]

export const MOBILE_MONEY_PROVIDERS = ['wave', 'orange', 'mtn', 'moov', 'other'] as const

// ─── Detail fields per kind ───────────────────────────────────────────────────

export interface DestinationField {
  /** Key in `details`, as the backend reads it. */
  key: string
  required: boolean
  input: 'text' | 'phone' | 'textarea' | 'provider'
  /** Prefilled with the payee's name when the kind is chosen. */
  payeeName?: boolean
}

export const DESTINATION_FIELDS: Record<DestinationKind, DestinationField[]> = {
  bank_transfer: [
    { key: 'bank_name', required: true, input: 'text' },
    { key: 'account_name', required: true, input: 'text', payeeName: true },
    { key: 'account_number', required: true, input: 'text' },
    { key: 'iban', required: false, input: 'text' },
    { key: 'swift_code', required: false, input: 'text' },
    { key: 'routing_number', required: false, input: 'text' },
  ],
  mobile_money: [
    { key: 'provider', required: true, input: 'provider' },
    { key: 'phone', required: true, input: 'phone' },
    { key: 'account_name', required: true, input: 'text', payeeName: true },
  ],
  cash_pickup: [
    { key: 'pickup_location', required: true, input: 'text' },
    { key: 'contact_name', required: true, input: 'text', payeeName: true },
    { key: 'contact_phone', required: false, input: 'phone' },
  ],
  check_to_payee: [
    { key: 'payable_to', required: true, input: 'text', payeeName: true },
    { key: 'mailing_address', required: true, input: 'textarea' },
  ],
  wire_swift: [
    { key: 'bank_name', required: true, input: 'text' },
    { key: 'account_name', required: true, input: 'text', payeeName: true },
    { key: 'account_number', required: true, input: 'text' },
    { key: 'swift_code', required: true, input: 'text' },
    { key: 'intermediary_bank', required: false, input: 'text' },
  ],
  other: [{ key: 'description', required: true, input: 'textarea' }],
}

// ─── Form value ───────────────────────────────────────────────────────────────

export interface DestinationFormValue {
  destinationKind: DestinationKind
  displayLabel: string
  isPrimary: boolean
  details: Record<string, unknown>
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

export function defaultDetailsForKind(kind: DestinationKind, defaultPayeeName = ''): Record<string, unknown> {
  const details: Record<string, unknown> = {}
  for (const field of DESTINATION_FIELDS[kind] ?? []) {
    if (field.input === 'provider') details[field.key] = MOBILE_MONEY_PROVIDERS[0]
    else details[field.key] = field.payeeName ? defaultPayeeName : ''
  }
  return details
}

export function defaultDestinationForm(defaultPayeeName = ''): DestinationFormValue {
  return {
    destinationKind: 'bank_transfer',
    displayLabel: '',
    isPrimary: false,
    details: defaultDetailsForKind('bank_transfer', defaultPayeeName),
  }
}

/** What the backend would refuse as missing: 'display_label' and the kind's required detail keys. */
export function missingDestinationFields(value: DestinationFormValue): string[] {
  const missing: string[] = []
  if (!value.displayLabel.trim()) missing.push('display_label')
  for (const field of DESTINATION_FIELDS[value.destinationKind] ?? []) {
    const v = value.details[field.key]
    if (field.required && (typeof v !== 'string' || !v.trim())) missing.push(field.key)
  }
  return missing
}
