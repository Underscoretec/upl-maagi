/**
 * destinationKind.ts
 *
 * Shared constants and types for payment destination kinds.
 * Exported from a separate module (not inside <script setup>) because
 * <script setup> does not allow ES module exports.
 */

import type { DestinationKind } from '@/services/paymentDestinationApi'

export const DESTINATION_KINDS: DestinationKind[] = [
  'bank_account',
  'mobile_money',
  'cash_pickup',
  'check_to_payee',
  'wire_swift',
  'other',
]

export const MOBILE_MONEY_PROVIDERS = ['wave', 'orange', 'mtn', 'moov', 'other'] as const

// ─── Detail shape interfaces ──────────────────────────────────────────────────

export interface BankAccountDetails {
  bank_name?: string
  account_holder?: string
  account_number?: string
  swift?: string
  iban?: string
}

export interface MobileMoneyDetails {
  provider?: string
  phone_number?: string
  registered_name?: string
}

export interface CashPickupDetails {
  location?: string
  contact_name?: string
}

export interface CheckToPayeeDetails {
  payee_name_on_check?: string
}

export interface WireSwiftDetails {
  intermediary_bank?: string
  charges_party?: 'OUR' | 'BEN' | 'SHA'
}

export interface OtherDetails {
  free_form?: string
}

// ─── Form value ───────────────────────────────────────────────────────────────

export interface DestinationFormValue {
  destinationKind: DestinationKind
  displayLabel: string
  isPrimary: boolean
  details: Record<string, unknown>
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

export function defaultDetailsForKind(
  kind: DestinationKind,
  defaultPayeeName = '',
): Record<string, unknown> {
  switch (kind) {
    case 'bank_account':
    case 'bank_transfer':
      return { bank_name: '', account_holder: '', account_number: '', swift: '', iban: '' }
    case 'mobile_money':
      return { provider: 'wave', phone_number: '', registered_name: '' }
    case 'cash_pickup':
      return { location: '', contact_name: '' }
    case 'check_to_payee':
      return { payee_name_on_check: defaultPayeeName }
    case 'wire_swift':
      return { intermediary_bank: '', charges_party: 'SHA' }
    case 'other':
      return { free_form: '' }
    default:
      return {}
  }
}
