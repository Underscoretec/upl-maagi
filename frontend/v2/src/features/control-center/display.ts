import type { RouteLocationRaw } from 'vue-router'
import type { CycleStep } from './types'

type Translate = (key: string, named?: Record<string, unknown>, plural?: number) => string
type Has = (key: string) => boolean

export type StepState = 'done' | 'current' | 'attention'

/**
 * Where each step stands, as the old stepper: a done step is done, the first
 * one not done is in progress, and any later one not done needs a look.
 */
export function stepStates(steps: CycleStep[]): (CycleStep & { state: StepState })[] {
  let seenOpen = false
  return steps.map((step) => {
    if (step.done) return { ...step, state: 'done' as const }
    const state: StepState = seenOpen ? 'attention' : 'current'
    seenOpen = true
    return { ...step, state }
  })
}

/** The old app's pages, as the backend names them in links, and their v2 routes. */
const OLD_PAGES: Record<string, string> = {
  collections: 'agency.collections',
  'payment-center': 'agency.payouts',
  invoices: 'agency.invoices',
  'financial-invoices': 'agency.invoices',
  statements: 'agency.statements',
  arrears: 'agency.arrears',
}

/**
 * An exception's link (e.g. "collections?tab=exceptions") as a v2 route, or
 * null for a page v2 does not have. The Payment center reads the old tab names.
 */
export function linkRoute(target: string): RouteLocationRaw | null {
  const [rawPath = '', search = ''] = target.trim().replace(/^\/+/, '').split('?')
  const name = OLD_PAGES[rawPath]
  if (!name) return null
  const query: Record<string, string> = {}
  new URLSearchParams(search).forEach((value, key) => {
    if (value) query[key] = value
  })
  return { name, query }
}

/** "Pending" or "3 days overdue" from the backend, in the reader's language. */
export function slaText(t: Translate, sla: string): string {
  const raw = sla.trim()
  if (/^pending$/i.test(raw)) return t('controlCenter.exceptions.pending')
  const days = /^(\d+)\s+days?\s+overdue$/i.exec(raw)
  if (days) {
    const count = Number(days[1])
    return t('controlCenter.exceptions.overdue', { count }, count)
  }
  return raw
}

/** An exception's name from its type; the backend's English for a type the page does not know. */
export function exceptionLabel(t: Translate, te: Has, type: string, description: string): string {
  const key = `controlCenter.exceptions.types.${type}`
  return te(key) ? t(key) : description || type
}

/** What to do with it; a generic "Open" for an action the page does not know. */
export function actionLabel(t: Translate, te: Has, action: string): string {
  const key = `controlCenter.exceptions.actions.${action}`
  return te(key) ? t(key) : t('controlCenter.exceptions.actions.view')
}

/** A deadline's kind: the calendar's event type, a schedule's occurrence, else as sent. */
export function kindLabel(t: Translate, te: Has, kind: string): string {
  if (!kind) return ''
  for (const key of [`calendar.types.${kind}`, `controlCenter.deadlines.kinds.${kind}`]) {
    if (te(key)) return t(key)
  }
  return kind
}

/** A month-end task's name; an unknown key as sent. */
export function taskLabel(t: Translate, te: Has, key: string): string {
  const path = `controlCenter.close.tasks.${key}`
  return te(path) ? t(path) : key
}

/**
 * What still blocks the close, beside the ring: the open exceptions, else the
 * automatic tasks not done yet (as the old page).
 */
export function blockingCount(exceptionsCount: number, tasks: { auto: boolean; done: boolean }[]) {
  if (exceptionsCount > 0) return exceptionsCount
  return tasks.filter((task) => task.auto && !task.done).length
}
