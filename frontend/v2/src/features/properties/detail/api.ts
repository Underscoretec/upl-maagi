import { api, toPaginated, type ApiPaginatedData } from '@/lib/api'
import type { Money } from '@/lib/format'
import { propertyKeys } from '../api'
import type { PropertyDocumentType } from '../types'

/**
 * What the property detail page reads from other modules (engagements, leases,
 * expenses, users), checked against their Go handlers. Only the fields the
 * page shows; snake_case as sent.
 */

export const propertyDetailKeys = {
  engagements: (id: string) => [...propertyKeys.all, 'engagements', id] as const,
  leases: (id: string) => [...propertyKeys.all, 'leases', id] as const,
  expenses: (id: string) => [...propertyKeys.all, 'expenses', id] as const,
  user: (id: string) => ['users', 'detail', id] as const,
}

/** Rows each tab shows; there is no pagination on the tabs yet. */
export const TAB_PAGE_SIZE = 50

// --- Engagements (engagement module) ------------------------------------------

/** EngagementType in engagement/domain/engagement_type.go. */
export const ENGAGEMENT_TYPES = ['rental', 'sales', 'tax'] as const
export type EngagementType = (typeof ENGAGEMENT_TYPES)[number]

/** EngagementResponse in engagement/application/services/engagement_service.go. */
export interface ApiEngagement {
  id: string
  engagement_type: EngagementType | string
  /** draft, active, paused, closed. */
  status: string
  start_date?: string | null
  end_date?: string | null
  /** Percent, e.g. 10 for 10 %. */
  commission_rate?: number | null
  created_at: string
}

/** GET /properties/{id}/engagements → data: every engagement of the property (no pagination). */
export async function listPropertyEngagements(propertyId: string, signal?: AbortSignal) {
  const data = await api.get<ApiEngagement[] | null>(
    `/properties/${encodeURIComponent(propertyId)}/engagements`,
    { signal },
  )
  return data ?? []
}

// --- Leases (rental module) ---------------------------------------------------

/** The renter embedded in a lease, when the backend loads it. */
export interface ApiLeaseRenter {
  full_name?: string
  first_name?: string | null
  last_name?: string | null
  company_name?: string | null
}

/** Lease in rental/domain/lease.go. */
export interface ApiLease {
  id: string
  lease_number: string
  unit_id?: string | null
  renter?: ApiLeaseRenter | null
  /** Filled by the list query (renter's full or company name). */
  renter_name?: string | null
  monthly_rent: Money
  start_date: string
  end_date: string
  move_in_date?: string | null
  /** Set when notice was given to end the lease early. */
  termination_date?: string | null
  /** draft, pending, active, expired, terminated, renewed, cancelled. */
  status: string
  /** Minor units of its currency; 0 when none was taken. */
  security_deposit?: Money | null
  contract_url?: string | null
  signed_contract_url?: string | null
  lease_terms?: {
    payment_day?: number | null
    grace_period_days?: number | null
    late_fee_percentage?: number | null
  } | null
}

/** GET /leases?property_id= → data: the standard page (SendPaginatedResponse). */
export async function listPropertyLeases(propertyId: string, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiLease>>('/leases', {
    query: { property_id: propertyId, page: 1, page_size: TAB_PAGE_SIZE },
    signal,
  })
  return toPaginated(data)
}

// --- Expenses (financial module) ----------------------------------------------

/** ExpenseResponse in financial/presentation/dto/expense_dto.go. */
export interface ApiExpense {
  id: string
  category: string
  description: string
  vendor_name?: string
  /** Minor units, as everywhere (amount_major is not used). */
  total_amount: Money
  /** draft, pending_approval, approved, rejected, paid, voided. */
  status: string
  /** YYYY-MM-DD. */
  incurred_date: string
}

/**
 * GET /expenses?property_id= (needs financial:read) → data: the standard page.
 * This endpoint takes `limit`, not `page_size`.
 */
export async function listPropertyExpenses(propertyId: string, signal?: AbortSignal) {
  const data = await api.get<ApiPaginatedData<ApiExpense>>('/expenses', {
    query: { property_id: propertyId, page: 1, limit: TAB_PAGE_SIZE },
    signal,
  })
  return toPaginated(data)
}

// --- Users (user module) ------------------------------------------------------

/** UserDTO in user/application/services: only the name. */
export interface ApiUserSummary {
  id: string
  first_name?: string
  last_name?: string
  email?: string
}

/** GET /users/{id}: a user of the same agency (404 otherwise). */
export function getUser(id: string, signal?: AbortSignal) {
  return api.get<ApiUserSummary>(`/users/${encodeURIComponent(id)}`, { signal })
}

// --- Documents (property module) ----------------------------------------------

/** The backend parses up to 32 MB of form data in memory; the browser checks it first. */
export const MAX_DOCUMENT_BYTES = 32 * 1024 * 1024

/**
 * POST /properties/{id}/documents: multipart, fields `document` (the file),
 * `document_type` and `title` (the file name when empty). Allowed for agency
 * managers, property managers and the owner (role check in the handler);
 * others get 403. The new document shows in GET /properties/{id}.
 */
export function uploadPropertyDocument(
  propertyId: string,
  input: { file: File; documentType: PropertyDocumentType; title: string },
) {
  const form = new FormData()
  form.append('document', input.file)
  form.append('document_type', input.documentType)
  if (input.title) form.append('title', input.title)
  return api.post<unknown>(`/properties/${encodeURIComponent(propertyId)}/documents`, form)
}
