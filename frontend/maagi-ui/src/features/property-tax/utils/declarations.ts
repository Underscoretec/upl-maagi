/**
 * Property declarations (property tax redesign P1.3): the workflow's order and how a status and a deadline read.
 */
import type { CampaignCategory, Declaration, DeclarationList, DeclarationStatus } from '@/services/propertyDeclarationApi'

/** The workflow's steps, in order, for the progress strip (no filing and cancelled end it early). */
export const WORKFLOW: DeclarationStatus[] = [
  'fiscal_review_scheduled',
  'declaration_required',
  'in_preparation',
  'awaiting_approval',
  'ready_for_submission',
  'submitted',
  'acknowledged'
]

/** Statuses the list filters on, in workflow order. */
export const LIST_STATUSES: DeclarationStatus[] = [...WORKFLOW.slice(0, 3), 'awaiting_approval', 'ready_for_submission', 'submitted', 'acknowledged', 'no_filing_required', 'cancelled']

/** The steps a declaration goes through: the approval step only when the owner approves; annual ones start at the review. */
export function stepsFor(d: Pick<Declaration, 'kind' | 'requires_owner_approval' | 'status'>): DeclarationStatus[] {
  return WORKFLOW.filter((s) => {
    if (s === 'fiscal_review_scheduled') return d.kind === 'annual'
    if (s === 'awaiting_approval') return d.requires_owner_approval || d.status === 'awaiting_approval'
    return true
  })
}

/** Index of the current step in stepsFor (the last one for a closed declaration). */
export function stepIndex(d: Pick<Declaration, 'kind' | 'requires_owner_approval' | 'status'>): number {
  const steps = stepsFor(d)
  if (d.status === 'no_filing_required') return steps.indexOf('declaration_required')
  return Math.max(0, steps.indexOf(d.status))
}

/** A predefined view of the list: a summary tile, the statuses it shows and, for the late ones, the deadline state. */
export interface DeclarationView {
  key: 'open' | 'review' | 'prepare' | 'owner' | 'file' | 'filed' | 'overdue' | 'behind' | 'done' | 'cancelled'
  statuses: DeclarationStatus[]
  deadline?: 'legally_overdue' | 'past_internal_target'
}

const OPEN: DeclarationStatus[] = ['fiscal_review_scheduled', 'declaration_required', 'in_preparation', 'awaiting_approval', 'ready_for_submission', 'submitted']

/** The list's views: the summary tiles first (work in progress by step, then the late ones), then the closed ones. */
export const VIEWS: DeclarationView[] = [
  { key: 'open', statuses: OPEN },
  { key: 'review', statuses: ['fiscal_review_scheduled'] },
  { key: 'prepare', statuses: ['declaration_required', 'in_preparation'] },
  { key: 'owner', statuses: ['awaiting_approval'] },
  { key: 'file', statuses: ['ready_for_submission'] },
  { key: 'filed', statuses: ['submitted'] },
  { key: 'overdue', statuses: [], deadline: 'legally_overdue' },
  { key: 'behind', statuses: [], deadline: 'past_internal_target' },
  { key: 'done', statuses: ['acknowledged', 'no_filing_required'] },
  { key: 'cancelled', statuses: ['cancelled'] }
]

/** How many declarations a view holds, from the list's counts per status and its attention counts. */
export function viewCount(v: DeclarationView, list: Pick<DeclarationList, 'counts' | 'attention'> | null): number {
  if (!list) return 0
  if (v.deadline) return list.attention[v.deadline] ?? 0
  return v.statuses.reduce((n, s) => n + (list.counts[s] ?? 0), 0)
}

/** The list query of a view. */
export function viewQuery(v: DeclarationView): { status?: string; deadline_state?: string } {
  return v.deadline ? { deadline_state: v.deadline } : { status: v.statuses.join(',') }
}

export type Tone = 'neutral' | 'info' | 'warning' | 'danger' | 'success'

export function statusTone(s: DeclarationStatus): Tone {
  switch (s) {
    case 'acknowledged':
    case 'no_filing_required':
      return 'success'
    case 'submitted':
    case 'ready_for_submission':
      return 'info'
    case 'awaiting_approval':
      return 'warning'
    case 'cancelled':
      return 'neutral'
    default:
      return 'neutral'
  }
}

export function deadlineTone(d: Pick<Declaration, 'deadline_state'>): Tone {
  if (d.deadline_state === 'legally_overdue') return 'danger'
  if (d.deadline_state === 'past_internal_target') return 'warning'
  return 'neutral'
}

/** The fiscal year the declarations open on: next year once its campaign has begun (from September), else this one,
 * among the opened years; the latest opened year when neither is. */
export function defaultDeclarationYear(opened: number[], now = new Date()): number {
  const y = now.getFullYear()
  const wanted = now.getMonth() >= 8 ? [y + 1, y] : [y, y + 1]
  for (const w of wanted) if (opened.includes(w)) return w
  return [...opened].sort((a, b) => b - a)[0] ?? y
}

/** Tax files of a category still without their annual declaration. */
export function remaining(c: CampaignCategory): number {
  return Math.max(0, c.tax_files - c.with_declaration)
}

/** The first letter in capitals (French kinds are lowercase so they read well inside a sentence). */
export function capitalize(s: string): string {
  return s ? s.charAt(0).toLocaleUpperCase() + s.slice(1) : s
}
