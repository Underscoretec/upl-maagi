import {
  FILTER_STATUSES,
  PROPERTY_TYPES,
  type ApiProperty,
  type FilterStatus,
  type PropertyType,
} from '@/features/properties/types'
import { FALLBACK_CURRENCY } from '@/features/agency/useAgencyCurrency'
import {
  api,
  ApiError,
  isApiError,
  toPaginated,
  type ApiPaginatedData,
  type Paginated,
} from '@/lib/api'
import { neutralizeCsvColumns } from '@/lib/csv'
import { readBlobText } from '@/lib/download'
import { checkImportFile, readImportResult, type ImportResult } from './importFile'

import {
  OWNER_ACTIONS,
  OWNER_SORTS,
  OWNER_DOCUMENT_TYPES,
  ADVANCE_ACTIONS,
  DISBURSEMENT_STATUSES,
  ADVANCE_FUNDING_SOURCES,
  ADVANCE_REASON_MIN,
  ADVANCE_RECOUPMENT_MODES,
  ADVANCE_STATUSES,
  EXPENSE_ACTIONS,
  EXPENSE_BEARER_TYPES,
  EXPENSE_CATEGORIES,
  EXPENSE_STATUSES,
  OWNER_LISTING_TYPES,
  type AdvanceActionInput,
  type AdvanceAging,
  type AgencyAdvanceFilters,
  type ApiDisbursement,
  type ApiDisbursementDetail,
  type CreateDisbursementPaymentPayload,
  type DisbursementActionInput,
  type DisbursementPayments,
  type RecoveryPlanAction,
  type ApiRecoveryPlan,
  type CreateRecoveryPlanPayload,
  type OwnerClearedFunds,
  type OwnerDisbursementFilters,
  type OwnerFundsSheet,
  type AdvanceFundsCheck,
  type AdvanceRecoupment,
  type ApiAdvance,
  type ApiOwner,
  type OwnerGroup,
  type OwnerGroupPayload,
  type OwnerRepresentative,
  type OwnerRepresentativePayload,
  type OwnerSuccessionView,
  type SuccessionAction,
  type SuccessionDetailsPayload,
  type CreateOwnerAdvancePayload,
  type OwnerAdvanceFilters,
  type ApiExpense,
  type ApiOwnerDetail,
  type CreateOwnerBankAccountPayload,
  type CreateOwnerExpensePayload,
  type CreateOwnerPayload,
  type CreatedOwner,
  type ExpenseActionInput,
  type OwnerAction,
  type OwnerAnalytics,
  type OwnerBankAccount,
  type OwnerBankAccountFull,
  type OwnerBankAccountMasked,
  type OwnerPaymentDestination,
  type BankAccountDetails,
  type BankAccountHistoryEntry,
  type BankCatalogEntry,
  type OwnerDocument,
  type OwnerDocumentFilters,
  type OwnerDocumentType,
  type OwnerExpenseFigures,
  type OwnerExpenseFilters,
  type OwnerExpensesPage,
  type OwnerListFilters,
  type OwnerPropertyFilters,
  type UpdateOwnerExpensePayload,
  type OwnerPropertyStats,
  type OwnerStatement,
  type OwnerStatementsPage,
  type UpdateOwnerBankAccountPayload,
  type UpdateOwnerPayload,
  type UploadedOwnerDocument,
} from './types'

/** Rows per page of the owners list. The backend default is 20, its maximum 100. */
export const OWNERS_PAGE_SIZE = 20

export const ownerKeys = {
  all: ['owners'] as const,
  lists: () => [...ownerKeys.all, 'list'] as const,
  list: (filters: OwnerListFilters) => [...ownerKeys.lists(), filters] as const,
  directory: () => [...ownerKeys.all, 'directory'] as const,
  /** GET /owners/stats: the list's summary cards. */
  stats: () => [...ownerKeys.all, 'stats'] as const,
  detail: (id: string) => [...ownerKeys.all, 'detail', id] as const,
  /**
   * Clear-text identity numbers. Read it with gcTime: 0 so the numbers do not
   * stay in the cache after the screen closes (docs/DEVELOPMENT_GUIDE.md §11).
   */
  full: (id: string) => [...ownerKeys.all, 'full', id] as const,
  byCode: (code: string) => [...ownerKeys.all, 'code', code] as const,
  analytics: (id: string) => [...ownerKeys.all, 'analytics', id] as const,
  /** Owner sub-resources: bank accounts, documents, properties (their own api files). */
  bankAccounts: (id: string) => [...ownerKeys.all, 'bank-accounts', id] as const,
  bankAccountsFull: (id: string) => [...ownerKeys.all, 'bank-accounts-full', id] as const,
  /** Verified status of the accounts (/payment-destinations of this owner). */
  bankDestinations: (id: string) => [...ownerKeys.all, 'bank-destinations', id] as const,
  /** One account's numbers in clear: read with gcTime 0, never kept. */
  bankDetails: (accountId: string) => [...ownerKeys.all, 'bank-details', accountId] as const,
  bankHistory: (accountId: string) => [...ownerKeys.all, 'bank-history', accountId] as const,
  documents: (id: string) => [...ownerKeys.all, 'documents', id] as const,
  documentList: (id: string, filters: unknown) => [...ownerKeys.documents(id), filters] as const,
  properties: (id: string) => [...ownerKeys.all, 'properties', id] as const,
  propertyList: (id: string, filters: OwnerPropertyFilters) =>
    [...ownerKeys.properties(id), 'list', filters] as const,
  propertyStats: (id: string) => [...ownerKeys.properties(id), 'stats'] as const,
  expenses: (id: string) => [...ownerKeys.all, 'expenses', id] as const,
  expenseList: (id: string, filters: OwnerExpenseFilters) =>
    [...ownerKeys.expenses(id), 'list', filters] as const,
  expenseFigures: (id: string) => [...ownerKeys.expenses(id), 'figures'] as const,
  expense: (id: string, expenseId: string) =>
    [...ownerKeys.expenses(id), 'one', expenseId] as const,
  disbursements: (id: string) => [...ownerKeys.all, 'disbursements', id] as const,
  disbursementList: (id: string, filters: OwnerDisbursementFilters) =>
    [...ownerKeys.disbursements(id), 'list', filters] as const,
  funds: (id: string) => [...ownerKeys.disbursements(id), 'funds'] as const,
  cleared: (id: string) => [...ownerKeys.disbursements(id), 'cleared'] as const,
  paidCount: (id: string) => [...ownerKeys.disbursements(id), 'paid-count'] as const,
  advanceExposure: (id: string) => [...ownerKeys.disbursements(id), 'advance-exposure'] as const,
  recoveryPlans: (id: string) => [...ownerKeys.disbursements(id), 'plans'] as const,
  /** One payout, and its partial payments. */
  disbursement: (id: string, disbursementId: string) =>
    [...ownerKeys.disbursements(id), 'detail', disbursementId] as const,
  disbursementPayments: (id: string, disbursementId: string) =>
    [...ownerKeys.disbursements(id), 'payments', disbursementId] as const,
  /** Every advance query: of one owner and of the agency. */
  allAdvances: () => [...ownerKeys.all, 'advances'] as const,
  agencyAdvances: (filters: AgencyAdvanceFilters) =>
    [...ownerKeys.allAdvances(), 'agency', 'list', filters] as const,
  advanceAging: () => [...ownerKeys.allAdvances(), 'agency', 'aging'] as const,
  advances: (id: string) => [...ownerKeys.all, 'advances', id] as const,
  advanceList: (id: string, filters: OwnerAdvanceFilters) =>
    [...ownerKeys.advances(id), 'list', filters] as const,
  advance: (id: string, advanceId: string) =>
    [...ownerKeys.advances(id), 'one', advanceId] as const,
  advanceRecoupments: (id: string, advanceId: string) =>
    [...ownerKeys.advances(id), 'recoupments', advanceId] as const,
  /** Not under `advances`: refreshing those must not redo the check of a form being filled in. */
  advanceFunds: (id: string, amount: number, currency: string) =>
    [...ownerKeys.all, 'advance-funds', id, amount, currency] as const,
  statements: (id: string) => [...ownerKeys.all, 'statements', id] as const,
  statementList: (id: string, page: number) => [...ownerKeys.statements(id), 'list', page] as const,
  statement: (id: string, statementId: string) =>
    [...ownerKeys.statements(id), 'one', statementId] as const,
  /** The estate's case and whether payouts are held. */
  succession: (id: string) => [...ownerKeys.all, 'succession', id] as const,
  representatives: (id: string) => [...ownerKeys.all, 'representatives', id] as const,
  groups: () => [...ownerKeys.all, 'groups'] as const,
  group: (id: string) => [...ownerKeys.all, 'groups', id] as const,
}

/** The most owners one request can return (the backend caps page_size at 100). */
export const OWNER_DIRECTORY_SIZE = 100

/**
 * GET /owners → data: the standard page (SendPaginatedResponse).
 * Query: page, page_size, search (name, company, email, owner code), status,
 * owner_type (any of OWNER_TYPES).
 */
export async function listOwners(filters: OwnerListFilters, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiOwner>>('/owners', {
    query: {
      page: filters.page,
      page_size: OWNERS_PAGE_SIZE,
      status: filters.status,
      // `owner_type` would switch the backend to its older list, which takes none of the
      // filters below and refuses the newer types (sole proprietor, estate…).
      categories: filters.ownerType,
      search: filters.search,
      contact: filters.contact,
      contact_name: filters.contactName,
      properties: filters.properties,
      engagement: filters.engagement,
      payout_account: filters.payoutAccount,
      documents: filters.documents,
      ...(filters.sort
        ? { sort_by: OWNER_SORTS[filters.sort].sortBy, sort_order: OWNER_SORTS[filters.sort].sortOrder }
        : {}),
    },
    signal,
  })
  return toPaginated(data)
}

/* ---------------- bulk options ---------------- */

/** The owner types GET /owners?format=csv accepts (owner_handler_crud.go). */
const CSV_OWNER_TYPES = ['individual', 'company', 'trust', 'partnership', 'joint_tenancy'] as const

/** The file GET /owners?format=csv builds: its columns, and which ones hold free text. */
export const OWNER_CSV_TEXT_COLUMNS = ['owner_name', 'email', 'legacy_owner_id'] as const

/**
 * GET /owners?format=csv → the owners that match the filters (not just one
 * page: the server reads them all), as a file. It takes the list's filters
 * (status, owner_type, search). Before it is offered for download the text
 * columns are made safe to open in a spreadsheet (a name that starts with "="
 * would run as a formula), and a UTF-8 mark is added so Excel reads accents.
 * An answer that is not a CSV file (a login page from a proxy, an empty body)
 * is refused with `export_invalid`.
 */
export async function exportOwnersCsv(
  filters: Pick<OwnerListFilters, 'status' | 'ownerType' | 'search'>,
  signal?: AbortSignal,
): Promise<Blob> {
  const blob = await api.blob('/owners', {
    query: {
      format: 'csv',
      status: filters.status,
      // The export knows only the older types; for any other it would answer 400.
      owner_type:
        filters.ownerType && (CSV_OWNER_TYPES as readonly string[]).includes(filters.ownerType)
          ? filters.ownerType
          : undefined,
      search: filters.search,
    },
    signal,
  })
  if (blob.type && !/csv|text\/plain/i.test(blob.type)) {
    throw new ApiError(502, 'export_invalid', 'The answer is not a CSV file')
  }
  const text = await readBlobText(blob)
  if (!text.trim() || !text.split('\n', 1)[0]!.includes(',')) {
    throw new ApiError(502, 'export_invalid', 'The answer is not a CSV file')
  }
  const safe = neutralizeCsvColumns(text, OWNER_CSV_TEXT_COLUMNS)
  return new Blob(['\uFEFF', safe], { type: 'text/csv;charset=utf-8' })
}

/**
 * POST /imports/owners (needs tenant:bulk_import): create owners from a CSV
 * file, in one request. The file goes as the multipart field `file`. The
 * answer is read down to counts and row numbers (importFile.ts): the server's
 * per-row wording is never passed on. A file that cannot work (not .csv,
 * empty, over the size limit) is refused here, before it is sent.
 */
export async function importOwnersCsv(file: File, signal?: AbortSignal): Promise<ImportResult> {
  const problem = checkImportFile(file)
  if (problem) throw new ApiError(400, `import_${problem}`, 'The file cannot be imported')
  const form = new FormData()
  form.append('file', file)
  const data = await api.post<unknown>('/imports/owners', form, { signal })
  return readImportResult(data)
}

/** The most owners one PATCH /owners/bulk-status takes. */
export const BULK_STATUS_LIMIT = 100
/** The only statuses the bulk route accepts (`pending` is not one). */
export const BULK_STATUSES = ['active', 'inactive'] as const
export type BulkOwnerStatus = (typeof BULK_STATUSES)[number]

export interface BulkStatusOutcome {
  /** Owners changed. */
  processed: number
  /** Owners the server could not change. */
  failed: number
  /** Their ids, to leave them selected. */
  failedIds: string[]
}

/** The server's per-owner answer, read defensively: only what is well formed counts. */
function readBulkAnswer(data: unknown, ids: readonly string[]): BulkStatusOutcome {
  const results =
    typeof data === 'object' &&
    data !== null &&
    Array.isArray((data as { results?: unknown }).results)
      ? ((data as { results: unknown[] }).results as unknown[])
      : []
  const asked = new Set(ids)
  const failedIds = new Set<string>()
  const done = new Set<string>()
  for (const item of results) {
    if (typeof item !== 'object' || item === null) continue
    const { owner_id: id, status } = item as { owner_id?: unknown; status?: unknown }
    // Only owners we asked about: nothing else from the answer reaches the screen.
    if (typeof id !== 'string' || !asked.has(id)) continue
    if (status === 'failed') failedIds.add(id)
    else if (status === 'success') done.add(id)
  }
  // An owner the answer does not mention did not change: count it as failed.
  for (const id of ids) if (!done.has(id)) failedIds.add(id)
  return {
    processed: ids.length - failedIds.size,
    failed: failedIds.size,
    failedIds: [...failedIds],
  }
}

/**
 * PATCH /owners/bulk-status (needs owners:approve): set the status of up to
 * 100 owners at once, with an optional reason for the audit trail. More are
 * sent in several requests. The server answers per owner: 200 all changed,
 * 207 some failed, 400 OWNER_BULK_ALL_FAILED none changed (counted, not thrown).
 * Any other failure (403, 5xx, offline) throws, unless an earlier request
 * already changed some owners: then the rest count as failed.
 */
export async function bulkUpdateOwnerStatus(
  ownerIds: readonly string[],
  status: BulkOwnerStatus,
  reason?: string,
): Promise<BulkStatusOutcome> {
  if (!(BULK_STATUSES as readonly string[]).includes(status)) {
    throw new ApiError(400, 'invalid_status', 'Status must be active or inactive')
  }
  const ids = [...new Set(ownerIds)]
  if (ids.length === 0 || !ids.every((id) => SAFE_ID.test(id))) throw invalidId('owner')
  const note = reason?.trim().slice(0, 200)

  const total: BulkStatusOutcome = { processed: 0, failed: 0, failedIds: [] }
  for (let start = 0; start < ids.length; start += BULK_STATUS_LIMIT) {
    const batch = ids.slice(start, start + BULK_STATUS_LIMIT)
    let outcome: BulkStatusOutcome
    try {
      const data = await api.patch<unknown>('/owners/bulk-status', {
        owner_ids: batch,
        status,
        ...(note ? { reason: note } : {}),
      })
      outcome = readBulkAnswer(data, batch)
    } catch (error) {
      if (isApiError(error) && error.code === 'OWNER_BULK_ALL_FAILED') {
        outcome = { processed: 0, failed: batch.length, failedIds: [...batch] }
      } else if (total.processed > 0) {
        // Some owners already changed: say so instead of hiding it behind an error.
        outcome = { processed: 0, failed: batch.length, failedIds: [...batch] }
      } else {
        throw error
      }
    }
    total.processed += outcome.processed
    total.failed += outcome.failed
    total.failedIds.push(...outcome.failedIds)
  }
  return total
}

/**
 * The agency's owners for pickers and name lookups: the first
 * OWNER_DIRECTORY_SIZE, unfiltered. `total` tells whether some are missing.
 */
export async function listOwnerDirectory(signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiOwner>>('/owners', {
    query: { page: 1, page_size: OWNER_DIRECTORY_SIZE },
    signal,
  })
  return toPaginated(data)
}

/**
 * GET /owners/{id}: one owner, identity numbers masked.
 * Adds the details-page fields (invitation, linked user, tax info, version).
 * 404 when the owner is not in the user's agency.
 */
export function getOwner(id: string, signal?: AbortSignal) {
  return api.get<ApiOwnerDetail>(ownerPath(id), { signal })
}

/**
 * GET /owners/{id}/full: the same owner with clear-text passport, national id
 * and tax id. Only call it when the user asks to reveal them: 403 without the
 * elevated permission (finance manager, agency admin, platform admin), and
 * every successful call is written to the audit log. Never cache it long
 * (see ownerKeys.full) and never log or store the result.
 */
export function getOwnerFull(id: string, signal?: AbortSignal) {
  return api.get<ApiOwnerDetail>(ownerPath(id, '/full'), { signal })
}

/**
 * GET /owners/codes/{code}: find an owner by its human code (e.g. P-EHND6).
 * The code is trimmed and encoded; an empty one is refused before the request
 * (an empty segment would call the list endpoint). 404 when no owner has it.
 */
export function findOwnerByCode(code: string, signal?: AbortSignal) {
  const trimmed = code.trim()
  if (!trimmed) throw new ApiError(400, 'invalid_code', 'Owner code is required')
  return api.get<ApiOwnerDetail>(`/owners/codes/${encodeURIComponent(trimmed)}`, { signal })
}

/**
 * GET /owners/{id}/analytics: revenue and occupancy trends plus the property
 * breakdown, in one call (the details page KPI block).
 */
export function getOwnerAnalytics(id: string, signal?: AbortSignal) {
  return api.get<OwnerAnalytics>(ownerPath(id, '/analytics'), { signal })
}

/**
 * DELETE /owners/{id} (soft delete). `reason` goes in the query string
 * (`?reason=`); when empty the backend records "Deleted by admin".
 * 409 when the owner still has active properties: reassign them first (the
 * UI shows a dedicated message). 403 without permission, 404 if unknown.
 */
export function deleteOwner(id: string, reason?: string) {
  return api.delete<void>(ownerPath(id), { query: { reason: reason?.trim() || undefined } })
}

/**
 * POST /owners/{id}/send-invitation: emails the owner a portal invitation
 * (also used to resend). The backend answers 400 with a readable message when
 * the owner cannot be invited (e.g. already has portal access, no email).
 * After success, refetch the owner: invitation_status becomes "pending".
 */
export function sendOwnerInvitation(id: string) {
  return api.post<void>(ownerPath(id, '/send-invitation'))
}

/**
 * PATCH /owners/{id} with an action (needs owners:approve): verify or reject
 * the profile, verify or reject the identity. Returns the updated owner.
 * The action is checked here too: the backend turns an unknown one into a 400.
 */
export function runOwnerAction(id: string, action: OwnerAction) {
  if (!OWNER_ACTIONS.includes(action)) {
    throw new ApiError(400, 'invalid_action', 'Unknown owner action')
  }
  return api.patch<ApiOwner>(ownerPath(id), { action })
}

/** One count of GET /owners/stats, with last month's for the change. */
export interface OwnerStatCount {
  count: number
  /** Owners that already existed before the start of this month. */
  previous_month: number
  change: number
  /** Absent when `previous_month` is 0. */
  change_percent?: number
}

export interface OwnerStatistics {
  total: OwnerStatCount
  by_status: Partial<Record<string, OwnerStatCount>>
  by_owner_type: Partial<Record<string, OwnerStatCount>>
}

/**
 * GET /owners/stats → the counts behind the owners list's summary cards: all
 * owners and the count per status and per owner type, each with the change
 * since the start of the month. Independent of the list's filters.
 */
export function getOwnerStats(signal?: AbortSignal) {
  return api.get<OwnerStatistics>('/owners/stats', { signal })
}

/**
 * POST /owners (needs owners:create) → the new owner, with its generated code.
 * Errors: 409 entitlement.quota_exceeded when the plan's owner limit is
 * reached; a broken rule answers 400 with a code (NAME_REQUIRED, INVALID_PHONE,
 * INVALID_EMAIL, EMAIL_REQUIRED, INVALID_OWNER_TYPE, MANAGER_NAME_REQUIRED),
 * see ownerErrorTarget. A duplicate (same email and name) still comes back as
 * a 500 whose `details` says so.
 */
export function createOwner(payload: CreateOwnerPayload) {
  return api.post<CreatedOwner>('/owners', payload)
}

/**
 * PUT /owners/{id} → the updated owner. The route has no permission check of
 * its own; the app offers it to users with owners:write. A broken business
 * rule answers 400 with a code (see createOwner); a duplicate (same email and
 * name as another owner) is still a 500 whose `details` says so; an unknown id
 * is a 404.
 */
export function updateOwner(id: string, payload: UpdateOwnerPayload) {
  return api.put<ApiOwner>(ownerPath(id), payload)
}

/* ---------------- succession (an estate's case) ---------------- */

/**
 * GET /owners/{id}/succession → the estate's case (null until one is opened)
 * and whether its payouts are held. Payouts to a succession owner are held
 * until the case is verified and its primary legal representative too.
 */
export function getOwnerSuccession(ownerId: string, signal?: AbortSignal) {
  return api.get<OwnerSuccessionView>(ownerPath(ownerId, '/succession'), { signal })
}

/** PUT /owners/{id}/succession: opens the case, or edits its details. */
export function saveOwnerSuccession(ownerId: string, body: SuccessionDetailsPayload) {
  return api.put<OwnerSuccessionView>(ownerPath(ownerId, '/succession'), body)
}

/** PATCH /owners/{id}/succession: verify, dispute or reopen the case. */
export function changeOwnerSuccessionStatus(ownerId: string, action: SuccessionAction) {
  return api.patch<OwnerSuccessionView>(ownerPath(ownerId, '/succession'), { action })
}

/* ---------------- representatives ---------------- */

const representativePath = (ownerId: string, repId?: string) => {
  if (repId !== undefined && !SAFE_ID.test(repId)) throw invalidId('representative')
  return ownerPath(ownerId, `/representatives${repId ? `/${repId}` : ''}`)
}

/** GET /owners/{id}/representatives → the people who act for the owner. */
export async function listOwnerRepresentatives(ownerId: string, signal?: AbortSignal) {
  const data = await api.get<{ representatives?: OwnerRepresentative[] | null }>(
    representativePath(ownerId),
    { signal },
  )
  return data?.representatives ?? []
}

/** POST /owners/{id}/representatives. The primary legal representative mirrors the owner's manager. */
export function createOwnerRepresentative(ownerId: string, payload: OwnerRepresentativePayload) {
  return api.post<OwnerRepresentative>(representativePath(ownerId), payload)
}

/**
 * PATCH /owners/{id}/representatives/{rep}: the fields given (an empty string
 * clears one), or `{ action: 'verify' | 'reject' }`. Verifying the primary
 * legal representative of an estate can lift its payout hold.
 */
export function updateOwnerRepresentative(
  ownerId: string,
  repId: string,
  payload: OwnerRepresentativePayload | { action: 'verify' | 'reject' },
) {
  return api.patch<OwnerRepresentative>(representativePath(ownerId, repId), payload)
}

export function removeOwnerRepresentative(ownerId: string, repId: string) {
  return api.delete<unknown>(representativePath(ownerId, repId))
}

/* ---------------- ids (guards every path) ---------------- */

/**
 * An id must be ONE safe path segment. Real ids are UUIDs and the backend
 * answers 400 to anything else; this check only has to stop what would change
 * the route before it leaves the browser: an empty id would turn
 * `/owners/${id}` into `/owners/` (the LIST endpoint), and `/`, `..`, `?` or
 * `#` would reach another route or add a query.
 */
const SAFE_ID = /^[A-Za-z0-9_-]+$/

/** Whether `id` is usable in a path (lets screens skip a request that cannot be valid). */
export const isOwnerId = (id: unknown): id is string => typeof id === 'string' && SAFE_ID.test(id)

/** A request that cannot be valid: same shape as the backend's 400, no network call. */
function invalidId(what: string): ApiError {
  return new ApiError(400, 'invalid_id', `Invalid ${what} id`)
}

/** `/owners/{id}` + `suffix`, after checking the id. */
export function ownerPath(ownerId: string, suffix = ''): string {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  return `/owners/${ownerId}${suffix}`
}

/** `/owners/{id}/bank-accounts/{account_id}`, after checking both ids. */
export function bankAccountPath(ownerId: string, accountId: string): string {
  if (!SAFE_ID.test(accountId)) throw invalidId('bank account')
  return ownerPath(ownerId, `/bank-accounts/${accountId}`)
}

/* ---------------- bank accounts ---------------- */

/**
 * Owner bank accounts (spec tag "Owner Bank Accounts").
 *
 * Money destinations are the most sensitive data of an owner, so:
 * - lists are MASKED (last digits only); the clear-text list is a separate
 *   call that the UI makes only on an explicit "reveal" by a permitted user;
 * - after any write, invalidate `ownerKeys.bankAccounts(id)` AND
 *   `ownerKeys.bankAccountsFull(id)`, so no stale number stays on screen;
 * - never log or persist what these calls return.
 */

/** GET /owners/{id}/bank-accounts: masked numbers. */
export function listOwnerBankAccounts(ownerId: string, signal?: AbortSignal) {
  return api
    .get<OwnerBankAccountMasked[] | null>(ownerPath(ownerId, '/bank-accounts'), {
      signal,
    })
    .then((rows) => rows ?? [])
}

/**
 * GET /owners/{id}/bank-accounts/full: clear-text numbers. 403 without the
 * elevated permission; every successful call is audit-logged. Read it with
 * gcTime: 0 (see ownerKeys.bankAccountsFull).
 */
export function listOwnerBankAccountsFull(ownerId: string, signal?: AbortSignal) {
  return api
    .get<OwnerBankAccountFull[] | null>(ownerPath(ownerId, '/bank-accounts/full'), {
      signal,
    })
    .then((rows) => rows ?? [])
}

/** Trim the free-text fields and drop the empty optional ones. */
function clean<T extends object>(payload: T): T {
  const out: Record<string, unknown> = {}
  for (const [key, value] of Object.entries(payload)) {
    const v = typeof value === 'string' ? value.trim() : value
    if (v !== undefined && v !== '') out[key] = v
  }
  return out as T
}

/**
 * POST /owners/{id}/bank-accounts → the new account (201).
 * The backend requires holder name, bank name and account number; checked here
 * too so an empty form never costs a request.
 */
export function createOwnerBankAccount(ownerId: string, payload: CreateOwnerBankAccountPayload) {
  const body = clean(payload)
  if (!body.account_holder_name || !body.bank_name || !body.account_number) {
    throw new ApiError(
      400,
      'validation_failed',
      'Holder name, bank name and account number are required',
    )
  }
  return api.post<OwnerBankAccount>(ownerPath(ownerId, '/bank-accounts'), body)
}

/**
 * PATCH /owners/{id}/bank-accounts/{account_id} → the updated account.
 * Only the keys given change; an empty patch is refused before the request.
 * Setting an empty string is NOT how to clear a field here (empty values are
 * dropped): ask the backend owner if clearing is needed.
 * Security note: the backend handler ignores the owner id in the path and
 * updates by account id, so the UI must only offer accounts it listed for
 * this owner.
 */
export function updateOwnerBankAccount(
  ownerId: string,
  accountId: string,
  patch: UpdateOwnerBankAccountPayload,
) {
  const body = clean(patch)
  if (Object.keys(body).length === 0) {
    throw new ApiError(400, 'validation_failed', 'Nothing to update')
  }
  return api.patch<OwnerBankAccount>(bankAccountPath(ownerId, accountId), body)
}

/**
 * DELETE /owners/{id}/bank-accounts/{account_id}: soft delete (the account is
 * deactivated, 204 with no body). 404 if it no longer exists.
 */
export function deleteOwnerBankAccount(ownerId: string, accountId: string) {
  return api.delete<void>(bankAccountPath(ownerId, accountId))
}

/*
 * The same accounts seen as payment destinations (spec tag "Payment
 * Destinations"). Callers pass only ids of accounts listed for the owner on
 * screen; the backend checks the agency again on every call.
 */

/** `/payment-destinations/{id}` + `suffix`, after checking the id. */
function destinationPath(accountId: string, suffix = ''): string {
  if (!SAFE_ID.test(accountId)) throw invalidId('bank account')
  return `/payment-destinations/${accountId}${suffix}`
}

/** GET /payment-destinations?payee_type=owner&payee_id= (financial:read): verified status, number changes. */
export async function listOwnerPaymentDestinations(ownerId: string, signal?: AbortSignal) {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  const data = await api.get<{ items: OwnerPaymentDestination[] | null } | null>(
    '/payment-destinations',
    { query: { payee_type: 'owner', payee_id: ownerId }, signal },
  )
  return data?.items ?? []
}

/**
 * GET /payment-destinations/{id}/details (financial:update): the account's
 * numbers in clear. The server records the view in the account's history.
 * Only text values are kept: nothing else is shown.
 */
export async function getBankAccountDetails(accountId: string, signal?: AbortSignal) {
  const data = await api.get<BankAccountDetails | null>(destinationPath(accountId, '/details'), {
    signal,
  })
  const details: Record<string, string> = {}
  for (const [key, value] of Object.entries(data?.details ?? {})) {
    if (typeof value === 'string' && value.trim() !== '') details[key] = value
  }
  return details
}

/** GET /payment-destinations/{id}/history (financial:read): who changed what, newest first. */
export async function getBankAccountHistory(accountId: string, signal?: AbortSignal) {
  const data = await api.get<BankAccountHistoryEntry[] | null>(
    destinationPath(accountId, '/history'),
    { signal },
  )
  return data ?? []
}

/**
 * PATCH /payment-destinations/{id} {action: verify, method: manual_review}
 * (financial:update): marks the account verified. Idempotent. There is no
 * "reject": removing the account is the way to refuse it.
 */
export function verifyBankAccount(accountId: string) {
  return api.patch<unknown>(destinationPath(accountId), {
    action: 'verify',
    method: 'manual_review',
  })
}

/** GET /banks: the bank catalog of the agency's country (empty when the agency has none). */
export async function listBanks(signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<BankCatalogEntry> | null>('/banks', { signal })
  return (data?.items ?? []).filter((bank) => bank.active !== false && bank.short_name)
}

/* ---------------- documents ---------------- */

/** Rows per page of the documents tab (the backend caps page_size at 100). */
export const OWNER_DOCUMENTS_PAGE_SIZE = 20

/**
 * Largest file the browser lets through. A user-experience guard only: the
 * backend checks size and type again with its own configured limit and can
 * refuse (docs/DEVELOPMENT_GUIDE.md §11, Files).
 */
export const OWNER_DOCUMENT_MAX_BYTES = 10 * 1024 * 1024

/**
 * GET /owners/{id}/documents (spec tag "Owner Documents"): paginated.
 * The list also merges lease and payment documents; see `source`.
 * An unknown document type is dropped rather than sent.
 */
export async function listOwnerDocuments(
  ownerId: string,
  filters: OwnerDocumentFilters,
  signal?: AbortSignal,
) {
  const type = OWNER_DOCUMENT_TYPES.includes(filters.documentType as OwnerDocumentType)
    ? filters.documentType
    : undefined
  const data = await api.get<ApiPaginatedData<OwnerDocument>>(ownerPath(ownerId, '/documents'), {
    query: { page: filters.page, page_size: OWNER_DOCUMENTS_PAGE_SIZE, document_type: type },
    signal,
  })
  return toPaginated(data)
}

export interface UploadOwnerDocumentInput {
  file: File
  documentType: OwnerDocumentType
  /** Defaults to the document type on the backend. */
  title?: string
}

/**
 * POST /owners/{id}/documents (multipart) → 201 with the stored document.
 * Refused here, before any upload: an empty file, a file over
 * OWNER_DOCUMENT_MAX_BYTES, or an unknown document type. The backend answers
 * 400 for a missing file or type, and 500 if storage fails.
 * The file goes only to our API (the returned `storage_url` is not meant to
 * be opened directly).
 */
export function uploadOwnerDocument(ownerId: string, input: UploadOwnerDocumentInput) {
  const { file, documentType } = input
  if (!OWNER_DOCUMENT_TYPES.includes(documentType)) {
    throw new ApiError(400, 'invalid_document_type', 'Unknown document type')
  }
  if (file.size === 0) throw new ApiError(400, 'file_empty', 'The file is empty')
  if (file.size > OWNER_DOCUMENT_MAX_BYTES) {
    throw new ApiError(400, 'file_too_large', 'The file is too large')
  }

  const form = new FormData()
  form.append('file', file)
  form.append('document_type', documentType)
  const title = input.title?.trim()
  if (title) form.append('title', title)
  return api.post<UploadedOwnerDocument>(ownerPath(ownerId, '/documents'), form)
}

/* ---------------- properties ---------------- */

/** Rows per page of the owner's Properties tab. */
export const OWNER_PROPERTIES_PAGE_SIZE = 20

/**
 * The properties endpoint is an older one: it takes `limit` and `offset` and
 * answers `{ properties, total, page, page_size }` (no `items`, no
 * `total_pages`). It is normalised here into the app's Paginated<T>
 * (docs/DEVELOPMENT_GUIDE.md §7), so the tab never sees the difference.
 */
interface ApiOwnerPropertiesPage {
  properties: ApiProperty[] | null
  total: number
  page: number
  page_size: number
}

/**
 * GET /owners/{id}/properties (spec tag "Owner Properties"), 1-based `page`.
 * A page below 1 is treated as 1; the offset is computed from it.
 *
 * Filters are sent to the SERVER as `status`, `property_type` and
 * `listing_type` (the browser never filters a page). PENDING BACKEND: today
 * the endpoint only reads limit/offset and ignores these three, so they have
 * no effect until the backend adds them. A value that is not a known one is
 * not sent (the filter then simply does not apply).
 */
export async function listOwnerProperties(
  ownerId: string,
  filters: OwnerPropertyFilters,
  signal?: AbortSignal,
): Promise<Paginated<ApiProperty>> {
  const safePage = Math.max(1, Math.floor(filters.page) || 1)
  const data = await api.get<ApiOwnerPropertiesPage>(ownerPath(ownerId, '/properties'), {
    query: {
      limit: OWNER_PROPERTIES_PAGE_SIZE,
      offset: (safePage - 1) * OWNER_PROPERTIES_PAGE_SIZE,
      status: knownFilter<FilterStatus>(filters.status, FILTER_STATUSES),
      property_type: knownFilter<PropertyType>(filters.propertyType, PROPERTY_TYPES),
      listing_type: knownFilter(filters.listingType, OWNER_LISTING_TYPES),
    },
    signal,
  })
  return {
    items: data.properties ?? [],
    total: data.total,
    page: safePage,
    pageSize: OWNER_PROPERTIES_PAGE_SIZE,
    totalPages: Math.max(1, Math.ceil(data.total / OWNER_PROPERTIES_PAGE_SIZE)),
  }
}

/** The value if it is one of `allowed`, else undefined (the param is then left out). */
function knownFilter<T extends string>(value: T | undefined, allowed: readonly string[]) {
  return value !== undefined && allowed.includes(value) ? value : undefined
}

/**
 * GET /owners/{id}/properties/stats: property and unit counts, occupancy and
 * monthly revenue for the tab's statistics cards.
 */
export function getOwnerPropertyStats(ownerId: string, signal?: AbortSignal) {
  return api.get<OwnerPropertyStats>(ownerPath(ownerId, '/properties/stats'), { signal })
}

/* ---------------- statements ---------------- */

/** Rows per page of the owner's statements list. */
export const OWNER_STATEMENTS_PAGE_SIZE = 20

/**
 * GET /owners/{id}/statements (needs agency_financials:view, checked by the
 * backend). Paged with page/limit; the answer `{statements, total, page,
 * limit, total_pages}` is normalised into the app's Paginated<T>. Money fields
 * are `{amount (minor units), currency}`. Filtering is left to the backend
 * (statement_type, payment_status, period_start/end...), none is done here.
 */
export async function listOwnerStatements(
  ownerId: string,
  page: number,
  signal?: AbortSignal,
): Promise<Paginated<OwnerStatement>> {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  const safePage = Math.max(1, Math.floor(page) || 1)
  const data = await api.get<OwnerStatementsPage>(ownerPath(ownerId, '/statements'), {
    query: { page: safePage, limit: OWNER_STATEMENTS_PAGE_SIZE },
    signal,
  })
  const total = data.total ?? 0
  return {
    items: data.statements ?? [],
    total,
    page: safePage,
    pageSize: OWNER_STATEMENTS_PAGE_SIZE,
    totalPages: Math.max(1, data.total_pages || Math.ceil(total / OWNER_STATEMENTS_PAGE_SIZE)),
  }
}

/** GET /owners/{id}/statements/{statement_id}: ONE statement of this owner. */
export function getOwnerStatement(ownerId: string, statementId: string, signal?: AbortSignal) {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  return api.get<OwnerStatement>(
    ownerPath(ownerId, `/statements/${statementPathId(statementId)}`),
    { signal },
  )
}

/** A statement id is one safe path segment (same rule as owner ids). */
function statementPathId(statementId: string): string {
  if (!SAFE_ID.test(statementId)) throw invalidId('statement')
  return statementId
}

/* ---------------- expenses ---------------- */

/** Rows per page of the owner's Expenses tab (the backend takes 1 to 100). */
export const OWNER_EXPENSES_PAGE_SIZE = 20

const ISO_DAY = /^\d{4}-\d{2}-\d{2}$/
/** A real calendar day in YYYY-MM-DD (so 2026-02-31 is refused), else undefined. */
function isoDay(value: string | undefined): string | undefined {
  if (!value || !ISO_DAY.test(value)) return undefined
  const date = new Date(`${value}T00:00:00Z`)
  return Number.isNaN(date.getTime()) || date.toISOString().slice(0, 10) !== value
    ? undefined
    : value
}

/**
 * The period filters as the server reads them: it refuses a bare YYYY-MM-DD,
 * and the end day has to be asked up to its last second.
 */
export function incurredPeriod(from: string | undefined, to: string | undefined) {
  const start = isoDay(from)
  const end = isoDay(to)
  return {
    incurred_from: start && `${start}T00:00:00Z`,
    incurred_to: end && `${end}T23:59:59Z`,
  }
}

/** `/expenses/{id}`, after checking the id. */
function expensePath(expenseId: string): string {
  if (!SAFE_ID.test(expenseId)) throw invalidId('expense')
  return `/expenses/${expenseId}`
}

/** The page the backend sends, plus the sum of every matching expense when it can compute it. */
interface ApiExpensesPage {
  items: ApiExpense[] | null
  total: number
  page: number
  page_size: number
  total_pages: number
  /** Minor units; only when the backend has its summariser wired. */
  amount_total?: number
  currency?: string
}

/**
 * GET /expenses for ONE owner (spec tag "Expenses", needs financial:read):
 * `bearer_type=owner&bearer_id={ownerId}`. Every filter is sent to the SERVER
 * (nothing is filtered in the browser); a value that is not a known one is left out.
 *
 * Where the backend differs from the docs (the handler is the truth):
 * - the page size is `limit`, not `page_size`;
 * - the dates are `incurred_from` / `incurred_to` (date-times), not `from` / `to`;
 * - the answer also carries `amount_total` (sum of ALL matching expenses, minor units).
 * There is no sort parameter, so the order is the server's.
 */
export async function listOwnerExpenses(
  ownerId: string,
  filters: OwnerExpenseFilters,
  signal?: AbortSignal,
): Promise<OwnerExpensesPage> {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  const page = Math.max(1, Math.floor(filters.page) || 1)
  const size = Math.floor(filters.pageSize ?? OWNER_EXPENSES_PAGE_SIZE)
  const limit = size >= 1 && size <= 100 ? size : OWNER_EXPENSES_PAGE_SIZE
  const known = <T extends string>(value: T | undefined, allowed: readonly string[]) =>
    value !== undefined && allowed.includes(value) ? value : undefined

  const data = await api.get<ApiExpensesPage>('/expenses', {
    query: {
      bearer_type: known(filters.bearerType, EXPENSE_BEARER_TYPES) ?? 'owner',
      bearer_id: ownerId,
      page,
      limit,
      status: known(filters.status, EXPENSE_STATUSES),
      category: known(filters.category, EXPENSE_CATEGORIES),
      ...incurredPeriod(filters.incurredFrom, filters.incurredTo),
      search: filters.search?.trim() || undefined,
    },
    signal,
  })
  return {
    items: data.items ?? [],
    total: data.total,
    page,
    pageSize: limit,
    totalPages: Math.max(1, data.total_pages || Math.ceil(data.total / limit)),
    amountTotal: typeof data.amount_total === 'number' ? data.amount_total : null,
    currency: data.currency ?? null,
  }
}

/** The fields of GET /expenses/statistics the Expenses tab reads (ExpenseStatisticsResponse). */
interface ApiExpenseStatistics {
  total_count: number
  /** Raw status names: draft, pending_approval, approved, rejected, paid, voided. */
  count_by_status: Record<string, number> | null
  pending_approval_count: number
  /** Minor units, in the currency below. */
  pending_approval_amount: { amount: number; currency: string }
}

/**
 * GET /expenses/statistics (needs financial:read) → the four figures above the
 * table, in ONE request. Know what it is: the figures are for the WHOLE AGENCY
 * (the endpoint has no owner or bearer filter), the counts are all-time, the
 * pending amount covers the last 12 months, and the route is deprecated
 * (sunset 2026-12-31; successor /analytics/agency/reports). No "vs last
 * month": the answer has no previous period.
 */
export async function getExpenseFigures(signal?: AbortSignal): Promise<OwnerExpenseFigures> {
  const data = await api.get<ApiExpenseStatistics>('/expenses/statistics', { signal })
  return {
    total: data.total_count ?? 0,
    pendingApproval: data.pending_approval_count ?? 0,
    pendingAmount: data.pending_approval_amount
      ? {
          amount: data.pending_approval_amount.amount,
          currency: data.pending_approval_amount.currency,
        }
      : null,
    drafts: data.count_by_status?.draft ?? 0,
  }
}

/** GET /expenses/{id} (needs financial:read). 404 for an unknown id or another tenant's. */
export function getExpense(expenseId: string, signal?: AbortSignal) {
  return api.get<ApiExpense>(expensePath(expenseId), { signal })
}

/**
 * POST /expenses (needs financial:create) → the new expense, as a draft. The
 * bearer is this owner, set here so a caller cannot book it on someone else.
 * Checked before sending (the backend answers 400 to the same): a known
 * category, a description of 1 to 2000 characters, a positive amount, a 3-letter
 * currency and a real incurred date. `amount` is in MAJOR units (1200.5), the
 * response's `amount` is in minor units.
 */
export function createOwnerExpense(ownerId: string, payload: CreateOwnerExpensePayload) {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  const description = payload.description.trim()
  const currency = payload.currency.trim().toUpperCase()
  const incurred = isoDay(payload.incurredDate)
  if (
    !(EXPENSE_CATEGORIES as readonly string[]).includes(payload.category) ||
    description.length < 1 ||
    description.length > 2000 ||
    !Number.isFinite(payload.amount) ||
    payload.amount <= 0 ||
    !/^[A-Z]{3}$/.test(currency) ||
    !incurred
  ) {
    throw new ApiError(400, 'invalid_expense', 'Invalid expense')
  }
  for (const id of [payload.propertyId, payload.vendorId]) {
    if (id !== undefined && !SAFE_ID.test(id)) throw invalidId('expense link')
  }
  return api.post<ApiExpense>('/expenses', {
    category: payload.category,
    subcategory: payload.subcategory?.trim() || undefined,
    description,
    reference: payload.reference?.trim() || undefined,
    amount: { amount: payload.amount, currency },
    bearer_type: 'owner',
    bearer_id: ownerId,
    property_id: payload.propertyId,
    vendor_id: payload.vendorId,
    incurred_date: incurred,
    due_date: isoDay(payload.dueDate),
  })
}

/**
 * PATCH /expenses/{id} with an `action` (needs financial:update) → the expense:
 * submit, approve, reject, mark-paid, void. `reject` and `void` need a reason,
 * `mark-paid` a RFC3339 `paid_at`; both are checked here. Without `action` the
 * same route is a field update, which this app does not use yet.
 */
export function runExpenseAction(expenseId: string, input: ExpenseActionInput) {
  const path = expensePath(expenseId)
  if (!(EXPENSE_ACTIONS as readonly string[]).includes(input.action)) {
    throw new ApiError(400, 'invalid_action', 'Unknown expense action')
  }
  switch (input.action) {
    case 'reject':
    case 'void': {
      const reason = input.reason.trim()
      // The backend wants 5 to 500 characters for a rejection (and a reason for a void).
      if (reason.length < 5 || reason.length > 500) {
        throw new ApiError(400, 'reason_required', 'A reason of 5 to 500 characters is required')
      }
      return api.patch<ApiExpense>(path, { action: input.action, reason })
    }
    case 'mark-paid': {
      if (Number.isNaN(Date.parse(input.paidAt)) || !/T/.test(input.paidAt)) {
        throw new ApiError(400, 'invalid_paid_at', 'Invalid payment date')
      }
      return api.patch<ApiExpense>(path, { action: 'mark-paid', paid_at: input.paidAt })
    }
    default:
      return api.patch<ApiExpense>(path, { action: input.action })
  }
}

/**
 * PATCH /expenses/{id} WITHOUT an action: a field update (needs
 * financial:update). Only DRAFT expenses can be edited (the docs say "draft or
 * rejected", the Go code only draft): anything else is a 400
 * `expense_not_editable`. Only the fields given are sent; with none there is
 * nothing to do and no request is made (400 `nothing_to_update`).
 */
export function updateExpense(expenseId: string, payload: UpdateOwnerExpensePayload) {
  const path = expensePath(expenseId)
  const body: Record<string, unknown> = {}
  if (payload.description !== undefined) {
    const description = payload.description.trim()
    if (description.length < 1 || description.length > 2000) {
      throw new ApiError(400, 'invalid_expense', 'Invalid expense')
    }
    body.description = description
  }
  if (payload.reference !== undefined) body.reference = payload.reference.trim()
  if (payload.amount !== undefined || payload.currency !== undefined) {
    const currency = (payload.currency ?? '').trim().toUpperCase()
    if (
      payload.amount === undefined ||
      !Number.isFinite(payload.amount) ||
      payload.amount <= 0 ||
      !/^[A-Z]{3}$/.test(currency)
    ) {
      throw new ApiError(400, 'invalid_expense', 'Invalid expense')
    }
    body.amount = { amount: payload.amount, currency }
  }
  if (Object.keys(body).length === 0) {
    throw new ApiError(400, 'nothing_to_update', 'Nothing to update')
  }
  return api.patch<ApiExpense>(path, body)
}

/**
 * DELETE /expenses/{id} (needs financial:delete) → 204. Only DRAFT expenses
 * can be deleted (400 `expense_not_deletable` otherwise); 404 if it is gone.
 */
export function deleteExpense(expenseId: string) {
  return api.delete<void>(expensePath(expenseId))
}

/* ---------------- advances ---------------- */

/** Rows per page of the owner's advances table. */
export const OWNER_ADVANCES_PAGE_SIZE = 20

/** `/owners/{id}/advances[/{advanceId}]`, after checking the ids. */
function advancePath(ownerId: string, advanceId?: string): string {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  if (advanceId === undefined) return `/owners/${ownerId}/advances`
  if (!SAFE_ID.test(advanceId)) throw invalidId('advance')
  return `/owners/${ownerId}/advances/${advanceId}`
}

/**
 * The advances of ONE owner, with the status filter applied by the SERVER.
 *
 * It reads the agency-wide route, `GET /owners/advances?owner_id=…&status=…`
 * (needs financial:read), because `GET /owners/{id}/advances` takes only
 * `page` and `limit`, so it cannot filter by status. Same row shape, and the
 * owner's name comes with each row. A status that is not a known one is left out.
 * There is no search, sort or date parameter on either route.
 */
export async function listOwnerAdvances(
  ownerId: string,
  filters: OwnerAdvanceFilters,
  signal?: AbortSignal,
) {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  return listAdvances({ ...filters, ownerId }, signal)
}

/**
 * GET /owners/advances (financial:read): the agency's advances, filtered by the
 * SERVER on the status and one owner. No sort, age or date parameter.
 * `search` is sent ahead of the server: asked from the backend team.
 */
export async function listAdvances(filters: AgencyAdvanceFilters, signal?: AbortSignal) {
  if (filters.ownerId !== undefined && !SAFE_ID.test(filters.ownerId)) throw invalidId('owner')
  const page = Math.max(1, Math.floor(filters.page) || 1)
  const size = Math.floor(filters.pageSize ?? OWNER_ADVANCES_PAGE_SIZE)
  const data = await api.get<ApiPaginatedData<ApiAdvance>>('/owners/advances', {
    query: {
      owner_id: filters.ownerId,
      search: filters.search?.trim() || undefined,
      page,
      limit: size >= 1 && size <= 100 ? size : OWNER_ADVANCES_PAGE_SIZE,
      status:
        filters.status && (ADVANCE_STATUSES as readonly string[]).includes(filters.status)
          ? filters.status
          : undefined,
    },
    signal,
  })
  return toPaginated(data)
}

/** GET /owners/advances/aging: what is still to recover, in total and by age. Minor units. */
export function getAdvanceAging(signal?: AbortSignal) {
  return api.get<AdvanceAging | null>('/owners/advances/aging', { signal })
}

/** GET /owners/{id}/advances/{advanceId} (financial:read). 404 when it is not this agency's. */
export function getOwnerAdvance(ownerId: string, advanceId: string, signal?: AbortSignal) {
  return api.get<ApiAdvance>(advancePath(ownerId, advanceId), { signal })
}

/**
 * POST /owners/{id}/advances (financial:create) → the advance, status
 * `requested`. Checked here the way the backend checks it (owner_advance.go):
 * a positive amount, a 3-letter currency, a reason of at least ADVANCE_REASON_MIN characters,
 * and the recoupment terms that go with the mode (rate 1 to 100 for
 * `percentage`, a positive fixed amount for `fixed_amount`). Money is sent in
 * MAJOR units. `trust` funding is refused by the backend unless the agency
 * allows it (409 trust_funding_not_allowed).
 */
export function createOwnerAdvance(ownerId: string, payload: CreateOwnerAdvancePayload) {
  const path = advancePath(ownerId)
  const reason = payload.reason.trim()
  const currency = payload.currency.trim().toUpperCase()
  const bad = (code: string): never => {
    throw new ApiError(400, code, 'Invalid advance')
  }
  if (!Number.isFinite(payload.amount) || payload.amount <= 0) bad('invalid_principal')
  if (!/^[A-Z]{3}$/.test(currency)) bad('invalid_currency')
  if (reason.length < ADVANCE_REASON_MIN || reason.length > 2000) bad('reason_too_short')
  if (!(ADVANCE_RECOUPMENT_MODES as readonly string[]).includes(payload.recoupmentMode)) {
    bad('invalid_recoupment_mode')
  }
  if (payload.fee !== undefined && (!Number.isFinite(payload.fee) || payload.fee < 0)) {
    bad('invalid_fee')
  }
  if (payload.recoupmentMode === 'percentage') {
    const rate = payload.recoupmentRate
    if (rate === undefined || !Number.isInteger(rate) || rate < 1 || rate > 100) {
      bad('invalid_recoupment_rate')
    }
  }
  if (payload.recoupmentMode === 'fixed_amount') {
    const fixed = payload.recoupmentFixed
    if (fixed === undefined || !Number.isFinite(fixed) || fixed <= 0)
      bad('invalid_recoupment_fixed')
  }
  if (
    payload.fundingSource !== undefined &&
    !(ADVANCE_FUNDING_SOURCES as readonly string[]).includes(payload.fundingSource)
  ) {
    bad('invalid_funding_source')
  }
  if (
    payload.recoveryStart !== undefined &&
    !/^\d{4}-(0[1-9]|1[0-2])$/.test(payload.recoveryStart)
  ) {
    bad('invalid_recovery_start')
  }
  if (payload.propertyId !== undefined && !SAFE_ID.test(payload.propertyId)) bad('invalid_id')

  const money = (amount: number) => ({ amount, currency })
  return api.post<ApiAdvance>(path, {
    principal_amount: money(payload.amount),
    fee_amount: payload.fee ? money(payload.fee) : undefined,
    recoupment_mode: payload.recoupmentMode,
    recoupment_rate: payload.recoupmentMode === 'percentage' ? payload.recoupmentRate : undefined,
    recoupment_fixed:
      payload.recoupmentMode === 'fixed_amount' && payload.recoupmentFixed
        ? money(payload.recoupmentFixed)
        : undefined,
    reason,
    notes: payload.notes?.trim() || undefined,
    property_id: payload.propertyId,
    funding_source: payload.fundingSource,
    recovery_start: payload.recoveryStart,
    agreement_note: payload.agreementNote?.trim() || undefined,
  })
}

/**
 * PATCH /owners/{id}/advances/{advanceId} with an `action` (financial:update):
 * `approve` (which also pays it out), `reject` or `write-off`, the last two with
 * a reason of at least 5 characters. Approving also needs
 * financial:advance_approve, whatever the amount (403 advance_approval_required). The old
 * POST …/approve, …/reject and …/write-off are deprecated. Offered on the
 * advance details page (OwnerAdvanceDetailView).
 */
export function runAdvanceAction(ownerId: string, advanceId: string, input: AdvanceActionInput) {
  const path = advancePath(ownerId, advanceId)
  if (!(ADVANCE_ACTIONS as readonly string[]).includes(input.action)) {
    throw new ApiError(400, 'invalid_action', 'Unknown advance action')
  }
  if (input.action === 'approve') return api.patch<ApiAdvance>(path, { action: 'approve' })
  const reason = input.reason.trim()
  if (reason.length < 5 || reason.length > 500) {
    throw new ApiError(400, 'reason_required', 'A reason of 5 to 500 characters is required')
  }
  return api.patch<ApiAdvance>(path, { action: input.action, reason })
}

/** GET …/{advanceId}/recoupments (financial:read): the rent receipts applied to it. */
export async function listAdvanceRecoupments(
  ownerId: string,
  advanceId: string,
  signal?: AbortSignal,
) {
  const path = `${advancePath(ownerId, advanceId)}/recoupments`
  return (await api.get<AdvanceRecoupment[] | null>(path, { signal })) ?? []
}

/** GET …/{advanceId}/ledger (financial:read): the ledger entries of its payout and recoveries. */
export function getAdvanceLedger(ownerId: string, advanceId: string, signal?: AbortSignal) {
  return api.get<unknown>(`${advancePath(ownerId, advanceId)}/ledger`, { signal })
}

/**
 * GET /owners/{id}/advances/funds-check?amount&currency (financial:read): how
 * much of a request the owner's own reserve covers, and how much would be an
 * advance. `amount` is in major units.
 */
export function checkAdvanceFunds(
  ownerId: string,
  amount: number,
  currency = FALLBACK_CURRENCY,
  signal?: AbortSignal,
) {
  if (!Number.isFinite(amount) || amount <= 0) {
    throw new ApiError(400, 'invalid_principal', 'Invalid amount')
  }
  const code = currency.trim().toUpperCase()
  if (!/^[A-Z]{3}$/.test(code)) throw new ApiError(400, 'invalid_currency', 'Invalid currency')
  return api.get<AdvanceFundsCheck>(`${advancePath(ownerId)}/funds-check`, {
    query: { amount, currency: code },
    signal,
  })
}

/* ---------------- disbursements ---------------- */

/** Rows per page of the owner's disbursements table. */
export const OWNER_DISBURSEMENTS_PAGE_SIZE = 20

/**
 * GET /accounts/owners/funds/{owner_id} (financial:read): the owner's funds
 * today, of which the tab reads `summary` (available, in progress, owed).
 * Amounts are integers in minor units. 404 when the owner has no open account.
 */
export function getOwnerFunds(ownerId: string, signal?: AbortSignal) {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  return api.get<OwnerFundsSheet>(`/accounts/owners/funds/${ownerId}`, { signal })
}

/**
 * The payouts to ONE owner: `GET /disbursements?payee_type=owner&payee_id=…`
 * (financial:read), newest first, with the status filter applied by the SERVER.
 * Each row's `funding.advance` is the part of it that was an agency advance.
 */
export async function listOwnerDisbursements(
  ownerId: string,
  filters: OwnerDisbursementFilters,
  signal?: AbortSignal,
) {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  const page = Math.max(1, Math.floor(filters.page) || 1)
  const size = Math.floor(filters.pageSize ?? OWNER_DISBURSEMENTS_PAGE_SIZE)
  const data = await api.get<ApiPaginatedData<ApiDisbursement>>('/disbursements', {
    query: {
      payee_type: 'owner',
      payee_id: ownerId,
      page,
      page_size: size >= 1 && size <= 100 ? size : OWNER_DISBURSEMENTS_PAGE_SIZE,
      status:
        filters.status && (DISBURSEMENT_STATUSES as readonly string[]).includes(filters.status)
          ? filters.status
          : undefined,
    },
    signal,
  })
  return toPaginated(data)
}

/**
 * GET /disbursements/cleared-funds?owner_id= (needs agency_financials:view, not
 * financial:read): `paid_out` is what the owner has been paid so far.
 */
export function getOwnerClearedFunds(ownerId: string, signal?: AbortSignal) {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  return api.get<OwnerClearedFunds>('/disbursements/cleared-funds', {
    query: { owner_id: ownerId },
    signal,
  })
}

/**
 * What the owner still owes on advances (the "Advance to recover" card): the
 * outstanding amount of the advances paid out and not fully recovered. No
 * endpoint sums it, so this adds up the `outstanding_amount` of that owner's
 * `disbursed` and `partially_recouped` advances (one page of 100 each). More
 * than that and it answers null (shown as "—"), never a wrong total.
 */
export async function getOwnerAdvanceExposure(ownerId: string, signal?: AbortSignal) {
  const pages = await Promise.all(
    (['disbursed', 'partially_recouped'] as const).map((status) =>
      listOwnerAdvances(ownerId, { page: 1, pageSize: 100, status }, signal),
    ),
  )
  if (pages.some((p) => p.total > p.items.length)) return null
  const rows = pages.flatMap((p) => p.items)
  return {
    amount: rows.reduce((sum, a) => sum + a.outstanding_amount.amount, 0),
    currency: rows[0]?.currency ?? FALLBACK_CURRENCY,
  }
}

/* ---------------- one payout ---------------- */

/** `/disbursements/{id}` + `suffix`, after checking the id. */
function disbursementPath(disbursementId: string, suffix = ''): string {
  if (!SAFE_ID.test(disbursementId)) throw invalidId('disbursement')
  return `/disbursements/${disbursementId}${suffix}`
}

/**
 * GET /disbursements/{id} (financial:read): the payout with its timeline,
 * funding, ledger legs and statement. It must be a payout to `ownerId`: one to
 * anybody else is answered as not found, so a hand-made link shows nothing.
 */
export async function getOwnerDisbursement(
  ownerId: string,
  disbursementId: string,
  signal?: AbortSignal,
) {
  const data = await api.get<ApiDisbursementDetail>(disbursementPath(disbursementId), { signal })
  if (!data || data.payee_type !== 'owner' || data.payee_id !== ownerId) {
    throw new ApiError(404, 'disbursement_not_found', 'Disbursement not found')
  }
  return data
}

/**
 * PATCH /disbursements/{id} with an action (financial:update). Deposit and
 * confirmation need a bank reference, cancel and fail a reason: checked here
 * too so an incomplete request is never sent. 409 INVALID_TRANSITION when the
 * status changed meanwhile.
 */
export function runDisbursementAction(disbursementId: string, input: DisbursementActionInput) {
  const path = disbursementPath(disbursementId)
  const missing = () => {
    throw new ApiError(400, 'validation_failed', 'Missing reference or reason')
  }
  switch (input.action) {
    case 'request_signature':
      return api.patch<ApiDisbursementDetail>(path, { action: input.action })
    case 'mark_deposited': {
      const reference = input.reference.trim()
      if (!reference) missing()
      return api.patch<ApiDisbursementDetail>(path, {
        action: input.action,
        deposit_reference: reference,
      })
    }
    case 'confirm': {
      const reference = input.reference.trim()
      if (!reference) missing()
      return api.patch<ApiDisbursementDetail>(path, {
        action: input.action,
        confirmation_reference: reference,
      })
    }
    case 'cancel':
    case 'fail': {
      const reason = input.reason.trim()
      if (!reason) missing()
      return api.patch<ApiDisbursementDetail>(path, { action: input.action, reason })
    }
  }
}

/** GET /disbursements/{id}/payments (financial:read): what was paid so far, and what remains. */
export function listDisbursementPayments(disbursementId: string, signal?: AbortSignal) {
  return api.get<DisbursementPayments>(disbursementPath(disbursementId, '/payments'), { signal })
}

/**
 * POST /disbursements/{id}/payments (financial:update): one payment of a
 * signed payout, amount in MAJOR units. 409 PAYMENT_EXCEEDS_REMAINING,
 * INSUFFICIENT_CLEARED_FUNDS or DISBURSEMENT_NOT_PAYABLE.
 */
export function createDisbursementPayment(
  disbursementId: string,
  payload: CreateDisbursementPaymentPayload,
) {
  if (!(payload.amount > 0) || !Number.isFinite(payload.amount)) {
    throw new ApiError(400, 'validation_failed', 'The amount must be above zero')
  }
  return api.post<unknown>(disbursementPath(disbursementId, '/payments'), {
    amount: { amount: payload.amount, currency: payload.currency },
    channel: payload.channel,
    paid_at: payload.paidAt || undefined,
    reference: payload.reference?.trim() || undefined,
  })
}

/**
 * PATCH /owner-recovery-plans/{id} {action, reason} (financial:update; approve
 * and reject also need financial:advance_approve, checked per request). 409
 * recovery_plan_not_pending / recovery_plan_closed / recovery_plan_exceeds_debt.
 */
export function runRecoveryPlanAction(planId: string, action: RecoveryPlanAction, reason = '') {
  if (!SAFE_ID.test(planId)) throw invalidId('recovery plan')
  return api.patch<ApiRecoveryPlan>(`/owner-recovery-plans/${planId}`, {
    action,
    reason: reason.trim() || undefined,
  })
}

/** GET /owner-recovery-plans?owner_id= (financial:read): the owner's plans, newest first. */
export function listOwnerRecoveryPlans(ownerId: string, signal?: AbortSignal) {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  return api.get<ApiRecoveryPlan[]>('/owner-recovery-plans', {
    query: { owner_id: ownerId },
    signal,
  })
}

/** Digits after the decimal point of a currency (0 for XOF, 2 for EUR). */
function currencyDigits(currency: string): number {
  try {
    return (
      new Intl.NumberFormat('en', { style: 'currency', currency }).resolvedOptions()
        .maximumFractionDigits ?? 2
    )
  } catch {
    return 2
  }
}

/**
 * POST /owner-recovery-plans (disbursements:prepare) → the plan, waiting for the
 * agency owner. For an owner who owes the agency: instalments, each due on a
 * date (not in the past, in order), adding up to at most what is owed. The
 * form's amounts are MAJOR units; the API wants minor units, converted here by
 * the currency's own digits. 409: recovery_plan_exists, recovery_plan_nothing_owed,
 * recovery_plan_exceeds_debt.
 */
export function createRecoveryPlan(ownerId: string, payload: CreateRecoveryPlanPayload) {
  if (!SAFE_ID.test(ownerId)) throw invalidId('owner')
  const bad = (code: string): never => {
    throw new ApiError(400, code, 'Invalid recovery plan')
  }
  if (payload.instalments.length < 1 || payload.instalments.length > 60) {
    bad('recovery_plan_instalments_invalid')
  }
  const factor = 10 ** currencyDigits(payload.currency.toUpperCase())
  let last = ''
  const instalments = payload.instalments.map((i) => {
    const due = isoDay(i.dueOn)
    if (!due || !Number.isFinite(i.amount) || i.amount <= 0)
      bad('recovery_plan_instalments_invalid')
    if (due! <= last) bad('recovery_plan_instalments_order')
    last = due!
    return { due_on: due, amount: Math.round(i.amount * factor) }
  })
  return api.post<ApiRecoveryPlan>('/owner-recovery-plans', {
    owner_id: ownerId,
    agreement_ref: payload.agreementRef?.trim() || undefined,
    notes: payload.notes?.trim() || undefined,
    instalments,
  })
}

/* ---------------- owner groups ---------------- */

/**
 * GET /owners/groups → the agency's active groups (the first 100, as maagi-ui
 * reads them; the list filters them here).
 */
export async function listOwnerGroups(signal?: AbortSignal) {
  const data = await api.get<{ groups?: OwnerGroup[] | null }>('/owners/groups', {
    query: { limit: 100, status: 'active' },
    signal,
  })
  return data?.groups ?? []
}

/** GET /owners/groups/{id}: the group with its members. */
export function getOwnerGroup(id: string, signal?: AbortSignal) {
  return api.get<OwnerGroup>(`/owners/groups/${encodeURIComponent(id)}`, { signal })
}

export function createOwnerGroup(payload: OwnerGroupPayload) {
  return api.post<OwnerGroup>('/owners/groups', payload)
}

/** PUT /owners/groups/{id}: the name and description (the type cannot change). */
export function updateOwnerGroup(id: string, payload: Omit<OwnerGroupPayload, 'group_type'>) {
  return api.put<OwnerGroup>(`/owners/groups/${encodeURIComponent(id)}`, payload)
}

/** DELETE /owners/groups/{id} archives the group. */
export function archiveOwnerGroup(id: string) {
  return api.delete<unknown>(`/owners/groups/${encodeURIComponent(id)}`)
}

export function addOwnerGroupMembers(id: string, ownerIds: string[]) {
  return api.post<{ added_count?: number }>(`/owners/groups/${encodeURIComponent(id)}/members`, {
    owner_ids: ownerIds,
  })
}

export function removeOwnerGroupMember(id: string, ownerId: string) {
  return api.delete<unknown>(
    `/owners/groups/${encodeURIComponent(id)}/members/${encodeURIComponent(ownerId)}`,
  )
}
