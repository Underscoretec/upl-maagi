import { toCsv, neutralizeCell } from '@/lib/csv'
import { formatPhone } from '@/lib/phone'
import { ownerDisplayName } from './display'
import { isPersonOwner, type ApiOwner } from './types'

/**
 * Columns of the owners table (maagi-ui's owner directory). The name is always
 * shown; the others can be shown, hidden and reordered from "Columns", and the
 * choice is kept per agency and user. Each id has a header in
 * owners.columns.<id> (en + fr) and a cell in OwnersTable.vue.
 */
export const OPTIONAL_OWNER_COLUMNS = [
  'code',
  'type',
  'contact',
  'phone',
  'properties',
  'engagements',
  'payout',
  'status',
  'created',
] as const
export type OwnerColumn = 'name' | (typeof OPTIONAL_OWNER_COLUMNS)[number]
export type OptionalOwnerColumn = (typeof OPTIONAL_OWNER_COLUMNS)[number]

export interface OwnerColumnPrefs {
  /** Optional columns in display order. */
  order: OptionalOwnerColumn[]
  visible: OptionalOwnerColumn[]
}

export const defaultColumnPrefs = (): OwnerColumnPrefs => ({
  order: [...OPTIONAL_OWNER_COLUMNS],
  visible: ['code', 'type', 'contact', 'phone', 'properties', 'status'],
})

/** Only known columns, each once; one missing from a saved order comes last, hidden. */
export function sanitizeColumnPrefs(raw: unknown): OwnerColumnPrefs {
  if (!raw || typeof raw !== 'object') return defaultColumnPrefs()
  const known = OPTIONAL_OWNER_COLUMNS as readonly string[]
  const clean = (list: unknown) =>
    Array.isArray(list)
      ? ([...new Set(list)].filter((k) => typeof k === 'string' && known.includes(k)) as OptionalOwnerColumn[])
      : []
  const r = raw as { order?: unknown; visible?: unknown }
  const order = clean(r.order)
  if (!order.length) return defaultColumnPrefs()
  for (const k of OPTIONAL_OWNER_COLUMNS) if (!order.includes(k)) order.push(k)
  return { order, visible: clean(r.visible) }
}

export const shownColumns = (prefs: OwnerColumnPrefs): OwnerColumn[] => [
  'name',
  ...prefs.order.filter((k) => prefs.visible.includes(k)),
]

/** Moves a column one place up or down. */
export function moveColumn(order: OptionalOwnerColumn[], key: OptionalOwnerColumn, delta: -1 | 1) {
  const i = order.indexOf(key)
  const j = i + delta
  if (i < 0 || j < 0 || j >= order.length) return order
  const next = [...order]
  ;[next[i], next[j]] = [next[j]!, next[i]!]
  return next
}

/** The owner's main contact line: its contact, or a person who is their own contact. */
export interface OwnerContactLine {
  kind: 'contact' | 'self' | 'none'
  name: string
  salutation: string | null
  phone: string | null
}
export function ownerContactLine(owner: ApiOwner): OwnerContactLine {
  const contact = owner.primary_contact
  if (contact?.full_name?.trim()) {
    return {
      kind: 'contact',
      name: contact.full_name.trim(),
      salutation: contact.salutation ?? null,
      phone: contact.phone || null,
    }
  }
  if (isPersonOwner(owner.owner_type)) {
    return {
      kind: 'self',
      name: ownerDisplayName(owner),
      salutation: owner.salutation ?? null,
      phone: owner.phone || null,
    }
  }
  return { kind: 'none', name: '', salutation: null, phone: null }
}

/** The engagement kinds of an owner, in a stable order. */
export const engagementKindsOf = (owner: ApiOwner) =>
  ['rental', 'tax', 'sales'].filter((kind) => (owner.engagement_types ?? []).includes(kind))

export interface SelectedCsvLabels {
  header: string[]
  type: (code: string) => string
  status: (code: string) => string
}

/**
 * The ticked owners as CSV (maagi-ui's "Export selected"): name, reference,
 * type, email, phone, main contact and status. Never account or identity numbers.
 * Free text is made safe to open in a spreadsheet.
 */
export function selectedOwnersCsv(owners: ApiOwner[], labels: SelectedCsvLabels) {
  const rows = owners.map((owner) => {
    const contact = ownerContactLine(owner)
    return [
      ownerDisplayName(owner),
      owner.owner_code ?? '',
      labels.type(owner.owner_type),
      owner.email ?? '',
      owner.phone ? formatPhone(owner.phone) : '',
      contact.kind === 'none' ? '' : contact.name,
      contact.phone ? formatPhone(contact.phone) : '',
      labels.status(owner.status),
    ].map(neutralizeCell)
  })
  return toCsv([labels.header, ...rows])
}
