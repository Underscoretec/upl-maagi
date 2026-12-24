import type { CreateLeasePayload } from '@/features/leases/types'
import { api, isApiError } from '@/lib/api'
import type {
  ApiProforma,
  ApiProspect,
  ApiProspectDetail,
  ApiProspectPage,
  ApiProspectTransitions,
  ApiVettingStatus,
  CreateProspectPayload,
  ProformaAction,
  ProspectListFilters,
  SubmitApplicationPayload,
  UpdateProspectPayload,
  VettingType,
  VisitInput,
} from './types'

/**
 * The prospect endpoints (rental/presentation/handlers/prospect_handler.go).
 * None checks a permission (backend request #4): every agency user may use them.
 */

/** Rows per page. The backend's default is 20, its maximum 100. */
export const PROSPECTS_PAGE_SIZE = 20

export const prospectKeys = {
  all: ['prospects'] as const,
  lists: () => [...prospectKeys.all, 'list'] as const,
  list: (filters: ProspectListFilters) => [...prospectKeys.lists(), filters] as const,
  detail: (id: string) => [...prospectKeys.all, 'detail', id] as const,
  transitions: (id: string) => [...prospectKeys.detail(id), 'transitions'] as const,
  stats: () => [...prospectKeys.all, 'stats'] as const,
}

/** The stages counted on the list's cards. */
export const COUNTED_STATUSES = ['applicant', 'in_vetting', 'approved'] as const
/** A status count stops here (the list's largest page); more shows as "100+". */
export const COUNT_CAP = 100

export interface ProspectStats {
  total: number
  /** Up to COUNT_CAP per status. */
  byStatus: Record<(typeof COUNTED_STATUSES)[number], number>
}

/**
 * The list's cards. There is no count endpoint (backend request #32) and
 * \`total\` ignores filters (#29): the total is the unfiltered list's, each
 * stage is the number of rows of one page of up to 100 filtered on it.
 */
export async function getProspectStats(signal?: AbortSignal): Promise<ProspectStats> {
  const page = (status?: string, limit = 1) =>
    api.get<ApiProspectPage>('/prospects', { query: { page: 1, limit, status }, signal })
  const [all, ...counts] = await Promise.all([
    page(),
    ...COUNTED_STATUSES.map((status) => page(status, COUNT_CAP)),
  ])
  return {
    total: all.total ?? 0,
    byStatus: Object.fromEntries(
      COUNTED_STATUSES.map((status, i) => [status, counts[i]?.prospects?.length ?? 0]),
    ) as ProspectStats['byStatus'],
  }
}

/**
 * The search as GET /prospects takes it: text with "@" (or no digits) is
 * matched in the email, a number in the phone (both "contains", any case).
 * Names are searched here instead (searchByName).
 */
export function searchQuery(search?: string): { email?: string; phone?: string } {
  const text = search?.trim()
  if (!text) return {}
  const digits = text.replace(/[\s\-().]/g, '')
  if (!text.includes('@') && /^\+?\d{3,}$/.test(digits)) return { phone: digits }
  return { email: text }
}

/**
 * The server searches email and phone only (backend request #16). Other text
 * may be a name: it is matched here, over the prospects the other filters give.
 */
export function isNameSearch(search?: string): boolean {
  const text = search?.trim() ?? ''
  return !!text && !text.includes('@') && !searchQuery(text).phone
}

/** Lower case, without accents: "Koné" is found by "kone". */
const plain = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()

/** Every word typed is in the name or the email, in any order. */
export function matchesName(
  prospect: Pick<ApiProspect, 'first_name' | 'last_name' | 'email'>,
  search: string,
): boolean {
  const text = plain(`${prospect.first_name} ${prospect.last_name} ${prospect.email}`)
  return plain(search)
    .split(/\s+/)
    .every((word) => text.includes(word))
}

/** The most a name search reads: 10 requests of 100. */
const NAME_SEARCH_PAGES = 10
const NAME_SEARCH_LIMIT = 100

async function searchByName(filters: ProspectListFilters, signal?: AbortSignal) {
  const found: ApiProspectPage['prospects'] = []
  let truncated = false
  for (let page = 1; ; page++) {
    const data = await api.get<ApiProspectPage>('/prospects', {
      query: {
        page,
        limit: NAME_SEARCH_LIMIT,
        status: filters.status,
        source: filters.source,
      },
      signal,
    })
    const rows = data.prospects ?? []
    found.push(...rows.filter((p) => matchesName(p, filters.search!)))
    // `total` ignores the filters (#29): a short page is the only end.
    if (rows.length < NAME_SEARCH_LIMIT) break
    if (page === NAME_SEARCH_PAGES) {
      truncated = true
      break
    }
  }
  const start = (filters.page - 1) * PROSPECTS_PAGE_SIZE
  return {
    items: found.slice(start, start + PROSPECTS_PAGE_SIZE),
    total: found.length,
    page: filters.page,
    pageSize: PROSPECTS_PAGE_SIZE,
    totalPages: Math.max(1, Math.ceil(found.length / PROSPECTS_PAGE_SIZE)),
    hasNext: found.length > start + PROSPECTS_PAGE_SIZE,
    truncated,
  }
}

/**
 * GET /prospects → { prospects, total, page, page_size }. Query: page, limit
 * (not page_size), status, source, email, phone.
 * `total` counts every prospect of the agency, whatever the filters (backend
 * request #29): the page count is shown as the server gives it.
 */
export async function listProspects(filters: ProspectListFilters, signal?: AbortSignal) {
  if (isNameSearch(filters.search)) return searchByName(filters, signal)
  const data = await api.get<ApiProspectPage>('/prospects', {
    query: {
      page: filters.page,
      limit: PROSPECTS_PAGE_SIZE,
      status: filters.status,
      source: filters.source,
      ...searchQuery(filters.search),
    },
    signal,
  })
  const total = data.total ?? 0
  return {
    items: data.prospects ?? [],
    total,
    page: data.page || filters.page,
    pageSize: data.page_size || PROSPECTS_PAGE_SIZE,
    totalPages: Math.max(1, Math.ceil(total / (data.page_size || PROSPECTS_PAGE_SIZE))),
    /** Not known here: the view goes by whether the page is full. */
    hasNext: undefined,
    truncated: false,
  }
}

/** GET /prospects/:id → { prospect }. 404 unknown, 400 not a UUID. */
export async function getProspect(id: string, signal?: AbortSignal) {
  const data = await api.get<{ prospect: ApiProspectDetail }>(
    `/prospects/${encodeURIComponent(id)}`,
    { signal },
  )
  return data.prospect
}

/** POST /prospects → 201 { prospect }, at status "prospect". */
export async function createProspect(payload: CreateProspectPayload) {
  const data = await api.post<{ prospect: ApiProspect }>('/prospects', payload)
  return data.prospect
}

/** PUT /prospects/:id → { prospect }: contact, interest, budget, notes. */
export async function updateProspect(id: string, payload: Partial<UpdateProspectPayload>) {
  const data = await api.put<{ prospect: ApiProspect }>(
    `/prospects/${encodeURIComponent(id)}`,
    payload,
  )
  return data.prospect
}

/**
 * GET /prospects/:id/transitions: what the agency's prospect workflow lets
 * this prospect do next (the next active stage's action, the exits, reopen).
 */
export async function getProspectTransitions(id: string, signal?: AbortSignal) {
  const data = await api.get<ApiProspectTransitions>(
    `/prospects/${encodeURIComponent(id)}/transitions`,
    { signal },
  )
  return data.transitions ?? []
}

/**
 * POST /prospects/:id/transition { action, reason? }: moves the prospect on,
 * checked against the agency's workflow (409 when the action is not open).
 */
export async function runProspectTransition(id: string, action: string, reason?: string) {
  const data = await api.post<{ prospect: ApiProspect }>(
    `/prospects/${encodeURIComponent(id)}/transition`,
    { action, ...(reason ? { reason } : {}) },
  )
  return data.prospect
}

/**
 * PATCH /prospects/:id { action: "reject", reason }: the reason is required.
 * Rejection is one of the workflow's exits; the transition endpoint can't run
 * it under the exit's own name (backend request #28), this one can.
 */
export async function rejectProspect(id: string, reason: string) {
  const data = await api.patch<{ prospect: ApiProspect }>(`/prospects/${encodeURIComponent(id)}`, {
    action: 'reject',
    reason,
  })
  return data.prospect
}

/** PATCH /prospects/:id { action, … } → { prospect }: the stage actions with data. */
async function patchAction(id: string, body: Record<string, unknown>) {
  const data = await api.patch<{ prospect: ApiProspect }>(
    `/prospects/${encodeURIComponent(id)}`,
    body,
  )
  return data.prospect
}

/** The application: who they are, their work, references, consent. → status "applicant". */
export const submitApplication = (id: string, payload: SubmitApplicationPayload) =>
  patchAction(id, { action: 'submit_application', ...payload })

/**
 * Start the agency's checks (identity, employment, credit…) → status "in_vetting".
 * Unlike the other actions the answer is the vetting record, not the prospect,
 * so the prospect is read again.
 */
export async function startVetting(id: string, workflowType: VettingType, autoApprove: boolean) {
  await api.patch(`/prospects/${encodeURIComponent(id)}`, {
    action: 'start_vetting',
    workflow_type: workflowType,
    auto_approve: autoApprove,
  })
  return getProspect(id)
}

/**
 * Approve the prospect, with an optional note kept in the history. The
 * backend then generates the stage's documents (the proforma).
 */
export const approveProspect = (id: string, reason?: string) =>
  patchAction(id, { action: 'approve', ...(reason ? { reason } : {}) })

/**
 * Make the prospect a renter: creates (or reuses) their renter profile and
 * links it to the prospect's lease. move_in_date is a full timestamp.
 */
export const convertToRenter = (
  id: string,
  input: { propertyId: string; moveInDate: string; leaseId?: string | null; notes?: string },
) =>
  patchAction(id, {
    action: 'convert_to_renter',
    property_id: input.propertyId,
    move_in_date: `${input.moveInDate}T00:00:00Z`,
    ...(input.leaseId ? { lease_id: input.leaseId } : {}),
    ...(input.notes ? { notes: input.notes } : {}),
  })

/** GET /schedules/definitions/calendar_viewing → the definition every visit event points to. */
/**
 * The calendar's event definitions by type: GET /schedules/definitions
 * ?category=calendar_event → { definitions: [{ id, schedule_type: "calendar_viewing" }] }.
 * A type with no definition of its own is filed as a meeting, as the old app does.
 */
async function calendarDefinitionId(eventType: string): Promise<string> {
  const data = await api.get<{ definitions: { id: string; schedule_type: string }[] | null }>(
    '/schedules/definitions',
    { query: { category: 'calendar_event', limit: 50 } },
  )
  const byType = new Map(
    (data.definitions ?? []).map((d) => [d.schedule_type.replace(/^calendar_/, ''), d.id]),
  )
  const id = byType.get(eventType) ?? byType.get('meeting')
  if (!id) throw new Error('no calendar definition')
  return id
}

/** A local day and time as the instant the API stores. */
const localInstant = (date: string, time: string) => new Date(`${date}T${time}:00`).toISOString()

/**
 * Schedule a visit, as the old app does: the properties to see become the
 * prospect's interested properties (PUT), the visit goes in the agency
 * calendar (POST /schedules/events, a "viewing"), then the prospect moves to
 * "visiting" (POST /transition schedule_visit). `done` lists the steps that
 * already succeeded, so a retry after a failure does not repeat them (no
 * second calendar event).
 */
export async function scheduleVisit(
  prospect: ApiProspect,
  input: VisitInput,
  done: Set<'properties' | 'event'>,
): Promise<ApiProspect> {
  const current = prospect.interested_properties ?? []
  const same =
    current.length === input.propertyIds.length &&
    current.every((id, i) => id === input.propertyIds[i])
  if (!same && !done.has('properties')) {
    await updateProspect(prospect.id, { interested_properties: input.propertyIds })
  }
  done.add('properties')
  if (!done.has('event')) {
    await api.post('/schedules/events', {
      definition_id: await calendarDefinitionId(input.eventType),
      calendar_event_type: input.eventType,
      event_title: input.title,
      ...(input.description ? { event_description: input.description } : {}),
      ...(input.location ? { event_location: input.location } : {}),
      event_start_time: input.allDay
        ? `${input.date}T00:00:00Z`
        : localInstant(input.date, input.start),
      ...(input.allDay ? {} : { event_end_time: localInstant(input.date, input.end) }),
      is_all_day: input.allDay,
      timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    })
    done.add('event')
  }
  return runProspectTransition(prospect.id, 'schedule_visit')
}

/** GET /prospects/:id/vetting-status: the checks' progress and result. 404 before vetting. */
export function getVettingStatus(id: string, signal?: AbortSignal) {
  return api.get<ApiVettingStatus>(`/prospects/${encodeURIComponent(id)}/vetting-status`, {
    signal,
  })
}

/** Coded proforma / draft-lease errors (prospect_proforma_handler.go). */
const BY_CODE: Record<string, string> = {
  PROFORMA_INVALID_TRANSITION: 'proformaInvalidTransition',
  PROFORMA_TERMS_LOCKED: 'proformaTermsLocked',
  PROFORMA_NOT_AGREED: 'proformaNotAgreed',
  PROFORMA_PROSPECT_NOT_APPROVED: 'proformaNotApproved',
  DRAFT_LEASE_LOCKED: 'proformaTermsLocked',
  APPROVAL_JUSTIFICATION_REQUIRED: 'proformaJustificationRequired',
  PROFORMA_EXTEND_DATE_INVALID: 'proformaExtendDate',
  APPROVAL_NOTE_REQUIRED: 'proformaNoteRequired',
  INVALID_FIRST_PAYMENT_INPUTS: 'proformaFirstPayment',
  PROPERTY_NO_RENTAL_ENGAGEMENT: 'proformaNoEngagement',
  UNIT_ALREADY_LEASED: 'proformaUnitLeased',
}

/**
 * Failures that have a sentence. The prospect handler sends no codes: the
 * duplicate checks are recognised by their message (backend request #18).
 */
const BY_MESSAGE: Record<string, string> = {
  'email address already in use by another prospect': 'duplicateEmail',
  'prospect with this email already exists': 'duplicateEmail',
  'phone number already in use by another prospect': 'duplicatePhone',
  'transition action not available for current prospect status': 'actionNotAvailable',
  'invalid prospect status transition': 'actionNotAvailable',
  'application has already been submitted': 'applicationAlreadySubmitted',
  'Cannot start vetting: application not submitted': 'vettingNeedsApplication',
  'Vetting is already in progress': 'vettingInProgress',
  'prospect is not in approved status': 'notApproved',
  'prospect has already been converted to renter': 'alreadyRenter',
}

/** The i18n key of a failed prospect request. Never the backend's own text. */
export function prospectErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'prospects.errors.generic'
  const coded = error.code ? BY_CODE[error.code] : undefined
  if (coded) return `prospects.errors.${coded}`
  const known = BY_MESSAGE[error.message]
  if (known) return `prospects.errors.${known}`
  if (error.code === 'invalid_salutation') return 'prospects.errors.salutation'
  if (error.message.includes('invalid application data'))
    return 'prospects.errors.applicationInvalid'
  if (error.status === 404) return 'prospects.errors.notFound'
  if (error.status === 403) return 'prospects.errors.forbidden'
  if (error.code === 'network_error') return 'prospects.errors.network'
  return 'prospects.errors.generic'
}

// --- the proforma: negotiating the lease terms with an approved prospect ---------------

export const proformaKey = (id: string) => [...prospectKeys.detail(id), 'proforma'] as const

const proformaPath = (id: string) => `/prospects/${encodeURIComponent(id)}/proforma`

/** GET /prospects/:id/proforma. */
export function getProforma(id: string, signal?: AbortSignal) {
  return api.get<ApiProforma>(proformaPath(id), { signal })
}

/**
 * PUT /prospects/:id/lease-terms (the create-lease body): saves the terms on
 * the prospect's draft lease, created on the first save, and keeps a draft
 * version. Only while the current version is a draft or closed.
 */
export function saveLeaseTerms(id: string, terms: CreateLeasePayload) {
  return api.put<ApiProforma>(`/prospects/${encodeURIComponent(id)}/lease-terms`, terms)
}

/**
 * PATCH /prospects/:id/proforma { action, valid_until?, reason?, justification? }:
 * send it to the prospect, record their acceptance (with a justification when
 * the terms need the agency owner's approval), revise, extend or withdraw.
 */
export function actOnProforma(
  id: string,
  action: ProformaAction,
  extra: { validUntil?: string; reason?: string; justification?: string } = {},
) {
  return api.patch<ApiProforma>(proformaPath(id), {
    action,
    ...(extra.validUntil ? { valid_until: `${extra.validUntil}T23:59:59Z` } : {}),
    ...(extra.reason ? { reason: extra.reason } : {}),
    ...(extra.justification ? { justification: extra.justification } : {}),
  })
}

/**
 * PATCH /prospects/:id/proforma/versions/:version { approval: { decision, note } }:
 * the agency owner's decision (leases:approve_terms). A rejection needs a note.
 */
export function decideProforma(
  id: string,
  version: number,
  decision: 'approved' | 'rejected',
  note: string,
) {
  return api.patch<ApiProforma>(`${proformaPath(id)}/versions/${version}`, {
    approval: { decision, ...(note ? { note } : {}) },
  })
}
