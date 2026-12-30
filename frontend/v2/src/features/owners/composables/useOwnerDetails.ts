import { computed, onScopeDispose, ref, toValue, watch, type MaybeRefOrGetter } from 'vue'
import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'

import { useAuthStore } from '@/features/auth/store'
import { payoutKeys } from '@/features/payouts/api'
import { FILTER_STATUSES, PROPERTY_TYPES } from '@/features/properties/types'
import { ApiError, isApiError } from '@/lib/api'
import {
  checkAdvanceFunds,
  createOwnerAdvance,
  createRecoveryPlan,
  getOwnerAdvance,
  getOwnerAdvanceExposure,
  getOwnerClearedFunds,
  getOwnerFunds,
  listOwnerDisbursements,
  listOwnerRecoveryPlans,
  createOwnerBankAccount,
  createOwnerExpense,
  deleteOwner,
  deleteExpense,
  deleteOwnerBankAccount,
  getOwner,
  getOwnerAnalytics,
  getExpenseFigures,
  getOwnerFull,
  getOwnerPropertyStats,
  isOwnerId,
  listOwnerAdvances,
  runAdvanceAction,
  listOwnerBankAccounts,
  listOwnerBankAccountsFull,
  listOwnerDocuments,
  listOwnerExpenses,
  listOwnerProperties,
  runExpenseAction,
  updateExpense,
  listOwnerStatements,
  ownerKeys,
  runOwnerAction,
  sendOwnerInvitation,
  updateOwnerBankAccount,
  uploadOwnerDocument,
  type UploadOwnerDocumentInput,
} from '../api'
import { ownerDisplayName } from '../display'
import {
  ADVANCE_STATUSES,
  OWNER_DOCUMENT_TYPES,
  EXPENSE_BEARER_TYPES,
  EXPENSE_CATEGORIES,
  EXPENSE_STATUSES,
  OWNER_LISTING_TYPES,
  type AdvanceActionInput,
  type CreateOwnerAdvancePayload,
  type CreateRecoveryPlanPayload,
  type OwnerDisbursementFilters,
  type CreateOwnerBankAccountPayload,
  type CreateOwnerExpensePayload,
  type ExpenseActionInput,
  type OwnerAction,
  type OwnerAdvanceFilters,
  type OwnerDocumentType,
  type OwnerExpenseFilters,
  type OwnerPropertyFilters,
  type UpdateOwnerExpensePayload,
  type UpdateOwnerBankAccountPayload,
} from '../types'

/**
 * Everything the owner details page (`owners/:id`) needs, in one file:
 *
 *   useOwnerDetails(id)  the page's one entry point; composes all the others
 *   useOwnerDetail       the owner itself (GET /owners/{id})
 *   useOwnerAccess       which buttons the signed-in user may be offered
 *   useOwnerTab          the active tab, kept in the URL (?tab=)
 *   useOwnerActions      invite, verify/reject, delete
 *   useOwnerIdentityReveal   clear-text identity numbers, on demand, auto-hidden
 *   useOwnerProperties / useOwnerExpenses / useOwnerBankAccounts / useOwnerDocuments
 *                        one per area, fetched only while the tab that shows it is open
 *   useOwnerAnalytics    ready, not on the page yet (the design has no analytics block)
 *
 * Rules every piece follows:
 * - a request is never sent for an id the API cannot accept (`isOwnerId`);
 * - tab data loads only when its tab is open (`enabled`);
 * - writes block a second click while pending, then invalidate what they changed;
 * - errors become i18n KEYS (`ownerErrorKey`), never the backend's English text;
 * - the backend is the security boundary: `useOwnerAccess` only hides buttons.
 */

/* ------------------------------------------------------------------ */
/* Errors                                                              */
/* ------------------------------------------------------------------ */

export type OwnerErrorKind =
  | 'not_found'
  | 'forbidden'
  | 'network'
  | 'has_active_properties'
  | 'file_too_large'
  | 'file_empty'
  | 'file_type'
  | 'validation'
  | 'rate_limited'
  | 'expense_locked'
  | 'bank_not_found'
  | 'payout_not_found'
  | 'payout_locked'
  | 'payment_exceeds'
  | 'payment_funds'
  | 'plan_locked'
  | 'bank_duplicate'
  | 'expense_not_found'
  | 'advance_trust'
  | 'plan_exists'
  | 'plan_nothing_owed'
  | 'plan_exceeds_debt'
  | 'plan_approver'
  | 'advance_approval'
  | 'advance_locked'
  | 'advance_not_found'
  | 'advance_agency_funds'
  | 'advance_tax_payment'
  | 'advance_funds_check'
  | 'advance_unsure'
  | 'advance_reason_short'
  | 'generic'

/** Where an error comes from: the same status can mean different things. */
type ErrorContext = 'default' | 'delete' | 'expense' | 'advance' | 'plan' | 'bank' | 'payout'

/**
 * Sort any thrown value into a kind the screen can word. 401 is not handled
 * here: the API client already refreshes the session or signs the user out.
 */
export function ownerErrorKind(error: unknown, context: ErrorContext = 'default'): OwnerErrorKind {
  if (!isApiError(error)) return 'generic'
  const { status, code } = error
  const details = typeof error.details === 'string' ? error.details.toLowerCase() : ''

  if (code === 'network_error') return 'network'
  if (context === 'expense') {
    // Edit and delete only work on a draft; a move the status does not allow is the same kind of refusal.
    if (
      ['expense_not_editable', 'expense_not_deletable', 'invalid_status_transition'].includes(code)
    ) {
      return 'expense_locked'
    }
    if (status === 404 || code === 'expense_not_found') return 'expense_not_found'
  }
  if (context === 'bank') {
    // The account was deleted meanwhile (or is not this agency's): same answer.
    if (status === 404 || code === 'payment_destination_not_found') return 'bank_not_found'
    if (status === 409 || code === 'payment_destination_duplicate') return 'bank_duplicate'
  }
  if (context === 'payout') {
    // Codes arrive in upper case from this module: compare without case.
    const c = code.toLowerCase()
    if (c === 'payment_exceeds_remaining') return 'payment_exceeds'
    if (c === 'insufficient_cleared_funds') return 'payment_funds'
    if (
      ['invalid_transition', 'disbursement_not_payable', 'edit_not_allowed_after_draft'].includes(c)
    ) {
      return 'payout_locked'
    }
    if (status === 404 || c === 'disbursement_not_found') return 'payout_not_found'
  }
  if (context === 'plan') {
    const c = code.toLowerCase()
    if (c === 'recovery_plan_not_pending' || c === 'recovery_plan_closed') return 'plan_locked'
    if (code === 'recovery_plan_exists') return 'plan_exists'
    if (code === 'recovery_plan_nothing_owed') return 'plan_nothing_owed'
    if (code === 'recovery_plan_exceeds_debt') return 'plan_exceeds_debt'
    if (code === 'recovery_plan_approver_required') return 'plan_approver'
  }
  if (context === 'advance') {
    if (code === 'trust_funding_not_allowed') return 'advance_trust'
    if (code === 'advance_approval_required') return 'advance_approval'
    if (code === 'reason_too_short' || details.includes('createowneradvancerequest.reason')) {
      return 'advance_reason_short'
    }
    if (code === 'agency_funds_insufficient') return 'advance_agency_funds'
    if (code === 'advance_paid_with_tax_payment') return 'advance_tax_payment'
    if (code === 'funds_check_unavailable') return 'advance_funds_check'
    if (code === 'invalid_transition' || code === 'advance_terms_locked') return 'advance_locked'
    if (status === 404 || code === 'advance_not_found') return 'advance_not_found'
  }
  if (code === 'file_too_large' || status === 413) return 'file_too_large'
  if (code === 'file_empty') return 'file_empty'
  if (code === 'invalid_document_type') return 'file_type'
  // An id that cannot exist is the same as one that does not. GET and PUT
  // /owners/{id} answer 404 for a missing owner; DELETE and send-invitation
  // still answer 500 with "owner not found" in `details`, hence the text check.
  if (code === 'invalid_id' || status === 404 || details.includes('owner not found')) {
    return 'not_found'
  }
  if (status === 403) return 'forbidden'
  // DELETE answers 409 when the owner still has active properties.
  if (status === 409 && context === 'delete') return 'has_active_properties'
  if (status === 429) return 'rate_limited'
  if (status === 400 || status === 422 || code === 'validation_failed') return 'validation'
  return 'generic'
}

export const ownerErrorKey = (error: unknown, context: ErrorContext = 'default') =>
  `owners.details.errors.${ownerErrorKind(error, context)}`

/* ------------------------------------------------------------------ */
/* The owner                                                           */
/* ------------------------------------------------------------------ */

/**
 * GET /owners/{id}. No request for an unusable id: the page shows "not found"
 * straight away. A 4xx is never retried (see lib/query.ts), so a 404 or a 403
 * shows at once instead of after two retries.
 */
export function useOwnerDetail(
  id: MaybeRefOrGetter<string>,
  enabled: MaybeRefOrGetter<boolean> = true,
) {
  const idValid = computed(() => isOwnerId(toValue(id)))
  const query = useQuery({
    queryKey: computed(() => ownerKeys.detail(toValue(id))),
    queryFn: ({ signal }) => getOwner(toValue(id), signal),
    enabled: computed(() => idValid.value && toValue(enabled)),
    // The page offers writes (verify, delete): show what the server has now,
    // not what a list showed a while ago.
    staleTime: 0,
  })

  const errorKind = computed<OwnerErrorKind | null>(() => {
    if (!idValid.value) return 'not_found'
    return query.isError.value ? ownerErrorKind(query.error.value) : null
  })

  return {
    query,
    owner: computed(() => query.data.value ?? null),
    displayName: computed(() => (query.data.value ? ownerDisplayName(query.data.value) : '')),
    idValid,
    errorKind,
    /** Worth offering "try again": a missing or forbidden owner will not appear by retrying. */
    canRetry: computed(
      () => errorKind.value !== null && !['not_found', 'forbidden'].includes(errorKind.value),
    ),
  }
}

/* ------------------------------------------------------------------ */
/* Who may do what                                                     */
/* ------------------------------------------------------------------ */

/**
 * Role slugs the backend lets read clear-text identity and bank numbers
 * (rolesAllowedFullAccess in sensitive_data_service.go; platform admins are
 * excluded on purpose). A hint for showing the button only: the backend
 * decides, and a 403 is handled where the reveal is requested.
 */
const FULL_ACCESS_ROLES = [
  'agency_admin',
  'agency_administrator',
  'finance_manager',
  'agency_manager',
  'agency_financial_manager',
]

/** What the signed-in user is offered. Hiding is for comfort; the API checks every call. */
export function useOwnerAccess() {
  const auth = useAuthStore()
  return {
    canView: computed(() => auth.can('owners:read')),
    /** Edit, invite, bank accounts and documents. */
    canEdit: computed(() => auth.can('owners:write')),
    canDelete: computed(() => auth.can('owners:delete')),
    /** Verify or reject the profile or identity (PATCH with an action). */
    canApprove: computed(() => auth.can('owners:approve')),
    /** The statements page (GET /owners/{id}/statements: agency_financials:view). */
    canViewStatements: computed(() => auth.can('agency_financials:view')),
    /** The Expenses tab reads /expenses (financial:read); recording needs financial:create. */
    canViewExpenses: computed(() => auth.can('financial:read')),
    canRecordExpense: computed(() => auth.can('financial:create')),
    /** Submit, approve, reject, mark paid, void (PATCH /expenses/{id}). */
    canUpdateExpense: computed(() => auth.can('financial:update')),
    /** The Advances tab reads /owners/advances (financial:read); recording needs financial:create. */
    canViewAdvances: computed(() => auth.can('financial:read')),
    canRecordAdvance: computed(() => auth.can('financial:create')),
    /** Reject and write off (PATCH): financial:update. */
    canDecideAdvance: computed(() => auth.can('financial:update')),
    /** Approving any advance also needs financial:advance_approve (the agency owner). */
    canApproveAdvance: computed(
      () => auth.can('financial:update') && auth.can('financial:advance_approve'),
    ),
    /** The Disbursements tab: funds, payouts and plans read with financial:read. */
    canViewDisbursements: computed(() => auth.can('financial:read')),
    /** The "Paid" figure comes from cleared-funds, gated by agency_financials:view. */
    canViewPaidTotal: computed(() => auth.can('agency_financials:view')),
    /** Proposing a recovery plan. */
    canPrepareDisbursement: computed(() => auth.can('disbursements:prepare')),
    canDeleteExpense: computed(() => auth.can('financial:delete')),
    canReveal: computed(() => FULL_ACCESS_ROLES.includes(auth.user?.role?.slug ?? '')),
    /**
     * Bank accounts through /payment-destinations: the verified badges and the
     * history (financial:read); the numbers in clear and "Mark verified"
     * (financial:update). The backend checks each call again.
     */
    canViewBankStatus: computed(() => auth.can('financial:read')),
    canRevealBankNumbers: computed(() => auth.can('financial:update')),
    canVerifyBank: computed(() => auth.can('financial:update')),
    /** Payout transitions and partial payments (PATCH / POST /disbursements/{id}…). */
    canUpdateDisbursement: computed(() => auth.can('financial:update')),
    /** Recovery plans: approve and reject need financial:advance_approve; cancel financial:update. */
    canApprovePlan: computed(() => auth.can('financial:advance_approve')),
    canCancelPlan: computed(() => auth.can('financial:update')),
  }
}

/* ------------------------------------------------------------------ */
/* Tabs                                                                */
/* ------------------------------------------------------------------ */

/** The tabs of the design. Disbursements and statements are filled in later. */
export const OWNER_DETAIL_TABS = [
  'overview',
  'properties',
  'expenses',
  'bank-accounts',
  'disbursements',
  'advances',
  'statements',
] as const
export type OwnerDetailTab = (typeof OWNER_DETAIL_TABS)[number]

/** Query parameters that belong to one tab: dropped when the tab changes. */
const TAB_PARAMS = [
  'page',
  'status',
  'type',
  'listing',
  'category',
  'bearer',
  'from',
  'to',
] as const

/**
 * The active tab lives in the URL (`?tab=`): shareable, survives a reload,
 * the back button works. An unknown or repeated value falls back to the overview.
 */
export function useOwnerTab() {
  const route = useRoute()
  const router = useRouter()

  const tab = computed<OwnerDetailTab>(() => {
    const raw = route.query.tab
    const value = Array.isArray(raw) ? raw[0] : raw
    return (OWNER_DETAIL_TABS as readonly unknown[]).includes(value)
      ? (value as OwnerDetailTab)
      : 'overview'
  })

  function setTab(next: OwnerDetailTab) {
    if (!OWNER_DETAIL_TABS.includes(next) || next === tab.value) return
    const query: LocationQueryRaw = { ...route.query, tab: next === 'overview' ? undefined : next }
    for (const key of TAB_PARAMS) delete query[key]
    void router.replace({ query })
  }

  return { tab, setTab }
}

/** A positive whole page number from the URL, else 1. */
function pageFromQuery(raw: unknown): number {
  const page = Number(Array.isArray(raw) ? raw[0] : raw)
  return Number.isInteger(page) && page > 0 ? page : 1
}

function usePageParam() {
  const route = useRoute()
  const router = useRouter()
  return {
    page: computed(() => pageFromQuery(route.query.page)),
    setPage: (next: number) =>
      void router.replace({ query: { ...route.query, page: next > 1 ? next : undefined } }),
  }
}

/* ------------------------------------------------------------------ */
/* Actions on the owner                                                */
/* ------------------------------------------------------------------ */

/**
 * Invite, verify/reject and delete. Each is one mutation: `isPending` stops a
 * double click, `error` is the last failure as an i18n key.
 *
 * Deactivate and reactivate are not here yet: their API call is still to be
 * decided (see the owners API notes).
 */
export function useOwnerActions(id: MaybeRefOrGetter<string>) {
  const queryClient = useQueryClient()
  const ownerId = () => toValue(id)

  /** After a change to the owner: its details and every list that shows it. */
  const refreshOwner = () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: ownerKeys.detail(ownerId()) }),
      queryClient.invalidateQueries({ queryKey: ownerKeys.lists() }),
      queryClient.invalidateQueries({ queryKey: ownerKeys.stats() }),
    ])

  const invite = useMutation({
    mutationFn: () => sendOwnerInvitation(ownerId()),
    onSuccess: refreshOwner,
  })

  const action = useMutation({
    mutationFn: (name: OwnerAction) => runOwnerAction(ownerId(), name),
    onSuccess: refreshOwner,
  })

  const remove = useMutation({
    mutationFn: (reason?: string) => deleteOwner(ownerId(), reason),
    onSuccess: async () => {
      const target = ownerId()
      // Stop anything in flight, then forget the owner and everything under it,
      // so no screen refetches a record that is gone (that would be a 404).
      await queryClient.cancelQueries({ queryKey: [...ownerKeys.all] })
      for (const key of [
        ownerKeys.detail(target),
        ownerKeys.full(target),
        ownerKeys.analytics(target),
        ownerKeys.bankAccounts(target),
        ownerKeys.bankAccountsFull(target),
        ownerKeys.documents(target),
        ownerKeys.properties(target),
      ]) {
        queryClient.removeQueries({ queryKey: key })
      }
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ownerKeys.lists() }),
        queryClient.invalidateQueries({ queryKey: ownerKeys.stats() }),
        queryClient.invalidateQueries({ queryKey: ownerKeys.directory() }),
      ])
    },
  })

  return {
    invite,
    action,
    remove,
    /** Any of them running: disable the other buttons meanwhile. */
    isBusy: computed(
      () => invite.isPending.value || action.isPending.value || remove.isPending.value,
    ),
    inviteErrorKey: computed(() => (invite.error.value ? ownerErrorKey(invite.error.value) : null)),
    actionErrorKey: computed(() => (action.error.value ? ownerErrorKey(action.error.value) : null)),
    removeErrorKey: computed(() =>
      remove.error.value ? ownerErrorKey(remove.error.value, 'delete') : null,
    ),
  }
}

/* ------------------------------------------------------------------ */
/* Clear-text identity numbers                                         */
/* ------------------------------------------------------------------ */

/** How long the numbers stay on screen after a reveal. */
export const IDENTITY_REVEAL_MS = 60_000

/**
 * GET /owners/{id}/full on request. The numbers are kept out of the shared
 * cache lifetime (gcTime: 0), hidden again after IDENTITY_REVEAL_MS, when the
 * owner changes, and when the page closes. Every successful call is written
 * to the backend's audit log, so it is never fetched automatically.
 */
export function useOwnerIdentityReveal(id: MaybeRefOrGetter<string>) {
  const queryClient = useQueryClient()
  const revealed = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined

  const query = useQuery({
    queryKey: computed(() => ownerKeys.full(toValue(id))),
    queryFn: ({ signal }) => getOwnerFull(toValue(id), signal),
    enabled: computed(() => revealed.value && isOwnerId(toValue(id))),
    gcTime: 0,
    staleTime: 0,
    retry: false,
  })

  function hide() {
    clearTimeout(timer)
    revealed.value = false
    queryClient.removeQueries({ queryKey: ownerKeys.full(toValue(id)) })
  }

  function reveal() {
    if (!isOwnerId(toValue(id))) return
    revealed.value = true
    clearTimeout(timer)
    timer = setTimeout(hide, IDENTITY_REVEAL_MS)
  }

  // A 403 means this user may not see them: go back to masked, keep the error to word it.
  watch(query.isError, (failed) => {
    if (failed) {
      clearTimeout(timer)
      revealed.value = false
    }
  })
  // Another owner: never show the previous one's numbers.
  watch(
    () => toValue(id),
    (_, previous) => {
      clearTimeout(timer)
      revealed.value = false
      if (previous) queryClient.removeQueries({ queryKey: ownerKeys.full(previous) })
    },
  )
  onScopeDispose(() => {
    clearTimeout(timer)
    queryClient.removeQueries({ queryKey: ownerKeys.full(toValue(id)) })
  })

  return {
    reveal,
    hide,
    isRevealed: computed(() => revealed.value && query.data.value !== undefined),
    isLoading: query.isFetching,
    identity: computed(() =>
      revealed.value && query.data.value
        ? {
            national_id: query.data.value.national_id ?? '',
            passport_number: query.data.value.passport_number ?? '',
            tax_id: query.data.value.tax_id ?? '',
          }
        : null,
    ),
    errorKey: computed(() => (query.isError.value ? ownerErrorKey(query.error.value) : null)),
  }
}

/* ------------------------------------------------------------------ */
/* Tabs: data                                                          */
/* ------------------------------------------------------------------ */

/** GET /owners/{id}/analytics: the KPI block and trends. */
export function useOwnerAnalytics(
  id: MaybeRefOrGetter<string>,
  enabled: MaybeRefOrGetter<boolean> = true,
) {
  const query = useQuery({
    queryKey: computed(() => ownerKeys.analytics(toValue(id))),
    queryFn: ({ signal }) => getOwnerAnalytics(toValue(id), signal),
    enabled: computed(() => isOwnerId(toValue(id)) && toValue(enabled)),
  })
  return {
    query,
    errorKey: computed(() => (query.isError.value ? ownerErrorKey(query.error.value) : null)),
    // Trends can come back null: screens always get arrays.
    revenueTrend: computed(() => query.data.value?.revenue_trend ?? []),
    occupancyTrend: computed(() => query.data.value?.occupancy_trend ?? []),
  }
}

/** One value of a URL query parameter, if it is one of `allowed`. */
function oneOf<T extends string>(raw: unknown, allowed: readonly T[]): T | undefined {
  const value = Array.isArray(raw) ? raw[0] : raw
  return allowed.includes(value as T) ? (value as T) : undefined
}

/**
 * The owner's properties and their statistics. The page and the three filters
 * (`?status=`, `?type=`, `?listing=`) live in the URL; the SERVER applies them
 * (the browser never filters). A new filter starts again from page 1.
 */
export function useOwnerProperties(
  id: MaybeRefOrGetter<string>,
  enabled: MaybeRefOrGetter<boolean> = true,
) {
  const route = useRoute()
  const router = useRouter()
  const { page, setPage } = usePageParam()
  const active = computed(() => isOwnerId(toValue(id)) && toValue(enabled))

  const filters = computed<OwnerPropertyFilters>(() => ({
    page: page.value,
    status: oneOf(route.query.status, FILTER_STATUSES),
    propertyType: oneOf(route.query.type, PROPERTY_TYPES),
    listingType: oneOf(route.query.listing, OWNER_LISTING_TYPES),
  }))
  const hasFilters = computed(
    () => !!(filters.value.status || filters.value.propertyType || filters.value.listingType),
  )

  function setFilter(name: 'status' | 'type' | 'listing', value: string | null) {
    void router.replace({
      query: { ...route.query, [name]: value ?? undefined, page: undefined },
    })
  }

  const list = useQuery({
    queryKey: computed(() => ownerKeys.propertyList(toValue(id), filters.value)),
    queryFn: ({ signal }) => listOwnerProperties(toValue(id), filters.value, signal),
    enabled: active,
    placeholderData: keepPreviousData,
  })
  const stats = useQuery({
    queryKey: computed(() => ownerKeys.propertyStats(toValue(id))),
    queryFn: ({ signal }) => getOwnerPropertyStats(toValue(id), signal),
    enabled: active,
  })

  // A page past the end (a property was removed, or the URL was edited): go to the last one.
  watch(
    () => list.data.value,
    (data) => {
      if (data && data.items.length === 0 && data.total > 0 && page.value > data.totalPages) {
        setPage(data.totalPages)
      }
    },
  )

  return {
    list,
    stats,
    page,
    setPage,
    filters,
    hasFilters,
    setFilter,
    listErrorKey: computed(() => (list.isError.value ? ownerErrorKey(list.error.value) : null)),
    statsErrorKey: computed(() => (stats.isError.value ? ownerErrorKey(stats.error.value) : null)),
  }
}

/**
 * The owner's statements (GET /owners/{id}/statements, paged through `?page=`), for the
 * statements page. The route already needs agency_financials:view; a 403 from
 * the backend still comes back as the `forbidden` error key.
 */
export function useOwnerStatements(
  id: MaybeRefOrGetter<string>,
  enabled: MaybeRefOrGetter<boolean> = true,
) {
  const { page, setPage } = usePageParam()
  const list = useQuery({
    queryKey: computed(() => ownerKeys.statementList(toValue(id), page.value)),
    queryFn: ({ signal }) => listOwnerStatements(toValue(id), page.value, signal),
    enabled: computed(() => isOwnerId(toValue(id)) && toValue(enabled)),
    placeholderData: keepPreviousData,
  })

  // A page past the end (the URL was edited): go to the last one.
  watch(
    () => list.data.value,
    (data) => {
      if (data && data.items.length === 0 && data.total > 0 && page.value > data.totalPages) {
        setPage(data.totalPages)
      }
    },
  )

  return {
    list,
    page,
    setPage,
    listErrorKey: computed(() => (list.isError.value ? ownerErrorKey(list.error.value) : null)),
  }
}

/**
 * The owner's advances: the table (paged, the status filter applied by the
 * SERVER through `?status=`) and "Record an advance". Nothing is filtered in
 * the browser. Recording refreshes the table.
 */
export function useOwnerAdvances(
  id: MaybeRefOrGetter<string>,
  enabled: MaybeRefOrGetter<boolean> = true,
) {
  const route = useRoute()
  const router = useRouter()
  const { page, setPage } = usePageParam()
  const active = computed(() => isOwnerId(toValue(id)) && toValue(enabled))

  const filters = computed<OwnerAdvanceFilters>(() => ({
    page: page.value,
    status: oneOf(route.query.status, ADVANCE_STATUSES),
  }))
  const hasFilters = computed(() => !!filters.value.status)

  function setFilter(name: 'status', value: string | null) {
    void router.replace({
      query: { ...route.query, [name]: value || undefined, page: undefined },
    })
  }

  const list = useQuery({
    queryKey: computed(() => ownerKeys.advanceList(toValue(id), filters.value)),
    queryFn: ({ signal }) => listOwnerAdvances(toValue(id), filters.value, signal),
    enabled: active,
    placeholderData: keepPreviousData,
  })

  // A page past the end (the URL was edited): go to the last one.
  watch(
    () => list.data.value,
    (data) => {
      if (data && data.items.length === 0 && data.total > 0 && page.value > data.totalPages) {
        setPage(data.totalPages)
      }
    },
  )

  return {
    list,
    page,
    setPage,
    filters,
    hasFilters,
    setFilter,
    listErrorKey: computed(() => (list.isError.value ? ownerErrorKey(list.error.value) : null)),
  }
}

/**
 * Everything an advance shows up in: the agency's and the owner's lists, the
 * totals, the owner's Disbursements figures and the Payment center (agency
 * funds, and the approvals queue).
 */
function refreshAdvances(queryClient: QueryClient, ownerId: string) {
  return Promise.all([
    queryClient.invalidateQueries({ queryKey: ownerKeys.allAdvances() }),
    queryClient.invalidateQueries({ queryKey: ownerKeys.disbursements(ownerId) }),
    queryClient.invalidateQueries({ queryKey: payoutKeys.all }),
  ])
}

/** The request may have reached the server although no answer came back. */
const isUnsure = (error: unknown) =>
  isApiError(error) && (error.code === 'network_error' || error.status >= 502)

/**
 * "Record an advance" (POST /owners/{id}/advances). It is never sent twice by
 * itself: when the connection drops the advance may exist, so the lists are
 * read again and the message says to look there first.
 */
export function useRecordAdvance(id: MaybeRefOrGetter<string>) {
  const queryClient = useQueryClient()
  const record = useMutation({
    mutationFn: (payload: CreateOwnerAdvancePayload) => createOwnerAdvance(toValue(id), payload),
    onSuccess: () => refreshAdvances(queryClient, toValue(id)),
    onError: (error) => {
      if (isUnsure(error)) void refreshAdvances(queryClient, toValue(id))
    },
  })
  return {
    record,
    errorKey: computed(() => {
      if (!record.isError.value) return null
      return isUnsure(record.error.value)
        ? 'owners.details.errors.advance_unsure'
        : ownerErrorKey(record.error.value, 'advance')
    }),
  }
}

/**
 * GET /owners/{id}/advances/funds-check for the amount asked for, a moment after
 * the typing stops. `result` is only ever the answer for the amount now in the
 * field: a changed amount drops the old answer and cancels its request.
 */
export function useAdvanceFundsCheck(
  id: MaybeRefOrGetter<string>,
  /** Major units; null while the field holds no valid amount. */
  amount: MaybeRefOrGetter<number | null>,
  currency: MaybeRefOrGetter<string>,
  enabled: MaybeRefOrGetter<boolean>,
) {
  const wanted = computed(() => (toValue(enabled) ? toValue(amount) : null))
  const settled = refDebounced(wanted, 400)
  const query = useQuery({
    queryKey: computed(() =>
      ownerKeys.advanceFunds(toValue(id), settled.value ?? 0, toValue(currency)),
    ),
    queryFn: ({ signal }) =>
      checkAdvanceFunds(toValue(id), settled.value ?? 0, toValue(currency), signal),
    enabled: computed(() => settled.value !== null && settled.value === wanted.value),
    // Money moves: every check is a fresh one. But never redone by itself: a new
    // answer replaces the amount to advance, which the user may have changed.
    staleTime: 0,
    gcTime: 0,
    refetchOnReconnect: false,
    retry: false,
  })
  // Pending without fetching: offline, the check waits for the connection.
  const checking = computed(
    () =>
      wanted.value !== null &&
      (settled.value !== wanted.value || query.isFetching.value || query.isPending.value),
  )
  const ready = computed(() => wanted.value !== null && !checking.value)
  return {
    checking,
    result: computed(() => (ready.value && query.isSuccess.value ? query.data.value : null)),
    errorKey: computed(() =>
      ready.value && query.isError.value ? ownerErrorKey(query.error.value, 'advance') : null,
    ),
    retry: () => query.refetch(),
  }
}

/**
 * One advance of an owner (`owners/:id/advances/:advanceId`):
 * GET /owners/{id}/advances/{advanceId}, and its decision (approve, reject or
 * write off, PATCH). The answer is checked against the owner in the address (a
 * different owner's advance reads as not found); a decision updates the page
 * from the answer and refreshes the Advances table and the Disbursements figures.
 */
export function useOwnerAdvanceDetail(
  ownerId: MaybeRefOrGetter<string>,
  advanceId: MaybeRefOrGetter<string>,
) {
  const queryClient = useQueryClient()
  const valid = computed(() => isOwnerId(toValue(ownerId)) && isOwnerId(toValue(advanceId)))

  const query = useQuery({
    queryKey: computed(() => ownerKeys.advance(toValue(ownerId), toValue(advanceId))),
    queryFn: async ({ signal }) => {
      const advance = await getOwnerAdvance(toValue(ownerId), toValue(advanceId), signal)
      if (advance.owner_id !== toValue(ownerId)) {
        throw new ApiError(404, 'advance_not_found', 'Advance not found')
      }
      return advance
    },
    enabled: valid,
    staleTime: 0,
    retry: false,
  })

  const decide = useMutation({
    mutationFn: (input: AdvanceActionInput) =>
      runAdvanceAction(toValue(ownerId), toValue(advanceId), input),
    onSuccess: async (advance) => {
      queryClient.setQueryData(ownerKeys.advance(toValue(ownerId), toValue(advanceId)), advance)
      await refreshAdvances(queryClient, toValue(ownerId))
    },
    // Decided by someone else, or no answer came back: show what is true now.
    onError: () => refreshAdvances(queryClient, toValue(ownerId)),
  })

  /**
   * Sends one decision at a time: `decide.isPending` turns true a moment after
   * the click, too late for a fast second one. False when it was not sent.
   */
  let sending = false
  async function decideOnce(input: AdvanceActionInput): Promise<boolean> {
    if (sending) return false
    sending = true
    try {
      await decide.mutateAsync(input)
      return true
    } finally {
      sending = false
    }
  }

  return {
    query,
    advance: computed(() => query.data.value ?? null),
    decide,
    decideOnce,
    errorKey: computed(() =>
      !valid.value
        ? 'owners.details.errors.advance_not_found'
        : query.isError.value
          ? ownerErrorKey(query.error.value, 'advance')
          : null,
    ),
    decideErrorKey: computed(() =>
      decide.isError.value ? ownerErrorKey(decide.error.value, 'advance') : null,
    ),
  }
}

/**
 * The owner's Disbursements tab: the funds figures, the payouts table (paged;
 * nothing is filtered in the browser) and the recovery plans. The "Paid" and
 * "Advance to recover" figures come from their own calls and fail on their own,
 * so one missing permission leaves "—" in one card, not an empty tab.
 */
export function useOwnerDisbursements(
  id: MaybeRefOrGetter<string>,
  enabled: MaybeRefOrGetter<boolean> = true,
  canViewPaid: MaybeRefOrGetter<boolean> = true,
) {
  const queryClient = useQueryClient()
  const { page, setPage } = usePageParam()
  const active = computed(() => isOwnerId(toValue(id)) && toValue(enabled))
  const filters = computed<OwnerDisbursementFilters>(() => ({ page: page.value }))

  const funds = useQuery({
    queryKey: computed(() => ownerKeys.funds(toValue(id))),
    queryFn: ({ signal }) => getOwnerFunds(toValue(id), signal),
    enabled: active,
    retry: false,
  })
  const list = useQuery({
    queryKey: computed(() => ownerKeys.disbursementList(toValue(id), filters.value)),
    queryFn: ({ signal }) => listOwnerDisbursements(toValue(id), filters.value, signal),
    enabled: active,
    placeholderData: keepPreviousData,
  })
  const cleared = useQuery({
    queryKey: computed(() => ownerKeys.cleared(toValue(id))),
    queryFn: ({ signal }) => getOwnerClearedFunds(toValue(id), signal),
    enabled: computed(() => active.value && toValue(canViewPaid)),
    retry: false,
  })
  const paidCount = useQuery({
    queryKey: computed(() => ownerKeys.paidCount(toValue(id))),
    queryFn: ({ signal }) =>
      listOwnerDisbursements(toValue(id), { page: 1, pageSize: 1, status: 'confirmed' }, signal),
    enabled: active,
    retry: false,
  })
  const exposure = useQuery({
    queryKey: computed(() => ownerKeys.advanceExposure(toValue(id))),
    queryFn: ({ signal }) => getOwnerAdvanceExposure(toValue(id), signal),
    enabled: active,
    retry: false,
  })
  const plans = useQuery({
    queryKey: computed(() => ownerKeys.recoveryPlans(toValue(id))),
    queryFn: ({ signal }) => listOwnerRecoveryPlans(toValue(id), signal),
    enabled: active,
  })

  // A page past the end (the URL was edited): go to the last one.
  watch(
    () => list.data.value,
    (data) => {
      if (data && data.items.length === 0 && data.total > 0 && page.value > data.totalPages) {
        setPage(data.totalPages)
      }
    },
  )

  const proposePlan = useMutation({
    mutationFn: (payload: CreateRecoveryPlanPayload) => createRecoveryPlan(toValue(id), payload),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: ownerKeys.disbursements(toValue(id)) }),
  })

  /** What the owner owes the agency, in minor units (0 when nothing is owed). */
  const owed = computed(() => {
    const s = funds.data.value?.summary
    return s ? Math.max(0, -(s.balance + s.deferred)) : 0
  })
  /** A plan that is still open blocks a new one (409 recovery_plan_exists). */
  const hasOpenPlan = computed(() =>
    (plans.data.value ?? []).some((p) => p.status === 'requested' || p.status === 'approved'),
  )

  return {
    funds,
    list,
    cleared,
    paidCount,
    exposure,
    plans,
    page,
    setPage,
    owed,
    hasOpenPlan,
    proposePlan,
    /**
     * 404 owner_account_not_found: the owner exists but no account was opened
     * for them yet (nothing collected). Not an error: the tab says so plainly.
     */
    fundsNoAccount: computed(
      () =>
        funds.isError.value && isApiError(funds.error.value) && funds.error.value.status === 404,
    ),
    fundsErrorKey: computed(() =>
      funds.isError.value && !(isApiError(funds.error.value) && funds.error.value.status === 404)
        ? ownerErrorKey(funds.error.value)
        : null,
    ),
    listErrorKey: computed(() => (list.isError.value ? ownerErrorKey(list.error.value) : null)),
    plansErrorKey: computed(() => (plans.isError.value ? ownerErrorKey(plans.error.value) : null)),
    proposeErrorKey: computed(() =>
      proposePlan.isError.value ? ownerErrorKey(proposePlan.error.value, 'plan') : null,
    ),
  }
}

/** A YYYY-MM-DD day from the URL, else undefined (the API call checks it again). */
function dayFromQuery(raw: unknown): string | undefined {
  const value = Array.isArray(raw) ? raw[0] : raw
  return typeof value === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(value) ? value : undefined
}

/**
 * The owner's expenses: the table (paged, filtered by the SERVER through the
 * URL: `?status=`, `?category=`, `?from=`, `?to=`), the four figures, and
 * "record expense". Nothing is filtered in the browser. Recording refreshes
 * the table and the figures.
 */
export function useOwnerExpenses(
  id: MaybeRefOrGetter<string>,
  enabled: MaybeRefOrGetter<boolean> = true,
) {
  const route = useRoute()
  const router = useRouter()
  const queryClient = useQueryClient()
  const { page, setPage } = usePageParam()
  const active = computed(() => isOwnerId(toValue(id)) && toValue(enabled))

  const filters = computed<OwnerExpenseFilters>(() => ({
    page: page.value,
    status: oneOf(route.query.status, EXPENSE_STATUSES),
    category: oneOf(route.query.category, EXPENSE_CATEGORIES),
    bearerType: oneOf(route.query.bearer, EXPENSE_BEARER_TYPES),
    incurredFrom: dayFromQuery(route.query.from),
    incurredTo: dayFromQuery(route.query.to),
  }))
  const hasFilters = computed(() => {
    const f = filters.value
    return !!(f.status || f.category || f.bearerType || f.incurredFrom || f.incurredTo)
  })

  function setFilter(name: 'status' | 'category' | 'bearer' | 'from' | 'to', value: string | null) {
    void router.replace({
      query: { ...route.query, [name]: value || undefined, page: undefined },
    })
  }

  const list = useQuery({
    queryKey: computed(() => ownerKeys.expenseList(toValue(id), filters.value)),
    queryFn: ({ signal }) => listOwnerExpenses(toValue(id), filters.value, signal),
    enabled: active,
    placeholderData: keepPreviousData,
  })
  const figures = useQuery({
    queryKey: computed(() => ownerKeys.expenseFigures(toValue(id))),
    queryFn: ({ signal }) => getExpenseFigures(signal),
    enabled: active,
  })

  // A page past the end (the URL was edited): go to the last one.
  watch(
    () => list.data.value,
    (data) => {
      if (data && data.items.length === 0 && data.total > 0 && page.value > data.totalPages) {
        setPage(data.totalPages)
      }
    },
  )

  const record = useMutation({
    mutationFn: (payload: CreateOwnerExpensePayload) => createOwnerExpense(toValue(id), payload),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ownerKeys.expenses(toValue(id)) }),
  })

  /** One state change of one expense; the table and the figures refresh after it. */
  const change = useMutation({
    mutationFn: (vars: { expenseId: string; input: ExpenseActionInput }) =>
      runExpenseAction(vars.expenseId, vars.input),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ownerKeys.expenses(toValue(id)) }),
  })

  const edit = useMutation({
    mutationFn: (vars: { expenseId: string; payload: UpdateOwnerExpensePayload }) =>
      updateExpense(vars.expenseId, vars.payload),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ownerKeys.expenses(toValue(id)) }),
  })
  const remove = useMutation({
    mutationFn: (expenseId: string) => deleteExpense(expenseId),
    // Gone already (deleted elsewhere) is the same outcome: refresh either way.
    onSettled: () => queryClient.invalidateQueries({ queryKey: ownerKeys.expenses(toValue(id)) }),
  })

  return {
    list,
    figures,
    page,
    setPage,
    filters,
    hasFilters,
    setFilter,
    record,
    change,
    changeErrorKey: computed(() =>
      change.isError.value ? ownerErrorKey(change.error.value, 'expense') : null,
    ),
    edit,
    editErrorKey: computed(() =>
      edit.isError.value ? ownerErrorKey(edit.error.value, 'expense') : null,
    ),
    remove,
    removeErrorKey: computed(() =>
      remove.isError.value ? ownerErrorKey(remove.error.value, 'expense') : null,
    ),
    listErrorKey: computed(() => (list.isError.value ? ownerErrorKey(list.error.value) : null)),
    figuresErrorKey: computed(() =>
      figures.isError.value ? ownerErrorKey(figures.error.value) : null,
    ),
    recordErrorKey: computed(() =>
      record.isError.value ? ownerErrorKey(record.error.value) : null,
    ),
  }
}

/**
 * Bank accounts: the masked list, the writes, and the clear-text list on request.
 * Every write refreshes both lists, so no old number stays on screen.
 */
export function useOwnerBankAccounts(
  id: MaybeRefOrGetter<string>,
  enabled: MaybeRefOrGetter<boolean> = true,
) {
  const queryClient = useQueryClient()
  const ownerId = () => toValue(id)
  const active = computed(() => isOwnerId(toValue(id)) && toValue(enabled))

  const list = useQuery({
    queryKey: computed(() => ownerKeys.bankAccounts(ownerId())),
    queryFn: ({ signal }) => listOwnerBankAccounts(ownerId(), signal),
    enabled: active,
  })

  // Clear-text numbers: only on request, never kept after the screen closes.
  const showFull = ref(false)
  const full = useQuery({
    queryKey: computed(() => ownerKeys.bankAccountsFull(ownerId())),
    queryFn: ({ signal }) => listOwnerBankAccountsFull(ownerId(), signal),
    enabled: computed(() => active.value && showFull.value),
    gcTime: 0,
    staleTime: 0,
    retry: false,
  })
  const hideFull = () => {
    showFull.value = false
    queryClient.removeQueries({ queryKey: ownerKeys.bankAccountsFull(ownerId()) })
  }
  watch(full.isError, (failed) => {
    if (failed) showFull.value = false
  })
  watch(
    () => toValue(id),
    (_, previous) => {
      showFull.value = false
      if (previous) queryClient.removeQueries({ queryKey: ownerKeys.bankAccountsFull(previous) })
    },
  )
  onScopeDispose(() =>
    queryClient.removeQueries({ queryKey: ownerKeys.bankAccountsFull(ownerId()) }),
  )

  /** The shown numbers are now wrong: refetch the masked list, forget the clear-text one. */
  const refresh = async () => {
    showFull.value = false
    queryClient.removeQueries({ queryKey: ownerKeys.bankAccountsFull(ownerId()) })
    await queryClient.invalidateQueries({ queryKey: ownerKeys.bankAccounts(ownerId()) })
    // The owner's overview shows a summary of the accounts.
    await queryClient.invalidateQueries({ queryKey: ownerKeys.detail(ownerId()) })
  }

  const create = useMutation({
    mutationFn: (payload: CreateOwnerBankAccountPayload) =>
      createOwnerBankAccount(ownerId(), payload),
    onSuccess: refresh,
  })
  const update = useMutation({
    mutationFn: (vars: { accountId: string; patch: UpdateOwnerBankAccountPayload }) =>
      updateOwnerBankAccount(ownerId(), vars.accountId, vars.patch),
    onSuccess: refresh,
  })
  const remove = useMutation({
    mutationFn: (accountId: string) => deleteOwnerBankAccount(ownerId(), accountId),
    onSuccess: refresh,
  })

  return {
    list,
    accounts: computed(() => list.data.value ?? []),
    listErrorKey: computed(() => (list.isError.value ? ownerErrorKey(list.error.value) : null)),
    /** null until revealed. */
    fullAccounts: computed(() => (showFull.value ? (full.data.value ?? null) : null)),
    revealFull: () => {
      if (active.value) showFull.value = true
    },
    hideFull,
    isRevealing: full.isFetching,
    fullErrorKey: computed(() => (full.isError.value ? ownerErrorKey(full.error.value) : null)),
    create,
    update,
    remove,
    isBusy: computed(
      () => create.isPending.value || update.isPending.value || remove.isPending.value,
    ),
    /** The last write's failure, as an i18n key. */
    writeErrorKey: computed(() => {
      const error = create.error.value ?? update.error.value ?? remove.error.value
      return error ? ownerErrorKey(error, 'bank') : null
    }),
  }
}

/**
 * Documents: the list (page and type filter in the URL: `?page=`,
 * `?document_type=`) and the upload.
 */
export function useOwnerDocuments(
  id: MaybeRefOrGetter<string>,
  enabled: MaybeRefOrGetter<boolean> = true,
) {
  const route = useRoute()
  const router = useRouter()
  const queryClient = useQueryClient()
  const { page, setPage } = usePageParam()

  /** An unknown type in the URL is ignored (the list shows every type). */
  const documentType = computed<OwnerDocumentType | undefined>(() => {
    const raw = route.query.document_type
    const value = Array.isArray(raw) ? raw[0] : raw
    return (OWNER_DOCUMENT_TYPES as readonly unknown[]).includes(value)
      ? (value as OwnerDocumentType)
      : undefined
  })
  /** A new filter starts again from page 1. */
  const setDocumentType = (type: OwnerDocumentType | null) =>
    void router.replace({
      query: { ...route.query, document_type: type ?? undefined, page: undefined },
    })

  const filters = computed(() => ({ page: page.value, documentType: documentType.value }))
  const list = useQuery({
    queryKey: computed(() => ownerKeys.documentList(toValue(id), filters.value)),
    queryFn: ({ signal }) => listOwnerDocuments(toValue(id), filters.value, signal),
    enabled: computed(() => isOwnerId(toValue(id)) && toValue(enabled)),
    placeholderData: keepPreviousData,
  })

  // After an upload the user should see the new file: go to page 1 and refetch.
  const upload = useMutation({
    mutationFn: (input: UploadOwnerDocumentInput) => uploadOwnerDocument(toValue(id), input),
    onSuccess: async () => {
      if (page.value !== 1) setPage(1)
      await queryClient.invalidateQueries({ queryKey: ownerKeys.documents(toValue(id)) })
    },
  })

  return {
    list,
    page,
    setPage,
    documentType,
    setDocumentType,
    upload,
    listErrorKey: computed(() => (list.isError.value ? ownerErrorKey(list.error.value) : null)),
    uploadErrorKey: computed(() => (upload.error.value ? ownerErrorKey(upload.error.value) : null)),
  }
}

/* ------------------------------------------------------------------ */
/* The page                                                            */
/* ------------------------------------------------------------------ */

/**
 * The details page's single entry point. Only the open tab fetches, and once
 * the owner is deleted nothing fetches again (the page is leaving).
 */
export function useOwnerDetails(id: MaybeRefOrGetter<string>) {
  const access = useOwnerAccess()
  const { tab, setTab } = useOwnerTab()
  const detail = useOwnerDetail(id)
  const actions = useOwnerActions(id)

  // Tabs wait for the owner: no point listing the properties of a missing one.
  const ready = computed(() => detail.owner.value !== null && !actions.remove.isSuccess.value)
  const open = (name: OwnerDetailTab) => computed(() => ready.value && tab.value === name)
  const either = (a: { value: boolean }, b: { value: boolean }) =>
    computed(() => a.value || b.value)

  return {
    ...detail,
    access,
    tab,
    setTab,
    actions,
    identity: useOwnerIdentityReveal(id),
    properties: useOwnerProperties(id, open('properties')),
    // Needs financial:read: without it the tab shows a notice and sends nothing.
    expenses: useOwnerExpenses(
      id,
      computed(() => open('expenses').value && access.canViewExpenses.value),
    ),
    // Needs agency_financials:view (owner statements endpoint).
    statements: useOwnerStatements(
      id,
      computed(() => open('statements').value && access.canViewStatements.value),
    ),
    // Needs financial:read, like expenses.
    disbursements: useOwnerDisbursements(
      id,
      computed(() => open('disbursements').value && access.canViewDisbursements.value),
      access.canViewPaidTotal,
    ),
    advances: useOwnerAdvances(
      id,
      computed(() => open('advances').value && access.canViewAdvances.value),
    ),
    // The overview shows the accounts and the identity documents too.
    bankAccounts: useOwnerBankAccounts(id, either(open('overview'), open('bank-accounts'))),
    documents: useOwnerDocuments(id, open('overview')),
  }
}
