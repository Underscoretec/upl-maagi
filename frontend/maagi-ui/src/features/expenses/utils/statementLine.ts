/**
 * Statement-line attributes for expenses (purpose, funded by, channel, recipient).
 * Pure helpers shared by the record form, detail view and list.
 */
import type {
  ExpenseBearerType,
  ExpenseFundedBy,
  ExpensePurpose,
  ExpenseRecipientType,
  ExpenseStatementLineFields,
} from '../types/expense'

export const OWNER_SHARE_PURPOSES: ExpensePurpose[] = [
  'owner_cost',
  'paid_on_owner_behalf',
  'renter_refund',
  'reserve_held',
  'rent_received_by_owner',
]

export const FUNDED_BY_OPTIONS: ExpenseFundedBy[] = ['owner_funds', 'agency_advance', 'agency_loan']

export const RECIPIENT_TYPES: ExpenseRecipientType[] = ['owner', 'third_party', 'vendor', 'renter']

/** Backend error codes for statement-line validation (localized under expenses.errors.*). */
export const STATEMENT_LINE_ERROR_CODES = [
  'invalid_purpose',
  'purpose_bearer_mismatch',
  'invalid_funded_by',
  'funded_by_not_owner_share',
  'invalid_recipient_type',
  'recipient_type_required',
  'invalid_channel',
  'channel_validation_unavailable',
] as const

/** True when the bearer's share lands on the owner statement (purpose/funded-by apply). */
export function isOwnerShareBearer(bearer: ExpenseBearerType | null | undefined): boolean {
  return bearer === 'owner' || bearer === 'passthrough'
}

/** Purposes a user may pick for a bearer. Empty for agency/renter (default is implied). */
export function purposesForBearer(bearer: ExpenseBearerType | null | undefined): ExpensePurpose[] {
  return isOwnerShareBearer(bearer) ? OWNER_SHARE_PURPOSES : []
}

/** Form state; empty string means "not set". */
export interface StatementLineForm {
  purpose: ExpensePurpose | ''
  funded_by: ExpenseFundedBy | ''
  channel: string
  channel_detail: string
  payment_reference: string
  recipient_type: ExpenseRecipientType | ''
  recipient_name: string
}

export function emptyStatementLineForm(): StatementLineForm {
  return {
    purpose: '',
    funded_by: '',
    channel: '',
    channel_detail: '',
    payment_reference: '',
    recipient_type: '',
    recipient_name: '',
  }
}

/** Builds the flat wire fields, keeping only non-empty values valid for the bearer. */
export function buildStatementLinePayload(
  form: StatementLineForm,
  bearer: ExpenseBearerType | null | undefined
): ExpenseStatementLineFields {
  const out: ExpenseStatementLineFields = {}
  const ownerShare = isOwnerShareBearer(bearer)
  if (ownerShare && form.purpose) out.purpose = form.purpose
  if (ownerShare && form.funded_by) out.funded_by = form.funded_by
  if (form.channel) out.channel = form.channel
  if (form.channel_detail.trim()) out.channel_detail = form.channel_detail.trim()
  if (form.payment_reference.trim()) out.payment_reference = form.payment_reference.trim()
  if (form.recipient_type) {
    out.recipient_type = form.recipient_type
    if (form.recipient_name.trim()) out.recipient_name = form.recipient_name.trim()
  }
  return out
}

/** Extracts the backend machine-readable error code from an axios-like error. */
export function extractErrorCode(err: unknown): string | null {
  const data = (err as { response?: { data?: { error?: unknown } } } | undefined)?.response?.data
  return typeof data?.error === 'string' ? data.error : null
}

/**
 * Localized message for a statement-line validation error, or null when the
 * error is not one of ours (caller falls back to its generic handling).
 */
export function statementLineErrorMessage(
  err: unknown,
  t: (key: string) => string
): string | null {
  const code = extractErrorCode(err)
  if (!code || !(STATEMENT_LINE_ERROR_CODES as readonly string[]).includes(code)) return null
  return t(`expenses.errors.${code}`)
}
