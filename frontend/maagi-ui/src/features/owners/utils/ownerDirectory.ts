/**
 * Pure rules of the owners directory: filter groups, query building and URL round trip, column
 * preferences, phone and primary-contact display, breakdown bars and the selected-owners CSV.
 */
import { isNaturalPersonCategory, normalizePartyCategory } from '@/utils/partyCategory'
import { legalNameOf, type OwnerNameInput } from '@/shared/utils/ownerIdentity'

// ---- list rows --------------------------------------------------------------

export interface DirectoryContact {
  salutation?: string | null
  full_name: string
  phone?: string | null
  role?: string | null
}

export interface DirectoryOwner extends OwnerNameInput {
  id: string
  owner_code?: string | null
  owner_type?: string | null
  email?: string | null
  phone?: string | null
  status?: string | null
  properties_count?: number | null
  primary_contact?: DirectoryContact | null
  legal_form?: string | null
  postal_address?: unknown
  created_at?: string | null
  salutation?: string | null
  display_name?: string | null
  /** Active engagement types (rental, tax, sales); absent or empty means none. */
  engagement_types?: string[] | null
  tax_profile_state?: 'complete' | 'incomplete' | 'missing' | string | null
  has_payout_account?: boolean | null
}

export interface OwnerSummary {
  total: number
  active: number
  inactive: number
  by_category: Record<string, number>
}

export const EMPTY_SUMMARY: OwnerSummary = { total: 0, active: 0, inactive: 0, by_category: {} }

// ---- status scope + filters -------------------------------------------------

export type StatusScope = 'all' | 'active' | 'inactive'
export const DEFAULT_STATUS: StatusScope = 'active'
export const PAGE_SIZES = [25, 50, 100] as const
export const DEFAULT_PAGE_SIZE = 25

export interface OwnerFilters {
  categories: string[]
  /** '' (all), assigned, missing, or person (a named contact, see contactName). */
  contact: '' | 'assigned' | 'missing' | 'person'
  contactName: string
  properties: '' | 'with' | 'without'
  engagement: '' | 'rental' | 'tax' | 'sales' | 'none'
  taxProfile: '' | 'complete' | 'incomplete' | 'missing'
  payoutAccount: '' | 'configured' | 'missing'
  documents: '' | 'complete' | 'incomplete'
}

export function emptyFilters(): OwnerFilters {
  return {
    categories: [],
    contact: '',
    contactName: '',
    properties: '',
    engagement: '',
    taxProfile: '',
    payoutAccount: '',
    documents: '',
  }
}

export const FILTER_VALUES = {
  contact: ['assigned', 'missing', 'person'],
  properties: ['with', 'without'],
  engagement: ['rental', 'tax', 'sales', 'none'],
  taxProfile: ['complete', 'incomplete', 'missing'],
  payoutAccount: ['configured', 'missing'],
  documents: ['complete', 'incomplete'],
} as const

export type FilterGroupKey = 'categories' | 'contact' | 'properties' | 'engagement' | 'taxProfile' | 'payoutAccount' | 'documents'
export const FILTER_GROUP_KEYS: FilterGroupKey[] = [
  'categories', 'contact', 'properties', 'engagement', 'taxProfile', 'payoutAccount', 'documents',
]

/** Whether a filter group restricts the list (a named person without a name does not). */
export function isGroupActive(f: OwnerFilters, key: FilterGroupKey): boolean {
  switch (key) {
    case 'categories':
      return f.categories.length > 0
    case 'contact':
      return f.contact === 'person' ? f.contactName.trim() !== '' : f.contact !== ''
    default:
      return f[key] !== ''
  }
}

/** The number shown in "Filters (n)": groups, not values. */
export function countFilterGroups(f: OwnerFilters): number {
  return FILTER_GROUP_KEYS.filter((k) => isGroupActive(f, k)).length
}

export function clearGroup(f: OwnerFilters, key: FilterGroupKey): OwnerFilters {
  const next = { ...f, categories: [...f.categories] }
  if (key === 'categories') next.categories = []
  else if (key === 'contact') {
    next.contact = ''
    next.contactName = ''
  } else next[key] = ''
  return next
}

export function sameFilters(a: OwnerFilters, b: OwnerFilters): boolean {
  return JSON.stringify(normalizeFilters(a)) === JSON.stringify(normalizeFilters(b))
}

function normalizeFilters(f: OwnerFilters): OwnerFilters {
  return { ...f, categories: [...f.categories].sort(), contactName: f.contact === 'person' ? f.contactName.trim() : '' }
}

// ---- query building ---------------------------------------------------------

export type SortField = 'name' | 'owner_type' | 'status' | 'created_at'
export type SortOrder = 'asc' | 'desc'
export const SORT_FIELDS: readonly SortField[] = ['name', 'owner_type', 'status', 'created_at']

export interface DirectoryState {
  /** '' = the backend's default order (newest first). */
  sortBy: SortField | ''
  sortOrder: SortOrder
  search: string
  status: StatusScope
  filters: OwnerFilters
  page: number
  pageSize: number
}

export function defaultState(): DirectoryState {
  return { sortBy: '', sortOrder: 'asc', search: '', status: DEFAULT_STATUS, filters: emptyFilters(), page: 1, pageSize: DEFAULT_PAGE_SIZE }
}

/** Parameters of GET /owners. The search is sent as typed: the backend does the matching. */
export function buildListParams(s: DirectoryState): Record<string, string | number> {
  const p: Record<string, string | number> = { page: s.page, page_size: s.pageSize }
  if (s.status !== 'all') p.status = s.status
  if (s.sortBy) {
    p.sort_by = s.sortBy
    p.sort_order = s.sortOrder
  }
  const q = s.search.trim()
  if (q) p.search = q
  const f = s.filters
  if (f.categories.length) p.categories = f.categories.join(',')
  if (f.contact === 'assigned' || f.contact === 'missing') p.contact = f.contact
  if (f.contact === 'person' && f.contactName.trim()) p.contact_name = f.contactName.trim()
  if (f.properties) p.properties = f.properties
  if (f.engagement) p.engagement = f.engagement
  if (f.taxProfile) p.tax_profile = f.taxProfile
  if (f.payoutAccount) p.payout_account = f.payoutAccount
  if (f.documents) p.documents = f.documents
  return p
}

// ---- URL round trip ---------------------------------------------------------

type Query = Record<string, unknown>

const one = (v: unknown): string => (Array.isArray(v) ? String(v[0] ?? '') : v == null ? '' : String(v))

function pick<T extends string>(v: string, allowed: readonly T[]): T | '' {
  return (allowed as readonly string[]).includes(v) ? (v as T) : ''
}

/** Reads the directory state from the route query; unknown values fall back to the defaults. */
export function stateFromQuery(query: Query): DirectoryState {
  const s = defaultState()
  const status = one(query.status)
  if (status === 'all' || status === 'active' || status === 'inactive') s.status = status
  s.search = one(query.q)
  const f = s.filters
  f.categories = one(query.cat).split(',').map((c) => c.trim()).filter(Boolean)
  f.contactName = one(query.contact_name)
  const contact = one(query.contact)
  f.contact = f.contactName ? 'person' : pick(contact, ['assigned', 'missing'] as const)
  f.properties = pick(one(query.props), FILTER_VALUES.properties)
  f.engagement = pick(one(query.eng), FILTER_VALUES.engagement)
  f.taxProfile = pick(one(query.tax), FILTER_VALUES.taxProfile)
  f.payoutAccount = pick(one(query.payout), FILTER_VALUES.payoutAccount)
  f.documents = pick(one(query.docs), FILTER_VALUES.documents)
  const sort = one(query.sort)
  if ((SORT_FIELDS as readonly string[]).includes(sort)) {
    s.sortBy = sort as SortField
    s.sortOrder = one(query.order) === 'desc' ? 'desc' : 'asc'
  }
  const page = parseInt(one(query.page), 10)
  s.page = Number.isFinite(page) && page > 0 ? page : 1
  const size = parseInt(one(query.size), 10)
  s.pageSize = (PAGE_SIZES as readonly number[]).includes(size) ? size : DEFAULT_PAGE_SIZE
  return s
}

/** The route query for a state; defaults are left out so the URL stays short. */
export function stateToQuery(s: DirectoryState): Record<string, string> {
  const q: Record<string, string> = {}
  if (s.status !== DEFAULT_STATUS) q.status = s.status
  if (s.search.trim()) q.q = s.search.trim()
  const f = s.filters
  if (f.categories.length) q.cat = f.categories.join(',')
  if (f.contact === 'assigned' || f.contact === 'missing') q.contact = f.contact
  if (f.contact === 'person' && f.contactName.trim()) q.contact_name = f.contactName.trim()
  if (f.properties) q.props = f.properties
  if (f.engagement) q.eng = f.engagement
  if (f.taxProfile) q.tax = f.taxProfile
  if (f.payoutAccount) q.payout = f.payoutAccount
  if (f.documents) q.docs = f.documents
  if (s.sortBy) {
    q.sort = s.sortBy
    q.order = s.sortOrder
  }
  if (s.page > 1) q.page = String(s.page)
  if (s.pageSize !== DEFAULT_PAGE_SIZE) q.size = String(s.pageSize)
  return q
}

// ---- columns ----------------------------------------------------------------

export const FIXED_COLUMNS = ['owner', 'actions'] as const
export const OPTIONAL_COLUMNS = [
  'type', 'contact', 'properties', 'status', 'email', 'engagements', 'taxProfile', 'payoutStatus', 'created',
] as const
export type OptionalColumn = (typeof OPTIONAL_COLUMNS)[number]

/** Optional columns whose data is not part of the list response (shown as "—"). */
export const COLUMNS_WITHOUT_LIST_DATA: ReadonlyArray<OptionalColumn> = []

/** Optional columns the list can sort by, and the API field each one uses. */
export const SORTABLE: Record<string, SortField> = { owner: 'name', type: 'owner_type', status: 'status', created: 'created_at' }

export interface ColumnPrefs {
  /** Optional columns in display order. */
  order: OptionalColumn[]
  /** The visible optional columns. */
  visible: OptionalColumn[]
}

export function defaultColumnPrefs(): ColumnPrefs {
  return {
    order: [...OPTIONAL_COLUMNS],
    visible: ['type', 'contact', 'properties', 'status'],
  }
}

/** Accepts only known keys, each once; missing columns are appended hidden. Never throws. */
export function sanitizeColumnPrefs(raw: unknown): ColumnPrefs {
  const known = OPTIONAL_COLUMNS as readonly string[]
  const defaults = defaultColumnPrefs()
  if (!raw || typeof raw !== 'object') return defaults
  const r = raw as { order?: unknown; visible?: unknown }
  const clean = (list: unknown): OptionalColumn[] => {
    const out: OptionalColumn[] = []
    if (!Array.isArray(list)) return out
    for (const k of list) {
      if (typeof k === 'string' && known.includes(k) && !out.includes(k as OptionalColumn)) out.push(k as OptionalColumn)
    }
    return out
  }
  const order = clean(r.order)
  if (order.length === 0) return defaults
  for (const k of OPTIONAL_COLUMNS) if (!order.includes(k)) order.push(k)
  const visible = clean(r.visible).filter((k) => order.includes(k))
  return { order, visible }
}

/** localStorage key of the column preferences: per agency AND user, so nothing leaks between them. */
export function columnsStorageKey(tenantId: string | null | undefined, userId: string | null | undefined): string {
  return `maagi.owners.columns.v1:${tenantId || 'no-tenant'}:${userId || 'no-user'}`
}

export function loadColumnPrefs(key: string, storage: Pick<Storage, 'getItem'> | undefined = safeStorage()): ColumnPrefs {
  try {
    const text = storage?.getItem(key)
    return text ? sanitizeColumnPrefs(JSON.parse(text)) : defaultColumnPrefs()
  } catch {
    return defaultColumnPrefs()
  }
}

export function saveColumnPrefs(key: string, prefs: ColumnPrefs, storage: Pick<Storage, 'setItem'> | undefined = safeStorage()): void {
  try {
    storage?.setItem(key, JSON.stringify(sanitizeColumnPrefs(prefs)))
  } catch {
    /* storage unavailable: the preference lasts for the session only */
  }
}

function safeStorage(): Storage | undefined {
  try {
    return typeof localStorage === 'undefined' ? undefined : localStorage
  } catch {
    return undefined
  }
}

/** Moves a column one place up or down within the order. */
export function moveColumn(order: OptionalColumn[], key: OptionalColumn, delta: -1 | 1): OptionalColumn[] {
  const i = order.indexOf(key)
  const j = i + delta
  if (i < 0 || j < 0 || j >= order.length) return order
  const next = [...order]
  ;[next[i], next[j]] = [next[j], next[i]]
  return next
}

/** Moves `key` to the position of `target` (drag and drop). */
export function dropColumn(order: OptionalColumn[], key: OptionalColumn, target: OptionalColumn): OptionalColumn[] {
  if (key === target) return order
  const next = order.filter((k) => k !== key)
  next.splice(next.indexOf(target) + (order.indexOf(key) < order.indexOf(target) ? 1 : 0), 0, key)
  return next
}

/** Visible optional columns in display order. */
export function displayedColumns(prefs: ColumnPrefs): OptionalColumn[] {
  return prefs.order.filter((k) => prefs.visible.includes(k))
}

// ---- phone + primary contact ------------------------------------------------

export { displayPhone, isPlaceholderPhone } from '@/utils/phone'
import { displayPhone } from '@/utils/phone'

export interface ContactLine {
  kind: 'contact' | 'self' | 'none'
  name: string
  salutation: string | null
  phone: string | null
}

/**
 * The primary contact line: the owner's contact when there is one; a natural person is their own
 * contact (their name and phone); an organisation without one has none.
 */
export function primaryContactOf(o: DirectoryOwner): ContactLine {
  const c = o.primary_contact
  if (c?.full_name?.trim()) {
    return { kind: 'contact', name: c.full_name.trim(), salutation: c.salutation ?? null, phone: displayPhone(c.phone) }
  }
  if (isNaturalPersonCategory(o.owner_type)) {
    return { kind: 'self', name: legalNameOf(o), salutation: o.salutation ?? null, phone: displayPhone(o.phone) }
  }
  return { kind: 'none', name: '', salutation: null, phone: null }
}

// ---- breakdown --------------------------------------------------------------

export interface BreakdownRow {
  code: string
  count: number
  /** Bar width 0..100 scaled to the largest count; non-zero counts keep a visible sliver. */
  percent: number
}

/** One row per offered category (zero counts included) plus any other category in the portfolio. */
export function breakdownRows(offered: string[], byCategory: Record<string, number>): BreakdownRow[] {
  const codes = [...offered]
  for (const code of Object.keys(byCategory ?? {})) if (!codes.includes(code)) codes.push(code)
  const max = Math.max(0, ...codes.map((c) => byCategory?.[c] ?? 0))
  return codes.map((code) => {
    const count = byCategory?.[code] ?? 0
    const percent = max === 0 || count === 0 ? 0 : Math.max(4, Math.round((count / max) * 100))
    return { code, count, percent }
  })
}

// ---- CSV --------------------------------------------------------------------

export interface CsvLabels {
  header: string[]
  category: (code?: string | null) => string
  status: (code?: string | null) => string
  displayName: (o: DirectoryOwner) => string
}

const csvCell = (v: unknown): string => {
  let s = v == null ? '' : String(v)
  // A spreadsheet would run a cell starting with these as a formula.
  if (/^[=+\-@\t\r]/.test(s) && !/^\+\d[\d\s]*$/.test(s) && !/^-?\d+([.,]\d+)?$/.test(s)) s = `'${s}`
  return /[",\n\r;]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
}

/**
 * The selected owners as CSV: names, reference, category, email, phone, primary contact and status.
 * Never account numbers or identity documents.
 */
export function ownersToCsv(owners: DirectoryOwner[], labels: CsvLabels): string {
  const rows = owners.map((o) => {
    const c = primaryContactOf(o)
    return [
      labels.displayName(o),
      legalNameOf(o),
      o.owner_code ?? '',
      labels.category(o.owner_type),
      o.email ?? '',
      displayPhone(o.phone) ?? '',
      c.kind === 'none' ? '' : c.name,
      c.kind === 'none' ? '' : c.phone ?? '',
      labels.status(o.status),
    ]
  })
  return [labels.header, ...rows].map((r) => r.map(csvCell).join(',')).join('\r\n')
}

// ---- category pills ---------------------------------------------------------

export type CategoryTone = 'blue' | 'violet' | 'teal' | 'amber' | 'rose' | 'emerald' | 'orange' | 'slate'

// The one place that maps an owner category to a design-system categorical tint.
const TONES: Record<string, CategoryTone> = {
  individual: 'blue',
  individual_enterprise: 'teal',
  company: 'violet',
  nonprofit: 'rose',
  public_body: 'slate',
  other_organization: 'orange',
  succession: 'amber',
  joint_tenancy: 'emerald',
  trust: 'slate',
  partnership: 'violet',
}

/** The categorical tint of a category pill, the same everywhere the category is shown. */
export function categoryTone(code?: string | null): CategoryTone {
  return TONES[normalizePartyCategory(code)] ?? 'slate'
}

export type ProfileTone = 'success' | 'warning' | 'neutral'

/** Tax profile state as a status tone and label key. */
export function taxProfileTone(state?: string | null): { tone: ProfileTone; key: 'complete' | 'incomplete' | 'missing' } {
  if (state === 'complete') return { tone: 'success', key: 'complete' }
  if (state === 'incomplete') return { tone: 'warning', key: 'incomplete' }
  return { tone: 'neutral', key: 'missing' }
}

/** The engagement types of an owner, in a stable order. */
export function engagementTypesOf(o: Pick<DirectoryOwner, 'engagement_types'>): string[] {
  const have = o.engagement_types ?? []
  return ['rental', 'tax', 'sales'].filter((t) => have.includes(t))
}
