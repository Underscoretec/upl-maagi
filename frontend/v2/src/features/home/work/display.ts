import type { RouteLocationRaw } from 'vue-router'

import { isApiError } from '@/lib/api'
import { dayOf } from '../display'
import type { WorkItem } from './types'

export const WORK_GROUPS = [
  'maintenance',
  'leasing',
  'finance',
  'collection',
  'dispute',
  'general',
] as const
export type WorkGroup = (typeof WORK_GROUPS)[number]

const GROUP: Record<string, WorkGroup> = {
  maintenance: 'maintenance',
  rental: 'leasing',
  move_in_out: 'leasing',
  lease_terms_approval: 'leasing',
  owner_decision: 'finance',
  owner_succession_review: 'finance',
  collection: 'collection',
  dispute: 'dispute',
}

/** The chip and filter group of a work type; payment kinds are finance. */
export const groupOf = (workType: string): WorkGroup =>
  GROUP[workType] ?? (workType.startsWith('payment_') ? 'finance' : 'general')

export const GROUP_BADGE = {
  maintenance: 'warning',
  leasing: 'info',
  finance: 'violet',
  collection: 'success',
  dispute: 'destructive',
  general: 'muted',
} as const

export const PRIORITY_BADGE: Record<string, 'destructive' | 'warning' | 'muted'> = {
  critical: 'destructive',
  high: 'destructive',
  medium: 'warning',
  low: 'muted',
}

const PAYMENT_KINDS = [
  'advance_approval',
  'signature',
  'missing_bank',
  'failed_payment',
  'waiting_clearance',
  'owes_agency',
  'payout_held',
]

/** Items a module opens are worded in the reader's language; a task keeps its own title. */
export function titleKey(item: WorkItem): string | undefined {
  if (item.work_type === 'owner_succession_review') return 'myWork.kinds.owner_succession_review'
  const kind = item.work_type.startsWith('payment_') ? item.work_type.slice('payment_'.length) : ''
  return PAYMENT_KINDS.includes(kind) ? `myWork.kinds.${kind}` : undefined
}

/**
 * The page of the record an item is about: an owner, or where a decision item or
 * a maintenance case is handled. Undefined for records with no page.
 */
export function recordLink(item: WorkItem): RouteLocationRaw | undefined {
  const id = item.link_entity_id
  if (item.link_entity_type === 'owner' && id) {
    return { name: 'agency.owners.detail', params: { id } }
  }
  if (item.source === 'maintenance') {
    return { name: 'agency.maintenanceRequests.view', params: { id: id || item.id } }
  }
  if (item.source !== 'approval' || !id) return undefined
  if (item.link_entity_type === 'prospect') return { name: 'agency.prospects.view', params: { id } }
  if (item.link_entity_type === 'payment_exception') {
    return { name: 'agency.payouts', query: { tab: 'approvals' } }
  }
  return undefined
}

export interface Due {
  /** YYYY-MM-DD */
  day: string
  today: boolean
  overdue: boolean
}

/** Due dates are days: something due today is not late yet. */
export function dueOf(iso: string | null | undefined, now = new Date()): Due | undefined {
  const date = iso ? new Date(iso) : undefined
  if (!date || Number.isNaN(date.getTime())) return undefined
  const day = date.toISOString().slice(0, 10)
  const today = dayOf(now.toISOString())
  return { day, today: day === today, overdue: day < today }
}

export const WORK_PAGE_SIZE = 8

export interface Filters {
  type: string
  priority: string
  search: string
}

const fold = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()

/** `titleOf` gives the title as the reader sees it, which is what they search. */
export function filterItems(
  items: WorkItem[],
  { type, priority, search }: Filters,
  titleOf: (item: WorkItem) => string,
) {
  const words = fold(search).split(/\s+/).filter(Boolean)
  return items.filter((item) => {
    if (type && groupOf(item.work_type) !== type) return false
    if (priority && item.priority !== priority) return false
    const text = fold(`${titleOf(item)} ${item.subtitle ?? ''} ${item.unit_label ?? ''}`)
    return words.every((word) => text.includes(word))
  })
}

/** Why a task could not be created or changed. */
export function actionErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'myWork.errors.action'
  if (error.code === 'TASK_MANAGED_BY_SOURCE') return 'myWork.errors.managed'
  if (error.status === 403) return 'myWork.errors.actionForbidden'
  if (error.status === 404) return 'myWork.errors.gone'
  if (error.status === 409) return 'myWork.errors.conflict'
  if (error.status === 0) return 'myWork.errors.network'
  return 'myWork.errors.action'
}
