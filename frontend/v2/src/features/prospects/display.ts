import { formatMoney } from '@/lib/format'
import type { ApiProspect } from './types'

type Translate = (key: string, params?: Record<string, unknown>) => string
type Exists = (key: string) => boolean

/**
 * Each stage's colour (the old app's: a colour per stage), as literal classes
 * so Tailwind keeps them: the status badge (text on a tint) and the history dot.
 * Tokens --stage-* in main.css, light and dark.
 */
const STATUS_TONE: Record<string, { badge: string; dot: string }> = {
  prospect: { badge: 'bg-stage-prospect/10 text-stage-prospect dark:bg-stage-prospect/15', dot: 'bg-stage-prospect' },
  visiting: { badge: 'bg-stage-visiting/10 text-stage-visiting dark:bg-stage-visiting/15', dot: 'bg-stage-visiting' },
  applicant: { badge: 'bg-stage-applicant/10 text-stage-applicant dark:bg-stage-applicant/15', dot: 'bg-stage-applicant' },
  in_vetting: { badge: 'bg-stage-vetting/10 text-stage-vetting dark:bg-stage-vetting/15', dot: 'bg-stage-vetting' },
  approved: { badge: 'bg-stage-approved/10 text-stage-approved dark:bg-stage-approved/15', dot: 'bg-stage-approved' },
  lease_created: { badge: 'bg-stage-lease/10 text-stage-lease dark:bg-stage-lease/15', dot: 'bg-stage-lease' },
  payment_received: { badge: 'bg-stage-paid/10 text-stage-paid dark:bg-stage-paid/15', dot: 'bg-stage-paid' },
  pre_delivery: { badge: 'bg-stage-predelivery/10 text-stage-predelivery dark:bg-stage-predelivery/15', dot: 'bg-stage-predelivery' },
  delivering: { badge: 'bg-stage-delivering/10 text-stage-delivering dark:bg-stage-delivering/15', dot: 'bg-stage-delivering' },
  keys_handed_over: { badge: 'bg-stage-keys/10 text-stage-keys dark:bg-stage-keys/15', dot: 'bg-stage-keys' },
  renter: { badge: 'bg-stage-renter/10 text-stage-renter dark:bg-stage-renter/15', dot: 'bg-stage-renter' },
  rejected: { badge: 'bg-stage-rejected/10 text-stage-rejected dark:bg-stage-rejected/15', dot: 'bg-stage-rejected' },
  closed: { badge: 'bg-stage-closed/10 text-stage-closed dark:bg-stage-closed/15', dot: 'bg-stage-closed' },
}
const OTHER_TONE = { badge: 'bg-muted text-muted-foreground', dot: 'bg-muted-foreground' }

/** A stage's colour classes: `badge` for its status badge, `dot` for the history. */
export const prospectStatusTone = (status: string) => STATUS_TONE[status] ?? OTHER_TONE

/** A prospect enum's label (prospects.<group>.<value>), else the raw value. */
export function prospectEnumLabel(t: Translate, te: Exists, group: string, value: string) {
  const key = `prospects.${group}.${value}`
  return te(key) ? t(key) : value
}

/** "Kouassi Yao", with the title when there is one: "Mr Kouassi Yao". */
export function prospectName(
  t: Translate,
  te: Exists,
  p: Pick<ApiProspect, 'first_name' | 'last_name' | 'salutation'>,
  withTitle = false,
): string {
  const name = [p.first_name, p.last_name].filter(Boolean).join(' ')
  if (!withTitle || !p.salutation) return name
  return `${prospectEnumLabel(t, te, 'salutations', p.salutation)} ${name}`
}

/** "AY" for the avatar. */
export const prospectInitials = (p: Pick<ApiProspect, 'first_name' | 'last_name'>) =>
  `${p.first_name.charAt(0)}${p.last_name.charAt(0)}`.toUpperCase()

/**
 * The workflow's stage actions, in pipeline order, and how each is done:
 * - a dialog asking what it needs (visit, vetting, payment, renter),
 * - its own page for long forms (the application, the lease and proforma),
 * - or a confirmation with an optional note (approve and the hand-over steps).
 * GET /prospects/:id/transitions says which are open; a custom workflow's
 * other actions are run as they are, with a confirmation.
 */
export const STAGE_ACTIONS = [
  'schedule_visit',
  'submit_application',
  'start_vetting',
  'approve',
  'create_lease',
  'record_payment',
  'schedule_inspection',
  'start_delivery',
  'hand_over_keys',
  'convert_to_renter',
] as const
export type StageAction = (typeof STAGE_ACTIONS)[number]

export type ActionKind = 'dialog' | 'page' | 'confirm'
export const ACTION_KIND: Record<StageAction, ActionKind> = {
  schedule_visit: 'dialog',
  submit_application: 'page',
  start_vetting: 'dialog',
  approve: 'confirm',
  create_lease: 'page',
  record_payment: 'dialog',
  schedule_inspection: 'confirm',
  start_delivery: 'confirm',
  hand_over_keys: 'confirm',
  convert_to_renter: 'dialog',
}

/** The names the workflow may give its "reject" exit. */
const REJECT_NAMES = new Set(['reject', 'rejected'])
/** "Close" has no working endpoint yet (backend request #28). */
const CLOSE_NAMES = new Set(['close', 'closed'])

export interface OfferedActions {
  /** Open stage actions, known ones in pipeline order, then any others. */
  steps: string[]
  reject: boolean
  reopen: boolean
}

export const isStageAction = (action: string): action is StageAction =>
  (STAGE_ACTIONS as readonly string[]).includes(action)

/** What to offer from GET /prospects/:id/transitions. */
export function offeredActions(transitions: readonly string[]): OfferedActions {
  const known = STAGE_ACTIONS.filter((a) => transitions.includes(a))
  const others = transitions.filter(
    (a) => !isStageAction(a) && !REJECT_NAMES.has(a) && !CLOSE_NAMES.has(a) && a !== 'reopen',
  )
  return {
    steps: [...known, ...others],
    reject: transitions.some((action) => REJECT_NAMES.has(action)),
    reopen: transitions.includes('reopen'),
  }
}

/** A day of the API (UTC midnight) as "YYYY-MM-DD", for the forms. */
export const toDay = (value?: string | null) => (value ? value.slice(0, 10) : '')

/**
 * Reasons the backend writes itself, not a person: a stage move with no reason
 * gets its action name (TransitionProspect), and the domain methods add fixed
 * English sentences (domain/prospect.go: "prospect created", "vetting process
 * started"…). The history shows only what someone wrote.
 */
const SYSTEM_REASONS = new Set([
  'prospect created',
  'application submitted',
  'vetting process started',
  'vetting completed successfully',
  'converted to active renter',
  'schedule_visit',
  'submit_application',
  'start_vetting',
  'approve',
  'create_lease',
  'record_payment',
  'schedule_inspection',
  'start_delivery',
  'hand_over_keys',
  'convert_to_renter',
  'reject',
  'rejected',
  'close',
  'closed',
  'reopen',
])

/** A status change's reason when a person wrote it, else "". */
export const writtenReason = (reason?: string | null) => {
  const text = reason?.trim() ?? ''
  return SYSTEM_REASONS.has(text) ? '' : text
}

/** "150,000 – 200,000 F CFA", "from …", "up to …", or "—". */
export function prospectBudget(
  t: Translate,
  locale: string,
  p: Pick<ApiProspect, 'budget_range'>,
): string {
  const range = p.budget_range
  const min = range?.min?.amount ? formatMoney(range.min, locale) : null
  const max = range?.max?.amount ? formatMoney(range.max, locale) : null
  if (min && max) return `${min} – ${max}`
  if (min) return t('prospects.table.budgetFrom', { amount: min })
  if (max) return t('prospects.table.budgetUpTo', { amount: max })
  return '—'
}
