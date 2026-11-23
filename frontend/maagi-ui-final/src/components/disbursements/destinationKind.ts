/**
 * Shared constants + types for payment-destination kinds.
 *
 * Field names mirror the backend domain DTOs in
 * `internal/modules/financial/domain/payment_destination.go` and
 * `internal/modules/financial/presentation/dto/payment_destination_dto.go`.
 * If the backend renames a field, keep this file in sync.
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

// ─── Detail shape interfaces (mirror backend) ───────────────────────────────

export interface BankTransferDetails {
  bank_name?: string
  account_number?: string
  account_name?: string
  iban?: string
  swift_code?: string
  routing_number?: string
}

export interface MobileMoneyDetails {
  provider?: string
  phone?: string
  account_name?: string
}

export interface CashPickupDetails {
  pickup_location?: string
  contact_name?: string
  contact_phone?: string
}

export interface CheckToPayeeDetails {
  payable_to?: string
  mailing_address?: string
}

export interface WireSwiftDetails {
  swift_code?: string
  bank_name?: string
  account_number?: string
  account_name?: string
  intermediary_bank?: string
}

export interface OtherDestinationDetails {
  description?: string
}

// ─── Form value ─────────────────────────────────────────────────────────────

export interface DestinationFormValue {
  destinationKind: DestinationKind
  displayLabel: string
  isPrimary: boolean
  details: Record<string, unknown>
}

// ─── Helpers ────────────────────────────────────────────────────────────────

export function defaultDetailsForKind(
  kind: DestinationKind,
  defaultPayeeName = '',
): Record<string, unknown> {
  switch (kind) {
    case 'bank_transfer':
      return {
        bank_name: '',
        account_number: '',
        account_name: defaultPayeeName,
        iban: '',
        swift_code: '',
      }
    case 'mobile_money':
      return { provider: 'wave', phone: '', account_name: defaultPayeeName }
    case 'cash_pickup':
      return { pickup_location: '', contact_name: defaultPayeeName, contact_phone: '' }
    case 'check_to_payee':
      return { payable_to: defaultPayeeName, mailing_address: '' }
    case 'wire_swift':
      return {
        swift_code: '',
        bank_name: '',
        account_number: '',
        account_name: defaultPayeeName,
        intermediary_bank: '',
      }
    case 'other':
      return { description: '' }
    default:
      return {}
  }
}
