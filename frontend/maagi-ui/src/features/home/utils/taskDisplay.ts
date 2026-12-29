/**
 * How a task is shown: tasks a module opens (tax, property tax redesign P0.5a) are worded by their kind and the
 * values the module stored, in the viewer's language, and link to the record that closes them. Tasks people create
 * keep their own title.
 */
import type { RouteLocationRaw } from 'vue-router'
import type { Task } from '@/services/tasksApi'
import { titledName } from '@/utils/partyName'

type Translate = (key: string, params?: Record<string, unknown>) => string

/** The kinds of tasks the tax module opens. */
export const TAX_TASK_KINDS = [
  'statement_file_missing',
  'statement_difference',
  'receipt_to_collect',
  'taxpayer_account_missing',
  'documents_at_office',
  'statement_to_request',
  'documents_from_owner',
  'documents_to_check'
] as const
export type TaxTaskKind = (typeof TAX_TASK_KINDS)[number]

/** A task a module opens and closes; people do not complete or cancel it. */
export const isSourcedTask = (task: Pick<Task, 'source'>): boolean => !!task.source

/** The kind of a tax task, or null for any other task. */
export const taxTaskKind = (task: Pick<Task, 'source' | 'source_params'>): TaxTaskKind | null => {
  if (task.source !== 'tax') return null
  const kind = task.source_params?.kind
  return typeof kind === 'string' && (TAX_TASK_KINDS as readonly string[]).includes(kind) ? (kind as TaxTaskKind) : null
}

const str = (v: unknown): string => (typeof v === 'string' ? v : v == null ? '' : String(v))

/** The task's title in the viewer's language. */
export const taskTitle = (task: Task, t: Translate): string => {
  const kind = taxTaskKind(task)
  if (!kind) return task.title
  const p = task.source_params ?? {}
  return t(`home.myWork.taxTasks.${kind}.title`, {
    owner: titledName(str(p.owner_name), str(p.owner_salutation), t),
    year: str(p.fiscal_year),
    position: str(p.position),
    post: str(p.accounting_post) || '—',
    count: str(p.document_count)
  })
}

/** The sentence saying when a sourced task closes, or empty for other tasks. */
export const taskClosesWhen = (task: Task, t: Translate): string => {
  const kind = taxTaskKind(task)
  return kind ? t(`home.myWork.taxTasks.${kind}.closesWhen`) : ''
}

/** Where the task's record is, when the screens have a page for it. */
export const taskRecordLink = (task: Task): RouteLocationRaw | null => {
  const id = task.related_entity_id
  const p = task.source_params ?? {}
  switch (task.related_entity_type) {
    case 'tax_account_statement':
      return id ? { name: 'property-tax-statement', params: { id } } : null
    case 'disbursement':
      return id ? { name: 'payment-center', query: { d: id } } : null
    case 'tax_file':
      return id ? { name: 'property-tax-file', params: { id } } : null
    case 'tax_taxpayer':
      return id ? { name: 'property-tax-taxpayer-documents', params: { id } } : null
    case 'tax_accounting_post':
      return { name: 'property-tax-office-visit', query: { post: typeof p.accounting_post === 'string' && p.accounting_post ? p.accounting_post : 'none' } }
    default:
      return null
  }
}
