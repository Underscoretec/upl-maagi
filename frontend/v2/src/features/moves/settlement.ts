import { z } from 'zod'

import { isAmount, toMinor } from '@/features/leases/create/schema'
import { getDocumentPdf } from '@/features/renters/api'
import { api, ApiError, isApiError } from '@/lib/api'
import type { Money } from '@/lib/format'

import { typedAmount } from './configure'

/**
 * The final account of a move-out (solde de tout compte): the deposit held,
 * less what is charged to the renter (move:manage).
 */
export const SECTIONS = [
  'unpaid_rent',
  'charges',
  'utility_bills',
  'restoration_works',
  'other',
] as const
export const RESTORATION = 'restoration_works'

export interface SettlementLine {
  id: string
  section: string
  label: string
  /** Minor units. */
  amount: number
  currency: string
  source: 'auto' | 'manual'
  baremeRef: string
  evidenceFileId: string
  workOrderId: string
}
export interface Settlement {
  deposit: Money
  lines: SettlementLine[]
  finalized: boolean
  /** False for a draft the server has not stored yet. */
  persisted: boolean
  ownerHeld: boolean
  notes: string
  /** YYYY-MM-DD, or ''. */
  refundDeadline: string
  inspectionRef: string
}
export interface StandardCharge {
  code: string
  label: string
  amount: number
  currency: string
}

/** A line as the form holds it: the amount in major units, as typed. */
export interface LineRow extends Omit<SettlementLine, 'amount'> {
  amount: string
}
export interface SettlementValues {
  lines: LineRow[]
  notes: string
  refundDeadline: string
  inspectionRef: string
}

export const settlementKeys = {
  detail: (moveId: string) => ['moves', 'settlement', moveId] as const,
  schedule: () => ['moves', 'charge-schedule'] as const,
}

const path = (moveId: string, suffix = '') =>
  `/move-events/${encodeURIComponent(moveId)}/settlement${suffix}`
const text = (value: unknown) => (typeof value === 'string' ? value.trim() : '')
type Raw = Record<string, unknown>
const object = (value: unknown): Raw => (value && typeof value === 'object' ? (value as Raw) : {})
const unreadable = () => new ApiError(502, 'invalid_response', 'The settlement cannot be read')

/** Money the app cannot read is an error: saving would drop or change the line. */
function money(value: unknown): Money {
  const { amount, currency } = object(value)
  if (typeof amount !== 'number') throw unreadable()
  return { amount, currency: text(currency) }
}

/** A day from a date or timestamp; the API's empty one (year 1) is none. */
const day = (value: unknown) => {
  const found = /^\d{4}-\d{2}-\d{2}/.exec(text(value))?.[0] ?? ''
  return found.startsWith('0001') ? '' : found
}

export function toSettlement(value: unknown): Settlement {
  const data = object(value)
  const lines = data.lines ?? []
  if (!data.security_deposit || !Array.isArray(lines)) throw unreadable()
  return {
    deposit: money(data.security_deposit),
    lines: lines.map((value) => {
      const line = object(value)
      return {
        id: text(line.id),
        section: text(line.section) || 'other',
        label: text(line.label),
        ...money(line.amount),
        source: line.source === 'auto' ? 'auto' : 'manual',
        baremeRef: text(line.bareme_ref),
        evidenceFileId: text(line.evidence_file_id),
        workOrderId: text(line.work_order_id),
      }
    }),
    finalized: data.status === 'finalized',
    persisted: data.persisted === true,
    ownerHeld: data.deposit_custody === 'held_by_owner',
    notes: text(data.notes),
    refundDeadline: day(data.refund_deadline),
    inspectionRef: text(data.exit_inspection_ref),
  }
}

export const getSettlement = async (moveId: string, signal?: AbortSignal) =>
  toSettlement(await api.get(path(moveId), { signal }))

/** GET /move-events/charge-schedule: the standard charges a line can start from. */
export async function getStandardCharges(signal?: AbortSignal): Promise<StandardCharge[]> {
  const data = await api.get<unknown>('/move-events/charge-schedule', { signal })
  if (data !== null && !Array.isArray(data)) throw unreadable()
  return (data ?? []).flatMap((value) => {
    const item = object(value)
    const { amount, currency } = object(item.default_amount)
    const code = text(item.code)
    return code && typeof amount === 'number' && text(currency)
      ? [{ code, label: text(item.label) || code, amount, currency: text(currency) }]
      : []
  })
}

export const majorText = (amount: number, currency: string) =>
  String(amount / toMinor('1', currency))

export const settlementValues = (settlement: Settlement): SettlementValues => ({
  lines: settlement.lines.map((line) => ({
    ...line,
    amount: majorText(line.amount, line.currency),
  })),
  notes: settlement.notes,
  refundDeadline: settlement.refundDeadline,
  inspectionRef: settlement.inspectionRef,
})

/** The line's amount in minor units, or NaN while what is typed is not one. */
export function lineAmount(row: LineRow, currency: string, locale: string): number {
  const own = row.currency || currency
  const typed = typedAmount(row.amount ?? '', own, locale)
  return isAmount(typed, own) ? toMinor(typed, own) : Number.NaN
}

/** Null when the lines are not all in the deposit's currency: they cannot be added up. */
export function totals(deposit: Money, rows: LineRow[], currency: string, locale: string) {
  if (rows.some((row) => row.currency && row.currency !== currency)) return null
  const expenses = rows.reduce((sum, row) => sum + (lineAmount(row, currency, locale) || 0), 0)
  return { resources: deposit.amount, expenses, balance: deposit.amount - expenses }
}

export const direction = (balance: number) =>
  balance > 0 ? 'refund_to_renter' : balance < 0 ? 'owed_by_renter' : 'zero'

/** PUT replaces every line, so what the form does not show is sent back as it came. */
export function settlementPayload(values: SettlementValues, currency: string, locale: string) {
  return {
    lines: values.lines.map((row) => ({
      id: row.id || undefined,
      section: row.section,
      label: row.label.trim(),
      amount: { amount: lineAmount(row, currency, locale), currency: row.currency || currency },
      source: row.source,
      bareme_ref: row.baremeRef || undefined,
      evidence_file_id: row.evidenceFileId || undefined,
      work_order_id: row.workOrderId || undefined,
    })),
    notes: values.notes.trim(),
    refund_deadline: values.refundDeadline || null,
    exit_inspection_ref: values.inspectionRef.trim(),
  }
}

export const saveSettlement = async (
  moveId: string,
  values: SettlementValues,
  currency: string,
  locale: string,
) => toSettlement(await api.put(path(moveId), settlementPayload(values, currency, locale)))

export const finalizeSettlement = async (moveId: string) =>
  toSettlement(await api.post(path(moveId, '/finalize')))

export const createRepair = async (moveId: string, lineId: string) =>
  toSettlement(await api.post(path(moveId, `/lines/${encodeURIComponent(lineId)}/repair`)))

/** POST /documents/generate, then the PDF once the server has rendered it. */
export async function statementPdf(moveId: string, title: string, language: string) {
  const doc = await api.post<{ document_id?: string }>('/documents/generate', {
    document_type: 'move_out_settlement',
    title,
    entity_ref: `move_settlement:${moveId}`,
    language,
  })
  if (!doc?.document_id) throw new ApiError(502, 'invalid_response', 'No document in the answer')
  return getDocumentPdf(doc.document_id)
}

const E = 'moves.settlement.validation'

/** Every line has a description and an amount above zero. */
export const settlementSchema = (currency: () => string, locale: () => string) =>
  z
    .object({
      lines: z.array(
        z.object({
          id: z.string(),
          section: z.string(),
          label: z.string(),
          amount: z.string(),
          currency: z.string(),
          source: z.enum(['auto', 'manual']),
          baremeRef: z.string(),
          evidenceFileId: z.string(),
          workOrderId: z.string(),
        }),
      ),
      notes: z.string(),
      refundDeadline: z.string(),
      inspectionRef: z.string(),
    })
    .superRefine(({ lines }, context) => {
      lines.forEach((row, index) => {
        const issue = (field: string, message: string) =>
          context.addIssue({
            code: 'custom',
            path: ['lines', index, field],
            message: `${E}.${message}`,
          })
        if (!row.label.trim()) issue('label', 'label')
        if (Number.isNaN(lineAmount(row, currency(), locale()))) issue('amount', 'amount')
      })
    })

export type SettlementStep = 'save' | 'finalize' | 'repair' | 'statement'

export function settlementErrorKey(error: unknown, doing: 'load' | SettlementStep): string {
  const E = 'moves.settlement.errors'
  if (!isApiError(error)) return `${E}.${doing}`
  if (error.code === 'network_error') return `${E}.network`
  if (error.code === 'document_preparing') return `${E}.preparing`
  if (error.status === 403) return `${E}.forbidden`
  if (error.status === 409) return `${E}.conflict`
  if (error.status === 429) return 'moves.errors.rateLimited'
  if (error.status === 503 && doing === 'repair') return `${E}.repairUnavailable`
  if (error.status === 404 && doing === 'statement') return `${E}.noTemplate`
  if (error.status === 400) return `${E}.invalid`
  return `${E}.${doing}`
}
