/**
 * Owner API shapes, snake_case as the backend sends them.
 *
 * From the Go DTO (internal/modules/owner/application/services/owner_dto.go,
 * OwnerResponse); only the fields the app uses. The list endpoint returns
 * identity numbers masked, and this app never reads them from the list.
 */

import type { FilterStatus, PropertyType } from '@/features/properties/types'
import type { Paginated } from '@/lib/api'

/**
 * Every category an owner may have (shared/domain/party_category.go, OwnerCategories): the
 * party categories, succession, and the ones kept so that no stored owner breaks (trust,
 * partnership, joint tenancy). New owners choose from what the agency's country offers
 * (UI schema `owner_category`, see useOwnerCategories); anything else is a 400.
 */
export const OWNER_TYPES = [
  'individual',
  'individual_enterprise',
  'company',
  'nonprofit',
  'public_body',
  'other_organization',
  'succession',
  'joint_tenancy',
  'trust',
  'partnership',
] as const
export type OwnerType = (typeof OWNER_TYPES)[number]

/** Offered to new owners when the country's `owner_category` schema lists none. */
export const OFFERED_OWNER_TYPES: readonly OwnerType[] = [
  'individual',
  'individual_enterprise',
  'company',
  'nonprofit',
  'public_body',
  'other_organization',
]

/** A natural person (first and last name): a private individual or a sole proprietor. */
export const isPersonOwner = (type?: string | null) =>
  !type || type === 'individual' || type === 'individual_enterprise'

/** Acts through a representative the backend requires (manager_name). */
export const needsRepresentative = (type?: string | null) =>
  type === 'joint_tenancy' || type === 'succession'

/** Values accepted by POST /owners; the list hides `deleted`. */
export const OWNER_STATUSES = ['active', 'inactive', 'pending'] as const
export type OwnerStatus = (typeof OWNER_STATUSES)[number]

export interface ApiOwner {
  id: string
  created_at: string
  updated_at?: string
  first_name: string
  last_name: string
  company_name?: string
  manager_name?: string
  email: string
  phone: string
  secondary_phone?: string
  owner_type: OwnerType | string
  /** Human-readable id, e.g. P-EHND6. */
  owner_code?: string | null
  status: OwnerStatus | string
  verification_status: string
  id_verification_status: string
  properties_count: number
  address?: OwnerAddress | null
  /** Title code (mr, mrs, miss, dr, me, pr); null or absent when none. */
  salutation?: string | null
  manager_salutation?: string | null
  display_name?: string
  legal_form?: string
  /** The country's postal address: its fields (kind, line1, locality…) and the line it prints as. */
  postal_address?: { fields?: Record<string, string> | null; line?: string } | null
  /** The owner's main contact (a representative), when one is set. */
  primary_contact?: OwnerPrimaryContact | null
  /** The kinds of the owner's active engagements (rental, tax, sales); absent or empty: none. */
  engagement_types?: string[] | null
  /** complete, incomplete or missing. */
  tax_profile_state?: string | null
  has_payout_account?: boolean | null
}

/** GET /owners: each owner's main contact (ownerDomain.PrimaryContact). */
export interface OwnerPrimaryContact {
  salutation?: string | null
  full_name: string
  phone?: string | null
  role?: string | null
}

/** The backend stores street, city, postal code and country (it ignores region). */
export interface OwnerAddress {
  street: string
  city: string
  postal_code: string
  country: string
}

/** GET /owners filters the list screen uses (the handler also takes verification filters). */
export interface OwnerListFilters {
  page: number
  status?: OwnerStatus
  /** Only owners of this type (sent as `categories`). */
  ownerType?: OwnerType
  search?: string
  /** Has a main contact or not. */
  contact?: OwnerContactFilter
  /** Has a representative of this name. */
  contactName?: string
  properties?: OwnerPropertiesFilter
  engagement?: OwnerEngagementFilter
  payoutAccount?: OwnerPayoutFilter
  /** Identity documents on file. */
  documents?: OwnerDocumentsFilter
  sort?: OwnerSort
}

/** The values GET /owners takes for each filter (owner_directory.go). */
export const OWNER_CONTACT_FILTERS = ['assigned', 'missing'] as const
export const OWNER_PROPERTIES_FILTERS = ['with', 'without'] as const
/** Tax engagements come with the tax work: their filter value is not offered yet. */
export const OWNER_ENGAGEMENT_FILTERS = ['rental', 'sales', 'none'] as const
export const OWNER_PAYOUT_FILTERS = ['configured', 'missing'] as const
export const OWNER_DOCUMENTS_FILTERS = ['complete', 'incomplete'] as const
export type OwnerContactFilter = (typeof OWNER_CONTACT_FILTERS)[number]
export type OwnerPropertiesFilter = (typeof OWNER_PROPERTIES_FILTERS)[number]
export type OwnerEngagementFilter = (typeof OWNER_ENGAGEMENT_FILTERS)[number]
export type OwnerPayoutFilter = (typeof OWNER_PAYOUT_FILTERS)[number]
export type OwnerDocumentsFilter = (typeof OWNER_DOCUMENTS_FILTERS)[number]

/** The list's orders: the backend's sort_by and sort_order. Newest first is its default. */
export const OWNER_SORTS = {
  newest: { sortBy: 'created_at', sortOrder: 'desc' },
  oldest: { sortBy: 'created_at', sortOrder: 'asc' },
  name: { sortBy: 'name', sortOrder: 'asc' },
  type: { sortBy: 'owner_type', sortOrder: 'asc' },
  status: { sortBy: 'status', sortOrder: 'asc' },
} as const
export type OwnerSort = keyof typeof OWNER_SORTS
export const DEFAULT_OWNER_SORT: OwnerSort = 'newest'

/**
 * POST /owners body (CreateOwnerRequest in owner_dto.go). The handler binds
 * with gin, which ignores the DTO's `validate` tags: the backend does not check
 * the email format, and a missing status would replace the default "active"
 * with an empty one. The form validates and always sends a status.
 */
export interface CreateOwnerPayload {
  owner_type: OwnerType
  status: OwnerStatus
  email: string
  first_name?: string
  last_name?: string
  /** Company, trust, partnership or joint tenancy name. */
  company_name?: string
  /** Contact person; required for a joint tenancy (its representative). */
  manager_name?: string
  /** A person's title (mr, mrs…), shown on documents. */
  salutation?: string
  /** An organisation's or estate's short name for lists; blank = its legal name. */
  display_name?: string
  /** An organisation's legal form, from the country (business_registration.legal_form). */
  legal_form?: string
  /** The representative's title and capacity (gerant, president… from representative_capacity). */
  manager_salutation?: string
  manager_capacity?: string
  /** The country's postal address parts (kind, line1, locality…). */
  postal_address?: { fields?: Record<string, string>; line?: string }
  phone?: string
  secondary_phone?: string
  address?: OwnerAddress
  /** Encrypted at rest by the backend. */
  national_id?: string
  passport_number?: string
  tax_id?: string
  /** Email the owner an invitation to the owner portal. */
  send_invitation: boolean
}

/**
 * PUT /owners/{id} body (UpdateOwnerRequest in owner_dto.go): every field is
 * optional and only the ones sent change. It cannot change the owner type or
 * the identity documents. Status: only active and inactive are applied.
 */
/**
 * PUT /owners/{id} (UpdateOwnerRequest): every field is optional; one left out
 * is kept, an empty string clears it. Identity numbers cannot be changed here.
 */
export interface UpdateOwnerPayload {
  owner_type?: OwnerType | string
  email?: string
  first_name?: string
  last_name?: string
  company_name?: string
  manager_name?: string
  salutation?: string
  manager_salutation?: string
  manager_capacity?: string
  display_name?: string
  legal_form?: string
  /** An empty object clears it. */
  postal_address?: { fields?: Record<string, string>; line?: string }
  /** An empty string clears the number. */
  phone?: string
  secondary_phone?: string
  address?: OwnerAddress
  status?: 'active' | 'inactive'
  /** Kept on the owner's tax profile; an empty string removes it. */
  tax_id?: string
}

/* ------------------------------------------------------------------ */
/* Owner details page                                                  */
/* ------------------------------------------------------------------ */

/** Tax block of the owner response (TaxInfoResponse in owner_dto.go). */
export interface OwnerTaxInfo {
  tax_id: string
  tax_type: string
  tax_rate?: number
}

/**
 * GET /owners/{id} and GET /owners/{id}/full (OwnerResponse in owner_dto.go).
 * On /owners/{id} the three identity numbers come back MASKED; on /full they
 * are in clear text (needs elevated permission, and the access is audited).
 * `region` is part of the response address even though create/update ignore it.
 */
export interface ApiOwnerDetail extends Omit<ApiOwner, 'address'> {
  version: number
  /** none | pending | accepted | expired */
  invitation_status: string
  has_linked_user: boolean
  address?: (OwnerAddress & { region?: string }) | null
  tax_info?: OwnerTaxInfo | null
  passport_number?: string
  national_id?: string
  tax_id?: string
  has_identity_docs: boolean
}

/**
 * The lifecycle actions of PATCH /owners/{id} (needs owners:approve).
 * Anything else is a 400 from the backend.
 */
export const OWNER_ACTIONS = ['verify', 'reject', 'verify_identity', 'reject_identity'] as const
export type OwnerAction = (typeof OWNER_ACTIONS)[number]

/** GET /owners/{id}/analytics (OwnerAnalytics in owner/domain/portal_repository.go). */
export interface OwnerMonthlyPoint {
  /** "2025-01" */
  month: string
  value: number
}
export interface OwnerAnalytics {
  revenue_trend: OwnerMonthlyPoint[] | null
  occupancy_trend: OwnerMonthlyPoint[] | null
  total_properties: number
  total_units: number
  occupied_units: number
  available_units: number
  /** Percent, 0-100 (to confirm against real data). */
  occupancy_rate: number
  /** The backend sends it as a float; format it with src/lib/format.ts. */
  monthly_revenue: number
  collection_rate: number
  active_properties: number
  total_value: number
  for_rent_count: number
  for_sale_count: number
  /** ISO 4217, e.g. XOF. */
  currency: string
}

/* Properties tab ---------------------------------------------------- */

/**
 * Listing types (ListingType in property/domain/listing.go). The Properties tab
 * rows are the same Property JSON as GET /properties (ApiProperty).
 */
export const OWNER_LISTING_TYPES = ['sale', 'rental'] as const
export type OwnerListingType = (typeof OWNER_LISTING_TYPES)[number]

/**
 * What the Properties tab asks the SERVER to filter by (nothing is filtered in
 * the browser). Status and type reuse the properties feature's values.
 */
export interface OwnerPropertyFilters {
  page: number
  status?: FilterStatus
  propertyType?: PropertyType
  listingType?: OwnerListingType
}

/** GET /owners/{id}/properties/stats: a free-form map in the backend (GetPropertyOwnerStats). */
export interface OwnerPropertyStats {
  owner_id: string
  total_properties: number
  active_properties: number
  occupied_properties: number
  total_units: number
  rented_units: number
  available_units: number
  occupancy_rate: number
  for_sale_count: number
  for_rent_count: number
  total_value: number
  monthly_revenue: number
  currency: string
}

/* Bank accounts tab ------------------------------------------------- */

/**
 * GET /owners/{id}/bank-accounts: numbers masked, only the last digits
 * (OwnerFinancialAccountResponse in sensitive_data_dto.go).
 */
export interface OwnerBankAccountMasked {
  id: string
  owner_id: string
  account_name: string
  account_type: string
  bank_name?: string
  account_number_last4?: string
  iban_last4?: string
  swift_code_partial?: string
  routing_number_last4?: string
  is_primary: boolean
  is_active: boolean
  currency: string
  notes?: string
  is_encrypted: boolean
  created_at: string
  updated_at: string
}

/** GET /owners/{id}/bank-accounts/full: clear-text numbers (FullBankAccountResponse). */
export interface OwnerBankAccountFull {
  id: string
  owner_id: string
  bank_name: string
  bank_code?: string
  account_number: string
  account_holder_name: string
  account_type: string
  iban?: string
  swift_code?: string
  routing_number?: string
  is_active: boolean
  is_primary: boolean
  is_verified: boolean
  currency: string
  notes?: string
  created_at: string
  updated_at: string
}

/** POST /owners/{id}/bank-accounts body (CreateBankAccountRequest). */
export interface CreateOwnerBankAccountPayload {
  account_holder_name: string
  bank_name: string
  account_number: string
  bank_code?: string
  iban?: string
  swift?: string
  account_type?: string
  currency?: string
  is_primary: boolean
  notes?: string
}

/**
 * PATCH /owners/{id}/bank-accounts/{account_id} body (UpdateBankAccountRequest).
 * Only the keys sent change. NOTE the swift key: the Go DTO reads `swift`,
 * while the published spec says `swift_code`; the code wins (§7 of the guide).
 */
export type UpdateOwnerBankAccountPayload = Partial<
  Omit<CreateOwnerBankAccountPayload, 'is_primary'> & { is_primary: boolean }
>

/** What create and update return (BankAccountResponse). */
export interface OwnerBankAccount {
  id: string
  owner_id: string
  bank_name: string
  bank_code?: string
  account_number: string
  account_holder_name: string
  account_type: string
  iban?: string
  swift?: string
  is_active: boolean
  is_primary: boolean
  is_verified: boolean
  currency: string
  notes?: string
  created_at: string
  updated_at: string
}

/**
 * An owner's bank account is also a "payment destination" (the financial
 * module's party accounts, holder_type owner): the same id works on
 * /payment-destinations/{id}. These are what the bank card reads from there.
 */

/** One item of GET /payment-destinations?payee_type=owner&payee_id= (PartyAccountResponse). */
export interface OwnerPaymentDestination {
  id: string
  payee_type: string
  payee_id: string
  active: boolean
  verified: boolean
  verified_at?: string
  verification_method?: string
  /** When the account number, IBAN… changed after creation. */
  number_changed_at?: string
}

/** GET /payment-destinations/{id}/details: the numbers in clear (financial:update, audit-logged). */
export interface BankAccountDetails {
  id: string
  details: Record<string, unknown>
}

/** The actions an account's history records (PartyAccountChangeResponse.action). */
export const BANK_HISTORY_ACTIONS = ['created', 'updated', 'verified', 'removed', 'viewed'] as const

/** One entry of GET /payment-destinations/{id}/history, newest first. Numbers are masked by the server. */
export interface BankAccountHistoryEntry {
  id: string
  action: string
  changed_by?: string
  changed_by_name?: string
  changed_at: string
  changes: Record<string, { from: unknown; to: unknown }>
}

/** One bank of GET /banks (BankCatalogEntry): the agency's country only. */
export interface BankCatalogEntry {
  id: string
  country: string
  short_name: string
  full_name: string
  swift_code?: string
  active: boolean
}

/* Documents tab ----------------------------------------------------- */

/** The `document_type` values of the spec (Owner Documents). */
export const OWNER_DOCUMENT_TYPES = [
  'identity_card',
  'passport',
  'title_deed',
  'land_certificate',
  'tax_document',
  'contract',
  'invoice',
  'receipt',
  'bank_statement',
  'proof_of_address',
  'other',
] as const
export type OwnerDocumentType = (typeof OWNER_DOCUMENT_TYPES)[number]

/** One row of GET /owners/{id}/documents. */
export interface OwnerDocument {
  id: string
  document_type: string
  title: string
  file_name: string
  file_size: number
  mime_type: string
  /** Where the row comes from (the list also merges lease and payment documents). */
  source: string
  created_at: string
}

/** The 201 body of POST /owners/{id}/documents. */
export interface UploadedOwnerDocument {
  id: string
  file_name: string
  document_type: string
  title: string
  file_size: number
  mime_type: string
  storage_url: string
  owner_id: string
}

export interface OwnerDocumentFilters {
  page: number
  documentType?: OwnerDocumentType
}

/* Statements (shared /statements endpoint) -------------------------- */

/**
 * Lifecycle of an owner statement (owner/domain/financial.go). The older
 * issued/viewed/paid/disputed/cancelled values may still appear on old rows.
 */
export const OWNER_STATEMENT_STATUSES = [
  'draft',
  'pending_review',
  'finalized',
  'sent',
  'discarded',
  'reopened',
  'superseded',
] as const
export type OwnerStatementStatus = (typeof OWNER_STATEMENT_STATUSES)[number]

/** Money as the backend sends it: minor units plus ISO currency. */
export interface OwnerStatementMoney {
  amount: number
  currency: string
}

/** One statement of GET /owners/{id}/statements[/{statement_id}] (Go OwnerStatement). */
export interface OwnerStatement {
  id: string
  statement_number: string
  statement_type?: string
  owner_id: string
  owner_name?: string
  /** Absent or zero-dated when unknown. */
  period?: { start_date?: string | null; end_date?: string | null } | null
  /** One of OWNER_STATEMENT_STATUSES (kept a string: show unknown values as they are). */
  status: string
  revision_number?: number
  net_amount?: OwnerStatementMoney | null
  amount_due?: OwnerStatementMoney | null
  issued_date?: string | null
  sent_date?: string | null
}

/** The `data` of GET /owners/{id}/statements (not the app's usual items/page_size shape). */
export interface OwnerStatementsPage {
  statements: OwnerStatement[] | null
  total: number
  page?: number
  limit?: number
  total_pages?: number
}

/* Expenses tab (GET/POST/PATCH /expenses, bearer = this owner) ------- */

/**
 * ExpenseStatus (financial/domain/expense_status.go). The API docs list
 * `submitted` and `void`, but the backend stores, filters and returns
 * `pending_approval` and `voided`; the code is the truth (the ACTION is still `void`).
 */
export const EXPENSE_STATUSES = [
  'draft',
  'pending_approval',
  'approved',
  'rejected',
  'paid',
  'voided',
] as const
export type ExpenseStatus = (typeof EXPENSE_STATUSES)[number]

/** ExpenseBearerType (financial/domain/expense_bearer.go). */
export const EXPENSE_BEARER_TYPES = ['owner', 'renter', 'agency', 'passthrough'] as const
export type ExpenseBearerType = (typeof EXPENSE_BEARER_TYPES)[number]

/** ExpenseCategory (financial/domain/expense_category.go): a closed list, no endpoint serves it. */
export const EXPENSE_CATEGORIES = [
  'maintenance',
  'repair',
  'insurance',
  'utilities',
  'hoa_fees',
  'property_tax',
  'land_tax',
  'cleaning',
  'security',
  'gardening',
  'office_rent',
  'software_subscription',
  'marketing',
  'professional_legal',
  'professional_accounting',
  'bank_fees',
  'office_supplies',
  'travel',
  'damage',
  'late_penalty',
  'other',
] as const
export type ExpenseCategory = (typeof EXPENSE_CATEGORIES)[number]

/** PATCH /expenses/{id} actions. */
export const EXPENSE_ACTIONS = ['submit', 'approve', 'reject', 'mark-paid', 'void'] as const
export type ExpenseAction = (typeof EXPENSE_ACTIONS)[number]

/** MoneyResponseDTO: `amount` in minor units (what lib/format's Money expects). */
export interface ExpenseMoney {
  amount: number
  amount_major: number
  currency: string
}

/** The fields of ExpenseResponse (presentation/dto/expense_dto.go) the app reads. */
export interface ApiExpense {
  id: string
  category: string
  subcategory?: string
  description: string
  reference?: string
  amount: ExpenseMoney
  tax_amount?: ExpenseMoney | null
  total_amount: ExpenseMoney
  bearer_type: ExpenseBearerType | string
  bearer_id?: string | null
  property_id?: string | null
  vendor_id?: string | null
  vendor_name?: string
  /** owner_cost, paid_on_owner_behalf, agency_cost ... (the "Owner cost" of the row subtitle). */
  purpose: string
  /** owner_funds | agency_advance | agency_loan (the "Owner's funds" of the row subtitle). */
  funded_by?: string
  status: ExpenseStatus | string
  /** YYYY-MM-DD */
  incurred_date: string
  due_date?: string | null
  paid_date?: string | null
  rejection_note?: string
  approved_at?: string | null
  rejected_at?: string | null
  source_type?: string
  unit_id?: string | null
  lease_id?: string | null
  cost_type?: string
  channel?: string
  channel_detail?: string
  payment_reference?: string
  recipient_name?: string
  receipts: string[] | null
  created_at: string
  updated_at: string
  version: number
}

/** What the Expenses tab asks the SERVER to filter by (never filtered in the browser). */
export interface OwnerExpenseFilters {
  page: number
  /** Rows per page, 1 to 100 (the backend falls back to 20 outside that). */
  pageSize?: number
  status?: ExpenseStatus
  category?: ExpenseCategory
  /** Sent as `bearer_type`; the owner scope (`bearer_id`) always stays. Unset = owner. */
  bearerType?: ExpenseBearerType
  /** YYYY-MM-DD, on the incurred date. */
  incurredFrom?: string
  incurredTo?: string
  search?: string
}

/** The page plus the sum of every matching expense (`amount_total`, minor units). */
export interface OwnerExpensesPage extends Paginated<ApiExpense> {
  amountTotal: number | null
  currency: string | null
}

/** The four figures above the table (GET /expenses/statistics: agency-wide, see getExpenseFigures). */
export interface OwnerExpenseFigures {
  total: number
  pendingApproval: number
  /** Minor units of the expenses pending approval; null when the backend sent none. */
  pendingAmount: { amount: number; currency: string } | null
  drafts: number
}

/** POST /expenses for this owner: the bearer is set by createOwnerExpense, not by the caller. */
export interface CreateOwnerExpensePayload {
  category: ExpenseCategory
  description: string
  /** Major units (e.g. 1200.5), as the backend's MoneyDTO takes them. */
  amount: number
  /** ISO 4217. */
  currency: string
  /** YYYY-MM-DD */
  incurredDate: string
  subcategory?: string
  reference?: string
  propertyId?: string
  vendorId?: string
  dueDate?: string
}

/** A state change of one expense (PATCH /expenses/{id} with an `action`). */
export type ExpenseActionInput =
  | { action: 'submit' | 'approve' }
  | { action: 'reject' | 'void'; reason: string }
  | { action: 'mark-paid'; paidAt: string }

/**
 * PATCH /expenses/{id} without an action, DRAFT expenses only. The category,
 * the bearer and the incurred date cannot be changed (the backend has no field
 * for them); `amount` and `currency` go together.
 */
export interface UpdateOwnerExpensePayload {
  description?: string
  reference?: string
  /** Major units, with `currency`. */
  amount?: number
  currency?: string
}

/* Advances tab (GET/POST /owners/advances, /owners/{id}/advances) ----- */

/** OwnerAdvanceStatus (financial/domain/owner_advance.go). */
export const ADVANCE_STATUSES = [
  'requested',
  'approved',
  'rejected',
  'disbursed',
  'partially_recouped',
  'fully_recouped',
  'written_off',
] as const
export type AdvanceStatus = (typeof ADVANCE_STATUSES)[number]

/**
 * Shortest reason for a new advance. The server refuses a shorter one (400
 * VALIDATION_ERROR on `Reason`, seen 2026-12-30). 5 was asked for: lower it here,
 * and in the texts, once the backend does.
 */
export const ADVANCE_REASON_MIN = 20

/** RecoupmentMode: how rent receipts pay the advance back. */
export const ADVANCE_RECOUPMENT_MODES = ['full', 'percentage', 'fixed_amount'] as const
export type AdvanceRecoupmentMode = (typeof ADVANCE_RECOUPMENT_MODES)[number]

/** AdvanceFundingSource: whose money is paid out. Trust is off unless the agency allows it. */
export const ADVANCE_FUNDING_SOURCES = ['agency_funds', 'trust'] as const
export type AdvanceFundingSource = (typeof ADVANCE_FUNDING_SOURCES)[number]

/** The decisions PATCH /owners/{id}/advances/{advance_id} takes (`action`). */
export const ADVANCE_ACTIONS = ['approve', 'reject', 'write-off'] as const
export type AdvanceAction = (typeof ADVANCE_ACTIONS)[number]

/** ownerAdvanceResponse (owner_advance_handler.go). Money: `amount` in minor units. */
export interface ApiAdvance {
  id: string
  tenant_id: string
  owner_id: string
  /** Empty when the owner has no account yet. */
  owner_name?: string
  /** The owner's title code; none for a company. */
  owner_salutation?: string
  property_id?: string
  principal_amount: ExpenseMoney
  fee_amount?: ExpenseMoney
  outstanding_amount: ExpenseMoney
  currency: string
  status: AdvanceStatus | string
  requested_at: string
  approved_at?: string
  disbursed_at?: string
  fully_recouped_at?: string
  recoupment_mode: AdvanceRecoupmentMode | string
  recoupment_rate?: number
  recoupment_fixed?: ExpenseMoney
  reason: string
  notes?: string
  kind: string
  funding_source: AdvanceFundingSource | string
  /** YYYY-MM; empty = next settlement. */
  recovery_start?: string
  agreement_note?: string
  /**
   * `tax_payment`: the agency covers what a tax payment lacks. Approving it only
   * commits the funds; it is paid when that tax payment is sent.
   */
  source?: 'tax_payment' | string
  tax_payment_id?: string
}

/** The agency-wide list (GET /owners/advances): the filters the API has. */
export interface AgencyAdvanceFilters {
  page: number
  /** Rows per page, 1 to 100. */
  pageSize?: number
  status?: AdvanceStatus
  ownerId?: string
  /** Text about the owner. Not in the API docs yet: see OWNER_ADVANCES_BACKEND_REQUESTS.md. */
  search?: string
}

/**
 * GET /owners/advances/aging: what is still to recover, by age. The spec calls
 * the sum `total`; the old app reads it as `total_outstanding`. Both are taken.
 */
export interface AdvanceAging {
  bucket_0_30?: { amount: number; currency: string }
  bucket_31_60?: { amount: number; currency: string }
  bucket_61_90?: { amount: number; currency: string }
  bucket_90_plus?: { amount: number; currency: string }
  total?: { amount: number; currency: string }
  total_outstanding?: { amount: number; currency: string }
}

export interface OwnerAdvanceFilters {
  page: number
  /** Rows per page, 1 to 100. */
  pageSize?: number
  status?: AdvanceStatus
}

/** POST /owners/{id}/advances as the form builds it: money in MAJOR units. */
export interface CreateOwnerAdvancePayload {
  amount: number
  currency: string
  fee?: number
  recoupmentMode: AdvanceRecoupmentMode
  /** 1 to 100, for `percentage`. */
  recoupmentRate?: number
  /** Major units, for `fixed_amount`. */
  recoupmentFixed?: number
  reason: string
  notes?: string
  propertyId?: string
  fundingSource?: AdvanceFundingSource
  /** YYYY-MM */
  recoveryStart?: string
  agreementNote?: string
}

export type AdvanceActionInput =
  { action: 'approve' } | { action: 'reject' | 'write-off'; reason: string }

/** GET …/advances/funds-check: how a request splits between the owner's reserve and an advance. */
export interface AdvanceFundsCheck {
  requested: ExpenseMoney
  reserve: ExpenseMoney
  from_reserve: ExpenseMoney
  to_advance: ExpenseMoney
}

/** One recovery taken from the owner's rent. `remaining_after` is not in the spec: shown only when sent. */
export interface AdvanceRecoupment {
  id: string
  advance_id: string
  amount: ExpenseMoney
  remaining_after?: ExpenseMoney
  recouped_at: string
}

/* Disbursements tab (owner funds, /disbursements, /owner-recovery-plans) */

/** DisbursementStatus (financial/domain/disbursement.go). `confirmed` is "Paid". */
export const DISBURSEMENT_STATUSES = [
  'draft',
  'pending_signature',
  'deposited',
  'confirmed',
  'cancelled',
  'failed',
] as const
export type DisbursementStatus = (typeof DISBURSEMENT_STATUSES)[number]

/** DisbursementMethod. */
export const DISBURSEMENT_METHODS = [
  'bank_transfer',
  'mobile_money',
  'cash',
  'check',
  'wire_swift',
  'other',
] as const

/**
 * GET /accounts/owners/funds/{owner_id} → `summary` (OwnerFundsSummary).
 * Every amount is an integer in minor units of `currency`.
 */
export interface OwnerFundsSummary {
  owner_id: string
  currency: string
  has_primary_bank: boolean
  balance: number
  /** Disbursements created, not yet sent. */
  in_progress: number
  /** Renter payments waiting to clear (not in the balance). */
  not_cleared: number
  /** Owed under an approved recovery plan, instalments not yet due. */
  deferred: number
  tax_reserved: number
  /** balance + deferred − in_progress − tax_reserved. Negative when the owner owes the agency. */
  available: number
  /** ready, in_progress, waiting_clearance, owes_agency or nothing_to_pay. */
  status: string
}
export interface OwnerFundsSheet {
  as_of: string
  summary: OwnerFundsSummary
}

/** DisbursementResponse, the fields the tab reads. */
export interface ApiDisbursement {
  id: string
  payee_type: string
  payee_id: string
  amount: ExpenseMoney
  method: string
  status: DisbursementStatus | string
  created_at: string
  confirmed_at?: string
  deposit_reference?: string
  confirmation_reference?: string
  reference?: string
  /** On list reads: where the money comes from and the advance paid with it (minor units). */
  funding?: { source: string; advance: number; advance_status?: string } | null
}

/* Payout detail (GET /disbursements/{id}) -------------------------- */

/** A ledger leg the payout (and its partial payments) posted. Amount in minor units. */
export interface DisbursementLedgerEntry {
  account_type: string
  entry_type: string
  category: string
  agency_bucket?: string
  amount: number
  currency: string
  occurred_at: string
}

/** The owner's statement whose period holds the day the money left. */
export interface DisbursementOwnerStatement {
  id: string
  statement_number: string
  period_start?: string | null
  period_end?: string | null
  status: string
}

/** One payout as GET /disbursements/{id} returns it (DisbursementResponse). */
export interface ApiDisbursementDetail extends ApiDisbursement {
  /** Only `label`, `kind`, `currency`, `number_tail` are read: never a full number. */
  destination_snapshot?: Record<string, unknown> | null
  signature_requested_at?: string
  deposited_at?: string
  validated_at?: string
  cancelled_at?: string
  cancellation_reason?: string
  failed_at?: string
  failure_reason?: string
  notes?: string
  funding?: {
    source: string
    advance: number
    advance_status?: string
    batch_reference?: string
  } | null
  ledger_entries?: DisbursementLedgerEntry[] | null
  owner_statement?: DisbursementOwnerStatement | null
}

/** The transitions of PATCH /disbursements/{id}. */
export const DISBURSEMENT_ACTIONS = [
  'request_signature',
  'mark_deposited',
  'confirm',
  'cancel',
  'fail',
] as const
export type DisbursementAction = (typeof DISBURSEMENT_ACTIONS)[number]

/** What each action needs: a bank reference (deposit, confirm) or a reason (cancel, fail). */
export type DisbursementActionInput =
  | { action: 'request_signature' }
  | { action: 'mark_deposited' | 'confirm'; reference: string }
  | { action: 'cancel' | 'fail'; reason: string }

/** One payment of GET /disbursements/{id}/payments. */
export interface DisbursementPayment {
  id: string
  disbursement_id: string
  amount: ExpenseMoney
  channel: string
  channel_detail?: string
  recipient_type: string
  recipient_name?: string
  paid_at: string
  reference?: string
  created_at: string
}

export interface DisbursementPayments {
  payments: DisbursementPayment[]
  paid: ExpenseMoney
  remaining: ExpenseMoney
}

/** How a partial payment was made (POST /disbursements/{id}/payments `channel`). */
export const PAYMENT_CHANNELS = ['bank_transfer', 'mobile_money', 'cash', 'check', 'other'] as const

/** POST /disbursements/{id}/payments, amount in MAJOR units (the API converts). */
export interface CreateDisbursementPaymentPayload {
  amount: number
  currency: string
  channel: (typeof PAYMENT_CHANNELS)[number]
  paidAt?: string
  reference?: string
}

/** PATCH /owner-recovery-plans/{id}. */
export const RECOVERY_PLAN_ACTIONS = ['approve', 'reject', 'cancel'] as const
export type RecoveryPlanAction = (typeof RECOVERY_PLAN_ACTIONS)[number]

export interface OwnerDisbursementFilters {
  page: number
  pageSize?: number
  status?: DisbursementStatus
}

/** GET /disbursements/cleared-funds?owner_id= (needs agency_financials:view). */
export interface OwnerClearedFunds {
  available: ExpenseMoney
  collected: ExpenseMoney
  paid_out: ExpenseMoney
}

/** RecoveryPlan (owner_recovery_plan_service.go). Amounts in minor units. */
export const RECOVERY_PLAN_STATUSES = [
  'requested',
  'approved',
  'completed',
  'rejected',
  'cancelled',
] as const
export interface ApiRecoveryPlan {
  id: string
  owner_id: string
  currency: string
  total: number
  /** Owed when the plan was set up. */
  debt: number
  agreement_ref: string
  notes: string
  status: (typeof RECOVERY_PLAN_STATUSES)[number] | string
  created_at: string
  due_so_far: number
  remaining: number
  instalments_due: number
  instalments_total: number
  next_due_on?: string
  instalments: { seq: number; due_on: string; amount: number; due: boolean }[]
}

/** POST /owner-recovery-plans as the form builds it: amounts in MAJOR units. */
export interface CreateRecoveryPlanPayload {
  agreementRef?: string
  notes?: string
  instalments: { dueOn: string; amount: number }[]
  /** For the minor-unit conversion. */
  currency: string
}

/**
 * POST /owners → the new owner, plus the outcome of the portal invitation when
 * `send_invitation` was set: `pending` (sent) or `failed` (not sent; never
 * stored, the owner stays `none` and can be invited again). `invitation_error`
 * is the backend's English reason: for logs only, never shown.
 */
export type CreatedOwner = ApiOwner & {
  invitation_status?: string
  invitation_error?: string
}

/** What the screens say about the invitation after creating an owner. */
export type InvitationOutcome = 'sent' | 'failed'

export function invitationOutcome(owner: CreatedOwner): InvitationOutcome | null {
  if (owner.invitation_status === 'failed') return 'failed'
  if (owner.invitation_status === 'pending') return 'sent'
  return null
}

/* ---------------- succession ---------------- */

export const SUCCESSION_STATUSES = ['pending', 'verified', 'disputed'] as const
export type SuccessionStatus = (typeof SUCCESSION_STATUSES)[number]
export type SuccessionAction = 'verify' | 'dispute' | 'reopen'

/** An estate's succession case (owner type succession). */
export interface OwnerSuccessionCase {
  id: string
  owner_id: string
  deceased_salutation?: string
  deceased_name?: string
  /** RFC 3339; the day is what counts. */
  death_date?: string | null
  reported_on: string
  status: SuccessionStatus | string
  heir_count?: number | null
  notes?: string
  status_changed_at?: string | null
}

export interface OwnerSuccessionView {
  case: OwnerSuccessionCase | null
  payout_held: boolean
  /** succession_not_verified or representative_not_verified. */
  payout_hold_reason?: string
}

/** PUT /owners/{id}/succession: the details to set (dates as YYYY-MM-DD). */
export interface SuccessionDetailsPayload {
  deceased_salutation?: string
  deceased_name?: string
  death_date?: string
  reported_on?: string
  heir_count?: number
  notes?: string
}

/* ---------------- representatives ---------------- */

/** The people who act for an owner. A person (individual, sole proprietor) has no legal representative. */
export const OWNER_REPRESENTATIVE_ROLES = [
  'legal_representative',
  'authorized_signatory',
  'contact',
  'payee',
] as const
export type OwnerRepresentativeRole = (typeof OWNER_REPRESENTATIVE_ROLES)[number]

export interface OwnerRepresentative {
  id: string
  role: OwnerRepresentativeRole | string
  salutation?: string | null
  /** In which capacity the person acts: a code of the country's list (e.g. gerant). */
  capacity?: string | null
  full_name: string
  phone?: string | null
  email?: string | null
  is_primary?: boolean
  effective_from?: string | null
  effective_to?: string | null
  /** unverified, verified or rejected. */
  verification_status?: string
}

/** POST, and PATCH (where an empty string clears a field). Dates as YYYY-MM-DD. */
export interface OwnerRepresentativePayload {
  role?: string
  salutation?: string
  capacity?: string
  full_name?: string
  phone?: string
  email?: string
  is_primary?: boolean
  effective_from?: string
  effective_to?: string
}

/* ------------------------------------------------------------------ */
/* Owner groups (owner_group.go)                                       */
/* ------------------------------------------------------------------ */

export const OWNER_GROUP_TYPES = ['manual', 'rule_based', 'hybrid'] as const
export type OwnerGroupType = (typeof OWNER_GROUP_TYPES)[number]

export interface OwnerGroupMember {
  id: string
  owner_id: string
  membership_type?: string
  added_at?: string
  owner_name?: string
  owner_salutation?: string
  owner_email?: string
  owner_type?: string
}

export interface OwnerGroup {
  id: string
  name: string
  description?: string
  group_type: OwnerGroupType | string
  /** active or archived. */
  status: string
  /** A group the system keeps: it cannot be edited or archived. */
  is_system?: boolean
  member_count?: number
  /** Only on GET /owners/groups/{id}. */
  members?: OwnerGroupMember[] | null
}

export interface OwnerGroupPayload {
  name: string
  description: string
  /** Create only. */
  group_type?: OwnerGroupType
}
